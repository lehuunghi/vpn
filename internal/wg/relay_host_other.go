//go:build !windows && !darwin

package wg

import (
	"github.com/lehuunghi/vpn/internal/relay"
	"net/netip"
)

func attachRelayHost(*relay.Router, string, []netip.Prefix, int) error { return nil }
