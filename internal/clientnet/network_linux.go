//go:build linux && !android

package clientnet

import (
	"errors"
	"github.com/lehuunghi/vpn/internal/clientprofile"
	"os"
	"strings"
)

func TUNName() string { return "vpn20client" }
func BootstrapDNS() string {
	for _, path := range []string{"/run/systemd/resolve/resolv.conf", "/etc/resolv.conf"} {
		if b, e := os.ReadFile(path); e == nil {
			var out []string
			for _, line := range strings.Split(string(b), "\n") {
				p := strings.Fields(line)
				if len(p) == 2 && p[0] == "nameserver" && !strings.HasPrefix(p[1], "127.") {
					out = append(out, p[1])
				}
			}
			if len(out) > 0 {
				return strings.Join(out, ",")
			}
		}
	}
	return ""
}
func ignorableCleanup(c Command) bool {
	// These resources disappear with the TUN. Failure to restore DNS elsewhere
	// is never ignored. Policy rules are explicitly inspected before deletion.
	if c.Name == "resolvectl" {
		_, e := os.Stat("/sys/class/net/" + c.Args[len(c.Args)-1])
		return os.IsNotExist(e)
	}
	if c.Name == "ip" {
		if strings.Contains(strings.Join(c.Args, " "), "rule del") {
			family := "-4"
			if len(c.Args) > 0 && c.Args[0] == "-6" {
				family = "-6"
			}
			out, e := Run("ip", family, "rule", "show")
			return e == nil && !strings.Contains(out, c.Args[len(c.Args)-1]+":")
		}
		if len(c.Args) >= 8 && c.Args[1] == "route" {
			iface := c.Args[5]
			if _, e := os.Stat("/sys/class/net/" + iface); os.IsNotExist(e) {
				return true
			}
			out, e := Run("ip", c.Args[0], "route", "show", "table", "51832")
			if e != nil {
				return false
			}
			for _, line := range strings.Split(out, "\n") {
				fields := strings.Fields(line)
				if len(fields) > 0 && fields[0] == c.Args[3] && strings.Contains(line, "dev "+iface) {
					return false
				}
			}
			return true
		}
		return false
	}
	return false
}
func (n *Network) Configure(iface string, c clientprofile.TunnelConfig) error {
	if len(c.DNS) > 0 {
		old, e := Run("sysctl", "-n", "net.ipv4.conf.all.rp_filter")
		if e != nil {
			return e
		}
		if old != "0" && old != "1" && old != "2" {
			return errors.New("invalid reverse-path filtering setting")
		}
		if old != "2" {
			if e = n.Apply("sysctl", []string{"-w", "net.ipv4.conf.all.rp_filter=2"}, Command{"sysctl", []string{"-w", "net.ipv4.conf.all.rp_filter=" + old}}); e != nil {
				return e
			}
		}
	}
	for _, a := range c.Addresses {
		if _, e := Run("ip", "address", "add", a.String(), "dev", iface); e != nil {
			return e
		}
	}
	if _, e := Run("ip", "link", "set", "dev", iface, "mtu", "1280", "up"); e != nil {
		return e
	}
	for _, family := range []string{"-4", "-6"} {
		has := false
		for _, r := range c.Routes {
			if (family == "-6") == r.Addr().Is6() {
				has = true
			}
		}
		if !has {
			continue
		}
		existing, e := Run("ip", family, "rule", "show")
		if e != nil {
			return e
		}
		for _, prio := range []string{"18010:", "18011:", "18012:"} {
			if strings.Contains(existing, prio) {
				return errors.New("VPN20 policy rule priority is already used")
			}
		}
		routes, e := Run("ip", family, "route", "show", "table", "51832")
		if e != nil && routes != "" {
			return e
		}
		if routes != "" {
			return errors.New("VPN20 routing table is already used")
		}
		for _, r := range c.Routes {
			if (family == "-6") != r.Addr().Is6() {
				continue
			}
			if e := n.Apply("ip", []string{family, "route", "add", r.String(), "dev", iface, "table", "51832"}, Command{"ip", []string{family, "route", "del", r.String(), "dev", iface, "table", "51832"}}); e != nil {
				return e
			}
		}
		rules := [][]string{{"priority", "18010", "fwmark", "0x80000/0xff0000", "lookup", "main"}, {"priority", "18011", "lookup", "main", "suppress_prefixlength", "0"}, {"priority", "18012", "lookup", "51832"}}
		for _, r := range rules {
			args := append([]string{family, "rule", "add"}, r...)
			if e := n.Apply("ip", args, Command{"ip", []string{family, "rule", "del", "priority", r[1]}}); e != nil {
				return e
			}
		}
	}
	if len(c.DNS) > 0 {
		args := []string{"dns", iface}
		for _, a := range c.DNS {
			args = append(args, a.String())
		}
		if e := n.Apply("resolvectl", args, Command{"resolvectl", []string{"revert", iface}}); e != nil {
			return errors.New("Internet mode requires systemd-resolved/resolvectl")
		}
		if _, e := Run("resolvectl", "domain", iface, "~."); e != nil {
			return e
		}
		if _, e := Run("resolvectl", "default-route", iface, "yes"); e != nil {
			return e
		}
	}
	return nil
}
