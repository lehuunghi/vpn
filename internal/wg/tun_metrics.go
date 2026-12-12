package wg

import (
	"sync/atomic"
	"time"

	"golang.zx2c4.com/wireguard/tun"
)

// MeteredTUN counts plaintext IP packets at the OS boundary. Handshakes and
// keepalives never touch this boundary, so they cannot masquerade as LAN data.
// No packet contents or addresses are retained.
type MeteredTUN struct {
	tun.Device
	outPackets, outBytes atomic.Int64
	inPackets, inBytes   atomic.Int64
}

func (t *MeteredTUN) Read(bufs [][]byte, sizes []int, offset int) (int, error) {
	n, err := t.Device.Read(bufs, sizes, offset)
	for _, size := range sizes[:n] {
		if size > 0 {
			t.outPackets.Add(1)
			t.outBytes.Add(int64(size))
		}
	}
	return n, err
}

func (t *MeteredTUN) Write(bufs [][]byte, offset int) (int, error) {
	n, err := t.Device.Write(bufs, offset)
	// NativeTun on Android/Linux returns bytes, although tun.Device's
	// interface comment says packets. Never use this return value as a slice
	// bound. Count a successful batch; conservatively omit partial failures.
	if err == nil {
		for _, b := range bufs {
			if len(b) > offset {
				t.inPackets.Add(1)
				t.inBytes.Add(int64(len(b) - offset))
			}
		}
	}
	return n, err
}

func (t *MeteredTUN) Counters() map[string]int64 {
	return map[string]int64{"tun_out_packets": t.outPackets.Load(), "tun_out_bytes": t.outBytes.Load(), "tun_in_packets": t.inPackets.Load(), "tun_in_bytes": t.inBytes.Load()}
}

// WireGuardCounters deliberately allowlists numeric IPC fields. Never return
// raw IPC: it includes private keys and endpoints.
func WireGuardCounters(ipc string) map[string]int64 {
	return wireGuardCounters(ipc, time.Now())
}
