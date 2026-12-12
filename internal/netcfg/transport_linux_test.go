//go:build linux

package netcfg

import (
	"net/netip"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

func TestWireGuardRestrictionIdentifiers(t *testing.T) {
	identifier := regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	seen := map[string]bool{}
	for _, name := range []string{"wg0", "wg-0", "wg_0", "wg.0", "wg\"0"} {
		table := transportTable(name)
		if !identifier.MatchString(table) || seen[table] {
			t.Fatalf("unsafe or colliding table identifier for %q", name)
		}
		seen[table] = true
		script := transportRules(name, 51820)
		if !strings.Contains(script, `iifname != "lo" udp dport 51820 drop`) || strings.Contains(script, "dport 51820 accept") {
			t.Fatal("WireGuard direct ingress is not denied")
		}
	}
}

func TestWireGuardRestrictionNFTSyntax(t *testing.T) {
	if os.Getenv("VPN20_NFT_INTEGRATION") != "1" {
		t.Skip("requires nftables on a disposable elevated Linux runner")
	}
	for _, name := range []string{"wg0", "wg-0"} {
		command := exec.Command("nft", "-c", "-f", "-")
		command.Stdin = strings.NewReader(transportRules(name, 51820))
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("actual nftables rejected transport guard: %v\n%s", err, output)
		}
	}
	command := exec.Command("nft", "-c", "-f", "-")
	command.Stdin = strings.NewReader(Ruleset(Rules{Tailcat: true, Iface: "wg0", Egress: "wan0", ListenPort: 51820,
		Subnets:       []netip.Prefix{netip.MustParsePrefix("10.8.0.0/24"), netip.MustParsePrefix("fd42::/64")},
		PeerIsolation: true, ClampMSS: true}))
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("actual nftables rejected LAN return path: %v\n%s", err, output)
	}
}
