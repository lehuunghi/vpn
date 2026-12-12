package clientupdate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/lehuunghi/vpn/internal/update"
)

func TestPreferenceDigestAndStaleLock(t *testing.T) {
	m := Manager{Dir: t.TempDir(), Version: "1.8.0"}
	if !m.Status().Enabled {
		t.Fatal("automatic update not enabled")
	}
	if err := m.SetAutomatic(false); err != nil {
		t.Fatal(err)
	}
	if m.Status().Enabled {
		t.Fatal("disabled preference lost")
	}
	if err := m.phase("available", "new version", "1.8.1"); err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(m.root(), "active")
	os.WriteFile(lock, nil, 0600)
	if !m.Status().Busy {
		t.Fatal("active lock ignored")
	}
	past := time.Now().Add(-time.Hour)
	os.Chtimes(lock, past, past)
	if m.Status().Busy {
		t.Fatal("crashed worker blocked updates forever")
	}
	path := filepath.Join(m.Dir, "payload")
	data := []byte("verified installer")
	os.WriteFile(path, data, 0600)
	sum := sha256.Sum256(data)
	digest := "sha256:" + hex.EncodeToString(sum[:])
	if err := verifyDigest(path, digest); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(path, []byte("modified"), 0600)
	if verifyDigest(path, digest) == nil {
		t.Fatal("changed payload accepted")
	}
	for _, id := range []string{"../outside", "bad", "001122334455667788990011"} {
		if m.Worker(id) == nil {
			t.Fatal("invalid worker accepted")
		}
	}
}

func TestOldLeaseCannotOverrideLiveWorkerLock(t *testing.T) {
	m := Manager{Dir: t.TempDir(), Version: "1.8.0"}
	if err := m.phase("downloading", "test", ""); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(m.root(), "active")
	os.WriteFile(path, nil, 0600)
	held := make(chan error, 1)
	finish := make(chan struct{})
	released := make(chan struct{})
	go func() {
		defer close(released)
		unlock, err := acquireUpdateLock(m.root())
		held <- err
		if err != nil {
			return
		}
		defer unlock()
		<-finish
	}()
	if err := <-held; err != nil {
		close(finish)
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour)
	os.Chtimes(path, old, old)
	busy := m.Status().Busy
	close(finish)
	<-released
	if !busy {
		t.Fatal("live worker lost ownership after wall clock/old lease")
	}
	if m.Status().Busy {
		t.Fatal("dead worker still owns expired lease")
	}
}

func TestInstallerRollbackPreservesProfilesAndPreference(t *testing.T) {
	for _, failure := range []string{"", "install", "health"} {
		t.Run(failure, func(t *testing.T) {
			m := Manager{Dir: t.TempDir(), Version: "1.8.0"}
			if err := m.SetAutomatic(false); err != nil {
				t.Fatal(err)
			}
			profile := filepath.Join(m.Dir, "profiles.json")
			os.WriteFile(profile, []byte("original identity and private key"), 0600)
			dir := filepath.Join(m.Dir, "job")
			os.Mkdir(dir, 0700)
			var calls []string
			ops := installerOps{
				stop:  func(context.Context, string) error { calls = append(calls, "stop"); return nil },
				start: func(context.Context, string) error { calls = append(calls, "start"); return nil },
				install: func(_ context.Context, payload, _, _ string) error {
					calls = append(calls, "install:"+payload)
					if payload == "new" && failure != "" {
						os.WriteFile(profile, []byte("new incompatible schema"), 0600)
						if failure == "install" {
							return errors.New("installer failed")
						}
					}
					if payload == "old" {
						b, _ := os.ReadFile(profile)
						if string(b) != "original identity and private key" {
							t.Fatal("rollback installer ran before profile restore")
						}
					}
					return nil
				},
				wait: func(_ context.Context, version, _ string) error {
					calls = append(calls, "ready:"+version)
					if version == "1.8.1" && failure == "health" {
						return errors.New("not ready")
					}
					return nil
				},
			}
			err := m.apply(context.Background(), dir, "installed-client", &update.Candidate{Version: "1.8.1"}, &update.Candidate{Version: "1.8.0"}, "new", "old", ops)
			if err != nil {
				t.Fatal(err)
			}
			b, _ := os.ReadFile(profile)
			if string(b) != "original identity and private key" {
				t.Fatal("profile/key lost")
			}
			if m.Enabled() {
				t.Fatal("update changed user's update preference")
			}
			s := m.Status()
			if failure == "" {
				if s.Phase != "complete" || !reflect.DeepEqual(calls, []string{"stop", "install:new", "ready:1.8.1"}) {
					t.Fatal("successful update flow", calls, s.Phase)
				}
			} else {
				if s.Phase != "rolled_back" || s.BlockedVersion != "1.8.1" || calls[len(calls)-1] != "ready:1.8.0" {
					t.Fatal("failed update did not restore old Client", calls, s.Phase)
				}
				m.phase("available", "retry", "1.8.1")
				if m.Status().BlockedVersion != "1.8.1" {
					t.Fatal("automatic rollback backoff lost")
				}
			}
		})
	}
}
