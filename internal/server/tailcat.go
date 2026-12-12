package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/lehuunghi/vpn/internal/engine"
	"github.com/lehuunghi/vpn/internal/tailtransport"
	"github.com/lehuunghi/vpn/internal/wg"
	"github.com/skip2/go-qrcode"
	"github.com/tailscale/tailcat"
	"tailscale.com/tailcfg"
	"tailscale.com/types/key"
)

const enrollmentPort = 51822
const tailcatVPNPort = 51820
const networkConfigPort = 51823

// LAN publication remains an administrator choice. Clients refresh this exact
// split snapshot on connect, never all private ranges or host adapters.
func (s *Server) clientNetworkRoutes() ([]string, error) {
	routes := []string{s.cfg.Subnet4.Masked().String()}
	if s.cfg.Subnet6.IsValid() {
		routes = append(routes, s.cfg.Subnet6.Masked().String())
	}
	configured, err := engine.ParsePrefixes(s.eng.Settings().ClientRoutes)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, route := range routes {
		seen[route] = true
	}
	for _, p := range configured {
		if privateLANPrefix(p) && !seen[p.Masked().String()] {
			routes = append(routes, p.Masked().String())
			seen[p.Masked().String()] = true
		}
	}
	if len(routes) > 64 {
		return nil, errors.New("too many client routes")
	}
	return routes, nil
}

func privateLANPrefix(p netip.Prefix) bool {
	p = p.Masked()
	for _, raw := range []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"} {
		lan := netip.MustParsePrefix(raw)
		if p.Bits() >= lan.Bits() && lan.Contains(p.Addr()) {
			return true
		}
	}
	return false
}

func (s *Server) handleTailcatStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	legacy, err := s.eng.Store().GetSetting(r.Context(), "relay.v1")
	if err != nil {
		writeError(w, 500, "Không đọc được trạng thái chuyển đổi.")
		return
	}
	var old struct {
		Enabled bool `json:"enabled"`
	}
	json.Unmarshal([]byte(legacy), &old)
	writeJSON(w, 200, map[string]any{"enabled": s.cfg.Tailcat, "migrationRequired": old.Enabled, "message": "Ghép lại thiết bị bằng VPN20 Client. Dữ liệu, khóa WireGuard, IP và peer cũ được giữ nguyên; thiết bị ghép mới nhận peer riêng."})
}

type tailcatIdentity struct {
	Key    key.NodePrivate
	PSK    tailcat.PresharedKey
	Region *tailcfg.DERPRegion
}

type tailcatRuntime struct {
	data, enroll *tailcat.Server
	mu           sync.Mutex
	flows        map[key.NodePublic]map[net.Conn]bool
	inviteMu     sync.Mutex
}

