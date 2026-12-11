# Truy cập LAN qua VPN20

## Trường hợp Windows Server và Android qua 4G/5G

Ví dụ đã được người dùng xác nhận truy cập bằng IP sau khi bổ sung tuyến:
Server `192.168.88.66`, máy đích `192.168.88.77`, mạng VPN `10.8.0.0/24`.
Đây là xác nhận của người dùng, không phải phép thử trên thiết bị của nhóm build.

1. Trên Server chạy `ipconfig`, tìm card Ethernet/Wi-Fi có IP `192.168.88.66`.
   Nếu Subnet Mask là `255.255.255.0`, mạng LAN là `192.168.88.0/24`.
   Không lấy địa chỉ adapter VPN `10.8.0.x`. Nếu mask khác, dùng CIDR đúng;
   để thử riêng hai máy mà không cần biết mask, có thể dùng hai tuyến
   `192.168.88.66/32, 192.168.88.77/32`.
2. Mở dashboard tại `http://192.168.88.66:51821` hoặc localhost trên Server.
   Vào **Cài đặt → Mạng VPN và LAN (AllowedIPs)**. Với mask /24, nhập:

   ```text
   10.8.0.0/24, 192.168.88.0/24
   ```

   Giữ mạng VPN thực tế của bạn nếu đã đổi khỏi `10.8.0.0/24`.
   Bản Server 1.5.3 có **Truy cập LAN → Tìm mạng LAN của Server**: kiểm tra
   IP/card, chọn **Thêm 192.168.88.0/24**, rồi bấm **Lưu cài đặt**.
   Không chọn nhầm adapter Docker/VM/VPN khác. Chức năng này chỉ gợi ý,
   không tự công khai mọi mạng hoặc thay đổi cấu hình trước khi lưu.
3. Cập nhật cả Server và Client lên 1.7.1, lưu mạng trên Server rồi bấm
   **Kết nối** trên Android/Windows/Linux/macOS để tải tuyến mới. Khóa, IP
   VPN và peer đã ghép được giữ; không cần mã mời mới. Tuyến chỉ cập nhật
   khi mở kết nối, không thay đổi giữa phiên đang chạy. Client giữ cấu hình
   gần nhất nếu Server cũ/chưa hỗ trợ; với Server cũ phải tạo mã mời mới.
   Màn hình nhập LAN bổ sung đã được bỏ trên tất cả Client.
4. Dùng địa chỉ IP và đúng cổng/giao thức của dịch vụ. Chỉ mở
   `http://192.168.88.77` nếu máy đó thực sự có web cổng 80; HTTPS hoặc cổng
   khác phải nhập đúng, ví dụ `https://192.168.88.77:8443`.
   Thư mục chia sẻ cần app Android hỗ trợ SMB, thêm Server `192.168.88.77`,
   tên share và tài khoản. RDP cần app Remote Desktop và dịch vụ RDP trên
   máy đích; Windows Home không có máy chủ Microsoft RDP tích hợp.
5. Sau khi cấu hình mới hoạt động, xóa/thu hồi peer cũ không còn sử dụng.
   Mã mời chỉ dùng một lần và hết hạn sau 10 phút.

Không cần mở cổng router, tài khoản Tailscale hay cài WireGuard riêng.
Mặc định Internet vẫn đi qua 4G/5G. Muốn dùng Internet của Server, tích
**Dùng Internet qua Server** rồi Kết nối trong Client. Cấu hình ghép gốc
giữ các tuyến VPN/LAN riêng; không nhập default route trong dashboard.

Nếu **Dùng Internet qua Server** bỏ tích: ứng dụng giữ các tuyến VPN/LAN,
không đặt DNS của Server và không giữ tuyến Internet `/0` hoặc cặp `/1`
của chế độ Internet cũ. Internet và DNS dùng mạng hiện tại của Client.
Ví dụ LAN thực tế `192.168.0.0/21` thì dùng đúng tuyến đó; không thay bằng
`192.168.88.0/24` chỉ vì thấy trong ví dụ. Dải `/21` này bao phủ
`192.168.0.0`–`192.168.7.255`.

