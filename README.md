# VPN20 — chỉ kết nối qua Tailcat

VPN20 cung cấp ứng dụng Android và Windows để truy cập mạng VPN/LAN sau NAT
hoặc CGNAT. Không cần tài khoản Tailscale, VPS relay riêng, tên miền hay mở
cổng router. Tailcat là thư viện của dự án Tailscale; VPN20 không yêu cầu cài
ứng dụng Tailscale chính thức.

WireGuard chỉ chạy bên trong VPN20 để mã hóa gói tin. Thiết bị được ghép bằng
mã mời một lần; không có luồng kết nối WireGuard trực tiếp hoặc tải `.conf`.
Tailcat tự chọn đường trực tiếp giữa hai đầu hoặc DERP khi cần.

## Tải và cài 1.6.0

- [Android ARM64 — APK release](https://github.com/lehuunghi/vpn/releases/download/v1.6.0/VPN20-Client-1.6.0-android-arm64.apk)
- [Windows Server x64](https://github.com/lehuunghi/vpn/releases/download/v1.6.0/VPN20-Server-1.6.0-windows-x64-setup.exe)
- [Windows Client x64](https://github.com/lehuunghi/vpn/releases/download/v1.6.0/VPN20-Client-1.6.0-windows-x64-setup.exe)
- [Tất cả gói Linux, mã nguồn, checksum và kết quả kiểm thử](https://github.com/lehuunghi/vpn/releases/tag/v1.6.0)

1. Cài Server trên máy có mạng LAN cần truy cập. Mở `http://127.0.0.1:51821`
   trên máy chủ hoặc dùng IP LAN; tạo tài khoản quản trị.
2. Trong **Cài đặt**, thêm các mạng LAN riêng cần truy cập, ví dụ
   `10.8.0.0/24,192.168.1.0/24`.
3. Vào **Thiết bị → Thêm thiết bị**, nhập tên thiết bị.
4. Android quét QR trong VPN20 Client và cấp quyền VPN. Windows chọn
   **Ghép thiết bị** rồi mở gói mời JSON. Mã dùng một lần trong 10 phút.
5. Các lần sau bấm **Kết nối**. Internet thông thường tiếp tục dùng mạng hiện tại.

Android 1.6.0 đã ghép có thể bổ sung tuyến ngay trong **Mạng LAN → Lưu LAN
và kết nối lại**, không đổi khóa/peer. Dùng **Kiểm tra qua VPN** để kiểm tra
dịch vụ trả dữ liệu. Windows bấm X/Thu nhỏ sẽ ẩn xuống khay và giữ VPN.

Windows 1.6.0 có ô **Dùng Internet qua Server**: tích rồi bấm Kết nối để
đưa Internet qua Server; bỏ tích để giữ Internet trên mạng hiện tại. Ô
**Khởi động cùng Windows và tự kết nối** bật/tắt áp dụng ngay, không ngắt
phiên VPN đang chạy. Có thể bổ sung `192.168.88.0/24` ngay trong Client.
Android có **Thiết lập VPN luôn bật**, bảo vệ socket mạng thật và phục hồi
bắt tay khi đổi đường truyền. Không bảo đảm kết nối khi thiết bị mất mạng
hoặc hệ điều hành buộc dừng app.

Android cần Android 8 trở lên và ARM64. APK 1.6.0 dùng cùng khóa ký release 1.5.1–1.5.4:
nếu đang dùng APK debug cũ, gỡ app cũ, cài APK mới và ghép lại. Windows dùng
Intel/AMD 64 bit; runtime WireGuard đã được đóng gói, không cần cài riêng.
Bộ cài Windows chưa có chứng thư Authenticode của VPN20; driver giữ chữ ký
chính thức. Chỉ tải từ repo này và kiểm tra SHA-256.

## Hướng dẫn

- [Cài Server Windows/Linux/Docker và nâng cấp](docs/installation.md)
- [Windows Server và Client](docs/windows-installers.md)
- [Android, kiến trúc Tailcat và build APK release](docs/tailcat.md)
- [Truy cập LAN, ping và Remote Desktop](docs/lan-access.md)
- [Thêm LAN trên Android và kiểm tra dịch vụ](docs/android-lan-recovery.md)
- [Windows: ghép lại, trạng thái lỗi và khay hệ thống](docs/windows-client-recovery.md)
- [Sửa lỗi LAN chậm và kiểm thử 1.6.0](docs/lan-test-results-1.6.0.md)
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
