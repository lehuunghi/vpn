# Kết quả kiểm tra VPN20 1.5.2

Báo cáo này giữ kết quả lịch sử 1.5.2. Kết quả hiện tại, Internet Android và
nhiều Server xem [báo cáo 1.6.1](lan-test-results-1.6.1.md).

## Giao diện và ghép thiết bị

[CI](https://github.com/lehuunghi/vpn/actions/runs/47668908902) đã qua Go,
web, Docker và Chromium. Giao diện admin dùng thanh bên và bảng màu trung tính
lấy cảm hứng từ ChatGPT. Đã kiểm tra sáng/tối, hàng tạo mã mời trên PC và menu
trên màn hình 390 px. Bỏ thẻ trạng thái Tailcat, thông báo dư và phần chọn giao
diện trong popup tài khoản. Mã mời loại `client` dùng chung; mã Android/Windows
cũ vẫn được chấp nhận. Có kiểm tra mã hết hạn, dùng lại, thu hồi và nâng cấp.

## Android

Nguồn ứng dụng được kiểm tra: `403aa26`. [Runtime checks](https://github.com/lehuunghi/vpn/actions/runs/47668909010)
kiểm tra camera thật trong giả lập, không chỉ mở Activity. Đã tái hiện lỗi
1.5.1 `NoClassDefFoundError: androidx/core/content/ContextCompat`; bổ sung
AndroidX Core vào APK và kiểm tra luồng cấp quyền camera.

Các job thành công chạy bốn kiểm tra khởi động/camera/native/mã hóa cấu hình,
sau đó ghép qua Tailcat và truyền ba lượt TCP 22.400 byte tới LAN: lần đầu,
khi UI ở nền với Battery Saver bật và được miễn tối ưu pin, rồi sau thao tác
Ngắt/Kết nối liên tiếp. Máy chủ yêu cầu bộ đếm WireGuard mỗi chiều vượt
60.000 byte; dịch vụ echo chỉ nhận địa chỉ VPN để ngăn đường tắt qua host.
Ví dụ API 36 ghi nhận RX 188.544 byte, TX 74.912 byte. Cấu hình 4 KB và 16 KB
được kiểm tra riêng. Nhật ký chẩn đoán chỉ có số gói, không chứa khóa/mã mời.

APK ARM64 release dùng cùng chứng thư với 1.5.1, versionCode 3; có kiểm tra
chữ ký, ZIP alignment 16 KB và ELF của tất cả thư viện. Chỉ một runtime Go
được nạp. Có icon launcher/adaptive/monochrome và foreground notification.

Chưa kiểm thử trên điện thoại thật, mạng di động sau CGNAT hoặc chuyển Wi-Fi
sang 4G/5G. Chưa mô phỏng reboot, hệ điều hành giết tiến trình hoặc mọi chính
sách pin của hãng. START_STICKY và bộ nhận khởi động được triển khai, nhưng
không bảo đảm vượt Buộc dừng. Người dùng cần chọn Cho phép chạy nền và đặt
pin Không hạn chế. Full tunnel và Always-on/lockdown chưa được hỗ trợ.

## Windows, Linux và Docker

[Windows Server/Client](https://github.com/lehuunghi/vpn/actions/runs/47666652699)
đã qua build, cài mới, nâng cấp, repair, gỡ và giữ dữ liệu trên runner Windows.
Client dùng cửa sổ Win32 native, kiểm tra cửa sổ thực sự hiển thị và PE GUI
không console; lệnh con chạy ẩn. UAC bị từ chối có thông báo lỗi. Kiểm tra
SCM, WireGuardNT, WFP và truyền dữ liệu LAN dùng hệ điều hành/driver thật
trong CI, không cài hoặc thay đổi mạng máy làm việc của người dùng.
Bộ cài VPN20 chưa ký Authenticode; thành phần WireGuard giữ chữ ký upstream.

[Linux amd64/arm64](https://github.com/lehuunghi/vpn/actions/runs/47666652687)
đã build và đóng gói; amd64 kiểm tra systemd/cài/nâng cấp/rollback, arm64
chưa chạy trên phần cứng thật. CI kiểm tra đường Tailcat trực tiếp và ép
DERP, MTU 1280/framing, WireGuard tới LAN, thu hồi peer và Docker rollback.
Kiểm tra nftables dùng `nft -c` thực, không chỉ so khớp chuỗi.

WireGuard chỉ chạy nội bộ/loopback; không cần mở cổng router hoặc công khai
dashboard. Nâng cấp giữ database, danh tính Tailcat, khóa WireGuard, IP và
peer. Giao thức mời đã dùng chung; chưa có Linux/macOS Client.
