//go:build (linux && !android) || darwin

package clientapp

import (
	"context"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/lehuunghi/vpn/internal/clientnet"
	"github.com/lehuunghi/vpn/internal/clientprofile"
	"github.com/lehuunghi/vpn/internal/clientupdate"
	"github.com/lehuunghi/vpn/internal/wg"
	"github.com/lehuunghi/vpn/mobile"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun"
)

//go:embed ui/*
var assets embed.FS

const address = "127.0.0.1:51831"

type preferences struct {
	Wanted bool `json:"wanted"`
	Auto   bool `json:"auto"`
}
type app struct {
	mu            sync.Mutex
	store         *clientprofile.Store
	collection    clientprofile.Collection
	prefs         preferences
	network       *clientnet.Network
	device        *device.Device
	session       *mobile.Session
	active        string
	path, problem string
	failures      int
	version       string
}
type request struct {
	Action     string `json:"action"`
	ID         string `json:"id"`
	Name       string `json:"name"`
	Invite     string `json:"invite"`
	Internet   *bool  `json:"internet"`
	Auto       *bool  `json:"auto"`
	AutoUpdate *bool  `json:"autoUpdate"`
}

func dataDir() string {
	if runtime.GOOS == "darwin" {
		return "/Library/Application Support/VPN20Client"
	}
	return "/var/lib/vpn20-client"
}
func (a *app) savePrefs() error {
	b, _ := json.Marshal(a.prefs)
	return clientprofile.PrivateWrite(filepath.Join(a.store.Dir, "preferences.json"), b)
}
func (a *app) closeTunnel() error {
	if a.session != nil {
		a.session.Close()
		a.session = nil
	}
	if a.device != nil {
		a.device.Close()
		a.device = nil
	}
	a.active = ""
	a.path = "disconnected"
	return a.network.Close()
}
func (a *app) connect(id string, internet *bool) error {
	p, e := a.collection.Find(id)
	if e != nil {
		return e
	}
	if internet != nil {
		p.Internet = *internet
	}
	c, e := clientprofile.Parse(p)
	if e != nil {
		return e
	}
	if e = a.closeTunnel(); e != nil {
		return e
	}
	if runtime.GOOS == "linux" {
		if _, e := net.InterfaceByName(clientnet.TUNName()); e == nil {
			return errors.New("Giao diện vpn20client đã được chương trình khác sử dụng")
		}
	}
	a.collection.Put(p)
	a.collection.Selected = id
	a.collection.Active = id
	if e = a.store.Save(a.collection); e != nil {
		return e
	}
	if e := mobile.ConfigureBootstrapDNS(clientnet.BootstrapDNS()); e != nil {
		return errors.New("Không theo dõi được mạng vật lý để mở VPN")
	}
	a.session, e = mobile.Connect(p.Address, p.Identity)
	if e != nil {
		return errors.New("Không mở được đường Tailcat. Kiểm tra Internet và quyền thiết bị trên Server.")
	}
	if snapshot, err := a.session.NetworkConfig(); err == nil {
		if updated, err := clientprofile.WithNetworkJSON(p, snapshot); err == nil {
			if config, err := clientprofile.Parse(updated); err == nil {
				p, c = updated, config
				a.collection.Put(p)
				if err := a.store.Save(a.collection); err != nil {
					a.closeTunnel()
					return err
				}
			}
		}
	}
	ok := false
	defer func() {
		if !ok {
			_ = a.closeTunnel()
		}
	}()
	t, e := tun.CreateTUN(clientnet.TUNName(), 1280)
	if e != nil {
		return errors.New("Không tạo được giao diện VPN; kiểm tra quyền quản trị và TUN.")
	}
	iface, e := t.Name()
	if e != nil {
		t.Close()
		return e
	}
	a.device = device.NewDevice(t, wg.NewLoopbackBind(), device.NewLogger(device.LogLevelSilent, ""))
	if e = a.device.IpcSet(c.UAPI); e != nil {
		return errors.New("Không áp dụng được cấu hình WireGuard")
	}
	if e = a.device.Up(); e != nil {
		return e
	}
	if e = a.network.Configure(iface, c); e != nil {
		return e
	}
	a.active = id
	a.path = "connecting"
	a.problem = ""
	a.failures = 0
	a.prefs.Wanted = true
	if e = a.savePrefs(); e != nil {
		return e
	}
	ok = true
	return nil
}
func (a *app) enroll(raw, name string) error {
	if len(raw) > 8192 || len(name) > 192 {
		return errors.New("Gói mời hoặc tên server quá dài")
	}
	k, e := wg.GeneratePrivateKey()
	if e != nil {
		return e
	}
	identity := mobile.NewIdentity()
	if a.active == "" {
		if e := mobile.ConfigureBootstrapDNS(clientnet.BootstrapDNS()); e != nil {
			return errors.New("Không theo dõi được mạng vật lý để ghép Server")
		}
	}
	response, e := mobile.Enroll(raw, k.PublicKey().String(), identity)
	if e != nil {
		return errors.New("Ghép thất bại. Kiểm tra Internet hoặc tạo gói mời mới.")
	}
	var p clientprofile.Profile
	if json.Unmarshal([]byte(response), &p) != nil {
		return errors.New("Phản hồi Server không hợp lệ")
	}
	p.Config = strings.Replace(p.Config, "[Interface]\n", "[Interface]\nPrivateKey = "+k.String()+"\n", 1)
	p.Identity = identity
	p.Name = strings.TrimSpace(name)
	p.ID = clientprofile.NewID()
	if _, e = clientprofile.Parse(p); e != nil {
		return e
	}
	next := a.collection
	next.Servers = append([]clientprofile.Profile(nil), a.collection.Servers...)
	next.Put(p)
	next.Selected = p.ID
	if e = a.store.Save(next); e != nil {
		return e
	}
	a.collection = next
	return nil
}
func (a *app) status() map[string]any {
	servers := []map[string]any{}
	for _, p := range a.collection.Servers {
		servers = append(servers, map[string]any{"id": p.ID, "name": p.Name, "internet": p.Internet})
	}
	connected := false
	if a.device != nil && (a.path == "direct" || a.path == "relay") {
		if text, e := a.device.IpcGet(); e == nil {
			for _, line := range strings.Split(text, "\n") {
				if strings.HasPrefix(line, "last_handshake_time_sec=") {
					v, _ := strconv.ParseInt(strings.TrimPrefix(line, "last_handshake_time_sec="), 10, 64)
					connected = v > 0 && time.Since(time.Unix(v, 0)) < 180*time.Second
				}
			}
		}
	}
	result := map[string]any{"version": a.version, "servers": servers, "selected": a.collection.Selected, "lastConnected": a.collection.LastConnected, "active": a.active, "connected": connected, "path": a.path, "error": a.problem, "auto": a.prefs.Auto}
	if a.store != nil {
		result["update"] = (clientupdate.Manager{Dir: a.store.Dir, Version: a.version}).Status()
	}
	return result
}
func (a *app) action(r request) error {
	if a.store != nil && (clientupdate.Manager{Dir: a.store.Dir, Version: a.version}).Installing() {
		switch r.Action {
		case "pair", "select", "remove", "connect", "autostart":
			return errors.New("Đang cài bản cập nhật. Chờ Client khởi động lại rồi thử lại.")
		}
	}
	switch r.Action {
	case "pair":
		return a.enroll(r.Invite, r.Name)
	case "select":
		next := a.collection
		if e := next.Select(r.ID); e != nil {
			return e
		}
		if e := a.store.Save(next); e != nil {
			return e
		}
		a.collection = next
		return nil
	case "remove":
		if _, e := a.collection.Find(r.ID); e != nil {
			return e
		}
		if a.active == r.ID {
			a.prefs.Wanted = false
			if e := a.savePrefs(); e != nil {
				return e
			}
			if e := a.closeTunnel(); e != nil {
				return e
			}
		}
		next := a.collection
		if e := next.Remove(r.ID); e != nil {
			return e
		}
		if e := a.store.Save(next); e != nil {
			return e
		}
		a.collection = next
		return nil
	case "connect":
		if r.ID == "" {
			r.ID = a.collection.Selected
		}
		e := a.connect(r.ID, r.Internet)
		if e != nil {
			a.problem = "Không kết nối được. Kiểm tra Internet, quyền VPN và cấu hình mạng."
			a.prefs.Wanted = false
			_ = a.savePrefs()
		}
		return e
	case "disconnect":
		a.prefs.Wanted = false
		if e := a.savePrefs(); e != nil {
			return e
		}
		return a.closeTunnel()
	case "autostart":
		if r.Auto == nil {
			return errors.New("missing autostart value")
		}
		a.prefs.Auto = *r.Auto
		return a.savePrefs()
	case "update-check":
		_, err := (clientupdate.Manager{Dir: a.store.Dir, Version: a.version}).Check(context.Background())
		return err
	case "update-now":
		return (clientupdate.Manager{Dir: a.store.Dir, Version: a.version}).Start(false)
	case "auto-update":
		if r.AutoUpdate == nil {
			return errors.New("missing update preference")
		}
		return (clientupdate.Manager{Dir: a.store.Dir, Version: a.version}).SetAutomatic(*r.AutoUpdate)
	case "check":
		if a.active == "" {
			if e := mobile.ConfigureBootstrapDNS(clientnet.BootstrapDNS()); e != nil {
				return errors.New("Không mở được mạng vật lý")
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, e := net.DefaultResolver.LookupHost(ctx, "tailcat.dev"); e != nil {
			return errors.New("Không phân giải được DNS Tailcat qua mạng vật lý")
		}
		transport := http.DefaultTransport.(*http.Transport).Clone()
		transport.DisableKeepAlives = true
		defer transport.CloseIdleConnections()
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://tailcat.dev/derpmap.json", nil)
		response, e := (&http.Client{Transport: transport}).Do(req)
		if e != nil {
			var op *net.OpError
			if errors.As(e, &op) {
				var errno syscall.Errno
				errors.As(e, &errno)
				return fmt.Errorf("Không mở được HTTPS Tailcat qua mạng vật lý (%s/%s, errno=%d)", op.Op, op.Net, errno)
			}
			return errors.New("Không truy cập được DNS/HTTPS của Tailcat qua mạng vật lý")
		}
		defer response.Body.Close()
		if response.StatusCode != 200 {
			return fmt.Errorf("Tailcat HTTPS trả mã %d; kiểm tra Internet mạng hiện tại", response.StatusCode)
		}
		_, e = io.Copy(io.Discard, io.LimitReader(response.Body, 1<<20))
		return e
	default:
		return errors.New("unknown action")
	}
}
func (a *app) maintain() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.active == "" && a.prefs.Wanted && a.collection.LastConnected != "" {
		if e := a.connect(a.collection.LastConnected, nil); e != nil {
			a.path = "reconnecting"
		}
		return
	}
	if a.active == "" || !a.prefs.Wanted {
		return
	}
	p, e := a.collection.Find(a.active)
	if e != nil {
		return
	}
	if a.session == nil || a.session.IsClosed() {
		if a.session != nil {
			a.session.Close()
		}
		a.session, e = mobile.Connect(p.Address, p.Identity)
		if e != nil {
			a.path = "reconnecting"
			return
		}
	}
	a.path = a.session.Path()
	if a.path != "direct" && a.path != "relay" {
		a.failures++
		if a.failures >= 3 {
			a.session.Close()
			a.session = nil
			a.failures = 0
		}
	} else {
		a.failures = 0
	}
	if a.status()["connected"] == true && a.collection.LastConnected != a.active {
		a.collection.LastConnected = a.active
		_ = a.store.Save(a.collection)
	}
}
func sameOrigin(r *http.Request) bool {
	return r.Host == address && (r.Header.Get("Origin") == "" || r.Header.Get("Origin") == "http://"+address)
}
func (a *app) handler(token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self' blob:; media-src 'self' blob:; frame-ancestors 'none'; base-uri 'none'")
		if !sameOrigin(r) {
			http.Error(w, "Forbidden", 403)
			return
		}
		if r.URL.Path == "/api" {
			supplied := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			if len(supplied) != len(token) || subtle.ConstantTimeCompare([]byte(supplied), []byte(token)) != 1 {
				http.Error(w, "Unauthorized", 401)
				return
			}
			if r.Method != "GET" && r.Method != "POST" {
				http.Error(w, "Method not allowed", 405)
				return
			}
			a.mu.Lock()
			defer a.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			if r.Method == "POST" {
				var req request
				d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16000))
				d.DisallowUnknownFields()
				if d.Decode(&req) != nil {
					http.Error(w, "Invalid request", 400)
					return
				}
				if e := a.action(req); e != nil {
					w.WriteHeader(400)
					_ = json.NewEncoder(w).Encode(map[string]string{"error": e.Error()})
					return
				}
			}
			_ = json.NewEncoder(w).Encode(a.status())
			return
		}
		if r.Method != "GET" {
			http.Error(w, "Method not allowed", 405)
			return
		}
		file := map[string]string{"/": "ui/index.html", "/app.js": "ui/app.js", "/app.css": "ui/app.css"}[r.URL.Path]
		if file == "" {
			http.NotFound(w, r)
			return
		}
		data, e := assets.ReadFile(file)
		if e != nil {
			http.NotFound(w, r)
			return
		}
		if strings.HasSuffix(file, ".js") {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		} else if strings.HasSuffix(file, ".css") {
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		} else {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		}
		_, _ = w.Write(data)
	})
}
func serve(version string) error {
	s, e := clientprofile.Open(dataDir())
	if e != nil {
		return e
	}
	defer s.Close()
	c, e := s.Load()
	if e != nil {
		return e
	}
	a := &app{store: s, collection: c, network: &clientnet.Network{Dir: s.Dir}, version: version, path: "disconnected", prefs: preferences{Auto: true}}
	if e = a.network.Recover(); e != nil {
		return e
	}
	defer func() { a.mu.Lock(); defer a.mu.Unlock(); _ = a.closeTunnel() }()
	if b, e := os.ReadFile(filepath.Join(s.Dir, "preferences.json")); e == nil {
		if json.Unmarshal(b, &a.prefs) != nil {
			return errors.New("invalid preferences")
		}
	}
	a.prefs.Wanted = a.prefs.Auto && c.LastConnected != ""
	token, e := persistentAPIToken(s.Dir)
	if e != nil {
		return e
	}
	listener, e := net.Listen("tcp", address)
	if e != nil {
		return errors.New("local VPN20 Client port 51831 is already in use")
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go (clientupdate.Manager{Dir: s.Dir, Version: version}).Run(ctx)
	server := &http.Server{Handler: a.handler(token), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 90 * time.Second, IdleTimeout: 30 * time.Second}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	a.mu.Lock()
	if a.prefs.Auto && a.prefs.Wanted && c.LastConnected != "" {
		if e = a.connect(c.LastConnected, nil); e != nil {
			a.problem = "Chưa khôi phục được VPN. Bấm Kết nối để thử lại."
		}
	}
	ticker := time.NewTicker(5 * time.Second)
	a.mu.Unlock()
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = server.Shutdown(shutdown)
			return nil
		case e := <-done:
			if e == http.ErrServerClosed {
				return nil
			}
			return e
		case <-ticker.C:
			a.maintain()
		}
	}
}
func call(r *request) error {
	token, e := os.ReadFile(filepath.Join(dataDir(), "api.token"))
	if e != nil {
		return errors.New("Chạy dịch vụ VPN20 Client trước và mở bằng quyền quản trị")
	}
	method := "GET"
	var body io.Reader
	if r != nil {
		method = "POST"
		b, _ := json.Marshal(r)
		body = strings.NewReader(string(b))
	}
	req, _ := http.NewRequest(method, "http://"+address+"/api", body)
	req.Header.Set("Authorization", "Bearer "+string(token))
	req.Header.Set("Content-Type", "application/json")
	response, e := (&http.Client{Timeout: 80 * time.Second, Transport: &http.Transport{Proxy: nil}}).Do(req)
	if e != nil {
		return errors.New("VPN20 Client daemon is not running")
	}
	defer response.Body.Close()
	data, e := io.ReadAll(io.LimitReader(response.Body, 65536))
	if e != nil {
		return e
	}
	if response.StatusCode != 200 {
		return errors.New(strings.TrimSpace(string(data)))
	}
	_, e = os.Stdout.Write(append(data, '\n'))
	return e
}
func uiURL() (string, error) {
	token, e := os.ReadFile(filepath.Join(dataDir(), "api.token"))
	if e != nil {
		return "", errors.New("VPN20 Client daemon is not running")
	}
	return "http://" + address + "/#" + string(token), nil
}
func openUI() error {
	url, e := uiURL()
	if e != nil {
		return e
	}
	if runtime.GOOS == "darwin" {
		user, e := exec.Command("stat", "-f", "%Su", "/dev/console").Output()
		if e != nil {
			return e
		}
		name := strings.TrimSpace(string(user))
		if name == "root" || name == "loginwindow" {
			return errors.New("Log in to the macOS desktop before opening VPN20 Client")
		}
		uid, e := exec.Command("id", "-u", name).Output()
		if e != nil {
			return e
		}
		return exec.Command("launchctl", "asuser", strings.TrimSpace(string(uid)), "sudo", "-u", name, "open", url).Run()
	}
	if user := os.Getenv("SUDO_USER"); user != "" && user != "root" {
		return exec.Command("runuser", "-u", user, "--", "xdg-open", url).Run()
	}
	if uid := os.Getenv("PKEXEC_UID"); uid != "" {
		if _, e := strconv.Atoi(uid); e == nil {
			return exec.Command("sudo", "-u", "#"+uid, "xdg-open", url).Run()
		}
	}
	return exec.Command("xdg-open", url).Run()
}
func Main(args []string, version string) error {
	if len(args) == 0 || args[0] == "help" {
		fmt.Println("VPN20 Client: serve | ui | status | pair <invite.json> [name] | select <id> | remove <id> | connect [id] [--internet=true|false] | disconnect | autostart true|false | check | version")
		return nil
	}
	if args[0] == "version" {
		fmt.Println(version)
		return nil
	}
	if os.Geteuid() != 0 {
		return errors.New("Dùng sudo/pkexec để quản lý VPN20 Client")
	}
	switch args[0] {
	case "client-update-worker":
		if len(args) != 2 {
			return errors.New("invalid update worker")
		}
		return (clientupdate.Manager{Dir: dataDir(), Version: version}).Worker(args[1])
	case "update-check", "update-now":
		return call(&request{Action: args[0]})
	case "auto-update":
		if len(args) != 2 {
			return errors.New("auto-update true|false")
		}
		value, err := strconv.ParseBool(args[1])
		if err != nil {
			return err
		}
		return call(&request{Action: "auto-update", AutoUpdate: &value})
	case "serve":
		return serve(version)
	case "ui":
		return openUI()
	case "ui-url":
		url, e := uiURL()
		if e != nil {
			return e
		}
		fmt.Println(url)
		return nil
	case "status":
		return call(nil)
	case "check":
		return call(&request{Action: "check"})
	case "disconnect":
		return call(&request{Action: "disconnect"})
	case "remove":
		if len(args) != 2 {
			return errors.New("remove <server-id>")
		}
		return call(&request{Action: "remove", ID: args[1]})
	case "pair":
		if len(args) < 2 || len(args) > 3 {
			return errors.New("pair <invite.json> [name]")
		}
		f, e := os.Open(args[1])
		if e != nil {
			return e
		}
		defer f.Close()
		b, e := io.ReadAll(io.LimitReader(f, 8193))
		if e != nil || len(b) > 8192 {
			return errors.New("invalid invitation package")
		}
		name := ""
		if len(args) == 3 {
			name = args[2]
		}
		return call(&request{Action: "pair", Invite: string(b), Name: name})
	case "select":
		if len(args) != 2 {
			return errors.New("select <id>")
		}
		return call(&request{Action: "select", ID: args[1]})
	case "connect":
		r := request{Action: "connect"}
		for _, s := range args[1:] {
			if strings.HasPrefix(s, "--internet=") {
				v, e := strconv.ParseBool(strings.TrimPrefix(s, "--internet="))
				if e != nil {
					return e
				}
				r.Internet = &v
			} else if r.ID == "" {
				r.ID = s
			} else {
				return errors.New("connect [id] [--internet=true|false]")
			}
		}
		return call(&r)
	case "autostart":
		if len(args) != 2 {
			return errors.New("autostart true|false")
		}
		v, e := strconv.ParseBool(args[1])
		if e != nil {
			return e
		}
		return call(&request{Action: "autostart", Auto: &v})
	}
	return errors.New("unknown command")
}
