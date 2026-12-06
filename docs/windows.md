# Vận hành Windows

Hướng dẫn cài đặt chính: [Windows Server và Client](windows-installers.md).
VPN20 1.5.2 chỉ dùng Tailcat; không cấp profile WireGuard trực tiếp.

- Server: dịch vụ `VPN20`, dữ liệu `%ProgramData%\VPN20`.
- Client: dịch vụ `VPN20Client`, tunnel nội bộ `VPN20Client`, dữ liệu `%ProgramData%\VPN20Client`.
- GUI Client mở bằng `vpn20-client-ui.exe`; CLI dành cho quản trị và chạy ngầm.
- Dashboard TCP 51821 chỉ dùng trong LAN/localhost, firewall LocalSubnet.
- Backend mặc định dùng chuyển tiếp qua socket máy chủ; chế độ routed dùng
  WireGuardNT. Cả hai vẫn chỉ nhận VPN qua Tailcat, không mở UDP công khai.

Để xử lý lỗi, kiểm tra dịch vụ, Internet và log `install-error.txt`/`vpn20.log`
trong thư mục dữ liệu Server. Không đưa QR, địa chỉ Tailcat chứa bí mật,
database hoặc khóa vào log công khai.

Ping/RDP: xem [hướng dẫn LAN](lan-access.md). Chỉ bật quyền dịch vụ cần dùng,
không forward RDP hoặc dashboard ra Internet.
