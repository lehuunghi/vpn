# Cài đặt VPN20 Server 1.7.0 — Tailcat duy nhất

VPN20 Server và VPN20 Client kết nối qua Tailcat. WireGuard chỉ là lớp mã hóa
nội bộ. Không mở UDP WireGuard, không có tệp cấu hình trực tiếp để phát cho
thiết bị, không cần tên miền hoặc tài khoản Tailscale.

## Windows

Dùng [bộ cài Server và Client x64](windows-installers.md). Cài Server trên máy
có LAN cần truy cập; cài Client trên máy muốn kết nối. Hai bộ cài đã kèm các
runtime/driver cần thiết. Dashboard quản trị mặc định ở cổng TCP 51821 trong LAN.

## Linux

Tải `VPN20-1.7.0-linux-amd64.tar.gz` hoặc `VPN20-1.7.0-linux-arm64.tar.gz` tại
[trang phát hành](https://github.com/lehuunghi/vpn/releases/tag/v1.7.0).
Cần systemd, root, nftables và hỗ trợ WireGuard trong kernel; nếu kernel không
hỗ trợ, cài wireguard-go để dùng backend userspace.

Bộ cài được kèm trong archive:

```sh
mkdir vpn20-server
tar -xzf VPN20-1.7.0-linux-amd64.tar.gz -C vpn20-server
cd vpn20-server
sudo bash install.sh --archive /duong-dan/VPN20-1.7.0-linux-amd64.tar.gz
```

Dữ liệu trong `/var/lib/vpn20`, cấu hình dịch vụ trong `/etc/vpn20/vpn20.env`.
Cho phép TCP 51821 từ LAN nếu cần quản trị bằng máy khác. Không mở cổng UDP.
Quy tắc chặn WireGuard từ ngoài loopback là bắt buộc, kể cả khi tự quản lý NAT.

## macOS và Linux Client

Bản 1.7.0 có Server/Client macOS Intel và Apple Silicon dạng `.pkg`, cùng
Linux Client amd64/arm64 dạng archive kèm bộ cài systemd. Xem
[hướng dẫn chi tiết](multi-platform.md) cho yêu cầu, cài, ghép, tự khởi động,
gỡ cài đặt và vị trí dữ liệu. Gói macOS chưa ký Developer ID/notarized.

## Docker

```sh
docker compose up -d --build
```

Compose dùng volume `vpn20-data` và không publish UDP WireGuard. Dashboard
mặc định chỉ truy cập từ host tại `http://127.0.0.1:51821`. Để dùng trong LAN,
đặt `VPN20_ADMIN_BIND` thành IP LAN trước khi chạy Compose. Không đưa dashboard
ra Internet. Docker cần `NET_ADMIN` và nftables trong image để giới hạn listener.

## Thiết lập và ghép thiết bị

1. Mở dashboard bằng localhost/IP LAN và tạo quản trị viên; không cần nhập IP công khai.
2. Cài đặt → các tuyến LAN: khai báo mạng VPN và LAN riêng cần truy cập.
3. Thiết bị → Thêm thiết bị → Tạo mã mời.
4. Trong Client chọn **Thêm server**: Android dùng [APK release](tailcat.md)
   quét QR hoặc mở JSON, Windows mở JSON. Chọn Server rồi **Kết nối**;
   Android yêu cầu quyền VPN. Thêm/chọn Server giữ phiên hiện tại tới khi Kết nối.
5. Mã mời hết hạn sau 10 phút và chỉ dùng một lần. Thu hồi thiết bị bằng nút
   Ngắt kết nối/tắt hoặc Xóa trên dashboard; quyền Tailcat bị thu hồi cùng peer.

Split tunnel giữ Internet và DNS thông thường trên mạng hiện tại. Chọn subnet
VPN/LAN không trùng mạng phía Client. MTU nội bộ cố định 1280.

Android và Windows Client 1.7.0 có thể chọn **Dùng Internet qua Server**; mặc định vẫn
chỉ VPN/LAN. Có tùy chọn bật/tắt khởi động cùng Windows và tự kết nối,
được giữ qua nâng cấp. Android có thể bật VPN luôn bật trong cài đặt Android;
không bật chặn kết nối ngoài VPN nếu muốn Internet tiếp tục đi ngoài tunnel.

## Nâng cấp và phục hồi

Sao lưu thư mục dữ liệu, chạy bộ cài/gói mới vào vị trí cũ và giữ volume.
Database, tài khoản/2FA, khóa, IP và peer cũ được giữ. Cấu hình transport cũ
`direct` tự chuyển sang Tailcat; không có lựa chọn bật lại đường trực tiếp.
Ghép lại thiết bị bằng mã mời. Mã cũ hoặc đã dùng phải được tạo lại.

Windows gỡ cài đặt vẫn giữ dữ liệu. Android debug cũ và APK release mới có
chữ ký khác nhau: gỡ APK debug rồi cài APK release và ghép lại. Những lần nâng
cấp APK release sau dùng cùng khóa ký để giữ cấu hình.

Khôi phục mật khẩu quản trị trên Docker:

```sh
docker exec -it vpn20 vpn20 reset-password admin
```

Xem [báo cáo kiểm thử](tailcat-test-results.md) để phân biệt kiểm thử tự động
với kiểm thử trên thiết bị thật.

Hướng dẫn truy cập LAN: [Truy cập LAN](lan-access.md). Cập nhật Server và
Client lên 1.7.0, cài đè APK release để giữ cấu hình. Android nhận LAN khi
ghép; nếu thiếu LAN, lưu LAN trên Server rồi thêm hồ sơ bằng mã mời mới.
Các tuyến đã bổ sung ở bản cũ vẫn được giữ; xem [hướng dẫn Android](android-lan-recovery.md).
Windows ghép lại bằng mã mới nếu cần nhận tuyến mới hoặc sửa danh tính;
xem [hướng dẫn Windows](windows-client-recovery.md). Không xóa khóa hay dữ liệu cũ.
