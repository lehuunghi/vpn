# VPN20 1.8.0 — cài đặt và sử dụng

VPN20 dùng Tailcat để kết nối, WireGuard mã hóa bên trong ứng dụng. Không cần
mở port router, tên miền, tài khoản hoặc ứng dụng Tailscale. Cài **Server**
trên máy có mạng cần chia sẻ; cài **Client** trên thiết bị truy cập từ xa.

## Chọn đúng tệp

Tải từ [bản phát hành 1.8.0](https://github.com/lehuunghi/vpn/releases/tag/v1.8.0)
và đối chiếu SHA256SUMS.txt.

| Thiết bị | Tệp |
|---|---|
| Android ARM64, Android 8 trở lên | VPN20-Client-1.8.0-android-arm64.apk |
| Windows Intel/AMD x64 | VPN20-Server hoặc VPN20-Client-1.8.0-windows-x64-setup.exe |
| Linux Intel/AMD x64 | Server: VPN20-1.8.0-linux-amd64.tar.gz; Client: VPN20-Client-1.8.0-linux-amd64.tar.gz |
| Linux ARM64 | Các gói tương ứng đuôi linux-arm64.tar.gz |
| Mac Intel | VPN20-Server hoặc VPN20-Client-1.8.0-macos-intel.pkg |
| Mac Apple Silicon | Các gói tương ứng đuôi macos-arm64.pkg |
| Docker Engine trên Linux | ghcr.io/lehuunghi/vpn20:1.8.0 |

APK dùng cùng chứng thư release với 1.6.1; versionCode 10 cho phép cài đè cả
preview có versionCode 9. Setup Windows chưa ký Authenticode của VPN20; driver
WireGuard có chữ ký upstream. Nếu chưa có Developer ID/notarization, bộ cài
Mac được ghi là chưa ký: sau khi xác minh nguồn/checksum, dùng tùy chọn mở
trong Privacy & Security của macOS nếu Gatekeeper hỏi. Trạng thái và hệ điều
hành thực sự đã kiểm thử nằm trong báo cáo kèm release.

## 1. Thiết lập Server và mạng LAN

1. Cài Server theo hệ điều hành ở bên dưới. Mở dashboard trên chính máy đó:
   http://127.0.0.1:51821 rồi tạo tài khoản quản trị.
2. Từ chính Server, thử dịch vụ LAN bằng IP. Ví dụ Server 192.168.88.66 phải
   truy cập được dịch vụ trên 192.168.88.77 trước khi thử từ Client.
3. Vào **Cài đặt → Mạng VPN và LAN (AllowedIPs)**. Giữ mạng VPN hiện tại,
   thêm LAN đúng subnet. Ví dụ mask 255.255.255.0:

   ```text
   10.8.0.0/24,192.168.88.0/24
   ```

4. Lưu rồi vào **Thiết bị → Thêm thiết bị**, đặt tên và tạo mã mời. Mã dùng
   một lần, có hạn 10 phút. Android quét QR; máy tính mở gói mời JSON.
5. Client chọn Server đã thêm và bấm **Kết nối**. Mở đúng IP/cổng dịch vụ:
   ví dụ http://192.168.88.77:8080, SMB bằng app hỗ trợ SMB, RDP bằng app RDP.

LAN chỉ chỉnh tại Server. Client không còn ô, nút hoặc lệnh LAN bổ sung.
Các tuyến đã lưu ở bản cũ được giữ để nâng cấp không làm mất kết nối. Hồ sơ
đã ghép cập nhật tuyến khi bấm **Kết nối** nếu cả hai đầu từ 1.8.0 trở lên.
Sau khi sửa LAN trên Server, lưu rồi bấm Kết nối lại trên Client; giữ nguyên
khóa, IP VPN và peer. Với Server cũ, tạo mã mời mới để nhận tuyến mới.

Đường VPN vận chuyển IP, không chuyển broadcast tìm máy. Có thể dùng TCP/UDP
đến các cổng dịch vụ Server truy cập được; không cần khai báo từng cổng trong
Client. Firewall và quyền đăng nhập trên máy đích vẫn áp dụng. Nếu hai đầu
trùng subnet, đổi một mạng hoặc dùng một mạng di động khác để thử.

## 2. Android

1. Cài đè APK release để giữ hồ sơ. Không gỡ bản release cũ trước khi nâng cấp.
   Bản TEST/debug có package/chữ ký khác cần ghép riêng.
2. **+ Thêm server** → đặt tên → **Quét QR** hoặc **Gói mời**. Cho phép camera
   khi quét và cấp quyền VPN khi Android hỏi.
3. Chọn Server rồi **Kết nối**. Mỗi Server có khóa và lựa chọn Internet riêng.
4. Muốn giữ nền: mở **Kết nối nền · Thiết lập → Cho phép chạy nền**, cho phép
   thông báo, đặt Pin thành **Không hạn chế**. Bật tự khởi động của hãng nếu có.
5. Có thể mở **Thiết lập VPN luôn bật** và bật VPN20 trong cài đặt Android.
   Khi dùng split tunnel, giữ **Chặn kết nối không qua VPN** tắt.

Đóng giao diện không chủ động ngắt VPN. **Ngắt kết nối** dùng để tắt. Khi VPN
luôn bật đang hoạt động, Android yêu cầu tắt tùy chọn đó trước khi ngắt hoặc
xóa Server đang dùng. Mất sóng, Buộc dừng hoặc chính sách pin của hãng vẫn
có thể dừng VPN; không thể bảo đảm kết nối 100% trong các tình huống đó.

## 3. Windows

**Server:** chạy bộ cài Server bằng quyền Administrator. Dashboard dùng
localhost/IP LAN; giữ TCP 51821 trong LAN, không forward ra Internet.

**Client:** chạy bộ cài Client, mở shortcut **VPN20 Client**, đồng ý UAC.
Chọn **Thêm server**, mở JSON, nhập tên Server rồi xác nhận. Để trống tên sẽ
đặt tự động; Hủy giữ mã mời chưa sử dụng. Chọn Server rồi Kết nối. Runtime WireGuard đã
được đóng gói, không cần cài ứng dụng WireGuard riêng.

Bấm X/Thu nhỏ đưa Client xuống khay và giữ VPN. Từ biểu tượng khay mở lại cửa
sổ hoặc ngắt. Ô **Khởi động cùng Windows và tự kết nối** bật/tắt áp dụng ngay;
tắt không làm ngắt phiên đang chạy. Dịch vụ nền tự khôi phục Server đã kết
nối thành công gần nhất. Tunnel được dịch vụ khởi tạo khi cần.

PowerShell Administrator, thay SERVER_ID bằng id lấy từ status:

```powershell
& "$env:ProgramFiles\VPN20Client\vpn20-client.exe" status
& "$env:ProgramFiles\VPN20Client\vpn20-client.exe" connect --internet=true
& "$env:ProgramFiles\VPN20Client\vpn20-client.exe" connect --internet=false
& "$env:ProgramFiles\VPN20Client\vpn20-client.exe" autostart false
& "$env:ProgramFiles\VPN20Client\vpn20-client.exe" remove SERVER_ID
```

## 4. Linux Client

Cần systemd, root/sudo, /dev/net/tun, iproute2. Internet qua Server cần
systemd-resolved đang chạy và resolvectl. Menu desktop cần pkexec, xdg-open
và trình duyệt; máy không có desktop dùng CLI.

Ví dụ Ubuntu/Debian có systemd:

```sh
sudo apt update
sudo apt install iproute2 systemd-resolved pkexec xdg-utils
sudo systemctl enable --now systemd-resolved
```

Nếu bản phân phối dùng tên gói polkit khác, cài gói cung cấp lệnh pkexec.
Tham khảo [gói pkexec của Debian](https://packages.debian.org/trixie/pkexec).
Máy không dùng systemd nên dùng Client trên hệ điều hành khác; bộ cài này
không thay trình quản lý dịch vụ của hệ thống.

```sh
mkdir vpn20-client
# ARM64 thay amd64 bằng arm64
tar -xzf VPN20-Client-1.8.0-linux-amd64.tar.gz -C vpn20-client
cd vpn20-client
sudo bash install.sh
```

Mở VPN20 Client từ menu ứng dụng, xác nhận quyền quản trị rồi dùng giao diện
trong trình duyệt. Gói mời JSON hoạt động trên mọi trình duyệt; quét camera
cần trình duyệt hỗ trợ BarcodeDetector và quyền camera.

```sh
sudo vpn20-client pair /path/invite.json 'Văn phòng'
sudo vpn20-client status
sudo vpn20-client select SERVER_ID
sudo vpn20-client connect SERVER_ID --internet=true
sudo vpn20-client disconnect
sudo vpn20-client autostart false
sudo vpn20-client remove SERVER_ID
sudo vpn20-client check
journalctl -u vpn20-client
```

CLI và GUI dùng cùng dịch vụ. Tắt auto chỉ tắt tự kết nối VPN; dịch vụ vẫn
chạy để mở giao diện. Muốn dừng cả dịch vụ: sudo systemctl disable --now
vpn20-client. Bật lại bằng sudo systemctl enable --now vpn20-client.
Gỡ bằng sudo bash uninstall.sh trong gói đã giải nén; dữ liệu được giữ.

## 5. Linux Server

Cần systemd, nftables, wireguard-tools, python3 và WireGuard kernel; nếu
kernel không hỗ trợ cần wireguard-go. Bộ cài và service nằm trong gói Server:

```sh
sudo apt update
sudo apt install nftables wireguard-tools python3 curl ca-certificates
```

```sh
mkdir vpn20-server
tar -xzf VPN20-1.8.0-linux-amd64.tar.gz -C vpn20-server
cd vpn20-server
sudo bash install.sh --archive /absolute/path/VPN20-1.8.0-linux-amd64.tar.gz
sudo systemctl status vpn20
```

Cấu hình dịch vụ tại /etc/vpn20/vpn20.env. Dashboard localhost/IP LAN cổng
51821. Giữ /var/lib/vpn20 qua nâng cấp. Tên gói Server không có chữ Server
được giữ để trình cập nhật Linux cũ tương thích.

## 6. macOS Client và Server

Mở đúng .pkg cho Intel hoặc Apple Silicon, xác nhận quyền Administrator.
Cài Server trên máy chia sẻ LAN, Client trên máy truy cập từ xa. Sau cài:

- Server: mở **/Applications/VPN20 Server.app** để vào dashboard localhost.
- Client: mở **/Applications/VPN20 Client.app**, cho phép quản trị rồi thêm
  Server bằng JSON/QR và Kết nối. Đóng trình duyệt vẫn giữ VPN trong daemon.
- CLI Client giống Linux, dùng /usr/local/bin/vpn20-client và sudo.

Client dùng WireGuard userspace/utun trong daemon root. Server dùng router
userspace và utun để ứng dụng trên Mac giao tiếp với peer. Không cần ứng dụng
Tailscale, WireGuard hoặc Network Extension riêng.

```sh
sudo launchctl print system/com.tn20.vpn20.client
sudo launchctl print system/com.tn20.vpn20.server
sudo /usr/local/bin/vpn20-client status
sudo /usr/local/bin/vpn20-client check
```

Cài .pkg mới lên bản cũ để nâng cấp, giữ dữ liệu. Script cài giữ bản binary
trước đó để phục hồi nếu kiểm tra khởi động thất bại. Server macOS cập nhật
bằng .pkg; không cập nhật binary trong dashboard. Gỡ một vai trò:

```sh
sudo bash /usr/local/share/doc/vpn20-client/uninstall.sh client
sudo bash /usr/local/share/doc/vpn20-server/uninstall.sh server
```

Gỡ giữ dữ liệu. DNS được phục hồi khi ngắt VPN hoặc daemon khởi động lại sau
lỗi. Tránh sửa DNS thủ công trong lúc dùng Internet qua Server.

## 7. Docker Server

Ưu tiên Docker Engine trên Linux. Trong checkout:

```sh
docker compose pull
docker compose up -d
```

Hoặc dùng image ghcr.io/lehuunghi/vpn20:1.8.0 theo Compose của repo. Giữ volume
vpn20-data (/data), cấp NET_ADMIN. Dashboard chỉ publish trên 127.0.0.1:51821
mặc định; đặt VPN20_ADMIN_BIND thành IP LAN nếu cần quản trị từ máy khác.
Không publish UDP WireGuard. Docker Desktop trên Windows/macOS chạy qua VM;
truy cập LAN phụ thuộc mạng của VM, nên ưu tiên Server native trên hai OS đó.

## 8. Internet, nhiều Server và xóa hồ sơ

Mặc định chỉ VPN/LAN qua Server; Internet/IP công khai vẫn dùng mạng hiện tại.
Tích **Dùng Internet qua Server** rồi **Kết nối** để đổi. Bỏ tích rồi Kết nối
để trở lại split. Không cần quét QR mới chỉ để đổi chế độ. Nếu Server chưa
cấp IPv6, Internet dùng IPv4, không đưa IPv6 Internet ra mạng Client. Ngắt
VPN trả Internet về mạng hiện tại; đây không phải kill-switch.

Mỗi hồ sơ có khóa/cấu hình riêng. Thêm/chọn Server giữ phiên hiện tại; bấm
Kết nối mới chuyển. Chọn **Xóa** cạnh hồ sơ và xác nhận để quên hồ sơ đó.
Xóa hồ sơ không hoạt động giữ phiên hiện tại. Xóa Server đang dùng sẽ ngắt
VPN và không tự chuyển sang Server khác, kể cả sau khi dịch vụ khởi động lại.
Muốn dùng Server còn lại, chọn rồi Kết nối. Mã mời cũ đã dùng không dùng lại
được; muốn thêm lại phải tạo mã mới. Xóa trong Client không xóa máy chủ hoặc
peer từ xa; thu hồi quyền trên dashboard bằng Thiết bị → tắt/xóa peer.

## 9. Dữ liệu, sao lưu và xử lý lỗi

| Vai trò | Thư mục dữ liệu |
|---|---|
| Windows Server / Client | %ProgramData%\VPN20 / %ProgramData%\VPN20Client |
| Linux Server / Client | /var/lib/vpn20 / /var/lib/vpn20-client |
| macOS Server / Client | /Library/Application Support/VPN20 / VPN20Client |
| Docker Server | /data trong volume vpn20-data |

Dừng dịch vụ trước khi sao lưu cả thư mục rồi khởi động lại. Giữ bản sao
bí mật; khóa riêng, QR, JSON mời, database, api.token và vault.key không đưa
lên issue/log công khai. Profile Android giữ trong Keystore của thiết bị,
không có tệp xuất khóa để chuyển sang điện thoại khác; ghép thiết bị mới.

- Không ghép được: kiểm tra Internet hai đầu, đồng hồ, hạn mã và mã đã dùng;
  tạo mã mời mới. Không cần công khai dashboard.
- Đã kết nối nhưng LAN không trả dữ liệu: thử từ Server tới đúng IP/cổng,
  xem LAN đã lưu trước lúc tạo mã mời và kiểm tra firewall/tài khoản máy đích.
- LAN dùng được nhưng IP vẫn 4G/5G: tích Internet rồi bấm Kết nối; Server
  cũng cần có Internet. Chỉ tích ô chưa áp dụng thay đổi.
- Linux/macOS không lên: xem journal/launchd và /Library/Logs/VPN20Client.log
  hoặc VPN20Server.log. Kiểm tra quyền root, TUN, DNS và subnet trùng nhau.
- Giao diện trình duyệt báo hết quyền: mở lại từ shortcut để lấy phiên quản
  trị mới; không chia sẻ URL có fragment/token. API Client chỉ localhost.

## 10. Build từ mã nguồn

Go theo go.mod, Node 26; Android thêm JDK 21, SDK 35 và NDK 27.2.12479018.
Build Windows bằng packaging/windows/build-setups.ps1, Linux Client bằng
packaging/linux-client/build.sh, Linux Server bằng packaging/linux/build.sh,
macOS bằng packaging/macos/build.sh trên Mac. Build APK bằng
packaging/android/build.ps1 hoặc build.sh.

Khóa ký APK đặt qua VPN20_KEYSTORE, VPN20_STORE_PASSWORD, VPN20_KEY_ALIAS,
VPN20_KEY_PASSWORD; thiếu khóa chỉ tạo debug để thử. macOS có biến tùy chọn
VPN20_MACOS_APPLICATION_IDENTITY và VPN20_MACOS_INSTALLER_IDENTITY khi có
chứng thư. Windows dùng cấu hình ký trong hướng dẫn build. Không commit khóa.
CI multi-platform chạy native, bộ cài và truyền dữ liệu trên máy riêng.
