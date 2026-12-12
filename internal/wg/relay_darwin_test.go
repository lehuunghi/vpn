package wg_test

import (
	"context"
	"github.com/lehuunghi/vpn/internal/wg"
	"io"
	"net"
	"net/netip"
	"os"
	"testing"
	"time"
)

func prepareRelayTest(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("macOS relay host adapter requires root")
	}
}
func prepareRelayNetwork(t *testing.T, be wg.Backend, port int) {}
func checkRelayHostAccess(t *testing.T, client relayClient) {
	for _, ip := range []netip.Addr{netip.MustParseAddr("10.254.249.1"), netip.MustParseAddr("fd20:249::1")} {
		t.Run("Mac host TCP "+ip.String(), func(t *testing.T) {
			ln, err := net.ListenTCP("tcp", net.TCPAddrFromAddrPort(netip.AddrPortFrom(ip, 0)))
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			go func() {
				c, err := ln.Accept()
				if err == nil {
					defer c.Close()
					io.Copy(c, c)
				}
			}()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			c, err := client.net.DialContextTCPAddrPort(ctx, netip.AddrPortFrom(ip, uint16(ln.Addr().(*net.TCPAddr).Port)))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			roundTrip(t, c, []byte("encrypted TCP to Mac host"))
		})
		t.Run("Mac host UDP "+ip.String(), func(t *testing.T) {
			ln, err := net.ListenUDP("udp", net.UDPAddrFromAddrPort(netip.AddrPortFrom(ip, 0)))
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			go func() {
				b := make([]byte, 1500)
				n, from, err := ln.ReadFromUDP(b)
				if err == nil {
					ln.WriteToUDP(b[:n], from)
				}
			}()
			c, err := client.net.DialUDPAddrPort(netip.AddrPort{}, netip.AddrPortFrom(ip, uint16(ln.LocalAddr().(*net.UDPAddr).Port)))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			roundTrip(t, c, []byte("encrypted UDP to Mac host"))
		})
	}
	for _, ip := range []netip.Addr{client.ip4, client.ip6} {
		t.Run("Mac host to peer "+ip.String(), func(t *testing.T) {
			ln, err := client.net.ListenTCPAddrPort(netip.AddrPortFrom(ip, 3388))
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			go func() {
				c, err := ln.Accept()
				if err == nil {
					defer c.Close()
					io.Copy(c, c)
				}
			}()
			c, err := net.DialTimeout("tcp", net.JoinHostPort(ip.String(), "3388"), 5*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			roundTrip(t, c, []byte("Mac application to authenticated VPN peer"))
		})
	}
}
