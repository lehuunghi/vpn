# Kiểm thử Android 1.8.2 — 12/12/2026 (UTC+7)

Mã ứng dụng: `aa5a1cd`, sau sửa chính tại `2a0435f`. Các tài liệu bàn giao
không thay đổi mã APK. Server/Client máy tính giữ 1.8.0; giao thức ghép và
UDP WireGuard bên trong Tailcat giữ nguyên.

## Sửa đổi được kiểm tra

APK cung cấp địa chỉ của mạng vật lý đã chọn từ Android `LinkProperties`
cho `netmon.RegisterInterfaceGetter`. Mạng VPN bị loại bằng capability
`NOT_VPN`. Cập nhật tên giao diện mặc định trước khi tạo engine Tailcat;
đổi mạng làm tạo lại phiên vận chuyển với snapshot mới.

Không suy ra giao diện từ socket dùng route mặc định sau khi `/0` bật.
Với mạng IPv6 có 464XLAT, phép tìm nguồn IPv4 dùng socket được
`VpnService.protect` và `Network.bindSocket` tới đúng mạng vật lý trước
UDP connect; không ghi gói dữ liệu vào socket này. Socket loopback của
WireGuard tiếp tục chỉ được protect, không gắn vào giao diện vật lý.

## Build và kiểm thử tại môi trường phát triển

- `go test ./mobile ./internal/tailtransport ./internal/wg`: đạt. Kiểm tra
  giữ địa chỉ host IPv6/prefix, lọc loopback/multicast/link-local, từ chối
  snapshot lỗi, mất mạng, và bổ sung nguồn IPv4 cho IPv6/464XLAT.
- Build AAR ARM64 bằng Go 1.27.5/gomobile, build APK release và APK test;
  kiểm thử JVM Android đạt.
- `apksigner verify`: APK release hợp lệ, một signer, RSA 3072/v2, cùng
  chứng thư với các bản release trước.
- ZIP alignment và ELF 16 KB: đạt.
- Package `vn.com.tn20.vpn20`, versionName `1.8.2`, versionCode 14,
  minSdk 26, targetSdk 35, ARM64.
- SHA-256 APK:
  `b55cfab5e63252e64bdcd1284e06a80b74dc727328af3c35668c75b7a12b7a0c`.
- SHA-256 chứng thư:
  `26dd96cb60127a32b71eefda7795bc53178cc670d830557f9a646979afff9744`.
- Manifest Ed25519 xác minh bằng khóa công khai ghim trong repo; một APK
  và ba dòng checksum khớp với bốn tài sản phát hành.

## Giả lập Android và fixture mạng

[Android runtime checks 48854485004](https://github.com/lehuunghi/vpn/actions/runs/48854485004)
chạy ứng dụng thật, JNI và VpnService trong các máy CI dùng một lần:

| API / image | Trang nhớ | Backend | Kết quả |
|---|---|---|---|
| 35 / google_apis | 4 KB | Kernel, yêu cầu direct | Đạt |
| 35 / google_apis_ps16k | 16 KB | Kernel, yêu cầu direct | Đạt |
| 36 / google_apis | 4 KB | Kernel, yêu cầu direct | Đạt |
| 37.0 / google_apis | 4 KB | Kernel, yêu cầu direct | Đạt |
| 35 / google_apis | 4 KB | Router userspace, bắt buộc DERP | Đạt |
| 37.2 / google_apis_ps16k | 16 KB | Kernel, yêu cầu direct | Đạt, lượt chạy thứ 3 |

Nhóm khởi động/giao diện có 14 kiểm thử. Kiểm thử mới đi qua JNI tới
netmon thật: xác nhận IPv4 và IPv6, tên giao diện mặc định, snapshot lỗi
không phá trạng thái đang dùng, mất mạng xóa địa chỉ, báo cáo không chứa
IP/khóa. Kịch bản VPN xác nhận underlay vẫn là mạng thật khi bật full
tunnel, yêu cầu probe UDP trả `direct` trên fixture kernel rồi truyền dữ
liệu LAN mã hóa. Đường trực tiếp không được suy ra từ socket mở hoặc nhãn
UI tự gán.

Fixture router dùng cùng đường xử lý packet với Server Windows và đặt
`TS_DEBUG_ALWAYS_USE_DERP=true` chỉ trong CI. Kịch bản yêu cầu `relay` và
LAN phải hoạt động. Bao gồm split/full/split Internet, DNS, ứng dụng có
UID khác, giữ kết nối khi tắt màn hình/Doze/tiết kiệm pin với miễn tối ưu,
đổi Wi-Fi ↔ modem ảo, kết nối lại, chọn/xóa Server.

Lượt đầu API 37.2 có kiểm thử network state đạt nhưng kiểm thử UI không
tìm thấy nút Hủy trong hộp thoại xóa; kịch bản VPN chưa chạy. Lượt chạy
lại tiếp theo bị Maven Central HTTP 429 khi tải dependency, trước khi chạy
giả lập. Lượt chạy thứ ba đạt cả 14 kiểm thử khởi động/giao diện và một
kịch bản VPN, không bỏ qua kiểm thử. Chạy lại đúng cấu hình đó, không
thay mã APK. Kết quả cuối cùng cả sáu cấu hình đều đạt.

[Kiểm tra chung 48854485266](https://github.com/lehuunghi/vpn/actions/runs/48854485266),
[Android APK 48854485040](https://github.com/lehuunghi/vpn/actions/runs/48854485040),
[desktop 48854485038](https://github.com/lehuunghi/vpn/actions/runs/48854485038)
và [Windows installers 48854485189](https://github.com/lehuunghi/vpn/actions/runs/48854485189)
đã đạt. Các gói Windows trong CI không thay bản desktop phát hành 1.8.0.

## Giới hạn

Chưa cài APK lên điện thoại thật của người dùng hoặc thử trên mạng 4G/5G
của họ. Kiểm thử hai họ địa chỉ qua snapshot/JNI không thay thế thử IPv6,
464XLAT và xuyên CGNAT trên thiết bị thật. Số đo echo của fixture không
phải Speedtest điện thoại. Không xác nhận ping giảm từ 900 ms xuống một
mức cụ thể. Khi NAT/firewall không cho UDP trực tiếp, relay vẫn được giữ
để VPN tiếp tục kết nối. Không cài VPN hay thay mạng/firewall/dịch vụ trên
máy làm việc để chạy kiểm thử này.
