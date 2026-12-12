//go:build windows

package main

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/lehuunghi/vpn/internal/clientprofile"
	"github.com/lehuunghi/vpn/internal/clientupdate"
	"github.com/lehuunghi/vpn/mobile"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const tunnelName = "VPN20Client"
const tunnelService = "WireGuardTunnel$" + tunnelName

var version = "1.8.0"

func hiddenCommand(ctx context.Context, name string, args ...string) *exec.Cmd {
	command := exec.CommandContext(ctx, name, args...)
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	return command
}

func restrictProgram(path string) error {
	sd, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;GRGX;;;BU)")
	if err != nil {
		return err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil)
}

func wireguardPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	bundled := filepath.Join(filepath.Dir(exe), "WireGuard", "wireguard.exe")
	if _, err = os.Stat(bundled); err == nil {
		return bundled, nil
	}
	installed := filepath.Join(os.Getenv("ProgramFiles"), "WireGuard", "wireguard.exe")
	if _, err = os.Stat(installed); err != nil {
		return "", errors.New("Thiếu runtime WireGuard. Hãy chạy lại bộ cài VPN20 Client.")
	}
	return installed, nil
}
func configPath() string { return filepath.Join(dataDir(), tunnelName+".conf") }

func stopService(s *mgr.Service) error {
	state, err := s.Query()
	if err != nil {
		return err
	}
	if state.State == svc.Stopped {
		return nil
	}
	if state.State != svc.StopPending {
		if _, err = s.Control(svc.Stop); err != nil {
			return err
		}
	}
	deadline := time.Now().Add(35 * time.Second)
	for time.Now().Before(deadline) {
		state, err = s.Query()
		if err != nil {
			return err
		}
		if state.State == svc.Stopped {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errors.New("Dịch vụ chưa dừng. Hãy thử lại sau.")
}

func ownedService(s *mgr.Service, path string) bool {
	cfg, err := s.Config()
	if err != nil {
		return false
	}
	return strings.Contains(strings.ToLower(cfg.BinaryPathName), strings.ToLower(path))
}

// install is safe before pairing. The automatic bridge waits for a profile,
// instead of entering a service recovery loop on a newly installed computer.
func install() error {
	if !windows.GetCurrentProcessToken().IsElevated() {
		return errors.New("Cần quyền Administrator để cài VPN20 Client.")
	}
	if _, err := wireguardPath(); err != nil {
		return err
	}
	source, err := os.Executable()
	if err != nil {
		return err
	}
	dir := filepath.Join(os.Getenv("ProgramFiles"), "VPN20Client")
	if _, e := os.Stat(filepath.Join(filepath.Dir(source), "WireGuard", "wireguard.exe")); e == nil {
		dir = filepath.Dir(source)
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if err := restrictProgram(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dataDir(), 0700); err != nil {
		return err
	}
	if err := restrict(dataDir()); err != nil {
		return err
	}
	target := filepath.Join(dir, "vpn20-client.exe")
	if !strings.EqualFold(source, target) {
		if _, err = os.Stat(target); err == nil {
			return errors.New("Hãy dùng bộ cài để nâng cấp bản VPN20 Client đang có.")
		}
		in, e := os.Open(source)
		if e != nil {
			return e
		}
		defer in.Close()
		out, e := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0700)
		if e != nil {
			return e
		}
		_, e = io.Copy(out, in)
		closeErr := out.Close()
		if e != nil {
			return e
		}
		if closeErr != nil {
			return closeErr
		}
	}
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(serviceName)
	if err == nil {
		defer s.Close()
		if !ownedService(s, target) {
			return errors.New("Tên dịch vụ VPN20Client đã được chương trình khác sử dụng.")
		}
		if err = stopService(s); err != nil {
			return err
		}
		cfg, e := s.Config()
		if e != nil {
			return e
		}
		cfg.BinaryPathName = `"` + target + `"`
		cfg.StartType = mgr.StartAutomatic
		cfg.DelayedAutoStart = true
		if err = s.UpdateConfig(cfg); err != nil {
			return err
		}
	} else {
		if !errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
			return err
		}
		s, err = m.CreateService(serviceName, target, mgr.Config{DisplayName: "VPN20 Client", Description: "VPN20 Tailcat UDP transport", StartType: mgr.StartAutomatic, DelayedAutoStart: true, Dependencies: []string{"Tcpip"}})
		if err != nil {
			return err
		}
		defer s.Close()
	}
	if err = s.SetRecoveryActions([]mgr.RecoveryAction{{Type: mgr.ServiceRestart, Delay: 5 * time.Second}, {Type: mgr.ServiceRestart, Delay: 15 * time.Second}}, 86400); err != nil {
		return err
	}
	if err = configureStartup(startupEnabled()); err != nil {
		return err
	}
	if err = s.Start("wait"); err != nil {
		return err
	}
	if _, err = readProfile(); err == nil {
		if _, paused := os.Stat(filepath.Join(dataDir(), "paused")); paused == nil {
			return nil
		}
		return connect()
	}
	return nil
}

func migrateProfile() error {
	if _, err := os.Stat(configPath()); err == nil {
		return nil
	}
	old := filepath.Join(dataDir(), "VPN20.conf")
	if _, err := os.Stat(old); err != nil {
		return err
	}
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	if s, e := m.OpenService("WireGuardTunnel$VPN20"); e == nil {
		defer s.Close()
		if !ownedService(s, old) {
			return errors.New("Tunnel VPN20 hiện có không thuộc VPN20 Client; không tự thay thế.")
		}
		if err = stopService(s); err != nil {
			return err
		}
		if err = s.Delete(); err != nil {
			return err
		}
	} else if !errors.Is(e, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return e
	}
	return os.Rename(old, configPath())
}

func connect() error {
	return connectWithOptions(connectOptions{})
}

func connectWithOptions(options connectOptions) error {
	p, err := readProfile()
	if err != nil {
		return errors.New("Chưa có cấu hình hợp lệ. Bấm Ghép thiết bị và chọn gói mời Windows.")
	}
	if p.Config == "" {
		if err := migrateProfile(); err != nil {
			return err
		}
		b, err := os.ReadFile(configPath())
		if err != nil {
			return errors.New("Không đọc được cấu hình đã lưu. Hãy ghép lại.")
		}
		p.Config = string(b)
	}
	if options.internet != nil {
		p.Internet = *options.internet
	}
	p.LocalLAN, err = normalizeLAN(p.LocalLAN)
	if err != nil {
		return err
	}
	active, err := effectiveConfig(p)
	if err != nil {
		return err
	}
	// Retry means reload the current identity and tunnel, rather than leave a
	// running bridge retrying an old profile forever after pairing/recovery.
	if err := manageServices(false); err != nil {
		return err
	}
	// Older servers have no network endpoint: retain the last valid snapshot.
	// Never accept a response that changes keys or fails tunnel validation.
	if snapshot, e := mobile.FetchNetworkConfig(p.Address, p.Identity); e == nil {
		if updated, e := clientprofile.WithNetworkJSON(p, snapshot); e == nil {
			if config, e := effectiveConfig(updated); e == nil {
				p, active = updated, config
			}
		}
	}
	if err := saveConnectionProfile(p, active.ToWgQuick()); err != nil {
		return err
	}
	writeConnectionState("connecting")
	_ = os.Remove(filepath.Join(dataDir(), "paused"))
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	bridge, err := m.OpenService(serviceName)
	if err != nil {
		return errors.New("Dịch vụ VPN20 Client chưa được cài.")
	}
	defer bridge.Close()
	state, err := bridge.Query()
	if err != nil {
		return err
	}
	if state.State == svc.Stopped {
		if err = bridge.Start("connect"); err != nil {
			return err
		}
	}
	return startTunnelService(startupEnabled())
}

func startTunnelService(auto bool) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	wg, err := m.OpenService(tunnelService)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		exe, e := wireguardPath()
		if e != nil {
			return e
		}
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		if e = hiddenCommand(ctx, exe, "/installtunnelservice", configPath()).Run(); e != nil {
			return errors.New("Không cài được tunnel WireGuard. Hãy thử Kết nối lại bằng quyền Administrator.")
		}
		wg, err = m.OpenService(tunnelService)
	}
	if err != nil {
		return err
	}
	defer wg.Close()
	if !ownedService(wg, configPath()) {
		return errors.New("Tên tunnel đã được chương trình khác sử dụng.")
	}
	cfg, err := wg.Config()
	if err != nil {
		return err
	}
	cfg.StartType = mgr.StartManual
	// Only the bridge starts at boot; it selects a remembered server before
	// starting WireGuard. A deleted server must never start from a stale file.
	if err = wg.UpdateConfig(cfg); err != nil {
		return err
	}
	state, err := wg.Query()
	if err != nil {
		return err
	}
	if state.State == svc.Stopped {
		return wg.Start()
	}
	return nil
}

