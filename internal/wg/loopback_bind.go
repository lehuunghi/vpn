package wg

import (
	"errors"
	"golang.zx2c4.com/wireguard/conn"
	"net"
	"net/netip"
	"sync"
)

// The transport is IPv4 loopback only; Tailcat handles the Internet sockets.
// No WireGuard listener is opened on a LAN or WAN interface.
type loopbackBind struct {
	mu      sync.Mutex
	socket  *net.UDPConn
	control func(*net.UDPConn) error
}

// NewLoopbackBind is shared by the server and Android's embedded WireGuard.
func NewLoopbackBind() conn.Bind { return &loopbackBind{} }

// Android protects even local WireGuard UDP sockets when the VPN owns /0.
// This callback must not bind loopback sockets to a physical network.
func NewLoopbackBindWithControl(control func(*net.UDPConn) error) conn.Bind {
	return &loopbackBind{control: control}
}

func (b *loopbackBind) Open(port uint16) ([]conn.ReceiveFunc, uint16, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.socket != nil {
		return nil, 0, conn.ErrBindAlreadyOpen
	}
	socket, err := net.ListenUDP("udp4", net.UDPAddrFromAddrPort(netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), port)))
	if err != nil {
		return nil, 0, err
	}
	if b.control != nil {
		if err = b.control(socket); err != nil {
			socket.Close()
			return nil, 0, err
		}
	}
	_ = socket.SetReadBuffer(1 << 20)
	_ = socket.SetWriteBuffer(1 << 20)
	b.socket = socket
	receive := func(packets [][]byte, sizes []int, endpoints []conn.Endpoint) (int, error) {
		n, address, err := socket.ReadFromUDPAddrPort(packets[0])
		if err != nil {
			return 0, err
		}
		sizes[0] = n
		endpoints[0] = &conn.StdNetEndpoint{AddrPort: address}
		return 1, nil
	}
	return []conn.ReceiveFunc{receive}, socket.LocalAddr().(*net.UDPAddr).AddrPort().Port(), nil
}
func (b *loopbackBind) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.socket == nil {
		return nil
	}
	err := b.socket.Close()
	b.socket = nil
	return err
}
func (b *loopbackBind) SetMark(mark uint32) error {
	if mark != 0 {
		return errors.New("internal loopback listener does not support routing marks")
	}
	return nil
}
func (b *loopbackBind) Send(packets [][]byte, endpoint conn.Endpoint) error {
	destination, ok := endpoint.(*conn.StdNetEndpoint)
	if !ok || !destination.Addr().IsLoopback() {
		return conn.ErrWrongEndpointType
	}
	b.mu.Lock()
	socket := b.socket
	b.mu.Unlock()
	if socket == nil {
		return net.ErrClosed
	}
	for _, packet := range packets {
		if _, err := socket.WriteToUDPAddrPort(packet, destination.AddrPort); err != nil {
			return err
		}
	}
	return nil
}
func (b *loopbackBind) ParseEndpoint(text string) (conn.Endpoint, error) {
	address, err := netip.ParseAddrPort(text)
	if err != nil {
		return nil, err
	}
	if !address.Addr().Is4() || !address.Addr().IsLoopback() {
		return nil, conn.ErrWrongEndpointType
	}
	return &conn.StdNetEndpoint{AddrPort: address}, nil
}
func (*loopbackBind) BatchSize() int { return 1 }
