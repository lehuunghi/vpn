//go:build windows

package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// A reentrant OS mutex covers migration and read/modify/write transactions
// across the GUI CLI processes and the background service. Mutex ownership is
// thread-scoped, so the goroutine stays on its OS thread until release.
func lockProfiles() (func(), error) {
	runtime.LockOSThread()
	u, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		runtime.UnlockOSThread()
		return nil, err
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;GA;;;" + u.User.Sid.String() + ")")
	if err != nil {
		runtime.UnlockOSThread()
		return nil, err
	}
	sa := windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), SecurityDescriptor: sd}
	sum := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(dataDir()))))
	name, _ := windows.UTF16PtrFromString(fmt.Sprintf(`Global\VPN20ClientProfiles-%x`, sum[:16]))
	handle, err := windows.CreateMutex(&sa, false, name)
	if err != nil && !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		runtime.UnlockOSThread()
		return nil, err
	}
	wait, err := windows.WaitForSingleObject(handle, 5000)
	if err != nil || wait != windows.WAIT_OBJECT_0 && wait != windows.WAIT_ABANDONED {
		windows.CloseHandle(handle)
		runtime.UnlockOSThread()
		return nil, errors.New("Cấu hình đang được cập nhật; hãy thử lại.")
	}
	return func() { windows.ReleaseMutex(handle); windows.CloseHandle(handle); runtime.UnlockOSThread() }, nil
}
