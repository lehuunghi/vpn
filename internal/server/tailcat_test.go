package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lehuunghi/vpn/internal/engine"
	"github.com/lehuunghi/vpn/internal/tailtransport"
	"github.com/lehuunghi/vpn/internal/wg"
	"github.com/lehuunghi/vpn/mobile"
	"github.com/tailscale/tailcat"
	wgconn "golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun/netstack"
	"tailscale.com/envknob"
	"tailscale.com/tstest/integration"
	"tailscale.com/types/key"
)

func TestTailcatSplitRoutes(t *testing.T) {
	for raw, want := range map[string]bool{"10.0.0.0/8": true, "192.168.1.0/24": true, "fd00:1234::/64": true, "10.0.0.0/1": false, "172.16.0.0/8": false, "0.0.0.0/0": false, "::/0": false, "8.8.8.0/24": false} {
		if got := privateLANPrefix(netip.MustParsePrefix(raw)); got != want {
			t.Errorf("%s: %v", raw, got)
		}
	}
}

// A real Tailcat handshake and UDP exchange through a local DERP/STUN server.
// This does not claim Android hardware or CGNAT verification.
func TestTailcatEnrollmentAndVPN(t *testing.T) {
	envknob.Setenv("IN_TS_TEST", "true")
	if testing.Short() {
		t.Skip("Tailcat real network integration")
	}
	if force := os.Getenv("VPN20_TEST_FORCE_DERP"); force == "1" {
		envknob.Setenv("TS_DEBUG_ALWAYS_USE_DERP", "true")
	}
	_, eng := newClient(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	settings := eng.Settings()
	settings.ClientRoutes = "10.8.0.0/24, 192.168.200.0/24"
	if err := eng.UpdateSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	dm := integration.RunDERPAndSTUN(t, func(string, ...any) {}, "127.0.0.1")
	for _, name := range []string{"vpn", "enrollment"} {
		b, _ := json.Marshal(tailcatIdentity{Key: key.NewNode(), PSK: tailcat.NewPresharedKey(), Region: dm.Regions[1]})
		if err := eng.Store().SetSetting(ctx, "tailcat.identity."+name, string(b)); err != nil {
			t.Fatal(err)
		}
	}
	echo, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer echo.Close()
	eng.Config().ListenPort = echo.LocalAddr().(*net.UDPAddr).Port
	go func() {
		b := make([]byte, 65535)
		for {
			n, a, e := echo.ReadFrom(b)
			if e != nil {
				return
			}
			echo.WriteTo(b[:n], a)
		}
	}()
	s := New(eng.Config(), eng, slog.New(slog.NewTextHandler(io.Discard, nil)))
	s.tailcat = &tailcatRuntime{flows: make(map[key.NodePublic]map[net.Conn]bool)}
	if err = s.startTailcat(ctx); err != nil {
		t.Fatal(err)
	}
	defer s.tailcat.close()
	token, expires, err := eng.Store().NewTailcatInvite(ctx, "client", "Phone", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	inv, _ := json.Marshal(tailcatInvite{1, string(s.tailcat.enroll.TailcatAddr()), token, "client", expires})
	priv, err := wg.GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	identity := mobile.NewIdentity()
	response, err := mobile.Enroll(string(inv), priv.PublicKey().String(), identity)
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Address string `json:"address"`
		PeerID  string `json:"peerId"`
		Config  string `json:"config"`
	}
	if err = json.Unmarshal([]byte(response), &result); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(result.Config, "0.0.0.0/0") || strings.Contains(result.Config, "::/0") || strings.Contains(result.Config, "PrivateKey") {
		t.Fatal("unsafe split tunnel profile")
	}
	if !strings.Contains(result.Config, "192.168.200.0/24") {
		t.Fatal("LAN routes missing from enrolled profile")
	}
	p, err := eng.Peer(result.PeerID)
	if err != nil || p.PrivateKey != "" || p.PublicKey != priv.PublicKey().String() {
		t.Fatal("client keys were not preserved")
	}
	if _, err = mobile.Enroll(string(inv), priv.PublicKey().String(), identity); err == nil {
		t.Fatal("reused invitation accepted")
	}
	// Already paired devices receive newly published LANs without reusing an
	// invitation, allocating a peer, or replacing either private key.
	settings.ClientRoutes = "10.8.0.0/24, 192.168.200.0/24, 192.168.0.0/21, 0.0.0.0/0, ::/0"
	if err = eng.UpdateSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	snapshot, err := mobile.FetchNetworkConfig(result.Address, identity)
	if err != nil {
		t.Fatal("authenticated route refresh failed", err)
	}
	var network struct {
		Version int
		Routes  []string
	}
	if json.Unmarshal([]byte(snapshot), &network) != nil || network.Version != 1 || len(network.Routes) != 3 || network.Routes[2] != "192.168.0.0/21" {
		t.Fatal("published split routes not refreshed")
	}
	if s.tailcat.enroll.OnTCP(networkConfigPort) != nil || s.tailcat.data.OnTCP(enrollmentPort) != nil {
		t.Fatal("enrollment and peer network permissions mixed")
	}
	after, err := eng.Peer(result.PeerID)
	if err != nil || after.PublicKey != p.PublicKey || after.IPv4 != p.IPv4 {
		t.Fatal("network refresh changed peer")
	}
	// An enrollment identity can never send UDP on the VPN endpoint.
	if s.tailcat.enroll.OnUDP != nil {
		t.Fatal("registration exposes UDP")
	}
	var nk key.NodePrivate
	nk.UnmarshalText([]byte(identity))
	c := &tailcat.Client{Server: tailcat.Addr(result.Address), Key: nk, Logf: func(string, ...any) {}}
	defer c.Close()
	dialCtx, dialCancel := context.WithTimeout(ctx, 10*time.Second)
	defer dialCancel()
	conn, err := c.DialUDPPort(dialCtx, tailcatVPNPort)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(10 * time.Second))
	f := tailtransport.NewFramer(conn)
	want := strings.Repeat("WireGuard-packet", 130)
	if err = f.WritePacket([]byte(want)); err != nil {
		t.Fatal(err)
	}
	got, err := f.ReadPacket()
	if err != nil || string(got) != want {
		t.Fatal("Tailcat UDP roundtrip failed", err)
	}
	// A phone can create several UDP flows before the server's two-minute idle
	// expiry while changing Wi-Fi/cellular or updating its IP/DNS. Each new
	// authenticated instance must replace its stale carrier, not hit a quota.
	for rotation := 0; rotation < 6; rotation++ {
		conn.Close()
		c.Close()
		c = &tailcat.Client{Server: tailcat.Addr(result.Address), Key: nk, Logf: func(string, ...any) {}}
		defer c.Close()
		rotateCtx, rotateCancel := context.WithTimeout(ctx, 10*time.Second)
		conn, err = c.DialUDPPort(rotateCtx, tailcatVPNPort)
		rotateCancel()
		if err != nil {
			t.Fatalf("UDP roaming dial %d failed", rotation)
		}
		defer conn.Close()
		f = tailtransport.NewFramer(conn)
		payload := fmt.Sprintf("roam-%d:%s", rotation, want)
		delivered := false
		// UDP is best-effort, and the outer WG handshake can drop a first
		// packet while changing paths. Retransmit as an inner WG handshake
		// would; do not require lossless delivery during roaming.
		until := time.Now().Add(10 * time.Second)
		for time.Now().Before(until) {
			conn.SetDeadline(time.Now().Add(500 * time.Millisecond))
			if err = f.WritePacket([]byte(payload)); err != nil {
				t.Fatalf("UDP roaming send %d failed", rotation)
			}
			got, err = f.ReadPacket()
			if err == nil && string(got) == payload {
				delivered = true
				break
			}
			if err != nil {
				if timeout, ok := err.(net.Error); !ok || !timeout.Timeout() {
					t.Fatalf("UDP roaming receive %d failed", rotation)
				}
			}
		}
		if !delivered {
			t.Fatalf("UDP roaming reply %d did not recover", rotation)
		}
		s.tailcat.mu.Lock()
		flows := len(s.tailcat.flows[nk.Public()])
		s.tailcat.mu.Unlock()
		if flows != 1 {
			t.Fatalf("roaming retained %d flows", flows)
		}
	}
	if _, err = eng.SetEnabled(ctx, result.PeerID, false); err != nil {
		t.Fatal(err)
	}
	conn.SetDeadline(time.Now().Add(500 * time.Millisecond))
	f.WritePacket([]byte("revoked"))
	for {
		packet, readErr := f.ReadPacket()
		if readErr != nil {
			break
		}
		// Roaming retries may leave earlier replies queued. Only a reply to
		// a packet sent after revocation would violate authorization.
		if string(packet) == "revoked" {
			t.Fatal("revoked established flow forwarded new traffic")
		}
	}
	if _, err = eng.SetEnabled(ctx, result.PeerID, true); err != nil {
		t.Fatal(err)
	}
	// Replace the echo sink with real WireGuard. The synthetic LAN address is
	// served behind the WG device, with no host TUN, driver, or router port.
	conn.Close()
	c.Close()
	echo.Close()
	rawServerKey, err := eng.Store().GetSetting(ctx, "server_private_key")
	if err != nil {
		t.Fatal(err)
	}
	serverKey, err := wg.ParseKey(rawServerKey)
	if err != nil {
		t.Fatal(err)
	}
	serverTun, serverLAN, err := netstack.CreateNetTUN([]netip.Addr{netip.MustParseAddr("10.8.0.1"), netip.MustParseAddr("192.168.200.1")}, nil, 1280)
	if err != nil {
		t.Fatal(err)
	}
	serverWG := device.NewDevice(serverTun, &testPortableBind{wgconn.NewDefaultBind()}, device.NewLogger(device.LogLevelSilent, ""))
	defer serverWG.Close()
	psk, err := wg.ParseKey(p.PresharedKey)
	if err != nil {
		t.Fatal(err)
	}
	pub := priv.PublicKey()
	if err = serverWG.IpcSet(fmt.Sprintf("private_key=%x\nlisten_port=%d\npublic_key=%x\npreshared_key=%x\nallowed_ip=%s/32\n", serverKey[:], eng.Config().ListenPort, pub[:], psk[:], p.IPv4)); err != nil {
		t.Fatal(err)
	}
	if err = serverWG.Up(); err != nil {
		t.Fatal(err)
	}
	lanService, err := serverLAN.ListenTCPAddrPort(netip.MustParseAddrPort("192.168.200.1:8080"))
	if err != nil {
		t.Fatal(err)
	}
	defer lanService.Close()
	go func() {
		c, e := lanService.Accept()
		if e != nil {
			return
		}
		defer c.Close()
		io.Copy(c, c)
	}()
	session, err := mobile.ConnectOnPort(result.Address, identity, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	clientTun, clientLAN, err := netstack.CreateNetTUN([]netip.Addr{netip.MustParseAddr(p.IPv4)}, nil, 1280)
	if err != nil {
		t.Fatal(err)
	}
	clientWG := device.NewDevice(clientTun, &testPortableBind{wgconn.NewDefaultBind()}, device.NewLogger(device.LogLevelSilent, ""))
	defer clientWG.Close()
	serverPublic := serverKey.PublicKey()
	if err = clientWG.IpcSet(fmt.Sprintf("private_key=%x\npublic_key=%x\npreshared_key=%x\nendpoint=127.0.0.1:%d\nallowed_ip=10.8.0.0/24\nallowed_ip=192.168.200.0/24\npersistent_keepalive_interval=1\n", priv[:], serverPublic[:], psk[:], session.LocalPort())); err != nil {
		t.Fatal(err)
	}
	if err = clientWG.Up(); err != nil {
		t.Fatal(err)
	}
	lanCtx, lanCancel := context.WithTimeout(ctx, 20*time.Second)
	defer lanCancel()
	lanConn, err := clientLAN.DialContextTCPAddrPort(lanCtx, netip.MustParseAddrPort("192.168.200.1:8080"))
	if err != nil {
		t.Fatal("WireGuard through Tailcat could not reach synthetic LAN", err)
	}
	defer lanConn.Close()
	lanConn.SetDeadline(time.Now().Add(30 * time.Second))
	large := strings.Repeat("VPN20 encrypted LAN traffic ", 200000)
	started := time.Now()
	written := make(chan error, 1)
	go func() {
		_, err := io.Copy(lanConn, strings.NewReader(large))
		written <- err
	}()
	lanReply := make([]byte, len(large))
	if _, err = io.ReadFull(lanConn, lanReply); err != nil || string(lanReply) != large {
		t.Fatal("WireGuard LAN stream corrupted", err)
	}
	if err := <-written; err != nil {
		t.Fatal(err)
	}
	elapsed := time.Since(started)
	t.Logf("real encrypted LAN echo: %d bytes each way in %s, %.2f Mbit/s payload roundtrip (local test network)", len(large), elapsed, float64(2*len(large)*8)/elapsed.Seconds()/1e6)
	expectedPath := "direct"
	if os.Getenv("VPN20_TEST_FORCE_DERP") == "1" {
		expectedPath = "relay"
	}
	actualPath := ""
	for attempt := 0; attempt < 5; attempt++ {
		actualPath = session.Path()
		if actualPath == expectedPath {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if actualPath != expectedPath {
		t.Fatalf("Tailcat path: got %s, want %s", actualPath, expectedPath)
	}
	t.Log("verified Tailcat path:", actualPath)
	session.Close()
	clientWG.Close()
	serverWG.Close()
	if _, err = eng.SetEnabled(ctx, result.PeerID, false); err != nil {
		t.Fatal(err)
	}
	if eng.Store().TailcatAllowed(ctx, nk.Public().String()) {
		t.Fatal("revoked identity retained access")
	}
	if s.tailcat.data.AllowClient(nk.Public()) {
		t.Fatal("revoked identity admitted on reconnect")
	}
	if _, err = mobile.FetchNetworkConfig(result.Address, identity); err == nil {
		t.Fatal("revoked device read network metadata")
	}
}

type testPortableBind struct{ wgconn.Bind }

func TestTailcatIdentitySurvivesRestart(t *testing.T) {
	envknob.Setenv("IN_TS_TEST", "true")
	_, eng := newClient(t)
	dm := integration.RunDERPAndSTUN(t, func(string, ...any) {}, "127.0.0.1")
	for _, name := range []string{"vpn", "enrollment"} {
		b, _ := json.Marshal(tailcatIdentity{Key: key.NewNode(), PSK: tailcat.NewPresharedKey(), Region: dm.Regions[1]})
		if err := eng.Store().SetSetting(t.Context(), "tailcat.identity."+name, string(b)); err != nil {
			t.Fatal(err)
		}
	}
	var originalVPN, originalEnrollment string
	idleIdentity := key.NewNode()
	wgPrivate, err := wg.GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	idlePeer, err := eng.CreatePeer(t.Context(), engine.PeerInput{Name: "Idle device", PublicKey: wgPrivate.PublicKey().String()})
	if err != nil {
		t.Fatal(err)
	}
	if err = eng.Store().BindTailcatDevice(t.Context(), idleIdentity.Public().String(), idlePeer.ID); err != nil {
		t.Fatal(err)
	}
	for attempt := 0; attempt < 2; attempt++ {
		ctx, cancel := context.WithCancel(t.Context())
		s := New(eng.Config(), eng, slog.New(slog.NewTextHandler(io.Discard, nil)))
		s.tailcat = &tailcatRuntime{flows: make(map[key.NodePublic]map[net.Conn]bool)}
		if err := s.startTailcat(ctx); err != nil {
			cancel()
			t.Fatal(err)
		}
		vpn, enrollment := string(s.tailcat.data.TailcatAddr()), string(s.tailcat.enroll.TailcatAddr())
		if attempt == 0 {
			originalVPN, originalEnrollment = vpn, enrollment
			idle := &tailcat.Client{Server: tailcat.Addr(vpn), Key: idleIdentity, Logf: func(string, ...any) {}}
			pingCtx, pingCancel := context.WithTimeout(ctx, 10*time.Second)
			_, err = idle.Ping(pingCtx)
			pingCancel()
			if err != nil {
				idle.Close()
				cancel()
				s.tailcat.close()
				t.Fatal("idle client failed to connect")
			}
			if _, err = eng.SetEnabled(ctx, idlePeer.ID, false); err != nil {
				idle.Close()
				cancel()
				s.tailcat.close()
				t.Fatal(err)
			}
			deadline := time.Now().Add(3 * time.Second)
			for time.Now().Before(deadline) {
				if _, present := s.tailcat.data.Status().Peer[idleIdentity.Public()]; !present {
					break
				}
				time.Sleep(25 * time.Millisecond)
			}
			_, present := s.tailcat.data.Status().Peer[idleIdentity.Public()]
			idle.Close()
			if present {
				cancel()
				s.tailcat.close()
				t.Fatal("idle Tailcat identity survived revocation")
			}
		} else if vpn != originalVPN || enrollment != originalEnrollment {
			cancel()
			s.tailcat.close()
			t.Fatal("Tailcat addresses changed after restart")
		}
		cancel()
		s.tailcat.close()
	}
}
