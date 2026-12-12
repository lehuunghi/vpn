//go:build android

package mobile

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/lehuunghi/vpn/internal/wg"
	"golang.org/x/sys/unix"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

// Tailcat and upstream wireguard-go are linked into one Go runtime. Loading
// a second independent c-shared Go runtime can corrupt thread-local state.
type Tunnel struct {
	mu     sync.Mutex
	device *device.Device
	peers  []device.NoisePublicKey
	meter  *wg.MeteredTUN
}

var currentMeter atomic.Pointer[wg.MeteredTUN]

// TunnelPackets reports only IP packet counts, including to tests in another
// app/UID. A handshake or off-VPN shortcut cannot increment these counters.
func TunnelPackets() string {
	if m := currentMeter.Load(); m != nil {
		b, _ := json.Marshal(m.Counters())
		return string(b)
	}
	return "{}"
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
	meter := &wg.MeteredTUN{Device: tunDevice}
	d := device.NewDevice(meter, wg.NewLoopbackBindWithControl(configureLocalSocket), device.NewLogger(device.LogLevelSilent, ""))
	if err = d.IpcSet(uapi); err == nil {
		err = d.Up()
	}
	if err != nil {
		d.Close()
		return nil, errors.New("cannot start protected WireGuard tunnel")
	}
	t := &Tunnel{device: d, meter: meter}
	currentMeter.Store(meter)
	for _, line := range strings.Split(uapi, "\n") {
		if !strings.HasPrefix(line, "public_key=") {
			continue
		}
		decoded, err := hex.DecodeString(strings.TrimPrefix(line, "public_key="))
		if err != nil || len(decoded) != 32 {
			continue
		}
		var key device.NoisePublicKey
		copy(key[:], decoded)
		t.peers = append(t.peers, key)
	}
	return t, nil
}

// RequestHandshake wakes the existing peer after underlay reconnection or an
// idle period. The official WireGuard implementation enforces its own rate
// limit; keys and the Android TUN are retained.
func (t *Tunnel) RequestHandshake() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.device == nil {
		return
	}
	for _, key := range t.peers {
		if peer := t.device.LookupPeer(key); peer != nil {
			_ = peer.SendHandshakeInitiation(false)
		}
	}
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

// Stats contains numeric counters only. It never exposes the raw WG IPC.
func (t *Tunnel) Stats() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	m := t.meter.Counters()
	if t.device != nil {
		if ipc, err := t.device.IpcGet(); err == nil {
			for name, value := range wg.WireGuardCounters(ipc) {
				m[name] = value
			}
		}
	}
	b, _ := json.Marshal(m)
	return string(b)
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