// stop/remove only services that point to this installation's files.
func manageServices(remove bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return manageServicesAt(remove, filepath.Dir(exe))
}

func manageServicesAt(remove bool, installDir string) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	exe := filepath.Join(installDir, "vpn20-client.exe")
	entries := []struct{ name, path string }{{tunnelService, configPath()}, {serviceName, exe}}
	for _, entry := range entries {
		s, e := m.OpenService(entry.name)
		if errors.Is(e, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
			continue
		}
		if e != nil {
			return e
		}
		if !ownedService(s, entry.path) {
			s.Close()
			return errors.New("Từ chối thay đổi dịch vụ không thuộc bộ cài VPN20 Client này.")
		}
		if e = stopService(s); e == nil && remove {
			e = s.Delete()
		}
		s.Close()
		if e != nil {
			return e
		}
	}
	return nil
}

func disconnect() error {
	if err := os.WriteFile(filepath.Join(dataDir(), "paused"), []byte("paused\n"), 0600); err != nil {
		return err
	}
	if err := manageServices(false); err != nil {
		return err
	}
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(tunnelService)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return nil
	}
	if err != nil {
		return err
	}
	defer s.Close()
	cfg, err := s.Config()
	if err != nil {
		return err
	}
	cfg.StartType = mgr.StartManual
	return s.UpdateConfig(cfg)
}

