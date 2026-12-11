# Chính sách kết nối Client VPN20

Android, Windows, Linux và macOS cùng dùng cầu UDP Go trong `mobile` và
Tailcat đã ghim phiên bản. Các Client áp dụng chung bốn nguyên tắc:

1. Tự tìm đường Tailcat trực tiếp qua IPv4/IPv6 nếu mạng hai đầu hỗ trợ.
2. Tiếp tục thăm dò khi đang qua relay để có thể nâng lên trực tiếp; tìm
   lại đường khi mạng vật lý thay đổi.
3. Giữ DERP cho thiết lập kết nối và dự phòng khi không xuyên NAT được.
4. Hiển thị đường mà phép thăm dò xác thực trả về; không suy ra Trực tiếp
   từ việc mở được socket hoặc có cấu hình VPN.

## Đường thực thi chung

`mobile.Session.Path()` gọi `tailcat.Client.DiscoPing`. API này gửi thêm
TSMP để kích hoạt khám phá endpoint và trả về endpoint UDP hoặc DERP
region thực tế. `direct` chỉ được trả khi có endpoint; `relay` khi phép
thăm dò trả DERP region. Lỗi/timeout trả trạng thái đang khôi phục, không
gán nhãn trực tiếp.

| Client | Thăm dò và phục hồi |
|---|---|
| Android | `VPN20Service.maintain`, callback mạng vật lý, `Session.Path()` |
| Windows | `bridgeLoop`, `Session.Path()`, tạo lại phiên sau lỗi đường truyền |
| Linux/macOS | `clientapp.maintain`, `Session.Path()`, tạo lại phiên sau lỗi |

Các vòng duy trì tiếp tục chạy cả khi đường hiện tại là relay. Tailcat
phụ trách UDP/STUN, trao đổi endpoint và chọn đường; bật Internet qua
Server chỉ thay phạm vi route/DNS, không ép đường relay hay trực tiếp.
Từ APK 1.8.2, danh sách IPv4/IPv6 được lấy từ mạng vật lý Android, gồm
xử lý nguồn IPv4 cho mạng 464XLAT, thay cho suy đoán từ route mặc định.

Các cơ chế trên đã có trong cầu dùng chung và được giữ trong APK 1.8.3;
bản 1.8.3 thay giao diện Android, không đổi giao thức hay vô hiệu relay.
Các Client máy tính 1.8.0 tiếp tục tương thích. Trực tiếp là đường
Tailcat; WireGuard của VPN20 vẫn ở bên trong, không công khai endpoint
WireGuard hoặc dashboard.

## Giới hạn

Khả năng trực tiếp phụ thuộc UDP, IPv6, NAT và firewall ở cả hai đầu.
Không thể bảo đảm mọi kết nối 4G/5G hoặc CGNAT đều trực tiếp bằng một
tùy chọn phần mềm. Giữ relay giúp Client còn kết nối khi mạng không cho
đường trực tiếp hoặc khi đường đó mất. Mạng điện thoại thật của người
dùng vẫn cần xác nhận riêng; kết quả giả lập không chứng minh ping thực tế.
