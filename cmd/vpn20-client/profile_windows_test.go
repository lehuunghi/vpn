//go:build windows

package main

import (
	"encoding/json"
	"fmt"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRePairPreservesOldProfileOnFailure(t *testing.T) {
	oldDir := clientDataDirectory
	dir := t.TempDir()
	clientDataDirectory = func() string { return dir }
	defer func() { clientDataDirectory = oldDir }()
	old := profile{Address: "old-server", Identity: "old-identity"}
	clear, _ := json.Marshal(old)
	encrypted, err := crypt(clear, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "device.dpapi"), encrypted, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath(), []byte("old-config"), 0600); err != nil {
		t.Fatal(err)
	}
	invite := filepath.Join(dir, "expired.json")
	os.WriteFile(invite, []byte(`{"version":1,"platform":"client","expiresAt":"2020-01-01T00:00:00Z"}`), 0600)
	if err := pair(invite); err == nil || strings.Contains(err.Error(), "already paired") {
		t.Fatal("expected invitation validation, not paired-device refusal")
	}
	got, err := readProfile()
	if err != nil || got.Identity != old.Identity {
		t.Fatal("failed enrollment replaced old identity")
	}
	// Force failure only at the final DPAPI rename, after tunnel staging.
	var lock windows.Handle
	err = savePairedDevice(profile{Address: "new-server", Identity: "new-identity", Config: "new-config"}, func() error {
		path, _ := windows.UTF16PtrFromString(filepath.Join(dir, "device.dpapi"))
		var e error
		lock, e = windows.CreateFile(path, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
		return e
	})
	if lock != windows.InvalidHandle && lock != 0 {
		windows.CloseHandle(lock)
	}
	if err == nil {
		t.Fatal("locked profile replacement succeeded")
	}
	got, err = readProfile()
	if err != nil || got.Identity != old.Identity || got.Config != "old-config" {
		t.Fatal("lost authoritative legacy profile")
	}
	b, err := os.ReadFile(configPath())
	if err != nil || string(b) != "old-config" {
		t.Fatal("tunnel rollback failed")
	}
	if err := savePairedDevice(profile{Address: "new-server", Identity: "new-identity", Config: "new-config"}, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	got, err = readProfile()
	if err != nil || got.Identity != "new-identity" || got.Config != "new-config" {
		t.Fatal("replacement was not committed")
	}
}

func TestTransportErrorsNeverPersistRawAddresses(t *testing.T) {
	for _, tc := range []struct{ message, code string }{
		{"cổng UDP 51830 đang được sử dụng", "local_udp_busy"},
		{"danh tính thiết bị không hợp lệ", "profile_invalid"},
		{"dial secret-address-containing-psk: timeout", "tailcat_connect"},
	} {
		if got := transportErrorCode(fmt.Errorf("%s", tc.message)); got != tc.code {
			t.Fatalf("got %s", got)
		}
	}
}
