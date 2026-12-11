//go:build windows

package main

import (
	"strings"
	"testing"
	"unsafe"
)

func TestStatusRequiresBridgeAndTransport(t *testing.T) {
	for _, tc := range []struct {
		status clientStatus
		want   string
	}{
		{clientStatus{}, "Dịch vụ chưa chạy"},
		{clientStatus{Paired: true, AutoStart: false}, "Đã ngắt kết nối"},
		{clientStatus{Paired: true, AutoStart: true}, "Dịch vụ chưa chạy"},
		{clientStatus{Paired: true, Paused: true}, "Đã ngắt kết nối"},
		{clientStatus{BridgeRunning: true}, "Chưa ghép thiết bị"},
		{clientStatus{BridgeRunning: true, Paired: true}, "Đã ngắt kết nối"},
		{clientStatus{BridgeRunning: true, Paired: true, WireGuardRunning: true}, "Đang kết nối lại"},
		{clientStatus{BridgeRunning: true, Paired: true, WireGuardRunning: true, Connected: true, Path: "direct"}, "Đã kết nối · Trực tiếp"},
		{clientStatus{BridgeRunning: true, Paired: true, WireGuardRunning: true, Connected: true, Path: "relay"}, "Đã kết nối · Qua relay"},
		{clientStatus{BridgeRunning: true, Paired: true, WireGuardRunning: true, Connected: true, Path: "disconnected"}, "Đang kết nối lại"},
	} {
		title, _ := statusText(tc.status)
		if !strings.HasPrefix(title, tc.want) {
			t.Fatalf("status %+v: %s", tc.status, title)
		}
	}
}

func TestTransportFailureDetails(t *testing.T) {
	for _, tc := range []struct{ code, want string }{
		{"tailcat_connect", "Không mở được đường Tailcat"},
		{"local_udp_busy", "Cổng UDP nội bộ"},
		{"wireguard_handshake", "WireGuard chưa bắt tay"},
		{"profile_invalid", "Cấu hình thiết bị"},
	} {
		title, _ := statusText(clientStatus{Paired: true, BridgeRunning: true, WireGuardRunning: true, ErrorCode: tc.code})
		if !strings.Contains(title, tc.want) {
			t.Fatalf("code %s did not show its failure stage", tc.code)
		}
	}
	if title, detail := connectionErrorText("unknown-secret-bearing-address"); title != "" || detail != "" {
		t.Fatal("untrusted code reflected into UI")
	}
}

func TestNativeWindowsABI(t *testing.T) {
	// These structures cross Win32 ABI boundaries in the x64 installer.
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("x64 installer ABI")
	}
	if unsafe.Sizeof(windowClass{}) != 80 || unsafe.Sizeof(message{}) != 48 || unsafe.Sizeof(openFileName{}) != 152 || unsafe.Sizeof(trayIconData{}) != 976 || unsafe.Sizeof(drawItem{}) != 64 {
		t.Fatal("incorrect Windows ABI structure size")
	}
}

func TestUserActionIsQueuedDuringStatusPolling(t *testing.T) {
	ui := &clientUI{busy: true, busyAction: "status"}
	args := []string{"C:\\Invites\\device.json"}
	ui.request("pair", args...)
	args[0] = "changed"
	if ui.pending == nil || ui.pending.action != "pair" || ui.pending.arguments[0] != "C:\\Invites\\device.json" {
		t.Fatal("pair action was lost while status was being refreshed")
	}
	// Timer polls cannot replace the pending user action.
	ui.request("status")
	if ui.pending == nil || ui.pending.action != "pair" {
		t.Fatal("timer replaced user action")
	}
}
