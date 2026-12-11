//go:build windows

package main

import (
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lehuunghi/vpn/internal/wg"
)

func testProfile(t *testing.T) profile {
	t.Helper()
	private, _ := wg.GeneratePrivateKey()
	server, _ := wg.GeneratePrivateKey()
	return profile{Address: "unchanged-server", Identity: "unchanged-identity", Config: fmt.Sprintf("[Interface]\nPrivateKey = %s\nAddress = 10.8.0.2/32\nMTU = 1280\n[Peer]\nPublicKey = %s\nAllowedIPs = 10.8.0.0/24\nEndpoint = 127.0.0.1:51830\nPersistentKeepalive = 25\n", private.String(), server.PublicKey().String())}
}

func TestConnectionModesPreserveBaseProfile(t *testing.T) {
	p := testProfile(t)
	base := p.Config
	split, err := effectiveConfig(p)
	if err != nil {
		t.Fatal(err)
	}
	p.LocalLAN = "192.168.88.66/24, 192.168.88.0/24"
	lan, err := effectiveConfig(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(lan.Peers[0].AllowedIPs) != 2 || lan.Peers[0].AllowedIPs[1].String() != "192.168.88.0/24" {
		t.Fatal("LAN route not normalized/merged")
	}
	p.Internet = true
	full, err := effectiveConfig(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, address := range []string{"1.1.1.1", "198.18.203.77", "192.168.88.77", "2606:4700:4700::1111"} {
		covered := false
		for _, route := range full.Peers[0].AllowedIPs {
			if route.Contains(netip.MustParseAddr(address)) {
				covered = true
			}
			if route.Bits() == 0 {
				t.Fatal("/0 would block Tailcat's separate process")
			}
		}
		if !covered {
			t.Fatalf("destination %s is outside full tunnel", address)
		}
	}
	if len(full.Interface.Addresses) != 2 || len(full.Interface.DNS) == 0 {
		t.Fatal("full tunnel family/DNS missing")
	}
	if full.Interface.PrivateKey != split.Interface.PrivateKey || full.Peers[0].PublicKey != split.Peers[0].PublicKey || p.Config != base {
		t.Fatal("mode switch changed base profile or keys")
	}
	p.Internet = false
	again, err := effectiveConfig(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Interface.Addresses) != 1 || len(again.Interface.DNS) != 0 || len(again.Peers[0].AllowedIPs) != 2 {
		t.Fatal("split mode retained full-tunnel addresses/DNS/routes")
	}
	p.LocalLAN = "0.0.0.0/0"
	if _, err := effectiveConfig(p); err == nil {
		t.Fatal("Internet route accepted as LAN")
	}
	p.LocalLAN = ""
	p.Config = strings.ReplaceAll(base, "127.0.0.1", "198.51.100.1")
	if _, err := effectiveConfig(p); err == nil {
		t.Fatal("direct WireGuard endpoint accepted")
	}
}

func TestLANValidationAndExplicitOptions(t *testing.T) {
	for _, invalid := range []string{"8.8.8.8/32", "192.168.0.0/8", "::/0", "192.168.88.1,", "10.1.2.3/33"} {
		if _, err := normalizeLAN(invalid); err == nil {
			t.Fatalf("unsafe LAN %s", invalid)
		}
	}
	if got, err := normalizeLAN("192.168.88.77,10.2.3.4/8"); err != nil || got != "192.168.88.77/32, 10.0.0.0/8" {
		t.Fatal("host/prefix normalization failed")
	}
	none, err := parseConnectOptions(nil)
	if err != nil || none.internet != nil {
		t.Fatal("plain connect must retain saved preferences")
	}
	off, err := parseConnectOptions([]string{"--internet=false"})
	if err != nil || off.internet == nil || *off.internet {
		t.Fatal("explicit Internet off lost")
	}
	if _, err := parseConnectOptions([]string{"--lan=192.168.88.0/24"}); err == nil {
		t.Fatal("removed client LAN option was accepted")
	}
}

func TestLegacyInlineDNSAndFullRoutesRemovedInSplit(t *testing.T) {
	p := testProfile(t)
	p.Config = strings.Replace(p.Config, "Address = 10.8.0.2/32", "Address = 10.8.0.2/32, fd00:5650:4e32:ffff::a08:2/128\nDNS = 198.18.200.53, corp.test", 1)
	p.Config = strings.Replace(p.Config, "AllowedIPs = 10.8.0.0/24", "AllowedIPs = 10.8.0.0/24, 192.168.0.0/21, 0.0.0.0/0, ::/0, 0.0.0.0/1, 128.0.0.0/1, ::/1, 8000::/1", 1)
	before := p
	split, err := effectiveConfig(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(split.Interface.DNS) != 0 || len(split.Interface.DNSSearch) != 0 || len(split.Interface.Addresses) != 1 || len(split.Peers[0].AllowedIPs) != 2 {
		t.Fatal("legacy full mode contaminated split")
	}
	if !split.Peers[0].AllowedIPs[1].Contains(netip.MustParseAddr("192.168.7.77")) {
		t.Fatal("server LAN removed")
	}
	if p != before {
		t.Fatal("stored profile/keys changed")
	}
	p.Internet = true
	full, err := effectiveConfig(p)
	if err != nil || len(full.Interface.Addresses) != 2 || len(full.Interface.DNS) != 1 {
		t.Fatal("legacy full mode failed", err)
	}
}

func TestStartupChoiceAndTaskOwnership(t *testing.T) {
	previous := clientDataDirectory
	dir := t.TempDir()
	clientDataDirectory = func() string { return dir }
	defer func() { clientDataDirectory = previous }()
	if !startupEnabled() {
		t.Fatal("legacy automatic startup was disabled")
	}
	if err := atomicPrivateFile(filepath.Join(dir, "startup.json"), []byte(`{"enabled":false}`)); err != nil {
		t.Fatal(err)
	}
	if startupEnabled() {
		t.Fatal("disabled startup was not preserved")
	}
	os.WriteFile(filepath.Join(dir, "startup.json"), []byte(`{"enabled":true}`), 0600)
	if !startupEnabled() {
		t.Fatal("enabled startup was not preserved")
	}
	program := `C:\Program Files\VPN20 & Việt Nam\vpn20-client-ui.exe`
	text := scheduledTaskXML("S-1-5-21-1234-1001", program)
	for _, data := range [][]byte{[]byte(text), encodeTaskXML(text)} {
		if !taskOwned(data, program) {
			t.Fatal("own Unicode task not recognized")
		}
		if taskOwned(data, `C:\Other\program.exe`) {
			t.Fatal("foreign task accepted")
		}
	}
	if taskOwned([]byte(strings.Replace(text, "--startup", "--other", 1)), program) {
		t.Fatal("foreign task arguments accepted")
	}
}
