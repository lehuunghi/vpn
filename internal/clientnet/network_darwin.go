package clientnet

import (
	"github.com/lehuunghi/vpn/internal/clientprofile"
	"net/netip"
	"os"
	"strings"
)

func TUNName() string { return "utun" }
func BootstrapDNS() string {
	out, e := Run("scutil", "--dns")
	var servers []string
	if e == nil {
		servers = parseDarwinDNS(out)
	}
	if len(servers) == 0 {
		// Headless Macs can have resolv.conf DNS without a corresponding
		// SystemConfiguration resolver. Capture it before changing app DNS.
		if b, e := os.ReadFile("/etc/resolv.conf"); e == nil {
			for _, line := range strings.Split(string(b), "\n") {
				fields := strings.Fields(line)
				if len(fields) == 2 && fields[0] == "nameserver" {
					if a, e := netip.ParseAddr(fields[1]); e == nil && !a.IsLoopback() {
						servers = append(servers, a.String())
					}
				}
			}
		}
	}
	return strings.Join(servers, ",")
}
func parseDarwinDNS(out string) []string {
	var servers []string
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "nameserver[") {
			_, s, ok := strings.Cut(line, ": ")
			if ok {
				if a, e := netip.ParseAddr(strings.TrimSpace(s)); e == nil && !a.IsLoopback() {
					servers = append(servers, a.String())
				}
			}
		}
	}
	return servers
}
func ignorableCleanup(c Command) bool {
	if c.Name == "route" && len(c.Args) > 0 {
		_, e := Run("ifconfig", c.Args[len(c.Args)-1])
		return e != nil
	}
	return false
}
func (n *Network) Configure(iface string, c clientprofile.TunnelConfig) error {
	for _, a := range c.Addresses {
		args := []string{iface, "inet", a.Addr().String(), a.Addr().String(), "alias"}
		if a.Addr().Is6() {
			args = []string{iface, "inet6", a.String(), "alias"}
		}
		if _, e := Run("ifconfig", args...); e != nil {
			return e
		}
	}
	if _, e := Run("ifconfig", iface, "mtu", "1280", "up"); e != nil {
		return e
	}
	seen := map[string]bool{}
	for _, r := range c.Routes {
		routes := []string{r.String()}
		if r.Bits() == 0 {
			if r.Addr().Is4() {
				routes = []string{"0.0.0.0/1", "128.0.0.0/1"}
			} else {
				routes = []string{"::/1", "8000::/1"}
			}
		}
		family := "-inet"
		if r.Addr().Is6() {
			family = "-inet6"
		}
		for _, prefix := range routes {
			if seen[prefix] {
				continue
			}
			seen[prefix] = true
			if e := n.Apply("route", []string{"-n", "add", family, prefix, "-interface", iface}, Command{"route", []string{"-n", "delete", family, prefix, "-interface", iface}}); e != nil {
				return e
			}
		}
	}
	if len(c.DNS) > 0 {
		out, e := Run("networksetup", "-listallnetworkservices")
		if e != nil {
			return e
		}
		for i, service := range strings.Split(out, "\n") {
			service = strings.TrimSpace(service)
			if i == 0 || service == "" || strings.HasPrefix(service, "*") {
				continue
			}
			before, e := Run("networksetup", "-getdnsservers", service)
			if e != nil {
				return e
			}
			old := []string{"-setdnsservers", service}
			for _, v := range strings.Fields(before) {
				if a, e := netip.ParseAddr(v); e == nil {
					old = append(old, a.String())
				}
			}
			if len(old) == 2 {
				old = append(old, "Empty")
			}
			args := []string{"-setdnsservers", service}
			for _, a := range c.DNS {
				args = append(args, a.String())
			}
			if e = n.Apply("networksetup", args, Command{"networksetup", old}); e != nil {
				return e
			}
		}
	}
	return nil
}
