//go:build (linux && !android) || darwin

package mobile

import (
	"context"
	"github.com/tailscale/tailcat"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"tailscale.com/net/dnscache"
	"tailscale.com/net/netmon"
	"tailscale.com/net/netns"
	"tailscale.com/util/eventbus"
)

var bootstrapServers atomic.Pointer[[]string]
var bootstrapSetup sync.Once
var bootstrapError error

// ConfigureBootstrapDNS pins physical DNS before application DNS moves into VPN.
// Tailcat sockets use the OS bypass mechanism on both Linux and macOS.
func ConfigureBootstrapDNS(raw string) error {
	servers := []string{}
	for _, s := range strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' }) {
		if a, e := netip.ParseAddr(s); e == nil && !a.IsLoopback() {
			servers = append(servers, a.String())
		}
	}
	if len(servers) > 0 {
		bootstrapServers.Store(&servers)
	}
	bootstrapSetup.Do(func() {
		logf := func(string, ...any) {}
		monitor, err := netmon.New(eventbus.New(), logf)
		if err != nil {
			bootstrapError = err
			return
		}
		configurePhysicalNetwork(monitor)
		monitor.Start()
		dialer := netns.NewDialer(logf, monitor)
		resolver := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			if servers := bootstrapServers.Load(); servers != nil {
				address = net.JoinHostPort((*servers)[0], "53")
			}
			return dialer.DialContext(ctx, network, address)
		}}
		net.DefaultResolver = resolver
		dnscache.Get().Forward = resolver
		tr := http.DefaultTransport.(*http.Transport).Clone()
		tr.DialContext = dialer.DialContext
		http.DefaultTransport = tr
	})
	return bootstrapError
}

func init() { tailcat.EnableSocketProtection() }
