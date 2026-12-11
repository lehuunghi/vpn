# Kiểm thử VPN20 1.8.0

Bản này sửa chế độ chỉ LAN và đồng bộ tuyến đã được quản trị viên lưu trên Server khi bấm Kết nối. Không tự công khai mọi card mạng Server.

Phạm vi kiểm thử gồm cấu hình tuyến/DNS, ghép thiết bị, metadata có xác thực, giữ khóa/IP, thu hồi, phân mảnh UDP, cập nhật và khôi phục qua lỗi giả lập. Các kiểm thử dịch vụ/TUN/cài đặt hệ điều hành chỉ chạy trên máy CI dùng riêng, không sửa mạng máy phát triển.

## Android và hiệu năng

Cầu UDP tái sử dụng bộ đệm, ghép các mảnh vào một vùng nhớ và giữ nguyên định dạng truyền. Benchmark riêng phần đóng/ghép gói 1312 byte trên cùng Go 1.27.5: khoảng 5568 → 2768 byte cấp phát, 8 → 2 lần cấp phát mỗi lượt. Đây là số đo thư viện trên máy tính, không phải tốc độ Internet trên điện thoại.

Kiểm thử Android có đo truyền hai chiều qua đường hầm và lưu android-throughput.json. Số đo CI không mô phỏng chính xác nhà mạng 4G/5G. Chưa có điện thoại hoặc quyền truy cập LAN thật của người dùng để xác nhận tốc độ dưới 2 Mbps đã được khắc phục.

Người dùng xác nhận Windows 1.7.0 chạy sau khi có tuyến `10.8.0.0/24, 192.168.0.0/21`; đó là xác nhận trên hệ thống của người dùng, không phải thử nghiệm từ môi trường build. Để so tốc độ, đo cùng điện thoại, cùng mạng và máy chủ Speedtest, khi tắt VPN và bật VPN, ghi Trực tiếp/Qua relay.

## Ký và giới hạn

APK ARM64 release cài đè bằng cùng chứng thư. Bộ cài Windows của VPN20 chưa ký Authenticode; driver giữ chữ ký upstream. Gói macOS chưa có Developer ID/notarization. Các bản desktop mới kiểm tra manifest cập nhật ký Ed25519; Android kiểm tra APK cùng chứng thư rồi yêu cầu xác nhận cài của hệ điều hành.

## Bằng chứng phát hành ngày 12/12/2026 (giờ Việt Nam)

