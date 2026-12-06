# Cài VPN20 Server và VPN20 Client trên Windows

Bản Windows đầy đủ **1.5.0-preview.1**, dành cho Windows 10/11 và Windows Server
64 bit Intel/AMD. Đây là bản thử nghiệm Tailcat. Hai bộ cài dùng độc lập: cài
Server trên máy có mạng LAN cần truy cập, Client trên máy muốn kết nối VPN.

## Tải bộ cài

- [VPN20 Server — Windows x64](https://github.com/lehuunghi/vpn/releases/download/v1.5.0-tailcat-preview.1/VPN20-Server-1.5.0-preview.1-windows-x64-setup.exe)
- [VPN20 Client — Windows x64](https://github.com/lehuunghi/vpn/releases/download/v1.5.0-tailcat-preview.1/VPN20-Client-1.5.0-preview.1-windows-x64-setup.exe)
- [Trang phát hành và SHA256SUMS](https://github.com/lehuunghi/vpn/releases/tag/v1.5.0-tailcat-preview.1)

Bộ cài đã kèm runtime/driver chính thức được xác minh. Không cần tự cài Go,
Docker, Tailscale hoặc WireGuard. Không cần mở cổng inbound trên router hay
thuê VPS relay. Dịch vụ cần Internet đi ra để thiết lập Tailcat/DERP.

## Máy chủ: VPN20 Server

1. Chạy file **VPN20-Server-…-setup.exe**, đồng ý quyền Administrator.
2. Cài xong, mở VPN20 từ Start Menu hoặc truy cập `http://127.0.0.1:51821`.
3. Tạo tài khoản quản trị và mật khẩu. Trong LAN, có thể dùng
   `http://IP-LAN-MAY-CHU:51821`; không forward cổng này ra Internet.
4. Cài đặt → tuyến mạng dành cho thiết bị: thêm các mạng LAN cần truy cập,
   ví dụ `10.8.0.0/24, 192.168.1.0/24`. Client Tailcat chỉ nhận mạng VPN và
   các tuyến LAN riêng hợp lệ; Internet thông thường tiếp tục đi ngoài VPN.
5. Thiết bị → **Thêm thiết bị qua Tailcat** → nhập tên → chọn **Windows** hoặc
   **Android** → **Tạo mã mời**. Mã chỉ dùng một lần trong 10 phút.
6. Windows: **Tải gói mời** rồi chuyển JSON đến Client. Android: quét QR bằng
   ứng dụng VPN20 Client. Không gửi công khai QR/gói mời.

Cài mới mặc định dùng Tailcat. Máy chủ giữ khóa và địa chỉ Tailcat khi khởi
động lại. WireGuard tiếp tục là VPN; Tailcat chỉ vận chuyển UDP WireGuard.
Dashboard không đi chung điểm đăng ký thiết bị và không cần công khai ra WAN.

## Máy kết nối: VPN20 Client

1. Chạy **VPN20-Client-…-setup.exe**, đồng ý quyền Administrator.
2. Mở **VPN20 Client** từ Desktop hoặc Start Menu; đồng ý UAC khi được hỏi.
3. Bấm **Ghép thiết bị**, chọn `vpn20-invite.json` còn hạn do máy chủ cấp.
4. Ứng dụng tự tạo khóa, ghép và kết nối. Khóa riêng không gửi lên máy chủ.
5. Trạng thái **Đã kết nối · Trực tiếp** hoặc **Đã kết nối · Qua relay** cần
   cả đường Tailcat và bắt tay WireGuard thành công.

Những lần sau bấm **Kết nối** hoặc **Ngắt kết nối**. Khi đang bật, VPN20 tự
kết nối lại sau mất mạng và sau khi Windows khởi động; không cần giữ cửa sổ
ứng dụng mở. Ngắt kết nối cũng tắt tự bật tunnel cho lần khởi động sau;
bấm Kết nối để bật lại. Client dùng UDP loopback `127.0.0.1:51830` nội bộ.

Runtime WireGuard riêng nằm trong thư mục cài VPN20 Client. Bộ cài không gỡ
WireGuard hoặc các tunnel khác đang có trên máy.

## Nâng cấp và gỡ cài đặt

Sao lưu dữ liệu trước khi nâng cấp. Chạy bộ cài mới vào thư mục đang dùng.
Bộ cài dừng dịch vụ, thay chương trình rồi khởi động lại và giữ dữ liệu:

- Server: `%ProgramData%\VPN20` — database, khóa, peer, IP, tài khoản và lịch sử.
- Client: `%ProgramData%\VPN20Client` — danh tính Tailcat mã hóa bằng Windows
  DPAPI và profile WireGuard; chỉ SYSTEM/Administrators có quyền đọc.

Server nâng cấp cấu hình cũ chưa chọn transport sẽ bật Tailcat. Nếu quản trị
viên đã đặt rõ `VPN20_TRANSPORT=direct`, bộ cài giữ lựa chọn đó. VPS relay cũ
đã ngừng; ghép lại thiết bị bằng VPN20 Client. Peer/khóa/IP cũ vẫn được giữ.

Client nâng cấp từ bản CLI cũ sẽ chuyển profile `VPN20.conf` sang tên tunnel
riêng `VPN20Client` khi kết nối; chỉ dừng/gỡ tunnel cũ nếu đường cấu hình chứng
minh tunnel đó thuộc VPN20 Client.

Để gỡ: Windows Settings → Apps → VPN20 Server hoặc VPN20 Client → Uninstall.
Các dịch vụ tương ứng được dừng/gỡ; dữ liệu được giữ để cài lại. Muốn xóa hẳn,
thu hồi thiết bị trên máy chủ, sao lưu rồi mới xóa thư mục dữ liệu tương ứng.

## Xử lý lỗi

- **Mã mời hết hạn/đã dùng:** nhờ quản trị viên tạo gói mời Windows mới.
- **Đang kết nối lại:** kiểm tra Internet của hai đầu, máy chủ đang chạy và
  thiết bị chưa bị tắt/thu hồi. Không cần mở cổng router.
- **Không truy cập LAN:** kiểm tra tuyến LAN đã được cấp và firewall của dịch
  vụ LAN. Tránh trùng subnet giữa mạng hiện tại của Client và mạng phía Server.
- **Cổng 51830 đang dùng:** đóng bridge VPN20 chạy tay cũ; chỉ dùng một dịch vụ
  VPN20 Client trên cùng máy.
- **Máy chủ không khởi động:** xem `%ProgramData%\VPN20\install-error.txt`
  và `vpn20.log`, kiểm tra cổng quản trị bị chiếm và Internet/DERP đi ra.
- **Dữ liệu Client không mở được sau chuyển sang máy khác:** DPAPI gắn với
  máy Windows; không sao chép profile mã hóa sang máy khác để dùng chung.
  Ghép thiết bị mới bằng mã mời mới.

## Trạng thái ký và kiểm thử

Hiện chưa có chứng thư ký của nhà phát hành VPN20, nên hai bộ cài là **unsigned
preview**. Runtime/driver WireGuard đi kèm giữ chữ ký chính thức. Chỉ tải từ
repo này và so SHA-256 với file công bố; trong môi trường bắt buộc ký mã,
hãy dùng bản được ký bằng chứng thư được tổ chức chấp nhận.

Các kiểm tra build, driver, cài mới, nâng cấp và gỡ cài đặt chạy qua workflow
**[Windows Server and Client installers](https://github.com/lehuunghi/vpn/actions/runs/47633424656)**
đã thành công trên máy Windows riêng. Hai setup phát hành được lấy trực tiếp
từ artifact đã kiểm tra, gồm truyền dữ liệu mã hóa từ Client đã cài tới LAN
mô phỏng qua WireGuard và Tailcat. Kiểm thử
WireGuard/Tailcat trực tiếp và DERP xem [báo cáo](tailcat-test-results.md).
Không suy diễn các kiểm tra đó thành đã thử trên mọi máy Windows hoặc mọi
nhà mạng NAT/CGNAT.

## Build lại

Cần Go theo `go.mod`, Node 26, Inno Setup 6.7.4 và Windows Administrator trên
máy test riêng. Script tải phiên bản WireGuard đã ghim, kiểm checksum/chữ ký,
build giao diện và Go, chạy test và test driver trước khi tạo hai file setup:

```powershell
$env:VPN20_ISCC = 'C:\Program Files (x86)\Inno Setup 6\ISCC.exe'
.\packaging\windows\build-setups.ps1
```

Kết quả trong `dist\release`. `-BuildOnly` chỉ dùng để tạo bản kiểm tra cục bộ
khi không muốn chạy test driver trên máy đang làm việc; không coi là đã qua
kiểm thử cài đặt. Chữ ký release dùng các biến `VPN20_SIGN_PFX_BASE64`,
`VPN20_SIGN_PFX_PASSWORD` hoặc `VPN20_SIGN_CERTIFICATE_THUMBPRINT`; không commit
khóa hay mật khẩu. `VPN20_REQUIRE_SIGNING=true` buộc có chứng thư ký hợp lệ.
