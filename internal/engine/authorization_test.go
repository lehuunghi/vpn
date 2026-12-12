package engine

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/lehuunghi/vpn/internal/store"
	"github.com/lehuunghi/vpn/internal/wg"
)

func TestPeerActiveImmediateRevocation(t *testing.T) {
	e, _ := newTestEngine(t)
	ctx := context.Background()
	p, err := e.CreatePeer(ctx, PeerInput{Name: "authorization"})
	if err != nil {
		t.Fatal(err)
	}
	if !e.PeerActive(p.ID) || e.PeerActive("missing") {
		t.Fatal("invalid initial authorization")
	}
	if _, err := e.SetEnabled(ctx, p.ID, false); err != nil {
		t.Fatal(err)
	}
	if e.PeerActive(p.ID) {
		t.Fatal("disabled peer retained access")
	}
	if _, err := e.SetEnabled(ctx, p.ID, true); err != nil {
		t.Fatal(err)
	}
	if !e.PeerActive(p.ID) {
		t.Fatal("enabled peer denied")
	}
	e.mu.Lock()
	e.peers[p.ID].ExpiresAt = time.Now().Add(-time.Second)
	e.mu.Unlock()
	if e.PeerActive(p.ID) {
		t.Fatal("expired peer retained access")
	}
	if err := e.DeletePeer(ctx, p.ID); err != nil {
		t.Fatal(err)
	}
	if e.PeerActive(p.ID) {
		t.Fatal("deleted peer retained access")
	}
}

// Compare the old SQL-per-packet check with the live in-memory check. This
// measures authorization overhead, not Internet/DERP end-to-end throughput.
func BenchmarkTailcatAuthorization(b *testing.B) {
	st, err := store.Open(":memory:")
	if err != nil {
		b.Fatal(err)
	}
	defer st.Close()
	e := New(testConfig(), st, wg.NewMock("wg0", false), slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx := context.Background()
	if err := e.Start(ctx); err != nil {
		b.Fatal(err)
	}
	defer e.Stop(ctx)
	p, err := e.CreatePeer(ctx, PeerInput{Name: "benchmark"})
	if err != nil {
		b.Fatal(err)
	}
	if err := st.BindTailcatDevice(ctx, "benchmark-node", p.ID); err != nil {
		b.Fatal(err)
	}
	b.Run("SQLPerPacket", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if !st.TailcatAllowed(ctx, "benchmark-node") {
				b.Fatal("denied")
			}
		}
	})
	b.Run("LivePeerState", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if !e.PeerActive(p.ID) {
				b.Fatal("denied")
			}
		}
	})
}
