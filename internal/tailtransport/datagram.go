// Package tailtransport carries WireGuard UDP datagrams over Tailcat.
package tailtransport

import (
	"encoding/binary"
	"errors"
	"net"
	"sync"
	"time"
)

// Tailcat permits 1232-byte UDP payloads. A VPN20 frame has a
// 12-byte header. Fragmentation happens before Tailcat, preserving WG packets.
const payloadSize = 1220
const maxPacket = 65535

type assembly struct {
	data         []byte
	seen         uint64
	count, total int
	at           time.Time
}

// Framer has one writer and one reader. Reassembly is bounded to 16 packets
// and 5 seconds; malformed and duplicate frames never grow memory unboundedly.
type Framer struct {
	conn        net.Conn
	writeMu     sync.Mutex
	seq         uint32
	pending     map[uint32]*assembly
	writeBuffer [1232]byte
	readBuffer  [1233]byte
}

func NewFramer(c net.Conn) *Framer { return &Framer{conn: c, pending: make(map[uint32]*assembly)} }

func (f *Framer) WritePacket(p []byte) error {
	if len(p) == 0 || len(p) > maxPacket {
		return errors.New("invalid datagram size")
	}
	f.writeMu.Lock()
	defer f.writeMu.Unlock()
	f.seq++
	n := (len(p) + payloadSize - 1) / payloadSize
	for i := 0; i < n; i++ {
		end := min((i+1)*payloadSize, len(p))
		b := f.writeBuffer[:12+end-i*payloadSize]
		copy(b, "V20\x01")
		binary.BigEndian.PutUint32(b[4:8], f.seq)
		binary.BigEndian.PutUint16(b[8:10], uint16(i))
		binary.BigEndian.PutUint16(b[10:12], uint16(n))
		copy(b[12:], p[i*payloadSize:end])
		if written, err := f.conn.Write(b); err != nil {
			return err
		} else if written != len(b) {
			return errors.New("short datagram write")
		}
	}
	return nil
}

func (f *Framer) ReadPacket() ([]byte, error) {
	b := f.readBuffer[:]
	for {
		n, err := f.conn.Read(b)
		if err != nil {
			return nil, err
		}
		if n < 13 || n > 1232 || string(b[:4]) != "V20\x01" {
			continue
		}
		id := binary.BigEndian.Uint32(b[4:8])
		i := int(binary.BigEndian.Uint16(b[8:10]))
		count := int(binary.BigEndian.Uint16(b[10:12]))
		if count < 1 || count > (maxPacket+payloadSize-1)/payloadSize || i >= count || (i < count-1 && n != 1232) {
			continue
		}
		for k, a := range f.pending {
			if time.Since(a.at) > 5*time.Second {
				delete(f.pending, k)
			}
		}
		// ACKs, handshakes and other complete datagrams must never wait for
		// unrelated packets whose fragments were lost on the network.
		if count == 1 {
			return append([]byte(nil), b[12:n]...), nil
		}
		a := f.pending[id]
		if a == nil {
			if len(f.pending) >= 16 {
				// Keep memory bounded while admitting new packets. Dropping all
				// new traffic until the five-second expiry causes repeated TCP
				// stalls after even a short burst of fragment loss.
				var oldestID uint32
				var oldest *assembly
				for key, candidate := range f.pending {
					if oldest == nil || candidate.at.Before(oldest.at) {
						oldestID, oldest = key, candidate
					}
				}
				delete(f.pending, oldestID)
			}
			a = &assembly{data: make([]byte, min(count*payloadSize, maxPacket)), count: count, at: time.Now()}
			f.pending[id] = a
		}
		if a.count != count || a.seen&(uint64(1)<<i) != 0 {
			continue
		}
		if i*payloadSize+n-12 > len(a.data) {
			delete(f.pending, id)
			continue
		}
		copy(a.data[i*payloadSize:], b[12:n])
		a.seen |= uint64(1) << i
		a.total += n - 12
		if a.total > maxPacket {
			delete(f.pending, id)
			continue
		}
		if a.seen != (uint64(1)<<count)-1 {
			continue
		}
		delete(f.pending, id)
		return a.data[:a.total], nil
	}
}

// Bridge owns both connections and returns when either direction fails.
// allowed is checked for every packet in both directions to enforce revocation
// even for established Tailcat flows.
func Bridge(remote, local net.Conn, allowed func() bool) {
	defer remote.Close()
	defer local.Close()
	f := NewFramer(remote)
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer remote.Close()
		defer local.Close()
		b := make([]byte, maxPacket)
		for {
			n, e := local.Read(b)
			if e != nil || !allowed() {
				return
			}
			if f.WritePacket(b[:n]) != nil {
				return
			}
		}
	}()
	for {
		p, e := f.ReadPacket()
		if e != nil || !allowed() {
			break
		}
		if _, e = local.Write(p); e != nil {
			break
		}
	}
	remote.Close()
	local.Close()
	<-done
}
