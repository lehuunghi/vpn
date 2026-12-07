# Android 1.6.1-preview.1: LAN và kết nối lại

Ngày 07/12/2026 (Asia/Bangkok). Người dùng xác nhận Windows Client 1.6.0
đã dùng tốt; Android 1.6.0 có tuyến `192.168.88.0/24` nhưng không mở được
LAN và vẫn rớt kết nối. Người dùng sau đó xác nhận APK thử nghiệm chạy tốt
và yêu cầu thêm tùy chọn Internet qua Server trong bản hoàn chỉnh 1.6.1.

## Thay đổi đã kiểm tra trong mã

- Phiên Tailcat được thay phải nhận bắt tay WireGuard mới trước khi báo
  kết nối; bắt tay cũ của phiên trước không đủ.
- Ba disco ping thất bại không đóng phiên đang nhận datagram VPN. Chỉ
  tái tạo theo nhánh này khi cũng mất dữ liệu nhận đủ 45 giây.
- Theo dõi thay đổi mạng, IP/DNS mạng nền và cập nhật socket bind.
- Đếm gói IP tại TUN, không tính bắt tay/keepalive như dữ liệu LAN. IPC
  WireGuard chỉ lấy danh sách trường số cho phép, không trả IPC thô.
- `NativeTun.Write` ghim hiện trả byte dù interface ghi packet; wrapper
  không dùng giá trị đó làm giới hạn slice. Kiểm thử bao gồm kiểu trả byte.
- Chẩn đoán có phiên bản/model Android, tuyến, pin, trạng thái dịch vụ,
  tunnel và số đếm gói; không có khóa, mã mời, địa chỉ Tailcat hay hardware ID.

## Kiểm tra cục bộ

Go: số đếm bỏ qua I/O lỗi và kiểm tra whitelist không xuất khóa đã qua;
vet fixture relay đã qua. Android: 4 unit test (LAN và sức khỏe phiên),
biên dịch instrumentation và app UID riêng đã qua.

APK ARM64 release versionCode 7, versionName `1.6.1-preview.1`; ZIP/ELF
16 KB và một Go runtime đã qua. Chứng thư ký release không đổi:
`26dd96cb60127a32b71eefda7795bc53178cc670d830557f9a646979afff9744`.
SHA-256: `a3e88a0b315f7980395fa19b3fd53de2d05c6ecc77aa9b1a4ab25761176a4310`.

Nguồn APK: `f3ccbc77c1cad0f321ea57da6f2be9fc9d1beeb2`. CI dùng
`c9ec8dabc99c6a9dcfbf5e21274258321afc74d0`, chỉ sửa trigger và harness CI sau
commit APK. Các commit sau chỉ bổ sung báo cáo/hướng dẫn.

## Runtime CI

[Lượt chạy](https://github.com/lehuunghi/vpn/actions/runs/47716573005).

| Cấu hình | Kết quả |
| --- | --- |
| API 35 / 4 KB / kernel | Qua |
| API 35 / 16 KB / kernel | Qua ở `40cffe9`; lượt c9ec8da lỗi system_server khi cài app thử, trước bài LAN |
| API 36 / 4 KB / kernel | Qua |
| API 37.0 / 4 KB / kernel | Qua |
| API 37.2 / 16 KB / kernel | Qua |
| API 35 / 4 KB / router dùng trên Windows, ép DERP | LAN và chuyển sang cellular qua; quay về Wi-Fi không bắt tay lại trong 90 giây |

[Lượt mã Android trước](https://github.com/lehuunghi/vpn/actions/runs/47715726961)
API 35/4 KB đã qua bài đầu cuối 217,301 giây, gồm app UID khác, số đếm TUN,
Doze và kết nối lại. Server đếm rx 106.192 byte và tx 101.968 byte. Bài
relay ở lượt này dừng trước khi thử LAN do sudo bỏ `GITHUB_ACTIONS`; harness
đã sửa ở `c9ec8da`. Không coi lỗi harness là kết quả LAN của ứng dụng.

App thử có package/UID khác, gọi socket thông thường, không dùng API VPN
hoặc bind vào Network. Phải nhận body HTTP thật và tăng số đếm TUN hai
chiều. Bài echo cũng yêu cầu TUN tăng ít nhất bằng dữ liệu đã gửi/nhận.

Bài router ép DERP bổ sung chuyển Wi-Fi → cellular → Wi-Fi trong giả lập
và truyền LAN sau mỗi lần. Mọi cấu hình kiểm tra đưa VPN20 ra nền, Doze
190 giây có miễn tối ưu pin, phục hồi, kết nối lại và ngắt/kết nối nhanh.

Router fixture dùng cùng `wg.NewRelay`/`internal/relay` với Windows Server
trên runner Linux; không cài Wintun và không phải Windows OS đầu cuối.
Fixture LAN từ chối đường tắt ở bài kernel; bài router đối chiếu thêm số
đếm IP tại TUN vì router tạo socket LAN từ IP của host.

Go/web CI: [lượt chạy](https://github.com/lehuunghi/vpn/actions/runs/47716572976).
Go, web và Chromium đã qua; Docker đang hoàn tất. Các gói Windows stable
không được thay bằng bản build thử nghiệm này.

## Giới hạn và bước tiếp theo

Không thay adapter, route, firewall hoặc cài VPN20 trên máy làm việc.
Chưa thử trên điện thoại ARM64/4G/5G thật hoặc Server/máy LAN của người
dùng. Cần bản sao chẩn đoán ngay sau lỗi để phân biệt Android route/TUN,
WireGuard/cầu UDP, Tailcat và dịch vụ LAN. Không yêu cầu người dùng gửi
QR, gói mời, khóa hoặc database.

[Cách lấy chẩn đoán](android-lan-diagnostics.md). Bản stable Server/Windows
vẫn là 1.6.0; bản Android này là prerelease riêng.
