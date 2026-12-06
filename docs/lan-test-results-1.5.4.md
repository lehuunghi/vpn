# Kiểm thử và bàn giao VPN20 1.5.4

Ngày kiểm thử: 07/12/2026 (Asia/Bangkok). Mã sản phẩm `b74ca27`;
những commit sau đó chỉnh fixture kiểm thử LAN Windows và tài liệu.
Các gói release dùng cùng mã sản phẩm này, không dùng app/bộ cài TEST.

## Android

[Android runtime CI](https://github.com/lehuunghi/vpn/actions/runs/47691868979)
đã qua cả 5 cấu hình: API 35 4 KB, API 35 16 KB, API 36 4 KB,
API 37.0 4 KB và API 37.2 16 KB. Mỗi cấu hình chạy 5 kiểm tra khởi động/
QR/native/Keystore/quyền VPN/cấu hình và 1 kiểm tra đầu cuối riêng.

- Mở camera sau khi nạp Go runtime, cấp quyền, có preview và quay lại app.
- Khởi động và tạo lại giao diện, icon, Vault mã hóa, native JNI.
- Cấu hình LAN bổ sung có trong cả tuyến Android và AllowedIPs WireGuard;
  giữ khóa và cấu hình gốc, từ chối default route.
- Ghép thực qua Tailcat từ giả lập tới Server Linux. Gói ghép ban đầu
  **không có tuyến LAN**; thêm `192.168.200.1/32` trong app, giữ danh tính,
  kết nối lại, truyền echo TCP và nhận status line HTTP qua Network VPN.
- Fixture chỉ trả lời nguồn VPN `10.254.248.2`, không cho đường tắt qua
  mạng vật lý của giả lập vượt kiểm thử. API 35 4 KB ghi nhận Server
  RX 77.060 byte, TX 75.196 byte; các cấu hình đều buộc RX/TX ít nhất 60 KB.
- Đưa app ra nền, bật Battery Saver với miễn tối ưu pin và truyền lại dữ
  liệu. Ngắt/Kết nối nhanh rồi truyền tiếp, kiểm tra ý định kết nối cuối.

[Build ARM64 CI](https://github.com/lehuunghi/vpn/actions/runs/47691869043)
đã qua. APK giao là release ARM64 ký cục bộ, package `vn.com.tn20.vpn20`,
versionName 1.5.4/versionCode 5, cùng chứng thư release 1.5.1–1.5.3:
`26dd96cb60127a32b71eefda7795bc53178cc670d830557f9a646979afff9744`.
Kiểm chữ ký, ZIP 16 KB, ELF và một runtime Go đều qua. SHA-256 APK:
`eb580176438525d9b6e56d36b3d2f00c48d4dfb8aaeb73fa8cbcd29d8df7f2ce`.

## Windows

Khay hệ thống đã chạy `--tray-self-test` trên desktop Windows có Explorer:
exit 0, tạo icon, ẩn/hiện, tạo lại icon và WM_CLOSE đều qua. Chế độ tự kiểm
này không gọi CLI, driver hoặc dịch vụ và không thay mạng máy làm việc.
Go unit/vet Client và GUI đã qua, gồm giữ cấu hình khi ghép thất bại,
rollback DPAPI, phân loại lỗi và ABI Win32 của icon.

[Windows CI](https://github.com/lehuunghi/vpn/actions/runs/47692888876)
đã qua phần native: driver WireGuardNT thật, Wintun, handshake và gói mã
hóa hai chiều, TCP/UDP/ICMP peer, WFP cô lập và DNS qua WinNAT.
Backend chuyển tiếp mặc định còn thử một LAN tách khỏi Windows host:
card Wintun `192.168.203.66`, máy netstack riêng `192.168.203.77`, TCP
445/3389 và UDP 18991 truyền echo qua WireGuard. Máy đích buộc thấy địa
chỉ nguồn LAN .66. Chỉ thêm route fixture, không đổi default route;
toàn bộ chạy trên runner dùng một lần, không trên mạng người dùng.

Cùng lượt CI đã qua cài/nâng cấp Server, giữ database/peer, khởi động lại,
firewall quản trị giới hạn LAN, WireGuard chỉ loopback, xử lý cổng bị chiếm
và phục hồi cài đặt. Client đã qua cài/nâng cấp/repair/gỡ giữ dữ liệu,
GUI và khay mà PID cầu dịch vụ không đổi. Bài đầu cuối gọi lệnh `pair`
của CLI đã cài qua Tailcat, chạy dịch vụ SCM cùng WireGuard chính thức,
truyền TCP mã hóa tới LAN mô phỏng. Dùng lại mã mời bị từ chối và giữ
danh tính cũ; ghép bằng mã mới đổi danh tính, kết nối lại rồi truyền dữ
liệu lần hai. Kiểm tra này qua trong 9,67 giây, không dùng profile ghi tay.

## Server, Linux và đóng gói

[Go/web CI](https://github.com/lehuunghi/vpn/actions/runs/47692888953)
đã qua kiểm tra ghép một lần/hết hạn/dùng lại, thu hồi peer đang hoạt động,
race detector, truyền LAN qua WireGuard/Tailcat và ép DERP local,
nftables thực, trình duyệt quản trị và thay Docker/rollback.

[Gói Linux](https://github.com/lehuunghi/vpn/actions/runs/47691868942)
amd64/arm64 đã qua; amd64 kiểm tra cài, thay phiên bản và rollback với
systemd thật trên runner dùng một lần. Hai archive dùng từ lượt kiểm thử
này; không thay bằng archive build lại sau đó. Checksum release được đối
chiếu với digest file mà GitHub cung cấp.

Bản phát hành gồm APK ARM64, Windows Server/Client x64, tên bộ cài Server
Windows cũ để tương thích liên kết, Linux Server amd64/arm64 và checksum.
Không commit khóa ký. Setup VPN20 Windows chưa ký Authenticode; runtime và
driver được kiểm chữ ký upstream. APK release có chữ ký cập nhật ổn định.

## Giới hạn thực tế

Chưa chạy APK 1.5.4 trên điện thoại vật lý, mạng 4G/5G/CGNAT hoặc Windows
Client trên mạng của người dùng. Không có quyền truy cập Server
192.168.88.66/máy LAN 192.168.88.77. Người dùng đã xác nhận Server tới được
máy đích, nhưng chưa đo lại đường VPN của họ với bản phát hành này.

Android CI chạy x86_64 giả lập; APK giao là ARM64 đã build/kiểm native,
chưa thử ARM64 vật lý. Kiểm tra DERP local không đo tốc độ DERP công cộng.
Chưa xác minh chuyển Wi-Fi ↔ 4G thật hoặc chính sách tiết kiệm pin riêng
của từng hãng; Buộc dừng Android sẽ dừng VPN. Không coi nhãn Đã kết nối
hoặc TCP bắt tay là bằng chứng mọi dịch vụ LAN dùng được.

VPN là L3/split tunnel, không bridge Ethernet, broadcast dò máy hoặc DNS
mọi tên LAN. Internet dùng mạng Client; IP-check vẫn ra 4G/5G là đúng.
Cổng TCP/UDP không bị giới hạn bởi ô kiểm tra nhưng cần dịch vụ và firewall
đích cho phép. Linux/macOS Client chưa có trong bản này.

Hướng dẫn: [Android](android-lan-recovery.md),
[Windows](windows-client-recovery.md), [LAN](lan-access.md),
[cài/nâng cấp](installation.md), [build](tailcat.md).
