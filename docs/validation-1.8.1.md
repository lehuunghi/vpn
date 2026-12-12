# Kiểm thử Android 1.8.1 — 12/12/2026 (UTC+7)

Mã ứng dụng được kiểm thử tại commit `4efcb7f`. Các commit bàn giao sau đó
chỉ bổ sung tài liệu, ảnh và phạm vi phát hành Docker. Đây là bản cập nhật
Android; Server và Client máy tính tiếp tục dùng 1.8.0.

## Build và chữ ký

- `:app:testDebugUnitTest`: 4 kiểm thử, không lỗi.
- Build APK release và APK instrumentation thành công; kiểm tra lint vital
  trong build release đạt.
- `apksigner verify --verbose --print-certs`: một signer, RSA 3072, v2 hợp
  lệ; SHA-256 chứng thư trùng bản release 1.8.0.
- `zipalign -c -P 16 4` và `packaging/android/checkapk`: đạt ZIP/ELF 16 KB.
- Package `vn.com.tn20.vpn20`, versionName `1.8.1`, versionCode `13`, ARM64,
  minSdk 26, targetSdk 35.
- SHA-256 APK:
  `3c73076ae488d5bb19cb0345b2e746887ebb6796c85855216bc26249479833ba`.
- Chứng thư:
  `26dd96cb60127a32b71eefda7795bc53178cc670d830557f9a646979afff9744`.
- Thư viện `libgojni.so` trong APK release giống từng byte với 1.8.0;
  SHA-256 `39d05077007ea5e1d97d02ce155aa4356f4c5a0c613edc505d54f606fa7449fc`.
  Cầu VPN không thay đổi trong bản cập nhật giao diện này.
- Manifest cập nhật ký Ed25519 đã được xác minh bằng khóa công khai ghim
  trong repo; SHA-256/kích thước APK và ba dòng checksum khớp.

## Kiểm thử trên Android chạy thật trong giả lập

[Android runtime checks 48844233980](https://github.com/lehuunghi/vpn/actions/runs/48844233980)
hoàn tất thành công cả sáu cấu hình:

| API / image | Trang nhớ | Backend fixture | Kết quả |
|---|---|---|---|
| 35 / google_apis | 4 KB | Linux kernel | Đạt |
| 35 / google_apis | 4 KB | Go userspace relay, mô phỏng Server Windows | Đạt |
| 35 / google_apis_ps16k | 16 KB | Linux kernel | Đạt |
| 36 / google_apis | 4 KB | Linux kernel | Đạt |
| 37.0 / google_apis | 4 KB | Linux kernel | Đạt |
| 37.2 / google_apis_ps16k | 16 KB | Linux kernel | Đạt |

Mỗi cấu hình chạy nhóm khởi động/giao diện và kịch bản tích hợp VPN. Báo cáo
nhóm giao diện có 13 kiểm thử; bao gồm quét QR/camera, khởi động lại Activity,
lưu trữ mã hóa, nhiều Server, tùy chọn Internet độc lập và bộ chọn bản cập
nhật. Kiểm thử thẻ mới đo khoảng cách, vùng chạm, chữ không bị cắt ở sáng,
tối và chữ 150%; bấm chọn Server, hủy xóa rồi xác nhận xóa và kiểm tra dữ
liệu thực tế trong Vault.

Kịch bản tích hợp ghép qua Tailcat, truyền LAN mã hóa WireGuard tới các
dịch vụ HTTP/TCP/DNS của fixture, kiểm tra từ ứng dụng có UID khác, chuyển
split → full → split, Internet/DNS đúng đường, duy trì nền khi tắt màn
hình/Doze/tiết kiệm pin với quyền miễn tối ưu, đổi Wi-Fi ↔ modem ảo, kết nối
lại và xóa hồ sơ. Backend relay bắt buộc kiểm tra đường `relay`; báo cáo
cuối có một kịch bản tích hợp đạt, không bỏ qua, không lỗi. Toàn bộ fixture
chạy trên runner CI dùng một lần.

[Android APK 48844233895](https://github.com/lehuunghi/vpn/actions/runs/48844233895)
và [kiểm tra chung 48844233991](https://github.com/lehuunghi/vpn/actions/runs/48844233991)
kiểm tra build và mã dùng chung. Bản APK bàn giao được ký release ở môi
trường giữ khóa; APK debug trong CI dùng cho kiểm thử, không phải file phát
hành.

## Xem giao diện và giới hạn

Đã xem trực tiếp ba ảnh [sáng](images/android-1.8.1-light.png),
[tối](images/android-1.8.1-dark.png), [chữ lớn](images/android-1.8.1-large.png)
ở 320dp với dữ liệu mẫu. Ảnh là toàn bộ trang giao diện native, không phải
ảnh thiết kế dùng thay cho màn hình ứng dụng.

Chưa cài APK này lên điện thoại thật của người dùng, chưa đo tốc độ trên
mạng 4G/5G và chưa kiểm tra trình đọc màn hình. Modem giả lập không thay
thế kiểm tra chuyển mạng trên phần cứng thật. Bản này không phải thay đổi
tối ưu tốc độ. Không cài VPN, thay tuyến mạng, firewall hoặc dịch vụ đang
chạy trên máy làm việc để thử nghiệm.
