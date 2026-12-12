//go:build (linux && !android) || darwin

package clientupdate

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"golang.org/x/sys/unix"
	"html"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func validateInstalledSource(exe string) error {
	expected, firstErr := os.Stat("/usr/local/bin/vpn20-client")
	actual, secondErr := os.Stat(exe)
	if firstErr != nil || secondErr != nil || !os.SameFile(expected, actual) {
		return errors.New("Chỉ tự cập nhật VPN20 Client được cài bằng gói chính thức.")
	}
	path := "/etc/systemd/system/vpn20-client.service"
	if runtime.GOOS == "darwin" {
		path = "/Library/LaunchDaemons/com.tn20.vpn20.client.plist"
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), "/usr/local/bin/vpn20-client") {
		return errors.New("Dịch vụ VPN20 Client không còn được cài.")
	}
	return nil
}
func tryUpdateLock(root string) (func(), bool, error) {
	f, err := os.OpenFile(filepath.Join(root, "worker.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, false, err
	}
	err = unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
	if err != nil {
		f.Close()
		if errors.Is(err, unix.EAGAIN) || errors.Is(err, unix.EWOULDBLOCK) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return func() { unix.Flock(int(f.Fd()), unix.LOCK_UN); f.Close() }, true, nil
}

func secureDirectory(path string) error { return os.Chmod(path, 0700) }
func launch(helper, id, log string) error {
	if runtime.GOOS == "linux" {
		return exec.Command("systemd-run", "--unit=vpn20-client-update-"+id, "--collect", "--property=Type=exec", "--property=StandardOutput=append:"+log, "--property=StandardError=append:"+log, helper, "client-update-worker", id).Run()
	}
	label := "com.tn20.vpn20.client.update." + id
	plist := `<?xml version="1.0" encoding="UTF-8"?><!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd"><plist version="1.0"><dict><key>Label</key><string>` + label + `</string><key>ProgramArguments</key><array><string>` + html.EscapeString(helper) + `</string><string>client-update-worker</string><string>` + id + `</string></array><key>RunAtLoad</key><true/><key>StandardOutPath</key><string>` + html.EscapeString(log) + `</string><key>StandardErrorPath</key><string>` + html.EscapeString(log) + `</string></dict></plist>`
	path := filepath.Join("/Library/LaunchDaemons", label+".plist")
	if err := privateWrite(path, []byte(plist)); err != nil {
		return err
	}
	if err := exec.Command("launchctl", "bootstrap", "system", path).Run(); err != nil {
		_ = os.Remove(path)
		return err
	}
	return nil
}
func finishWorker(id, _ string, _ bool) {
	if runtime.GOOS == "darwin" {
		label := "com.tn20.vpn20.client.update." + id
		_ = os.Remove(filepath.Join("/Library/LaunchDaemons", label+".plist"))
		_ = exec.Command("launchctl", "bootout", "system/"+label).Run()
	}
}
func stopInstalled(ctx context.Context, _ string) error {
	if runtime.GOOS == "linux" {
		return exec.CommandContext(ctx, "systemctl", "stop", "vpn20-client.service").Run()
	}
	// A Client that is already unloaded needs no further stop.
	if exec.CommandContext(ctx, "launchctl", "print", "system/com.tn20.vpn20.client").Run() != nil {
		return nil
	}
	return exec.CommandContext(ctx, "launchctl", "bootout", "system/com.tn20.vpn20.client").Run()
}
func startInstalled(ctx context.Context, _ string) error {
	if runtime.GOOS == "linux" {
		return exec.CommandContext(ctx, "systemctl", "start", "vpn20-client.service").Run()
	}
	return exec.CommandContext(ctx, "launchctl", "bootstrap", "system", "/Library/LaunchDaemons/com.tn20.vpn20.client.plist").Run()
}
func install(ctx context.Context, payload, dir, _ string) error {
	if runtime.GOOS == "darwin" {
		return exec.CommandContext(ctx, "/usr/sbin/installer", "-pkg", payload, "-target", "/").Run()
	}
	extracted, err := os.MkdirTemp(dir, "package-*")
	if err != nil {
		return err
	}
	if err = extractPackage(payload, extracted); err != nil {
		return err
	}
	return exec.CommandContext(ctx, "/bin/bash", filepath.Join(extracted, "install.sh")).Run()
}
func extractPackage(source, dest string) error {
	f, err := os.Open(source)
	if err != nil {
		return err
	}
	defer f.Close()
	reader, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer reader.Close()
	archive := tar.NewReader(io.LimitReader(reader, 512<<20))
	files := 0
	total := int64(0)
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		name := filepath.Clean(filepath.FromSlash(header.Name))
		path := filepath.Join(dest, name)
		rel, err := filepath.Rel(dest, path)
		if err != nil || filepath.IsAbs(name) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return errors.New("unsafe Client archive path")
		}
		if header.Typeflag == tar.TypeDir {
			if err = os.MkdirAll(path, 0700); err != nil {
				return err
			}
			continue
		}
		if header.Typeflag != tar.TypeReg || header.Size < 0 || header.Size > 256<<20 {
			return errors.New("unsafe Client archive entry")
		}
		files++
		total += header.Size
		if files > 10000 || total > 512<<20 {
			return errors.New("Client archive limit exceeded")
		}
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		mode := os.FileMode(0600)
		if header.Mode&0100 != 0 {
			mode = 0700
		}
		file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err != nil {
			return err
		}
		_, err = io.CopyN(file, archive, header.Size)
		closeErr := file.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}
func healthy(ctx context.Context, version, exe string) bool {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	b, err := exec.CommandContext(ctx, exe, "status").Output()
	var state struct {
		Version string `json:"version"`
	}
	return err == nil && json.Unmarshal(b, &state) == nil && state.Version == version
}
