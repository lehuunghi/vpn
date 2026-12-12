# VPN20 1.6.1: Internet Android, nhiều Server và đổi mạng

Ngày 07/12/2026 (Asia/Bangkok). Người dùng xác nhận Windows Client 1.6.0
hoạt động tốt và APK 1.6.1-preview.1 truy cập LAN trên điện thoại. Internet
Android trong bản này là thay đổi mới; chưa kiểm thử trên điện thoại thật.

## Mã nguồn và gói phát hành

APK cuối và kiểm thử Android dùng nguồn `646b8c193e8801822d9ed190e7e149ea0e6a8118`.
Commit `64dc42e` cập nhật hướng dẫn đóng trong bộ cài; `0e8b26e` sửa mô phỏng
đăng ký của kiểm thử Windows để giữ các peer có IP riêng, không đổi mã kết nối.
Windows Client cuối dùng nguồn `05ac15a`: dịch vụ tự ghi nhớ Server thành công
không cần GUI, bảo vệ cập nhật hồ sơ giữa các tiến trình và xử lý danh sách
Server rỗng. APK có thêm kiểm tra hồ sơ mã hóa hỏng để giao diện không văng.

APK ARM64 release: `vn.com.tn20.vpn20`, versionName 1.6.1, versionCode 8,
Android 8 trở lên. SHA-256:
`99bf0c973b8f621683205ad5cce9b2afe60a86785fbb251ea203db8e7e70e4c2`.
Chứng thư ký SHA-256:
`26dd96cb60127a32b71eefda7795bc53178cc670d830557f9a646979afff9744`.
Đã xác minh chữ ký, ZIP/ELF 16 KB, chỉ một runtime Go. Cùng chứng thư với
release cũ và preview nên cài đè giữ cấu hình. Checksum tất cả bộ cài nằm
trong SHA256SUMS.txt của [bản phát hành](https://github.com/lehuunghi/vpn/releases/tag/v1.6.1).

## Nhiều Server và Internet

Android/Windows lưu nhiều hồ sơ, mỗi lần kết nối một Server. Thêm/chọn giữ
phiên đang chạy tới khi Kết nối. Nâng cấp giữ khóa, danh tính, IP, tuyến LAN
và lựa chọn Internet của profile cũ, cùng bản sao cấu hình mã hóa phục hồi.
Lựa chọn Internet lưu riêng; tự kết nối dùng Server đã thành công gần nhất.
Kiểm thử thực Android Keystore bao gồm di trú ciphertext v1, hai hồ sơ,
chuyển lựa chọn, khôi phục lựa chọn chưa áp dụng khi xoay/tạo lại Activity,
và không trộn tùy chọn giữa Server. Windows kiểm tra DPAPI và rollback ghi lỗi.
Khóa OS Windows bảo vệ toàn bộ giao dịch đọc/sửa/ghi giữa CLI, GUI và dịch vụ;
đã thử 10 đăng ký đồng thời với cập nhật Server thành công, giữ đủ 11 hồ sơ.

Android thêm ô Dùng Internet qua Server, bỏ giao diện LAN/chẩn đoán và thu
gọn thiết lập nền. Bật Internet thêm tuyến IPv4/IPv6 và DNS; bỏ tích khôi
phục split từ cấu hình gốc, giữ khóa và LAN. Nếu Server chưa cấp IPv6 thì
Internet dùng IPv4, không đi IPv6 Internet trực tiếp qua mạng điện thoại.
Không tự bật kill-switch; khi ngắt VPN, Internet trở về mạng hiện tại.

Socket WAN dùng protect và bind mạng vật lý; socket loopback chỉ protect.
Bootstrap DNS qua Network.getAllByName của mạng vật lý, áp dụng cả resolver
Go và cache Tailscale. Kiểm thử tạo mới bootstrap DNS/HTTPS khi tuyến full
vẫn đang bật; socket ứng dụng UID khác vẫn phải đi qua VPN.

## Lỗi UDP Server đã tái hiện và sửa

Server cũ giữ flow UDP tới hai phút, tối đa 4 flow mỗi danh tính. Sau nhiều
lần đổi mạng/IP, phiên thứ năm bị từ chối dù ping Tailcat vẫn hoạt động.
Bài trước sửa thất bại ở vòng 3 sau flow ban đầu. Server mới thay flow cũ
bằng flow mới của cùng danh tính đã xác thực, kiểm tra quyền peer trước đó.
Không thay database, khóa hay IP. Bài sau sửa qua 6 vòng, giới hạn một flow,
truyền 5,6 MB mỗi chiều qua WireGuard và kiểm tra thu hồi. UDP được thử lại
trong thời gian giới hạn khi chuyển đường; không giả định datagram đầu luôn tới.
Lượt direct 12,445 giây, ép DERP 6,835 giây trên mạng cục bộ; đây không phải
số đo tốc độ relay công cộng. Bài preview cũng tái hiện Wi-Fi trở lại không
bắt tay trong 90 giây: [báo cáo preview](android-lan-test-results-1.6.1-preview.1.md).

## Android: kiểm thử thực trong giả lập

[Runtime CI](https://github.com/lehuunghi/vpn/actions/runs/47726109638), nguồn 646b8c1.
Mỗi cấu hình chạy 9 kiểm tra khởi động/QR/profile và 1 bài ghép/VPN đầu cuối.

| Cấu hình | Kết quả |
|---|---|
| API 35, 4 KB, kernel Server | Qua |
| API 35, 4 KB, router cùng lõi Windows, ép DERP | Qua |
| API 36, 4 KB | Qua |
| API 37.0, 4 KB | Qua |
| API 37.2, 16 KB | Qua |
| API 35, 16 KB | Qua |

Bài đầu cuối ghép thật qua Tailcat, thêm LAN cho profile hiện có, truyền TCP
22.400 byte mỗi lượt và kiểm tra HTTP có dữ liệu. Bật full: xác minh tuyến
IPv4/IPv6 mặc định và DNS thực từ ConnectivityManager, truy cập dịch vụ
198.18.200.1 ngoài tuyến LAN bằng tên vpn20-fixture.test. DNS chỉ có ở
198.18.200.53 sau Server. App trợ giúp khác UID không dùng API VPN hay bind
socket riêng; bộ đếm TUN phải tăng. Fixture từ chối đường tắt từ mạng vật lý.

Kiểm tra mở app khác, Battery Saver và miễn tối ưu pin, Doze 190 giây, sau
đó truyền LAN/Internet/DNS, kết nối lại khi giữ interface full, rồi bỏ full
và xác nhận tuyến/DNS split phục hồi. Ca router ép DERP còn đổi Wi-Fi →
cellular → Wi-Fi và truyền dữ liệu ở cả hai mạng sau khi bắt tay mới.

| Ca | RX Server (byte) | TX Server (byte) | DNS trả qua VPN | Thời gian bài đầu cuối |
|---|---:|---:|---:|---:|
| API35 kernel | 173.240 | 156.680 | 6 | 230,677 giây |
| API35 router/DERP | 240.372 | 226.556 | 6 | 263,537 giây |
| API35/16 KB | 173.384 | 162.168 | 6 | 230,424 giây |
| API37.2/16 KB | 158.860 | 155.604 | 6 | 229,168 giây |

Nhật ký API37.2 có lỗi dịch vụ UWB của image giả lập, không thuộc VPN20;
các kiểm tra ứng dụng vẫn qua. Không dùng nhãn Đã kết nối làm bằng chứng
thay cho truyền dữ liệu hoặc bộ đếm. Internet fixture là mạng benchmark,
không phải đo IP công khai/tốc độ ISP của Server.

## Windows, Linux và Docker

[CI Go/web/Docker/Chromium](https://github.com/lehuunghi/vpn/actions/runs/47727686199)
đã qua unit, vet, ép DERP, race, quét lỗ hổng, nftables thật, Docker thay
container/rollback và giao diện quản trị. Unit Windows/profile chạy riêng
trong thư mục tạm, không đổi mạng máy làm việc.

[Linux](https://github.com/lehuunghi/vpn/actions/runs/47725440274) đã qua build
amd64/arm64, systemd cài/nâng cấp/rollback thật trên amd64. ARM64 là build
chéo và kiểm thử Go trên runner, chưa chạy binary trên máy ARM64 thật.

[Windows Server/Client](https://github.com/lehuunghi/vpn/actions/runs/47727686171)
đã qua toàn bộ kiểm thử với nguồn 05ac15a. WireGuardNT bắt tay và truyền UDP
hai chiều, WFP cách ly peer, WinNAT trả DNS thật. Server qua cài/nâng cấp,
giới hạn firewall quản trị, khởi động lại/giữ dữ liệu, lỗi cài đặt và phục hồi.
Client qua GUI không console, tình huống danh sách Server rỗng, khay ẩn/hiện,
cài/nâng cấp/repair/gỡ giữ dữ liệu. Không có bước tray bị bỏ qua trong lượt này.

Bài Client đã cài chạy 36,56 giây: ghép bằng CLI thật, dùng hai peer/IP riêng,
thêm Server mới vẫn truyền qua phiên cũ, chuyển sang Server mới, thêm LAN,
bật Internet, truyền qua địa chỉ benchmark ngoài LAN, DNS ứng dụng, bootstrap
HTTPS/DNS ngoài full. Bật/tắt startup giữ TCP đang chạy. Không có GUI/status
polling: dịch vụ tự ghi nhớ Server khi WireGuard bắt tay. Sau khi chọn một
Server khác, gọi SCM start không tham số vẫn khôi phục Server thành công
gần nhất và chế độ Internet. Đây là mô phỏng entry boot bằng SCM thật,
chưa power-cycle máy vật lý. Cuối bài bỏ full, xác minh route split và ngắt.

Quy trình [GHCR đa kiến trúc](https://github.com/lehuunghi/vpn/actions/runs/47727026340)
đã build amd64/arm64 và ghép manifest. Khi công bố, đối chiếu cả 1.6.1/latest
với phiên bản và commit nguồn, không dùng image thử của nhánh release làm
latest. Các tệp release được đối chiếu SHA-256/size với metadata GitHub.

## Phạm vi thực tế

Chưa thử Internet Android mới trên điện thoại/mạng 4G/5G thật hoặc đầu cuối
Android → Windows Server vật lý của người dùng. Ca Android/router chạy lõi
Go dùng chung Windows trên Linux, không thay kiểm thử Windows OS. Windows
native được kiểm tra riêng trên runner Windows dùng một lần. Không cài VPN,
đổi driver, route, firewall hoặc dịch vụ của máy làm việc. Mất mạng, Buộc
dừng hoặc OEM chặn vẫn có thể làm mất VPN. Setup Windows chưa ký Authenticode
của VPN20; driver/runtime giữ chữ ký upstream. Linux/macOS Client đang phát
triển riêng, không nằm trong bộ cài stable 1.6.1.
