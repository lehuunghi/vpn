# Kiểm thử VPN20 1.6.0: chạy nền và tùy chọn Windows

Ngày: 07/12/2026 (Asia/Bangkok). Không cài VPN20 hoặc thay route, dịch vụ,
firewall/driver trên máy làm việc. Các thử nghiệm mạng native dùng runner
GitHub dùng một lần. Khay Windows được kiểm tra riêng trên desktop bằng chế
độ tự kiểm không gọi CLI/dịch vụ/mạng.

## Lỗi tích hợp đã xác định

Tailcat ghim `v0.8.1-0.20261202035541-1fde77416500` tắt netns ở bước chọn
vùng và tạo engine vì bình thường không tạo VPN hệ thống. VPN20 lại nhúng
Tailcat bên trong VPN hệ thống. Chỉ đăng ký callback protect không đủ khi
hook bị tắt lại. Bản sao nguồn tại `third_party/tailcat` thêm opt-in một
chiều để giữ hook bật qua mọi lần khởi tạo/kết nối lại; giao thức không đổi.
[Chi tiết thay đổi](../third_party/tailcat/VPN20-PATCHES.md).

Android bảo vệ và gắn socket vào mạng nền, dùng lease CPU có giới hạn khi
VPN được yêu cầu, hỗ trợ bật VPN luôn bật trong cài đặt. Bắt tay hết hạn
được yêu cầu lại; phục hồi tunnel phải tạo lại cả cầu UDP vì cầu ghim cổng
nguồn WireGuard đầu tiên. Bấm Kết nối cũng khởi tạo lại phiên đã lưu.
Giữ khóa, peer, tuyến và Vault. Đây là lỗi/thiếu sót đã thấy trong mã,
chưa kết luận là nguyên nhân duy nhất trên điện thoại của người dùng.

Một lượt kiểm thử đã tái hiện lỗi khác: sau khi kết nối lại, TCP đi ra
mạng nền trong khoảng trống khi đóng/tạo lại TUN, dù app hiện Đã kết nối.
Fixture LAN từ chối nguồn ngoài VPN nên bài thử thất bại, không bỏ qua.
Bản cuối giữ file descriptor gốc của interface Android khi chỉ phục hồi
WireGuard/cầu UDP, đưa bản sao descriptor cho native và kiểm tra Network,
IP cùng đủ tuyến trước khi báo kết nối. Kiểm tra LAN luôn bind vào Network
VPN đã xác nhận. Bài thử kết nối lại yêu cầu Network giữ nguyên và HTTP
thực sự trả dữ liệu; không chỉ kiểm tra nhãn trạng thái.

Windows dùng bốn tuyến /1 cho Internet IPv4/IPv6 để tránh kill-switch /0
của WireGuard for Windows chặn tiến trình Tailcat riêng. UDP/STUN/DERP,
DNS và HTTPS điều khiển đi qua interface mặc định vật lý; DNS bootstrap
lấy từ interface đó, không dùng DNS chỉ tới được khi VPN đã mở. DNS ứng
dụng dùng tuyến VPN/DNS Server. Trở về chỉ LAN xóa tuyến Internet và phục
hồi metric tự động. Không có kill-switch khi tunnel dừng.

## Windows

