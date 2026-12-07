//go:build linux && !android

package mobile

import "tailscale.com/net/netmon"

// Linux netns uses the fwmark bypass installed by the client routing policy.
func configurePhysicalNetwork(*netmon.Monitor) {}
