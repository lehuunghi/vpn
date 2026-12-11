# Kiểm thử Android 1.8.3 — 12/12/2026 (UTC+7)

Mã ứng dụng: `84df851`. Tài liệu bàn giao sau đó không thay mã APK.
Android đổi giao diện, giữ cầu Go của 1.8.2. Windows/Linux/macOS giữ bản
1.8.0 với chính sách chung trong [connection-policy.md](connection-policy.md).

## Build và chữ ký

- Build release, build instrumentation và các kiểm thử JVM đạt.
- APK ARM64, package `vn.com.tn20.vpn20`, versionName 1.8.3, versionCode 15,
  minSdk 26, targetSdk 35.
- Một signer release RSA 3072/v2; cùng chứng thư SHA-256
  `26dd96cb60127a32b71eefda7795bc53178cc670d830557f9a646979afff9744`.
- SHA-256 APK:
  `30f06adb9d60543f38878b09561e93efdd6bc636c81dbe16cb7004c490507968`.
- ZIP alignment và ELF 16 KB đạt.
- `libgojni.so` giống từng byte với APK release 1.8.2, SHA-256
  `3c59dfc7c876e43d36adab1579cad2f601288ae273d971de3d51a39db5529e3e`.
- Manifest Ed25519 được kiểm tra bằng khóa công khai ghim trong repo;
  APK và ba dòng checksum khớp với bốn tài sản phát hành.

## Giao diện và chính sách kết nối

Đã xem ảnh native tại 320dp: [sáng](images/android-1.8.3-light.png),
[tối](images/android-1.8.3-dark.png), [chữ 150%](images/android-1.8.3-large.png),
[menu](images/android-1.8.3-options-menu.png),
[Kết nối nền](images/android-1.8.3-background-settings.png).
Ảnh là dữ liệu mẫu, không chứa QR hoặc khóa.

Nhóm khởi động/giao diện có 15 kiểm thử: menu ba chấm mở Cập nhật và Kết
nối nền; kiểm tra phiên bản, mở/đóng hộp thoại, thay rồi hoàn nguyên tùy
chọn khởi động và giữ nguyên yêu cầu VPN. Đo vùng chạm, góc 4dp, khoảng
cách thẻ, khoảng cách chữ pin tới nút, chữ dài không bị cắt. Nhóm còn
kiểm tra camera/QR, Activity recreation, lưu trữ, nhiều Server, tùy chọn
Internet và native network state. Chờ Android áp dụng cỡ chữ/theme trước
khi mở Activity/hộp thoại, tránh cấu hình đến muộn làm hủy cửa sổ kiểm thử.

Đã đối chiếu `mobile.Session.Path`, Android maintain, Windows bridgeLoop
và Unix clientapp. Các vòng duy trì tiếp tục dùng `DiscoPing` khi đường
hiện tại là relay; thư viện gửi TSMP để tìm endpoint trực tiếp. Không có
thiết lập ép relay trong Client sản phẩm. Biến bắt buộc DERP chỉ nằm ở
fixture CI. Không đổi mã kết nối hoặc đóng gói lại Client máy tính trong
bản phát hành giao diện Android này.

## Android runtime

[Run 48871206797](https://github.com/lehuunghi/vpn/actions/runs/48871206797):
cả 15 kiểm thử UI/khởi động đạt trên sáu cấu hình; năm fixture kernel
đạt kịch bản VPN đầy đủ, yêu cầu UDP direct rồi truyền LAN mã hóa:

| API/image | Trang nhớ | Kết quả kernel/direct |
|---|---|---|
| 35/google_apis | 4 KB | Đạt |
| 35/google_apis_ps16k | 16 KB | Đạt |
| 36/google_apis | 4 KB | Đạt |
| 37.0/google_apis | 4 KB | Đạt |
| 37.2/google_apis_ps16k | 16 KB | Đạt |

Fixture relay API35 đã qua UI, ghép thiết bị, LAN, Internet/DNS full và
đường relay; kịch bản strict dừng tại đổi Wi-Fi sang cellular do giả lập
không cung cấp mạng di động (`physical=none`).

[Run relay riêng 48873185835](https://github.com/lehuunghi/vpn/actions/runs/48873185835)
dùng cùng source, kiểm tra modem ảo **trước khi ghép/bật VPN**. Chỉ khi
modem không có Internet ngay từ trước mới bỏ riêng bước handoff;
LAN/full/split/DNS/relay/Doze vẫn là kiểm tra bắt buộc. Nếu preflight có
cellular, kịch bản tiếp tục yêu cầu handoff thật trên giả lập.

Lượt relay riêng **đạt**: 15 kiểm thử UI/khởi động và một kịch bản VPN
đầy đủ, không có lỗi hoặc mục bị bỏ qua. Preflight trả
`Cellular Internet before any VPN: true`, báo cáo ghi
`cellular_handoff: requested`; cả Wi-Fi → cellular → Wi-Fi thực sự chạy
và kiểm tra LAN từ ứng dụng khác sau mỗi lần đổi mạng. Nhãn đường là
`relay`, đúng fixture ép DERP. Kịch bản còn kiểm tra LAN mã hóa, full
tunnel và DNS, khôi phục split tunnel cùng Internet vật lý, chạy nền
190 giây khi tắt màn hình/Doze/tiết kiệm pin với miễn tối ưu pin, nối
lại native giữ TUN và xóa Server. Crash log rỗng. Đây là mạng di động
ảo của giả lập, không phải thử trên nhà mạng 4G/5G thực tế.

Các workflow [build APK](https://github.com/lehuunghi/vpn/actions/runs/48871206973),
[kiểm tra desktop/nhiều Server](https://github.com/lehuunghi/vpn/actions/runs/48871206869)
và [Go/web/Docker](https://github.com/lehuunghi/vpn/actions/runs/48871207050)
cũng đạt trên cùng mã ứng dụng.

## Giới hạn

Chưa cài lên điện thoại thật hoặc đo độ trễ trên 4G/5G của người dùng;
không cam kết mọi NAT có thể trực tiếp. Chưa đánh giá với trình đọc màn
hình. Không suy ra tốc độ điện thoại từ echo fixture, và không thay mạng,
firewall hoặc dịch vụ VPN đang chạy trên máy làm việc để kiểm thử.
