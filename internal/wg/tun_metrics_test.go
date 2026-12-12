package wg

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"golang.zx2c4.com/wireguard/tun"
)

type metricsFixture struct {
	tun.Device
	fail        bool
	bytesResult bool
}

func (f *metricsFixture) Read(bufs [][]byte, sizes []int, offset int) (int, error) {
	if f.fail {
		return 0, errors.New("closed")
	}
	sizes[0] = copy(bufs[0][offset:], []byte{1, 2, 3})
	return 1, nil
}
func (f *metricsFixture) Write(bufs [][]byte, offset int) (int, error) {
	if f.fail {
		return 0, errors.New("closed")
	}
	if f.bytesResult {
		total := 0
		for _, b := range bufs {
			total += len(b) - offset
		}
		return total, nil
	}
	return len(bufs), nil
}
func TestTUNMetricsExcludeFailedIO(t *testing.T) {
	f := &metricsFixture{bytesResult: true}
	m := &MeteredTUN{Device: f}
	_, _ = m.Read([][]byte{make([]byte, 20)}, make([]int, 1), 4)
	_, _ = m.Write([][]byte{{0, 0, 9, 8}}, 2)
	f.fail = true
	_, _ = m.Read([][]byte{make([]byte, 20)}, make([]int, 1), 4)
	_, _ = m.Write([][]byte{{0, 0, 9, 8}}, 2)
	want := map[string]int64{"tun_out_packets": 1, "tun_out_bytes": 3, "tun_in_packets": 1, "tun_in_bytes": 2}
	if got := m.Counters(); !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected data evidence: %v", got)
	}
}
func TestWireGuardDiagnosticsNeverReturnSecrets(t *testing.T) {
	ipc := "private_key=secret\npublic_key=peer\npreshared_key=secret\nendpoint=secret\nrx_bytes=120\ntx_bytes=240\nlast_handshake_time_sec=100\nrx_bytes=10\nrx_bytes=-1\ntx_bytes=invalid\n"
	want := map[string]int64{"wg_rx_bytes": 130, "wg_tx_bytes": 240, "handshake_age_seconds": 5}
	if got := wireGuardCounters(ipc, time.Unix(105, 0)); !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected safe fields: %v", got)
	}
}
