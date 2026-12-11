//go:build (linux && !android) || darwin

package clientapp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lehuunghi/vpn/internal/tailtransport"
	"github.com/lehuunghi/vpn/internal/wg"
	"github.com/tailscale/tailcat"
	"golang.org/x/net/dns/dnsmessage"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun/netstack"
	"tailscale.com/envknob"
	"tailscale.com/tstest/integration"
	"tailscale.com/types/key"
)

// A fresh ordinary process uses OS routes/DNS, without the daemon's physical
// socket bypass. The remote service exists only behind the encrypted tunnel.
func TestUnixProbeHelper(t *testing.T) {
	mode := os.Getenv("VPN20_UNIX_PROBE")
	if mode == "" {
		t.Skip("child process only")
	}
	if mode == "physical" {
		client := &http.Client{Transport: &http.Transport{Proxy: nil}, Timeout: 25 * time.Second}
		response, err := client.Get("https://tailcat.dev/derpmap.json")
		if err != nil {
			t.Fatal("ordinary split Internet/DNS failed", err)
		}
		defer response.Body.Close()
		body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
		if err != nil || response.StatusCode != 200 || !bytes.Contains(body, []byte("Regions")) {
			t.Fatal("ordinary physical HTTPS failed")
		}
		fmt.Println("VPN20_PROBE_OK")
		return
	}
	target := "192.168.250.77:39842"
	if mode == "internet" {
		target = "198.18.250.77:39842"
		ips, e := net.LookupIP(fmt.Sprintf("vpn20-%d.test", time.Now().UnixNano()))
		found := false
		for _, ip := range ips {
			found = found || ip.String() == "198.18.250.77"
		}
		if e != nil || !found {
			t.Fatal("system application DNS did not reach VPN server")
		}
	}
	c, e := net.DialTimeout("tcp", target, 10*time.Second)
	if e != nil {
		t.Fatal("application TCP did not reach VPN service")
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(10 * time.Second))
	payload := bytes.Repeat([]byte("VPN20 native encrypted traffic "), 800)
	if _, e = c.Write(payload); e != nil {
		t.Fatal(e)
	}
	got := make([]byte, len(payload))
	if _, e = io.ReadFull(c, got); e != nil || !bytes.Equal(got, payload) {
		t.Fatal("encrypted service data did not return")
	}
	fmt.Println("VPN20_PROBE_OK")
}

