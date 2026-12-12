package store

import (
	"context"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestTailcatInviteLifecycle(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "vpn20.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	token, _, err := s.NewTailcatInvite(ctx, "android", "Phone", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.ConsumeTailcatInvite(ctx, token, "windows"); err != ErrInvite {
		t.Fatal("wrong platform consumed invite", err)
	}
	var winners atomic.Int32
	var workers sync.WaitGroup
	for range 20 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			if _, err := s.ConsumeTailcatInvite(ctx, token, "android"); err == nil {
				winners.Add(1)
			}
		}()
	}
	workers.Wait()
	if winners.Load() != 1 {
		t.Fatalf("got %d consumers", winners.Load())
	}
	if _, err = s.ConsumeTailcatInvite(ctx, token, "android"); err != ErrInvite {
		t.Fatal("reused token accepted")
	}
	expired, _, err := s.NewTailcatInvite(ctx, "android", "Expired", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(`UPDATE tailcat_invites SET expires_at=0`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ConsumeTailcatInvite(ctx, expired, "android"); err != ErrInvite {
		t.Fatal("expired token accepted")
	}
	if _, err = s.ConsumeTailcatInvite(ctx, "invalid", "android"); err != ErrInvite {
		t.Fatal("invalid token accepted")
	}
	var stored string
	if err = s.db.QueryRow(`SELECT hex(token_hash) FROM tailcat_invites LIMIT 1`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == token {
		t.Fatal("plaintext invite persisted")
	}
}

func TestUniversalTailcatInvite(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "vpn20.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	token, _, err := s.NewTailcatInvite(ctx, "client", "Laptop", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	name, err := s.ConsumeTailcatInvite(ctx, token, "client")
	if err != nil || name != "Laptop" {
		t.Fatalf("universal invitation: %s %v", name, err)
	}
	if _, err := s.ConsumeTailcatInvite(ctx, token, "client"); err != ErrInvite {
		t.Fatal("universal invitation reused")
	}
}

func TestTailcatBindingPersistenceAndRevoke(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vpn20.db")
	ctx := context.Background()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	p := &Peer{ID: "peer", Name: "Phone", PublicKey: "wg-public", IPv4: "10.8.0.2", ClientRoutes: "10.8.0.0/24", Enabled: true}
	if err = s.CreatePeer(ctx, p); err != nil {
		t.Fatal(err)
	}
	if err = s.BindTailcatDevice(ctx, "node-public", p.ID); err != nil {
		t.Fatal(err)
	}
	if !s.TailcatAllowed(ctx, "node-public") || s.TailcatAllowed(ctx, "unknown") {
		t.Fatal("incorrect authorization")
	}
	s.Close()
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if !s.TailcatAllowed(ctx, "node-public") {
		t.Fatal("binding lost at restart")
	}
	if _, err = s.db.Exec(`UPDATE peers SET enabled=0 WHERE id='peer'`); err != nil {
		t.Fatal(err)
	}
	if s.TailcatAllowed(ctx, "node-public") {
		t.Fatal("disabled peer accepted")
	}
	if _, err = s.db.Exec(`UPDATE peers SET enabled=1, expires_at=1 WHERE id='peer'`); err != nil {
		t.Fatal(err)
	}
	if s.TailcatAllowed(ctx, "node-public") {
		t.Fatal("expired peer accepted")
	}
	if err = s.DeletePeer(ctx, "peer"); err != nil {
		t.Fatal(err)
	}
	if s.TailcatAllowed(ctx, "node-public") {
		t.Fatal("deleted peer accepted")
	}
}
