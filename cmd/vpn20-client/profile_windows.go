//go:build windows

package main

import (
	"encoding/json"
	"errors"
	"github.com/lehuunghi/vpn/internal/clientprofile"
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
	unlock, err := lockProfiles()
	if err != nil {
		return err
	}
	defer unlock()
	c, err := readCollection()
	if os.IsNotExist(err) {
		c = clientprofile.Empty()
	} else if err != nil {
		return err
	}
	if p.ID == "" {
		p.ID = c.Selected
	}
	c.Put(p)
	return writeCollection(c)
}
func writeCollection(c clientprofile.Collection) error {
	unlock, err := lockProfiles()
	if err != nil {
		return err
	}
	defer unlock()
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	encrypted, err := crypt(b, false)
	if err != nil {
		return err
	}
	return atomicPrivateFile(filepath.Join(dataDir(), "device.dpapi"), encrypted)
}

func readCollection() (clientprofile.Collection, error) {
	unlock, err := lockProfiles()
	if err != nil {
		return clientprofile.Collection{}, err
	}
	defer unlock()
	b, err := os.ReadFile(filepath.Join(dataDir(), "device.dpapi"))
	if err != nil {
		return clientprofile.Collection{}, err
	}
	clear, err := crypt(b, true)
	if err != nil {
		return clientprofile.Collection{}, err
	}
	c, err := clientprofile.Decode(clear)
	if err != nil {
		return c, err
	}
	var header struct {
		Version int `json:"version"`
	}
	_ = json.Unmarshal(clear, &header)
	if header.Version != 2 {
		if len(c.Servers) > 0 && c.Servers[0].Config == "" {
			if old, e := os.ReadFile(configPath()); e == nil {
				c.Servers[0].Config = string(old)
			}
		}
		backup := filepath.Join(dataDir(), "device-v1-backup.dpapi")
		if f, e := os.OpenFile(backup, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600); e == nil {
			_, e = f.Write(b)
			closeErr := f.Close()
			if e != nil {
				return c, e
			}
			if closeErr != nil {
				return c, closeErr
			}
		} else if !os.IsExist(e) {
			return c, e
		}
		if err = writeCollection(c); err != nil {
			return c, err
		}
	}
	return c, nil
}
func addPairedDevice(p profile) error {
	unlock, err := lockProfiles()
	if err != nil {
		return err
	}
	defer unlock()
	c, err := readCollection()
	if os.IsNotExist(err) {
		c = clientprofile.Empty()
	} else if err != nil {
		return err
	}
	p.ID = clientprofile.NewID()
	p = c.Put(p)
	c.Selected = p.ID
	// Enrollment never stops the active session or rewrites its tunnel file.
	return writeCollection(c)
}
func selectServer(id string) error {
	unlock, err := lockProfiles()
	if err != nil {
		return err
	}
	defer unlock()
	c, err := readCollection()
	if err != nil {
		return err
	}
	if err = c.Select(id); err != nil {
		return err
	}
	return writeCollection(c)
}
func readActiveProfile() (profile, error) {
	c, err := readCollection()
	if err != nil {
		return profile{}, err
	}
	id := c.Active
	if id == "" {
		return profile{}, os.ErrNotExist
	}
	return c.Find(id)
}
func readResumeProfile() (profile, error) {
	c, err := readCollection()
	if err != nil {
		return profile{}, err
	}
	id := c.LastConnected
	if id == "" {
		return profile{}, os.ErrNotExist
	}
	return c.Find(id)
}

func removeServer(id string, stop func() error) error {
	c, err := readCollection()
	if err != nil {
		return err
	}
	if _, err := c.Find(id); err != nil {
		return err
	}
	active := c.Active == id
	if active {
		if err := stop(); err != nil {
			return err
		}
	}
	unlock, err := lockProfiles()
	if err != nil {
		return err
	}
	defer unlock()
	c, err = readCollection()
	if err != nil {
		return err
	}
	if err = c.Remove(id); err != nil {
		return err
	}
	if err = writeCollection(c); err != nil {
		return err
	}
	if active {
		if err := os.Remove(configPath()); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	if err := os.Remove(filepath.Join(dataDir(), "device-v1-backup.dpapi")); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
func markConnected(expectedID string) {
	unlock, err := lockProfiles()
	if err != nil {
		return
	}
	defer unlock()
	c, err := readCollection()
	if err == nil && c.Active == expectedID && expectedID != "" && c.LastConnected != expectedID {
		c.LastConnected = c.Active
		_ = writeCollection(c)
	}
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
	unlock, err := lockProfiles()
	if err != nil {
		return err
	}
	defer unlock()
	previous, readErr := os.ReadFile(configPath())
	if readErr != nil && !os.IsNotExist(readErr) {
		return errors.New("Không đọc được cấu hình tunnel cũ.")
	}
	if err := atomicPrivateFile(configPath(), []byte(active)); err != nil {
		return errors.New("Không lưu được cấu hình tunnel.")
	}
	c, err := readCollection()
	if err != nil {
		return err
	}
	c.Put(next)
	c.Active = next.ID
	if err := writeCollection(c); err != nil {
		if readErr == nil {
			_ = atomicPrivateFile(configPath(), previous)
		}
		return errors.New("Chưa lưu được tùy chọn. Cấu hình đã ghép trước đó được giữ; hãy thử Kết nối lại.")
	}
	return nil
}
