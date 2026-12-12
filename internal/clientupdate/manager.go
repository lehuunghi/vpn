// Package clientupdate updates installed desktop Clients from stable VPN20
// releases. No URL, command, path or version is accepted from the client UI.
package clientupdate

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/lehuunghi/vpn/internal/update"
	"golang.org/x/mod/semver"
)

type State struct {
	Enabled        bool      `json:"enabled"`
	Current        string    `json:"current"`
	Latest         string    `json:"latest,omitempty"`
	Phase          string    `json:"phase"`
	Message        string    `json:"message"`
	Busy           bool      `json:"busy"`
	CheckedAt      time.Time `json:"checkedAt,omitempty"`
	BlockedVersion string    `json:"blockedVersion,omitempty"`
}
type Manager struct {
	Dir, Version string
	executable   func() (string, error)
}

func (m Manager) root() string { return filepath.Join(m.Dir, "client-updates") }
func (m Manager) Installing() bool {
	s := m.Status()
	return s.Busy && (s.Phase == "installing" || s.Phase == "restarting" || s.Phase == "rolling_back")
}
func (m Manager) Enabled() bool {
	b, err := os.ReadFile(filepath.Join(m.Dir, "client-update-settings.json"))
	if os.IsNotExist(err) {
		return true
	}
	var value struct {
		Enabled bool `json:"enabled"`
	}
	return err == nil && json.Unmarshal(b, &value) == nil && value.Enabled
}
func (m Manager) SetAutomatic(enabled bool) error {
	b, _ := json.Marshal(map[string]bool{"enabled": enabled})
	return privateWrite(filepath.Join(m.Dir, "client-update-settings.json"), b)
}
func (m Manager) Status() State {
	var s State
	if b, err := os.ReadFile(filepath.Join(m.root(), "state.json")); err == nil && len(b) < 65536 {
		_ = json.Unmarshal(b, &s)
	}
	s.Current = m.Version
	s.Enabled = m.Enabled()
	if s.Phase == "" {
		s.Phase = "idle"
		s.Message = "Tự kiểm tra và cập nhật bản ổn định mới."
	}
	if s.Latest != "" && semver.Compare("v"+s.Latest, "v"+m.Version) <= 0 {
		s.Latest = ""
	}
	info, err := os.Stat(filepath.Join(m.root(), "active"))
	s.Busy = err == nil && (time.Since(info.ModTime()) < 45*time.Second && !info.ModTime().After(time.Now().Add(5*time.Minute)) || workerRunning(m.root()))
	return s
}
func (m Manager) save(s State) error {
	if err := os.MkdirAll(m.root(), 0700); err != nil {
		return err
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return privateWrite(filepath.Join(m.root(), "state.json"), b)
}
func (m Manager) phase(phase, message, latest string) error {
	s := m.Status()
	s.Phase = phase
	s.Message = message
	s.Latest = latest
	s.CheckedAt = time.Now().UTC()
	return m.save(s)
}
func (m Manager) Check(ctx context.Context) (State, error) {
	if s := m.Status(); s.Busy {
		return s, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	c, err := update.ClientRelease(ctx, m.Version, runtime.GOOS, runtime.GOARCH, false)
	if err != nil {
		_ = m.phase("check_failed", "Chưa kiểm tra được bản mới. VPN vẫn hoạt động; sẽ tự thử lại.", "")
		return m.Status(), err
	}
	if c == nil {
		_ = m.phase("current", "Bạn đang dùng phiên bản ổn định mới nhất.", "")
	} else {
		_ = m.phase("available", "Có phiên bản "+c.Version+". Hồ sơ và khóa sẽ được giữ khi cập nhật.", c.Version)
	}
	return m.Status(), nil
}
func (m Manager) Run(ctx context.Context) {
	timer := time.NewTimer(time.Minute)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if m.Enabled() {
				if state, err := m.Check(ctx); err == nil && state.Latest != "" && state.Latest != state.BlockedVersion && !state.Busy {
					_ = m.Start(true)
				}
			}
			timer.Reset(6 * time.Hour)
		}
	}
}

type workRequest struct {
	Version    string `json:"version"`
	Automatic  bool   `json:"automatic"`
	Executable string `json:"executable"`
}

