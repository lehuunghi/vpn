//go:build linux

package netcfg

import (
	"context"
	"fmt"
)

// RestrictWireGuard is mandatory even when automatic LAN/NAT rules are off.
// It is installed before the kernel listener is configured. A terminal drop
// prevents an existing host firewall allow rule from enabling direct access.
func RestrictWireGuard(ctx context.Context, name string, port int) error {
	table := "vpn20_transport_" + name
	script := fmt.Sprintf("table inet %q\ndelete table inet %q\ntable inet %q { chain input { type filter hook input priority -10; policy accept; iifname != \"lo\" udp dport %d drop; } }\n", table, table, table, port)
	return runNFT(ctx, script)
}

func RemoveWireGuardRestriction(ctx context.Context, name string) error {
	table := "vpn20_transport_" + name
	return runNFT(ctx, fmt.Sprintf("table inet %q\ndelete table inet %q\n", table, table))
}