func TestUnixInstalledClientTraffic(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" || os.Getenv("VPN20_UNIX_INSTALLED_TEST") != "1" || os.Geteuid() != 0 {
		t.Skip("installed Client on disposable privileged CI only")
	}
	binary := os.Getenv("VPN20_CLIENT_TEST_BINARY")
	if !filepath.IsAbs(binary) {
		t.Fatal("absolute installed Client binary required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 210*time.Second)
	defer cancel()
	run := func(args ...string) []byte {
		t.Helper()
		b, e := exec.CommandContext(ctx, binary, args...).Output()
		if e != nil {
			if exit, ok := e.(*exec.ExitError); ok {
				t.Fatalf("Client command %s failed: %s", args[0], bytes.TrimSpace(exit.Stderr))
			}
			t.Fatalf("Client command %s failed", args[0])
		}
		return b
	}
	state := func() map[string]any {
		t.Helper()
		var s map[string]any
		if json.Unmarshal(run("status"), &s) != nil {
			t.Fatal("invalid status")
		}
		return s
	}
	if len(state()["servers"].([]any)) != 0 {
		t.Fatal("refusing existing client profiles")
	}
	t.Cleanup(func() { _ = exec.Command(binary, "disconnect").Run() })
	envknob.Setenv("IN_TS_TEST", "true")
	dm := integration.RunDERPAndSTUN(t, func(string, ...any) {}, "127.0.0.1")
	private, e := wg.GeneratePrivateKey()
	if e != nil {
		t.Fatal(e)
	}
	tunnel, lan, e := netstack.CreateNetTUN([]netip.Addr{netip.MustParseAddr("10.254.250.1"), netip.MustParseAddr("192.168.250.77"), netip.MustParseAddr("198.18.250.77"), netip.MustParseAddr("198.18.250.53")}, nil, 1280)
	if e != nil {
		t.Fatal(e)
	}
	server := device.NewDevice(tunnel, wg.NewLoopbackBind(), device.NewLogger(device.LogLevelSilent, ""))
	defer server.Close()
	if e = server.IpcSet(fmt.Sprintf("private_key=%x\nlisten_port=0\n", private[:])); e != nil {
		t.Fatal(e)
	}
	if e = server.Up(); e != nil {
		t.Fatal(e)
	}
	ipc, e := server.IpcGet()
	if e != nil {
		t.Fatal(e)
	}
	port := 0
	for _, line := range strings.Split(ipc, "\n") {
		if strings.HasPrefix(line, "listen_port=") {
			fmt.Sscanf(line, "listen_port=%d", &port)
		}
	}
	if port == 0 {
		t.Fatal("missing loopback port")
	}
	var mu sync.Mutex
	authorized := map[key.NodePublic]bool{}
	tc := &tailcat.Server{Key: key.NewNode(), PresharedKey: tailcat.NewPresharedKey(), Region: dm.Regions[1], Logf: func(string, ...any) {}, AllowClient: func(k key.NodePublic) bool { mu.Lock(); defer mu.Unlock(); return authorized[k] }}
	tc.OnUDP = func(p uint16) func(tailcat.ConnPacketConn) {
		if p != 51820 {
			return nil
		}
		return func(c tailcat.ConnPacketConn) {
			local, e := net.Dial("udp", fmt.Sprintf("127.0.0.1:%d", port))
			if e != nil {
				c.Close()
				return
			}
			tailtransport.Bridge(c, local, func() bool { return true })
		}
	}
	tc.OnTCP = func(port uint16) func(net.Conn) {
		if port != 51823 {
			return nil
		}
		return func(c net.Conn) {
			defer c.Close()
			c.SetDeadline(time.Now().Add(5 * time.Second))
			var request struct{ Version int }
			if json.NewDecoder(io.LimitReader(c, 1024)).Decode(&request) != nil || request.Version != 1 {
				return
			}
			json.NewEncoder(c).Encode(map[string]any{"version": 1, "routes": []string{"10.254.250.1/32", "192.168.250.0/24"}, "dns": "198.18.250.53"})
		}
	}
	if e = tc.StartContext(ctx); e != nil {
		t.Fatal(e)
	}
	defer tc.Close()
	enroll := &tailcat.Server{Key: key.NewNode(), PresharedKey: tailcat.NewPresharedKey(), Region: dm.Regions[1], Logf: func(string, ...any) {}}
	tokens := map[string]bool{"first": true, "second": true, "third": true}
	enroll.OnTCP = func(p uint16) func(net.Conn) {
		if p != 51822 {
			return nil
		}
		return func(c net.Conn) {
			defer c.Close()
			c.SetDeadline(time.Now().Add(15 * time.Second))
			var r struct {
				Token  string `json:"token"`
				Public string `json:"wireGuardPublicKey"`
			}
			if json.NewDecoder(io.LimitReader(c, 8192)).Decode(&r) != nil {
				return
			}
			node, ok := enroll.PeerKey(c.RemoteAddr())
			pub, e := wg.ParseKey(r.Public)
			if !ok || e != nil {
				return
			}
			mu.Lock()
			defer mu.Unlock()
			if !tokens[r.Token] {
				json.NewEncoder(c).Encode(map[string]string{"error": "invalid invitation"})
				return
			}
			tokens[r.Token] = false
			ip := fmt.Sprintf("10.254.250.%d", len(authorized)+2)
			if server.IpcSet(fmt.Sprintf("public_key=%x\nallowed_ip=%s/32\n", pub[:], ip)) != nil {
				return
			}
			authorized[node] = true
			config := fmt.Sprintf("[Interface]\nAddress = %s/32\nDNS = 198.18.250.53\nMTU = 1280\n[Peer]\nPublicKey = %s\nAllowedIPs = 10.254.250.1/32\nEndpoint = 127.0.0.1:51830\nPersistentKeepalive = 2\n", ip, private.PublicKey().String())
			json.NewEncoder(c).Encode(map[string]any{"version": 1, "peerId": "fixture", "address": string(tc.TailcatAddr()), "config": config, "dns": "198.18.250.53"})
		}
	}
	if e = enroll.StartContext(ctx); e != nil {
		t.Fatal(e)
	}
	defer enroll.Close()
	invite := func(token string) string {
		t.Helper()
		p := filepath.Join(t.TempDir(), "invite.json")
		b, _ := json.Marshal(map[string]any{"version": 1, "platform": "client", "token": token, "address": string(enroll.TailcatAddr()), "expiresAt": time.Now().Add(10 * time.Minute)})
		if e := os.WriteFile(p, b, 0600); e != nil {
			t.Fatal(e)
		}
		return p
	}
	for _, target := range []string{"192.168.250.77:39842", "198.18.250.77:39842"} {
		listener, e := lan.ListenTCPAddrPort(netip.MustParseAddrPort(target))
		if e != nil {
			t.Fatal(e)
		}
		defer listener.Close()
		go func() {
			for {
				c, e := listener.Accept()
				if e != nil {
					return
				}
				go func(c net.Conn) { defer c.Close(); _, _ = io.Copy(c, c) }(c)
			}
		}()
	}
	dns, e := lan.ListenUDPAddrPort(netip.MustParseAddrPort("198.18.250.53:53"))
	if e != nil {
		t.Fatal(e)
	}
	defer dns.Close()
	var queries atomic.Int64
	go func() {
		b := make([]byte, 4096)
		for {
			n, from, e := dns.ReadFrom(b)
			if e != nil {
				return
			}
			var parser dnsmessage.Parser
			h, e := parser.Start(b[:n])
			if e != nil {
				continue
			}
			q, e := parser.Question()
			if e != nil {
				continue
			}
			builder := dnsmessage.NewBuilder(nil, dnsmessage.Header{ID: h.ID, Response: true, RecursionDesired: h.RecursionDesired, RecursionAvailable: true})
			builder.StartQuestions()
			builder.Question(q)
			builder.StartAnswers()
			if q.Type == dnsmessage.TypeA {
				builder.AResource(dnsmessage.ResourceHeader{Name: q.Name, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET, TTL: 1}, dnsmessage.AResource{A: [4]byte{198, 18, 250, 77}})
			}
			answer, e := builder.Finish()
			if e == nil {
				queries.Add(1)
				dns.WriteTo(answer, from)
			}
		}
	}()
	probe := func(mode string) {
		t.Helper()
		command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestUnixProbeHelper$")
		command.Env = append(os.Environ(), "VPN20_UNIX_PROBE="+mode)
		out, e := command.CombinedOutput()
		if e != nil || !bytes.Contains(out, []byte("VPN20_PROBE_OK")) {
			t.Fatalf("ordinary application %s probe failed: %s", mode, out)
		}
	}
	connected := func(id string) {
		t.Helper()
		until := time.Now().Add(30 * time.Second)
		for time.Now().Before(until) {
			s := state()
			if s["connected"] == true && s["active"] == id {
				return
			}
			time.Sleep(300 * time.Millisecond)
		}
		t.Fatal("installed daemon did not complete WireGuard handshake")
	}
	run("pair", invite("first"), "First")
	run("check") // establish physical HTTPS also works before VPN routes exist.
	first := state()["selected"].(string)
	run("connect", first, "--internet=false")
	connected(first)
	probe("lan")
	probe("physical")
	run("connect", first, "--internet=true")
	connected(first)
	probe("internet")
	if queries.Load() == 0 {
		t.Fatal("VPN server received no DNS")
	}
	run("check")
	run("pair", invite("second"), "Second")
	second := state()["selected"].(string)
	if state()["active"] != first {
		t.Fatal("enrollment changed active VPN")
	}
	run("remove", second)
	probe("internet")
	run("pair", invite("third"), "Third")
	third := state()["selected"].(string)
	run("connect", third, "--internet=false")
	connected(third)
	probe("lan")
	probe("physical")
	untilRemembered := time.Now().Add(12 * time.Second)
	for state()["lastConnected"] != third && time.Now().Before(untilRemembered) {
		time.Sleep(300 * time.Millisecond)
	}
	if state()["lastConnected"] != third {
		t.Fatal("background daemon did not remember successful Server")
	}
	restartService := func() {
		t.Helper()
		var command *exec.Cmd
		if runtime.GOOS == "darwin" {
			command = exec.CommandContext(ctx, "launchctl", "kickstart", "-k", "system/com.tn20.vpn20.client")
		} else {
			command = exec.CommandContext(ctx, "systemctl", "restart", "vpn20-client")
		}
		if command.Run() != nil {
			t.Fatal("restart installed service")
		}
		deadline := time.Now().Add(20 * time.Second)
		for time.Now().Before(deadline) {
			if _, e := exec.CommandContext(ctx, binary, "status").Output(); e == nil {
				return
			}
			time.Sleep(300 * time.Millisecond)
		}
		t.Fatal("service did not restart")
	}
	restartService()
	connected(third)
	probe("lan")
	run("remove", third)
	s := state()
	if s["active"] != "" || s["connected"] != false || len(s["servers"].([]any)) != 1 {
		t.Fatal("active removal changed another profile or kept VPN")
	}
	restartService()
	time.Sleep(2 * time.Second)
	s = state()
	if s["active"] != "" || s["connected"] != false {
		t.Fatal("deleted server caused auto-switch on restart")
	}
	run("check") // physical default route and DNS must survive teardown/recovery.
	run("autostart", "false")
	t.Log("PASS: installed Unix service, encrypted LAN, Internet/DNS, physical HTTPS bootstrap, profile switching/deletion, restart without auto-switch")
}
