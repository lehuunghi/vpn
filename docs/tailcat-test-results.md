# Kết quả kiểm tra VPN20 1.5.1 — 06/12/2026

VPN20 chỉ dùng Tailcat để vận chuyển; WireGuard chạy nội bộ. Không cần tài
khoản Tailscale, tên miền hay mở cổng UDP trên router.

## Kiểm tra sau phát hành

Các workflow trên nhánh chính đã hoàn tất thành công: [CI](https://github.com/lehuunghi/vpn/actions/runs/47642419979),
[Windows](https://github.com/lehuunghi/vpn/actions/runs/47642419980),
[Android APK](https://github.com/lehuunghi/vpn/actions/runs/47642420271),
[Linux](https://github.com/lehuunghi/vpn/actions/runs/47642419984) và
[Docker đa kiến trúc](https://github.com/lehuunghi/vpn/actions/runs/47642419959).
Image công khai `ghcr.io/lehuunghi/vpn20:1.5.1` và `latest` có amd64/arm64;
nhãn revision đã được đối chiếu với commit phát hành.

Hai checksum Linux riêng được workflow tag bổ sung ban đầu mô tả gói build
lại, khác gói đã công bố. Đã sửa hai file checksum đó và tải lại từ URL công
khai để đối chiếu với các archive đã kiểm thử. Các gói cài và `SHA256SUMS.txt`
tổng giữ nguyên. Quy trình mới lấy digest của archive thực trên GitHub, kiểm
tra checksum đã tồn tại và báo lỗi nếu sai; có kiểm thử hồi quy cho trường hợp
giữ gói cũ, thiếu/trùng gói hoặc thiếu digest.

## Máy chủ, Windows và Linux

Mã nguồn sản phẩm được kiểm tra: `5f17816146b66b212b75a1e6a57519d182756645`.
Các thay đổi sau đó bổ sung cấu hình/kiểm tra Android và tài liệu; không thay
đổi binary Server hoặc Windows Client của các artifact dưới đây.

- [Windows Server và Client](https://github.com/lehuunghi/vpn/actions/runs/47640611433): thành công.
  Build, Go vet/test, cài mới, nâng cấp, repair, gỡ im lặng và giữ dữ liệu.
  Driver WireGuardNT thật bắt tay, truyền UDP/ICMP/TCP và áp dụng WFP.
  Server ghép thiết bị qua Tailcat; API cấu hình trực tiếp trả 410; listener
  WireGuard chỉ ở loopback; cấu hình transport cũ chuyển sang Tailcat.
  Client đã cài truyền khoảng 15 KB TCP tới LAN mô phỏng qua WireGuard/Tailcat.
  Launcher GUI và tiến trình con được kiểm tra không cấp phát console.
- [Linux amd64/arm64](https://github.com/lehuunghi/vpn/actions/runs/47640611568): thành công.
  amd64 kiểm tra systemd thật, cài mới, cập nhật và rollback. arm64 build/test
  và đóng gói chéo, chưa chạy trên máy ARM64 thật.
- [Linux/Docker/giao diện](https://github.com/lehuunghi/vpn/actions/runs/47640611487): thành công.
  Go, web, race detector, govulncheck, Tailcat UDP trực tiếp và ép DERP,
  WireGuard tới LAN, thu hồi peer, Chromium và thay thế/rollback container.
- Bài kiểm tra nftables thực dùng `nft -c` đã qua trong job Android; chặn UDP
  WireGuard từ ngoài loopback ngay cả khi tắt tính năng tự cấu hình NAT.

## Android

Đã tái hiện lỗi native của APK cũ khi nạp hai Go runtime độc lập. Bản mới
nhúng Tailcat và WireGuard vào cùng `libgojni.so`; không đóng gói `libwg-go.so`.
Native ELF và APK được kiểm tra căn chỉnh 16 KB, không chỉ kiểm tra ZIP.

[Android runtime trên mã nguồn sản phẩm](https://github.com/lehuunghi/vpn/actions/runs/47640611551):
Android 15/API 35 và Android 16/API 36, trang nhớ 4 KB, đã qua cả ba bài
khởi động, tạo danh tính/lưu cấu hình mã hóa, cấp quyền VPN và bài ghép thiết
bị/truyền TCP 22.400 byte tới LAN mô phỏng. Không chỉ build APK.

[Lượt kiểm tra bổ sung](https://github.com/lehuunghi/vpn/actions/runs/47641399855)
trên commit `d31d853302a2b49996349eb41ab5b7ec7d540e52`: cả năm job thành công:

| Android | Trang nhớ | Kết quả |
| --- | --- | --- |
| 15 / API 35 | 4 KB | 3 bài khởi động + ghép/LAN + bộ đếm mã hóa |
| 15 / API 35 | 16 KB | 3 bài khởi động + ghép/LAN + bộ đếm mã hóa |
| 16 / API 36 | 4 KB | 3 bài khởi động + ghép/LAN + bộ đếm mã hóa |
| 17 / API 37.0 | 4 KB | 3 bài khởi động + ghép/LAN + bộ đếm mã hóa |
| 17 / API 37.2 | 16 KB | 3 bài khởi động + ghép/LAN + bộ đếm mã hóa |

Mỗi bài LAN truyền TCP 22.400 byte và đối chiếu `rx`/`tx` WireGuard
hai chiều đều vượt 20.000 byte tại Server. Giả lập tắt JIT của Android để
tránh lỗi system_server của image thử nghiệm; APK không thay đổi JIT của máy.
Không suy diễn các lượt CI cũ lỗi môi trường là app đã qua kiểm thử.

APK ARM64 1.5.1 được ký release bằng khóa riêng không commit. Chứng thư SHA-256:
`26dd96cb60127a32b71eefda7795bc53178cc670d830557f9a646979afff9744`.
`apksigner verify`, ZIP alignment và ELF LOAD alignment đều thành công.
Gỡ APK debug cũ trước khi cài APK release rồi ghép lại; hai APK có chữ ký khác.
Instrumentation chạy APK debug x86_64 từ cùng mã nguồn; APK release ARM64
được build và xác minh chữ ký/native alignment, chưa chạy trên thiết bị ARM64 thật.

## Giới hạn kiểm chứng

Các kiểm tra thực thi ở trên chạy trên máy/giả lập dùng riêng của GitHub
Actions. Chưa có điện thoại thật kết nối vào môi trường này. Chưa kiểm chứng
camera QR trên điện thoại thật, đổi Wi-Fi ↔ 4G/5G, CGNAT nhà mạng, mức tiêu thụ
pin hay throughput thực tế. Bài Android ghép qua cùng bộ phân tích invitation
của QR, không dùng camera để quét trong giả lập.

Tailcat trực tiếp và ép DERP đã được kiểm tra bằng stack thực trong integration
test; chưa ép riêng từng đường trên điện thoại. Split tunnel kiểm tra cấu
hình tuyến VPN/LAN riêng; Internet thông thường không có route mặc định qua
VPN. Full tunnel/Always-on ngoài phạm vi bản này.

Hai setup VPN20 chưa ký Authenticode; runtime/driver WireGuard giữ chữ ký
chính thức. Xác minh file bằng `SHA256SUMS.txt` của bản phát hành. Không cài
hoặc thay đổi mạng máy làm việc của người dùng để chạy các bài thử này.

APK debug trong bản 1.5.0-preview.1 là bản cũ có lỗi native, không dùng làm
bản cài hiện tại. Xem [hướng dẫn cài đặt/nâng cấp](installation.md).
