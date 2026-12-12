//go:build windows

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"encoding/xml"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"golang.org/x/sys/windows/svc/mgr"
)

const startupTask = "VPN20 Client UI"

func restoreUpdatedUI() error {
	program, err := startupUIPath()
	if err != nil {
		return err
	}
	var session uint32
	if err = windows.ProcessIdToSessionId(uint32(os.Getpid()), &session); err != nil {
		return err
	}
	if session != 0 {
		command := exec.Command(program, "--startup")
		command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP}
		if err = command.Start(); err != nil {
			return err
		}
		return command.Process.Release()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	contents, err := existingStartupTask(ctx, program)
	if err != nil || contents == nil {
		return err
	}
	_, err = scheduler(ctx, "/Run", "/TN", startupTask)
	return err
}

type startupPreferences struct {
	Enabled bool `json:"enabled"`
}

func startupEnabled() bool {
	b, err := os.ReadFile(filepath.Join(dataDir(), "startup.json"))
	if os.IsNotExist(err) {
		return true
	} // preserve the existing automatic service
	var p startupPreferences
	return err == nil && json.Unmarshal(b, &p) == nil && p.Enabled
}

func startupUIPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(exe), "vpn20-client-ui.exe"), nil
}

func scheduledTaskXML(sid, program string) string {
	escape := func(value string) string {
		var b bytes.Buffer
		_ = xml.EscapeText(&b, []byte(value))
		return b.String()
	}
	return `<?xml version="1.0" encoding="UTF-16"?><Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task"><RegistrationInfo><Description>VPN20 Client user interface. VPN transport runs as a Windows service.</Description></RegistrationInfo><Triggers><LogonTrigger><Enabled>true</Enabled><UserId>` + escape(sid) + `</UserId><Delay>PT8S</Delay></LogonTrigger></Triggers><Principals><Principal id="User"><UserId>` + escape(sid) + `</UserId><LogonType>InteractiveToken</LogonType><RunLevel>HighestAvailable</RunLevel></Principal></Principals><Settings><MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy><DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries><StopIfGoingOnBatteries>false</StopIfGoingOnBatteries><AllowHardTerminate>true</AllowHardTerminate><StartWhenAvailable>true</StartWhenAvailable><ExecutionTimeLimit>PT0S</ExecutionTimeLimit></Settings><Actions Context="User"><Exec><Command>` + escape(program) + `</Command><Arguments>--startup</Arguments></Exec></Actions></Task>`
}

// Automatic upgrades run in session zero. Keep an existing user's task and
// never create an InteractiveToken task for SYSTEM. A later interactive
// enable can create a missing task for that user.
func startupDefinition(previous []byte, sid, program string, session uint32) []byte {
	if previous != nil {
		return previous
	}
	if session == 0 {
		return nil
	}
	return encodeTaskXML(scheduledTaskXML(sid, program))
}

func taskOwned(contents []byte, program string) bool {
	if len(contents) >= 2 && (contents[0] == 0xff && contents[1] == 0xfe || contents[1] == 0) {
		if contents[0] == 0xff {
			contents = contents[2:]
		}
		words := make([]uint16, len(contents)/2)
		for i := range words {
			words[i] = binary.LittleEndian.Uint16(contents[i*2:])
		}
		contents = []byte(string(utf16.Decode(words)))
	}
	contents = []byte(strings.ReplaceAll(strings.ReplaceAll(string(contents), `encoding="UTF-16"`, `encoding="UTF-8"`), `encoding="utf-16"`, `encoding="UTF-8"`))
	var task struct {
		Actions struct {
			Exec []struct {
				Command   string
				Arguments string
			}
		}
	}
	if xml.Unmarshal(contents, &task) != nil || len(task.Actions.Exec) != 1 {
		return false
	}
	exec := task.Actions.Exec[0]
	return strings.EqualFold(filepath.Clean(strings.Trim(exec.Command, `"`)), filepath.Clean(program)) && strings.TrimSpace(exec.Arguments) == "--startup"
}

func scheduler(ctx context.Context, args ...string) ([]byte, error) {
	exe := filepath.Join(os.Getenv("SystemRoot"), "System32", "schtasks.exe")
	return hiddenCommand(ctx, exe, args...).Output()
}

