package wg

import (
	"errors"
	"golang.zx2c4.com/wireguard/conn"
	"net"
	"net/netip"
	"testing"
	"time"
)

func TestInternalBindRejectsExternalEndpointsAndClosesReads(t *testing.T) {
	b := &loopbackBind{}
	functions, port, err := b.Open(0)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if !b.socket.LocalAddr().(*net.UDPAddr).IP.IsLoopback() {
		t.Fatal("listener exposed beyond loopback")
	}
	if _, err = b.ParseEndpoint("192.168.1.10:51820"); err == nil {
		t.Fatal("external endpoint accepted")
	}
	if err = b.Send([][]byte{[]byte("reject")}, &conn.StdNetEndpoint{AddrPort: netip.MustParseAddrPort("192.168.1.10:51820")}); err == nil {
		t.Fatal("external packet sent")
	}
	peer, err := net.DialUDP("udp4", nil, net.UDPAddrFromAddrPort(netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), port)))
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	peer.Write([]byte("internal"))
	packets := [][]byte{make([]byte, 128)}
	sizes := make([]int, 1)
	endpoints := make([]conn.Endpoint, 1)
	if count, err := functions[0](packets, sizes, endpoints); err != nil || count != 1 || string(packets[0][:sizes[0]]) != "internal" {
		t.Fatalf("internal receive failed: %v", err)
	}
	if err = b.Send([][]byte{[]byte("reply")}, endpoints[0]); err != nil {
		t.Fatal(err)
	}
	peer.SetReadDeadline(time.Now().Add(time.Second))
	buffer := make([]byte, 16)
	if n, err := peer.Read(buffer); err != nil || string(buffer[:n]) != "reply" {
		t.Fatalf("internal reply failed: %v", err)
	}
	done := make(chan error, 1)
	go func() { _, err := functions[0](packets, sizes, endpoints); done <- err }()
	b.Close()
	select {
	case err := <-done:
		if !errors.Is(err, net.ErrClosed) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("Close did not interrupt receive")
	}
}

func TestLoopbackProtectionRunsBeforeUseAndClosesOnFailure(t *testing.T) {
	var opened *net.UDPConn
	refused := errors.New("protection refused")
	b := NewLoopbackBindWithControl(func(socket *net.UDPConn) error { opened = socket; return refused })
	if _, _, err := b.Open(0); !errors.Is(err, refused) {
		t.Fatal("protection failure ignored")
	}
	if opened == nil {
		t.Fatal("protection not called")
	}
	if _, err := opened.WriteToUDP([]byte("blocked"), &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 9}); !errors.Is(err, net.ErrClosed) {
		t.Fatal("refused socket left open")
	}
}
