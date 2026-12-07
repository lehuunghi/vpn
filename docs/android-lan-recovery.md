# Android 1.6.1: thêm mạng LAN và kiểm tra dịch vụ

Cài [APK release ARM64 1.6.1](https://github.com/lehuunghi/vpn/releases/download/v1.6.1/VPN20-Client-1.6.1-android-arm64.apk)
đè lên APK release 1.5.1–1.6.0 hoặc 1.6.1-preview.1. Cùng khóa ký nên cấu hình được giữ. Nếu đã
cài app có tên VPN20 Client TEST, đó là package riêng: dùng app release và
mã mời mới; không sao chép khóa riêng giữa hai app.

## Trường hợp Server 192.168.88.66, máy LAN 192.168.88.77

1. Cập nhật Server lên 1.6.1 và giữ thư mục dữ liệu. Từ chính Server, kiểm
   tra dịch vụ đích trên `192.168.88.77` dùng được. Không cần mở cổng router.
2. Trong dashboard, lưu `192.168.88.0/24` ở các mạng LAN nếu subnet mask
   thực tế là 255.255.255.0. Thiết bị ghép mới sẽ nhận tuyến này.
3. Với Android đã ghép, mở **Mạng LAN**, xem tuyến hiện có, nhập
   `192.168.88.0/24` rồi bấm **Lưu LAN và kết nối lại**. Có thể dùng
   `192.168.88.77/32` để chỉ thử máy đích. Không cần tạo peer mới để thêm LAN.
4. Trong **Kiểm tra qua VPN**, nhập `192.168.88.77` và một cổng có dịch vụ
   thực sự. Với web HTTP, nhập đúng cổng và bật kiểm tra HTTP. Với HTTPS 443,
   SMB 445 hoặc RDP 3389, tắt HTTP, rồi mở dịch vụ bằng ứng dụng tương ứng.
5. Mặc định Internet và IP công khai vẫn của 4G/5G. Muốn dùng Internet
   của Server, tích **Dùng Internet qua Server** rồi bấm **Kết nối**. Bỏ
   tích rồi Kết nối để trở về chỉ VPN/LAN. Lựa chọn lưu cho lần sau.

Khi bật Internet, DNS ứng dụng dùng DNS Server cấp hoặc DNS IPv4 dự phòng
cho profile cũ. Nếu Server chưa cấp IPv6 thì dùng Internet IPv4; IPv6 không
đi trực tiếp qua mạng điện thoại. Đây không phải kill-switch: khi ngắt VPN,
Internet trở lại mạng hiện tại. Không cần ghép lại chỉ để đổi chế độ.

Người dùng đã xác nhận APK 1.6.1-preview.1 truy cập LAN được trên điện thoại.
Server 1.6.1 sửa thêm lỗi nhiều lần đổi mạng làm hết chỗ cho phiên UDP:
phiên mới thay phiên cũ, giữ khóa/peer/IP. Cần cập nhật cả Server và APK.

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

## Chuyển app rồi hiện Chờ WireGuard bắt tay

Bản 1.6.1 sửa tích hợp socket: Tailcat upstream tắt netns vì không tự tạo
VPN hệ thống; VPN20 bật bảo vệ cho mọi lần chọn vùng, khởi tạo và kết nối
lại. UDP/STUN, DERP và DNS/HTTPS điều khiển phải dùng mạng thật, không bị
đưa ngược vào VPN. App chọn một mạng nền đang hoạt động; thay đổi của mạng
không được dùng không tự phá phiên hiện hành.

Dịch vụ giữ CPU bằng lease có giới hạn trong khi VPN được yêu cầu, kể cả
màn hình tắt. Ngắt hoặc thu hồi quyền giải phóng lease. Điều này có thể
tăng sử dụng pin. Khi đổi mạng hoặc bắt tay cũ hết hạn, app chủ động yêu
cầu bắt tay; nếu đường Tailcat còn tốt nhưng WireGuard không hồi phục,
tái tạo cầu UDP và WireGuard với cùng khóa/tuyến, không tự tạo peer mới.
Khi tuyến vẫn đúng, giữ nguyên interface VPN của Android trong lúc phục
hồi để tránh khoảng trống định tuyến. Chỉ báo Đã kết nối khi Android đã
áp dụng IP và đủ tuyến của profile. Thay đổi mạng LAN sẽ tạo lại interface
để áp dụng tuyến mới.

Để Android tự khôi phục dịch vụ, ghép trước rồi bấm **Thiết lập VPN luôn
bật** → chọn VPN20/bánh răng → bật **VPN luôn bật**. Không bật **Chặn kết
nối không qua VPN** khi vẫn muốn Internet đi ngoài VPN trong split tunnel.
Khi VPN luôn bật đang hoạt động, muốn Ngắt phải tắt tùy chọn đó trong cài
đặt Android trước. Thêm VPN20 vào mục Pin không hạn chế/tự khởi động của
hãng nếu có. Không thể bảo đảm 100% khi mất sóng, mất Internet, Buộc dừng
hoặc chính sách hệ thống/OEM chặn tiến trình.

Chưa có dữ liệu trên điện thoại thật để kết luận đây là nguyên nhân duy
nhất của lỗi người dùng. CI đã qua 5 cấu hình giả lập API 35/36/37 với
trang nhớ 4 KB/16 KB: đưa app ra nền, mở app khác, tắt màn hình/Doze 190
giây rồi truyền lại LAN và kết nối lại; xem báo cáo bên dưới.

Phạm vi đã kiểm thử và giới hạn thiết bị thật:
[Báo cáo 1.6.1](lan-test-results-1.6.1.md). Hướng dẫn tổng quát:
[Truy cập LAN](lan-access.md). Build APK release theo [Tailcat](tailcat.md);
không commit khóa ký. Script `packaging/android/build-offline-lan-test.ps1`
chỉ tạo app TEST ký debug để phát triển, không phải gói release.
