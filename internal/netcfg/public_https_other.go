//go:build !windows

package netcfg

import "context"

// Distribution firewalls are managed by the host administrator.
func RemovePublicHTTPS(ctx context.Context) error { return nil }