| Phạm vi | Kết quả và bằng chứng |
|---|---|
| Web, Go, race, kiểm tra lỗ hổng có thể gọi, Tailcat bắt buộc DERP, Docker thay thế/khôi phục thật | Đạt [4 job core](https://github.com/lehuunghi/vpn/actions/runs/48826768602) |
| Client Linux amd64/ARM64, macOS Intel/Apple Silicon, Windows; tiến trình cập nhật tách khỏi dịch vụ; TUN/tuyến; Client đã cài và UI | Đạt [10 job desktop](https://github.com/lehuunghi/vpn/actions/runs/48826083749) |
| Windows Server và Client: driver/tunnel thật, LAN/Internet/DNS, bộ cài, cài đè, gỡ, GUI và khay; giữ chủ tác vụ khởi động khi chạy SYSTEM | Đạt [kiểm thử Windows](https://github.com/lehuunghi/vpn/actions/runs/48833086624), lần chạy 2 cùng commit; lần 1 timeout tại LAN giả lập. Chưa xác định nguyên nhân timeout; không tính lần 1 là đạt |
| Linux Server amd64/ARM64: systemd, nâng cấp, phục hồi | Đạt [hai kiến trúc Linux](https://github.com/lehuunghi/vpn/actions/runs/48825889592) |
| Android: APK ARM64 và Windows CLI build | Đạt [hai job build](https://github.com/lehuunghi/vpn/actions/runs/48826768797) |
| Android API 35 (4 KB/16 KB), 36, 37.0, 37.2 (16 KB), backend kernel | Đạt 5 job trong [ma trận Android](https://github.com/lehuunghi/vpn/actions/runs/48826768570); job relay của lần chạy này không build được do Maven HTTP 429 |
| Android qua relay: LAN, Internet, Doze và nối lại | Đạt [lượt relay riêng](https://github.com/lehuunghi/vpn/actions/runs/48832543951) |
| Đổi Wi-Fi/dữ liệu di động Android | Đạt trên giả lập ở lượt relay riêng: preflight có cellular trước khi bật VPN, sau đó thực hiện cả hai chiều đổi mạng và kiểm tra LAN. Chưa thử điện thoại thật. [Lượt trước](https://github.com/lehuunghi/vpn/actions/runs/48829768117) thiếu mạng cellular khi tắt Wi-Fi; không tính lượt đó là đạt |
| Docker Linux amd64/ARM64, tag 1.8.0 và latest | Đạt [phát hành GHCR](https://github.com/lehuunghi/vpn/actions/runs/48830014913); đã đọc manifest và đối chiếu phiên bản/kiến trúc của image |

Bài Android dài truyền echo TCP 2 MiB, kiểm tra TUN thực và ứng dụng UID khác,
LAN cùng Internet/DNS ở split mode, full → split, screen-off/Doze và tiết kiệm
pin 190 giây với miễn tối ưu pin, nối lại giữ VPN network, xóa Server và dọn
khóa chạy nền. Các số đo giả lập không đại diện cho mạng di động của người dùng.

Lượt relay đạt có `bytes_each_direction=2097152`, `elapsed_ms=1720`,
`echo_mbps=9.754`, `path=relay`, `backend=relay`, `cellular_handoff=requested`.
Đây là echo TCP qua DERP của fixture, không phải Speedtest Internet hoặc cam
kết tốc độ trên điện thoại. Handoff vẫn được kiểm tra khi preflight có cellular;
chế độ thủ công cho phép ghi nhận thiếu modem trước VPN không được coi là
bằng chứng handoff. Lượt đạt này có modem và đã thực hiện các assertion handoff.

Kiểm thử cập nhật gồm chọn đúng gói, chữ ký sai, nội dung bị sửa, manifest
không khớp phiên bản/gói, khóa hết hạn mô phỏng worker dừng, giữ hồ sơ/khóa/tùy chọn và khôi phục
khi installer hoặc readiness lỗi. Cài/gỡ/nâng cấp gói và worker hệ điều hành
được thử thật trên CI; lỗi installer/readiness của Client updater được tiêm
trong kiểm thử tự động. Chưa thử vòng cập nhật tự động giữa hai bản ổn định
công khai kế tiếp trên máy người dùng; 1.8.0 là bản đầu có chức năng này.

## Bộ cài và nguồn tương ứng

APK release ARM64 versionCode 12, minSdk 26, targetSdk 35; ELF và ZIP đã kiểm
tra căn chỉnh 16 KB. SHA-256 APK:

```text
14b15b2f6de604acb0b228608ebd8c956827ca46d610720fca4f246627c6e3ec
```

Chứng thư release Android giữ nguyên, SHA-256:

```text
26dd96cb60127a32b71eefda7795bc53178cc670d830557f9a646979afff9744
```

Đã xác minh 12 bộ cài, chữ ký Ed25519 bằng khóa công khai được ghim trong
Client và toàn bộ 16 checksum đi kèm: tổng cộng 17 tài sản phát hành. File
`VPN20-1.8.0-windows-x64-setup.exe` là bản sao đúng byte của bộ cài Server.

Nguồn APK: `cb16168`; Windows: `b38a8f6`; Linux Server: `9047e24`; gói desktop
Linux/macOS: `8710661`; image Docker: `5bab9ba`. Đã đối chiếu mã được build cho
từng nền tảng với `b38a8f6`: tương đương mã sản phẩm cuối. Sau `5bab9ba`, thay
đổi sản phẩm duy nhất là giữ tác vụ khởi động của Windows, đã nằm trong bộ
cài Windows cuối; các thay đổi khác là kiểm thử và workflow. Commit báo cáo
sau cùng chỉ cập nhật tài liệu. Gói cài có SOURCE.txt hoặc liên kết source
để truy nguyên build.
