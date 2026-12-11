//go:build windows

package clientupdate

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc/mgr"
)

func validateInstalledSource(exe string) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	service, err := m.OpenService("VPN20Client")
	if err != nil {
		return errors.New("Cài bằng bộ cài VPN20 Client để dùng cập nhật tự động.")
	}
	defer service.Close()
	config, err := service.Config()
	if err != nil {
		return err
	}
	if !strings.HasPrefix(strings.ToLower(config.BinaryPathName), strings.ToLower("\""+exe+"\"")) {
		return errors.New("Chỉ cập nhật dịch vụ VPN20 Client đã cài.")
	}
	return nil
}
func tryUpdateLock(root string) (func(), bool, error) {
	runtime.LockOSThread()
	token, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		runtime.UnlockOSThread()
		return nil, false, err
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;GA;;;" + token.User.Sid.String() + ")")
	if err != nil {
		runtime.UnlockOSThread()
		return nil, false, err
	}
	sa := windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), SecurityDescriptor: sd}
	if canonical, err := filepath.EvalSymlinks(root); err == nil {
		root = canonical
	}
	hash := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(root))))
	name, _ := windows.UTF16PtrFromString(fmt.Sprintf(`Global\VPN20ClientUpdate-%x`, hash[:16]))
	handle, err := windows.CreateMutex(&sa, false, name)
	if err != nil && !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		runtime.UnlockOSThread()
		return nil, false, err
	}
	wait, err := windows.WaitForSingleObject(handle, 0)
	if err != nil || wait != windows.WAIT_OBJECT_0 && wait != windows.WAIT_ABANDONED {
		windows.CloseHandle(handle)
		runtime.UnlockOSThread()
		return nil, false, err
	}
	return func() { windows.ReleaseMutex(handle); windows.CloseHandle(handle); runtime.UnlockOSThread() }, true, nil
}

func secureDirectory(path string) error {
	sd, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)")
	if err != nil {
		return err
	}
	acl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil)
}
func launch(helper, id, log string) error {
	f, err := os.OpenFile(log, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	command := exec.Command(helper, "client-update-worker", id)
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP}
	command.Stdout = f
	command.Stderr = f
	if err = command.Start(); err != nil {
		return err
	}
	return command.Process.Release()
}
func finishWorker(_ string, exe string, installed bool) {
	if installed {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		_ = runNative(ctx, exe, "update-finish-ui")
	}
}
func runNative(ctx context.Context, program string, args ...string) error {
	command := exec.CommandContext(ctx, program, args...)
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return command.Run()
}
func stopInstalled(ctx context.Context, exe string) error {
	return runNative(ctx, exe, "stop-services", "--program-dir", filepath.Dir(exe))
}
func startInstalled(ctx context.Context, exe string) error { return runNative(ctx, exe, "install") }
func install(ctx context.Context, payload, dir, exe string) error {
	return runNative(ctx, payload, "/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART", "/SP-", "/CLOSEAPPLICATIONS", "/DIR="+filepath.Dir(exe), "/LOG="+filepath.Join(dir, "installer.log"))
}
func healthy(ctx context.Context, version, exe string) bool {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, exe, "status")
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	b, err := command.Output()
	var state struct {
		Version string `json:"version"`
		Bridge  bool   `json:"bridgeRunning"`
	}
	return err == nil && json.Unmarshal(b, &state) == nil && state.Version == version && state.Bridge
}
