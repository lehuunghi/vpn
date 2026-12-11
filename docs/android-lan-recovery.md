# Android 1.8.0: nhiều Server, LAN và Internet

Cài đè [APK release ARM64 1.8.0](https://github.com/lehuunghi/vpn/releases/download/v1.8.0/VPN20-Client-1.8.0-android-arm64.apk)
lên bản release cũ hoặc preview đã ký cùng chứng thư. Cấu hình được giữ;
profile cũ chuyển thành **Server hiện có**. App TEST/debug là package hoặc
chữ ký khác, cần dùng app release và ghép riêng.

## Thêm và chọn Server

1. Trong dashboard Server, lưu các mạng VPN/LAN cần truy cập trước khi tạo
   mã mời. Ví dụ Server `192.168.88.66`, máy LAN `192.168.88.77`, mask
   `255.255.255.0`: giữ mạng VPN và thêm `192.168.88.0/24`.
2. **Thiết bị → Thêm thiết bị**: tạo mã mời một lần, có hạn 10 phút.
3. Trong Android, **+ Thêm server** → đặt tên → **Quét QR** hoặc **Gói mời**.
   Cho phép camera để quét. Khóa riêng tạo và lưu trên điện thoại.
4. Chọn Server trong danh sách, bấm **Kết nối**, cấp quyền VPN khi Android hỏi.
   Thêm Server chỉ lưu hồ sơ; chọn Server chỉ đổi lựa chọn. Bấm Kết nối mới
   chuyển VPN, tuyến mạng và DNS sang Server đã chọn.
5. Mở dịch vụ thật bằng IP và đúng cổng, ví dụ `http://192.168.88.77:8080`.
   SMB/RDP/camera dùng app tương ứng, tài khoản và cổng đang mở trên máy đích.

Mỗi Server lưu riêng khóa, LAN, DNS và tùy chọn Internet. Có thể thêm nhiều
Server, chỉ kết nối một Server tại một thời điểm. Khôi phục tự động dùng
Server đã kết nối thành công gần nhất, kể cả khi bạn vừa chọn Server khác.

Nút **Xóa** ở từng hồ sơ yêu cầu xác nhận. Xóa Server đang dùng ngắt VPN
và xóa lựa chọn tự phục hồi, không tự kết nối Server khác. Xóa Server khác
giữ phiên đang chạy. Nếu Android bật VPN luôn bật, tắt trong cài đặt VPN
trước khi xóa Server đang dùng. Thu hồi thiết bị từ xa tại dashboard Server.

Giao diện 1.8.0 đã bỏ khối LAN/chẩn đoán; các tuyến bổ sung lưu từ bản cũ vẫn
được giữ. Khi Server cũng từ 1.8.0 trở lên, lưu LAN đúng trên dashboard rồi
bấm Kết nối trong app để cập nhật tuyến, giữ nguyên khóa và hồ sơ đã ghép.
Với Server cũ, cần mã mời mới. Xem [chế độ chỉ LAN](split-tunnel.md).

## Dùng Internet của Server

Chọn Server, tích **Dùng Internet qua Server** rồi bấm **Kết nối**. Các lần
sau lựa chọn được nhớ cho Server đó. Bỏ tích rồi Kết nối để chỉ VPN/LAN;
Internet và IP công khai khi đó tiếp tục dùng 4G/5G hoặc Wi-Fi hiện tại.
Không cần ghép lại để đổi chế độ.

Khi bật, ứng dụng dùng DNS Server cấp hoặc DNS IPv4 dự phòng. Server cần có
Internet hoạt động. Nếu Server chưa cấp IPv6 thì dùng Internet IPv4, giữ
IPv6 trong tunnel để không đi Internet IPv6 trực tiếp qua mạng điện thoại.
Khi ngắt VPN, Internet trở lại mạng hiện tại; đây không phải kill-switch.

Cập nhật **Server trước, sau đó APK** lên 1.8.0: bản Server này sửa lỗi giữ
phiên UDP cũ làm kẹt bắt tay sau nhiều lần đổi mạng. Dữ liệu, khóa và IP của
Server được giữ qua nâng cấp.

## Duy trì kết nối nền

Bấm **⋮** ở góc trên bên phải → **Kết nối nền** → **Cho phép chạy nền**, cho phép thông báo
và miễn tối ưu pin. Đặt Pin của VPN20 thành **Không hạn chế** và cho phép tự
khởi động trong cài đặt của hãng nếu có. Dịch vụ VPN foreground tiếp tục
hoạt động khi đóng giao diện; nút **Ngắt kết nối** dùng để tắt VPN.

Có thể chọn **Thiết lập VPN luôn bật** → VPN20 → bật **VPN luôn bật** trong
cài đặt Android. Khi dùng split tunnel, giữ **Chặn kết nối không qua VPN**
tắt để Internet tiếp tục dùng mạng điện thoại. Muốn ngắt VPN khi Always-on
đang bật, tắt tùy chọn đó trong cài đặt Android trước.

App phục hồi Tailcat/WireGuard khi đổi mạng, giữ TUN khi tuyến vẫn đúng và
chỉ báo Đã kết nối sau khi bắt tay và tuyến Android sẵn sàng. Giữ CPU có thể
tăng dùng pin. Mất mạng, Buộc dừng hoặc chính sách OEM vẫn có thể dừng VPN;
không bảo đảm kết nối 100% trong các tình huống đó.

## Nếu không truy cập được LAN

Kiểm tra từ chính Server tới dịch vụ đích trước. Nếu được, xác nhận đã lưu
đúng CIDR trước khi tạo mã mời, tránh LAN Client trùng LAN Server, và kiểm
tra firewall máy đích chấp nhận nguồn Server. Không cần mở port router.
Trạng thái Qua relay mô tả đường Tailcat, chưa chứng minh dịch vụ LAN đã trả
dữ liệu. IP truy cập được nhưng tên máy không được cần xử lý DNS riêng;
VPN20 không tự chuyển broadcast khám phá máy trong LAN.

Người dùng đã xác nhận preview truy cập LAN trên điện thoại. Phạm vi Internet,
đổi mạng và kiểm thử tự động của bản cuối được ghi riêng trong
[báo cáo 1.8.0](validation-1.8.0.md). Xem thêm [truy cập LAN](lan-access.md)
và [build APK release](tailcat.md). Không gửi QR, gói mời hoặc khóa riêng khi báo lỗi.

## Đối chiếu tốc độ Android

Đo trên cùng điện thoại, cùng mạng và cùng máy chủ Speedtest: tắt VPN để lấy
mốc, rồi bật **Dùng Internet qua Server** và kết nối để đo lại. Ghi Trực tiếp
hay Qua relay, tải xuống và tải lên. Kết quả Windows trên một mạng khác không
đủ để kết luận chênh lệch do Android; đường tới DERP và chất lượng mạng khác nhau.

Khi bỏ tích Internet qua Server, Speedtest và kiểm tra IP Internet đo mạng
hiện tại của điện thoại. Muốn đo VPN ở chế độ này, tải một tệp hoặc dùng dịch
vụ đo thực sự nằm trong LAN của Server, rồi so với truy cập tại chỗ. Tốc độ
Internet từ Server tới Client còn phụ thuộc băng thông tải lên của Server,
đường truyền của Client và đường relay; chỉ số tải xuống 400 Mbps của Server
chưa xác nhận các đoạn còn lại.

1.8.0 giảm cấp phát bộ nhớ ở cầu UDP. [Báo cáo kiểm thử](validation-1.8.0.md)
ghi rõ số đo thư viện, số đo giả lập và phần chưa thử trên điện thoại thật;
không dùng các số đo đó để cam kết tốc độ 4G/5G.
