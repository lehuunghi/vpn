//go:build (linux && !android) || darwin

package clientprofile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEncryptedStoreLockCorruptionAndMissingKey(t *testing.T) {
	dir := t.TempDir()
	s, e := Open(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if other, e := Open(dir); e == nil {
		other.Close()
		t.Fatal("two daemons acquired the same vault")
	}
	c := Empty()
	c.Put(Profile{Address: "secret-address", Identity: "secret-identity", Config: "secret-config"})
	if e = s.Save(c); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(dir, "profiles.enc"))
	if e != nil {
		t.Fatal(e)
	}
	if strings.Contains(string(b), "secret-") {
		t.Fatal("plaintext in vault")
	}
	restored, e := s.Load()
	if e != nil || restored.Servers[0].Identity != "secret-identity" {
		t.Fatal("vault round trip", e)
	}
	keyFile := filepath.Join(dir, "vault.key")
	key, _ := os.ReadFile(keyFile)
	if e = os.Remove(keyFile); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Load(); e == nil {
		t.Fatal("missing key accepted")
	}
	if e = os.WriteFile(keyFile, key, 0600); e != nil {
		t.Fatal(e)
	}
	b[len(b)-1] ^= 1
	os.WriteFile(filepath.Join(dir, "profiles.enc"), b, 0600)
	if _, e = s.Load(); e == nil {
		t.Fatal("tampered ciphertext accepted")
	}
}
