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

## Windows, Linux và macOS: ưu tiên trực tiếp

Đã đối chiếu mã các vòng duy trì với tag `v1.8.0`: `mobile/mobile.go`,
`cmd/vpn20-client/main_windows.go`, `internal/clientapp/app_unix.go`
và `third_party/tailcat/tailcat.go` không thay đổi. Cơ chế ưu tiên
trực tiếp đã nằm trong các bản Client máy tính 1.8.0; không cần một
bản cài mới chỉ để bật cơ chế này.

Luồng hoạt động:

1. Hai đầu kết nối ra DERP để xác thực, tìm nhau và trao đổi endpoint.
2. Tailcat thử UDP trực tiếp qua IPv4/IPv6. Khi đường trực tiếp được
   xác nhận, thư viện ưu tiên gửi dữ liệu qua đường đó.
3. Khi chưa có đường trực tiếp, hoặc đường đó mất, DERP chở dữ liệu
   dự phòng. Trong lúc này Client vẫn thăm dò để nâng lại lên trực tiếp.
4. Nhãn Trực tiếp/Qua relay lấy từ kết quả `DiscoPing`; lỗi thăm dò
   chuyển sang trạng thái khôi phục. Vòng Windows chờ 5 giây giữa các
   lượt; Linux/macOS duy trì theo ticker 5 giây.

"Ưu tiên trực tiếp" không có nghĩa bỏ DERP trong giai đoạn thiết lập
hoặc trì hoãn một kết nối relay đang dùng được để đợi trực tiếp vô hạn.
Thay đổi cách trì hoãn đó không giúp vượt NAT cứng và sẽ làm thiết bị
kết nối chậm hơn khi mạng buộc phải dùng relay.

## Không có IP public riêng có dùng được không?

**Có**, nếu hai đầu vẫn ra Internet và truy cập được DERP. Không cần
IP public cố định hay IP public riêng trên Client hoặc Server; không
cần khai báo port forwarding trên router. IP public của nhà mạng có
thể được chia sẻ qua NAT/CGNAT. Khả năng kết nối VPN và khả năng đi
trực tiếp là hai điều kiện khác nhau:

| Mạng hai đầu | Khả năng đi trực tiếp |
|---|---|
| Cùng LAN, firewall cho phép UDP giữa hai máy | Có thể dùng endpoint LAN trực tiếp |
| Khác mạng, NAT cho phép xuyên UDP | Có thể trực tiếp dù máy dùng IP private |
| Có IPv6 định tuyến được và firewall cho phép UDP hai chiều | Có thể trực tiếp qua IPv6 dù IPv4 sau CGNAT |
| NAT cứng ở cả hai đầu hoặc mạng chặn UDP | Có thể cần DERP; không bảo đảm trực tiếp |
| Không ra Internet và hai đầu không có đường LAN tới nhau | Không thể thiết lập kết nối chỉ bằng phần mềm |

CGNAT không tự động đồng nghĩa phải relay: còn phụ thuộc cách NAT ánh
xạ cổng, firewall và IPv6 của cả hai đầu. Kể cả Server có IP public,
đường trực tiếp vẫn có thể bị chặn bởi firewall hoặc mạng Client.

Tham khảo cơ chế data plane của Tailscale mà Tailcat sử dụng:
[các loại kết nối](https://tailscale.com/docs/reference/connection-types)
và [NAT cứng](https://tailscale.com/docs/reference/troubleshooting/network-configuration/hard-nat-issues).
VPN20 dùng thư viện Tailcat, không yêu cầu đăng nhập ứng dụng Tailscale.

## Giới hạn

Khả năng trực tiếp phụ thuộc UDP, IPv6, NAT và firewall ở cả hai đầu.
Không thể bảo đảm mọi kết nối 4G/5G hoặc CGNAT đều trực tiếp bằng một
tùy chọn phần mềm. Giữ relay giúp Client còn kết nối khi mạng không cho
đường trực tiếp hoặc khi đường đó mất. Mạng điện thoại thật của người
dùng vẫn cần xác nhận riêng; kết quả giả lập không chứng minh ping thực tế.
