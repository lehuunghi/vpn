# VPN20 Android 1.8.1

Bản cập nhật giao diện Android theo phương án A: mỗi Server là một thẻ
riêng, có khoảng cách 16dp; nút Xóa tách khỏi vùng chọn Server và mở hộp
thoại xác nhận. Tên dài được xuống dòng; vùng Xóa mở rộng theo cỡ chữ.
Tùy chọn Internet có thẻ riêng. Giao diện hỗ trợ sáng/tối và chữ lớn.

APK **ARM64**, Android **8.0 trở lên**, package `vn.com.tn20.vpn20`,
versionCode **13**. Bản này dùng cùng thư viện VPN với 1.8.0; Server và
các Client máy tính tiếp tục dùng bản 1.8.0.

## Cài đặt và sử dụng

1. Tải `VPN20-Client-1.8.1-android-arm64.apk` trong tài sản phát hành.
2. Mở file và xác nhận cài đè bản release đang dùng để giữ hồ sơ Server.
   Android có thể yêu cầu cho phép trình duyệt/trình quản lý file cài APK.
3. Mở VPN20 Client. Chọn thẻ Server, chọn cách dùng Internet, bấm **Kết nối**.
4. **Đã chọn** là hồ sơ chuẩn bị kết nối; **Đang dùng** là Server của dịch
   vụ VPN. Chọn Server khác rồi bấm Kết nối để chuyển.
5. Bỏ tích **Dùng Internet qua Server** để Internet dùng mạng hiện tại,
   các tuyến mạng riêng đã cấu hình trên Server vẫn qua VPN. Tích để dùng
   Internet qua Server; bấm Kết nối để áp dụng thay đổi.
6. Bấm **Xóa** ở bên phải thẻ rồi xác nhận để xóa hồ sơ trên điện thoại.
   Xóa Server đang dùng sẽ ngắt VPN. Thiết lập nền nằm trong **Kết nối nền**.

## Chữ ký và kiểm tra file

APK được ký release bằng cùng khóa với các bản release trước. Không cần
ghép lại khi cài đè 1.8.0. Chứng thư SHA-256:

```text
26dd96cb60127a32b71eefda7795bc53178cc670d830557f9a646979afff9744
```

SHA-256 APK:

```text
3c73076ae488d5bb19cb0345b2e746887ebb6796c85855216bc26249479833ba
```

File `SHA256SUMS.txt` và manifest cập nhật `VPN20-updates.json` ký Ed25519
được đính kèm. APK 1.8.0 có thể tìm bản này trong **Kiểm tra cập nhật**;
Android vẫn yêu cầu xác nhận cài đặt.

Xem [giao diện](ui-design.md), [chữ ký](signing.md) và
[cập nhật Client](client-updates.md).

Ảnh từ giao diện thật với hồ sơ mẫu: [sáng](images/android-1.8.1-light.png),
[tối](images/android-1.8.1-dark.png), [chữ lớn](images/android-1.8.1-large.png).

Đã qua kiểm thử trên sáu cấu hình giả lập Android API 35–37.2, trang nhớ
4/16 KB, gồm LAN mã hóa, relay, split/full Internet và chạy nền. Chưa kiểm
tra trực tiếp trên điện thoại thật. Xem [kết quả và giới hạn](validation-1.8.1.md).
