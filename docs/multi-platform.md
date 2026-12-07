# VPN20 1.7.0-preview.1 — nhiều server và các nền tảng desktop

Đây là bản preview để kiểm thử, chưa thay thế release 1.6.1. Windows, Android,
Linux Client và macOS Client lưu nhiều server, mỗi lần kết nối một server.
Thêm server bằng gói mời chung `platform: client`; Android quét QR, Linux/macOS
có thể quét QR qua trình duyệt hỗ trợ BarcodeDetector hoặc nhập JSON. Windows
nhập gói mời JSON. Mã mời dùng một lần trong 10 phút.

## Cách dùng nhiều server

1. Trên từng Server, thêm thiết bị và tạo một gói mời riêng.
2. Client chọn **Thêm server**. Mỗi hồ sơ có khóa, danh tính, tuyến LAN, DNS và
   tùy chọn Internet riêng. Ghép server mới không thay khóa của server cũ.
3. Chọn server, đặt **Dùng Internet qua Server** nếu cần, rồi **Kết nối**.
   Chọn tên không tự ngắt phiên đang chạy; chỉ chuyển khi bấm Kết nối.
4. Khi chuyển, phiên cũ và cấu hình mạng của nó được đóng trước khi mở phiên mới.
   Nếu thất bại, danh sách server vẫn được giữ. Không tự chuyển sang server khác.
5. Tự khôi phục dùng server đã kết nối thành công gần nhất. **Ngắt kết nối**
   dừng việc tự kết nối lại phiên đó cho tới lần Kết nối tiếp theo.

Android không còn khối chỉnh tuyến LAN hoặc kiểm tra qua VPN. Các tuyến LAN
cũ vẫn được giữ trong hồ sơ. Quản trị LAN trên Server; để nhận cấu hình tuyến
mới ở bản này, tạo gói mời và ghép hồ sơ mới. Chưa có giao thức đồng bộ tuyến
động từ Server cho hồ sơ đã ghép. Phần kết nối nền được thu gọn và mở bằng
**Kết nối nền · Thiết lập**.

Android tự chuyển hồ sơ cũ sang danh sách; Windows cũng chuyển `device.dpapi`
và cấu hình tunnel sang hồ sơ đầu tiên. Không tạo lại khóa. Bản mã cũ được lưu
để phục hồi (`profile-v1-backup` / `device-v1-backup.dpapi`). Dữ liệu mới dùng
schema v2; sao lưu trước nâng cấp và không hạ cấp tùy tiện về bản chỉ hiểu v1.

## Linux Client

Gói: `VPN20-Client-1.7.0-preview.1-linux-amd64.tar.gz` hoặc `linux-arm64`.
Cần Linux/systemd, quyền root, TUN (`/dev/net/tun`), `iproute2`. Giao diện
dùng trình duyệt mặc định trên máy và dịch vụ nền root. Không cần cài ứng dụng
Tailscale hay WireGuard riêng. Để dùng Internet qua Server, cần systemd-resolved
đang hoạt động và lệnh `resolvectl`; dùng chỉ VPN/LAN không đổi DNS hệ thống.
Menu ứng dụng cần `pkexec`, `xdg-open` và trình duyệt. Máy không có desktop
dùng CLI.

```sh
mkdir vpn20-client && tar -xzf VPN20-Client-1.7.0-preview.1-linux-amd64.tar.gz -C vpn20-client
cd vpn20-client
chmod +x vpn20-client install.sh
sudo bash ./install.sh
sudo vpn20-client ui
```

Dịch vụ `vpn20-client.service`. Dữ liệu mã hóa ở `/var/lib/vpn20-client`;
chỉ root có quyền đọc thư mục và khóa mã hóa. API chỉ bind `127.0.0.1:51831`,
đòi token riêng, kiểm tra Host/Origin, không gửi khóa tới giao diện. Không
reverse proxy/public cổng quản lý Client. Token vào trình duyệt bằng URL
fragment và được bỏ khỏi thanh địa chỉ ngay sau khi mở.

```sh
sudo vpn20-client pair /path/invite.json 'Văn phòng'
sudo vpn20-client status
sudo vpn20-client select <id>
sudo vpn20-client connect <id> --internet=true
sudo vpn20-client disconnect
sudo vpn20-client autostart true
journalctl -u vpn20-client
```

