//go:build windows

// Native Windows GUI: no PowerShell UI process or script encoding dependency.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

var activeUI *clientUI
var buildLabel string
var texts = map[string]*uint16{}

func text(s string) *uint16 {
	if p := texts[s]; p != nil {
		return p
	}
	p, _ := windows.UTF16PtrFromString(s)
	texts[s] = p
	return p
}
func ptr(s string) uintptr { return uintptr(unsafe.Pointer(text(s))) }
func showError(s string)   { messageBox.Call(0, ptr(s), ptr("VPN20 Client"), 0x10) }
func appTitle() string {
	if buildLabel != "" {
		return "VPN20 Client · " + buildLabel
	}
	return "VPN20 Client"
}

type clientStatus struct {
	Servers []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"servers"`
	SelectedServer   string   `json:"selectedServer"`
	ActiveServer     string   `json:"activeServer"`
	Paired           bool     `json:"paired"`
	Connected        bool     `json:"connected"`
	BridgeRunning    bool     `json:"bridgeRunning"`
	WireGuardRunning bool     `json:"wireguardRunning"`
	Path             string   `json:"path"`
	ErrorCode        string   `json:"errorCode"`
	Paused           bool     `json:"paused"`
	Internet         bool     `json:"internetViaServer"`
	Routes           []string `json:"routes"`
	AutoStart        bool     `json:"autoStart"`
}
type result struct {
	action string
	output []byte
	err    error
}
type queuedCommand struct {
	action    string
	arguments []string
}
type clientUI struct {
	serverPicker                      uintptr
	serverIDs                         []string
	serverSignature                   string
	window, state, detail             uintptr
	buttons, fonts                    []uintptr
	cli                               string
	busy, testing, failed             bool
	busyAction                        string
	pending                           *queuedCommand
	results                           chan result
	context                           context.Context
	cancel                            context.CancelFunc
	icon                              uintptr
	ownedIcon, trayAdded, trayTesting bool
	taskbarCreated                    uint32
	trayStep                          int
	trayStatus                        string
	trayFallback                      bool
	internetCheck, deleteServer       uintptr
	optionsDirty, optionsLoaded       bool
	startupCheck                      uintptr
	startup                           bool
}

func main() {
	runtime.LockOSThread()
	exe, err := os.Executable()
	if err != nil {
		showError("Không xác định được thư mục VPN20 Client. Hãy cài lại.")
		return
	}
	trayTesting := len(os.Args) == 2 && os.Args[1] == "--tray-self-test"
	testing := trayTesting || len(os.Args) == 2 && os.Args[1] == "--self-test"
	startup, elevated := false, false
	for _, arg := range os.Args[1:] {
		if arg == "--startup" {
			startup = true
		}
		if arg == "--elevated" {
			elevated = true
		}
	}
	if !testing && !windows.GetCurrentProcessToken().IsElevated() {
		if elevated {
			showError("Windows chưa cấp quyền Administrator cho VPN20 Client. Hãy chọn Run as administrator hoặc kiểm tra chính sách của máy.")
			return
		}
		arguments := "--elevated"
		if startup {
			arguments += " --startup"
		}
		if err = windows.ShellExecute(0, text("runas"), text(exe), text(arguments), nil, windows.SW_SHOWNORMAL); err != nil {
			showError("Không mở được VPN20 Client bằng quyền Administrator. Hãy chọn Run as administrator từ Start Menu.\n\n" + err.Error())
		}
		return
	}
	if testing {
		console, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetConsoleWindow").Call()
		if console != 0 {
			os.Exit(2)
		}
	}
	if trayTesting {
		if shell, _, _ := findWindow.Call(ptr("Shell_TrayWnd"), 0); shell == 0 {
			fmt.Println("SKIP: no interactive Explorer taskbar is accessible in this session")
			os.Exit(77)
		}
	}
	if !testing {
		if window, _, _ := findWindow.Call(ptr("VPN20ClientNative"), 0); window != 0 {
			if !startup {
				postMessage.Call(window, wmShow, 0, 0)
				foregroundWindow.Call(window)
			}
			return
		}
	}
	ui := &clientUI{cli: filepath.Join(filepath.Dir(exe), "vpn20-client.exe"), testing: testing, trayTesting: trayTesting, startup: startup, results: make(chan result, 8)}
	ui.context, ui.cancel = context.WithCancel(context.Background())
	activeUI = ui
	err = ui.run()
	ui.cancel()
	if err != nil {
		if !testing {
			showError("Không mở được cửa sổ VPN20 Client. Hãy cài lại.\n\n" + err.Error())
		}
		os.Exit(1)
	}
	if ui.failed {
		os.Exit(1)
	}
}
func (ui *clientUI) run() error {
	instance, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	cursor, _, _ := loadCursor.Call(0, 32512)
	class := windowClass{Instance: instance, Procedure: syscall.NewCallback(windowProcedure), Cursor: cursor, Background: 16, Name: text("VPN20ClientNative")}
	class.Size = uint32(unsafe.Sizeof(class))
	if value, _, e := registerClass.Call(uintptr(unsafe.Pointer(&class))); value == 0 {
		return fmt.Errorf("RegisterClass: %w", e)
	}
	var err error
	ui.window, _, err = createWindow.Call(0, uintptr(unsafe.Pointer(class.Name)), ptr(appTitle()), 0x00ca0000, 0x80000000, 0x80000000, 590, 610, 0, 0, instance, 0)
	if ui.window == 0 {
		return fmt.Errorf("CreateWindow: %w", err)
	}
	for _, spec := range []struct{ height, weight int32 }{{-18, 400}, {-28, 600}} {
		font, _, _ := createFont.Call(uintptr(spec.height), 0, 0, 0, uintptr(spec.weight), 0, 0, 0, 1, 0, 0, 5, 0, ptr("Segoe UI"))
		ui.fonts = append(ui.fonts, font)
	}
	defer func() {
		for _, font := range ui.fonts {
			if font != 0 {
				deleteObject.Call(font)
			}
		}
	}()
	title := ui.control("STATIC", appTitle(), 28, 20, 520, 48, 0, 0)
	sendMessage.Call(title, 0x30, ui.fonts[1], 1)
	ui.control("STATIC", "Kết nối an toàn vào mạng VPN và LAN của bạn.", 30, 78, 520, 40, 0, 0)
	ui.state = ui.control("STATIC", "Đang kiểm tra trạng thái…", 30, 132, 520, 42, 0, 0)
	ui.detail = ui.control("STATIC", "Thêm server bằng gói mời; giữ nguyên các server đã ghép.", 30, 184, 520, 46, 0, 0)
	ui.serverPicker = ui.control("COMBOBOX", "", 30, 232, 350, 220, 1007, 0x00210003)
	ui.deleteServer = ui.control("BUTTON", "Xóa server", 395, 232, 155, 30, 1008, 0x10000)
	for index, caption := range []string{"Thêm server", "Kết nối", "Ngắt kết nối"} {
		ui.buttons = append(ui.buttons, ui.control("BUTTON", caption, 30+175*index, 270, 155, 42, uintptr(1001+index), 0x10000))
	}
	ui.internetCheck = ui.control("BUTTON", "Dùng Internet qua Server", 30, 333, 520, 30, 1004, 0x10003 /* tab stop + auto checkbox */)
	ui.startupCheck = ui.control("BUTTON", "Khởi động cùng Windows và tự kết nối", 30, 375, 520, 30, 1006, 0x10003)
	ui.control("STATIC", "LAN được cấu hình trên Server. Tùy chọn Internet áp dụng khi bấm Kết nối. Khởi động Windows áp dụng ngay.", 30, 420, 520, 65, 0, 0)
	if !ui.startup {
		showWindow.Call(ui.window, windows.SW_SHOWNORMAL)
	}
	// A caller (including an installer) may supply SW_HIDE in STARTUPINFO.
	// The first ShowWindow honors it; the requested UI must still become visible.
	if visible, _, _ := visibleWindow.Call(ui.window); visible == 0 && !ui.startup {
		showWindow.Call(ui.window, windows.SW_SHOWNORMAL)
	}
	updateWindow.Call(ui.window)
	ui.setupTray()
	if ui.startup {
		ui.hideToTray()
	}
	defer func() {
		ui.removeTray()
		if ui.ownedIcon {
			destroyIcon.Call(ui.icon)
		}
	}()
	if ui.trayTesting {
		setTimer.Call(ui.window, 3, 350, 0)
	} else if ui.testing {
		// An empty server picker returns CB_ERR. Exercise its notification in
		// the real installed GUI so it cannot become an out-of-range panic.
		sendMessage.Call(ui.window, 0x0111, uintptr(1<<16|1007), ui.serverPicker)
		setTimer.Call(ui.window, 2, 2000, 0)
	} else {
		setTimer.Call(ui.window, 1, 3000, 0)
		ui.request("status")
	}
	var msg message
	for {
		value, _, e := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(value) == -1 {
			return e
		}
		if value == 0 {
			return nil
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		dispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
}
func (ui *clientUI) control(class, caption string, x, y, width, height int, id, extra uintptr) uintptr {
	window, _, _ := createWindow.Call(0, ptr(class), ptr(caption), 0x50000000|extra, uintptr(x), uintptr(y), uintptr(width), uintptr(height), ui.window, id, 0, 0)
	if window == 0 {
		ui.failed = true
	}
	sendMessage.Call(window, 0x30, ui.fonts[0], 1)
	return window
}
func windowProcedure(window uintptr, msg uint32, wparam, lparam uintptr) uintptr {
	ui := activeUI
	if ui != nil {
		if msg == ui.taskbarCreated && ui.taskbarCreated != 0 {
			ui.trayAdded = false
			ui.ensureTray()
			return 0
		}
		switch msg {
		case wmTray:
			switch uint32(lparam) & 0xffff {
			case 0x202, 0x203, 0x400, 0x401:
				ui.restoreWindow()
			case 0x205, 0x7b:
				ui.trayMenu()
			}
			return 0
		case wmShow:
			ui.restoreWindow()
			return 0
		case wmSize:
			if wparam == 1 && !ui.testing && !ui.trayFallback {
				ui.hideToTray()
			}
			return 0
		case wmCommand:
			if ui.busy && (ui.busyAction != "status" || ui.pending != nil) {
				return 0
			}
			switch wparam & 0xffff {
			case 1001:
				if path := ui.invitation(); path != "" {
					ui.request("pair", path)
				}
			case 1002:
				ui.requestConnect()
			case 1003:
				ui.request("disconnect")
			case 1004:
				ui.optionsDirty = true
			case 1008:
				index, _, _ := sendMessage.Call(ui.serverPicker, 0x147, 0, 0)
				if index < uintptr(len(ui.serverIDs)) {
					answer, _, _ := messageBox.Call(ui.window, ptr("Xóa hồ sơ Server đã chọn khỏi thiết bị này? Nếu đang sử dụng, VPN sẽ ngắt và không tự chuyển Server khác. Máy chủ và các hồ sơ khác được giữ nguyên."), ptr("Xóa server"), 0x124)
					if answer == 6 {
						ui.optionsDirty = false
						ui.optionsLoaded = false
						ui.request("remove", ui.serverIDs[index])
					}
				}
			case 1006:
				checked, _, _ := sendMessage.Call(ui.startupCheck, 0xf0, 0, 0)
				ui.request("autostart", strconv.FormatBool(checked == 1))
			case 1007:
				if wparam>>16 == 1 {
					index, _, _ := sendMessage.Call(ui.serverPicker, 0x147, 0, 0)
					if index < uintptr(len(ui.serverIDs)) {
						ui.optionsDirty = false
						ui.optionsLoaded = false
						ui.request("select", ui.serverIDs[index])
					}
				}
			}
			return 0
		case wmTimer:
			if wparam == 3 && ui.trayTesting {
				ui.testTrayStep()
			} else if wparam == 2 {
				visible, _, _ := visibleWindow.Call(window)
				if visible == 0 || len(ui.buttons) != 3 || ui.state == 0 || ui.detail == 0 || ui.internetCheck == 0 || ui.deleteServer == 0 {
					ui.failed = true
				}
				destroyWindow.Call(window)
			} else if !ui.busy {
				ui.request("status")
			}
			return 0
		case wmResult:
			ui.complete(<-ui.results)
			return 0
		case wmClose:
			ui.hideToTray()
			return 0
		case 0x16: // WM_ENDSESSION: allow logout/installer Restart Manager to exit.
			if wparam != 0 {
				destroyWindow.Call(window)
			}
			return 0
		case wmDestroy:
			ui.removeTray()
			postQuit.Call(0)
			return 0
		}
	}
	value, _, _ := defaultProc.Call(window, uintptr(msg), wparam, lparam)
	return value
}
func (ui *clientUI) invitation() string {
	file := make([]uint16, 32768)
	filter := utf16.Encode([]rune("Gói mời VPN20 (*.json)\x00*.json\x00\x00"))
	dialog := openFileName{Owner: ui.window, Filter: &filter[0], FilterIndex: 1, File: &file[0], MaxFile: uint32(len(file)), Title: text("Chọn gói mời Windows VPN20"), Flags: 0x00001808}
	dialog.Size = uint32(unsafe.Sizeof(dialog))
	value, _, _ := openFile.Call(uintptr(unsafe.Pointer(&dialog)))
	if value == 0 {
		return ""
	}
	return windows.UTF16ToString(file)
}
func (ui *clientUI) request(action string, arguments ...string) {
	if ui.busy {
		if action != "status" && ui.busyAction == "status" {
			ui.pending = &queuedCommand{action, append([]string(nil), arguments...)}
			ui.enableControls(false)
			setText.Call(ui.state, ptr("Đang thực hiện…"))
		}
		return
	}
	ui.busy = true
	ui.busyAction = action
	if action != "status" {
		ui.enableControls(false)
		setText.Call(ui.state, ptr("Đang thực hiện…"))
	}
	go func() {
		ctx, cancel := context.WithTimeout(ui.context, 75*time.Second)
		defer cancel()
		command := exec.CommandContext(ctx, ui.cli, append([]string{action}, arguments...)...)
		command.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW, HideWindow: true}
		output, err := command.CombinedOutput()
		select {
		case ui.results <- result{action, output, err}:
			postMessage.Call(ui.window, wmResult, 0, 0)
		case <-ui.context.Done():
		}
	}()
}
func (ui *clientUI) enableControls(on bool) {
	var value uintptr
	if on {
		value = 1
	}
	for _, button := range ui.buttons {
		enableWindow.Call(button, value)
	}
	if ui.serverPicker != 0 {
		enableWindow.Call(ui.serverPicker, value)
	}
	if ui.internetCheck != 0 {
		enableWindow.Call(ui.internetCheck, value)
	}
	if ui.deleteServer != 0 {
		enableWindow.Call(ui.deleteServer, value)
	}
	if ui.startupCheck != 0 {
		enableWindow.Call(ui.startupCheck, value)
	}
}
func (ui *clientUI) requestConnect() {
	checked, _, _ := sendMessage.Call(ui.internetCheck, 0xf0 /* BM_GETCHECK */, 0, 0)
	ui.request("connect", "--internet="+strconv.FormatBool(checked == 1))
	ui.optionsDirty = false
}
func (ui *clientUI) complete(r result) {
	ui.busy = false
	if queued := ui.pending; queued != nil {
		ui.pending = nil
		ui.request(queued.action, queued.arguments...)
		return
	}
	ui.enableControls(true)
	if r.err != nil {
		setText.Call(ui.state, ptr("Chưa thực hiện được"))
		detail := "Kiểm tra Internet, quyền Administrator và thử lại."
		if r.action == "status" {
			detail = "Không đọc được trạng thái dịch vụ. Hãy cài lại hoặc sửa chữa VPN20 Client."
		}
		if r.action == "pair" {
			detail = "Ghép chưa thành công. Tạo gói mời mới, kiểm tra Internet và Server rồi thử lại. Cấu hình đã ghép trước đó được giữ."
		}
		setText.Call(ui.detail, ptr(detail))
		return
	}
	if r.action == "pair" {
		ui.optionsDirty = false
		ui.optionsLoaded = false
		ui.request("status")
		return
	}
	if r.action != "status" {
		ui.request("status")
		return
	}
	var status clientStatus
	if json.Unmarshal(r.output, &status) != nil {
		setText.Call(ui.state, ptr("Không đọc được trạng thái"))
		return
	}
	signatureBytes, _ := json.Marshal(status.Servers)
	signature := string(signatureBytes) + status.SelectedServer
	if signature != ui.serverSignature {
		ui.serverSignature = signature
		ui.serverIDs = nil
		sendMessage.Call(ui.serverPicker, 0x14b, 0, 0)
		for i, p := range status.Servers {
			ui.serverIDs = append(ui.serverIDs, p.ID)
			sendMessage.Call(ui.serverPicker, 0x143, 0, ptr(p.Name))
			if p.ID == status.SelectedServer {
				sendMessage.Call(ui.serverPicker, 0x14e, uintptr(i), 0)
			}
		}
	}
	var startupChecked uintptr
	if status.AutoStart {
		startupChecked = 1
	}
	sendMessage.Call(ui.startupCheck, 0xf1, startupChecked, 0)
	if !ui.optionsLoaded || !ui.optionsDirty {
		var checked uintptr
		if status.Internet {
			checked = 1
		}
		sendMessage.Call(ui.internetCheck, 0xf1 /* BM_SETCHECK */, checked, 0)
		ui.optionsLoaded = true
		ui.optionsDirty = false
	}
	title, detail := statusText(status)
	if status.ActiveServer != "" && status.SelectedServer != status.ActiveServer && status.BridgeRunning {
		detail = "Bấm Kết nối để chuyển sang server đã chọn. Phiên đang chạy được giữ đến khi bạn kết nối."
	}
	ui.trayStatus = title
	ui.ensureTray()
	setText.Call(ui.state, ptr(title))
	setText.Call(ui.detail, ptr(detail))
}
func statusText(s clientStatus) (string, string) {
	if s.Paired && !s.AutoStart && !s.BridgeRunning && !s.WireGuardRunning {
		return "Đã ngắt kết nối", "Tự khởi động cùng Windows đang tắt. Bấm Kết nối khi bạn muốn dùng VPN."
	}
	if s.Paired && s.Paused {
		return "Đã ngắt kết nối", "Bấm Kết nối để bật VPN20. Đóng hoặc thu nhỏ cửa sổ không ngắt VPN."
	}
	if !s.BridgeRunning {
		return "Dịch vụ chưa chạy", "Hãy cài lại hoặc sửa chữa VPN20 Client bằng quyền Administrator."
	}
	if !s.Paired {
		return "Chưa ghép thiết bị", "Bấm Ghép thiết bị và chọn gói mời Windows còn hạn."
	}
	if title, detail := connectionErrorText(s.ErrorCode); title != "" {
		return title, detail
	}
	if s.Connected && (s.Path == "direct" || s.Path == "relay") {
		path := "Trực tiếp"
		if s.Path == "relay" {
			path = "Qua relay"
		}
		mode := "Internet dùng mạng hiện tại."
		if s.Internet {
			mode = "Internet đi qua Server; IPv6 cần Server cấp địa chỉ."
		}
		routes := strings.Join(s.Routes, ", ")
		if len(routes) > 140 {
			routes = routes[:140] + "…"
		}
		return "Đã kết nối · " + path, mode + " Tuyến VPN: " + routes
	}
	if !s.WireGuardRunning {
		return "Đã ngắt kết nối", "Bấm Kết nối để bật VPN20."
	}
	return "Đang kết nối lại…", "Kiểm tra Internet và máy chủ. VPN20 tự thử lại khi mất mạng."
}

func connectionErrorText(code string) (string, string) {
	switch code {
	case "tailcat_connect":
		return "Không mở được đường Tailcat tới Server", "VPN20 đang thử lại. Nếu Server vẫn hoạt động, tạo mã mời mới và bấm Ghép thiết bị để thay cấu hình cũ."
	case "local_udp_busy":
		return "Cổng UDP nội bộ 51830 không dùng được", "Đóng VPN20 Client khác đang chạy; kiểm tra cổng bị Windows dự trữ hoặc ứng dụng khác chiếm."
	case "profile_invalid":
		return "Cấu hình thiết bị không hợp lệ", "Tạo mã mời mới trên Server rồi bấm Ghép thiết bị. Không cần xóa file cấu hình thủ công."
	case "wireguard_handshake":
		return "Tailcat đã mở, WireGuard chưa bắt tay", "Kiểm tra thiết bị còn bật trên Server. Nếu đã đổi Server hoặc tạo lại thiết bị, ghép lại bằng mã mời mới."
	case "windows_routes":
		return "Chưa áp dụng được cấu hình mạng Windows", "Bấm Kết nối lại bằng quyền Administrator. Nếu vẫn lỗi, sửa chữa bộ cài và kiểm tra phần mềm quản lý mạng trên máy."
	}
	return "", ""
}
