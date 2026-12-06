package server

import (
	"net"
	"net/http"
	"net/netip"
	"sort"
	"strings"
)

type lanNetwork struct {
	Interface string `json:"interface"`
	Address   string `json:"address"`
	Prefix    string `json:"prefix"`
}

// Discovery is advisory: the administrator selects which networks to publish.
// Never add host adapters to client profiles without that selection.
func lanCandidate(name, raw, tunnel string, vpn []netip.Prefix) (lanNetwork, bool) {
	p, err := netip.ParsePrefix(raw)
	if err != nil || strings.EqualFold(name, tunnel) || !privateLANPrefix(p) {
		return lanNetwork{}, false
	}
	for _, subnet := range vpn {
		if subnet.IsValid() && p.Overlaps(subnet) {
			return lanNetwork{}, false
		}
	}
	return lanNetwork{Interface: name, Address: p.Addr().String(), Prefix: p.Masked().String()}, true
}

func (s *Server) handleLANNetworks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	interfaces, err := net.Interfaces()
	if err != nil {
		writeError(w, 500, "Không đọc được card mạng của Server.")
		return
	}
	result := make([]lanNetwork, 0)
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			if candidate, ok := lanCandidate(iface.Name, addr.String(), s.cfg.Iface, []netip.Prefix{s.cfg.Subnet4, s.cfg.Subnet6}); ok {
				result = append(result, candidate)
			}
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Interface != result[j].Interface {
			return result[i].Interface < result[j].Interface
		}
		return result[i].Prefix < result[j].Prefix
	})
	writeJSON(w, 200, result)
}
