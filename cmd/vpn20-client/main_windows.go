//go:build windows

// vpn20-client is the loopback Tailcat transport service for WireGuard for Windows.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"github.com/lehuunghi/vpn/internal/wg"
	"github.com/lehuunghi/vpn/mobile"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const serviceName = "VPN20Client"

type profile struct {
	Address  string `json:"address"`
	Identity string `json:"identity"`
}

func dataDir() string { return filepath.Join(os.Getenv("ProgramData"), "VPN20Client") }

func restrict(path string) error {
	sd, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)")
	if err != nil {
		return err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil)
}

func crypt(data []byte, decrypt bool) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("empty profile")
	}
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	var err error
	if decrypt {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	} else {
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN|windows.CRYPTPROTECT_LOCAL_MACHINE, &out)
	}
	if err != nil {
		return nil, errors.New("Windows DPAPI could not open/save profile")
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return append([]byte(nil), unsafe.Slice(out.Data, int(out.Size))...), nil
}

func pair(invitePath string) error {
	if _, err := os.Stat(filepath.Join(dataDir(), "device.dpapi")); err == nil {
		return errors.New("device already paired; revoke it and remove its local profile before pairing again")
	}
	b, err := os.ReadFile(invitePath)
	if err != nil {
		return err
	}
	var invite struct {
		Platform string `json:"platform"`
	}
	if json.Unmarshal(b, &invite) != nil || invite.Platform != "windows" {
		return errors.New("a Windows invitation package is required")
	}
	identity := mobile.NewIdentity()
	private, err := wg.GeneratePrivateKey()
	if err != nil {
		return err
	}
	response, err := mobile.Enroll(string(b), private.PublicKey().String(), identity)
	if err != nil {
		return err
	}
	var result struct {
		Address string `json:"address"`
		Config  string `json:"config"`
	}
	if json.Unmarshal([]byte(response), &result) != nil || result.Address == "" || result.Config == "" {
		return errors.New("invalid enrollment response")
	}
	if strings.Contains(result.Config, "0.0.0.0/0") || strings.Contains(result.Config, "::/0") {
		return errors.New("full tunnel is not supported")
	}
	if err = os.MkdirAll(dataDir(), 0700); err != nil {
		return err
	}
	if err = restrict(dataDir()); err != nil {
		return err
	}
	config := strings.Replace(result.Config, "[Interface]\n", "[Interface]\nPrivateKey = "+private.String()+"\n", 1)
	configPath := filepath.Join(dataDir(), "VPN20.conf")
	if err = os.WriteFile(configPath, []byte(config), 0600); err != nil {
		return err
	}
	if err = restrict(configPath); err != nil {
		return err
	}
	saved, _ := json.Marshal(profile{result.Address, identity})
	encrypted, err := crypt(saved, false)
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(dataDir(), "device.dpapi"), encrypted, 0600); err != nil {
		return err
	}
	fmt.Println("Paired. Profile saved under ProgramData\\VPN20Client; run install as Administrator.")
	return nil
}

func readProfile() (profile, error) {
	var p profile
	b, err := os.ReadFile(filepath.Join(dataDir(), "device.dpapi"))
	if err != nil {
		return p, err
	}
	clear, err := crypt(b, true)
	if err != nil {
		return p, err
	}
	err = json.Unmarshal(clear, &p)
	if p.Address == "" || p.Identity == "" {
		return p, errors.New("invalid saved profile")
	}
	return p, err
}

func install() error {
	if _, err := readProfile(); err != nil {
		return errors.New("pair this device before installation")
	}
	wireguard := filepath.Join(os.Getenv("ProgramFiles"), "WireGuard", "wireguard.exe")
	if _, err := os.Stat(wireguard); err != nil {
		return errors.New("install official WireGuard for Windows first")
	}
	installDir := filepath.Join(os.Getenv("ProgramFiles"), "VPN20Client")
	if err := os.MkdirAll(installDir, 0700); err != nil {
		return err
	}
	if err := restrict(installDir); err != nil {
		return err
	}
	source, err := os.Executable()
	if err != nil {
		return err
	}
	target := filepath.Join(installDir, "vpn20-client.exe")
	if !strings.EqualFold(source, target) {
		in, err := os.Open(source)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0700)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, in)
		closeErr := out.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
	}
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.CreateService(serviceName, target, mgr.Config{DisplayName: "VPN20 Client Tailcat", Description: "Protected loopback UDP transport for WireGuard", StartType: mgr.StartAutomatic, DelayedAutoStart: true, Dependencies: []string{"Tcpip"}})
	if err != nil {
		return err
	}
	defer s.Close()
	if err = s.SetRecoveryActions([]mgr.RecoveryAction{{Type: mgr.ServiceRestart, Delay: 5 * time.Second}, {Type: mgr.ServiceRestart, Delay: 15 * time.Second}}, 86400); err != nil {
		return err
	}
	if err = s.Start(); err != nil {
		return err
	}
	if err = exec.Command(wireguard, "/installtunnelservice", filepath.Join(dataDir(), "VPN20.conf")).Run(); err != nil {
		return errors.New("Tailcat service installed; WireGuard tunnel service installation failed")
	}
	fmt.Println("VPN20 Client and WireGuard tunnel services installed with automatic startup.")
	return nil
}

func bridgeLoop(ctx context.Context, p profile) {
	var session *mobile.Session
	failures := 0
	defer func() {
		if session != nil {
			session.Close()
		}
	}()
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		if session == nil || session.IsClosed() {
			if session != nil {
				session.Close()
				session = nil
			}
			session, _ = mobile.Connect(p.Address, p.Identity)
		}
		if session != nil {
			path := session.Path()
			if path == "direct" || path == "relay" {
				failures = 0
			} else {
				failures++
			}
			if failures >= 3 {
				session.Close()
				session = nil
				failures = 0
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second):
		}
	}
}

type clientService struct{}

func (clientService) Execute(_ []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending}
	p, err := readProfile()
	if err != nil {
		return true, 1
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() { defer close(done); bridgeLoop(ctx, p) }()
	status <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	for r := range requests {
		switch r.Cmd {
		case svc.Interrogate:
			status <- r.CurrentStatus
		case svc.Stop, svc.Shutdown:
			status <- svc.Status{State: svc.StopPending, WaitHint: 5000}
			cancel()
			select {
			case <-done:
			case <-time.After(5 * time.Second):
			}
			return false, 0
		}
	}
	return false, 0
}

func main() {
	isService, err := svc.IsWindowsService()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Cannot inspect Windows service context")
		os.Exit(1)
	}
	if isService {
		if svc.Run(serviceName, clientService{}) != nil {
			os.Exit(1)
		}
		return
	}
	if len(os.Args) < 2 {
		fmt.Println("vpn20-client pair <invite.json> | install")
		return
	}
	switch os.Args[1] {
	case "pair":
		if len(os.Args) != 3 {
			err = errors.New("provide invitation JSON file")
		} else {
			err = pair(os.Args[2])
		}
	case "install":
		err = install()
	default:
		err = errors.New("unknown command")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
