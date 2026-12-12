//go:build (linux && !android) || darwin

package clientnet

import (
	"github.com/lehuunghi/vpn/internal/clientprofile"
	"golang.zx2c4.com/wireguard/tun"
	"net/netip"
	"os"
	"testing"
)

func TestRejectedCommandDoesNotUndoExistingResource(t *testing.T) {
	n := &Network{Dir: t.TempDir()}
	if err := n.Apply("false", nil, Command{"must-not-run", nil}); err == nil {
		t.Fatal("expected rejection")
	}
	if len(n.undo) != 0 {
		t.Fatal("rejected command left destructive undo")
	}
	if err := n.Recover(); err != nil {
		t.Fatal("recovery attempted rejected command undo", err)
	}
}

func TestNativeRoutesAndCleanup(t *testing.T) {
	if os.Getenv("VPN20_CLIENT_NETWORK_INTEGRATION") != "1" {
		t.Skip("set VPN20_CLIENT_NETWORK_INTEGRATION=1 on a disposable Linux/macOS runner as root")
	}
	n := &Network{Dir: t.TempDir()}
	defer n.Close()
	device, e := tun.CreateTUN(TUNName(), 1280)
	if e != nil {
		t.Fatal(e)
	}
	defer device.Close()
	iface, e := device.Name()
	if e != nil {
		t.Fatal(e)
	}
	cfg := clientprofile.TunnelConfig{Addresses: []netip.Prefix{netip.MustParsePrefix("10.254.253.2/32")}, Routes: []netip.Prefix{netip.MustParsePrefix("10.254.253.0/24")}}
	if e = n.Configure(iface, cfg); e != nil {
		t.Fatal(e)
	}
	if len(n.undo) == 0 {
		t.Fatal("no network recovery journal")
	}
	if e = n.Close(); e != nil {
		t.Fatal(e)
	}
	if len(n.undo) != 0 {
		t.Fatal("network recovery incomplete")
	}
}
