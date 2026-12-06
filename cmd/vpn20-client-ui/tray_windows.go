//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

func (ui *clientUI) setupTray() {
	exe, _ := os.Executable()
	ui.icon, _, _ = loadImage.Call(0, ptr(filepath.Join(filepath.Dir(exe), "vpn20.ico")), 1, 32, 32, 0x10)
	ui.ownedIcon = ui.icon != 0
	if ui.icon == 0 {
		ui.icon, _, _ = loadIcon.Call(0, 32512)
	}
	sendMessage.Call(ui.window, 0x80, 0, ui.icon)
	sendMessage.Call(ui.window, 0x80, 1, ui.icon)
	msg, _, _ := registerMessage.Call(ptr("TaskbarCreated"))
	ui.taskbarCreated = uint32(msg)
	if msg != 0 {
		// Explorer is normally at a lower integrity level than this elevated
		// UI. Allow only its taskbar-recreation broadcast through UIPI.
		allowWindowMessage.Call(ui.window, msg, 1, 0)
	}
	ui.ensureTray()
}

func (ui *clientUI) trayData() trayIconData {
	d := trayIconData{Window: ui.window, ID: 1, Flags: 1 | 2 | 4 | 0x80, Callback: wmTray, Icon: ui.icon}
	d.Size = uint32(unsafe.Sizeof(d))
	tip := "VPN20 Client"
	if ui.trayStatus != "" {
		tip += " · " + ui.trayStatus
	}
	units := utf16.Encode([]rune(tip))
	if len(units) > 127 {
		units = units[:127]
		if units[126] >= 0xd800 && units[126] <= 0xdbff {
			units = units[:126]
		}
	}
	copy(d.Tip[:], units)
	return d
}

func (ui *clientUI) ensureTray() bool {
	d := ui.trayData()
	op := uintptr(0) // NIM_ADD
	if ui.trayAdded {
		op = 1
	}
	ok, _, _ := notifyIcon.Call(op, uintptr(unsafe.Pointer(&d)))
	if ok == 0 && ui.trayAdded {
		ui.trayAdded = false
		op = 0
		ok, _, _ = notifyIcon.Call(0, uintptr(unsafe.Pointer(&d)))
	}
	ui.trayAdded = ok != 0
	if ui.trayTesting {
		fmt.Printf("notify operation=%d success=%t\n", op, ui.trayAdded)
	}
	if ui.trayAdded && op == 0 {
		d.Version = 4
		notifyIcon.Call(4, uintptr(unsafe.Pointer(&d)))
	}
	return ui.trayAdded
}

func (ui *clientUI) removeTray() {
	if ui.trayAdded {
		d := ui.trayData()
		notifyIcon.Call(2, uintptr(unsafe.Pointer(&d)))
		ui.trayAdded = false
	}
}

func (ui *clientUI) hideToTray() {
	if ui.ensureTray() {
		showWindow.Call(ui.window, windows.SW_HIDE)
	} else {
		// Do not strand the app if Explorer is unavailable; leave a taskbar
		// button from which the user can restore it. No VPN command is sent.
		ui.trayFallback = true
		showWindow.Call(ui.window, windows.SW_MINIMIZE)
		ui.trayFallback = false
	}
}

func (ui *clientUI) restoreWindow() {
	showWindow.Call(ui.window, windows.SW_RESTORE)
	foregroundWindow.Call(ui.window)
}

func (ui *clientUI) trayMenu() {
	menu, _, _ := createPopupMenu.Call()
	if menu == 0 {
		return
	}
	defer destroyMenu.Call(menu)
	appendMenu.Call(menu, 0, 4001, ptr("Mở VPN20 Client"))
	flags := uintptr(0)
	if ui.busy && ui.busyAction != "status" || ui.pending != nil {
		flags = 3
	}
	appendMenu.Call(menu, flags, 4002, ptr("Ngắt kết nối VPN"))
	appendMenu.Call(menu, 0x800, 0, 0)
	appendMenu.Call(menu, flags, 4003, ptr("Thoát giao diện — giữ VPN"))
	var point struct{ X, Y int32 }
	getCursorPos.Call(uintptr(unsafe.Pointer(&point)))
	foregroundWindow.Call(ui.window)
	command, _, _ := trackPopupMenu.Call(menu, 0x182, uintptr(point.X), uintptr(point.Y), 0, ui.window, 0)
	postMessage.Call(ui.window, 0, 0, 0)
	switch command {
	case 4001:
		ui.restoreWindow()
	case 4002:
		ui.request("disconnect")
	case 4003:
		destroyWindow.Call(ui.window)
	}
}

// Native smoke test: no CLI, profile, driver, service or network is touched.
func (ui *clientUI) testTrayStep() {
	defer func() {
		visible, _, _ := visibleWindow.Call(ui.window)
		fmt.Printf("tray step=%d visible=%t registered=%t failed=%t\n", ui.trayStep, visible != 0, ui.trayAdded, ui.failed)
	}()
	switch ui.trayStep {
	case 0:
		ui.hideToTray()
		visible, _, _ := visibleWindow.Call(ui.window)
		if visible != 0 || !ui.trayAdded {
			ui.failed = true
		}
	case 1:
		ui.restoreWindow()
		visible, _, _ := visibleWindow.Call(ui.window)
		if visible == 0 {
			ui.failed = true
		}
	case 2:
		ui.removeTray()
		windowProcedure(ui.window, ui.taskbarCreated, 0, 0)
		if !ui.trayAdded {
			ui.failed = true
		}
	case 3:
		windowProcedure(ui.window, wmClose, 0, 0)
		visible, _, _ := visibleWindow.Call(ui.window)
		if visible != 0 {
			ui.failed = true
		}
		destroyWindow.Call(ui.window)
	}
	ui.trayStep++
}
