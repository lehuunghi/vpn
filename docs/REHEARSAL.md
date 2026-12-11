# Review giao diện VPN20 1.8.0

Tham khảo [Stageshow của benjitaylor](https://github.com/benjitaylor/skills/tree/299140fafd08df55a9c234e610c3f64af3f45531/stageshow), gold device-pair và static-card. Giữ logo VPN20; dùng nền nhẹ, bề mặt phân cấp, khoảng cách thống nhất và một nút kết nối chính. Áp dụng nguyên tắc trình bày cho ứng dụng thật; không chèn bản mô phỏng vào luồng VPN.

Đã chụp và xem web quản trị ở desktop, 390px, sáng/tối; Client HTML ở 1000/390/320px, sáng/tối và reduced motion; Windows native từ tiến trình self-test riêng. Ảnh Client dùng dữ liệu mẫu có kiểm soát, không phải xác nhận VPN đang chạy trên máy người dùng. Ảnh admin dùng backend mock và không chứa QR đang còn hạn.

Kiểm thử trình duyệt bao gồm thêm, chọn, chuyển, xóa Server thường/đang dùng/cuối cùng; tùy chọn Internet; tự cập nhật; xác nhận hủy xóa; không tràn ngang và không có lỗi JavaScript. Windows có kiểm thử hộp thoại tên thật với Unicode, Enter xác nhận và Escape hủy. Nút đóng cửa sổ tiếp tục giữ kết nối ở dịch vụ nền.

Android được build với theme sáng/tối và điều khiển native; ảnh và kết quả chạy giả lập ghi trong báo cáo phát hành. Chưa đánh giá trên điện thoại thật của người dùng, Windows DPI lớn, phần mềm đọc màn hình hoặc đầy đủ mọi bản phân phối Linux. Không có video vòng lặp hay component Stageshow được bàn giao; gate cho cảnh hoạt hình không áp dụng cho các màn hình chức năng này.
