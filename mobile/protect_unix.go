//go:build (linux && !android) || darwin

package mobile

import (
	"context"
	"github.com/tailscale/tailcat"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync/atomic"
	"tailscale.com/net/netns"
)

var bootstrapServers atomic.Pointer[[]string]

// ConfigureBootstrapDNS pins physical DNS before application DNS moves into VPN.
// Tailcat sockets use the OS bypass mechanism on both Linux and macOS.
func ConfigureBootstrapDNS(raw string) {
	servers := []string{}
	for _, s := range strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' }) {
		if a, e := netip.ParseAddr(s); e == nil && !a.IsLoopback() {
			servers = append(servers, a.String())
		}
	}
	if len(servers) == 0 {
		return
	}
	bootstrapServers.Store(&servers)
}

func init() {
	tailcat.EnableSocketProtection()
	resolver := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
		if servers := bootstrapServers.Load(); servers != nil {
			address = net.JoinHostPort((*servers)[0], "53")
		}
		return netns.NewDialer(func(string, ...any) {}, nil).DialContext(ctx, network, address)
	}}
	net.DefaultResolver = resolver
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.DialContext = netns.NewDialer(func(string, ...any) {}, nil).DialContext
	http.DefaultTransport = tr
}
