// Package mobile is VPN20's gomobile API, shared by the Android app and clients.
package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lehuunghi/vpn/internal/tailtransport"
	"github.com/tailscale/tailcat"
	"tailscale.com/types/key"
)

func NewIdentity() string { b, _ := key.NewNode().MarshalText(); return string(b) }

func newClient(address, identity string) (*tailcat.Client, error) {
	var k key.NodePrivate
	if err := k.UnmarshalText([]byte(identity)); err != nil || k.IsZero() {
		return nil, errors.New("danh tính thiết bị không hợp lệ")
	}
	if _, err := tailcat.ParseAddr(tailcat.Addr(address)); err != nil {
		return nil, errors.New("địa chỉ Tailcat không hợp lệ")
	}
	return &tailcat.Client{Server: tailcat.Addr(address), Key: k, Logf: func(string, ...any) {}}, nil
}

// Enroll never sends a private key. The Tailcat identity authenticates the
// socket and the VPN20 server derives its public key from that socket.
func Enroll(inviteJSON, wireGuardPublicKey, identity string) (string, error) {
	var invite struct {
		Version   int       `json:"version"`
		Address   string    `json:"address"`
		Token     string    `json:"token"`
		Platform  string    `json:"platform"`
		ExpiresAt time.Time `json:"expiresAt"`
	}
	if len(inviteJSON) > 8192 || json.Unmarshal([]byte(inviteJSON), &invite) != nil || invite.Version != 1 || time.Now().After(invite.ExpiresAt) || (invite.Platform != "client" && invite.Platform != "android" && invite.Platform != "windows") {
		return "", errors.New("mã mời hết hạn hoặc không hợp lệ")
	}
	c, err := newClient(invite.Address, identity)
	if err != nil {
		return "", err
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn, err := c.DialTCPPort(ctx, 51822)
	if err != nil {
		return "", errors.New("không kết nối được máy chủ; kiểm tra Internet và thử lại")
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(20 * time.Second))
	request := map[string]any{"version": 1, "token": invite.Token, "platform": invite.Platform, "wireGuardPublicKey": wireGuardPublicKey}
	if json.NewEncoder(conn).Encode(request) != nil {
		return "", errors.New("không gửi được yêu cầu ghép")
	}
	var response struct {
		Version int    `json:"version"`
		PeerID  string `json:"peerId"`
		Address string `json:"address"`
		Config  string `json:"config"`
		DNS     string `json:"dns,omitempty"`
		Error   string `json:"error"`
	}
	if json.NewDecoder(io.LimitReader(conn, 32768)).Decode(&response) != nil || response.Error != "" || response.Version != 1 || response.Config == "" {
		return "", errors.New("ghép thất bại; tạo mã mời mới và thử lại")
	}
	b, _ := json.Marshal(response)
	return string(b), nil
}

// Session owns a single UDP loopback endpoint. WireGuard keeps the same endpoint
// when Tailcat reconnects; closing it interrupts all blocked reads.
type Session struct {
	sent           atomic.Int64
	received       atomic.Int64
	lastReceived   atomic.Int64
	rejectedSource atomic.Int64
	c              *tailcat.Client
	local          *net.UDPConn
	remote         net.Conn
	mu             sync.Mutex
	source         *net.UDPAddr
	once           sync.Once
	closed         chan struct{}
}

func Connect(address, identity string) (*Session, error) {
	return ConnectOnPort(address, identity, 51830)
}

// ConnectOnPort reserves the IPv4 loopback endpoint before starting Tailcat,
// so an outer transport socket cannot take its port. A port of zero selects
// an ephemeral port for isolated embedders/tests; clients use Connect's default.
func ConnectOnPort(address, identity string, port int) (*Session, error) {
	if port < 0 || port > 65535 {
		return nil, errors.New("invalid loopback port")
	}
	c, err := newClient(address, identity)
	if err != nil {
		return nil, err
	}
	local, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port})
	if err != nil {
		c.Close()
		return nil, errors.New("cổng UDP 51830 đang được sử dụng")
	}
	if err = configureLocalSocket(local); err != nil {
		local.Close()
		c.Close()
		return nil, errors.New("không bảo vệ được cầu UDP nội bộ")
	}
	_ = local.SetReadBuffer(1 << 20)
	_ = local.SetWriteBuffer(1 << 20)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	remote, err := c.DialUDPPort(ctx, 51820)
	if err != nil {
		local.Close()
		c.Close()
		return nil, errors.New("không mở được đường VPN; kiểm tra thiết bị còn được cấp quyền")
	}
	s := &Session{c: c, local: local, remote: remote, closed: make(chan struct{})}
	f := tailtransport.NewFramer(remote)
	go func() {
		defer s.Close()
		b := make([]byte, 65535)
		for {
			n, addr, e := local.ReadFromUDP(b)
			if e != nil {
				return
			}
			s.mu.Lock()
			if s.source == nil {
				s.source = addr
			}
			same := s.source.String() == addr.String()
			s.mu.Unlock()
			if !same {
				s.rejectedSource.Add(1)
				continue
			}
			if f.WritePacket(b[:n]) != nil {
				return
			}
			s.sent.Add(1)
		}
	}()
	go func() {
		defer s.Close()
		for {
			p, e := f.ReadPacket()
			if e != nil {
				return
			}
			s.received.Add(1)
			s.lastReceived.Store(time.Now().UnixMilli())
			s.mu.Lock()
			dst := s.source
			s.mu.Unlock()
			if dst != nil {
				if _, e = local.WriteToUDP(p, dst); e != nil {
					return
				}
			}
		}
	}()
	return s, nil
}

// Stats returns numeric transport diagnostics only, never keys or addresses.
func (s *Session) Stats() string {
	return fmt.Sprintf("sent=%d received=%d rejected_source=%d closed=%t", s.sent.Load(), s.received.Load(), s.rejectedSource.Load(), s.IsClosed())
}

// LastReceivedMillis is UDP data-plane evidence, independent of disco pings.
// The Tailcat peer is authenticated; this timestamp contains no peer identity.
func (s *Session) LastReceivedMillis() int64 { return s.lastReceived.Load() }

func (s *Session) LocalPort() int { return s.local.LocalAddr().(*net.UDPAddr).Port }

func (s *Session) Close() {
	s.once.Do(func() { close(s.closed); s.local.Close(); s.remote.Close(); s.c.Close() })
}
func (s *Session) IsClosed() bool {
	select {
	case <-s.closed:
		return true
	default:
		return false
	}
}

// Path actively probes the current path; an unavailable path is never reported
// as connected just because a local UDP socket was opened.
func (s *Session) Path() string {
	if s.IsClosed() {
		return "disconnected"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	r, err := s.c.DiscoPing(ctx)
	if err != nil {
		return "reconnecting"
	}
	if r.Endpoint != "" {
		return "direct"
	}
	if r.DERPRegionID != 0 {
		return "relay"
	}
	return "connecting"
}
