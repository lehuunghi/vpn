package mobile

import (
	"net/netip"
	"testing"
)

func TestPhysicalNetworkPreservesHostAddressesAndBothFamilies(t *testing.T) {
	state, prefixes, err := parsePhysicalNetwork(`{"name":"rmnet_data0","index":7,"mtu":1420,"addresses":["192.0.0.4/32","2001:db8::123/64","fd00::123/64","fe80::123/64","127.0.0.1/8","224.0.0.1/4","0.0.0.0/0","2001:db8::123/64"]}`)
	if err != nil || state.Name != "rmnet_data0" || len(prefixes) != 3 {
		t.Fatalf("physical interface families not preserved: %v, count=%d", err, len(prefixes))
	}
	if prefixes[1].String() != "2001:db8::123/64" {
		t.Fatal("IPv6 host address was masked to a network, preventing direct discovery")
	}
}

func TestPhysicalIPv4DiscoveryOnlyCompletesAnIPv6Underlay(t *testing.T) {
	v6 := netip.MustParsePrefix("2001:db8::20/64")
	v4 := netip.MustParsePrefix("192.0.2.20/24")
	calls := 0
	discover := func() (netip.Addr, bool) { calls++; return netip.MustParseAddr("192.0.0.4"), true }
	if len(withPhysicalIPv4(nil, discover)) != 0 || calls != 0 {
		t.Fatal("network loss opened a socket")
	}
	if len(withPhysicalIPv4([]netip.Prefix{v4, v6}, discover)) != 2 || calls != 0 {
		t.Fatal("dual stack opened an unnecessary socket")
	}
	completed := withPhysicalIPv4([]netip.Prefix{v6}, discover)
	if len(completed) != 2 || calls != 1 || completed[1].String() != "192.0.0.4/32" {
		t.Fatal("464XLAT source was lost")
	}
	for _, bad := range []string{"127.0.0.1", "0.0.0.0", "2001:db8::30"} {
		result := withPhysicalIPv4([]netip.Prefix{v6}, func() (netip.Addr, bool) { return netip.MustParseAddr(bad), true })
		if len(result) != 1 {
			t.Fatal("invalid IPv4 source was advertised")
		}
	}
}

func TestPhysicalNetworkRejectsCorruptSnapshotsAndAcceptsLoss(t *testing.T) {
	for _, raw := range []string{`{`, `{"name":"wlan0","addresses":["bad"]}`, `{"addresses":["10.0.0.2/24"]}`, `{"name":"wlan0","index":-1}`, `{"name":"wlan0","mtu":999999}`, `{"name":"wlan0","addresses":["::ffff:192.0.2.1/128"]}`} {
		if _, _, err := parsePhysicalNetwork(raw); err == nil {
			t.Fatal("accepted corrupt network snapshot")
		}
	}
	state, prefixes, err := parsePhysicalNetwork(`{"name":"","addresses":[]}`)
	if err != nil || state.Name != "" || len(prefixes) != 0 {
		t.Fatal("network loss did not clear physical addresses")
	}
}
