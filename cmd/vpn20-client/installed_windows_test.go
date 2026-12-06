//go:build windows

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lehuunghi/vpn/internal/tailtransport"
	"github.com/lehuunghi/vpn/internal/wg"
	"github.com/tailscale/tailcat"
	wgconn "golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun/netstack"
	"tailscale.com/envknob"
	"tailscale.com/tstest/integration"
	"tailscale.com/types/key"
)

type installedTestBind struct{ wgconn.Bind }

// Runs only after setup on an otherwise disposable GitHub Windows runner.
// The installed SCM bridge and official packaged WireGuard runtime exchange
// real encrypted traffic with a synthetic LAN; no physical LAN is modified.
func TestInstalledClientEncryptedTraffic(t *testing.T) {
	if os.Getenv("VPN20_CLIENT_INSTALLED_TEST") != "1" || os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("requires installed Client on disposable Windows CI")
	}
	if _, err := os.Stat(filepath.Join(dataDir(), "device.dpapi")); !os.IsNotExist(err) {
		t.Fatal("refusing to overwrite an existing device identity")
	}
	exe := filepath.Join(os.Getenv("ProgramFiles"), "VPN20Client", "vpn20-client.exe")
	if _, err := os.Stat(exe); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Second)
	defer cancel()
	run := func(verb string, args ...string) error {
		return exec.CommandContext(ctx, exe, append([]string{verb}, args...)...).Run()
	}
	t.Cleanup(func() { _ = exec.Command(exe, "disconnect").Run() })
	envknob.Setenv("IN_TS_TEST", "true")
	dm := integration.RunDERPAndSTUN(t, func(string, ...any) {}, "127.0.0.1")
	serverKey, err := wg.GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	tun, lan, err := netstack.CreateNetTUN([]netip.Addr{netip.MustParseAddr("10.254.248.1")}, nil, 1280)
	if err != nil {
		t.Fatal(err)
	}
	d := device.NewDevice(tun, &installedTestBind{wgconn.NewDefaultBind()}, device.NewLogger(device.LogLevelSilent, ""))
	defer d.Close()
	if err = d.IpcSet(fmt.Sprintf("private_key=%x\nlisten_port=0\n", serverKey[:])); err != nil {
		t.Fatal(err)
	}
	if err = d.Up(); err != nil {
		t.Fatal(err)
	}
	ipc, err := d.IpcGet()
	if err != nil {
		t.Fatal(err)
	}
	port := 0
	for _, line := range strings.Split(ipc, "\n") {
		if strings.HasPrefix(line, "listen_port=") {
			port, _ = strconv.Atoi(strings.TrimPrefix(line, "listen_port="))
		}
	}
	if port == 0 {
		t.Fatal("server UDP port missing")
	}
	var authMu sync.Mutex
	authorized := map[key.NodePublic]bool{}
	tc := &tailcat.Server{Key: key.NewNode(), PresharedKey: tailcat.NewPresharedKey(), Region: dm.Regions[1], Logf: func(string, ...any) {}, AllowClient: func(k key.NodePublic) bool { authMu.Lock(); defer authMu.Unlock(); return authorized[k] }}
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
	if err = tc.StartContext(ctx); err != nil {
		t.Fatal(err)
	}
	defer tc.Close()
	// Exercise the installed pair command rather than hand-writing its files.
	// Registration has its own Tailcat identity, just as production does.
	enroll := &tailcat.Server{Key: key.NewNode(), PresharedKey: tailcat.NewPresharedKey(), Region: dm.Regions[1], Logf: func(string, ...any) {}}
	tokens := map[string]bool{"first": true, "replacement": true}
	enroll.OnTCP = func(port uint16) func(net.Conn) {
		if port != 51822 {
			return nil
		}
		return func(c net.Conn) {
			defer c.Close()
			c.SetDeadline(time.Now().Add(15 * time.Second))
			var request struct {
				Token  string `json:"token"`
				Public string `json:"wireGuardPublicKey"`
			}
			if json.NewDecoder(io.LimitReader(c, 8192)).Decode(&request) != nil {
				return
			}
			node, ok := enroll.PeerKey(c.RemoteAddr())
			pub, e := wg.ParseKey(request.Public)
			if !ok || e != nil {
				return
			}
			authMu.Lock()
			defer authMu.Unlock()
			if !tokens[request.Token] {
				json.NewEncoder(c).Encode(map[string]string{"error": "invalid invitation"})
				return
			}
			tokens[request.Token] = false
			if d.IpcSet(fmt.Sprintf("replace_peers=true\npublic_key=%x\nallowed_ip=10.254.248.2/32\n", pub[:])) != nil {
				return
			}
			authorized[node] = true
			conf := fmt.Sprintf("[Interface]\nAddress = 10.254.248.2/32\nMTU = 1280\n[Peer]\nPublicKey = %s\nAllowedIPs = 10.254.248.1/32\nEndpoint = 127.0.0.1:51830\nPersistentKeepalive = 2\n", serverKey.PublicKey().String())
			json.NewEncoder(c).Encode(map[string]any{"version": 1, "peerId": "fixture", "address": string(tc.TailcatAddr()), "config": conf})
		}
	}
	if err = enroll.StartContext(ctx); err != nil {
		t.Fatal(err)
	}
	defer enroll.Close()
	invite := func(token string) string {
		path := filepath.Join(t.TempDir(), "invite.json")
		b, _ := json.Marshal(map[string]any{"version": 1, "platform": "client", "token": token, "address": string(enroll.TailcatAddr()), "expiresAt": time.Now().Add(10 * time.Minute)})
		if err := os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	listener, err := lan.ListenTCPAddrPort(netip.MustParseAddrPort("10.254.248.1:39841"))
	if err != nil {
		t.Fatal(err)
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
	firstInvite := invite("first")
	if err = run("pair", firstInvite); err != nil {
		t.Fatal("installed enrollment failed", err)
	}
	if err = run("connect"); err != nil {
		t.Fatal("installed connect failed", err)
	}
	assertTraffic := func() {
		var stream net.Conn
		deadline := time.Now().Add(45 * time.Second)
		for time.Now().Before(deadline) {
			dialCtx, stop := context.WithTimeout(ctx, 4*time.Second)
			stream, err = (&net.Dialer{}).DialContext(dialCtx, "tcp", "10.254.248.1:39841")
			stop()
			if err == nil {
				break
			}
			time.Sleep(300 * time.Millisecond)
		}
		if err != nil {
			t.Fatal("installed WireGuard/Tailcat could not reach synthetic LAN", err)
		}
		defer stream.Close()
		stream.SetDeadline(time.Now().Add(10 * time.Second))
		want := bytes.Repeat([]byte("VPN20 installed Windows traffic "), 500)
		if _, err = stream.Write(want); err != nil {
			t.Fatal(err)
		}
		got := make([]byte, len(want))
		if _, err = io.ReadFull(stream, got); err != nil || !bytes.Equal(got, want) {
			t.Fatal("installed encrypted LAN traffic failed", err)
		}
		t.Log("Installed SCM bridge + official WireGuard tunnel passed encrypted LAN stream")
	}
	assertTraffic()
	old, err := readProfile()
	if err != nil {
		t.Fatal(err)
	}
	if run("pair", firstInvite) == nil {
		t.Fatal("reused invitation accepted")
	}
	current, err := readProfile()
	if err != nil || current.Identity != old.Identity {
		t.Fatal("failed enrollment destroyed working profile")
	}
	if err = run("pair", invite("replacement")); err != nil {
		t.Fatal("installed re-pair failed", err)
	}
	current, err = readProfile()
	if err != nil || current.Identity == old.Identity {
		t.Fatal("re-pair did not replace identity")
	}
	if err = run("connect"); err != nil {
		t.Fatal("reconnect after re-pair failed", err)
	}
	assertTraffic()
	if err = run("disconnect"); err != nil {
		t.Fatal("installed disconnect failed", err)
	}
}
