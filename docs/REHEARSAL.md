# Review giao diện VPN20

## Android 1.8.3

Đã xem ảnh giao diện native tại 320dp: [sáng](images/android-1.8.3-light.png),
[tối](images/android-1.8.3-dark.png), [chữ 150%](images/android-1.8.3-large.png),
[menu ba chấm](images/android-1.8.3-options-menu.png),
[Kết nối nền](images/android-1.8.3-background-settings.png).
Ảnh dùng hồ sơ mẫu, không chứa QR/khóa. Bo góc 4dp, khoảng cách khung/thẻ
10dp, vùng chạm ít nhất 48dp. Chữ nền và các nút có khoảng cách riêng;
thiết lập có thể cuộn, cập nhật mở từ menu thật. Kiểm thử bấm menu, mở và
đóng từng hộp thoại, thay rồi hoàn nguyên tùy chọn khởi động; không đổi
trạng thái yêu cầu VPN. Đợi cấu hình cỡ chữ/sáng tối của Android áp dụng
xong trước khi mở Activity/hộp thoại trong kiểm thử.

Chưa kiểm tra trên điện thoại thật hoặc trình đọc màn hình. Không có cảnh
hoạt hình Stageshow được bàn giao; review này áp dụng cho màn hình chức năng.
Các phần dưới là báo cáo thiết kế trước 1.8.3.

Tham khảo [Stageshow của benjitaylor](https://github.com/benjitaylor/skills/tree/299140fafd08df55a9c234e610c3f64af3f45531/stageshow), gold device-pair và static-card. Giữ logo VPN20; dùng nền nhẹ, bề mặt phân cấp, khoảng cách thống nhất và một nút kết nối chính. Áp dụng nguyên tắc trình bày cho ứng dụng thật; không chèn bản mô phỏng vào luồng VPN.

Đã chụp và xem web quản trị ở desktop, 390px, sáng/tối; Client HTML ở 1000/390/320px, sáng/tối và reduced motion; Windows native từ tiến trình self-test riêng. Ảnh Client dùng dữ liệu mẫu có kiểm soát, không phải xác nhận VPN đang chạy trên máy người dùng. Ảnh admin dùng backend mock và không chứa QR đang còn hạn.

Kiểm thử trình duyệt bao gồm thêm, chọn, chuyển, xóa Server thường/đang dùng/cuối cùng; tùy chọn Internet; tự cập nhật; xác nhận hủy xóa; không tràn ngang và không có lỗi JavaScript. Windows có kiểm thử hộp thoại tên thật với Unicode, Enter xác nhận và Escape hủy. Nút đóng cửa sổ tiếp tục giữ kết nối ở dịch vụ nền.

Android được build với theme sáng/tối và điều khiển native; ảnh và kết quả chạy giả lập ghi trong báo cáo phát hành. Chưa đánh giá trên điện thoại thật của người dùng, Windows DPI lớn, phần mềm đọc màn hình hoặc đầy đủ mọi bản phân phối Linux. Không có video vòng lặp hay component Stageshow được bàn giao; gate cho cảnh hoạt hình không áp dụng cho các màn hình chức năng này.

## Android 1.8.1 · Phương án A

Đã xem ảnh chụp toàn bộ trang từ giao diện native trên giả lập: [sáng](images/android-1.8.1-light.png), [tối](images/android-1.8.1-dark.png), [chữ lớn 150%](images/android-1.8.1-large.png). Màn hình thử có chiều rộng 320dp, ba hồ sơ mẫu và một tên dài. Thẻ riêng cách nhau 16dp; vùng chọn và vùng Xóa tách biệt. Nút Xóa mở rộng theo cỡ chữ, giữ nguyên một dòng. Không cắt chiều cao tên Server.

Ảnh dùng hồ sơ giả và trạng thái chưa kết nối, không chứa QR/khóa. Thử chọn, hủy xóa và xác nhận xóa bằng điều khiển Android thật; kiểm tra hồ sơ và lựa chọn Internet vẫn độc lập. Kịch bản VPN chạy riêng với máy chủ fixture, không suy ra kết nối thật từ ảnh. Giao diện thay đổi bố cục thẻ kết nối ở màn hình rộng hơn; ảnh kiểm thử ở đây dành cho màn hình hẹp. Chưa kiểm tra bằng phần mềm đọc màn hình hoặc trên điện thoại thật.