// The two identities have separate secrets and listeners. Possessing an invite
// address only permits registration, never access to the WireGuard UDP port.
func (s *Server) startTailcat(ctx context.Context) error {
	t := s.tailcat
	load := func(name string) (*tailcat.Server, error) {
		raw, err := s.eng.Store().GetSetting(ctx, "tailcat.identity."+name)
		if err != nil {
			return nil, err
		}
		var id tailcatIdentity
		if raw == "" {
			id.Key = key.NewNode()
			id.PSK = tailcat.NewPresharedKey()
			b, _ := json.Marshal(id)
			if err = s.eng.Store().SetSetting(ctx, "tailcat.identity."+name, string(b)); err != nil {
				return nil, err
			}
		} else if err = json.Unmarshal([]byte(raw), &id); err != nil {
			return nil, errors.New("invalid saved Tailcat identity")
		}
		if id.Key.IsZero() || id.PSK == (tailcat.PresharedKey{}) {
			return nil, errors.New("incomplete saved Tailcat identity")
		}
		return &tailcat.Server{Key: id.Key, PresharedKey: id.PSK, Region: id.Region, Logf: func(string, ...any) {}}, nil
	}
	var err error
	if t.data, err = load("vpn"); err != nil {
		return err
	}
	if t.enroll, err = load("enrollment"); err != nil {
		return err
	}
	t.data.AllowClient = func(k key.NodePublic) bool { return s.eng.Store().TailcatAllowed(ctx, k.String()) }
	networkSlots := make(chan struct{}, 8)
	t.data.OnTCP = func(port uint16) func(net.Conn) {
		if port != networkConfigPort {
			return nil
		}
		return func(c net.Conn) {
			defer c.Close()
			select {
			case networkSlots <- struct{}{}:
				defer func() { <-networkSlots }()
			default:
				return
			}
			c.SetDeadline(time.Now().Add(8 * time.Second))
			k, ok := t.data.PeerKey(c.RemoteAddr())
			if !ok {
				return
			}
			id, err := s.eng.Store().TailcatPeerID(ctx, k.String())
			if err != nil || !s.eng.PeerActive(id) {
				return
			}
			var request struct {
				Version int `json:"version"`
			}
			if json.NewDecoder(io.LimitReader(c, 1024)).Decode(&request) != nil || request.Version != 1 {
				return
			}
			routes, err := s.clientNetworkRoutes()
			if err != nil || !s.eng.Store().TailcatAllowed(ctx, k.String()) || !s.eng.PeerActive(id) {
				return
			}
			json.NewEncoder(c).Encode(map[string]any{"version": 1, "routes": routes, "dns": s.eng.Settings().DNS})
		}
	}
	t.data.OnUDP = func(port uint16) func(tailcat.ConnPacketConn) {
		if port != tailcatVPNPort {
			return nil
		}
		return func(c tailcat.ConnPacketConn) {
			defer c.Close()
			k, ok := t.data.PeerKey(c.RemoteAddr())
			if !ok {
				return
			}
			peerID, err := s.eng.Store().TailcatPeerID(ctx, k.String())
			if err != nil {
				return
			}
			allowed := func() bool { return ctx.Err() == nil && s.eng.PeerActive(peerID) }
			if !allowed() {
				return
			}
			t.mu.Lock()
			previous := t.flows[k]
			// One authenticated Tailcat identity belongs to one WG peer/device.
			// UDP Close has no FIN: stale flows otherwise survive for two minutes
			// and exhaust admission while a phone switches networks. Roaming must
			// replace the carrier immediately, without replacing keys or the peer.
			t.flows[k] = map[net.Conn]bool{c: true}
			t.mu.Unlock()
			for old := range previous {
				_ = old.Close()
			}
			defer func() {
				t.mu.Lock()
				delete(t.flows[k], c)
				if len(t.flows[k]) == 0 {
					delete(t.flows, k)
				}
				t.mu.Unlock()
			}()
			local, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: s.cfg.ListenPort})
			if err != nil {
				return
			}
			// Small Windows default UDP buffers drop bursts before WireGuard
			// can drain them, especially when a relay delivers queued packets.
			// Buffer sizing is advisory; OS limits must not prevent startup.
			_ = local.SetReadBuffer(1 << 20)
			_ = local.SetWriteBuffer(1 << 20)
			tailtransport.Bridge(c, local, allowed)
		}
	}
	// Limit registration handlers independently from the VPN data plane.
	slots := make(chan struct{}, 8)
	t.enroll.OnTCP = func(port uint16) func(net.Conn) {
		if port != enrollmentPort {
			return nil
		}
		return func(c net.Conn) {
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
			default:
				c.Close()
				return
			}
			s.enrollTailcat(ctx, c)
		}
	}
	for name, node := range map[string]*tailcat.Server{"vpn": t.data, "enrollment": t.enroll} {
		startCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		err = node.StartContext(startCtx)
		cancel()
		if err != nil {
			t.close()
			return errors.New("Tailcat startup failed; check outbound Internet and DERP access")
		}
		ci, e := tailcat.ParseAddr(node.TailcatAddr())
		if e != nil {
			t.close()
			return e
		}
		var region *tailcfg.DERPRegion
		if len(ci.Region) > 0 {
			region = ci.Region[0]
		}
		b, _ := json.Marshal(tailcatIdentity{Key: node.Key, PSK: node.PresharedKey, Region: region})
		if err = s.eng.Store().SetSetting(ctx, "tailcat.identity."+name, string(b)); err != nil {
			t.close()
			return err
		}
	}
	go func() {
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				// Include admitted peers with no active UDP flow. Revocation
				// must remove the Tailcat identity even for an idle client.
				for k := range t.data.Status().Peer {
					if !s.eng.Store().TailcatAllowed(ctx, k.String()) {
						t.mu.Lock()
						for c := range t.flows[k] {
							c.Close()
						}
						t.mu.Unlock()
						t.data.DisconnectClient(k)
					}
				}
			}
		}
	}()
	return nil
}

