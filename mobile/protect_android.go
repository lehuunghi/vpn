//go:build android

package mobile

import (
	"errors"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/tailscale/tailcat"
	"golang.org/x/sys/unix"
	"tailscale.com/net/netns"
)

// Protector is implemented by the app's single WireGuard VpnService.
type Protector interface{ Protect(fd int) bool }

var protectorState struct {
	sync.RWMutex
	value Protector
}

var protectedUDP, protectedTCP, failedProtection atomic.Int64

// Numeric evidence for instrumentation; no addresses or keys leave native code.
func ProtectedUDPSockets() int64     { return protectedUDP.Load() }
func ProtectedTCPSockets() int64     { return protectedTCP.Load() }
func FailedSocketProtections() int64 { return failedProtection.Load() }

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
	// DERP map HTTPS requests also need protected sockets; Tailcat's magicsock
	// and DERP sockets use the netns hook above.
	d := &net.Dialer{Timeout: 20 * time.Second, Control: func(_, _ string, c syscall.RawConn) error {
		var e error
		if err := c.Control(func(fd uintptr) { e = protect(int(fd)) }); err != nil {
			return err
		}
		return e
	}}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.DialContext = d.DialContext
	http.DefaultTransport = tr
}
