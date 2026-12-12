# Android: đã bắt tay nhưng không truy cập LAN

Người dùng xác nhận Windows Client 1.6.0 đã hoạt động. Android 1.6.0 vẫn
không mở được LAN dù có `192.168.88.0/24`, và có lúc rớt kết nối. Chưa có
số đếm gói hoặc nhật ký trên điện thoại để kết luận nguyên nhân cụ thể.

## APK kiểm tra Android 1.6.1-preview.1

Hướng dẫn chẩn đoán dưới đây dành riêng cho preview. Bản hoàn chỉnh 1.6.1
dùng giao diện nhiều Server và bỏ khối LAN/chẩn đoán. Xem [hướng dẫn hiện tại](android-lan-recovery.md).

Đây là bản Android thử nghiệm, versionCode 7, ký cùng chứng thư release
để cài đè giữ cấu hình. Bản stable Server/Windows vẫn là 1.6.0.

- Không tự đóng phiên UDP còn nhận dữ liệu chỉ vì vài ping kiểm tra mất.
- Sau khi thay phiên Tailcat, yêu cầu bắt tay WireGuard mới; không dùng
  bắt tay cũ để báo phiên mới đã hoạt động.
- Theo dõi đổi mạng, IP và DNS mạng nền để phục hồi socket đã bind.
- Có **Sao chép chẩn đoán kết nối**, gồm số đếm gói và trạng thái mạng/pin.
  Không có khóa, mã mời, địa chỉ Tailcat, ID phần cứng hoặc IPC thô.
- Kiểm tra LAN chờ TCP tối đa 10 giây và phân biệt timeout, không có tuyến,
  từ chối quyền và lỗi socket. Bắt tay VPN vẫn không chứng minh dịch vụ LAN
  đang trả dữ liệu.

## Kiểm tra trên điện thoại

1. Cài đè APK, mở **Kết nối**, xác nhận tuyến `192.168.88.0/24`.
2. Trong **Kiểm tra qua VPN**, dùng đúng IP/cổng đang hoạt động trên LAN.
   Ví dụ web thường cổng 80 bật HTTP; HTTPS 443, SMB 445 hoặc RDP 3389 tắt
   HTTP. Ô này không mở dịch vụ hoặc cổng trên máy đích.
3. Chờ kết quả, sau đó bấm **Sao chép chẩn đoán kết nối** và gửi phần văn
   bản. Nếu rớt sau khi chuyển app, sao chép thêm ngay khi mở lại VPN20.
4. Cho biết phép thử diễn ra khi app đang mở, khi chuyển app hoặc tắt màn
   hình. Báo cáo tự có phiên bản Android, model và trạng thái tối ưu pin.

Không cần xóa peer, quét lại QR hay thay đổi Windows đang dùng tốt chỉ để
thu thập chẩn đoán. Chỉ ghép lại nếu peer đã bị thu hồi hoặc profile hỏng.

## Đọc số đếm

`tun_out_bytes` là IP từ Android vào WireGuard, `tun_in_bytes` là IP giải
mã trả về Android. Bắt tay và keepalive không tăng hai số này. `transport`
là số datagram của cầu UDP; có thể bao gồm bắt tay và keepalive.

So sánh trước/sau một lần kiểm tra, tránh chạy nhiều dịch vụ cùng lúc:

| Quan sát | Hướng kiểm tra tiếp |
| --- | --- |
| Không tăng TUN outbound | Quyền/tuyến hoặc socket Android chưa vào VPN |
| TUN outbound tăng nhưng cầu không gửi | WireGuard/AllowedIPs/cầu cục bộ |
| Cầu gửi tăng nhưng không nhận | Đường Tailcat hoặc phía Server chưa trả datagram |
| Cầu nhận tăng, TUN inbound không tăng | Có thể chỉ là bắt tay/keepalive; chưa chứng minh LAN trả IP |
| TUN hai chiều tăng | Đối chiếu thêm lỗi của đúng kết nối/dịch vụ; số tổng không thay thế phản hồi HTTP |

## Phạm vi kiểm thử

CI bổ sung app có UID khác, không dùng API VPN hoặc bind socket vào VPN,
để kiểm tra đường đi như ứng dụng thông thường. Số đếm TUN trước/sau phải
tăng; đường tắt ngoài VPN không được coi là thành công. Có thêm cấu hình
dùng bộ chuyển tiếp Go của Server Windows trên runner Linux và ép DERP,
đổi Wi-Fi ↔ cellular trong giả lập, rồi Doze 190 giây.

Đây không phải kiểm thử điện thoại ARM64/mạng 4G/5G thật hoặc Windows OS
đầu cuối. Kết quả chạy cụ thể sẽ được ghi trong bản phát hành thử nghiệm.
