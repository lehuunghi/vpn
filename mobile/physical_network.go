package mobile

import (
	"encoding/json"
	"errors"
	"net/netip"
	"strings"
)

// An Android LinkProperties snapshot, never a VPN interface or a routing hint
// obtained by dialing through the process default (which can be the VPN).
type physicalNetwork struct {
	Name      string   `json:"name"`
	Index     int      `json:"index"`
	MTU       int      `json:"mtu"`
	Addresses []string `json:"addresses"`
}

func parsePhysicalNetwork(raw string) (physicalNetwork, []netip.Prefix, error) {
	var state physicalNetwork
	invalid := errors.New("invalid physical network snapshot")
	if len(raw) > 16384 || json.Unmarshal([]byte(raw), &state) != nil || len(state.Name) > 128 ||
		strings.ContainsAny(state.Name, "\x00\r\n") || state.Index < 0 || state.MTU < 0 || state.MTU > 65535 || len(state.Addresses) > 64 {
		return physicalNetwork{}, nil, invalid
	}
	if state.Name == "" && len(state.Addresses) != 0 {
		return physicalNetwork{}, nil, invalid
	}
	var prefixes []netip.Prefix
	seen := make(map[netip.Prefix]bool)
	for _, value := range state.Addresses {
		prefix, err := netip.ParsePrefix(value)
		if err != nil || prefix.Addr().Is4In6() {
			return physicalNetwork{}, nil, invalid
		}
		// Link-local IPv6 needs a scope and is unusable as a remote direct
		// candidate. Keep private IPv4/ULA for direct connections on a LAN.
		if !prefix.Addr().IsGlobalUnicast() || seen[prefix] {
			continue
		}
		seen[prefix] = true
		prefixes = append(prefixes, prefix)
	}
	return state, prefixes, nil
}

// Android can expose an IPv6-only LinkProperties while providing IPv4 through
// a stacked 464XLAT interface. Only a socket explicitly bound to that physical
// Network may supply the missing IPv4 source; never use the process default.
func withPhysicalIPv4(prefixes []netip.Prefix, discover func() (netip.Addr, bool)) []netip.Prefix {
	if len(prefixes) == 0 {
		return prefixes
	}
	for _, prefix := range prefixes {
		if prefix.Addr().Is4() {
			return prefixes
		}
	}
	if address, ok := discover(); ok && address.Is4() && address.IsGlobalUnicast() {
		return append(prefixes, netip.PrefixFrom(address, 32))
	}
	return prefixes
}
