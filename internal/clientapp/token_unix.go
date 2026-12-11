//go:build (linux && !android) || darwin

package clientapp

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"

	"github.com/lehuunghi/vpn/internal/clientprofile"
)

// Keep authenticated local UI sessions across an automatic daemon upgrade.
// The token remains in a root-only file; it is never printed in status/logs.
func persistentAPIToken(dir string) (string, error) {
	path := filepath.Join(dir, "api.token")
	if info, err := os.Stat(path); err == nil && info.Mode().Perm()&0077 == 0 {
		if b, err := os.ReadFile(path); err == nil && len(b) == 64 {
			if raw, err := hex.DecodeString(string(b)); err == nil && len(raw) == 32 {
				return string(b), nil
			}
		}
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw)
	if err := clientprofile.PrivateWrite(path, []byte(token)); err != nil {
		return "", err
	}
	return token, nil
}