type connectionState struct {
	Path           string    `json:"path"`
	UpdatedAt      time.Time `json:"updatedAt"`
	ErrorCode      string    `json:"errorCode,omitempty"`
	Attempts       int       `json:"attempts,omitempty"`
	TransportStats string    `json:"transportStats,omitempty"`
}

func transportErrorCode(err error) string {
	// Only fixed codes leave the process. Never persist raw network errors,
	// because upstream errors may include a secret-bearing Tailcat address.
	message := err.Error()
	if strings.Contains(message, "cổng UDP") {
		return "local_udp_busy"
	}
	if strings.Contains(message, "danh tính") || strings.Contains(message, "địa chỉ") {
		return "profile_invalid"
	}
	return "tailcat_connect"
}

func writeConnectionState(phase string) { writeTransportState(phase, "", 0, "") }
func writeTransportState(phase, code string, attempts int, stats string) {
	body, _ := json.Marshal(connectionState{phase, time.Now().UTC(), code, attempts, stats})
	_ = atomicPrivateFile(filepath.Join(dataDir(), "connection.json"), body)
}

func printStatus() error {
	result := map[string]any{"version": version, "paired": false, "bridgeRunning": false, "wireguardRunning": false, "connected": false, "path": "disconnected"}
	_, pauseErr := os.Stat(filepath.Join(dataDir(), "paused"))
	result["paused"] = pauseErr == nil
	result["autoStart"] = startupEnabled()
	result["update"] = (clientupdate.Manager{Dir: dataDir(), Version: version}).Status()
	if c, e := readCollection(); e == nil {
		servers := []map[string]any{}
		for _, p := range c.Servers {
			servers = append(servers, map[string]any{"id": p.ID, "name": p.Name})
		}
		result["servers"] = servers
		result["selectedServer"] = c.Selected
		result["activeServer"] = c.Active
	}
	if p, err := readProfile(); err == nil {
		result["paired"] = true
		result["internetViaServer"] = p.Internet
		if active, e := effectiveConfig(p); e == nil {
			routes := []string{}
			for _, peer := range active.Peers {
				for _, prefix := range peer.AllowedIPs {
					routes = append(routes, prefix.String())
				}
			}
			result["routes"] = routes
		}
	}
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	for name, field := range map[string]string{serviceName: "bridgeRunning", tunnelService: "wireguardRunning"} {
		if s, e := m.OpenService(name); e == nil {
			if state, e := s.Query(); e == nil {
				result[field] = state.State == svc.Running
			}
			s.Close()
		}
	}
	var state connectionState
	if b, e := os.ReadFile(filepath.Join(dataDir(), "connection.json")); e == nil && json.Unmarshal(b, &state) == nil && time.Since(state.UpdatedAt) < 45*time.Second && result["bridgeRunning"] == true {
		result["path"] = state.Path
		result["errorCode"] = state.ErrorCode
		result["attempts"] = state.Attempts
		result["transportStats"] = state.TransportStats
	}
	if result["wireguardRunning"] == true && (result["path"] == "direct" || result["path"] == "relay") {
		exe, e := wireguardPath()
		if e == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			output, e := hiddenCommand(ctx, filepath.Join(filepath.Dir(exe), "wg.exe"), "show", tunnelName, "latest-handshakes").Output()
			cancel()
			if e == nil {
				for _, line := range strings.Split(string(output), "\n") {
					parts := strings.Fields(line)
					if len(parts) == 2 {
						at, e := strconv.ParseInt(parts[1], 10, 64)
						if e == nil && at > 0 && time.Since(time.Unix(at, 0)) < 180*time.Second {
							result["connected"] = true
						}
					}
				}
			}
		}
	}
	if result["wireguardRunning"] == true && result["connected"] != true && (result["path"] == "direct" || result["path"] == "relay") {
		result["errorCode"] = "wireguard_handshake"
	}
	if result["connected"] == true {
		if id, ok := result["activeServer"].(string); ok {
			markConnected(id)
		}
	}
	return json.NewEncoder(os.Stdout).Encode(result)
}

// The service records successful connections even when the GUI is closed.
// Only a fresh WireGuard handshake qualifies; Tailcat reachability alone does not.
func recentTunnelHandshake() bool {
	exe, err := wireguardPath()
	if err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	output, err := hiddenCommand(ctx, filepath.Join(filepath.Dir(exe), "wg.exe"), "show", tunnelName, "latest-handshakes").Output()
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(output), "\n") {
		parts := strings.Fields(line)
		if len(parts) != 2 {
			continue
		}
		at, err := strconv.ParseInt(parts[1], 10, 64)
		age := time.Since(time.Unix(at, 0))
		if err == nil && at > 0 && age >= 0 && age < 180*time.Second {
			return true
		}
	}
	return false
}
