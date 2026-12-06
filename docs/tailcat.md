# VPN20 Client qua Tailcat (bản thử nghiệm)

Tailcat được ghim `v0.8.0` (commit `87a9943e4df8b44f60bbfeba39126311a793db05`).
Đã đọc API trong phiên bản này: `Server.OnUDP`, `Client.DialUDPPort`,
`Client.DialTCPPort`, `Server.PeerKey`, `AllowClient`, `DisconnectClient`,
`Client.DiscoPing`. Không dùng `tailcat forward` để vận chuyển WireGuard.

## Máy chủ và nâng cấp

Sao lưu toàn bộ thư mục dữ liệu trước khi nâng cấp. Giữ nguyên database, subnet,
khóa WireGuard và cấu hình mạng. Bản này thêm bảng mã mời và danh tính thiết bị;
không xóa hoặc đổi khóa/IP/peer cũ. Thiết bị ghép mới có peer/IP riêng. Sau khi
kiểm tra thiết bị mới truy cập LAN được, quản trị viên mới xóa peer cũ nếu muốn.

Đặt `VPN20_TRANSPORT=tailcat` trong môi trường dịch vụ Windows/Linux hoặc dùng:

```sh
docker compose -f docker-compose.tailcat.yml up -d --build
```

Compose dùng lại volume `vpn20-data` mặc định; đặt `VPN20_DATA_VOLUME` nếu đang
dùng tên khác. Không publish UDP 51820; dashboard chỉ bind loopback của host.
Để truy cập dashboard từ LAN, đặt `VPN20_ADMIN_BIND` thành IP LAN của host.
Không forward cổng router. Máy chủ cần kết nối Internet đi ra, HTTPS tới DERP
và DNS; UDP đi ra giúp thiết lập đường trực tiếp. Dashboard không được proxy
qua Tailcat. Thiết bị từ xa ghép qua danh tính Tailcat riêng cho đăng ký.

Trong **Cài đặt**, cấu hình tuyến LAN cần truy cập, ví dụ
`10.8.0.0/24, 192.168.1.0/24`. Mã mời chỉ cấp tuyến VPN và các prefix nằm hoàn
toàn trong RFC1918/ULA; các tuyến Internet của profile cũ bị loại. DNS công cộng
không bị đổi trong profile Tailcat. LAN và subnet VPN không nên trùng với mạng
hiện tại của client. NAT/forwarding máy chủ vẫn do backend hiện có xử lý.

FRP cũ không khởi chạy ở cả chế độ direct và Tailcat, endpoint trực tiếp không bị đổi
thành endpoint VPS, API đăng ký relay cũ trả HTTP 410, không còn luồng đăng ký VPS. Cấu hình FRP được giữ trong
database để có thể quay lại phiên bản cũ. Giao diện hiển thị hướng dẫn ghép lại
nếu tìm thấy relay cũ. Luồng WireGuard trực tiếp/LAN hiện có được giữ; mặc định
cấu hình môi trường chưa đổi vẫn là `direct` để tránh âm thầm đổi kết nối khi
nâng cấp. Chế độ Tailcat phải được bật rõ ràng trong lần nâng cấp này.

Khóa Tailcat cho VPN và đăng ký được lưu riêng trong database. Khóa, PSK và
DERP region được khôi phục qua lần khởi động để địa chỉ ổn định. Bảo vệ bản sao
lưu như khóa VPN. Thư viện Tailcat bị tắt log để địa chỉ chứa PSK không lọt log.

## Android ARM64

1. Cài APK `VPN20 Client` trên Android 8 trở lên.
2. Quản trị viên vào **Thiết bị → Thêm thiết bị qua Tailcat**, nhập tên, chọn
   **Android**, tạo QR. Mã dùng một lần trong 10 phút.
3. Trong app bấm **Quét QR để ghép thiết bị**, cho phép camera và cấp quyền VPN.
4. App tự tạo khóa WireGuard/Tailcat, ghép và kết nối; các lần sau bấm **Kết nối**.

Chỉ có một VpnService, kế thừa service của thư viện WireGuard chính thức
`com.wireguard.android:tunnel:1.0.20260102`. WireGuard sở hữu TUN. Cầu Go dùng
`netns.SetAndroidProtectFunc` để gọi `VpnService.protect()` cho socket Tailcat;
HTTPS tải DERP map cũng có hook bảo vệ. Cấu hình được mã hóa AES-GCM bằng khóa
Android Keystore, tắt backup. Không cần WireGuard/Termux/Tailscale bên ngoài.

Thông báo **Đã kết nối** cần cả đường Tailcat và bắt tay WireGuard gần đây.
Đường **Trực tiếp/Qua relay** dựa trên `DiscoPing`, không suy đoán từ việc mở
socket. Mất mạng sẽ thử lại; thay đổi mạng thật kích hoạt tạo lại cầu Go.
Full tunnel và Always-on không được hỗ trợ trong bản này.

Build cần Go theo `go.mod`, JDK 21, Android SDK platform 35, build-tools 35.0.0,
NDK 27.2.12479018. Dùng SDK/NDK trong đường dẫn không có khoảng trắng trên
Windows (giới hạn công cụ gomobile upstream).

