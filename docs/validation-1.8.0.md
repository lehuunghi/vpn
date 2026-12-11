# Kiểm thử VPN20 1.8.0

Bản này sửa chế độ chỉ LAN và đồng bộ tuyến đã được quản trị viên lưu trên Server khi bấm Kết nối. Không tự công khai mọi card mạng Server.

Phạm vi kiểm thử gồm cấu hình tuyến/DNS, ghép thiết bị, metadata có xác thực, giữ khóa/IP, thu hồi, phân mảnh UDP, cập nhật và khôi phục qua lỗi giả lập. Các kiểm thử dịch vụ/TUN/cài đặt hệ điều hành chỉ chạy trên máy CI dùng riêng, không sửa mạng máy phát triển.

## Android và hiệu năng

Cầu UDP tái sử dụng bộ đệm, ghép các mảnh vào một vùng nhớ và giữ nguyên định dạng truyền. Benchmark riêng phần đóng/ghép gói 1312 byte trên cùng Go 1.27.5: khoảng 5568 → 2768 byte cấp phát, 8 → 2 lần cấp phát mỗi lượt. Đây là số đo thư viện trên máy tính, không phải tốc độ Internet trên điện thoại.

Kiểm thử Android có đo truyền hai chiều qua đường hầm và lưu android-throughput.json. Số đo CI không mô phỏng chính xác nhà mạng 4G/5G. Chưa có điện thoại hoặc quyền truy cập LAN thật của người dùng để xác nhận tốc độ dưới 2 Mbps đã được khắc phục.

Người dùng xác nhận Windows 1.7.0 chạy sau khi có tuyến `10.8.0.0/24, 192.168.0.0/21`; đó là xác nhận trên hệ thống của người dùng, không phải thử nghiệm từ môi trường build. Để so tốc độ, đo cùng điện thoại, cùng mạng và máy chủ Speedtest, khi tắt VPN và bật VPN, ghi Trực tiếp/Qua relay.

## Ký và giới hạn

APK ARM64 release cài đè bằng cùng chứng thư. Bộ cài Windows của VPN20 chưa ký Authenticode; driver giữ chữ ký upstream. Gói macOS chưa có Developer ID/notarization. Các bản desktop mới kiểm tra manifest cập nhật ký Ed25519; Android kiểm tra APK cùng chứng thư rồi yêu cầu xác nhận cài của hệ điều hành.

Kết quả CI và checksum của bộ cài cuối được bổ sung trước khi công bố.
