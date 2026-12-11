# Chỉ vào LAN qua VPN, Internet dùng mạng hiện tại

1. Cài đè Server và Client 1.7.1. Giữ dữ liệu Server và hồ sơ Client.
2. Trong dashboard Server, mở **Cài đặt → Truy cập LAN → Tìm mạng LAN của
   Server**, chọn đúng card mạng rồi **Lưu cài đặt**. Mục **Mạng VPN và LAN**
   cần mạng VPN và LAN thật. Ví dụ: `10.8.0.0/24, 192.168.0.0/21`.
3. Trên Android, Windows, Linux hoặc macOS, chọn Server, **bỏ tích Dùng
   Internet qua Server** rồi bấm **Kết nối**. Thiết bị đã ghép tự nhận tuyến
   mới qua kênh Tailcat có xác thực, không cần quét lại QR.
4. Mở dịch vụ LAN bằng đúng IP/cổng. Đồng thời mở một website Internet;
   website kiểm tra IP phải hiển thị IP mạng hiện tại của Client.
5. Nếu muốn Internet đi qua Server, tích tùy chọn rồi Kết nối. Bỏ tích và
   Kết nối lại để trở về mạng hiện tại. Tuyến LAN được giữ trong cả hai chế độ.

LAN không phụ thuộc tùy chọn Internet. Chế độ chỉ LAN không đặt DNS của
Server, không chuyển default route và dọn các tuyến/DNS của chế độ Internet
còn nằm trong hồ sơ cũ. Không chỉnh card mạng vật lý hay DNS của router.

Trên Windows, lệnh `vpn20-client.exe status` cần có `internetViaServer:false`
và `routes` chứa cả mạng VPN lẫn LAN đích. Chỉ `connected:true` và
`routes:["10.8.0.0/24"]` chưa đủ để truy cập LAN khác như `192.168.0.0/21`.
Client 1.7.1 vẫn kết nối Server cũ bằng tuyến đã lưu; muốn tự cập nhật tuyến
phải nâng cấp Server. Máy đang kết nối cần bấm Kết nối lại sau khi sửa LAN.

Trên Android, nếu bật VPN luôn bật, tắt **Chặn kết nối không qua VPN** để
Internet ngoài VPN được phép hoạt động trong chế độ chỉ LAN. Pin Không hạn
chế và quyền chạy nền vẫn cần cho khả năng khôi phục khi hệ thống đổi mạng.

Hai đầu trùng subnet hoặc LAN đích bao trùm DNS của mạng phía Client có thể
làm định tuyến không rõ đích. Dùng đúng CIDR LAN; tránh thêm tất cả mạng riêng.
Đổi subnet một phía hoặc thử bằng 4G/5G để phân biệt trường hợp này. Tên máy
LAN, broadcast và dò tìm máy không tự đi qua VPN; dùng IP hoặc DNS nội bộ
được cấu hình riêng. Quyền truy cập dịch vụ và firewall máy đích vẫn áp dụng.
