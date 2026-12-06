//go:build windows

// VPN20 Client's GUI-subsystem launcher never allocates a console window.
package main

import (
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func main() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	selfTest := len(os.Args) == 2 && os.Args[1] == "--self-test"
	if !selfTest && !windows.GetCurrentProcessToken().IsElevated() {
		verb, _ := windows.UTF16PtrFromString("runas")
		file, _ := windows.UTF16PtrFromString(exe)
		_ = windows.ShellExecute(0, verb, file, nil, nil, windows.SW_HIDE)
		return
	}
	args := []string{"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-STA", "-WindowStyle", "Hidden", "-File", filepath.Join(filepath.Dir(exe), "VPN20-Client.ps1")}
	if selfTest {
		console, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetConsoleWindow").Call()
		if console != 0 {
			os.Exit(2)
		}
		args = append(args, "-SelfTest")
	}
	command := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), args...)
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	if selfTest {
		if err = command.Run(); err != nil {
			os.Exit(1)
		}
	} else if err = command.Start(); err != nil {
		os.Exit(1)
	}
}
