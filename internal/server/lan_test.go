package server

import (
	"net/netip"
	"testing"
)

func TestLANCandidate(t *testing.T) {
	vpn := []netip.Prefix{netip.MustParsePrefix("10.8.0.0/24")}
	for _, tc := range []struct{ name, raw, want string }{
		{"Ethernet", "192.168.88.66/24", "192.168.88.0/24"},
		{"LAN", "172.20.12.5/20", "172.20.0.0/20"},
		{"LAN6", "fd12:3456::5/64", "fd12:3456::/64"},
		{"wg0", "192.168.88.66/24", ""},
		{"another-vpn", "10.8.0.1/24", ""},
		{"loopback", "127.0.0.1/8", ""},
		{"linklocal", "169.254.1.5/16", ""},
		{"public", "203.0.113.5/24", ""},
		{"bad", "192.168.88.66/1", ""},
	} {
		got, ok := lanCandidate(tc.name, tc.raw, "wg0", vpn)
		if ok != (tc.want != "") || got.Prefix != tc.want {
			t.Errorf("%s %s: %+v, %t", tc.name, tc.raw, got, ok)
		}
	}
}

func TestLANDiscoveryRequiresAdmin(t *testing.T) {
	c, _ := newClient(t)
	c.expect("GET", "/api/network/lan", nil, 401)
	c.expect("POST", "/api/setup", map[string]string{"username": "admin", "password": "a-long-enough-password"}, 201)
	c.expect("GET", "/api/network/lan", nil, 200)
	c.expect("POST", "/api/users", map[string]string{"username": "viewer", "password": "a-long-enough-password", "role": "viewer"}, 201)
	c.expect("POST", "/api/auth/logout", nil, 200)
	c.expect("POST", "/api/auth/login", map[string]string{"username": "viewer", "password": "a-long-enough-password"}, 200)
	c.expect("GET", "/api/network/lan", nil, 403)
}
