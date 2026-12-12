package update

import (
	"context"
	"crypto/ed25519"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

//go:embed client_update_public_key.txt
var clientUpdatePublicKey string

type ClientManifest struct {
	Schema  int                   `json:"schema"`
	Version string                `json:"version"`
	Assets  []ClientManifestAsset `json:"assets"`
}
type ClientManifestAsset struct {
	Name   string `json:"name"`
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
}

func verifyClientManifest(data, signature []byte, c *Candidate) error {
	public, err := hex.DecodeString(strings.TrimSpace(clientUpdatePublicKey))
	if err != nil || len(public) != ed25519.PublicKeySize {
		return errors.New("invalid embedded update key")
	}
	signed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(signature)))
	if err != nil || !ed25519.Verify(ed25519.PublicKey(public), data, signed) {
		return errors.New("Client update signature failed")
	}
	var manifest ClientManifest
	if len(data) > 128<<10 || json.Unmarshal(data, &manifest) != nil || manifest.Schema != 1 || manifest.Version != c.Version {
		return errors.New("Client update manifest does not match release")
	}
	for _, a := range manifest.Assets {
		if a.Name == c.Asset.Name && a.Digest == c.Asset.Digest && a.Size == c.Asset.Size {
			return nil
		}
	}
	return errors.New("Client installer is not in signed manifest")
}
func clientManifestFile(ctx context.Context, version, name string, limit int64) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://github.com/"+Repository+"/releases/download/v"+version+"/"+name, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "VPN20-Client-Updater")
	response, err := releaseClient().Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return nil, errors.New("signed Client manifest unavailable")
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, errors.New("Client manifest limit exceeded")
	}
	return data, nil
}
func checkClientManifest(ctx context.Context, c *Candidate) error {
	data, err := clientManifestFile(ctx, c.Version, "VPN20-updates.json", 128<<10)
	if err != nil {
		return err
	}
	signature, err := clientManifestFile(ctx, c.Version, "VPN20-updates.json.sig", 1024)
	if err != nil {
		return err
	}
	return verifyClientManifest(data, signature, c)
}