```sh
export JAVA_HOME=/path/to/jdk21
export ANDROID_HOME=/path/to/android-sdk
bash packaging/android/build.sh
```

Windows dùng `packaging/android/build.ps1` với Go trong PATH. Gradle wrapper
8.11.1 được ghim checksum. gomobile/gobind được ghim bằng tool directive trong
`go.mod`; không cần chạy `gomobile init` (lệnh upstream này tự tải gobind latest).
APK ở `android/app/build/outputs/apk/debug/app-debug.apk` nếu chưa có khóa release.
Workflow `Android APK` tạo artifact ARM64 debug, không tự phát hành.

Ký release bằng biến môi trường `VPN20_KEYSTORE` (đường dẫn tuyệt đối),
`VPN20_STORE_PASSWORD`, `VPN20_KEY_ALIAS`, `VPN20_KEY_PASSWORD`; script tự chọn
`assembleRelease`. Không đưa keystore, mật khẩu hoặc profile vào Git. Debug và
release có chữ ký khác nhau: khi đổi chữ ký cần gỡ app/ghép lại hoặc dùng cùng
khóa ký thử nghiệm ổn định. APK debug không phải bản phát hành production.

## Windows Client

Cài WireGuard for Windows chính thức, tải `vpn20-client-windows-amd64.exe`.
Tạo gói mời **Windows** từ dashboard, tải JSON, chạy PowerShell Administrator:

```powershell
.\vpn20-client-windows-amd64.exe pair .\vpn20-invite.json
.\vpn20-client-windows-amd64.exe install
```

Khóa sinh tại máy Windows. Danh tính Tailcat được mã hóa bằng DPAPI machine
scope và lưu trong `%ProgramData%\VPN20Client`; ACL chỉ SYSTEM/Administrators.
Profile WireGuard ở cùng thư mục có ACL tương tự. Dịch vụ `VPN20Client` tự chạy
và mở UDP loopback `127.0.0.1:51830`; dịch vụ WireGuard tunnel dùng endpoint đó.
Installer sao chép bridge vào `%ProgramFiles%\VPN20Client` và đặt recovery restart.
Lệnh install hiện dành cho cài mới; nếu đã có dịch vụ, dừng và nâng cấp có kiểm
soát. Không chạy song song hai bridge trên cùng máy. Xóa gói mời sau khi ghép.

Để gỡ: dùng WireGuard gỡ tunnel VPN20, `Stop-Service VPN20Client`,
`sc.exe delete VPN20Client`. Chỉ xóa profile/dữ liệu sau khi đã sao lưu và thu hồi
peer từ dashboard. Chưa có bộ cài GUI riêng hoặc kiểm thử cài SCM trên máy thật.

## Giao thức và giới hạn

Đăng ký dùng JSON trên TCP 51822 **bên trong Tailcat**, không mở host listener
51822 và không gắn endpoint đăng ký vào dashboard HTTP. Mã mời 256 bit chỉ được
lưu SHA-256, tiêu thụ bằng SQL UPDATE nguyên tử trước tạo peer. Sai/nền tảng
khác/hết hạn/đã dùng bị từ chối; lỗi sau khi tiêu thụ cần mã mới. Khóa Tailcat
của client lấy từ kết nối được xác thực, không tin trường khóa do client khai.

Đường VPN chỉ nhận UDP 51820 **bên trong Tailcat** và chuyển đến UDP WireGuard
loopback của máy chủ, không chuyển TCP hoặc đích tùy ý. Danh tính Tailcat gắn
với peer WireGuard trong database. Tắt/xóa peer/peer hết hạn chặn cả đăng nhập
Tailcat và từng datagram của flow đã mở; flow bị đóng và disconnect trong tối
đa khoảng một giây. Bật lại peer cho phép kết nối lại với cùng danh tính.

Tailcat v0.8.0 có `MaxUDPPayload=1232`. Frame VPN20 v1 có header 12 byte, payload
1220, chia/ghép gói WireGuard trước khi gửi; timeout ghép 5 giây, tối đa 16 gói
đang ghép/flow và 65535 byte/gói. Giữ nguyên ranh giới datagram, không dùng TCP
để chở WireGuard. MTU client 1280, hỗ trợ gói IPv6 tối thiểu. Mất một fragment
làm rơi cả datagram, lớp WireGuard/TCP phía trong xử lý truyền lại.

## Kiểm thử

```sh
go test -count=1 ./...
VPN20_TEST_FORCE_DERP=1 go test -count=1 -v ./internal/server -run TestTailcatEnrollmentAndVPN
cd web && npm ci && npm run build && npm run test:locale
```

Test tích hợp chạy DERP/STUN cục bộ, đăng ký Tailcat thật, WireGuard mã hóa thật,
và dịch vụ TCP trên LAN mô phỏng; không cần router mở cổng hoặc driver TUN.
Xem `docs/tailcat-test-results.md` cho bằng chứng đã chạy và phần còn thiếu.
