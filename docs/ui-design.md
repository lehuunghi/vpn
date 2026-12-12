# Giao diện VPN20

Từ APK 1.8.3: khung, nút và thẻ Server bo góc 4dp (đơn vị theo mật độ
màn hình Android), khoảng cách giữa khung/thẻ 10dp, padding khung 16dp.
Cập nhật và Kết nối nền nằm trong menu **⋮** góc trên bên phải. Hộp thoại
Kết nối nền có khoảng cách 12–16dp giữa chữ hướng dẫn và nút; giữ vùng
chạm tối thiểu 48dp và cuộn được khi dùng chữ lớn. Các phần dưới mô tả
mốc thiết kế trước đó.
Áp dụng Stageshow, commit 299140fafd08df55a9c234e610c3f64af3f45531. Đã đọc craft, looks, rehearse, verify, review; chụp và xem gold device-pair/static-card.
Luồng: chọn Server → chọn đường Internet → Kết nối → trạng thái thật; đóng cửa sổ giữ dịch vụ nền.
Android một cột; desktop danh sách Server cạnh vùng kết nối; web quản trị giữ sidebar và dữ liệu trực tiếp.
Nền #f6f7f5, bề mặt trắng, chữ #202725, phụ #66726d, đường #e3e8e5, accent #127a65.
Dark: #151918, #1d2421, #edf2ef, #62d6b7. System font, radius 10–12, inset 20–24, khoảng 8/12/16/24.
Dùng logo hiện có và điều khiển chức năng thật. Kiểm tra 320/390/desktop, light/dark, tên dài, các trạng thái, keyboard, reduced motion.

## Android 1.8.1 · Phương án A

Mỗi Server là một thẻ riêng có khoảng cách dọc 16dp. Tiêu đề cách danh sách
20dp; nút Thêm server cách thẻ cuối 20dp. Chọn Server và Xóa có vùng bấm
riêng, tối thiểu 48dp. Tên dài được xuống dòng; không cố định chiều cao thẻ.
Thẻ được chọn có nền xanh nhẹ và trạng thái Đã chọn; Đang dùng thể hiện
Server mà dịch vụ VPN đang chạy. Chọn thẻ chỉ chuẩn bị hồ sơ, bấm Kết nối
để chuyển. Xóa vẫn yêu cầu xác nhận.

Thẻ kết nối hiển thị Server đang hoạt động cùng trạng thái thật. Khi chữ lớn
hoặc màn hình hẹp, các nút chuyển xuống dưới để giữ nội dung dễ đọc. Khi
đang dùng Server đã chọn, thay tùy chọn Internet sẽ hiện lại nút Kết nối để
áp dụng. Tùy chọn Internet có thẻ riêng; thiết lập nền mặc định thu gọn.

Bản cập nhật này chỉ thay giao diện Android và tăng versionCode lên 13.
Giữ package ID và chứng thư release để cài đè mà không xóa hồ sơ/khóa.
Xem [chữ ký](signing.md) và [cập nhật Client](client-updates.md).

Với bản phát hành riêng Android, tag ổn định vẫn có dạng `v1.8.1` để bộ
cập nhật của APK 1.8.0 nhận diện. `VERSION` gốc của Server/desktop giữ
1.8.0. Workflow Linux/GHCR kiểm tra tag có trùng `VERSION` trước khi phát
hành Server/desktop; tag riêng Android được bỏ qua. Chỉ tài sản APK được
đưa vào bản phát hành này.
