//go:build windows

// vpn20-client is the loopback Tailcat transport service for WireGuard for Windows.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"github.com/lehuunghi/vpn/internal/clientprofile"
	"github.com/lehuunghi/vpn/internal/clientupdate"
	"github.com/lehuunghi/vpn/internal/wg"
	"github.com/lehuunghi/vpn/mobile"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
)

const serviceName = "VPN20Client"

type profile = clientprofile.Profile

var clientDataDirectory = func() string { return filepath.Join(os.Getenv("ProgramData"), "VPN20Client") }

func dataDir() string { return clientDataDirectory() }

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

func pair(invitePath string) error { return pairNamed(invitePath, "") }
func pairNamed(invitePath, name string) error {
	b, err := os.ReadFile(invitePath)
	if err != nil {
		return err
	}
	if len(b) > 8192 {
		return errors.New("a VPN20 invitation package is required")
	}
	var invite struct {
		Platform string `json:"platform"`
	}
	if json.Unmarshal(b, &invite) != nil || (invite.Platform != "client" && invite.Platform != "windows") {
		return errors.New("a VPN20 invitation package is required")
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
		DNS     string `json:"dns"`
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
	if err = addPairedDevice(profile{Name: name, Address: result.Address, Identity: identity, Config: config, DNS: result.DNS}); err != nil {
		return err
	}
	fmt.Println("Đã ghép thiết bị. Bấm Kết nối để bật VPN.")
	return nil
}

func readProfile() (profile, error) {
	c, err := readCollection()
	if err != nil {
		return profile{}, err
	}
	return c.Find(c.Selected)
}

func bridgeLoop(ctx context.Context, p profile) {
	var session *mobile.Session
	failures := 0
	attempts, lastError := 0, ""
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
			writeTransportState("connecting", lastError, attempts, "")
			var err error
			session, err = mobile.Connect(p.Address, p.Identity)
			if err != nil {
				attempts++
				lastError = transportErrorCode(err)
				writeTransportState("connecting", lastError, attempts, "")
			}
		}
		if session != nil {
			path := session.Path()
			if path == "direct" || path == "relay" {
				lastError = ""
				attempts = 0
				if ctx.Err() == nil && recentTunnelHandshake() {
					markConnected(p.ID)
				}
			}
			reportedError := lastError
			if err := preferTunnelDNS(p.Internet); err != nil {
				reportedError = "windows_routes"
			}
			writeTransportState(path, reportedError, attempts, session.Stats())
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

func (clientService) Execute(arguments []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go (clientupdate.Manager{Dir: dataDir(), Version: version}).Run(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		// SCM boot/recovery has only the service name. Installer starts use
		// "wait" so an upgrade can preserve an intentionally paused session.
		boot := len(arguments) == 1 && startupEnabled()
		bootAttempts := 0
		if boot {
			if _, e := readResumeProfile(); e == nil {
				_ = os.Remove(filepath.Join(dataDir(), "paused"))
			}
		}
		for {
			_, paused := os.Stat(filepath.Join(dataDir(), "paused"))
			p, err := readActiveProfile()
			if boot {
				p, err = readResumeProfile()
			}
			if err == nil && os.IsNotExist(paused) {
				if boot {
					if err = prepareBootTunnel(p); err != nil {
						bootAttempts++
						writeTransportState("connecting", "windows_routes", bootAttempts, "")
						select {
						case <-ctx.Done():
							return
						case <-time.After(2 * time.Second):
						}
						continue
					}
				}
				bridgeLoop(ctx, p)
				return
			}
			code := ""
			if !os.IsNotExist(err) && err != nil {
				code = "profile_invalid"
			}
			writeTransportState("disconnected", code, 0, "")
			select {
			case <-ctx.Done():
				return
			case <-time.After(2 * time.Second):
			}
		}
	}()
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
	if len(os.Args) > 1 && (clientupdate.Manager{Dir: dataDir(), Version: version}).Installing() {
		switch os.Args[1] {
		case "pair", "select", "remove", "connect", "autostart":
			fmt.Fprintln(os.Stderr, "Đang cài bản cập nhật. Chờ Client khởi động lại rồi thử lại.")
			os.Exit(1)
		}
	}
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
		fmt.Println("VPN20 Client: pair <invite.json> | install | connect | disconnect | status | stop-services | uninstall-services | version")
		return
	}
	if os.Args[1] != "status" && os.Args[1] != "version" && !windows.GetCurrentProcessToken().IsElevated() {
		fmt.Fprintln(os.Stderr, "Cần quyền Administrator. Hãy mở VPN20 Client từ Start Menu.")
		os.Exit(1)
	}
	switch os.Args[1] {
	case "pair":
		if len(os.Args) != 3 && len(os.Args) != 4 {
			err = errors.New("provide invitation JSON file")
		} else {
			name := ""
			if len(os.Args) == 4 {
				name = os.Args[3]
			}
			err = pairNamed(os.Args[2], name)
		}
	case "select":
		if len(os.Args) != 3 {
			err = errors.New("select <server-id>")
		} else {
			err = selectServer(os.Args[2])
		}
	case "remove":
		if len(os.Args) != 3 {
			err = errors.New("remove <server-id>")
		} else {
			err = removeServer(os.Args[2], disconnect)
		}
	case "install":
		err = install()
	case "connect":
		err = connectArguments(os.Args[2:])
	case "disconnect":
		err = disconnect()
	case "status":
		err = printStatus()
	case "update-check":
		_, err = (clientupdate.Manager{Dir: dataDir(), Version: version}).Check(context.Background())
		if err == nil {
			err = printStatus()
		}
	case "update-now":
		err = (clientupdate.Manager{Dir: dataDir(), Version: version}).Start(false)
	case "update-auto":
		manager := clientupdate.Manager{Dir: dataDir(), Version: version}
		if manager.Enabled() {
			var state clientupdate.State
			state, err = manager.Check(context.Background())
			if err == nil && state.Latest != "" && state.Latest != state.BlockedVersion && !state.Busy {
				err = manager.Start(true)
			}
		}
	case "update-finish-ui":
		err = restoreUpdatedUI()
	case "auto-update":
		if len(os.Args) != 3 {
			err = errors.New("auto-update true|false")
		} else if value, e := strconv.ParseBool(os.Args[2]); e != nil {
			err = e
		} else {
			err = (clientupdate.Manager{Dir: dataDir(), Version: version}).SetAutomatic(value)
		}
	case "client-update-worker":
		if len(os.Args) != 3 {
			err = errors.New("invalid update worker")
		} else {
			err = (clientupdate.Manager{Dir: dataDir(), Version: version}).Worker(os.Args[2])
		}
	case "stop-services":
		if len(os.Args) == 4 && os.Args[2] == "--program-dir" && filepath.IsAbs(os.Args[3]) {
			err = manageServicesAt(false, filepath.Clean(os.Args[3]))
		} else {
			err = manageServices(false)
		}
	case "uninstall-services":
		err = removeStartupTask()
		if err == nil {
			err = manageServices(true)
		}
	case "autostart":
		var enabled bool
		if len(os.Args) != 3 {
			err = errors.New("Dùng autostart true|false")
		} else {
			enabled, err = strconv.ParseBool(os.Args[2])
			if err == nil {
				err = configureStartup(enabled)
			}
		}
	case "version":
		fmt.Println(version)
	default:
		err = errors.New("unknown command")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
