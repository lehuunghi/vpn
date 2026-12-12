package mobile

import (
	"context"
	"encoding/binary"
	"io"
	"net"
	"strings"

	"golang.org/x/net/dns/dnsmessage"
)

// Adapt a platform Network-bound resolver to Go's DNS cache/dialers. net.Pipe
// is intentionally a stream Conn: Go's resolver uses DNS-over-stream framing
// for non-PacketConn implementations even when Dial is asked for UDP. This is
// local IPC only; DNS traffic itself is performed by the Android framework.
func newPlatformResolver(lookup func(string) []net.IP) *net.Resolver {
	return &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
		local, remote := net.Pipe()
		go func() {
			defer remote.Close()
			var size [2]byte
			if _, err := io.ReadFull(remote, size[:]); err != nil {
				return
			}
			request := make([]byte, binary.BigEndian.Uint16(size[:]))
			if _, err := io.ReadFull(remote, request); err != nil {
				return
			}
			var message dnsmessage.Message
			if message.Unpack(request) != nil || len(message.Questions) != 1 {
				return
			}
			q := message.Questions[0]
			answer := dnsmessage.Message{Header: dnsmessage.Header{ID: message.ID, Response: true, RecursionDesired: message.RecursionDesired, RecursionAvailable: true}, Questions: message.Questions}
			if q.Class != dnsmessage.ClassINET || (q.Type != dnsmessage.TypeA && q.Type != dnsmessage.TypeAAAA) {
				answer.RCode = dnsmessage.RCodeNotImplemented
			} else {
				ips := lookup(strings.TrimSuffix(q.Name.String(), "."))
				if len(ips) == 0 {
					answer.RCode = dnsmessage.RCodeServerFailure
				}
				for _, ip := range ips[:min(len(ips), 32)] {
					header := dnsmessage.ResourceHeader{Name: q.Name, Class: dnsmessage.ClassINET, TTL: 0, Type: q.Type}
					if v4 := ip.To4(); q.Type == dnsmessage.TypeA && v4 != nil {
						var address [4]byte
						copy(address[:], v4)
						answer.Answers = append(answer.Answers, dnsmessage.Resource{Header: header, Body: &dnsmessage.AResource{A: address}})
					} else if q.Type == dnsmessage.TypeAAAA && ip.To4() == nil && ip.To16() != nil {
						var address [16]byte
						copy(address[:], ip.To16())
						answer.Answers = append(answer.Answers, dnsmessage.Resource{Header: header, Body: &dnsmessage.AAAAResource{AAAA: address}})
					}
				}
			}
			response, err := answer.Pack()
			if err != nil {
				return
			}
			binary.BigEndian.PutUint16(size[:], uint16(len(response)))
			_, _ = remote.Write(append(size[:], response...))
		}()
		return local, nil
	}}
}