func existingStartupTask(ctx context.Context, program string) ([]byte, error) {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Schedule\TaskCache\Tree\`+startupTask, registry.QUERY_VALUE)
	if errors.Is(err, windows.ERROR_FILE_NOT_FOUND) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.New("Không đọc được tác vụ khởi động Windows.")
	}
	key.Close()
	b, err := scheduler(ctx, "/Query", "/TN", startupTask, "/XML")
	if err != nil || !taskOwned(b, program) {
		return nil, errors.New("Tác vụ khởi động VPN20 không thuộc bộ cài này; chưa thay đổi.")
	}
	return b, nil
}

func registerStartupTask(ctx context.Context, contents []byte) error {
	f, err := os.CreateTemp(dataDir(), ".startup-*.xml")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(contents); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	_, err = scheduler(ctx, "/Create", "/TN", startupTask, "/XML", f.Name(), "/F")
	return err
}

func encodeTaskXML(text string) []byte {
	words := utf16.Encode([]rune(text))
	out := make([]byte, 2+len(words)*2)
	out[0], out[1] = 0xff, 0xfe
	for i, word := range words {
		binary.LittleEndian.PutUint16(out[2+i*2:], word)
	}
	return out
}

func removeStartupTask() error {
	program, err := startupUIPath()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	existing, err := existingStartupTask(ctx, program)
	if err != nil || existing == nil {
		return err
	}
	if _, err = scheduler(ctx, "/Delete", "/TN", startupTask, "/F"); err != nil {
		return errors.New("Không xóa được tác vụ khởi động VPN20.")
	}
	return nil
}

// Changes only this installation's startup entries, without stopping a VPN
// already connected. The service works before logon; the UI opens in the tray
// when the administrator who enables this option logs in, without a UAC prompt.
func configureStartup(enabled bool) error {
	program, err := startupUIPath()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	previous, err := existingStartupTask(ctx, program)
	if err != nil {
		return err
	}
	if enabled {
		if _, err = os.Stat(program); err != nil {
			return errors.New("Thiếu giao diện VPN20 Client. Hãy cài lại.")
		}
		user, err := windows.GetCurrentProcessToken().GetTokenUser()
		if err != nil {
			return errors.New("Không xác định được tài khoản khởi động Windows.")
		}
		var session uint32
		if err = windows.ProcessIdToSessionId(uint32(os.Getpid()), &session); err != nil {
			return err
		}
		definition := startupDefinition(previous, user.User.Sid.String(), program, session)
		if previous == nil && definition != nil {
			if err = registerStartupTask(ctx, definition); err != nil {
				return errors.New("Không bật được khởi động cùng Windows. Kiểm tra quyền Administrator.")
			}
		}
	} else if previous != nil {
		if _, err = scheduler(ctx, "/Delete", "/TN", startupTask, "/F"); err != nil {
			return errors.New("Không tắt được tác vụ khởi động Windows.")
		}
	}
	restoreTask := func() {
		if previous != nil {
			_ = registerStartupTask(ctx, previous)
		} else {
			_, _ = scheduler(ctx, "/Delete", "/TN", startupTask, "/F")
		}
	}
	if err = updateStartupServices(enabled); err != nil {
		restoreTask()
		return err
	}
	b, _ := json.Marshal(startupPreferences{enabled})
	if err = atomicPrivateFile(filepath.Join(dataDir(), "startup.json"), b); err != nil {
		_ = updateStartupServices(startupEnabled())
		restoreTask()
		return errors.New("Chưa lưu được tùy chọn khởi động Windows.")
	}
	return nil
}

func updateStartupServices(enabled bool) (err error) {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	var applied []struct {
		name   string
		config mgr.Config
	}
	defer func() {
		if err != nil {
			for _, entry := range applied {
				if old, e := m.OpenService(entry.name); e == nil {
					_ = old.UpdateConfig(entry.config)
					old.Close()
				}
			}
		}
	}()
	for _, entry := range []struct{ name, path string }{{serviceName, exe}, {tunnelService, configPath()}} {
		s, err := m.OpenService(entry.name)
		if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
			continue
		}
		if err != nil {
			return err
		}
		if !ownedService(s, entry.path) {
			s.Close()
			return errors.New("Từ chối thay đổi dịch vụ không thuộc VPN20 Client.")
		}
		old, err := s.Config()
		if err == nil {
			next := old
			next.StartType = mgr.StartManual
			next.DelayedAutoStart = false
			if enabled && entry.name == serviceName {
				next.StartType = mgr.StartAutomatic
				next.DelayedAutoStart = entry.name == serviceName
			}
			err = s.UpdateConfig(next)
		}
		s.Close()
		if err != nil {
			return errors.New("Không cập nhật được chế độ khởi động dịch vụ VPN20.")
		}
		applied = append(applied, struct {
			name   string
			config mgr.Config
		}{entry.name, old})
	}
	return nil
}

func prepareBootTunnel(p profile) error {
	if p.Config == "" {
		b, err := os.ReadFile(configPath())
		if err != nil {
			return err
		}
		p.Config = string(b)
	}
	active, err := effectiveConfig(p)
	if err != nil {
		return err
	}
	text := active.ToWgQuick()
	previous, err := os.ReadFile(configPath())
	if err != nil || string(previous) != text {
		m, err := mgr.Connect()
		if err != nil {
			return err
		}
		if wg, e := m.OpenService(tunnelService); e == nil {
			if !ownedService(wg, configPath()) {
				wg.Close()
				m.Disconnect()
				return errors.New("Foreign tunnel service")
			}
			err = stopService(wg)
			wg.Close()
		}
		m.Disconnect()
		if err != nil {
			return err
		}
	}
	if err = saveConnectionProfile(p, text); err != nil {
		return err
	}
	return startTunnelService(true)
}
