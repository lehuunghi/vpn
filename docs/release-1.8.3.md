# VPN20 Android 1.8.3

Giao diện APK gọn hơn: menu **⋮** ở góc trên bên phải chứa **Cập nhật** và
**Kết nối nền**. Hai mục này không còn chiếm khung trên màn hình chính.
Khung, nút và thẻ Server bo góc 4dp; khoảng cách giữa khung/thẻ 10dp,
padding khung 16dp. Chữ hướng dẫn trong Kết nối nền cách nút 12–16dp và
hộp thoại cuộn được khi dùng chữ lớn. Giữ vùng chạm tối thiểu 48dp.

## Kết nối

Android, Windows, Linux và macOS dùng chung chính sách Tailcat: tự tìm
đường IPv4/IPv6 trực tiếp, tiếp tục thăm dò khi đang qua relay, giữ DERP
cho thiết lập/dự phòng, hiển thị đường xác thực trả về. Các vòng duy trì
trên Client tiếp tục gọi `Session.Path()` khi đang relay; không có chế độ
ép mọi thiết bị trực tiếp. Xem [chính sách và đường thực thi](connection-policy.md).

Bản 1.8.3 giữ cầu Go và sửa tìm mạng vật lý từ APK 1.8.2. Client máy tính
và Server tiếp tục dùng 1.8.0, tương thích giao thức; không cần cập nhật
Server hoặc ghép lại thiết bị để dùng menu mới.

## Cài đặt và menu

1. Cài đè `VPN20-Client-1.8.3-android-arm64.apk` để giữ Server và cấu hình.
2. Chọn Server và bấm **Kết nối** như trước.
3. Bấm **⋮ → Cập nhật** để xem phiên bản, kiểm tra hoặc cài bản mới.
   Mục **Tùy chọn** trong hộp thoại điều khiển tự cập nhật và tải qua Wi-Fi.
4. Bấm **⋮ → Kết nối nền** để cho phép chạy nền, mở cài đặt VPN luôn bật,
   hoặc bật/tắt kết nối lại khi khởi động điện thoại. Thay lựa chọn khởi
   động không ngắt VPN đang hoạt động.

Trực tiếp còn phụ thuộc NAT/firewall và mạng hai đầu. Relay vẫn hoạt động
khi cần; không cam kết mọi mạng 4G/5G đều trực tiếp hoặc một mức ping cụ thể.

## Kiểm thử

15 kiểm thử giao diện/khởi động đạt trên sáu cấu hình Android. Năm
cấu hình kernel/direct đạt, gồm trang nhớ 4 KB và 16 KB. Lượt relay
riêng đạt cả đổi Wi-Fi → cellular → Wi-Fi, LAN, Internet/DNS,
split tunnel và chạy nền/Doze. Chưa kiểm tra trên điện thoại thật của
người dùng hoặc đo ping 4G/5G thực tế. Xem [báo cáo kiểm thử](validation-1.8.3.md)
và [ảnh giao diện mới](REHEARSAL.md#android-183).

## Chữ ký

APK ARM64, Android 8.0 trở lên, versionCode 15, package
`vn.com.tn20.vpn20`, ký release bằng cùng khóa với bản trước.

SHA-256 chứng thư:

```text
26dd96cb60127a32b71eefda7795bc53178cc670d830557f9a646979afff9744
```

SHA-256 APK:

```text
30f06adb9d60543f38878b09561e93efdd6bc636c81dbe16cb7004c490507968
```

Đính kèm `SHA256SUMS.txt` và manifest cập nhật ký Ed25519. Android yêu
cầu xác nhận khi cài APK. Xem [chữ ký](signing.md) và [cập nhật](client-updates.md).