VPN20 dành riêng tên interface `vpn20client`, bảng định tuyến 51832 và ưu tiên
policy rule 18010–18012. Nếu chúng đã có chủ khác, cấu hình sẽ báo lỗi. Không
sửa default route vật lý. Journal riêng lưu các thay đổi tuyến/DNS để khôi phục
sau khi tiến trình chết. Nếu không phục hồi DNS được, dịch vụ báo lỗi, giữ
journal và thử lại khi khởi động thay vì bỏ qua lỗi.

## macOS Client và Server

Gói `darwin-arm64` cho Apple Silicon; `darwin-amd64` cho Intel. Giải nén trong
thư mục riêng cho từng vai trò. Các binary và launcher build trên Windows có
thể cần cấp executable bit trước cài:

```sh
chmod +x vpn20-client install.sh 'VPN20 Client.app/Contents/MacOS/VPN20'
sudo bash ./install.sh client
# Mở /Applications/VPN20 Client.app
```

Server:

```sh
chmod +x vpn20 install.sh 'VPN20 Server.app/Contents/MacOS/VPN20'
sudo bash ./install.sh server
# Mở /Applications/VPN20 Server.app hoặc http://127.0.0.1:51821
```

Client dùng `utun` và WireGuard userspace trong daemon root, giao diện quản lý
qua trình duyệt. Bản này không dùng Network Extension/App Store. Server dùng
router userspace có `utun` để Mac truy cập peer, TCP/UDP qua socket host để đi
LAN/Internet; không thay quy tắc PF/NAT hoặc IP forwarding toàn hệ thống.
Ứng dụng có quyền mạng giống tiến trình chạy trên máy chủ.

Dịch vụ launchd: `com.tn20.vpn20.client` / `com.tn20.vpn20.server`.
Dữ liệu ở `/Library/Application Support/VPN20Client` và
`/Library/Application Support/VPN20`. Dashboard mặc định chỉ localhost.
Log ở `/Library/Logs/VPN20Client.log` / `VPN20Server.log`.

Internet mode trên macOS lưu và tạm đặt DNS của các network service, khôi phục
khi ngắt hoặc khởi động lại daemon. Không sửa DNS thủ công trong lúc VPN đang
hoạt động. Bộ cài nâng cấp giữ dữ liệu và binary `.previous` để phục hồi.
Cập nhật Server macOS trong dashboard được tắt; cài lại gói mới để nâng cấp.

Gói macOS này chưa ký Developer ID/notarize. Không công bố nó như bản đã qua
Gatekeeper hoặc đã kiểm thử trên máy Mac nếu chưa có kết quả thử tương ứng.

## Linux Server và Docker Server

Linux Server đã có bộ cài systemd. Gói preview mới cũng kèm `install.sh` và
`vpn20.service`; sau giải nén cấp quyền chạy cho `vpn20`, rồi dùng:

```sh
sudo bash ./install.sh --archive /absolute/path/VPN20-Server-1.7.0-preview.1-linux-amd64.tar.gz
```

Cần `nftables`, `wireguard-tools`, `python3` và WireGuard kernel (hoặc
`wireguard-go`). Giữ `/var/lib/vpn20` qua nâng cấp.

Docker dùng Dockerfile và Compose hiện có, ưu tiên Docker Engine trên Linux:

```sh
docker compose up -d --build
```

Giữ volume `vpn20-data`, cấp `NET_ADMIN`, không publish cổng UDP WireGuard.
Docker Desktop trên Windows/macOS chạy qua VM và cần kiểm thử riêng truy cập
LAN, ICMP và Internet. Không coi nó là thay thế Server native đã kiểm thử.

## Build và xác nhận

`packaging/unix-build.ps1` cross-build Client/Server cho Linux/macOS amd64/arm64.
Windows dùng `packaging/windows/build-setups.ps1 -Version 1.7.0-preview.1`.
Android dùng `packaging/android/build.ps1` với cùng khóa ký release cũ.
CI `multi-platform.yml` chạy kiểm thử riêng trên Windows, Linux và macOS.
Cross-build thành công chỉ xác nhận biên dịch, không xác nhận VPN/LAN/DNS hoặc
bộ cài đã chạy trên hệ điều hành đích. Xem báo cáo kiểm thử kèm gói giao.