func (m Manager) Start(automatic bool) error {
	if automatic && !m.Enabled() {
		return nil
	}
	if !semver.IsValid("v"+m.Version) || semver.Prerelease("v"+m.Version) != "" {
		return errors.New("Chỉ tự cập nhật từ bản phát hành ổn định.")
	}
	findExecutable := m.executable
	if findExecutable == nil {
		findExecutable = os.Executable
	}
	exe, err := findExecutable()
	if err != nil {
		return err
	}
	if m.executable == nil {
		if err = validateInstalledSource(exe); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(m.root(), 0700); err != nil {
		return err
	}
	if err := secureDirectory(m.root()); err != nil {
		return err
	}
	unlock, err := acquireUpdateLock(m.root())
	if err != nil {
		return err
	}
	defer unlock()
	lock := filepath.Join(m.root(), "active")
	if info, err := os.Stat(lock); err == nil && (time.Since(info.ModTime()) > 45*time.Second || info.ModTime().After(time.Now().Add(5*time.Minute))) {
		_ = os.Remove(lock)
	}
	f, err := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return errors.New("Một lần cập nhật đang chạy.")
	}
	f.Close()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(lock)
		}
	}()
	nonce := make([]byte, 12)
	if _, err = rand.Read(nonce); err != nil {
		return err
	}
	id := hex.EncodeToString(nonce)
	if err = privateWrite(lock, []byte(id)); err != nil {
		return err
	}
	dir := filepath.Join(m.root(), id)
	if err = os.Mkdir(dir, 0700); err != nil {
		return err
	}
	b, _ := json.Marshal(workRequest{m.Version, automatic, exe})
	if err = privateWrite(filepath.Join(dir, "request.json"), b); err != nil {
		return err
	}
	helper := filepath.Join(dir, "runner")
	if runtime.GOOS == "windows" {
		helper += ".exe"
	}
	if err = copyFile(exe, helper, 0700); err != nil {
		return err
	}
	if err = m.phase("checking", "Đang chuẩn bị cập nhật; VPN tiếp tục hoạt động khi tải.", ""); err != nil {
		return err
	}
	if err = launch(helper, id, filepath.Join(dir, "worker.log")); err != nil {
		_ = m.phase("failed", "Không khởi chạy được cập nhật. Thử lại bằng quyền quản trị.", "")
		return err
	}
	ok = true
	return nil
}

type installerOps struct {
	stop, start func(context.Context, string) error
	install     func(context.Context, string, string, string) error
	wait        func(context.Context, string, string) error
}

func (m Manager) Worker(id string) (result error) {
	raw, err := hex.DecodeString(id)
	if err != nil || len(raw) != 12 {
		return errors.New("invalid update job")
	}
	dir := filepath.Join(m.root(), id)
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if filepath.Clean(filepath.Dir(exe)) != filepath.Clean(dir) {
		return errors.New("invalid update worker location")
	}
	unlock, err := acquireUpdateLock(m.root())
	if err != nil {
		return err
	}
	defer unlock()
	active, err := os.ReadFile(filepath.Join(m.root(), "active"))
	if err != nil || string(active) != id {
		return errors.New("update worker no longer owns job")
	}
	b, err := os.ReadFile(filepath.Join(dir, "request.json"))
	if err != nil {
		return err
	}
	var request workRequest
	if json.Unmarshal(b, &request) != nil || request.Version != m.Version || !filepath.IsAbs(request.Executable) || (filepath.Base(request.Executable) != "vpn20-client" && filepath.Base(request.Executable) != "vpn20-client.exe") {
		return errors.New("invalid update request")
	}
	installed := false
	defer func() {
		if result != nil {
			_ = m.phase("failed", "Cập nhật chưa hoàn tất. Kiểm tra kết nối hoặc thử lại; hồ sơ được giữ.", "")
		}
		_ = os.Remove(filepath.Join(m.root(), "active"))
		finishWorker(id, request.Executable, installed)
	}()
	if request.Automatic && !m.Enabled() {
		return m.phase("cancelled", "Đã tắt cập nhật tự động.", "")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	next, err := update.ClientRelease(ctx, m.Version, runtime.GOOS, runtime.GOARCH, false)
	if err != nil {
		return err
	}
	if next == nil {
		return m.phase("current", "Bạn đang dùng phiên bản ổn định mới nhất.", "")
	}
	if request.Automatic && next.Version == m.Status().BlockedVersion {
		return m.phase("rolled_back", "Bản này đã được khôi phục trước đó; đang chờ bản mới hơn.", next.Version)
	}
	old, err := update.ClientRelease(ctx, m.Version, runtime.GOOS, runtime.GOARCH, true)
	if err != nil {
		return err
	}
	if old == nil {
		return errors.New("current stable rollback installer unavailable")
	}
	if err = m.phase("downloading", "Đang tải và kiểm tra bản mới cùng bộ cài khôi phục.", next.Version); err != nil {
		return err
	}
	nextFile := filepath.Join(dir, next.Asset.Name)
	oldFile := filepath.Join(dir, old.Asset.Name)
	if err = update.DownloadClient(ctx, next, nextFile, runtime.GOOS, runtime.GOARCH); err != nil {
		return err
	}
	if err = update.DownloadClient(ctx, old, oldFile, runtime.GOOS, runtime.GOARCH); err != nil {
		return err
	}
	if request.Automatic && !m.Enabled() {
		return m.phase("cancelled", "Đã tắt cập nhật tự động; bản đang chạy được giữ.", next.Version)
	}
	// Verify again immediately before privilege-bearing installation.
	if err = verifyDigest(nextFile, next.Asset.Digest); err != nil {
		return err
	}
	if err = verifyDigest(oldFile, old.Asset.Digest); err != nil {
		return err
	}
	if err = validateInstalledSource(request.Executable); err != nil {
		return err
	}
	installed = true
	return m.apply(ctx, dir, request.Executable, next, old, nextFile, oldFile, installerOps{stopInstalled, startInstalled, install, waitHealthy})
}

func acquireUpdateLock(root string) (func(), error) {
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		release, ok, err := tryUpdateLock(root)
		if err != nil {
			return nil, err
		}
		if ok {
			return release, nil
		}
		select {
		case <-timer.C:
			return nil, errors.New("Một lần cập nhật đang chạy.")
		case <-ticker.C:
		}
	}
}
func workerRunning(root string) bool {
	release, ok, err := tryUpdateLock(root)
	if err != nil {
		return true
	}
	if ok {
		release()
		return false
	}
	return true
}

