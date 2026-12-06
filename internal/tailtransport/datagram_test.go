package tailtransport

import (
	"bytes"
	"net"
	"testing"
	"time"
)

func udpPair(t *testing.T) (net.Conn, net.Conn) {
	t.Helper()
	a, e := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if e != nil {
		t.Fatal(e)
	}
	b, e := net.DialUDP("udp4", nil, a.LocalAddr().(*net.UDPAddr))
	if e != nil {
		t.Fatal(e)
	}
	// A connected wrapper keeps actual datagram semantics on the listening end.
	t.Cleanup(func() { a.Close(); b.Close() })
	return &udpPeer{UDPConn: a, dst: b.LocalAddr().(*net.UDPAddr)}, b
}

type udpPeer struct {
	*net.UDPConn
	dst *net.UDPAddr
}

func (c *udpPeer) Write(p []byte) (int, error) { return c.WriteToUDP(p, c.dst) }

func TestFragmentDatagramBoundaries(t *testing.T) {
	a, b := udpPair(t)
	a.SetDeadline(time.Now().Add(5 * time.Second))
	b.SetDeadline(time.Now().Add(5 * time.Second))
	x, y := NewFramer(a), NewFramer(b)
	for _, size := range []int{1, 32, 148, 1220, 1221, 1500, 9000} {
		want := bytes.Repeat([]byte{byte(size)}, size)
		if err := x.WritePacket(want); err != nil {
			t.Fatal(err)
		}
		got, err := y.ReadPacket()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(want, got) {
			t.Fatalf("datagram corrupted at %d", size)
		}
	}
}

func TestFramerRejectsMalformedAndOversize(t *testing.T) {
	a, b := udpPair(t)
	a.SetDeadline(time.Now().Add(2 * time.Second))
	b.SetDeadline(time.Now().Add(2 * time.Second))
	x, y := NewFramer(a), NewFramer(b)
	if x.WritePacket(make([]byte, 65536)) == nil {
		t.Fatal("oversized packet accepted")
	}
	a.Write([]byte("invalid"))
	a.Write([]byte("V20\x01\x00\x00\x00\x01\xff\xff\xff\xffbad"))
	if err := x.WritePacket([]byte("valid")); err != nil {
		t.Fatal(err)
	}
	got, err := y.ReadPacket()
	if err != nil || string(got) != "valid" {
		t.Fatal("malformed packet polluted next datagram", err)
	}
}
