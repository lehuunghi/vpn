//go:build windows

package main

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
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lehuunghi/vpn/internal/tailtransport"
	"github.com/lehuunghi/vpn/internal/wg"
	"github.com/tailscale/tailcat"
	"golang.org/x/net/dns/dnsmessage"
	"golang.org/x/sys/windows/svc/mgr"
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
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	defer cancel()
	run := func(verb string, args ...string) error {
		return exec.CommandContext(ctx, exe, append([]string{verb}, args...)...).Run()
	}
	remembered := func(id string) {
		deadline := time.Now().Add(12 * time.Second)
		for time.Now().Before(deadline) {
			if c, e := readCollection(); e == nil && c.LastConnected == id {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
		t.Fatal("background service did not remember successful server without GUI/status polling")
	}
	t.Cleanup(func() { _ = exec.Command(exe, "disconnect").Run() })
	envknob.Setenv("IN_TS_TEST", "true")
	dm := integration.RunDERPAndSTUN(t, func(string, ...any) {}, "127.0.0.1")
	serverKey, err := wg.GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	tun, lan, err := netstack.CreateNetTUN([]netip.Addr{netip.MustParseAddr("10.254.248.1"), netip.MustParseAddr("192.168.203.77"), netip.MustParseAddr("198.18.203.77"), netip.MustParseAddr("198.18.203.53")}, nil, 1280)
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
			json.NewEncoder(c).Encode(map[string]any{"version": 1, "routes": []string{"10.254.248.1/32", "192.168.203.0/24"}, "dns": "198.18.203.53"})
		}
	}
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
	tokens := map[string]bool{"first": true, "replacement": true, "third": true}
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
			// Production allocates a distinct address per enrolled device.
			// Keep the previous peer alive to verify add-server preserves traffic.
			clientIP := fmt.Sprintf("10.254.248.%d", len(authorized)+2)
			if d.IpcSet(fmt.Sprintf("public_key=%x\nreplace_allowed_ips=true\nallowed_ip=%s/32\n", pub[:], clientIP)) != nil {
				return
			}
			authorized[node] = true
			conf := fmt.Sprintf("[Interface]\nAddress = %s/32\nDNS = 198.18.203.53, corp.test\nMTU = 1280\n[Peer]\nPublicKey = %s\nAllowedIPs = 10.254.248.1/32\nEndpoint = 127.0.0.1:51830\nPersistentKeepalive = 2\n", clientIP, serverKey.PublicKey().String())
			json.NewEncoder(c).Encode(map[string]any{"version": 1, "peerId": "fixture", "address": string(tc.TailcatAddr()), "config": conf, "dns": "198.18.203.53"})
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
	for _, address := range []string{"10.254.248.1:39841", "192.168.203.77:39841", "198.18.203.77:39841"} {
		listener, err := lan.ListenTCPAddrPort(netip.MustParseAddrPort(address))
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
	}
	dns, err := lan.ListenUDPAddrPort(netip.MustParseAddrPort("198.18.203.53:53"))
	if err != nil {
		t.Fatal(err)
	}
	defer dns.Close()
	var dnsQueries atomic.Int64
	go func() {
		buf := make([]byte, 4096)
		for {
			n, from, err := dns.ReadFrom(buf)
			if err != nil {
				return
			}
			var parser dnsmessage.Parser
			header, err := parser.Start(buf[:n])
			if err != nil {
				continue
			}
			question, err := parser.Question()
			if err != nil {
				continue
			}
			builder := dnsmessage.NewBuilder(nil, dnsmessage.Header{ID: header.ID, Response: true, RecursionDesired: header.RecursionDesired, RecursionAvailable: true})
			builder.StartQuestions()
			builder.Question(question)
			builder.StartAnswers()
			if question.Type == dnsmessage.TypeA {
				builder.AResource(dnsmessage.ResourceHeader{Name: question.Name, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET, TTL: 30}, dnsmessage.AResource{A: [4]byte{198, 18, 203, 77}})
			}
			response, err := builder.Finish()
			if err == nil {
				dnsQueries.Add(1)
				_, _ = dns.WriteTo(response, from)
			}
		}
	}()
	firstInvite := invite("first")
	if err = run("pair", firstInvite); err != nil {
		t.Fatal("installed enrollment failed", err)
	}
	if err = run("connect"); err != nil {
		t.Fatal("installed connect failed", err)
	}
	assertTraffic := func(target string) {
		var stream net.Conn
		deadline := time.Now().Add(45 * time.Second)
		for time.Now().Before(deadline) {
			dialCtx, stop := context.WithTimeout(ctx, 4*time.Second)
			stream, err = (&net.Dialer{}).DialContext(dialCtx, "tcp", target)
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
	assertTraffic("10.254.248.1:39841")
	old, err := readProfile()
	if err != nil {
		t.Fatal(err)
	}
	remembered(old.ID)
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
	collection, err := readCollection()
	if err != nil || len(collection.Servers) != 2 || collection.Active != old.ID {
		t.Fatal("adding a server changed the active identity", err)
	}
	assertTraffic("10.254.248.1:39841")
	if err = run("connect"); err != nil {
		t.Fatal("reconnect after re-pair failed", err)
	}
	assertTraffic("10.254.248.1:39841")
	// Edit an existing profile rather than requiring another enrollment for LAN.
	remembered(current.ID)
	// The server supplies LAN routes; there is no client --lan editor.
	assertTraffic("192.168.203.77:39841")
	base, err := readProfile()
	if err != nil {
		t.Fatal(err)
	}
	if err = run("connect", "--internet=true"); err != nil {
		t.Fatal("Internet mode failed", err)
	}
	assertTraffic("198.18.203.77:39841")
	current, err = readProfile()
	if err != nil || current.Config != base.Config || current.Identity != base.Identity || !current.Internet {
		t.Fatal("Internet mode changed base configuration/identity")
	}
	powershell := func(script string) error {
		return hiddenCommand(ctx, filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", script).Run()
	}
	if err = powershell(`$ErrorActionPreference='Stop'; foreach($ip in @('1.1.1.1','2606:4700:4700::1111')) { $route=Find-NetRoute -RemoteIPAddress $ip | Where-Object {$_.DestinationPrefix}; if($route.InterfaceAlias -ne 'VPN20Client'){throw 'Full mode escaped VPN interface'} }`); err != nil {
		t.Fatal("IPv4/IPv6 routing outside full tunnel", err)
	}
	// This transport uses the same physical-socket hooks as the installed
	// service. A fresh HTTPS connection must bootstrap while /1 routes and
	// the remote VPN-only DNS are already installed.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	defer transport.CloseIdleConnections()
	httpClient := &http.Client{Transport: transport, Timeout: 20 * time.Second}
	response, err := httpClient.Get("https://tailcat.dev/derpmap.json")
	if err != nil {
		t.Fatal("underlay HTTPS/DNS bootstrap recursed into full VPN")
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 1<<20))
	response.Body.Close()
	if response.StatusCode != 200 {
		t.Fatal("underlay HTTPS bootstrap status", response.StatusCode)
	}
	name := fmt.Sprintf("vpn20-%d.test", time.Now().UnixNano())
	if err = powershell(`$ErrorActionPreference='Stop'; $found=Resolve-DnsName -Name '` + name + `' -Type A -DnsOnly -NoHostsFile | Where-Object IPAddress -eq '198.18.203.77'; if(!$found){throw 'VPN DNS response missing'}`); err != nil || dnsQueries.Load() == 0 {
		t.Fatal("Windows application DNS did not travel through VPN", err)
	}
	// Disabling startup must neither stop an active tunnel nor lose its
	// stream. Re-enabling creates only the owned logon task and SCM entries.
	keep, err := net.DialTimeout("tcp", "10.254.248.1:39841", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer keep.Close()
	exchange := func() {
		keep.SetDeadline(time.Now().Add(5 * time.Second))
		if _, err := keep.Write([]byte("alive")); err != nil {
			t.Fatal(err)
		}
		b := make([]byte, 5)
		if _, err := io.ReadFull(keep, b); err != nil || string(b) != "alive" {
			t.Fatal("startup toggle interrupted VPN", err)
		}
	}
	for _, value := range []string{"false", "true"} {
		if err = run("autostart", value); err != nil {
			t.Fatal("startup choice failed", err)
		}
		exchange()
	}
	if err = run("pair", invite("third")); err != nil {
		t.Fatal(err)
	}
	third, err := readProfile()
	if err != nil {
		t.Fatal(err)
	}
	exchange()
	if err = run("remove", third.ID); err != nil {
		t.Fatal("remove inactive server", err)
	}
	exchange()
	keep.Close()
	if err = run("select", old.ID); err != nil {
		t.Fatal(err)
	}
	// A real SCM start with no extra arguments simulates the boot entry.
	if err = run("disconnect"); err != nil {
		t.Fatal(err)
	}
	m, err := mgr.Connect()
	if err != nil {
		t.Fatal(err)
	}
	bridge, err := m.OpenService(serviceName)
	if err != nil {
		m.Disconnect()
		t.Fatal(err)
	}
	err = bridge.Start()
	bridge.Close()
	m.Disconnect()
	if err != nil {
		t.Fatal("SCM boot start failed", err)
	}
	assertTraffic("198.18.203.77:39841")
	if err = run("select", base.ID); err != nil {
		t.Fatal(err)
	}
	if err = run("connect", "--internet=false"); err != nil {
		t.Fatal("return to split tunnel failed", err)
	}
	assertTraffic("192.168.203.77:39841")
	if err = powershell(`$route=Find-NetRoute -RemoteIPAddress 1.1.1.1 | Where-Object {$_.DestinationPrefix}; if($route.InterfaceAlias -eq 'VPN20Client'){throw 'Internet route left behind after split mode'}`); err != nil {
		t.Fatal("full routes survived split mode", err)
	}
	// A new PowerShell process has none of the bridge's protected sockets or
	// resolver overrides. LAN and ordinary HTTPS/DNS must work simultaneously.
	if err = powershell(`$ErrorActionPreference='Stop'; $dns=Get-DnsClientServerAddress -InterfaceAlias VPN20Client; if($dns.ServerAddresses -contains '198.18.203.53'){throw 'Split retained server DNS'}; $r=Invoke-WebRequest -UseBasicParsing -TimeoutSec 25 -Uri 'https://tailcat.dev/derpmap.json'; if($r.StatusCode -ne 200 -or $r.Content -notmatch 'Regions'){throw 'Physical Internet/DNS failed'}`); err != nil {
		t.Fatal("split ordinary application Internet/DNS failed", err)
	}
	assertTraffic("192.168.203.77:39841")
	if err = run("remove", base.ID); err != nil {
		t.Fatal("remove active server", err)
	}
	if _, err = os.Stat(configPath()); !os.IsNotExist(err) {
		t.Fatal("deleted server left a tunnel config")
	}
	if _, err = readResumeProfile(); !os.IsNotExist(err) {
		t.Fatal("deleted server left automatic resume enabled")
	}
	manager, err := mgr.Connect()
	if err != nil {
		t.Fatal(err)
	}
	service, err := manager.OpenService(serviceName)
	if err != nil {
		manager.Disconnect()
		t.Fatal(err)
	}
	err = service.Start()
	service.Close()
	manager.Disconnect()
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Second)
	output, err := exec.CommandContext(ctx, exe, "status").Output()
	if err != nil {
		t.Fatal(err)
	}
	var afterRemoval map[string]any
	if json.Unmarshal(output, &afterRemoval) != nil || afterRemoval["wireguardRunning"] != false || afterRemoval["connected"] != false {
		t.Fatal("removal reconnected another server at boot")
	}
	if err = run("autostart", "false"); err != nil {
		t.Fatal(err)
	}
	if startupEnabled() {
		t.Fatal("disabled startup was not saved")
	}
	if err = run("disconnect"); err != nil {
		t.Fatal("installed disconnect failed", err)
	}
}
