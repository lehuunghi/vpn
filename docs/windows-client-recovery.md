# Windows Client 1.8.0: ghép lại và khay hệ thống

Cài [Windows Client x64 1.8.0](https://github.com/lehuunghi/vpn/releases/download/v1.8.0/VPN20-Client-1.8.0-windows-x64-setup.exe)
đè vào thư mục đang dùng. Cập nhật Server bằng bộ cài Server cùng phiên bản.
Giữ dữ liệu `%ProgramData%\VPN20` và `%ProgramData%\VPN20Client`.

## Nhiều Server

Chọn **Thêm server**, mở gói mời mới rồi nhập tên Server để phân biệt trong
danh sách. Để trống sẽ đặt tên tự động; Hủy chưa dùng mã mời. Các Server đã
ghép được giữ lại. Tên chỉ lưu trên Client này.
Chọn Server trong danh sách rồi **Kết nối** để chuyển phiên. Chỉ chọn Server
không ngắt VPN đang chạy. Mỗi hồ sơ giữ riêng khóa, LAN và tùy chọn Internet.
Nâng cấp giữ cấu hình cũ thành **Server hiện có**, cùng bản sao DPAPI phục hồi.
Tự khởi động dùng Server đã kết nối thành công gần nhất.

## Internet qua Server và mạng LAN

Mặc định chỉ VPN/LAN qua Server; IP Internet vẫn của mạng Client. Muốn dùng
Internet của Server, tích **Dùng Internet qua Server** rồi bấm **Kết nối**.
DNS dùng cấu hình do Server cấp, hoặc DNS IPv4 dự phòng nếu ghép từ bản cũ.
Bỏ tích rồi Kết nối để trở lại chế độ chỉ LAN. Giữ nguyên khóa/peer và
cấu hình ghép gốc; tùy chọn được lưu cho các lần kết nối sau.

LAN được cấu hình trên Server trước khi ghép, ví dụ `192.168.88.0/24`.
Client đã bỏ mục LAN bổ sung và cờ `--lan`. Tuyến lưu từ bản cũ vẫn được
giữ. Muốn nhận tuyến mới, cập nhật cả hai đầu lên 1.8.0, lưu trên Server rồi
bấm Kết nối trong Client. Với Server cũ cần mã mời mới. Xem [chế độ chỉ LAN](split-tunnel.md).
Tránh trùng subnet hai đầu; máy đích cần có dịch vụ và firewall cho phép
nguồn Server `192.168.88.66`.

Chọn hồ sơ rồi **Xóa server** để xóa trên máy này sau khi xác nhận. Xóa hồ
sơ đang dùng ngắt VPN, không tự chọn Server khác để kết nối. Xóa hồ sơ
không hoạt động giữ phiên hiện tại. Thu hồi peer từ xa tại dashboard Server.

Trong chế độ Internet qua Server, cả hai họ IPv4/IPv6 đều có tuyến VPN.
Nếu Server chưa cấp IPv6, Client không dùng Internet IPv6 trực tiếp mà dùng
IPv4. Server có IPv6 cần có đường ra và cấu hình IPv6 phù hợp. Đây không
phải chế độ kill-switch: khi ngắt VPN hoặc dịch vụ tunnel dừng, Internet
thông thường trở về mạng hiện tại. Các kết nối LAN ngay trên mạng Client
có tuyến cụ thể hơn vẫn có thể đi trực tiếp.

## Bật hoặc tắt khởi động cùng Windows

Ô **Khởi động cùng Windows và tự kết nối** áp dụng ngay, không cần bấm
Kết nối và không dừng phiên VPN hiện hành:

- Bật: dịch vụ tự kết nối khi Windows khởi động, không cần mở app. Giao
  diện xuống khay khi tài khoản quản trị đã bật tùy chọn này đăng nhập.
- Tắt: bỏ tự khởi động dịch vụ/tunnel và tác vụ mở giao diện. Sau khi
  khởi động lại máy, mở shortcut rồi Kết nối thủ công khi cần.
- **Ngắt kết nối** dừng phiên hiện tại. Nếu vẫn bật tự khởi động, lần
  khởi động máy tiếp theo sẽ tự kết nối lại. Muốn giữ tắt qua reboot,
  bỏ tích tùy chọn khởi động.
- Nâng cấp/repair giữ lựa chọn bật/tắt. Gỡ app xóa tác vụ khởi động của
  VPN20, giữ dữ liệu và khóa để cài lại. Không thay tác vụ của chương trình khác.

Lệnh PowerShell Administrator tương ứng:

```powershell
& "$env:ProgramFiles\VPN20Client\vpn20-client.exe" connect --internet=true
& "$env:ProgramFiles\VPN20Client\vpn20-client.exe" connect --internet=false
& "$env:ProgramFiles\VPN20Client\vpn20-client.exe" autostart false
& "$env:ProgramFiles\VPN20Client\vpn20-client.exe" autostart true
```

Lệnh `connect` không có cờ giữ các tùy chọn đã lưu. JSON `status` bổ sung
`internetViaServer`, `routes` và `autoStart` để đối chiếu;
không xuất profile, mã mời hoặc khóa riêng.

## Khi bản 1.5.3 chỉ báo Đang kết nối lại

1. Mở shortcut **VPN20 Client**, cho phép UAC. Shortcut trỏ tới giao diện
   `vpn20-client-ui.exe`; không mở CLI hoặc shortcut PowerShell cũ.
2. Trên Server, tạo một mã mời mới cho thiết bị. Chọn **Thêm server** trong
   Client, mở gói mời JSON đó. Không dùng mã đã ghép cho Android/thiết bị khác.
3. Bấm **Kết nối**. Client nạp lại cấu hình và danh tính mới. Chỉ thu hồi peer
   cũ sau khi kết nối mới truyền dữ liệu thành công.
4. Thử dịch vụ LAN bằng IP/cổng thực. Nếu đã kết nối nhưng LAN không tới,
   kiểm tra tuyến trong cấu hình Server trước khi ghép, đường ra LAN của
   Server và firewall đích. Tránh trùng subnet giữa Client và Server.

Mã mời sai, hết hạn hoặc đã dùng không thay cấu hình cũ. Cấu hình tunnel
được giữ trong profile DPAPI; ghi tạm rồi đổi tên và phục hồi cấu hình cũ
nếu lưu profile thất bại. Không sao chép profile DPAPI sang máy khác.

Nếu còn lỗi, mở PowerShell Administrator và chạy:

```powershell
& "$env:ProgramFiles\VPN20Client\vpn20-client.exe" status
```

Có thể gửi JSON trạng thái gồm errorCode/attempts cho người hỗ trợ. Không
gửi QR, gói mời, `.conf`, database hoặc `device.dpapi`. Lỗi mạng được phân
loại bằng mã cố định, không xuất địa chỉ Tailcat chứa bí mật:

| Mã | Kiểm tra tiếp |
| --- | --- |
| `tailcat_connect` | Internet hai đầu, Server đang chạy, peer còn bật; ghép lại bằng mã mới |
| `local_udp_busy` | Tiến trình khác đang giữ cổng UDP loopback; kiểm tra đúng lúc cầu chạy |
| `profile_invalid` | Ghép lại bằng gói mời mới |
| `wireguard_handshake` | Tailcat đã có đường nhưng WireGuard chưa bắt tay; kiểm tra peer và cập nhật hai đầu |
| `windows_routes` | Chưa cấu hình được tuyến/DNS/tunnel Windows; thử kết nối lại bằng Administrator hoặc repair bộ cài |

Phản hồi cũ `UDP51830_FREE` không chứng minh có xung đột cổng. Trạng thái
dịch vụ chạy cũng không chứng minh có đường truyền. Chưa xác định một
nguyên nhân gốc duy nhất trên mạng Windows của người dùng.

## Đóng giao diện mà giữ VPN

Bấm **X** hoặc Thu nhỏ để ẩn xuống khay hệ thống. VPN tiếp tục chạy trong
dịch vụ; thao tác này không gửi lệnh Ngắt. Bấm icon hoặc mở lại shortcut để
khôi phục cửa sổ. Menu chuột phải có Mở, Ngắt kết nối và Thoát giao diện
giữ VPN. Icon tự đăng ký lại khi Explorer tạo lại taskbar. Nếu shell chưa
sẵn sàng, cửa sổ vẫn có trên taskbar để mở lại.

Kết quả kiểm thử GUI, dịch vụ, cài/nâng cấp và truyền LAN:
[Báo cáo 1.8.0](validation-1.8.0.md). Bộ cài VPN20 chưa ký Authenticode;
runtime/driver giữ chữ ký chính thức. Đối chiếu SHA-256 trên trang release.
Script `packaging/windows-client/build-offline-test.ps1` chỉ dành cho bản
TEST phát triển. Không chạy kiểm thử driver/cài đặt trên máy đang dùng VPN.