## Máy Windows chuyển tiếp ra LAN thế nào?

Chế độ mặc định `VPN20_BACKEND=auto`, `VPN20_WINDOWS_NETWORK_MODE=auto`
dùng backend chuyển tiếp qua socket của máy chủ (`backend/networkMode=relay`).
Đây là bộ chuyển tiếp nội bộ trên Server, không phải VPS relay.
Kết nối TCP/UDP tới máy LAN sử dụng địa chỉ nguồn của Windows Server theo
bảng định tuyến, thông thường là `192.168.88.66`. Máy đích không cần route
trở về `10.8.0.0/24`, không cần NAT thủ công hoặc thay gateway router.

Nếu đã chủ động chọn `routed`/WireGuardNT thì khác: cần IP forwarding và
đường trả về subnet VPN hoặc NAT. Không tự tạo thêm WinNAT khi máy đang dùng
Hyper-V/Docker/ICS. Trước tiên kiểm tra `networkMode`, `networkWarning` và
`firewallError` trong `/api/status` hoặc trang tổng quan; cấu hình mặc định
không yêu cầu WinNAT. Giữ dữ liệu/khóa khi chỉnh cấu hình và khởi động lại.

## Khi vẫn không vào được

Kiểm tra theo thứ tự, giữ nguyên cấu hình đang hoạt động nếu không có lỗi:

1. **Server có tới được đích không?** Chạy PowerShell trên Server, dùng đúng
   cổng dịch vụ (ví dụ web, SMB, RDP dưới đây; không phải mọi máy mở cả ba):

   ```powershell
   Test-NetConnection 192.168.88.77 -Port 80
   Test-NetConnection 192.168.88.77 -Port 445
   Test-NetConnection 192.168.88.77 -Port 3389
   ```

   Nếu cổng cần dùng trả `TcpTestSucceeded: False`, sửa dịch vụ, firewall,
   VLAN/client isolation hoặc tuyến trên LAN trước. Tắt toàn bộ firewall
   không phải bước cần thiết. Chỉ cho phép dịch vụ cần dùng từ Server/LAN
   tương ứng trên **máy đích**, không forward dịch vụ ra Internet.
2. **Server tới được, Android không tới được:** kiểm tra đã lưu LAN trước
   khi tạo mã mời và đang chọn đúng hồ sơ Server trong app. Với hồ sơ thiếu
   tuyến, tạo mã mời mới sau khi lưu LAN. Mở đúng IP/cổng bằng app dịch vụ;
   phải nhận dữ liệu thực, nhãn Đã kết nối chưa đủ chứng minh LAN dùng được.
   [Hướng dẫn Android chi tiết](android-lan-recovery.md). So sánh tên thiết
   bị/IP VPN để tránh xem nhầm peer cũ. Thử bằng IP trước tên máy.
3. **Vào được Server nhưng không tới máy khác:** kiểm tra máy đích chấp nhận
   kết nối từ `192.168.88.66`, các LAN/VLAN có định tuyến và Server chọn đúng
   card LAN. Biến `VPN20_EGRESS_INTERFACE` nếu được đặt sẽ ràng buộc card ra;
   không đặt tên card Internet riêng nếu muốn tới LAN trên card khác.
4. **IP được nhưng tên không được:** đó là phân giải tên, không phải mất
   tunnel. Tên như `NAS`, `PC-OFFICE`, `.local` không tự chuyển từ mạng 4G
   vào LAN. Bản Client hiện tại nên thêm dịch vụ bằng IP cố định hoặc DHCP
   reservation. Chế độ Internet nhận DNS từ gói ghép; DNS đó cần phân giải
   được tên nội bộ nếu muốn dùng tên máy. Split tunnel giữ DNS mạng Client.
