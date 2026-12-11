package clientprofile

import (
	"net/netip"
	"testing"
)

func TestPrivateLANEntirePrefix(t *testing.T) {
	for _, value := range []string{"10.1.1.1/1", "172.16.1.1/8", "192.168.1.1/8", "fc00::1/1", "0.0.0.0/0", "8.8.8.0/24"} {
		if privateLAN(netip.MustParsePrefix(value)) {
			t.Fatalf("route captures public Internet: %s", value)
		}
	}
	for _, value := range []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/21", "192.168.88.77/32", "fd12::/64"} {
		if !privateLAN(netip.MustParsePrefix(value)) {
			t.Fatalf("private route rejected: %s", value)
		}
	}
}
