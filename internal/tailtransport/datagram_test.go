package tailtransport

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"testing"
	"time"
)

type queuedDatagrams struct {
	net.Conn
	packets [][]byte
}

func (c *queuedDatagrams) Write(p []byte) (int, error) {
	c.packets = append(c.packets, append([]byte(nil), p...))
	return len(p), nil
}

func (c *queuedDatagrams) Read(p []byte) (int, error) {
	if len(c.packets) == 0 {
		return 0, io.EOF
	}
	b := c.packets[0]
	c.packets = c.packets[1:]
	return copy(p, b), nil
}

func TestPacketLossDoesNotBlockLaterDatagrams(t *testing.T) {
	for _, size := range []int{24, 1500} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			wire := &queuedDatagrams{}
			writer := NewFramer(wire)
			for range 16 {
				start := len(wire.packets)
				if err := writer.WritePacket(make([]byte, 1500)); err != nil {
					t.Fatal(err)
				}
				// Simulate loss of the second fragment of sixteen WG packets.
				wire.packets = wire.packets[:start+1]
			}
			want := bytes.Repeat([]byte{42}, size)
			if err := writer.WritePacket(want); err != nil {
				t.Fatal(err)
			}
			reader := NewFramer(wire)
			got, err := reader.ReadPacket()
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("incomplete packets blocked new datagram: %v", err)
			}
			if len(reader.pending) > 16 {
				t.Fatal("unbounded reassembly")
			}
		})
	}
}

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

func TestReassemblyOrderDuplicatesAndReturnedOwnership(t *testing.T) {
	for _, size := range []int{1, 1220, 1221, 1312, 9000, 65535} {
		wire := &queuedDatagrams{}
		writer := NewFramer(wire)
		want := bytes.Repeat([]byte{42}, size)
		if err := writer.WritePacket(want); err != nil {
			t.Fatal(err)
		}
		// Reverse fragments and duplicate each one, including the final fragment.
		frames := wire.packets
		wire.packets = nil
		for i := len(frames) - 1; i >= 0; i-- {
			wire.packets = append(wire.packets, frames[i], frames[i])
		}
		reader := NewFramer(wire)
		got, err := reader.ReadPacket()
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("reorder/duplicate at %d: %v", size, err)
		}
		wire.packets = nil
		if err := writer.WritePacket([]byte("next packet")); err != nil {
			t.Fatal(err)
		}
		if _, err := reader.ReadPacket(); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("returned packet reused at %d", size)
		}
	}
}