5. **Ping không được nhưng web/SMB được:** máy đích hoặc backend có thể hạn
   chế ICMP. Kiểm tra đúng cổng TCP/UDP của dịch vụ thay vì chỉ dựa vào ping.
6. **Chuyển từ 4G sang Wi-Fi rồi lỗi:** kiểm tra Wi-Fi phía Client có trùng
   `192.168.88.0/24` không. Nếu trùng, thử 4G để xác nhận. Cách bền vững là
   đổi một dải LAN; tuyến host `/32` chỉ phù hợp cho các máy cụ thể và không
   giải quyết mọi trường hợp trùng địa chỉ.

## Có giống 100% máy cắm trong LAN không?

VPN20 dùng WireGuard nội bộ vận chuyển IP (L3), không bridge Ethernet (L2).
Có thể dùng các dịch vụ IP mà Server tới được: NAS/SMB, RDP, web, camera,
cơ sở dữ liệu, ứng dụng TCP/UDP; vẫn cần quyền/tài khoản và firewall dịch vụ.
Không có cam kết mọi giao thức hoặc mọi ứng dụng đều tương thích.

Không tự chuyển DHCP, ARP, broadcast dò máy, NetBIOS, mDNS/SSDP hoặc mọi
multicast giữa LAN và Client. Vì vậy danh sách Network trong Windows,
tự dò máy in và một số phần mềm chỉ tìm thiết bị cùng subnet có thể không
hiện. Thêm thiết bị bằng IP trong ứng dụng là cách dùng hiện tại. Muốn
trong suốt cả Ethernet cần kiến trúc L2 hoặc gateway discovery riêng;
không thể đạt được chỉ bằng thêm AllowedIPs và chưa có trong bản này.
Xem [mô hình IP của WireGuard](https://www.wireguard.com/#conceptual-overview).

Tắt Cô lập thiết bị chỉ khi cần các **peer VPN** liên lạc với nhau; tùy chọn
này không thay thế tuyến LAN. Thu hồi/tắt/xóa peer vẫn thu hồi cả danh tính
Tailcat và WireGuard tương ứng.

## Linux/Docker và nhiều card mạng

Cần IP forwarding và NAT hoặc route trả về. Từ 1.5.3, NAT cho đích LAN riêng
được áp dụng theo card ra thực tế, kể cả khi card LAN khác card Internet mặc
định; không NAT peer-to-peer trên tunnel. Tường lửa khác trên host vẫn có thể
chặn FORWARD; quy tắc ACCEPT của VPN20 không vô hiệu hóa các chain DROP khác.
Docker bridge có thể chỉ phát hiện được subnet container; nhập subnet LAN
thật bằng tay và kiểm tra container/host có tới được đích. Không publish
cổng WireGuard ra router để sửa việc này.

## Đường LAN bị khựng hoặc rất chậm

Cập nhật **cả Server và Client lên 1.7.1**. Bản này giữ sửa lỗi từ 1.5.3: bộ ghép gói đầy
khi mất mảnh: trước đây 16 gói thiếu mảnh có thể làm rơi cả gói mới/ACK TCP
trong tối đa 5 giây. Đồng thời bỏ SQLite khỏi đường xử lý từng gói và tăng
buffer UDP loopback. Đã tái hiện bằng kiểm thử mất mảnh và truyền 5,6 MB.
Đây không phải cam kết tốc độ trên mọi mạng di động hoặc DERP công cộng.

Nếu tuyến LAN hiện đã đúng, nâng cấp giữ cấu hình và không cần ghép lại.
Nếu vẫn chậm, ghi trạng thái Trực tiếp/Qua relay, dịch vụ/cổng, tốc độ từ LAN
trên chính Server và qua VPN. Chỉ đo dịch vụ LAN: speedtest Internet trên
điện thoại vẫn đo 4G/5G trong split tunnel. Tốc độ còn phụ thuộc upload Server,
4G/5G, độ trễ/mất gói và tuyến DERP. Không hạ MTU tùy tiện dưới 1280.
