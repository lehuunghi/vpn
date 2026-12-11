//go:build android

package mobile

import (
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"tailscale.com/net/netmon"
)

var androidPhysicalInterfaces atomic.Pointer[[]netmon.Interface]
var androidNetworkSetup sync.Once

func ensureAndroidNetworkGetter() {
	androidNetworkSetup.Do(func() { netmon.RegisterInterfaceGetter(physicalInterfaces) })
}

func physicalInterfaces() ([]netmon.Interface, error) {
	if current := androidPhysicalInterfaces.Load(); current != nil {
		return *current, nil
	}
	return []netmon.Interface{}, nil
}

// UpdateAndroidNetworkState receives only the chosen non-VPN network from
// ConnectivityManager. Never discover these addresses using an unprotected UDP
// dial: with full tunnel enabled that discovers our own VPN address instead.
func UpdateAndroidNetworkState(raw string) error {
	state, prefixes, err := parsePhysicalNetwork(raw)
	if err != nil {
		return err // Leave the last valid snapshot intact.
	}
	ensureAndroidNetworkGetter()
	prefixes = withPhysicalIPv4(prefixes, androidPhysicalIPv4)
	interfaces := []netmon.Interface{}
	if state.Name != "" {
		addresses := make([]net.Addr, 0, len(prefixes))
		for _, prefix := range prefixes {
			bits := 128
			if prefix.Addr().Is4() {
				bits = 32
			}
			addresses = append(addresses, &net.IPNet{IP: net.IP(prefix.Addr().AsSlice()), Mask: net.CIDRMask(prefix.Bits(), bits)})
		}
		interfaces = append(interfaces, netmon.Interface{
			Interface: &net.Interface{Name: state.Name, Index: state.Index, MTU: state.MTU, Flags: net.FlagUp | net.FlagRunning},
			AltAddrs:  addresses,
		})
	}
	androidPhysicalInterfaces.Store(&interfaces)
	netmon.UpdateLastKnownDefaultRouteInterface(state.Name)
	return nil
}

func androidPhysicalIPv4() (netip.Addr, bool) {
	protectorState.RLock()
	p := protectorState.value
	protectorState.RUnlock()
	if p == nil {
		return netip.Addr{}, false
	}
	dialer := net.Dialer{Timeout: 2 * time.Second, Control: func(_, _ string, raw syscall.RawConn) error {
		var controlErr error
		if err := raw.Control(func(fd uintptr) {
			if !p.Protect(int(fd)) {
				controlErr = errors.New("physical IPv4 unavailable")
			}
		}); err != nil {
			return err
		}
		return controlErr
	}}
	// UDP connect asks the kernel for a route/source; no packet is written.
	// Protection + Network.bindSocket ensure /0 cannot select the VPN here.
	connection, err := dialer.Dial("udp4", "8.8.8.8:53")
	if err != nil {
		return netip.Addr{}, false
	}
	defer connection.Close()
	address, ok := connection.LocalAddr().(*net.UDPAddr)
	if !ok {
		return netip.Addr{}, false
	}
	ip, ok := netip.AddrFromSlice(address.IP)
	return ip.Unmap(), ok
}

// AndroidNetworkState exposes counts from netmon itself for tests/diagnostics.
// It never exposes interface addresses, a Tailcat address or a private key.
func AndroidNetworkState() string {
	result := map[string]any{"source": "android", "interfaces": 0, "ipv4": 0, "ipv6": 0}
	if list, err := netmon.GetInterfaceList(); err == nil {
		result["interfaces"] = len(list)
		v4, v6 := 0, 0
		for _, iface := range list {
			addresses, _ := iface.Addrs()
			for _, address := range addresses {
				if prefix, ok := address.(*net.IPNet); ok {
					if prefix.IP.To4() != nil {
						v4++
					} else {
						v6++
					}
				}
			}
		}
		result["ipv4"], result["ipv6"] = v4, v6
	}
	monitor := netmon.NewStatic()
	if state := monitor.InterfaceState(); state != nil {
		result["have_ipv4"], result["have_ipv6"] = state.HaveV4, state.HaveV6
		result["default_route"] = state.DefaultRouteInterface != ""
		if expected := androidPhysicalInterfaces.Load(); expected != nil {
			matches := len(state.Interface) == len(*expected)
			for _, iface := range *expected {
				actual, ok := state.Interface[iface.Name]
				matches = matches && ok && actual.Index == iface.Index && actual.MTU == iface.MTU
			}
			result["underlay_match"] = matches
		}
	}
	monitor.Close()
	data, _ := json.Marshal(result)
	return string(data)
}
