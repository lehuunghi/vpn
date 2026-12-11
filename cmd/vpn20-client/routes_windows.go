//go:build windows

package main

import (
	"errors"
	"flag"
	"github.com/lehuunghi/vpn/internal/clientprofile"
	"io"
	"net"
	"net/netip"
	"strings"

	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wireguard/windows/conf"
	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"
)

type connectOptions struct {
	internet *bool
}

func preferTunnelDNS(full bool) error {
	iface, err := net.InterfaceByName(tunnelName)
	if err != nil {
		return nil
	} // tunnel service is still starting
	luid, err := winipcfg.LUIDFromIndex(uint32(iface.Index))
	if err != nil {
		return err
	}
	for _, family := range []winipcfg.AddressFamily{windows.AF_INET, windows.AF_INET6} {
		row, err := luid.IPInterface(family)
		if err != nil {
			if !full && (err == windows.ERROR_NOT_FOUND || err == windows.ERROR_FILE_NOT_FOUND) {
				continue
			}
			return err
		}
		if !full {
			if row.UseAutomaticMetric || row.Metric != 1 {
				continue
			}
			row.UseAutomaticMetric = true
			row.Metric = 0
			if err = row.Set(); err != nil {
				return err
			}
			continue
		}
		if !row.UseAutomaticMetric && row.Metric == 1 {
			continue
		}
		row.UseAutomaticMetric = false
		row.Metric = 1
		if err = row.Set(); err != nil {
			return err
		}
	}
	return nil
}

func parseConnectOptions(args []string) (connectOptions, error) {
	fs := flag.NewFlagSet("connect", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	internet := fs.Bool("internet", false, "Use the server's Internet connection")
	if fs.Parse(args) != nil || fs.NArg() != 0 {
		return connectOptions{}, errors.New("Dùng connect [--internet=true|false]. Cấu hình LAN trên Server.")
	}
	var result connectOptions
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "internet" {
			result.internet = internet
		}
	})
	return result, nil
}

func connectArguments(args []string) error {
	options, err := parseConnectOptions(args)
	if err != nil {
		return err
	}
	return connectWithOptions(options)
}

func normalizeLAN(raw string) (string, error) {
	if len(raw) > 512 {
		return "", errors.New("LAN: tối đa 8 tuyến riêng")
	}
	if strings.TrimSpace(raw) == "" {
		return "", nil
	}
	parts := strings.Split(raw, ",")
	if len(parts) > 8 {
		return "", errors.New("LAN: tối đa 8 tuyến riêng")
	}
	var routes []string
	seen := map[netip.Prefix]bool{}
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if !strings.Contains(part, "/") {
			part += "/32"
		}
		p, err := netip.ParsePrefix(part)
		if err != nil || !p.Addr().Is4() {
			return "", errors.New("LAN: nhập IPv4/CIDR riêng, ví dụ 192.168.88.0/24")
		}
		p = p.Masked()
		valid := false
		for _, allowed := range []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"} {
			private := netip.MustParsePrefix(allowed)
			if p.Bits() >= private.Bits() && private.Contains(p.Addr()) {
				valid = true
			}
		}
		if !valid {
			return "", errors.New("LAN: chỉ thêm mạng riêng 10.x, 172.16–31.x hoặc 192.168.x")
		}
		if !seen[p] {
			seen[p] = true
			routes = append(routes, p.String())
		}
	}
	return strings.Join(routes, ", "), nil
}

