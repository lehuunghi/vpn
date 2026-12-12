# VPN20 1.8.0 — Windows Server và Client

Dành cho Windows 10/11 và Windows Server Intel/AMD 64 bit. Chỉ dùng Tailcat;
không cần tài khoản Tailscale, mở cổng router hoặc tự cài WireGuard.

## Tải bộ cài

- [VPN20 Server x64](https://github.com/lehuunghi/vpn/releases/download/v1.8.0/VPN20-Server-1.8.0-windows-x64-setup.exe)
- [VPN20 Client x64](https://github.com/lehuunghi/vpn/releases/download/v1.8.0/VPN20-Client-1.8.0-windows-x64-setup.exe)
- [Trang phát hành, mã nguồn và checksum](https://github.com/lehuunghi/vpn/releases/tag/v1.8.0)

File `VPN20-1.8.0-windows-x64-setup.exe` trên trang phát hành là bản sao
nguyên byte của bộ cài Server, giữ tương thích trình cập nhật bản cũ.
Máy khách dùng file có tên `VPN20-Client`.

## Máy chủ

1. Chạy bộ cài Server bằng quyền Administrator.
2. Mở `http://127.0.0.1:51821` hoặc IP LAN của máy chủ, tạo tài khoản quản trị.
3. Trong Cài đặt, thêm mạng VPN và LAN riêng, ví dụ `10.8.0.0/24,192.168.1.0/24`.
4. Thiết bị → Thêm thiết bị → nhập tên thiết bị → Tạo mã mời.
5. Windows tải gói mời JSON; Android quét QR trong VPN20 Client. Mã dùng một
   lần trong 10 phút. Không gửi QR/gói mời công khai.

Dashboard chỉ dùng trong LAN/localhost; firewall quản trị giới hạn LocalSubnet.
WireGuard nhận dữ liệu nội bộ từ cầu Tailcat. Không forward UDP 51820 hoặc TCP
51821 trên router. Hai đầu cần Internet đi ra để dùng DERP và tìm đường trực tiếp.

## Máy khách

1. Chạy bộ cài Client và mở VPN20 Client từ Desktop/Start Menu.
2. Đồng ý UAC; bấm **Thêm server**, chọn gói mời còn hạn, nhập **Tên Server**
   (ví dụ Nhà riêng hoặc Văn phòng) rồi xác nhận. Để trống sẽ đặt tên tự động.
   Chọn Hủy không dùng mã mời và không thêm hồ sơ.
3. Chọn Server trong danh sách rồi bấm **Kết nối**. Thêm/chọn Server giữ phiên
   hiện tại; Kết nối mới chuyển VPN. Mỗi Server lưu riêng khóa và tùy chọn.
4. Đã kết nối · Trực tiếp hoặc Qua relay cần cả Tailcat và bắt tay VPN thành công.

Tích **Dùng Internet qua Server** rồi Kết nối để chuyển Internet qua máy
chủ. Bỏ tích để chỉ VPN/LAN đi qua máy chủ. LAN được cấu hình tại Server
trước khi ghép thiết bị. Ô **Khởi động cùng Windows và tự
kết nối** có thể bật/tắt ngay, không ngắt phiên VPN hiện tại. Khi bật, VPN
tự kết nối lúc Windows khởi động; giao diện mở xuống khay lúc đăng nhập.
Chi tiết và giới hạn IPv6: [tùy chọn Windows](windows-client-recovery.md).

Client chạy dịch vụ tự khởi động và kết nối lại; có thể đóng cửa sổ giao diện.
Ngắt kết nối dừng phiên hiện tại; tắt tùy chọn khởi động nếu muốn giữ tắt sau reboot. Runtime WireGuard riêng
nằm trong thư mục cài Client; profile chỉ trỏ cầu loopback `127.0.0.1:51830`.
Chỉ mạng VPN/LAN đi qua tunnel; Internet thông thường giữ mạng hiện tại.

Nút **Xóa server** xóa hồ sơ đã lưu trên máy này sau khi xác nhận. Xóa hồ sơ
đang dùng sẽ ngắt VPN và không tự chuyển sang Server khác; xóa hồ sơ khác
giữ phiên hiện tại. Để thu hồi thiết bị từ xa, dùng dashboard Server.

Giao diện được mở bằng `vpn20-client-ui.exe` với Windows GUI subsystem.
Cửa sổ native được tạo trực tiếp, không chạy script PowerShell; không có
cửa sổ CMD đi kèm. UAC vẫn xuất hiện khi cần quyền quản trị.

## Nâng cấp và dữ liệu

Sao lưu trước, chạy bộ cài mới vào thư mục cũ:

- Server: `%ProgramData%\VPN20` — database, tài khoản, khóa, IP và peer.
- Client: `%ProgramData%\VPN20Client` — danh tính Tailcat mã hóa DPAPI và profile,
  chỉ SYSTEM/Administrators được đọc.

Cấu hình transport cũ tự chuyển sang Tailcat. Không còn API tạo/tải cấu hình
WireGuard trực tiếp. Peer cũ được giữ để quản trị viên đối chiếu; ghép lại bằng
mã mời mới và thu hồi peer cũ sau khi kiểm tra kết nối.

Gỡ app trong Windows Settings → Apps. Dữ liệu được giữ để cài lại; thu hồi
thiết bị trên Server trước khi xóa hẳn dữ liệu. Không sao chép profile DPAPI sang máy khác.

## Lỗi thường gặp

- Mã mời hết hạn/đã dùng: tạo mã mới.
- Đang kết nối lại: kiểm tra Internet hai đầu, Server và quyền thiết bị.
  Bản 1.8.0 hiển thị giai đoạn lỗi và cho ghép lại bằng mã mới;
  [hướng dẫn phục hồi và khay hệ thống](windows-client-recovery.md).
- LAN không truy cập được: kiểm tra tuyến LAN và firewall dịch vụ đích; tránh trùng subnet.
- Server không khởi động: xem `%ProgramData%\VPN20\install-error.txt` và `vpn20.log`.
- Vẫn thấy cửa sổ console: kiểm tra đang chạy shortcut mới trỏ `vpn20-client-ui.exe`,
  không dùng shortcut cũ trỏ CLI hoặc script chạy tay.

## Build và chữ ký

```powershell
$env:VPN20_ISCC = 'C:\Program Files (x86)\Inno Setup 6\ISCC.exe'
.\packaging\windows\build-setups.ps1
```

Cần Go theo go.mod, Node 26 và Inno Setup 6.7.4. Test driver/cài đặt phải chạy
trên máy Windows dành riêng. `-BuildOnly` bỏ test driver cục bộ, không thay thế CI.
Kết quả trong `dist\release`. Cấu hình ký qua `VPN20_SIGN_PFX_BASE64`,
`VPN20_SIGN_PFX_PASSWORD` hoặc `VPN20_SIGN_CERTIFICATE_THUMBPRINT`; không commit khóa.

Hiện setup VPN20 chưa ký Authenticode; runtime/driver giữ chữ ký chính thức.
Đối chiếu SHA-256 trước khi dùng. Xem [báo cáo kiểm thử](tailcat-test-results.md)
cho phạm vi đã chạy.
