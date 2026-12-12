//go:build windows

package netcfg

import (
	"context"
)

func RemovePublicHTTPS(ctx context.Context) error {
	// Missing rules are normal when the feature was never enabled. An ignored
	// Get-NetFirewallRule error must not become powershell.exe's exit status.
	_, err := powershell(ctx, removePublicHTTPSScript)
	return err
}

const removePublicHTTPSScript = "$rules = @(Get-NetFirewallRule -Name 'VPN20-Public-HTTPS' -ErrorAction SilentlyContinue); if ($rules.Count) { $rules | Remove-NetFirewallRule -ErrorAction Stop }; exit 0"