func effectiveConfig(p profile) (*conf.Config, error) {
	c, err := conf.FromWgQuick(p.Config, tunnelName)
	if err != nil || len(c.Peers) != 1 {
		return nil, errors.New("Không đọc được cấu hình VPN. Hãy ghép lại bằng mã mời mới.")
	}
	peer := &c.Peers[0]
	if peer.Endpoint.Host != "127.0.0.1" || peer.Endpoint.Port != 51830 || c.Interface.PreUp != "" || c.Interface.PostUp != "" || c.Interface.PreDown != "" || c.Interface.PostDown != "" || c.Interface.TableOff {
		return nil, errors.New("Cấu hình phải dùng cầu Tailcat nội bộ của VPN20.")
	}
	local, err := normalizeLAN(p.LocalLAN)
	if err != nil {
		return nil, err
	}
	seen := map[netip.Prefix]bool{}
	var routes []netip.Prefix
	add := func(route netip.Prefix) {
		route = route.Masked()
		if !seen[route] {
			seen[route] = true
			routes = append(routes, route)
		}
	}
	for _, route := range peer.AllowedIPs {
		if clientprofile.IsInternetRoute(route) {
			continue
		}
		add(route)
	}
	if local != "" {
		for _, route := range strings.Split(local, ", ") {
			add(netip.MustParsePrefix(route))
		}
	}
	if len(routes) == 0 {
		return nil, errors.New("Thiếu tuyến VPN/LAN. Cấu hình LAN trên Server rồi ghép lại thiết bị.")
	}
	addresses := c.Interface.Addresses
	c.Interface.Addresses = nil
	for _, address := range addresses {
		if !clientprofile.IsInternetPlaceholder(address, addresses) {
			c.Interface.Addresses = append(c.Interface.Addresses, address)
		}
	}
	legacyDNS := c.Interface.DNS
	// A split tunnel must inherit the physical network's resolver. Old profiles
	// can contain DNS/search domains even when InternetViaServer is false.
	c.Interface.DNS, c.Interface.DNSSearch = nil, nil
	if p.Internet {
		// Two /1s cover each family without WireGuard for Windows' /0
		// kill-switch, which would block the separate Tailcat service process.
		for _, route := range []string{"0.0.0.0/1", "128.0.0.0/1", "::/1", "8000::/1"} {
			add(netip.MustParsePrefix(route))
		}
		hasIPv6 := false
		var ipv4 netip.Addr
		for _, address := range c.Interface.Addresses {
			if address.Addr().Is6() {
				hasIPv6 = true
			}
			if address.Addr().Is4() {
				ipv4 = address.Addr()
			}
		}
		if !hasIPv6 {
			// An IPv6-capable local TUN ensures IPv6 cannot fall back to the
			// physical connection. The server does not authorize this placeholder
			// source, so IPv6 is unavailable until the server assigns IPv6.
			bytes := [16]byte{0xfd, 0x00, 0x56, 0x50, 0x4e, 0x32, 0xff, 0xff}
			if ipv4.IsValid() {
				ip := ipv4.As4()
				copy(bytes[12:], ip[:])
			}
			c.Interface.Addresses = append(c.Interface.Addresses, netip.PrefixFrom(netip.AddrFrom16(bytes), 128))
		}
		c.Interface.DNS = nil
		dns := p.DNS
		if strings.TrimSpace(dns) == "" {
			for _, address := range legacyDNS {
				if dns != "" {
					dns += ","
				}
				dns += address.String()
			}
		}
		if strings.TrimSpace(dns) == "" {
			dns = "1.1.1.1, 1.0.0.1"
		}
		for _, item := range strings.Split(dns, ",") {
			address, err := netip.ParseAddr(strings.TrimSpace(item))
			if err != nil || address.IsUnspecified() || address.IsLoopback() || address.IsMulticast() || address.IsLinkLocalUnicast() {
				return nil, errors.New("DNS của Server không hợp lệ. Kiểm tra cài đặt Server.")
			}
			if address.Is4() || hasIPv6 {
				c.Interface.DNS = append(c.Interface.DNS, address)
			}
		}
		if len(c.Interface.DNS) == 0 {
			return nil, errors.New("Server chưa cấp IPv6; cần ít nhất một DNS IPv4 để dùng Internet.")
		}
	}
	peer.AllowedIPs = routes
	return c, nil
}
