// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package tailcat

import (
	"sync/atomic"

	"tailscale.com/net/netns"
)

var socketProtectionEnabled atomic.Bool

// EnableSocketProtection keeps netns controls enabled for applications that
// embed Tailcat inside an OS VPN. Call before starting any client or server.
// Android then applies VpnService.protect; Windows binds transport sockets to
// the physical default interface. Opt-in is process-wide and cannot be undone
// by starting another Tailcat client (for example during device enrollment).
func EnableSocketProtection() {
	socketProtectionEnabled.Store(true)
	netns.SetEnabled(true)
}

func configureSocketProtection() {
	netns.SetEnabled(socketProtectionEnabled.Load())
}
