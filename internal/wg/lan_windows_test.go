//go:build windows

package wg_test

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"os"
	"testing"
	"time"

	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wireguard/tun"
	"golang.zx2c4.com/wireguard/tun/netstack"
	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"
)

// A separate simulated LAN machine, not an address bound to the Windows
// server. Real Windows sockets must cross a second Wintun NIC to reach it.
// This runs only on disposable Windows CI and never changes a default route.
func checkSeparateLAN(t *testing.T, client relayClient) {
	t.Helper()
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("separate LAN fixture requires disposable CI")
	}
	prefix := netip.MustParsePrefix("192.168.203.0/24")
	addresses, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	for _, address := range addresses {
		if p, err := netip.ParsePrefix(address.String()); err == nil && prefix.Contains(p.Addr()) {
			t.Fatal("LAN fixture subnet already in use")
		}
	}
	hostIP, remoteIP := netip.MustParseAddr("192.168.203.66"), netip.MustParseAddr("192.168.203.77")
	host, err := tun.CreateTUN("v20-lan-test", 1280)
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close()
	luid := winipcfg.LUID(host.(*tun.NativeTun).LUID())
	// Provision IPv4 before reading its interface row, as the production
	// Wintun host adapter does. A fresh adapter may have no IPv4 row yet.
	if err = luid.SetIPAddresses([]netip.Prefix{netip.PrefixFrom(hostIP, 32)}); err != nil {
		t.Fatalf("set LAN fixture address: %v", err)
	}
	row, err := luid.IPInterface(windows.AF_INET)
	if err != nil {
		t.Fatalf("read LAN fixture IPv4 interface: %v", err)
	}
	row.DadTransmits = 0
	row.NLMTU = 1280
	row.RouterDiscoveryBehavior = winipcfg.RouterDiscoveryDisabled
	if err = row.Set(); err != nil {
		t.Fatalf("configure LAN fixture IPv4 interface: %v", err)
	}
	// This is a new adapter. Add just our route instead of flushing Windows'
	// automatically managed host/multicast routes, which can disappear while
	// FlushRoutes enumerates and deletes them during adapter initialization.
	if err = luid.AddRoute(prefix, netip.IPv4Unspecified(), 0); err != nil {
		t.Fatalf("add LAN fixture route: %v", err)
	}
	defer luid.DeleteRoute(prefix, netip.IPv4Unspecified())
	remote, lan, err := netstack.CreateNetTUN([]netip.Addr{remoteIP}, nil, 1280)
	if err != nil {
		t.Fatal(err)
	}
	defer remote.Close()
	pipe := func(from, to tun.Device) {
		packets := [][]byte{make([]byte, 65535)}
		sizes := make([]int, 1)
		for {
			n, err := from.Read(packets, sizes, 0)
			if err != nil {
				return
			}
			for i := 0; i < n; i++ {
				if _, err = to.Write([][]byte{packets[i][:sizes[i]]}, 0); err != nil {
					return
				}
			}
		}
	}
	go pipe(host, remote)
	go pipe(remote, host)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	for _, port := range []uint16{445, 3389} {
		t.Run(fmt.Sprintf("TCP-%d", port), func(t *testing.T) {
			listener, err := lan.ListenTCPAddrPort(netip.AddrPortFrom(remoteIP, port))
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			got := make(chan bool, 1)
			go func() {
				c, err := listener.Accept()
				if err != nil {
					got <- false
					return
				}
				defer c.Close()
				good := c.RemoteAddr().(*net.TCPAddr).IP.String() == hostIP.String()
				buf := make([]byte, 4096)
				n, err := c.Read(buf)
				if err != nil {
					got <- false
					return
				}
				_, err = c.Write(buf[:n])
				got <- good && err == nil
			}()
			c, err := client.net.DialContextTCPAddrPort(ctx, netip.AddrPortFrom(remoteIP, port))
			if err != nil {
				t.Fatal("Windows relay cannot reach separate LAN", err)
			}
			defer c.Close()
			roundTrip(t, c, []byte("VPN to distinct LAN TCP host"))
			select {
			case ok := <-got:
				if !ok {
					t.Fatal("LAN did not receive the Windows LAN source address")
				}
			case <-ctx.Done():
				t.Fatal("LAN server timeout")
			}
		})
	}
	listener, err := lan.ListenUDPAddrPort(netip.AddrPortFrom(remoteIP, 18991))
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	got := make(chan bool, 1)
	go func() {
		buf := make([]byte, 1500)
		n, from, err := listener.ReadFrom(buf)
		if err != nil {
			got <- false
			return
		}
		_, err = listener.WriteTo(buf[:n], from)
		got <- err == nil && from.(*net.UDPAddr).IP.String() == hostIP.String()
	}()
	c, err := client.net.DialUDPAddrPort(netip.AddrPort{}, netip.AddrPortFrom(remoteIP, 18991))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	roundTrip(t, c, []byte("VPN to distinct LAN UDP host"))
	select {
	case ok := <-got:
		if !ok {
			t.Fatal("UDP LAN source address invalid")
		}
	case <-ctx.Done():
		t.Fatal("UDP LAN server timeout")
	}
	t.Log("Separate LAN TCP 445/3389 and UDP 18991 passed through Windows relay")
}