[Lượt kiểm thử mạng và bộ cài đầu tiên](https://github.com/lehuunghi/vpn/actions/runs/47706650074)
đã qua. `TestInstalledClientEncryptedTraffic` chạy 33,58 giây, bao gồm:

- Ghép thực bằng CLI đã cài, SCM bridge và runtime WireGuard chính thức;
  truyền dữ liệu mã hóa, dùng lại mã bị từ chối giữ danh tính, ghép lại.
- Thêm LAN vào profile hiện có rồi truyền tới `192.168.203.77`. Bật Internet
  rồi truyền tới `198.18.203.77`, là địa chỉ chỉ có trong netstack Server
  mô phỏng. Cấu hình gốc và danh tính không đổi.
- `Find-NetRoute` thật xác minh cả IPv4/IPv6 Internet chọn interface VPN.
  Nếu Server không cấp IPv6, địa chỉ ULA cục bộ giữ IPv6 trong tunnel và
  Server không cho nguồn đó; ứng dụng dùng IPv4, không đi Internet IPv6 trực tiếp.
- Tạo HTTPS/DNS điều khiển mới tới `tailcat.dev` khi các tuyến Internet và
  DNS chỉ có trong VPN đã được cài; chứng minh bootstrap ra được mạng thật.
- PowerShell `Resolve-DnsName` không chỉ định Server nhận A record từ DNS
  chỉ trong netstack VPN. Đếm truy vấn xác nhận DNS ứng dụng đi qua WireGuard.
- Tắt/bật tự khởi động trong lúc giữ một TCP stream; stream không đứt.
  Khởi động SCM không đối số phụ mô phỏng đường gọi lúc boot: xóa trạng thái
  tạm dừng, khôi phục tunnel và truyền tiếp Internet qua cấu hình đã lưu.
- Bỏ Internet trở lại split tunnel, LAN vẫn truyền dữ liệu; route Internet
  trở lại interface cũ. Lưu tự khởi động tắt, nâng cấp/repair giữ lựa chọn.
- Cài, GUI, giữ dữ liệu, repair, gỡ và xóa tác vụ khởi động đều qua.

Kiểm tra Server cũng qua driver WireGuardNT/Wintun thật, handshake, TCP/UDP,
WFP, DNS qua WinNAT, LAN riêng tách khỏi host, khởi động lại và giữ peer,
firewall quản trị chỉ LAN, WireGuard loopback, cổng xung đột và phục hồi cài.

Khay desktop `--tray-self-test` exit 0: tạo icon, ẩn/hiện, tạo lại icon,
WM_CLOSE; không gọi CLI hay dừng dịch vụ. Unit/vet kiểm tra cấu hình gốc,
chuyển chế độ, CIDR, rollback DPAPI, cờ bật/tắt và XML tác vụ/ownership.

Giao diện cuối bổ sung trạng thái Ngắt bình thường khi người dùng tắt tự
khởi động và mở app sau boot. [CI bộ cài cuối](https://github.com/lehuunghi/vpn/actions/runs/47707812032)
đã qua toàn bộ, gồm kiểm tra đầu cuối 34,74 giây, cài/nâng cấp/repair/gỡ và tác vụ khởi động.

## Android

[Kiểm thử runtime mã cuối](https://github.com/lehuunghi/vpn/actions/runs/47709168189)
chạy ma trận 5 cấu hình API 35/36/37, trang nhớ 4 KB/16 KB. Bài thử
mở camera, native/Keystore/quyền VPN, ghép, thêm LAN, TCP/HTTP thực, đếm
socket UDP/TCP được protect, mở app khác, tắt màn hình và ép Doze 190 giây
với miễn tối ưu pin. Sau đó kiểm tra dữ liệu, kết nối lại và ngắt/kết nối
liên tiếp. Dịch vụ LAN chỉ trả lời nguồn VPN để chặn đường tắt qua host.

| Cấu hình | Kết quả mã cuối |
| --- | --- |
| API 35, 4 KB | Qua |
| API 36, 4 KB | Qua |
| API 37.0, 4 KB | Qua |
| API 37.2, 16 KB | Qua |
| API 35, 16 KB | Qua ở lượt chạy lại |

API 35/4 KB: bài đầu cuối 213,242 giây, Server đếm rx 104.212 byte và
tx 100.396 byte. API 37.2/16 KB: 214,606 giây, rx 103.072 byte và
tx 100.112 byte. Cả hai xác nhận HTTP qua LAN sau Doze và kết nối lại;
không coi nhãn Đã kết nối là bằng chứng dữ liệu LAN.

API 35/16 KB chạy lại: 218,537 giây, rx 103.184 byte và tx 100.400 byte,
không lỗi hoặc bỏ qua bài đầu cuối. Đủ 5 cấu hình đã qua, gồm cả trang
nhớ 16 KB trên API 35 và 37.2.

Lượt đầu API 35/16 KB đã qua kiểm tra mở app nhưng bị dừng khi hệ thống
giả lập crash trong bài đầu cuối. Log chỉ ra SIGSEGV ở `system_server`,
`HeapTaskDaemon`, `libart.so`/`MarkCompact::ScanObject`, cùng lỗi Google
Play Services ở tiến trình riêng; không phải assertion LAN thất bại hay
stack native VPN20. Chạy lại cùng mã thành công, không bỏ kiểm tra.

APK ARM64 release versionName 1.6.0/versionCode 6 đã build và ký, ZIP/ELF
16 KB và một runtime Go được kiểm tra. Chứng thư cập nhật không đổi:
`26dd96cb60127a32b71eefda7795bc53178cc670d830557f9a646979afff9744`.
SHA-256 APK: `763d2cc173d2b69853fee12a19a46e8f898170ada66109e62643e21829511e9e`.
Unit CIDR 2 ca và build instrumentation đã qua cục bộ. APK ký release được
build riêng từ cùng mã Android; CI runtime dùng APK debug x86_64 giả lập.

## Server và đóng gói

Nguồn của các tệp đã kiểm thử và phát hành:

| Gói | Commit nguồn |
| --- | --- |
| APK ARM64 ký release | `eead5b029e567768619a08a693428a90ed2547b6` |
| Bộ cài Windows Server/Client | `68fcc88da6824434bcdd8e6d087c501a19660273` |
| Linux amd64/arm64 | `cc43e87ac1cbae632ad04fd402d9ed6284ea3f8f` |

Commit tag phát hành bổ sung báo cáo/hướng dẫn. Từ commit bộ cài Windows
đến mã Android cuối chỉ đổi Android; sau gói Linux chỉ đổi Android và trạng
thái giao diện Windows. Không thay gói đã kiểm thử bằng build lại không
cần thiết.

[Gói Linux](https://github.com/lehuunghi/vpn/actions/runs/47706650067) amd64/
arm64 đã qua, có kiểm cài/nâng cấp/rollback systemd thật ở amd64. Binaries
Server không đổi giữa các commit chỉ sửa giao diện Windows hoặc Android.
Checksum đã đối chiếu digest của đủ 9 file GitHub phục vụ, không thay
archive công khai bằng một lần build lại.

[Go/web/Docker CI mã cuối](https://github.com/lehuunghi/vpn/actions/runs/47709168099)
đã qua ghép/hết hạn/dùng lại/thu hồi, truyền 5,6 MB qua direct/DERP local,
race detector, nftables thực, Chromium và Docker update/rollback.

## Giới hạn

Chưa thử APK ARM64 trên điện thoại vật lý, chuyển Wi-Fi ↔ 4G/5G thật, mạng
CGNAT/DERP công cộng hoặc Server `192.168.88.66`/máy đích `192.168.88.77`
của người dùng. Người dùng xác nhận Server tới được .77; chưa kiểm lại
đường của họ với bản này. Mô phỏng khởi động SCM không thay thế reboot và
đăng nhập trên Windows vật lý. Tốc độ DERP public chưa được đo.

Không bảo đảm 100% khi mất mạng, Android/OEM chặn hoặc Buộc dừng app.
Doze trong CI có miễn tối ưu pin; người dùng phải cho phép phù hợp trên máy.
Giữ CPU có thể tăng sử dụng pin. Android vẫn split tunnel, Internet dùng
4G/5G; Windows tùy chọn Internet qua Server. Không bridge Ethernet, tự dò
broadcast hay phân giải mọi tên LAN. Setup VPN20 chưa ký Authenticode;
runtime/driver được kiểm chữ ký upstream. Không commit khóa ký.

Hướng dẫn: [Android](android-lan-recovery.md), [Windows](windows-client-recovery.md),
[LAN](lan-access.md), [cài/nâng cấp](installation.md).
