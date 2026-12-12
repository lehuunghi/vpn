package netcfg

import (
	"context"
	"errors"
)

func Apply(_ context.Context, r Rules) error {
	if !r.Relay || !r.Tailcat {
		return errors.New("macOS requires the Tailcat userspace relay")
	}
	return nil
}
func Remove(context.Context, string) error { return nil }

// The relay's WireGuard socket is bound to loopback by NewLoopbackBind.
func RestrictWireGuard(context.Context, string, int) error     { return nil }
func RemoveWireGuardRestriction(context.Context, string) error { return nil }
