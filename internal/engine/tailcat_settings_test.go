package engine

import (
	"context"
	"testing"
)

func TestTailcatMigrationUsesConsistentMTUAndRetainsPeerAndKey(t *testing.T) {
	e, _ := newTestEngine(t)
	ctx := context.Background()
	peer, err := e.CreatePeer(ctx, PeerInput{Name: "retained"})
	if err != nil {
		t.Fatal(err)
	}
	publicKey := e.ServerPublicKey()
	e.cfg.Tailcat = true
	if err := e.loadSettings(ctx); err != nil {
		t.Fatal(err)
	}
	if e.Settings().MTU != 1280 {
		t.Fatal("Tailcat server/client MTU differs")
	}
	persisted, ok, err := loadSettings(ctx, e.st)
	if err != nil || !ok || persisted.MTU != 1280 {
		t.Fatal("MTU migration not persisted", err)
	}
	retained, err := e.Peer(peer.ID)
	if err != nil || retained.IPv4 != peer.IPv4 || retained.PublicKey != peer.PublicKey || e.ServerPublicKey() != publicKey {
		t.Fatal("migration changed peer identity")
	}
	settings := e.Settings()
	settings.MTU = 1420
	if err := e.UpdateSettings(ctx, settings); err == nil {
		t.Fatal("inconsistent Tailcat MTU accepted")
	}
}
