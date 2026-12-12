# VPN20 1.7.0 — kết quả kiểm thử và giới hạn

Ngày 07/12/2026, Asia/Bangkok. Bộ cài desktop dùng nguồn `30b582c`;
commit bàn giao/tag bổ sung tài liệu. APK dùng nguồn `48c35ec`; thay đổi
sau đó thuộc Unix, tài liệu và harness, không đổi mã Android trong APK.

## Bản phát hành

Có Android ARM64; Windows Server/Client x64; Linux Server/Client amd64 và
ARM64; macOS Server/Client Intel và Apple Silicon; Docker Linux đa kiến trúc.

APK `vn.com.tn20.vpn20`, versionName 1.7.0, versionCode 10, minSdk 26.
SHA-256: `77d3de59d9ca6366b18500110899dd22c39bdcd9a267d93a542da6582716d816`.
Chứng thư ký SHA-256:
`26dd96cb60127a32b71eefda7795bc53178cc670d830557f9a646979afff9744`.
Đã kiểm tra chữ ký release, ARM64, ZIP/ELF 16 KB và một runtime Go. Cùng
chứng thư với release cũ nên cài đè giữ hồ sơ; versionCode cao hơn preview 9.

APK đã ký release. Setup VPN20 Windows chưa ký Authenticode; driver/runtime
upstream có chữ ký đã được kiểm tra. Gói Mac chưa ký Developer ID/notarized.
Build hỗ trợ cấu hình chứng thư qua biến môi trường, không chứa khóa ký.

`SHA256SUMS.txt` đối chiếu 14 tệp còn lại; sidecar Linux đối chiếu archive
Server. Khi bàn giao kiểm tra digest/kích thước tất cả 15 asset qua metadata
GitHub, tag/latest và manifest Docker amd64/arm64. SOURCE.txt trong gói trỏ
đúng commit đã build; không có QR, database hoặc khóa đang sử dụng trong gói.

## Android — 6/6 cấu hình giả lập đạt

