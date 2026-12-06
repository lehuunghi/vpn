//go:build windows

package netcfg

import (
	"context"
	"fmt"
)

func RestrictWireGuard(ctx context.Context, name string, port int) error {
	rule := psQuote("VPN20-Internal-" + name)
	_, err := powershell(ctx, fmt.Sprintf("$old=@(Get-NetFirewallRule -Name %s -ErrorAction SilentlyContinue); if($old.Count){$old|Remove-NetFirewallRule -ErrorAction Stop}; New-NetFirewallRule -Name %s -DisplayName 'VPN20 internal transport only' -Group 'VPN20-Transport' -Direction Inbound -Action Block -Protocol UDP -LocalPort %d -RemoteAddress @('0.0.0.0-126.255.255.255','128.0.0.0-255.255.255.255','::2-ffff:ffff:ffff:ffff:ffff:ffff:ffff:ffff') -Profile Any | Out-Null", rule, rule, port))
	return err
}

func RemoveWireGuardRestriction(ctx context.Context, name string) error {
	_, err := powershell(ctx, "$old=@(Get-NetFirewallRule -Name "+psQuote("VPN20-Internal-"+name)+" -ErrorAction SilentlyContinue); if($old.Count){$old|Remove-NetFirewallRule -ErrorAction Stop}; exit 0")
	return err
}
