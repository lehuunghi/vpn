package mobile

import (
	"net"
	"strings"

	"golang.org/x/net/route"
	"golang.org/x/sys/unix"
	"tailscale.com/net/netmon"
)

// A userspace utun has no NetworkExtension/NWPathMonitor supplying netns with
// the underlying interface. In particular, an IPv6 utun default must never
// become the egress for IPv4 DERP/HTTPS on a Mac with only IPv4 Internet.
func configurePhysicalNetwork(m *netmon.Monitor) {
	refresh := func() {
		if name := physicalDefaultInterface(); name != "" {
			netmon.UpdateLastKnownDefaultRouteInterface(name)
		}
	}
	refresh()
	m.RegisterChangeCallback(func(*netmon.ChangeDelta) { refresh() })
}

func physicalDefaultInterface() string {
	for _, family := range []int{unix.AF_INET, unix.AF_INET6} {
		rib, err := route.FetchRIB(family, unix.NET_RT_DUMP2, 0)
		if err != nil {
			continue
		}
		messages, err := route.ParseRIB(unix.NET_RT_IFLIST2, rib)
		if err != nil {
			continue
		}
		for _, message := range messages {
			r, ok := message.(*route.RouteMessage)
			if !ok || r.Flags&unix.RTF_UP == 0 || r.Flags&unix.RTF_GATEWAY == 0 || r.Flags&unix.RTF_IFSCOPE != 0 || len(r.Addrs) <= unix.RTAX_NETMASK {
				continue
			}
			zero := func(a route.Addr) bool {
				switch a := a.(type) {
				case nil:
					return true // /0 masks can be omitted by the kernel.
				case *route.Inet4Addr:
					return a.IP == [4]byte{}
				case *route.Inet6Addr:
					return a.IP == [16]byte{}
				}
				return false
			}
			if r.Addrs[unix.RTAX_DST] == nil || !zero(r.Addrs[unix.RTAX_DST]) || !zero(r.Addrs[unix.RTAX_NETMASK]) {
				continue
			}
			iface, err := net.InterfaceByIndex(r.Index)
			if err == nil && iface.Flags&net.FlagUp != 0 && iface.Flags&net.FlagLoopback == 0 && !strings.HasPrefix(iface.Name, "utun") && !strings.HasPrefix(iface.Name, "tun") {
				return iface.Name
			}
		}
	}
	return ""
}
