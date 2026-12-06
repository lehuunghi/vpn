# Truy cập LAN qua Tailcat

1. Cài VPN20 Server trên máy truy cập được dịch vụ LAN đích.
2. Cài đặt → tuyến LAN: thêm mạng đích, ví dụ `192.168.1.0/24`, cùng mạng VPN
   mặc định `10.8.0.0/24`. Tránh trùng subnet phía Client.
3. Ghép Android/Windows bằng mã mời Tailcat rồi bấm Kết nối.
4. Truy cập dịch vụ bằng IP LAN, ví dụ `192.168.1.20:3389` hoặc địa chỉ web nội bộ.

Không cần mở cổng router, tạo tên miền hay cài WireGuard riêng. Chỉ tuyến
VPN/LAN đi trong tunnel; Internet thông thường ở lại mạng hiện tại.

Nếu không vào được LAN, kiểm tra Server có truy cập được đích hay không,
firewall dịch vụ đích và tuyến LAN đã được cấp. Sau khi thay tuyến cấp cho
thiết bị, tạo mã mời và ghép lại để Client nhận cấu hình mới.

Để nhận ping/RDP trên Windows, cho phép firewall từ subnet VPN. Công cụ
`Enable-VPN20-PeerAccess.ps1` đi kèm Server hỗ trợ tạo quy tắc giới hạn theo
subnet/interface; `-EnableRemoteDesktop` bật RDP với NLA, `-Undo` hoàn tác.
Windows Home không có máy chủ Microsoft RDP tích hợp.

Tắt Cô lập thiết bị nếu cần thiết bị VPN liên lạc với nhau. Tắt/xóa thiết bị
trong dashboard để thu hồi đồng thời quyền Tailcat và peer VPN nội bộ.
