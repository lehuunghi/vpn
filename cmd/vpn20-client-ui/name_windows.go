//go:build windows

package main

import (
	"golang.org/x/sys/windows"
	"strings"
	"syscall"
	"unsafe"
)

type serverNameDialog struct {
	window, edit     uintptr
	name             string
	accepted, closed bool
	testChoice       int
}

var currentNameDialog *serverNameDialog
var nameClassRegistered bool

// This dialog only collects a local label. No invitation is consumed until
// the user confirms, and arguments are passed directly to exec.Command.
func (ui *clientUI) serverName() (string, bool) {
	instance, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	if !nameClassRegistered {
		cursor, _, _ := loadCursor.Call(0, 32512)
		class := windowClass{Instance: instance, Procedure: syscall.NewCallback(serverNameProcedure), Cursor: cursor, Background: 6, Name: text("VPN20ServerName")}
		class.Size = uint32(unsafe.Sizeof(class))
		if ok, _, _ := registerClass.Call(uintptr(unsafe.Pointer(&class))); ok == 0 {
			showError("Chưa mở được ô đặt tên Server. Hãy thử lại.")
			return "", false
		}
		nameClassRegistered = true
	}
	d := &serverNameDialog{}
	if ui.testing {
		d.testChoice = ui.nameTestChoice
	}
	currentNameDialog = d
	defer func() { currentNameDialog = nil }()
	bounds := rect{Right: 460, Bottom: 206}
	user32.NewProc("AdjustWindowRectEx").Call(uintptr(unsafe.Pointer(&bounds)), 0x80c80000, 0, 1)
	width, height := bounds.Right-bounds.Left, bounds.Bottom-bounds.Top
	var owner rect
	user32.NewProc("GetWindowRect").Call(ui.window, uintptr(unsafe.Pointer(&owner)))
	x, y := (owner.Left+owner.Right-width)/2, (owner.Top+owner.Bottom-height)/2
	if ui.window == 0 {
		x, y = 100, 100
	}
	d.window, _, _ = createWindow.Call(1, ptr("VPN20ServerName"), ptr("Thêm server"), 0x80c80000, uintptr(x), uintptr(y), uintptr(width), uintptr(height), ui.window, 0, instance, 0)
	if d.window == 0 {
		return "", false
	}
	defer destroyWindow.Call(d.window)
	create := func(class, caption string, x, y, w, h int, id, extra uintptr) uintptr {
		control, _, _ := createWindow.Call(0, ptr(class), ptr(caption), 0x50000000|extra, uintptr(x), uintptr(y), uintptr(w), uintptr(h), d.window, id, instance, 0)
		if len(ui.fonts) > 0 {
			sendMessage.Call(control, 0x30, ui.fonts[0], 1)
		}
		return control
	}
	create("STATIC", "Tên Server", 24, 20, 412, 24, 0, 0)
	d.edit = create("EDIT", "", 24, 50, 412, 32, 1101, 0x00810080)
	sendMessage.Call(d.edit, 0xc5, 80, 0) // EM_SETLIMITTEXT, UTF-16 units
	create("STATIC", "Ví dụ: Nhà riêng, Văn phòng. Để trống để đặt tên tự động.", 24, 94, 412, 40, 0, 0)
	create("BUTTON", "Hủy", 196, 154, 112, 34, 2, 0x10000)
	create("BUTTON", "Thêm server", 320, 154, 116, 34, 1, 0x10001)
	if d.edit == 0 {
		return "", false
	}
	if ui.window != 0 {
		enableWindow.Call(ui.window, 0)
		defer func() { enableWindow.Call(ui.window, 1); foregroundWindow.Call(ui.window) }()
	}
	showWindow.Call(d.window, windows.SW_SHOWNORMAL)
	user32.NewProc("SetFocus").Call(d.edit)
	sendMessage.Call(d.window, 0x401, 1, 0) // DM_SETDEFID
	if d.testChoice != 0 {
		setTimer.Call(d.window, 1, 50, 0)
	}
	var msg message
	for !d.closed {
		value, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if value == 0 {
			postQuit.Call(msg.WParam)
			break
		}
		if int32(value) == -1 {
			break
		}
		if handled, _, _ := user32.NewProc("IsDialogMessageW").Call(d.window, uintptr(unsafe.Pointer(&msg))); handled != 0 {
			continue
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		dispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
	return d.name, d.accepted
}
func serverNameProcedure(window uintptr, msg uint32, wparam, lparam uintptr) uintptr {
	d := currentNameDialog
	if d != nil {
		switch msg {
		case wmCommand:
			switch wparam & 0xffff {
			case 1:
				buffer := make([]uint16, 81)
				getWindowText.Call(d.edit, uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)))
				d.name = strings.TrimSpace(windows.UTF16ToString(buffer))
				d.accepted = true
				d.closed = true
			case 2:
				d.closed = true
			}
			return 0
		case wmClose:
			d.closed = true
			return 0
		case wmTimer:
			if d.testChoice != 0 {
				setText.Call(d.edit, ptr("  Văn phòng \"A\"  "))
				key := uintptr(13)
				if d.testChoice == 2 {
					key = 27
				}
				postMessage.Call(d.edit, 0x100, key, 0)
				d.testChoice = 0
				user32.NewProc("KillTimer").Call(window, 1)
				setTimer.Call(window, 2, 250, 0)
			} else if wparam == 2 {
				d.closed = true // Bound a failed keyboard self-test.
			}
			return 0
		}
	}
	value, _, _ := defaultProc.Call(window, uintptr(msg), wparam, lparam)
	return value
}
