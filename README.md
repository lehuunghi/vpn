# VPN20 — chỉ kết nối qua Tailcat

VPN20 cung cấp ứng dụng Android và Windows để truy cập mạng VPN/LAN sau NAT
hoặc CGNAT. Không cần tài khoản Tailscale, VPS relay riêng, tên miền hay mở
cổng router. Tailcat là thư viện của dự án Tailscale; VPN20 không yêu cầu cài
ứng dụng Tailscale chính thức.

WireGuard chỉ chạy bên trong VPN20 để mã hóa gói tin. Thiết bị được ghép bằng
mã mời một lần; không có luồng kết nối WireGuard trực tiếp hoặc tải `.conf`.
Tailcat tự chọn đường trực tiếp giữa hai đầu hoặc DERP khi cần.

## Tải và cài 1.6.1

- [Android ARM64 — APK release](https://github.com/lehuunghi/vpn/releases/download/v1.6.1/VPN20-Client-1.6.1-android-arm64.apk)
- [Windows Server x64](https://github.com/lehuunghi/vpn/releases/download/v1.6.1/VPN20-Server-1.6.1-windows-x64-setup.exe)
- [Windows Client x64](https://github.com/lehuunghi/vpn/releases/download/v1.6.1/VPN20-Client-1.6.1-windows-x64-setup.exe)
- [Tất cả gói Linux, mã nguồn, checksum và kết quả kiểm thử](https://github.com/lehuunghi/vpn/releases/tag/v1.6.1)

1. Cài Server trên máy có mạng LAN cần truy cập. Mở `http://127.0.0.1:51821`
   trên máy chủ hoặc dùng IP LAN; tạo tài khoản quản trị.
2. Trong **Cài đặt**, thêm các mạng LAN riêng cần truy cập, ví dụ
   `10.8.0.0/24,192.168.1.0/24`.
3. Vào **Thiết bị → Thêm thiết bị**, nhập tên thiết bị.
4. Trong Client, chọn **Thêm server**. Android đặt tên rồi quét QR hoặc mở
   gói mời JSON; Windows mở gói mời JSON. Mã dùng một lần trong 10 phút.
5. Chọn Server vừa thêm, cấp quyền VPN trên Android rồi bấm **Kết nối**.
   Mặc định Internet dùng mạng hiện tại. Trên
   Android hoặc Windows, tích **Dùng Internet qua Server** rồi Kết nối để
   đưa Internet qua Server; bỏ tích rồi Kết nối để trở lại chỉ VPN/LAN.

Client lưu nhiều Server, kết nối một Server tại mỗi thời điểm. Thêm/chọn
Server giữ phiên hiện tại; bấm Kết nối mới chuyển phiên. Nâng cấp chuyển cấu
hình cũ thành **Server hiện có**, giữ khóa, tuyến LAN và tùy chọn Internet.
Android nhận LAN từ cấu hình Server khi ghép; màn hình LAN/chẩn đoán cũ đã
được bỏ. Windows bấm X/Thu nhỏ sẽ ẩn xuống khay và giữ VPN.

Windows 1.6.1 có ô **Dùng Internet qua Server**: tích rồi bấm Kết nối để
đưa Internet qua Server; bỏ tích để giữ Internet trên mạng hiện tại. Ô
**Khởi động cùng Windows và tự kết nối** bật/tắt áp dụng ngay, không ngắt
phiên VPN đang chạy. Có thể bổ sung `192.168.88.0/24` ngay trong Client.
Android có **Thiết lập VPN luôn bật**, bảo vệ socket mạng thật và phục hồi
bắt tay khi đổi đường truyền. Không bảo đảm kết nối khi thiết bị mất mạng
hoặc hệ điều hành buộc dừng app.

Server 1.6.1 sửa lỗi kẹt sau nhiều lần đổi mạng: phiên UDP mới của cùng
thiết bị thay phiên cũ ngay. Cập nhật Server cùng APK để có bản sửa này.

Android cần Android 8 trở lên và ARM64. APK 1.6.1 (versionCode 8) dùng cùng
khóa ký với release 1.5.1–1.6.0 và 1.6.1-preview.1, có thể cài đè giữ cấu hình:
nếu đang dùng APK debug cũ, gỡ app cũ, cài APK mới và ghép lại. Windows dùng
Intel/AMD 64 bit; runtime WireGuard đã được đóng gói, không cần cài riêng.
Bộ cài Windows chưa có chứng thư Authenticode của VPN20; driver giữ chữ ký
chính thức. Chỉ tải từ repo này và kiểm tra SHA-256.

## Hướng dẫn

- [Cài Server Windows/Linux/Docker và nâng cấp](docs/installation.md)
- [Windows Server và Client](docs/windows-installers.md)
- [Android, kiến trúc Tailcat và build APK release](docs/tailcat.md)
- [Truy cập LAN, ping và Remote Desktop](docs/lan-access.md)
- [Android: nhiều Server, LAN và Internet](docs/android-lan-recovery.md)
- [Windows: ghép lại, trạng thái lỗi và khay hệ thống](docs/windows-client-recovery.md)
- [Kiểm thử LAN, đổi mạng và Internet 1.6.1](docs/lan-test-results-1.6.1.md)
- [MTU và hiệu năng](docs/performance.md)
- [Kết quả kiểm thử và giới hạn thực tế](docs/tailcat-test-results.md)

## Docker

```sh
docker compose up -d --build
```

Compose mặc định chỉ publish dashboard trên loopback `127.0.0.1:51821`.
Đặt `VPN20_ADMIN_BIND` thành IP LAN của máy chủ nếu cần quản trị trong LAN.
Không publish UDP WireGuard, không forward cổng dashboard ra Internet.
Giữ volume `vpn20-data` qua nâng cấp; máy chủ cần DNS/HTTPS đi ra tới DERP.

## Dữ liệu và nâng cấp

Server giữ database, tài khoản, khóa, IP và peer cũ. Windows dùng
`%ProgramData%\VPN20`, Linux dùng `/var/lib/vpn20`, Docker dùng `/data`.
Thiết bị cũ cần ghép lại bằng mã mời Tailcat; không xóa peer cũ trước khi
kiểm tra thiết bị mới truy cập LAN được. Các địa chỉ Tailcat chứa bí mật:
không đưa QR, gói mời, database hoặc khóa ký vào log/Git.

Phần mềm theo [AGPL-3.0](LICENSE). Thông tin bên thứ ba trong [NOTICE](NOTICE).
