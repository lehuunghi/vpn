package tailtransport

import (
	"fmt"
	"net"
	"testing"
)

// Fixed, allocation-free wire isolates framing CPU/GC from UDP and DERP RTT.
// This is not a WAN or Android device speed measurement.
type benchmarkWire struct {
	net.Conn
	frames      [54][1232]byte
	sizes       [54]int
	write, read int
}

func (c *benchmarkWire) Write(p []byte) (int, error) {
	c.sizes[c.write] = copy(c.frames[c.write][:], p)
	c.write++
	return len(p), nil
}
func (c *benchmarkWire) Read(p []byte) (int, error) {
	n := copy(p, c.frames[c.read][:c.sizes[c.read]])
	c.read++
	if c.read == c.write {
		c.read = 0
		c.write = 0
	}
	return n, nil
}
func BenchmarkFramerPacket(b *testing.B) {
	for _, size := range []int{148, 1220, 1312, 65535} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			wire := new(benchmarkWire)
			writer, reader := NewFramer(wire), NewFramer(wire)
			packet := make([]byte, size)
			packet[size-1] = 42
			b.SetBytes(int64(size))
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				if err := writer.WritePacket(packet); err != nil {
					b.Fatal(err)
				}
				got, err := reader.ReadPacket()
				if err != nil || len(got) != size || got[size-1] != 42 {
					b.Fatal("corrupt packet", err)
				}
			}
		})
	}
}
