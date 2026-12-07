# VPN20 1.6.1: Android Internet và phục hồi khi đổi mạng

Ngày 07/12/2026 (Asia/Bangkok). Người dùng xác nhận Windows Client 1.6.0
đã hoạt động tốt và APK 1.6.1-preview.1 truy cập LAN được trên điện thoại.
Tùy chọn Internet Android là thay đổi mới trong bản này, cần kiểm tra riêng.

## Thay đổi

Android có ô **Dùng Internet qua Server**, áp dụng khi Kết nối. Bật thêm
tuyến IPv4/IPv6 và DNS Server; bỏ tích khôi phục tuyến/DNS split từ profile
gốc. Khóa, danh tính và các tuyến LAN bổ sung được giữ. Full mode không
tự bật kill-switch; Server chưa cấp IPv6 thì dùng Internet IPv4 và giữ
IPv6 trong tunnel, không đi trực tiếp qua mạng điện thoại.

Socket WAN dùng protect và bind mạng vật lý. Socket UDP loopback của
WireGuard/cầu UDP chỉ protect, không bind vào interface vật lý. Bootstrap
DNS dùng [Network.getAllByName](https://developer.android.com/reference/android/net/Network#getAllByName(java.lang.String))
trên mạng vật lý, thông qua adapter DNS nội bộ cho Go và cache Tailscale;
không gửi DNS bootstrap vào VPN đang phục hồi. Không lấy khóa/địa chỉ
Tailcat hoặc IPC thô vào chẩn đoán.

## Lỗi Server tái hiện được

Phiên UDP cũ có thể sống hai phút sau khi client đóng vì UDP không có FIN.
Server cũ cho tối đa 4 flow mỗi danh tính; nhiều lần đổi mạng/IP/DNS liên
tiếp làm phiên thứ năm bị từ chối dù disco ping vẫn trả lời. Bài roaming
trước sửa thất bại tại vòng 3 sau flow ban đầu, timeout trả lời.

Server mới cho flow đã xác thực của cùng thiết bị thay flow cũ ngay, trước
đó vẫn kiểm tra peer/identity được phép. Không thay DB, khóa, IP hay peer.
Kiểm thử 6 lần thay phiên liên tiếp đã qua sau sửa; sau đó truyền 5,6 MB
mỗi chiều qua WireGuard thật, kiểm tra thu hồi và đường direct/DERP.
Lượt direct 12,445 giây; ép DERP 6,835 giây. Đây là mạng thử cục bộ, không
phải số đo tốc độ DERP công cộng.

Bài Android/router của preview cũng tái hiện lỗi quay từ cellular về
Wi-Fi không bắt tay lại trong 90 giây; [báo cáo preview](android-lan-test-results-1.6.1-preview.1.md).
Cần cập nhật Server cùng APK để nhận sửa lỗi quota này.

## Kiểm tra cục bộ

Đã qua adapter DNS nền tảng (A/AAAA, hủy truy vấn và lỗi), đóng socket nếu
protect từ chối, số đếm TUN và whitelist IPC không lộ khóa. Android unit
và biên dịch instrumentation đã qua. Build ARM64 ký release, chữ ký,
ZIP/ELF 16 KB và checksum sẽ được đối chiếu với tệp phát hành cuối.

## Kiểm thử đầu cuối đang hoàn thiện

Ma trận giả lập kiểm tra ghép, LAN, ứng dụng UID khác, bật/tắt Internet,
dịch vụ ở IP benchmark ngoài tuyến LAN, DNS mặc định ứng dụng chỉ được
phục vụ sau Server, bootstrap DNS/HTTPS ngoài VPN, Doze 190 giây và kết
nối lại khi vẫn giữ tuyến full. Router dùng cùng mã Go với Windows, ép
DERP và chuyển Wi-Fi ↔ cellular trong giả lập.

Fixture buộc nguồn router từ IP LAN riêng để từ chối truy cập tắt tới
DNS/Internet thử từ mạng vật lý của giả lập. Số đếm TUN và DNS phía Server
phải xác nhận dữ liệu; nhãn Đã kết nối không được coi là đủ.

Windows, Linux và Docker được kiểm tra/đóng gói lại cho 1.6.1. Kết quả CI,
commit nguồn và digest các tệp sẽ bổ sung trước khi phát hành stable.

## Giới hạn

Người dùng mới xác nhận đường LAN của preview trên điện thoại. Chưa thử
Internet Android mới trên điện thoại/mạng 4G/5G thật. Router CI chạy mã
chung Windows trên Linux, không thay thế kiểm thử Android ↔ Windows OS
vật lý đầu cuối. Không thay driver/route/firewall hoặc cài VPN trên máy
làm việc. Không bảo đảm 100% khi mất mạng, OEM chặn hoặc Buộc dừng app.
Setup Windows chưa ký Authenticode; driver/runtime giữ chữ ký upstream.
