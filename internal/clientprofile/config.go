package clientprofile

import (
	"errors"
	"fmt"
	"github.com/lehuunghi/vpn/internal/wg"
	"net/netip"
	"strconv"
	"strings"
)

type TunnelConfig struct {
	Addresses, Routes []netip.Prefix
	DNS               []netip.Addr
	UAPI              string
}

// Parse only VPN20's enrollment format. Shell hooks and arbitrary endpoints
// are deliberately rejected: configuration is never executed as a script.
func Parse(p Profile) (TunnelConfig, error) {
	var c TunnelConfig
	section := ""
	peers := 0
	private, public, endpoint := "", "", ""
	var key wg.Key
	seen := map[string]bool{}
	for _, line := range strings.Split(p.Config, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if line == "[Interface]" || line == "[Peer]" {
			section = line
			if section == "[Peer]" {
				peers++
			}
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			return c, errors.New("invalid configuration line")
		}
		k = strings.ToLower(strings.TrimSpace(k))
		v = strings.TrimSpace(v)
		if seen[section+k] && k != "address" {
			return c, errors.New("duplicate configuration field")
		}
		seen[section+k] = true
		switch section + ":" + k {
		case "[Interface]:privatekey":
			keyErr := error(nil)
			key, keyErr = wg.ParseKey(v)
			if keyErr != nil || key.IsZero() {
				return c, errors.New("invalid private key")
			}
			private = fmt.Sprintf("private_key=%x\n", key[:])
		case "[Interface]:address":
			for _, v := range strings.Split(v, ",") {
				a, e := netip.ParsePrefix(strings.TrimSpace(v))
				if e != nil || a.Addr().IsUnspecified() || a.Addr().IsMulticast() {
					return c, errors.New("invalid tunnel address")
				}
				c.Addresses = append(c.Addresses, a)
			}
		case "[Interface]:dns":
			for _, v := range strings.Split(v, ",") {
				a, e := netip.ParseAddr(strings.TrimSpace(v))
				if e != nil || a.IsLoopback() || a.IsUnspecified() || a.IsMulticast() {
					return c, errors.New("invalid DNS")
				}
				c.DNS = append(c.DNS, a)
			}
		case "[Interface]:mtu":
			if v != "1280" {
				return c, errors.New("VPN20 requires MTU 1280")
			}
		case "[Peer]:publickey", "[Peer]:presharedkey":
			keyErr := error(nil)
			key, keyErr = wg.ParseKey(v)
			if keyErr != nil || key.IsZero() {
				return c, errors.New("invalid peer key")
			}
			if k == "publickey" {
				public = fmt.Sprintf("public_key=%x\n", key[:])
			} else {
				c.UAPI += fmt.Sprintf("preshared_key=%x\n", key[:])
			}
		case "[Peer]:endpoint":
			endpoint = v
		case "[Peer]:allowedips":
			for _, v := range strings.Split(v, ",") {
				a, e := netip.ParsePrefix(strings.TrimSpace(v))
				if e != nil || a.Addr().IsLoopback() || a.Addr().IsMulticast() {
					return c, errors.New("invalid base route")
				}
				if !IsInternetRoute(a) {
					c.Routes = append(c.Routes, a.Masked())
				}
			}
		case "[Peer]:persistentkeepalive":
			n, e := strconv.Atoi(v)
			if e != nil || n < 0 || n > 65535 {
				return c, errors.New("invalid keepalive")
			}
			c.UAPI += fmt.Sprintf("persistent_keepalive_interval=%d\n", n)
		default:
			return c, errors.New("unsupported configuration field")
		}
	}
	if private == "" || public == "" || endpoint != "127.0.0.1:51830" || len(c.Addresses) == 0 || len(c.Routes) == 0 || peers != 1 {
		return c, errors.New("invalid VPN20 tunnel configuration")
	}
	for _, v := range strings.Split(p.LocalLAN, ",") {
		if strings.TrimSpace(v) == "" {
			continue
		}
		a, e := netip.ParsePrefix(strings.TrimSpace(v))
		if e != nil || !privateLAN(a) {
			return c, errors.New("invalid private LAN route")
		}
		c.Routes = append(c.Routes, a.Masked())
	}
	addresses := c.Addresses
	c.Addresses = nil
	for _, address := range addresses {
		if !IsInternetPlaceholder(address, addresses) {
			c.Addresses = append(c.Addresses, address)
		}
	}
	if len(c.Addresses) == 0 {
		return c, errors.New("missing server tunnel address")
	}
	if p.Internet {
		c.Routes = append(c.Routes, netip.MustParsePrefix("0.0.0.0/0"), netip.MustParsePrefix("::/0"))
		if p.DNS != "" {
			c.DNS = nil
			for _, v := range strings.FieldsFunc(p.DNS, func(r rune) bool { return r == ',' || r == ' ' }) {
				a, e := netip.ParseAddr(v)
				if e != nil || a.IsLoopback() || a.IsUnspecified() || a.IsMulticast() {
					return c, errors.New("invalid DNS")
				}
				c.DNS = append(c.DNS, a)
			}
		}
		if len(c.DNS) == 0 {
			c.DNS = []netip.Addr{netip.MustParseAddr("1.1.1.1"), netip.MustParseAddr("1.0.0.1")}
		}
		ipv6 := false
		for _, a := range c.Addresses {
			ipv6 = ipv6 || a.Addr().Is6()
		}
		if !ipv6 {
			c.Addresses = append(c.Addresses, netip.MustParsePrefix("fd00:5650:4e32:ffff::2/128"))
			dns := c.DNS[:0]
			for _, a := range c.DNS {
				if a.Is4() {
					dns = append(dns, a)
				}
			}
			c.DNS = dns
			if len(dns) == 0 {
				return c, errors.New("IPv4 DNS required without server IPv6")
			}
		}
	} else {
		c.DNS = nil
	}
	var routes strings.Builder
	for _, a := range c.Routes {
		fmt.Fprintf(&routes, "allowed_ip=%s\n", a)
	}
	c.UAPI = private + "replace_peers=true\n" + public + c.UAPI + "endpoint=127.0.0.1:51830\nreplace_allowed_ips=true\n" + routes.String()
	return c, nil
}

func privateLAN(p netip.Prefix) bool {
	p = p.Masked()
	for _, network := range []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"} {
		allowed := netip.MustParsePrefix(network)
		if p.IsValid() && p.Bits() >= allowed.Bits() && allowed.Contains(p.Addr()) {
			return true
		}
	}
	return false
}
