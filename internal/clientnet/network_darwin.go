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
	if c.Name == "route" && len(c.Args) >= 2 && c.Args[len(c.Args)-2] == "-interface" && strings.HasPrefix(c.Args[len(c.Args)-1], "utun") {
		_, e := Run("ifconfig", c.Args[len(c.Args)-1])
		return e != nil
	}
	return false
}
func (n *Network) Configure(iface string, c clientprofile.TunnelConfig) error {
	for _, prefix := range c.Routes {
		if prefix.Bits() == 0 {
			if err := n.ensurePhysicalScopes(); err != nil {
				return err
			}
			break
		}
	}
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

// Darwin IP_BOUND_IF needs an explicit physical scoped default when the
// unscoped /1 routes carry application traffic into utun. Existing scoped
// defaults are left intact; only newly added routes enter our undo journal.
func (n *Network) ensurePhysicalScopes() error {
	for _, family := range []string{"-inet", "-inet6"} {
		out, err := Run("route", "-n", "get", family, "default")
		if err != nil {
			continue
		} // No uplink in this address family.
		gateway, iface := "", ""
		for _, line := range strings.Split(out, "\n") {
			key, value, ok := strings.Cut(strings.TrimSpace(line), ":")
			if !ok {
				continue
			}
			value = strings.TrimSpace(value)
			if key == "gateway" {
				gateway = value
			}
			if key == "interface" {
				iface = value
			}
		}
		if _, err := netip.ParseAddr(gateway); err != nil || iface == "" || strings.HasPrefix(iface, "utun") || strings.HasPrefix(iface, "lo") {
			continue
		}
		scoped, err := Run("route", "-n", "get", family, "-ifscope", iface, "default")
		if err == nil && strings.Contains(scoped, "IFSCOPE") {
			continue
		}
		args := []string{"-n", "add", family, "-ifscope", iface, "default", gateway}
		undo := Command{"route", []string{"-n", "delete", family, "-ifscope", iface, "default", gateway}}
		if err := n.Apply("route", args, undo); err != nil {
			return err
		}
	}
	return nil
}
