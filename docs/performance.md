# Hiệu năng VPN20 qua Tailcat

VPN20 ưu tiên đường Tailcat trực tiếp giữa hai đầu, tự dùng DERP nếu NAT hoặc
firewall không cho thiết lập đường trực tiếp. Không cần VPS relay riêng.
Trạng thái Trực tiếp/Qua relay trên Client phản ánh đường Tailcat thực tế.

MTU nội bộ là 1280 ở cả Server và Android/Windows Client. Payload Tailcat tối
đa 1232 byte; framing VPN20 chia/ghép gói UDP WireGuard, giữ ranh giới datagram.
Không tăng MTU tùy ý; TCP MSS phía Server phải phù hợp với MTU 1280.

Để kết nối ổn định, giữ máy chủ hoạt động, cho phép DNS/HTTPS đi ra và UDP đi
ra nếu có thể. Đường DERP thường có độ trễ cao hơn đường trực tiếp. Không mở
UDP WireGuard hoặc dashboard trên router để tìm cách tăng tốc.

Linux có thể dùng WireGuard kernel hoặc userspace; Windows dùng backend socket
chuyển tiếp hoặc WireGuardNT. Các backend này không thay đổi phương thức ghép
thiết bị: mọi Client vẫn kết nối qua Tailcat.
