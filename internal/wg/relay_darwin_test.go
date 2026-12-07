package wg_test

import (
	"github.com/lehuunghi/vpn/internal/wg"
	"os"
	"testing"
)

func prepareRelayTest(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("macOS relay host adapter requires root")
	}
}
func prepareRelayNetwork(t *testing.T, be wg.Backend, port int) {}
func checkRelayHostAccess(t *testing.T, client relayClient)     {}
