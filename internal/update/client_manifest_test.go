package update

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"testing"
)

func TestClientManifestRequiresPinnedSignatureAndExactPackage(t *testing.T) {
	public, private, _ := ed25519.GenerateKey(rand.Reader)
	original := clientUpdatePublicKey
	clientUpdatePublicKey = hex.EncodeToString(public)
	t.Cleanup(func() { clientUpdatePublicKey = original })
	candidate := &Candidate{Version: "1.8.0", Asset: Asset{Name: "VPN20-Client-1.8.0-windows-x64-setup.exe", Digest: "sha256:" + string(make([]byte, 64)), Size: 123}}
	manifest := ClientManifest{Schema: 1, Version: candidate.Version, Assets: []ClientManifestAsset{{candidate.Asset.Name, candidate.Asset.Digest, candidate.Asset.Size}}}
	verify := func(m ClientManifest) error {
		body, _ := json.Marshal(m)
		signature := []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(private, body)))
		return verifyClientManifest(body, signature, candidate)
	}
	if err := verify(manifest); err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(manifest)
	signature := []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(private, body)))
	if verifyClientManifest(append(body, ' '), signature, candidate) == nil {
		t.Fatal("tampered bytes accepted")
	}
	_, other, _ := ed25519.GenerateKey(rand.Reader)
	if verifyClientManifest(body, []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(other, body))), candidate) == nil {
		t.Fatal("untrusted key accepted")
	}
	for _, change := range []func(*ClientManifest){
		func(m *ClientManifest) { m.Schema = 2 },
		func(m *ClientManifest) { m.Version = "1.8.1" },
		func(m *ClientManifest) { m.Assets[0].Name = "VPN20-Server.exe" },
		func(m *ClientManifest) { m.Assets[0].Digest = "sha256:changed" },
		func(m *ClientManifest) { m.Assets[0].Size++ },
		func(m *ClientManifest) { m.Assets = nil },
	} {
		var altered ClientManifest
		_ = json.Unmarshal(body, &altered)
		change(&altered)
		if verify(altered) == nil {
			t.Fatal("mismatched manifest accepted")
		}
	}
}