func (t *tailcatRuntime) close() {
	if t == nil {
		return
	}
	if t.enroll != nil {
		t.enroll.Close()
	}
	if t.data != nil {
		t.data.Close()
	}
}

type tailcatInvite struct {
	Version   int       `json:"version"`
	Address   string    `json:"address"`
	Token     string    `json:"token"`
	Platform  string    `json:"platform"`
	ExpiresAt time.Time `json:"expiresAt"`
}

func (s *Server) handleTailcatInvite(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.tailcat == nil || s.tailcat.enroll == nil {
		writeError(w, 503, "Tailcat chưa sẵn sàng; kiểm tra Internet và DERP đi ra của máy chủ.")
		return
	}
	var in struct {
		Platform string `json:"platform"`
		Name     string `json:"name"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if in.Platform == "" {
		in.Platform = "client"
	}
	token, expires, err := s.eng.Store().NewTailcatInvite(r.Context(), in.Platform, strings.TrimSpace(in.Name), 10*time.Minute)
	if err != nil {
		writeError(w, 400, "Không tạo được mã mời; kiểm tra tên thiết bị.")
		return
	}
	i := tailcatInvite{1, string(s.tailcat.enroll.TailcatAddr()), token, in.Platform, expires}
	b, _ := json.Marshal(i)
	png, err := qrcode.Encode(string(b), qrcode.Medium, 512)
	if err != nil {
		writeError(w, 500, "Không tạo được QR.")
		return
	}
	s.audit(r, "tailcat.invite_created", in.Platform, "")
	writeJSON(w, 201, map[string]any{"invite": i, "qr": "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)})
}

type enrollmentRequest struct {
	Version            int    `json:"version"`
	Token              string `json:"token"`
	Platform           string `json:"platform"`
	WireGuardPublicKey string `json:"wireGuardPublicKey"`
}

// This protocol is newline-delimited JSON over a single authenticated Tailcat
// TCP connection. It is never mounted on the dashboard's HTTP router.
func (s *Server) enrollTailcat(ctx context.Context, c net.Conn) {
	defer c.Close()
	c.SetDeadline(time.Now().Add(20 * time.Second))
	enc := json.NewEncoder(c)
	fail := func() {
		enc.Encode(map[string]string{"error": "Không ghép được thiết bị. Hãy tạo mã mời mới và thử lại."})
	}
	var in enrollmentRequest
	if json.NewDecoder(io.LimitReader(c, 8192)).Decode(&in) != nil || in.Version != 1 {
		fail()
		return
	}
	pub, err := wg.ParseKey(in.WireGuardPublicKey)
	if err != nil || pub == (wg.Key{}) {
		fail()
		return
	}
	node, ok := s.tailcat.enroll.PeerKey(c.RemoteAddr())
	if !ok {
		fail()
		return
	}
	// Serialize creation so address allocation cannot race with another invite.
	s.tailcat.inviteMu.Lock()
	defer s.tailcat.inviteMu.Unlock()
	name, err := s.eng.Store().ConsumeTailcatInvite(ctx, in.Token, in.Platform)
	if err != nil {
		fail()
		return
	}
	routes, err := s.clientNetworkRoutes()
	if err != nil {
		fail()
		return
	}
	mtu, keepalive := 1280, 25
	p, err := s.eng.CreatePeer(ctx, engine.PeerInput{Name: name, PublicKey: pub.String(), ClientRoutes: strings.Join(routes, ", "), MTU: &mtu, Keepalive: &keepalive})
	if err != nil {
		fail()
		return
	}
	if err = s.eng.Store().BindTailcatDevice(ctx, node.String(), p.ID); err != nil {
		s.eng.DeletePeer(ctx, p.ID)
		fail()
		return
	}
	address := p.IPv4 + "/32"
	if p.IPv6 != "" {
		address += ", " + p.IPv6 + "/128"
	}
	config := fmt.Sprintf("[Interface]\nAddress = %s\nMTU = 1280\n\n[Peer]\nPublicKey = %s\nAllowedIPs = %s\nEndpoint = 127.0.0.1:51830\nPersistentKeepalive = 25\n", address, s.eng.ServerPublicKey(), p.ClientRoutes)
	if p.PresharedKey != "" {
		config += "PresharedKey = " + p.PresharedKey + "\n"
	}
	enc.Encode(map[string]any{"version": 1, "peerId": p.ID, "address": string(s.tailcat.data.TailcatAddr()), "config": config, "dns": s.eng.Settings().DNS})
}
