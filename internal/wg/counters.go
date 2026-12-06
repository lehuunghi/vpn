package wg

import (
	"strconv"
	"strings"
	"time"
)

func wireGuardCounters(ipc string, now time.Time) map[string]int64 {
	m := map[string]int64{"wg_rx_bytes": 0, "wg_tx_bytes": 0, "handshake_age_seconds": -1}
	var last int64
	for _, line := range strings.Split(ipc, "\n") {
		name, raw, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		if name != "rx_bytes" && name != "tx_bytes" && name != "last_handshake_time_sec" {
			continue
		}
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v < 0 {
			continue
		}
		switch name {
		case "rx_bytes":
			m["wg_rx_bytes"] += v
		case "tx_bytes":
			m["wg_tx_bytes"] += v
		case "last_handshake_time_sec":
			if v > last {
				last = v
			}
		}
	}
	if last > 0 {
		m["handshake_age_seconds"] = max(0, now.Unix()-last)
	}
	return m
}
