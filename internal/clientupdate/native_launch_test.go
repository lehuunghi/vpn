package clientupdate

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

type testTransport func(*http.Request) (*http.Response, error)

func (f testTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == "client-update-worker" {
		// Test-only child has no release candidates and cannot install anything.
		http.DefaultTransport = testTransport(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host != "api.github.com" || r.URL.Path != "/repos/lehuunghi/vpn/releases" {
				return nil, errors.New("unexpected test network request")
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("[]")), Header: make(http.Header)}, nil
		})
		exe, err := os.Executable()
		if err != nil {
			os.Exit(2)
		}
		dir := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
		if (Manager{Dir: dir, Version: "99.0.0"}).Worker(os.Args[2]) != nil {
			os.Exit(3)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}
func TestNativeWorkerSurvivesServiceBoundary(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" || os.Getenv("VPN20_CLIENT_UPDATE_INTEGRATION") != "1" {
		t.Skip("disposable privileged CI only")
	}
	root := t.TempDir()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	name := "vpn20-client"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	source := filepath.Join(root, name)
	if err = copyFile(exe, source, 0700); err != nil {
		t.Fatal(err)
	}
	manager := Manager{Dir: root, Version: "99.0.0", executable: func() (string, error) { return source, nil }}
	if err = manager.Start(false); err != nil {
		t.Fatal("launch detached update worker", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		s := manager.Status()
		if !s.Busy && s.Phase == "current" {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("native updater did not finish without touching Client service", s.Phase)
		case <-ticker.C:
		}
	}
	if _, err = os.Stat(source); err != nil {
		t.Fatal("worker changed source executable")
	}
	t.Log("PASS: real detached helper, systemd transient unit, or launchd worker completed with no installation candidate")
}
