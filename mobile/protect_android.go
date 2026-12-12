//go:build android

package mobile

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/tailscale/tailcat"
	"golang.org/x/sys/unix"
	"tailscale.com/net/dnscache"
	"tailscale.com/net/netns"
)

// Protector is implemented by the app's single WireGuard VpnService.
type Protector interface {
	Protect(fd int) bool
	ProtectLocal(fd int) bool
	Resolve(host string) string
}

var protectorState struct {
	sync.RWMutex
	value Protector
}

var protectedUDP, protectedTCP, failedProtection atomic.Int64
var protectedLocal, protectedDNSQueries atomic.Int64
var androidSocketSetup sync.Once

// Numeric evidence for instrumentation; no addresses or keys leave native code.
func ProtectedUDPSockets() int64     { return protectedUDP.Load() }
func ProtectedTCPSockets() int64     { return protectedTCP.Load() }
func FailedSocketProtections() int64 { return failedProtection.Load() }
func ProtectedLocalSockets() int64   { return protectedLocal.Load() }
func ProtectedDNSQueries() int64     { return protectedDNSQueries.Load() }

func configureLocalSocket(socket *net.UDPConn) error {
	raw, err := socket.SyscallConn()
	if err != nil {
		return err
	}
	var protectErr error
	err = raw.Control(func(fd uintptr) {
		protectorState.RLock()
		p := protectorState.value
		protectorState.RUnlock()
		if p == nil || !p.ProtectLocal(int(fd)) {
			failedProtection.Add(1)
			protectErr = errors.New("Android refused local socket protection")
			return
		}
		protectedLocal.Add(1)
	})
	if err != nil {
		return err
	}
	return protectErr
}

func protectFD(fd int) error {
	protectorState.RLock()
	p := protectorState.value
	protectorState.RUnlock()
	if p == nil || !p.Protect(fd) {
		failedProtection.Add(1)
		return errors.New("Android refused socket protection")
	}
	if kind, err := unix.GetsockoptInt(fd, unix.SOL_SOCKET, unix.SO_TYPE); err == nil {
		if kind == unix.SOCK_DGRAM {
			protectedUDP.Add(1)
		}
		if kind == unix.SOCK_STREAM {
			protectedTCP.Add(1)
		}
	}
	return nil
}

func SetProtector(p Protector) {
	tailcat.EnableSocketProtection()
	protectorState.Lock()
	protectorState.value = p
	protectorState.Unlock()
	protect := protectFD
	netns.SetAndroidProtectFunc(protect)
	androidSocketSetup.Do(func() {
		ensureAndroidNetworkGetter()
		installAndroidResolvers(protect)
	})
}

func installAndroidResolvers(protect func(int) error) {
	// DERP map HTTPS requests also need protected sockets; Tailcat's magicsock
	// and DERP sockets use the netns hook above.
	d := &net.Dialer{Timeout: 20 * time.Second, Control: func(_, _ string, c syscall.RawConn) error {
		var e error
		if err := c.Control(func(fd uintptr) { e = protect(int(fd)) }); err != nil {
			return err
		}
		return e
	}}
	resolver := newPlatformResolver(func(host string) []net.IP {
		protectorState.RLock()
		p := protectorState.value
		protectorState.RUnlock()
		if p == nil {
			return nil
		}
		protectedDNSQueries.Add(1)
		var ips []net.IP
		// Android Network.getAllByName selects the physical Network and retains
		// platform Private DNS/DNS64 behavior. No raw port-53 bypass is needed.
		for _, raw := range strings.Split(p.Resolve(host), ",") {
			if ip := net.ParseIP(strings.TrimSpace(raw)); ip != nil {
				ips = append(ips, ip)
			}
		}
		return ips
	})
	// The pinned Tailscale cache otherwise owns a separate resolver created at
	// package init. Configure it once before starting the first client engine.
	net.DefaultResolver = resolver
	dnscache.Get().Forward = resolver
	d.Resolver = resolver
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.DialContext = d.DialContext
	http.DefaultTransport = tr
}

// CheckBootstrap verifies a fresh DNS lookup and protected HTTPS with VPN routes
// installed. Only a bool leaves native code, never addresses or credentials.
func CheckBootstrap() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	if _, err := net.DefaultResolver.LookupIPAddr(ctx, "tailcat.dev"); err != nil {
		return false
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://tailcat.dev/", nil)
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	defer r.Body.Close()
	return r.StatusCode >= 200 && r.StatusCode < 400
}
