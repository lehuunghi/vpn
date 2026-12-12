//go:build (linux && !android) || darwin

package clientprofile

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"golang.org/x/sys/unix"
	"os"
	"path/filepath"
)

// Store is used only by the privileged daemon. The root-owned directory and
// encryption key are both 0700/0600; no keys are returned by its local API.
type Store struct {
	Dir  string
	lock *os.File
}

func Open(dir string) (*Store, error) {
	if !filepath.IsAbs(dir) {
		return nil, errors.New("absolute data directory required")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	if err := os.Chmod(dir, 0700); err != nil {
		return nil, err
	}
	f, e := os.OpenFile(filepath.Join(dir, "daemon.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return nil, e
	}
	if e = unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); e != nil {
		f.Close()
		return nil, errors.New("VPN20 Client daemon is already running")
	}
	return &Store{dir, f}, nil
}
func (s *Store) Close() {
	if s.lock != nil {
		s.lock.Close()
	}
}
func (s *Store) key() ([]byte, error) {
	p := filepath.Join(s.Dir, "vault.key")
	b, e := os.ReadFile(p)
	if e == nil {
		if len(b) != 32 {
			return nil, errors.New("invalid vault key")
		}
		return b, nil
	}
	if !os.IsNotExist(e) {
		return nil, e
	}
	if _, e = os.Stat(filepath.Join(s.Dir, "profiles.enc")); e == nil {
		return nil, errors.New("vault key is missing; restore backup")
	}
	b = make([]byte, 32)
	if _, e = rand.Read(b); e != nil {
		return nil, e
	}
	return b, PrivateWrite(p, b)
}
func PrivateWrite(path string, data []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".vpn20-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if e = f.Chmod(0600); e != nil {
		return e
	}
	if _, e = f.Write(data); e != nil {
		return e
	}
	if e = f.Sync(); e != nil {
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
func (s *Store) aead() (cipher.AEAD, error) {
	k, e := s.key()
	if e != nil {
		return nil, e
	}
	block, e := aes.NewCipher(k)
	if e != nil {
		return nil, e
	}
	return cipher.NewGCM(block)
}
func (s *Store) Load() (Collection, error) {
	b, e := os.ReadFile(filepath.Join(s.Dir, "profiles.enc"))
	if os.IsNotExist(e) {
		return Empty(), nil
	}
	if e != nil {
		return Collection{}, e
	}
	a, e := s.aead()
	if e != nil {
		return Collection{}, e
	}
	if len(b) < a.NonceSize() {
		return Collection{}, errors.New("invalid encrypted vault")
	}
	clear, e := a.Open(nil, b[:a.NonceSize()], b[a.NonceSize():], []byte("VPN20 profiles v2"))
	if e != nil {
		return Collection{}, errors.New("cannot decrypt profile vault")
	}
	return Decode(clear)
}
func (s *Store) Save(c Collection) error {
	b, e := json.Marshal(c)
	if e != nil {
		return e
	}
	a, e := s.aead()
	if e != nil {
		return e
	}
	nonce := make([]byte, a.NonceSize())
	if _, e = rand.Read(nonce); e != nil {
		return e
	}
	return PrivateWrite(filepath.Join(s.Dir, "profiles.enc"), a.Seal(nonce, nonce, b, []byte("VPN20 profiles v2")))
}
