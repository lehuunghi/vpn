# Android: cập nhật tuyến LAN và kiểm tra dữ liệu

Bản vá cục bộ sau 1.5.3, chưa phát hành chính thức. Người dùng xác nhận Server
192.168.88.66 vào được máy LAN 192.168.88.77, nhưng Android qua 4G/5G báo
Đã kết nối · Qua relay mà không dùng được dịch vụ. Chưa đo trực tiếp mạng đó.

## Thay đổi APK

- Hiển thị các tuyến thực sự trong cấu hình APK. Thêm mạng LAN riêng ngay
  trên thiết bị, lưu trong Vault mã hóa, kết nối lại với cùng khóa/peer.
- Cùng cấu hình sau bổ sung dùng cho cả VpnService.addRoute và WireGuard
  AllowedIPs; chỉ đổi một lớp sẽ vẫn không chuyển được gói vào peer.
- Giữ nguyên cấu hình gốc, danh tính, khóa và split tunnel. Chỉ cho thêm
  IPv4 riêng RFC1918, tối đa 8 CIDR; cấm default route và mạng Internet.
  Server và firewall vẫn quyết định khả năng truy cập đích.
- Cho ghép lại khi VPN đang bật. Chỉ lưu cấu hình mới rồi dừng tunnel cũ
  sau khi ghép/kiểm tra thành công; ghép thất bại giữ cấu hình cũ.
- Chặn tác vụ kết nối cũ tiếp tục sau một yêu cầu Ngắt/Kết nối mới hơn.
- Kiểm tra LAN gắn socket vào Network VPN có IP khớp profile, không dựa vào
  một kết nối lén đi ra Wi-Fi. Kiểm tra tuyến trước khi kết nối.
- Phân biệt TCP mở với dịch vụ có trả dữ liệu: Windows relay có thể hoàn tất
  handshake TCP trước khi dial LAN. HTTP phải nhận status line hợp lệ mới
  báo dịch vụ có trả dữ liệu. Không đọc/ghi log khóa, mã mời hay profile.

## Dùng APK TEST

APK ký debug, tên **VPN20 Client TEST**, package `vn.com.tn20.vpn20.test`,
versionCode 5/versionName 1.5.4-test; cài song song với bản release 1.5.3.
Không gỡ bản cũ. Profile/khóa của hai app tách riêng. Ngắt VPN bản cũ trước
khi thử, rồi tạo **mã mời mới riêng** trên Server và quét bằng app TEST.
Không dùng lại mã đã ghép cho app/Windows khác. Server 1.5.3 tương thích.

Kéo xuống **Mạng LAN**, nhập `192.168.88.0/24` nếu mask LAN là
255.255.255.0, hoặc `192.168.88.77/32` để thử riêng máy đích. Bấm
**Lưu LAN và kết nối lại**. Không cần tạo lại peer chỉ để thêm tuyến này.
Không nhập `0.0.0.0/0`; Internet vẫn dùng 4G/5G.

Trong **Kiểm tra qua VPN**:

1. Có thể thử IP Server `192.168.88.66`, cổng `51821`, bật HTTP nếu dashboard
   dùng cổng HTTP mặc định. Nhận phản hồi chứng minh có dữ liệu tới Server,
   chưa chứng minh máy LAN khác truy cập được.
2. Thử `192.168.88.77` với **một cổng thực sự có dịch vụ**, ví dụ HTTP 80.
   Nếu HTTPS 443, SMB 445 hoặc RDP 3389, tắt kiểm tra HTTP và thử dịch vụ
   bằng app tương ứng sau đó. TCP mở riêng lẻ chưa chứng minh dịch vụ dùng được.
3. Cổng trong ô kiểm tra không giới hạn VPN. Mọi cổng TCP/UDP vẫn đi theo
   tuyến LAN đã cấu hình; không cần thêm port forwarding trên router.
4. Nếu Server có HTTP phản hồi nhưng máy .77 không có dữ liệu, kiểm tra
   chuyển tiếp, card ra, quyền tiến trình dịch vụ và firewall máy đích.
   Việc browser của quản trị viên truy cập được chưa chứng minh tiến trình
   dịch vụ LocalSystem cũng tới được cùng đích.

## Kiểm thử và giới hạn

Đã chạy JVM unit test CIDR: thêm LAN, host /32, mask, chuẩn hóa/deduplicate,
từ chối tuyến Internet và đầu vào sai. Đã build APK và APK instrumentation.
Kiểm chữ ký debug, package/launch activity, ARM64 và ELF/ZIP alignment 16 KB.
Giữ thư viện native từ AAR đã dùng cho 1.5.3, không sửa giao thức Tailcat.

Instrumentation mới kiểm cả route Android/WireGuard và giữ khóa; luồng LAN
CI bắt đầu chỉ có tuyến VPN, bổ sung LAN trong app rồi truyền echo và kiểm
HTTP trả dữ liệu, với fixture từ chối kết nối đi ngoài VPN. Các kiểm tra này
mới được biên dịch, **chưa chạy trên giả lập/điện thoại cho bản vá này**.
Chưa xác nhận lỗi trên mạng 4G của người dùng đã hết. Không coi handshake
hoặc nhãn Qua relay là xác minh truy cập LAN đầu cuối.

Chưa ký/phát hành cập nhật release. Bước ngoài sandbox đang bị chặn do
automatic approval review báo workspace hết credits ở lượt kiểm thử trước;
không truy cập khóa release hay bỏ qua bước duyệt. Bản TEST cài song song
cho phép giữ nguyên dữ liệu cũ trong lúc kiểm tra.

Build lại bằng `packaging/android/build-offline-lan-test.ps1` với Go, JDK 21,
SDK/build-tools 35, Gradle cache và `android/app/libs/tailcat.aar` đã chuẩn bị.
Nếu thiếu AAR, dùng quy trình `packaging/android/build.ps1` để tạo từ Go nguồn
đã ghim trước. Không đưa khóa ký vào Git.
