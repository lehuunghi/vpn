# Android và kiến trúc Tailcat của VPN20 1.6.1

VPN20 chỉ kết nối qua Tailcat, không cần tài khoản hay ứng dụng Tailscale.
Tailcat được ghim `v0.8.1-0.20261202035541-1fde77416500` tại commit
`1fde7741650034bd33085d2856b74188d9edf178`; dùng API UDP `Server.OnUDP` và
`Client.DialUDPPort`, không dùng chuyển tiếp TCP để chở WireGuard.

Từ 1.6.0 dùng bản sao nguồn ghim trong `third_party/tailcat` với thay đổi
tích hợp được ghi tại [VPN20-PATCHES.md](../third_party/tailcat/VPN20-PATCHES.md).
API opt-in giữ netns bật cho Android/Windows nhúng VPN, thay vì bị upstream
tắt lại lúc tạo engine hoặc chọn DERP. Giao thức, khóa và framing không đổi.

## Cài Android

1. [Tải APK release ARM64](https://github.com/lehuunghi/vpn/releases/download/v1.6.1/VPN20-Client-1.6.1-android-arm64.apk).
2. Nếu đang dùng APK debug cũ, gỡ bản cũ trước vì chữ ký release khác. Cài APK mới.
3. Trên Server, Thiết bị → Thêm thiết bị → Tạo mã mời.
4. Mở VPN20 Client → **+ Thêm server**, đặt tên rồi quét QR hoặc mở gói mời.
5. Chọn Server vừa thêm rồi bấm **Kết nối**, cấp quyền VPN của Android.
   App lưu nhiều Server; mỗi lúc kết nối một Server, tùy chọn Internet lưu riêng.

Yêu cầu Android 8 trở lên, ARM64. Khóa riêng được tạo trên điện thoại và cấu
hình mã hóa bằng Android Keystore; tắt backup. Split tunnel vào VPN/LAN riêng,
giữ Internet hiện tại theo mặc định. Android và Windows đều có ô **Dùng
Internet qua Server**: tích rồi Kết nối để đưa Internet qua Server; bỏ tích
rồi Kết nối để trở lại chỉ VPN/LAN. Android hỗ trợ VPN luôn bật qua cài đặt
hệ thống. Xem [Android](android-lan-recovery.md) và [Windows](windows-client-recovery.md).

Android bảo vệ riêng socket WAN và cầu loopback. DNS bootstrap Tailcat dùng
`Network.getAllByName` trên mạng vật lý đã chọn, giữ hành vi Private DNS/DNS64
của Android; DNS ứng dụng trong chế độ Internet dùng cấu hình của Server.
Server chưa cấp IPv6 thì dùng Internet IPv4, không đưa IPv6 Internet trực
tiếp qua mạng điện thoại. Không tự bật kill-switch.

Server 1.6.1 thay phiên UDP cũ bằng phiên mới của cùng thiết bị khi roaming.
Các phiên cũ còn sống tới hai phút không còn làm hết quota sau vài lần đổi mạng.

## Duy trì kết nối nền

Sau khi ghép/kết nối, VPN chạy bằng foreground service và có thông báo thường
trực kèm nút Ngắt kết nối. Đóng cửa sổ hoặc vuốt app khỏi danh sách gần đây
không chủ động tắt dịch vụ. App lưu ý định kết nối để khôi phục khi hệ thống
khởi động lại dịch vụ; tùy chọn Kết nối lại khi khởi động máy dùng cấu hình đã
lưu và chỉ chạy khi còn quyền VPN.

Trong app mở **Kết nối nền · Thiết lập** → **Cho phép chạy nền**, cho phép thông báo và chấp thuận miễn
tối ưu pin. Với máy có quản lý pin riêng, đặt VPN20 thành **Không hạn chế** và
cho phép tự khởi động trong cài đặt của hãng. Android có thể trì hoãn hoặc
chặn hoạt động nền; Buộc dừng, thu hồi quyền VPN hoặc tắt máy sẽ dừng kết nối.
Không hứa duy trì kết nối khi hệ điều hành đã chặn ứng dụng. Có thể bật VPN luôn bật trong cài đặt Android; không bật chặn kết nối ngoài VPN khi dùng split tunnel. Xem [quy định Doze của Android](https://developer.android.com/training/monitoring-device-state/doze-standby).

## Luồng kết nối

```text
WireGuard nội bộ → UDP loopback → Tailcat → Server → WireGuard nội bộ → LAN
```

Hai đầu chủ động kết nối ra DERP; ưu tiên đường trực tiếp khi có thể và dùng
DERP khi không thiết lập được đường trực tiếp. “Trực tiếp” là đường Tailcat,
không phải kết nối WireGuard công khai. Không mở cổng WireGuard/dashboard trên router.

Máy chủ lưu riêng danh tính Tailcat cho ghép thiết bị và đường VPN. Mã mời
256 bit chỉ lưu hash, dùng một lần trong 10 phút; khóa riêng không gửi lên
Server. Danh tính Tailcat được gắn với peer. Tắt/xóa peer thu hồi cả hai quyền.
Database, khóa và IP cũ được giữ qua nâng cấp.

Mã mời 1.6.1 dùng chung cho các VPN20 Client, không chọn hệ điều hành. Cập nhật
Server và Client lên 1.6.1 để dùng mã chung. Linux/macOS sau này có thể dùng
cùng giao thức ghép; bản này chưa có ứng dụng Client cho hai hệ điều hành đó.

## Sửa lỗi Android mới

Bản 1.5.1 thiếu AndroidX Core mà màn hình quét QR cần, gây NoClassDefFoundError
ngay khi mở camera. Bản 1.6.1 bổ sung thư viện runtime và bài kiểm tra camera
thật trong giả lập. Các sửa lỗi native/ELF từ bản trước tiếp tục được giữ.
Bản 1.6.1 liên kết Tailcat và mã upstream `golang.zx2c4.com/wireguard` vào cùng
một `libgojni.so`, dùng một `VpnService` quản lý TUN. Vẫn dùng thư viện
Config/crypto Java chính thức của WireGuard; không nạp `libwg-go.so` thứ hai.

Các socket Internet của Tailcat/DERP gọi `VpnService.protect()`. WireGuard nội
bộ của Android và backend chuyển tiếp Server chỉ bind loopback. Backend kernel
Server chặn UDP WireGuard từ ngoài loopback trước khi khởi động listener.

MTU VPN là 1280. Tailcat có payload tối đa 1232 byte; framing VPN20 v1 có
header 12 byte, chia/ghép datagram với payload 1220 và timeout 5 giây.
Thông báo Đã kết nối cần bắt tay WireGuard và đường Tailcat đang hoạt động.

## Build APK

Cần Go theo go.mod, JDK 21, SDK 35, build-tools 35.0.0, NDK 27.2.12479018.
Trên Windows, NDK phải nằm ở đường dẫn không có khoảng trắng.

```powershell
$env:JAVA_HOME = 'C:\duong-dan\jdk-21'
$env:ANDROID_HOME = 'C:\Android\Sdk'
$env:ANDROID_NDK_HOME = 'C:\Android\Sdk\ndk\27.2.12479018'
$env:VPN20_KEYSTORE = 'C:\khoa-rieng\vpn20-release.p12'
$env:VPN20_STORE_PASSWORD = '<mat-khau>'
$env:VPN20_KEY_ALIAS = '<alias>'
$env:VPN20_KEY_PASSWORD = '<mat-khau>'
.\packaging\android\build.ps1
```

Linux/macOS dùng cùng biến môi trường với `bash packaging/android/build.sh`.
Không cung cấp khóa ký thì script tạo APK debug để thử, không gọi đó là release.
Khóa ký không được commit; giữ bản sao lưu an toàn để ký các lần nâng cấp sau.

Build bắt buộc link `-linkmode=external -extldflags=-Wl,-z,max-page-size=16384`.
`packaging/android/checkapk` kiểm tra ELF của từng thư viện và chặn APK có
runtime Go thứ hai. Kiểm tra ZIP alignment bằng `zipalign -c -P 16 4` và chữ
ký bằng `apksigner verify --print-certs`.

Chứng thư Android release 1.6.1, SHA-256:
`26dd96cb60127a32b71eefda7795bc53178cc670d830557f9a646979afff9744`.

Xem [báo cáo](tailcat-test-results.md) để biết bản nào đã chạy trên giả lập,
thiết bị thật và phần kiểm thử mạng di động còn thiếu.

Nhiều Server, LAN và Internet trên Android 1.6.1: [hướng dẫn Android](android-lan-recovery.md).
Kết quả giả lập/thiết bị thật được tách rõ trong [báo cáo 1.6.1](lan-test-results-1.6.1.md).
