//go:build linux

package netcfg

import (
	"context"
	"encoding/hex"
	"fmt"
)

// RestrictWireGuard is mandatory even when automatic LAN/NAT rules are off.
// It is installed before the kernel listener is configured. A terminal drop
// prevents an existing host firewall allow rule from enabling direct access.
func transportTable(name string) string { return "vpn20_transport_" + hex.EncodeToString([]byte(name)) }

func transportRules(name string, port int) string {
	table := transportTable(name)
	return fmt.Sprintf("table inet %s\ndelete table inet %s\ntable inet %s {\n  chain input {\n    type filter hook input priority -10; policy accept;\n    iifname != \"lo\" udp dport %d drop\n  }\n}\n", table, table, table, port)
}

func RestrictWireGuard(ctx context.Context, name string, port int) error {
	return runNFT(ctx, transportRules(name, port))
}

func RemoveWireGuardRestriction(ctx context.Context, name string) error {
	table := transportTable(name)
	return runNFT(ctx, fmt.Sprintf("table inet %s\ndelete table inet %s\n", table, table))
}
