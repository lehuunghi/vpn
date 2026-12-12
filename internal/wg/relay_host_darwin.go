package wg

import (
	"context"
	"errors"
	"github.com/lehuunghi/vpn/internal/relay"
	"golang.zx2c4.com/wireguard/tun"
	"net/netip"
	"os/exec"
	"strconv"
	"time"
)

func attachRelayHost(r *relay.Router, _ string, addrs []netip.Prefix, mtu int) error {
	host, e := tun.CreateTUN("utun", mtu)
	if e != nil {
		return errors.New("create macOS utun: run VPN20 Server as root")
	}
	ok := false
	defer func() {
		if !ok {
			host.Close()
		}
	}()
	name, e := host.Name()
	if e != nil {
		return e
	}
	run := func(command string, args ...string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if e := exec.CommandContext(ctx, command, args...).Run(); e != nil {
			return errors.New("configure macOS server interface: " + command)
		}
		return nil
	}
	for _, a := range addrs {
		args := []string{name, "inet", a.Addr().String(), a.Addr().String(), "alias"}
		family := "-inet"
		if a.Addr().Is6() {
			args = []string{name, "inet6", a.String(), "alias"}
			family = "-inet6"
		}
		if e = run("ifconfig", args...); e != nil {
			return e
		}
		if e = run("route", "-n", "add", family, a.Masked().String(), "-interface", name); e != nil {
			return e
		}
	}
	setMTU := func(m int) error { return run("ifconfig", name, "mtu", strconv.Itoa(m), "up") }
	if e = setMTU(mtu); e != nil {
		return e
	}
	r.AttachHost(host, setMTU)
	ok = true
	return nil
}
