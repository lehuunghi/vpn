package server

import (
	"encoding/json"
	"github.com/lehuunghi/vpn/internal/engine"
	"strings"
	"testing"
)

func TestLegacyRelayMigrationPreservesPeers(t *testing.T) {
	c, eng := newClient(t)
	c.expect("GET", "/api/relay", nil, 401)
	c.expect("PUT", "/api/relay", map[string]any{"enabled": true}, 401)
	c.expect("POST", "/api/setup", map[string]string{"username": "admin", "password": "long-enough-password", "endpointHost": "direct.example.test"}, 201)
	p, err := eng.CreatePeer(t.Context(), engine.PeerInput{Name: "Existing LAN device"})
	if err != nil {
		t.Fatal(err)
	}
	original := eng.ClientConfig(p)
	const legacy = `{"schema":1,"enabled":true,"domain":"retired.example.test","profile":{"token":"secret-not-for-log"}}`
	if err = eng.Store().SetSetting(t.Context(), "relay.v1", legacy); err != nil {
		t.Fatal(err)
	}
	c.expect("GET", "/api/relay", nil, 410)
	c.expect("PUT", "/api/relay", map[string]any{"enabled": true, "password": "never-use-this"}, 410)
	out := c.expect("GET", "/api/tailcat", nil, 200)
	var status struct {
		MigrationRequired bool `json:"migrationRequired"`
	}
	if err = json.Unmarshal(out, &status); err != nil || !status.MigrationRequired {
		t.Fatal("missing migration instruction")
	}
	if strings.Contains(string(out), "secret-not-for-log") || strings.Contains(string(out), "retired.example.test") {
		t.Fatal("migration status leaked old credentials")
	}
	after, err := eng.Peer(p.ID)
	if err != nil || after.PrivateKey != p.PrivateKey || after.PublicKey != p.PublicKey || after.IPv4 != p.IPv4 || eng.ClientConfig(after) != original {
		t.Fatal("migration changed old peer")
	}
	stored, err := eng.Store().GetSetting(t.Context(), "relay.v1")
	if err != nil || stored != legacy {
		t.Fatal("old state was overwritten")
	}
	c.expect("POST", "/api/users", map[string]string{"username": "viewer", "password": "long-enough-password", "role": "viewer"}, 201)
	c.expect("POST", "/api/auth/logout", nil, 200)
	c.expect("POST", "/api/auth/login", map[string]string{"username": "viewer", "password": "long-enough-password"}, 200)
	c.expect("GET", "/api/tailcat", nil, 403)
	c.expect("POST", "/api/tailcat/invites", map[string]string{"platform": "android", "name": "Phone"}, 403)
}