func (m Manager) apply(ctx context.Context, dir, executable string, next, old *update.Candidate, nextFile, oldFile string, ops installerOps) error {
	if err := m.phase("installing", "Đang cài phiên bản mới. VPN sẽ kết nối lại sau cập nhật.", next.Version); err != nil {
		return err
	}
	if err := ops.stop(ctx, executable); err != nil {
		_ = ops.start(ctx, executable)
		return err
	}
	backup := filepath.Join(dir, "profiles-backup")
	if err := backupProfiles(m.Dir, backup); err != nil {
		_ = ops.start(ctx, executable)
		return err
	}
	err := ops.install(ctx, nextFile, dir, executable)
	if err == nil {
		_ = m.phase("restarting", "Đang kiểm tra Client sau cập nhật.", next.Version)
		err = ops.wait(ctx, next.Version, executable)
	}
	if err == nil {
		return m.phase("complete", "Đã cập nhật lên "+next.Version+". Hồ sơ và khóa được giữ.", "")
	}
	_ = m.phase("rolling_back", "Bản mới chưa sẵn sàng. Đang khôi phục phiên bản trước.", next.Version)
	rollbackCtx, rollbackCancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer rollbackCancel()
	_ = ops.stop(rollbackCtx, executable)
	if restoreErr := restoreProfiles(backup, m.Dir); restoreErr != nil {
		return restoreErr
	}
	if rollbackErr := ops.install(rollbackCtx, oldFile, dir, executable); rollbackErr != nil {
		return rollbackErr
	}
	if rollbackErr := ops.wait(rollbackCtx, m.Version, executable); rollbackErr != nil {
		return rollbackErr
	}
	s := m.Status()
	s.Phase = "rolled_back"
	s.Message = "Đã khôi phục bản trước và giữ hồ sơ. Đang chờ bản mới hơn."
	s.Latest = next.Version
	s.BlockedVersion = next.Version
	return m.save(s)
}

func waitHealthy(ctx context.Context, version, executable string) error {
	deadline := time.NewTimer(90 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if healthy(ctx, version, executable) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			return errors.New("new Client readiness failed")
		case <-ticker.C:
		}
	}
}
func verifyDigest(path, digest string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return err
	}
	if digest != "sha256:"+hex.EncodeToString(h.Sum(nil)) {
		return errors.New("staged installer digest changed")
	}
	return nil
}
func copyFile(source, destination string, mode os.FileMode) error {
	info, err := os.Lstat(source)
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("invalid update source file")
	}
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	return err
}
func privateWrite(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".update-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Chmod(0600); err == nil {
		_, err = f.Write(b)
	}
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func backupProfiles(source, destination string) error {
	if err := os.Mkdir(destination, 0700); err != nil {
		return err
	}
	entries, err := os.ReadDir(source)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() || strings.HasSuffix(entry.Name(), ".log") || entry.Name() == "client-update-settings.json" {
			continue
		}
		if err := copyFile(filepath.Join(source, entry.Name()), filepath.Join(destination, entry.Name()), 0600); err != nil {
			return err
		}
	}
	return nil
}
func restoreProfiles(source, destination string) error {
	entries, err := os.ReadDir(source)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			return errors.New("unexpected profile directory")
		}
		b, err := os.ReadFile(filepath.Join(source, entry.Name()))
		if err != nil {
			return err
		}
		if err = privateWrite(filepath.Join(destination, entry.Name()), b); err != nil {
			return err
		}
	}
	return nil
}
