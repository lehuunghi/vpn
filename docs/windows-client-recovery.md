# Windows Client 1.5.4: ghép lại và khay hệ thống

Cài [Windows Client x64 1.5.4](https://github.com/lehuunghi/vpn/releases/download/v1.5.4/VPN20-Client-1.5.4-windows-x64-setup.exe)
đè vào thư mục đang dùng. Cập nhật Server bằng bộ cài Server cùng phiên bản.
Giữ dữ liệu `%ProgramData%\VPN20` và `%ProgramData%\VPN20Client`.

## Khi bản 1.5.3 chỉ báo Đang kết nối lại

1. Mở shortcut **VPN20 Client**, cho phép UAC. Shortcut trỏ tới giao diện
   `vpn20-client-ui.exe`; không mở CLI hoặc shortcut PowerShell cũ.
2. Trên Server, tạo một mã mời mới cho thiết bị. Chọn **Ghép thiết bị** trong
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
[Báo cáo 1.5.4](lan-test-results-1.5.4.md). Bộ cài VPN20 chưa ký Authenticode;
runtime/driver giữ chữ ký chính thức. Đối chiếu SHA-256 trên trang release.
Script `packaging/windows-client/build-offline-test.ps1` chỉ dành cho bản
TEST phát triển. Không chạy kiểm thử driver/cài đặt trên máy đang dùng VPN.