[Runtime nguồn 1e65cad](https://github.com/lehuunghi/vpn/actions/runs/47829620056):
API 35 (4 KB, 16 KB), 36, 37.0, 37.2 (16 KB) với Server kernel, và API 35
forced DERP với router userspace. Mỗi ca có 10 kiểm thử nhỏ và 1 ca truyền
 dữ liệu lớn, không có ca bị bỏ qua.

Đã kiểm tra cold launch, tái tạo Activity, QR/camera, icon, Keystore/di trú,
hồ sơ hỏng, nhiều Server, hủy/xác nhận xóa và giữ khóa của hồ sơ khác. Ca lớn
kiểm tra LAN cấp từ Server, TCP từ ứng dụng độc lập, Internet/DNS qua VPN,
đổi split/full, bảo vệ socket/DNS bootstrap, tiết kiệm pin, tắt màn hình và
Doze 190 giây, phục hồi native, xóa inactive/active và không để lại wake lock.
Ca forced DERP chuyển Wi-Fi → mạng di động giả lập → Wi-Fi, truyền dữ liệu
sau mỗi lần chuyển. Harness đặt trạng thái modem có mạng trước khi chạy;
không bỏ kiểm tra chuyển mạng. Đã xác minh counter dữ liệu WireGuard và
truy vấn DNS tại Server. JVM tests và build instrumentation cũng đã đạt.

Người dùng đã xác nhận APK preview trước đó vào LAN trên điện thoại. Bản
1.7.0 chưa được thử trên điện thoại thật hoặc mạng 4G/5G của người dùng.
Không suy từ giả lập thành bảo đảm mọi chính sách pin/OEM hoạt động 100%.

## Windows — bộ cài và dịch vụ thật

[Windows source 30b582c](https://github.com/lehuunghi/vpn/actions/runs/47831868873).
Đã build hai bộ cài và chạy driver native, IPv4/IPv6, TCP/UDP/ICMP, LAN riêng,
UDP 20 KB, Peer Isolation, telemetry và thu hồi. Client đã qua cài/nâng cấp/gỡ,
ACL/DPAPI, nhiều Server, Internet/DNS từ tiến trình khác, GUI/khay không console,
tùy chọn tự khởi động, nhớ Server thành công từ dịch vụ, xóa inactive giữ VPN,
xóa active và khởi động lại không tự chuyển sang hồ sơ còn lại.

Server kiểm tra service tự động, dashboard/API, cổng quản trị tùy chỉnh,
firewall quản trị giới hạn LAN, ping/RDP/NLA và undo, giữ tài khoản/peer qua
nâng cấp, chế độ định tuyến cũ, lỗi cài khi cổng bị chiếm và phục hồi. Một
lần Server chưa đạt readiness khi chuyển cấu hình; chạy lại cùng mã nguồn
đã đạt. Client đã đạt cả vòng đầu; không thay mã để bỏ kiểm thử Server.

Chưa cài bản mới trên máy Windows thật của người dùng. Các bài thử thay
adapter/firewall/service chỉ chạy trên Windows CI riêng.

## Linux và macOS — native và bộ cài

[Ma trận desktop 30b582c](https://github.com/lehuunghi/vpn/actions/runs/47831868827)
đạt toàn bộ 10 job: UI Chromium, 5 native và 4 bộ cài.
Linux amd64/ARM64, Mac Intel macOS 15 và Apple Silicon macOS 26 chạy dịch vụ
Client cài thật. Ứng dụng riêng dùng route/DNS của OS để truyền LAN TCP và
Internet/DNS qua Server; HTTPS bootstrap mới phải đi ngoài tunnel cả trước,
trong full tunnel và sau teardown/recovery. Đã thử ghép/chuyển/xóa, tự nhớ
Server thành công, restart daemon, không tự chuyển sau xóa active, giữ hash
vault/key/profiles qua nâng cấp, gỡ giữ dữ liệu.

Mac Server .pkg đã qua install/launchd/upgrade/uninstall với backend thật,
giữ hash khóa WireGuard và hai danh tính Tailcat. Native kiểm tra host↔peer,
TCP/UDP/ICMP IPv4/IPv6, UDP 20 KB và utun. Sửa offset utun 4 byte, bộ đệm mỗi
socket UDP và scoped route cho socket Tailcat khi full tunnel; giữ default
route vật lý và phục hồi DNS. Không đổi PF/NAT toàn hệ thống. Máy Mac thật
và thao tác Gatekeeper của người dùng chưa được kiểm tra.

Giao diện Client đã qua Chromium: chọn/chuyển, Internet riêng, ghép, ngắt,
hủy/xác nhận xóa inactive/active/cuối, không tự nối Server khác, token bị
xóa khỏi URL sau tải, không tràn ngang ở 320–1000 px. API chỉ localhost,
kiểm tra Host/Origin/token, không trả khóa/QR/cấu hình riêng. Dữ liệu Unix
root 0700, key/file 0600. Journal không undo lệnh bị từ chối và không xóa
route của utun đã biến mất bằng lệnh có thể khớp interface khác.

## Server Linux, core và Docker

[Linux packages](https://github.com/lehuunghi/vpn/actions/runs/47831868823):
archive Server amd64/ARM64 build thành công, kèm install.sh/service và license.
Cài/update/rollback systemd, healthcheck, giữ tài khoản/peer chạy trên amd64
với backend mock; không gọi đây là kiểm thử cài Server kernel trên ARM64.
Server kernel và NAT/nftables thật được dùng trong ca Android trên host Linux.

[Core/Docker](https://github.com/lehuunghi/vpn/actions/runs/47831868865):
web build/locale, go vet/test, nftables syntax thật, forced DERP, race,
govulncheck, UI admin và thay container/rollback thật đã đạt. Docker lần đầu
bị lỗi HTTP/2 tải thư viện từ Go proxy; chạy lại cùng nguồn đã đạt.
Kiểm thử core bao gồm mã mời một lần/hết hạn/dùng lại, thu hồi, nâng cấp
transport cũ giữ khóa/IP/peer, loopback WireGuard và phục hồi phiên UDP.
Docker build native amd64/ARM64; khi công bố kiểm tra nhãn version/revision
của cả hai kiến trúc trên tag 1.7.0 và latest.

## Sử dụng và giới hạn

Client đã bỏ mục/lệnh LAN bổ sung; tuyến cũ vẫn giữ để nâng cấp không làm
mất kết nối. Đổi LAN tại Server rồi ghép hồ sơ mới. Xóa hồ sơ Client là xóa
trên thiết bị; thu hồi peer từ xa tại dashboard. Xóa active ngắt VPN và xóa
tự phục hồi; xóa inactive giữ phiên đang chạy. Android Always-on cần tắt
trong cài đặt hệ thống trước khi xóa hồ sơ đang dùng.

Chưa đo băng thông trên LAN thực của người dùng. DERP có thể chậm hơn trực
tiếp. VPN20 chuyển IP, không chuyển broadcast khám phá máy hoặc thay quyền
đăng nhập/firewall dịch vụ đích. Split giữ Internet trên mạng hiện tại; full
cần Server có Internet. Không là kill-switch. Mất mạng, buộc dừng và chính
sách OEM vẫn có thể ngắt VPN. Đổi adapter trên desktop mà chưa phục hồi thì
ngắt/kết nối lại và xem log theo hướng dẫn.

[Cài đặt/sử dụng/nâng cấp/gỡ và build mọi hệ điều hành](multi-platform.md).
