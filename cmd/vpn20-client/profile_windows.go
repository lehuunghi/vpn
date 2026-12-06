//go:build windows

package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

func atomicPrivateFile(path string, contents []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".vpn20-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	// install/pair harden dataDir before any private write. The temporary
	// file inherits that ACL, including after rename; do not replace its
	// DACL while the file is open.
	if _, err = f.Write(contents); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func saveProfile(p profile) error {
	b, err := json.Marshal(p)
	if err != nil {
		return err
	}
	encrypted, err := crypt(b, false)
	if err != nil {
		return err
	}
	return atomicPrivateFile(filepath.Join(dataDir(), "device.dpapi"), encrypted)
}

// The encrypted record is authoritative. Writing the tunnel file first and
// committing this record last permits recovery from a failed write/reboot.
// No service is stopped until remote enrollment has succeeded.
func savePairedDevice(next profile, stop func() error) error {
	previous, oldErr := readProfile()
	if oldErr == nil {
		next.LocalLAN = previous.LocalLAN
		next.Internet = previous.Internet
	}
	if oldErr == nil && previous.Config == "" {
		b, err := os.ReadFile(configPath())
		if err != nil {
			return errors.New("Không đọc được cấu hình cũ; chưa thay đổi thiết bị.")
		}
		previous.Config = string(b)
		if err = saveProfile(previous); err != nil {
			return err
		}
	}
	if err := stop(); err != nil {
		return err
	}
	if err := atomicPrivateFile(configPath(), []byte(next.Config)); err != nil {
		return err
	}
	if err := saveProfile(next); err != nil {
		if oldErr == nil {
			_ = atomicPrivateFile(configPath(), []byte(previous.Config))
		}
		return errors.New("Chưa lưu được cấu hình mới. Cấu hình đã ghép trước đó được giữ; hãy bấm Kết nối để thử lại.")
	}
	writeConnectionState("disconnected")
	return nil
}

func saveConnectionProfile(next profile, active string) error {
	previous, readErr := os.ReadFile(configPath())
	if readErr != nil && !os.IsNotExist(readErr) {
		return errors.New("Không đọc được cấu hình tunnel cũ.")
	}
	if err := atomicPrivateFile(configPath(), []byte(active)); err != nil {
		return errors.New("Không lưu được cấu hình tunnel.")
	}
	if err := saveProfile(next); err != nil {
		if readErr == nil {
			_ = atomicPrivateFile(configPath(), previous)
		}
		return errors.New("Chưa lưu được tùy chọn. Cấu hình đã ghép trước đó được giữ; hãy thử Kết nối lại.")
	}
	return nil
}
