//go:build android

package mobile

import (
	"errors"
	"net"
	"net/http"
	"syscall"
	"time"

	"tailscale.com/net/netns"
)

// Protector is implemented by the app's single WireGuard VpnService.
type Protector interface{ Protect(fd int) bool }

func SetProtector(p Protector) {
	protect := func(fd int) error {
		if p == nil || !p.Protect(fd) {
			return errors.New("Android refused socket protection")
		}
		return nil
	}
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
