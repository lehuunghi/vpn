# Android 1.5.4: thêm mạng LAN và kiểm tra dịch vụ

Cài [APK release ARM64 1.5.4](https://github.com/lehuunghi/vpn/releases/download/v1.5.4/VPN20-Client-1.5.4-android-arm64.apk)
đè lên APK release 1.5.1–1.5.3. Cùng khóa ký nên cấu hình được giữ. Nếu đã
cài app có tên VPN20 Client TEST, đó là package riêng: dùng app release và
mã mời mới; không sao chép khóa riêng giữa hai app.

## Trường hợp Server 192.168.88.66, máy LAN 192.168.88.77

1. Cập nhật Server lên 1.5.4 và giữ thư mục dữ liệu. Từ chính Server, kiểm
   tra dịch vụ đích trên `192.168.88.77` dùng được. Không cần mở cổng router.
2. Trong dashboard, lưu `192.168.88.0/24` ở các mạng LAN nếu subnet mask
   thực tế là 255.255.255.0. Thiết bị ghép mới sẽ nhận tuyến này.
3. Với Android đã ghép, mở **Mạng LAN**, xem tuyến hiện có, nhập
   `192.168.88.0/24` rồi bấm **Lưu LAN và kết nối lại**. Có thể dùng
   `192.168.88.77/32` để chỉ thử máy đích. Không cần tạo peer mới để thêm LAN.
4. Trong **Kiểm tra qua VPN**, nhập `192.168.88.77` và một cổng có dịch vụ
   thực sự. Với web HTTP, nhập đúng cổng và bật kiểm tra HTTP. Với HTTPS 443,
   SMB 445 hoặc RDP 3389, tắt HTTP, rồi mở dịch vụ bằng ứng dụng tương ứng.
5. Internet và IP công khai vẫn của 4G/5G. Đây là split tunnel đã chọn.

Trạng thái Đã kết nối/Qua relay chưa chứng minh máy LAN đã trả dữ liệu.
TCP mở chỉ xác nhận bắt tay; bộ chuyển tiếp Windows có thể bắt tay trước
khi kết nối tới đích. Thông báo **Đã nhận phản hồi HTTP** xác nhận có dữ liệu
web trả về qua VPN. Cổng trong ô kiểm tra không giới hạn VPN: TCP/UDP tới
các cổng khác vẫn đi theo tuyến LAN, tùy dịch vụ và firewall đích.

## Cách hoạt động và xử lý lỗi

Tuyến bổ sung được lưu mã hóa và áp dụng đồng thời cho Android VpnService
và AllowedIPs của WireGuard nội bộ. Giữ cấu hình gốc, khóa và danh tính
thiết bị. Chỉ nhận IPv4 riêng RFC1918, tối đa 8 CIDR; không nhận default
route hoặc mạng Internet. Server vẫn kiểm soát peer và quyền truy cập.

Kiểm tra LAN gắn socket vào Network VPN có IP khớp profile. Nếu thiếu tuyến,
app yêu cầu bổ sung trước khi kiểm tra. Nếu Server có HTTP trả lời nhưng
máy .77 không trả dữ liệu, kiểm tra đường ra LAN của dịch vụ Server và
firewall/cổng dịch vụ đích. Tài khoản chạy dịch vụ cũng cần truy cập được
đích; browser của quản trị viên truy cập được chưa đủ để kết luận điều đó.

Ghép lại bằng mã mời mới khi danh tính bị thu hồi hoặc cấu hình không đọc
được. Ghép thất bại giữ cấu hình cũ; không gửi QR, gói mời hoặc khóa riêng
cho người hỗ trợ. Nhãn Trực tiếp/Qua relay mô tả đường Tailcat, không phải
kết nối WireGuard công khai.

Cho phép thông báo VPN và chọn **Cho phép chạy nền** để mở thiết lập miễn
tiết kiệm pin của Android. Một VpnService foreground giữ VPN khi đóng giao
diện. Chính sách từng hãng vẫn có thể dừng app; **Buộc dừng** dừng VPN.

Phạm vi đã kiểm thử và giới hạn thiết bị thật:
[Báo cáo 1.5.4](lan-test-results-1.5.4.md). Hướng dẫn tổng quát:
[Truy cập LAN](lan-access.md). Build APK release theo [Tailcat](tailcat.md);
không commit khóa ký. Script `packaging/android/build-offline-lan-test.ps1`
chỉ tạo app TEST ký debug để phát triển, không phải gói release.
