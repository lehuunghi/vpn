# VPN20

Truy cập mạng riêng của Server từ Android, Windows, Linux và macOS qua
Tailcat. WireGuard mã hóa bên trong ứng dụng; ghép thiết bị bằng mã mời một
lần. Không cần tài khoản Tailscale hoặc mở port router.

## Tải bản mới nhất

Android **1.8.3** có menu **⋮** cho cập nhật/kết nối nền, khung bo góc 4dp
và khoảng cách gọn hơn; giữ cải thiện tìm đường Tailcat trực tiếp từ 1.8.2.
Các bản Server và
Client trên máy tính dùng **1.8.0**; hai phiên bản tương thích với nhau.

| Hệ điều hành | Client | Server |
|---|---|---|
| Android ARM64 | [APK release 1.8.3 đã ký](https://github.com/lehuunghi/vpn/releases/download/v1.8.3/VPN20-Client-1.8.3-android-arm64.apk) | — |
| Windows x64 | [Bộ cài Client](https://github.com/lehuunghi/vpn/releases/download/v1.8.0/VPN20-Client-1.8.0-windows-x64-setup.exe) | [Bộ cài Server](https://github.com/lehuunghi/vpn/releases/download/v1.8.0/VPN20-Server-1.8.0-windows-x64-setup.exe) |
| Linux amd64 | [Client](https://github.com/lehuunghi/vpn/releases/download/v1.8.0/VPN20-Client-1.8.0-linux-amd64.tar.gz) | [Server](https://github.com/lehuunghi/vpn/releases/download/v1.8.0/VPN20-1.8.0-linux-amd64.tar.gz) |
| Linux ARM64 | [Client](https://github.com/lehuunghi/vpn/releases/download/v1.8.0/VPN20-Client-1.8.0-linux-arm64.tar.gz) | [Server](https://github.com/lehuunghi/vpn/releases/download/v1.8.0/VPN20-1.8.0-linux-arm64.tar.gz) |
| macOS Intel | [Client .pkg](https://github.com/lehuunghi/vpn/releases/download/v1.8.0/VPN20-Client-1.8.0-macos-intel.pkg) | [Server .pkg](https://github.com/lehuunghi/vpn/releases/download/v1.8.0/VPN20-Server-1.8.0-macos-intel.pkg) |
| macOS Apple Silicon | [Client .pkg](https://github.com/lehuunghi/vpn/releases/download/v1.8.0/VPN20-Client-1.8.0-macos-arm64.pkg) | [Server .pkg](https://github.com/lehuunghi/vpn/releases/download/v1.8.0/VPN20-Server-1.8.0-macos-arm64.pkg) |
| Docker trên Linux | — | `ghcr.io/lehuunghi/vpn20:1.8.0` |

[Android 1.8.3 và SHA-256](https://github.com/lehuunghi/vpn/releases/tag/v1.8.3)
· [Server và desktop 1.8.0](https://github.com/lehuunghi/vpn/releases/tag/v1.8.0).

[Chỉ vào LAN qua VPN, Internet dùng mạng hiện tại](docs/split-tunnel.md): bỏ
tích **Dùng Internet qua Server** rồi Kết nối. Từ 1.8.0, Server và Client
đồng bộ tuyến LAN khi kết nối lại mà không cần ghép lại thiết bị.
APK release dùng cùng chứng thư với 1.6.1, cài đè giữ hồ sơ. Setup Windows
chưa ký Authenticode của VPN20; driver giữ chữ ký upstream. Gói macOS chưa
ký Developer ID/notarized. Xem yêu cầu và cách cài trong hướng dẫn bên dưới.

## Bắt đầu

1. Cài **Server** trên máy có mạng cần chia sẻ. Mở `http://127.0.0.1:51821`
   trên máy đó và tạo quản trị viên.
2. Trong **Cài đặt**, lưu mạng VPN và LAN cần truy cập. Với Server
   `192.168.88.66`, mạng LAN `/24`, thêm `192.168.88.0/24`, giữ mạng VPN cũ.
3. **Thiết bị → Thêm thiết bị**: đặt tên, tạo QR/gói mời dùng một lần trong
   10 phút. Mã dùng chung cho mọi hệ điều hành Client.
4. Cài **Client**, chọn **Thêm server**; Android quét QR hoặc mở JSON,
   máy tính mở JSON. Chọn Server rồi **Kết nối**; Android cấp quyền VPN.
5. Mở dịch vụ LAN bằng IP và đúng cổng. Mặc định Internet dùng mạng hiện
   tại. Tích **Dùng Internet qua Server** rồi Kết nối để chuyển Internet.

Client lưu nhiều Server, kết nối một Server tại mỗi thời điểm. **Xóa** hồ
sơ đang dùng sẽ ngắt VPN và không tự kết nối Server khác; xóa hồ sơ khác giữ
phiên hiện tại. Đây là xóa trên thiết bị; thu hồi peer từ xa ở dashboard.
Mọi Client đã bỏ mục **LAN bổ sung**. LAN chỉnh tại Server; sau khi lưu, bấm
Kết nối lại trên Client 1.8.0 để nhận tuyến mới mà không cần mã mời mới.
Tuyến bổ sung đã lưu từ bản cũ được giữ qua nâng cấp.

Windows đóng cửa sổ xuống khay, dịch vụ giữ VPN; có tùy chọn bật/tắt tự khởi
động. Android có thiết lập chạy nền và VPN luôn bật. Linux dùng systemd;
macOS dùng launchd, giao diện Client mở trong trình duyệt cục bộ.

## Hướng dẫn

- **[Cài đặt và sử dụng chi tiết mọi hệ điều hành](docs/multi-platform.md)**
- [Server, Docker và nâng cấp](docs/installation.md)
- [Windows Server/Client, dữ liệu và build](docs/windows-installers.md)
- [Android: nhiều Server, Internet và chạy nền](docs/android-lan-recovery.md)
- [Windows: khay hệ thống, tự khởi động và phục hồi](docs/windows-client-recovery.md)
- [Truy cập LAN và khắc phục lỗi](docs/lan-access.md)
- [Kiến trúc Tailcat, build và ký APK](docs/tailcat.md)
- [Phạm vi kiểm thử 1.8.0](docs/validation-1.8.0.md)
- [Tự động cập nhật Client và quy trình ký phát hành](docs/client-updates.md)
- [Chữ ký APK và ký nhà phát hành Windows](docs/signing.md)
- [Thiết kế giao diện các nền tảng](docs/ui-design.md)

Dữ liệu Server/Client được giữ qua nâng cấp và gỡ cài đặt trên desktop.
Sao lưu trước khi nâng cấp; giữ volume Docker. Không chia sẻ QR, gói mời,
database hoặc khóa riêng. Tailcat tìm đường trực tiếp hoặc dùng DERP khi
cần; tốc độ relay phụ thuộc đường truyền. VPN20 chuyển IP, không chuyển
broadcast khám phá máy LAN. Không bảo đảm kết nối khi mất mạng hoặc hệ
điều hành buộc dừng ứng dụng.

Phần mềm theo [AGPL-3.0](LICENSE). Thông tin bên thứ ba trong [NOTICE](NOTICE).
