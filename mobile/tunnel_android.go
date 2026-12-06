//go:build android

package mobile

import (
	"errors"
	"golang.org/x/sys/unix"
	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
)

// Tailcat and upstream wireguard-go are linked into one Go runtime. Loading
// a second independent c-shared Go runtime can corrupt thread-local state.
type Tunnel struct {
	mu     sync.Mutex
	device *device.Device
}

type protectedBind struct{ conn.Bind }

func (b *protectedBind) Open(port uint16) ([]conn.ReceiveFunc, uint16, error) {
	functions, actual, err := b.Bind.Open(port)
	if err != nil {
		return nil, 0, err
	}
	peek, ok := b.Bind.(conn.PeekLookAtSocketFd)
	if !ok {
		b.Bind.Close()
		return nil, 0, errors.New("WireGuard socket protection unavailable")
	}
	protected := 0
	for _, get := range []func() (int, error){peek.PeekLookAtSocketFd4, peek.PeekLookAtSocketFd6} {
		fd, e := get()
		if e != nil || fd < 0 {
			continue
		}
		if e = protectFD(fd); e != nil {
			b.Bind.Close()
			return nil, 0, e
		}
		protected++
	}
	if protected == 0 {
		b.Bind.Close()
		return nil, 0, errors.New("no protected WireGuard sockets")
	}
	return functions, actual, nil
}

// StartTunnel takes ownership of a TUN descriptor detached by VpnService.
// uapi is produced by the official WireGuard Config Java library, never logged.
func StartTunnel(fd int, uapi string) (*Tunnel, error) {
	if fd < 0 {
		return nil, errors.New("invalid Android TUN descriptor")
	}
	tunDevice, _, err := tun.CreateUnmonitoredTUNFromFD(fd)
	if err != nil {
		unix.Close(fd)
		return nil, errors.New("cannot open Android VPN interface")
	}
	d := device.NewDevice(tunDevice, &protectedBind{conn.NewDefaultBind()}, device.NewLogger(device.LogLevelSilent, ""))
	if err = d.IpcSet(uapi); err == nil {
		err = d.Up()
	}
	if err != nil {
		d.Close()
		return nil, errors.New("cannot start protected WireGuard tunnel")
	}
	return &Tunnel{device: d}, nil
}

func (t *Tunnel) Close() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.device != nil {
		t.device.Close()
		t.device = nil
	}
}

func (t *Tunnel) LatestHandshakeMillis() int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.device == nil {
		return 0
	}
	ipc, err := t.device.IpcGet()
	if err != nil {
		return 0
	}
	var latest int64
	for _, line := range strings.Split(ipc, "\n") {
		if !strings.HasPrefix(line, "last_handshake_time_sec=") {
			continue
		}
		seconds, _ := strconv.ParseInt(strings.TrimPrefix(line, "last_handshake_time_sec="), 10, 64)
		if seconds > latest {
			latest = seconds
		}
	}
	return latest * 1000
}

func WireGuardVersion() string {
	if build, ok := debug.ReadBuildInfo(); ok {
		for _, dependency := range build.Deps {
			if dependency.Path == "golang.zx2c4.com/wireguard" {
				return dependency.Version
			}
		}
	}
	return "wireguard-go (embedded)"
}
