//go:build !windows && !darwin

// Package netcfg owns everything around the WireGuard interface that is not
// WireGuard itself: IP forwarding, the nftables ruleset that NATs peers to the
// outside world, and the sysctls that keep throughput up.
package netcfg

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// Ruleset renders the nftables script for the given rules. It is a pure
// function so tests can check the output without a kernel.
func Ruleset(r Rules) string {
	table := r.Table
	if table == "" {
		table = "vpn20"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "table inet %s\n", table)
	fmt.Fprintf(&b, "delete table inet %s\n", table)
	fmt.Fprintf(&b, "table inet %s {\n", table)

	fmt.Fprintf(&b, "  chain input {\n")
	fmt.Fprintf(&b, "    type filter hook input priority filter; policy accept;\n")
	if r.Tailcat {
		fmt.Fprintf(&b, "    iifname != \"lo\" udp dport %d drop comment \"Tailcat internal only\"\n", r.ListenPort)
	} else {
		fmt.Fprintf(&b, "    udp dport %d accept comment \"wireguard\"\n", r.ListenPort)
	}
	fmt.Fprintf(&b, "  }\n")

	fmt.Fprintf(&b, "  chain forward {\n")
	fmt.Fprintf(&b, "    type filter hook forward priority filter; policy accept;\n")
	if r.PeerIsolation {
		fmt.Fprintf(&b, "    iifname %q oifname %q drop comment \"peer isolation\"\n", r.Iface, r.Iface)
	}
	if r.ClampMSS {
		fmt.Fprintf(&b, "    iifname %q tcp flags syn tcp option maxseg size set rt mtu comment \"clamp mss\"\n", r.Iface)
		fmt.Fprintf(&b, "    oifname %q tcp flags syn tcp option maxseg size set rt mtu comment \"clamp mss\"\n", r.Iface)
	}
	fmt.Fprintf(&b, "    iifname %q accept\n", r.Iface)
	fmt.Fprintf(&b, "    oifname %q ct state related,established accept\n", r.Iface)
	fmt.Fprintf(&b, "  }\n")

	fmt.Fprintf(&b, "  chain postrouting {\n")
	fmt.Fprintf(&b, "    type nat hook postrouting priority srcnat; policy accept;\n")
	for _, s := range r.Subnets {
		fam := "ip"
		if s.Addr().Is6() {
			fam = "ip6"
		}
		if r.Egress != "" {
			// A LAN on a second NIC may not use the default Internet egress.
			// SNAT private destinations on their actual outgoing interface so
			// LAN hosts need no return route to the VPN subnet. Never NAT
			// peer-to-peer traffic on the tunnel itself.
			if r.Tailcat {
				private := "{ 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16 }"
				if s.Addr().Is6() {
					private = "fc00::/7"
				}
				fmt.Fprintf(&b, "    %s saddr %s %s daddr %s oifname != %q masquerade comment \"VPN20 LAN return path\"\n", fam, s.Masked(), fam, private, r.Iface)
			}
			fmt.Fprintf(&b, "    %s saddr %s oifname %q masquerade\n", fam, s.Masked(), r.Egress)
		} else {
			fmt.Fprintf(&b, "    %s saddr %s oifname != %q masquerade\n", fam, s.Masked(), r.Iface)
		}
	}
	fmt.Fprintf(&b, "  }\n")
	fmt.Fprintf(&b, "}\n")
	return b.String()
}

// Apply loads the ruleset with nft(8).
func Apply(ctx context.Context, r Rules) error {
	return runNFT(ctx, Ruleset(r))
}

// Remove deletes the vpn20 table, ignoring the case where it is already gone.
func Remove(ctx context.Context, table string) error {
	if table == "" {
		table = "vpn20"
	}
	script := fmt.Sprintf("table inet %s\ndelete table inet %s\n", table, table)
	return runNFT(ctx, script)
}

func runNFT(ctx context.Context, script string) error {
	nft, err := exec.LookPath("nft")
	if err != nil {
		return fmt.Errorf("nft is not installed: %w", err)
	}
	cmd := exec.CommandContext(ctx, nft, "-f", "-")
	cmd.Stdin = strings.NewReader(script)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("nft: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return nil
}
