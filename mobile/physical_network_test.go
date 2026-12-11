package mobile

import "testing"

func TestPhysicalNetworkPreservesHostAddressesAndBothFamilies(t *testing.T) {
	state, prefixes, err := parsePhysicalNetwork(`{"name":"rmnet_data0","index":7,"mtu":1420,"addresses":["192.0.0.4/32","2001:db8::123/64","fd00::123/64","fe80::123/64","127.0.0.1/8","224.0.0.1/4","0.0.0.0/0","2001:db8::123/64"]}`)
	if err != nil || state.Name != "rmnet_data0" || len(prefixes) != 3 {
		t.Fatalf("physical interface families not preserved: %v, count=%d", err, len(prefixes))
	}
	if prefixes[1].String() != "2001:db8::123/64" {
		t.Fatal("IPv6 host address was masked to a network, preventing direct discovery")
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
