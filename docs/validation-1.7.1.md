# Kiểm thử VPN20 1.7.1

Bản này sửa chế độ chỉ LAN trên các Client và đồng bộ tuyến đã được quản trị
viên lưu trên Server khi bấm Kết nối. Không tự công khai mọi card mạng Server.

Đã xác nhận ở giai đoạn phát triển: kiểm thử cấu hình Windows/Go, ghép thiết bị,
đồng bộ tuyến có xác thực, giữ khóa/IP, chặn thiết bị thu hồi và kênh mời tách
khỏi kênh VPN. Kết quả CI theo từng hệ điều hành được bổ sung trước phát hành.

Không có điện thoại hay quyền truy cập mạng LAN thực của người dùng trong môi
trường build. Người dùng xác nhận Windows 1.7.0 hoạt động sau khi cấu hình có
`10.8.0.0/24, 192.168.0.0/21`; đây không phải kết quả thử trên thiết bị của nhóm build.
