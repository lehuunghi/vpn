package mobile

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestPlatformDNSResolvesBothFamilies(t *testing.T) {
	r := newPlatformResolver(func(host string) []net.IP {
		if host != "bootstrap.example.test" {
			t.Errorf("unexpected host")
		}
		return []net.IP{net.ParseIP("192.0.2.9"), net.ParseIP("2001:db8::9")}
	})
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	ips, err := r.LookupIPAddr(ctx, "bootstrap.example.test")
	if err != nil || len(ips) != 2 {
		t.Fatalf("platform lookup failed: %v %v", ips, err)
	}
}
func TestPlatformDNSCancellationAndFailure(t *testing.T) {
	r := newPlatformResolver(func(string) []net.IP { return nil })
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, err := r.LookupIPAddr(ctx, "missing.example.test"); err == nil {
		t.Fatal("missing result accepted")
	}
	gate := make(chan struct{})
	defer close(gate)
	r = newPlatformResolver(func(string) []net.IP { <-gate; return nil })
	ctx2, cancel2 := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel2()
	started := time.Now()
	_, err := r.LookupIPAddr(ctx2, "blocked.example.test")
	if err == nil || time.Since(started) > time.Second {
		t.Fatal("cancelled platform query did not release caller")
	}
}
