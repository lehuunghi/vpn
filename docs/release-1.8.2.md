# VPN20 Android 1.8.2

Cải thiện việc tìm đường UDP trực tiếp của Tailcat trên Android. APK lấy
địa chỉ IPv4/IPv6 từ mạng Wi-Fi hoặc di động mà dịch vụ đang dùng, thông
qua `ConnectivityManager`/`LinkProperties`, và cung cấp cho bộ giám sát
mạng của Tailcat.

Trước đây APK dùng cơ chế dự phòng dành cho chương trình Go độc lập trên
Android. Cơ chế đó suy ra địa chỉ nguồn bằng socket dùng đường mặc định;
khi full tunnel đã bật, nó có thể nhận địa chỉ của chính VPN. Bản này giữ
việc tìm địa chỉ và các socket Tailcat trên mạng thật. Mạng có IPv6 và
464XLAT được bổ sung IPv4 bằng socket đã bảo vệ và gắn đúng mạng Android;
phép xác định nguồn này không gửi gói dữ liệu ra ngoài.

Khi tìm được đường trực tiếp, APK hiển thị **Đã kết nối · Trực tiếp**.
Khi mạng hai đầu không cho phép, APK vẫn dùng **Qua relay**. Không ép nhãn
Trực tiếp, tắt relay dự phòng hoặc mở endpoint WireGuard ra Internet.
Khả năng xuyên NAT phụ thuộc hai mạng; không cam kết mọi kết nối 4G/5G
đều trực tiếp hay một mức ping cố định.

## Cài đặt

1. Tải `VPN20-Client-1.8.2-android-arm64.apk` và cài đè bản release cũ.
2. Mở VPN20, chọn Server rồi bấm **Kết nối**. Nếu đang chạy VPN trước khi
   cập nhật, có thể bấm Ngắt kết nối rồi Kết nối để tạo phiên vận chuyển mới.
3. Đợi thiết lập kết nối và xem trạng thái Trực tiếp/Qua relay. Giữ tùy
   chọn **Dùng Internet qua Server** theo nhu cầu; đường trực tiếp dùng cho
   cả chế độ chỉ LAN và Internet qua Server.

Không cần quét lại QR hoặc cài lại Server. APK giữ package ID, khóa ký và
hồ sơ đã lưu. Server và Client máy tính tiếp tục dùng bản 1.8.0, tương thích
giao thức với APK này. Giao diện phương án A giữ nguyên.

## Chữ ký

APK ARM64, Android 8.0 trở lên, versionCode 14, ký release bằng cùng khóa.
SHA-256 chứng thư:

```text
26dd96cb60127a32b71eefda7795bc53178cc670d830557f9a646979afff9744
```

SHA-256 APK:

```text
b55cfab5e63252e64bdcd1284e06a80b74dc727328af3c35668c75b7a12b7a0c
```

Đính kèm `SHA256SUMS.txt` và manifest cập nhật ký Ed25519. APK hiện có có
thể kiểm tra bản mới trong mục cập nhật; Android vẫn yêu cầu xác nhận cài.

Xem [cài đặt và cập nhật](client-updates.md), [chữ ký](signing.md).

Đã đạt kiểm thử trên sáu cấu hình Android API 35–37.2, trang nhớ 4/16 KB:
năm cấu hình kernel yêu cầu đường UDP trực tiếp và dữ liệu LAN mã hóa;
một cấu hình bắt buộc relay xác nhận dự phòng vẫn hoạt động. Có kiểm thử
full/split Internet, đổi mạng, chạy nền và giữ cấu hình. Chưa thử trên
điện thoại thật hoặc mạng 4G/5G của người dùng. Xem [kết quả kiểm thử](validation-1.8.2.md).
