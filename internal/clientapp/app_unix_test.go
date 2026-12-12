//go:build (linux && !android) || darwin

package clientapp

import (
	"encoding/json"
	"github.com/lehuunghi/vpn/internal/clientnet"
	"github.com/lehuunghi/vpn/internal/clientprofile"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestManagementAPIOriginAuthenticationAndSecretRedaction(t *testing.T) {
	s, e := clientprofile.Open(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	c := clientprofile.Empty()
	c.Put(clientprofile.Profile{ID: "a", Name: "Home", Address: "SECRET_ADDRESS", Identity: "SECRET_KEY", Config: "SECRET_CONFIG"})
	a := &app{store: s, collection: c, network: &clientnet.Network{Dir: s.Dir}, path: "disconnected"}
	handler := a.handler("test-token")
	for _, tc := range []struct {
		host, origin, token string
		code                int
	}{{address, "", "", 401}, {"attacker.example", "", "test-token", 403}, {address, "https://attacker.example", "test-token", 403}, {address, "http://" + address, "test-token", 200}} {
		r := httptest.NewRequest(http.MethodGet, "http://"+tc.host+"/api", nil)
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("Authorization", "Bearer "+tc.token)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != tc.code {
			t.Fatalf("status %d expected %d", w.Code, tc.code)
		}
		if strings.Contains(w.Body.String(), "SECRET_") {
			t.Fatal("management API exposed private profile")
		}
	}
	r := httptest.NewRequest(http.MethodPost, "http://"+address+"/api", strings.NewReader(`{"action":"select","id":"missing"}`))
	r.Header.Set("Authorization", "Bearer test-token")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 400 || a.collection.Selected != "a" {
		t.Fatal("invalid selection committed")
	}
	b, _ := json.Marshal(a.status())
	if strings.Contains(string(b), "SECRET_") {
		t.Fatal("status leaked private profile")
	}
}

func TestRemoveInactiveAndActiveServer(t *testing.T) {
	s, e := clientprofile.Open(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	c := clientprofile.Empty()
	c.Put(clientprofile.Profile{ID: "a", Address: "a", Identity: "key-a"})
	c.Put(clientprofile.Profile{ID: "b", Address: "b", Identity: "key-b"})
	c.Active = "a"
	c.LastConnected = "a"
	c.Selected = "b"
	a := &app{store: s, collection: c, network: &clientnet.Network{Dir: s.Dir}, active: "a", prefs: preferences{Wanted: true, Auto: true}}
	if e = a.action(request{Action: "remove", ID: "b"}); e != nil {
		t.Fatal(e)
	}
	if a.active != "a" || !a.prefs.Wanted || a.collection.Selected != "a" {
		t.Fatal("inactive removal changed session")
	}
	if e = a.action(request{Action: "remove", ID: "a"}); e != nil {
		t.Fatal(e)
	}
	if a.active != "" || a.prefs.Wanted || a.collection.LastConnected != "" {
		t.Fatal("active removal left resume enabled")
	}
	restored, e := s.Load()
	if e != nil || len(restored.Servers) != 0 {
		t.Fatal("deletion not persisted")
	}
}
