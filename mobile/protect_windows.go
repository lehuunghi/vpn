//go:build windows

package mobile

import (
	"context"
	"errors"
	"math/bits"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/tailscale/tailcat"
	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"
	"tailscale.com/net/netmon"
)

var bootstrapDNSRound atomic.Uint64

func init() {
	// Includes UDP/STUN and DERP after each client start. Tailcat normally
	// disables these hooks because it does not itself create an OS tunnel.
	tailcat.EnableSocketProtection()
	resolver := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
		// Read DNS from the physical adapter, not the VPN's DNS list. A LAN DNS
		// reachable only through the server cannot bootstrap a closed tunnel.
		var servers []netip.Addr
		for _, family := range []winipcfg.AddressFamily{windows.AF_INET, windows.AF_INET6} {
			iface, err := netmon.GetWindowsDefault(family)
			if err == nil && iface != nil {
				servers, _ = iface.InterfaceLUID.DNS()
				if len(servers) != 0 {
					break
				}
			}
		}
		if len(servers) == 0 {
			return nil, errors.New("physical network has no DNS server")
		}
		server := servers[(bootstrapDNSRound.Add(1)-1)%uint64(len(servers))].Unmap()
		base := strings.TrimSuffix(strings.TrimSuffix(network, "4"), "6")
		if server.Is4() {
			network = base + "4"
		} else {
			network = base + "6"
		}
		return (&net.Dialer{Timeout: 8 * time.Second, Control: physicalSocketControl}).DialContext(ctx, network, net.JoinHostPort(server.String(), "53"))
	}}
	// Bootstrap DNS and DERP-map HTTPS must also work when Windows application
	// routes/DNS already point to a VPN that is still reconnecting.
	net.DefaultResolver = resolver
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.DialContext = (&net.Dialer{Timeout: 20 * time.Second, Control: physicalSocketControl, Resolver: resolver}).DialContext
	http.DefaultTransport = tr
}

func physicalSocketControl(network, address string, raw syscall.RawConn) error {
	host, _, _ := net.SplitHostPort(address)
	if ip, err := netip.ParseAddr(host); err == nil && ip.IsLoopback() {
		return nil
	}
	if host == "localhost" {
		return nil
	}
	family, level := winipcfg.AddressFamily(windows.AF_INET), windows.IPPROTO_IP
	if network == "tcp6" || network == "udp6" {
		family, level = windows.AF_INET6, windows.IPPROTO_IPV6
	}
	iface, err := netmon.GetWindowsDefault(family)
	if err != nil || iface == nil {
		return errors.New("no physical default interface")
	}
	index := iface.InterfaceIndex
	if family == windows.AF_INET {
		index = bits.ReverseBytes32(index)
	}
	var socketErr error
	if err = raw.Control(func(fd uintptr) {
		socketErr = windows.SetsockoptInt(windows.Handle(fd), level, 31 /* IP[V6]_UNICAST_IF */, int(index))
	}); err != nil {
		return err
	}
	return socketErr
}
