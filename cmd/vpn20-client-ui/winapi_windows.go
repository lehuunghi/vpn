//go:build windows

package main

import "golang.org/x/sys/windows"

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	registerClass    = user32.NewProc("RegisterClassExW")
	createWindow     = user32.NewProc("CreateWindowExW")
	defaultProc      = user32.NewProc("DefWindowProcW")
	showWindow       = user32.NewProc("ShowWindow")
	updateWindow     = user32.NewProc("UpdateWindow")
	getMessage       = user32.NewProc("GetMessageW")
	translateMessage = user32.NewProc("TranslateMessage")
	dispatchMessage  = user32.NewProc("DispatchMessageW")
	postMessage      = user32.NewProc("PostMessageW")
	postQuit         = user32.NewProc("PostQuitMessage")
	destroyWindow    = user32.NewProc("DestroyWindow")
	setTimer         = user32.NewProc("SetTimer")
	sendMessage      = user32.NewProc("SendMessageW")
	enableWindow     = user32.NewProc("EnableWindow")
	setText          = user32.NewProc("SetWindowTextW")
	visibleWindow    = user32.NewProc("IsWindowVisible")
	messageBox       = user32.NewProc("MessageBoxW")
	loadCursor       = user32.NewProc("LoadCursorW")
	createFont       = windows.NewLazySystemDLL("gdi32.dll").NewProc("CreateFontW")
	deleteObject     = windows.NewLazySystemDLL("gdi32.dll").NewProc("DeleteObject")
	openFile         = windows.NewLazySystemDLL("comdlg32.dll").NewProc("GetOpenFileNameW")
)

const (
	wmCommand = 0x111
	wmTimer   = 0x113
	wmClose   = 0x10
	wmDestroy = 2
	wmResult  = 0x8001
)

type windowClass struct {
	Size, Style                        uint32
	Procedure                          uintptr
	ClassExtra, WindowExtra            int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Name                         *uint16
	SmallIcon                          uintptr
}
type message struct {
	Window         uintptr
	ID             uint32
	WParam, LParam uintptr
	Time           uint32
	X, Y           int32
	Private        uint32
}
type openFileName struct {
	Size                         uint32
	Owner, Instance              uintptr
	Filter, CustomFilter         *uint16
	MaxCustomFilter, FilterIndex uint32
	File                         *uint16
	MaxFile                      uint32
	FileTitle                    *uint16
	MaxFileTitle                 uint32
	InitialDir, Title            *uint16
	Flags                        uint32
	FileOffset, FileExtension    uint16
	DefaultExtension             *uint16
	CustomData, Hook             uintptr
	TemplateName                 *uint16
	Reserved                     uintptr
	ReservedNumber, FlagsEx      uint32
}
