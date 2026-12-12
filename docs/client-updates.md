# Cập nhật Client từ 1.8.0

Android, Windows, Linux và macOS có mục **Tự động cập nhật phiên bản mới**, mặc định bật. Client chỉ tìm bản ổn định tại [GitHub VPN20](https://github.com/lehuunghi/vpn/releases). Bản 1.7.0 và cũ hơn cần cài đè 1.8.0 một lần để có chức năng này; giữ dữ liệu và khóa.

## Android

Từ APK 1.8.3, bấm **⋮** ở góc trên bên phải → **Cập nhật** để xem phiên bản, kiểm tra ngay, tải hoặc cài. Bấm **Tùy chọn** trong hộp thoại để bật/tắt tự cập nhật và giới hạn tải qua Wi-Fi. Mặc định tải tự động qua Wi-Fi. Bộ lập lịch kiểm tra khoảng 6 giờ khi Android cho phép; app cũng kiểm tra khi mở.

Sau khi tải, APK được kiểm tra SHA-256, tên gói, phiên bản mới hơn và chứng thư trùng với app đang cài. Chạm thông báo hoặc **Cài bản cập nhật**. Lần đầu, Android có thể yêu cầu cho phép VPN20 cài ứng dụng từ nguồn này. Xác nhận hộp thoại cài đặt của Android; không cần quét lại QR.

Android yêu cầu người dùng xác nhận cài APK. Ứng dụng thông thường không thể âm thầm vượt qua bước này. Trong khi thay APK, hệ điều hành có thể dừng VPN; mở lại VPN20 nếu máy không tự phục hồi. Luôn giữ tùy chọn chạy nền và pin Không hạn chế nếu cần kết nối lâu.

## Windows, Linux, macOS

Dịch vụ kiểm tra sau khoảng một phút khởi động, rồi mỗi 6 giờ. Trên Windows, giao diện ở khay cũng kiểm tra khi dịch vụ VPN đang dừng. Có thể chọn **Kiểm tra** và **Cập nhật** thủ công.

Bộ cập nhật tải gói đúng hệ điều hành/kiến trúc cùng bộ cài phiên bản hiện tại để dự phòng. Chữ ký Ed25519 của manifest được kiểm tra bằng khóa công khai ghim trong app, sau đó đối chiếu SHA-256 và kích thước gói. Sai chữ ký hoặc thiếu bộ cài dự phòng thì chưa cài; VPN đang chạy được giữ.

Sau khi tải xong mới dừng dịch vụ ngắn hạn, sao lưu hồ sơ, cài gói mới và kiểm tra dịch vụ. Nếu cài hoặc khởi động lỗi, bộ cập nhật thử khôi phục gói cũ và hồ sơ. Bản lỗi sẽ không tự thử lại liên tục; có thể thử thủ công hoặc chờ bản mới hơn. Khôi phục cũng có thể thất bại nếu hệ điều hành, đĩa hoặc bộ cài gặp lỗi; xem trạng thái và cài lại gói chính thức trong trường hợp đó.

Chỉ các bản được cài bằng installer chính thức, có dịch vụ tương ứng, mới tự cập nhật. Linux cần systemd; macOS cần launchd. Cập nhật giữ tùy chọn khởi động, hồ sơ Server và khóa. **Tắt tự cập nhật** trong Client để chủ động cập nhật thủ công; tùy chọn này độc lập với khởi động cùng máy.

Tự kiểm tra cần Client hoặc dịch vụ còn chạy. Khi đã thoát hẳn giao diện và dừng dịch vụ, việc kiểm tra tiếp tục ở lần mở sau.

## Phát hành và khóa ký

Chạy từ mã nguồn đã kiểm thử:

```powershell
go run ./packaging/release-sign -generate -key D:\secure\vpn20-ed25519.key -public internal/update/client_update_public_key.txt
go run ./packaging/release-sign -key D:\secure\vpn20-ed25519.key -dir dist/release -version 1.8.0
```

Lệnh generate chỉ dùng khi thiết lập khóa lần đầu; **không thay khóa cho mỗi phiên bản**. Repo đã có khóa công khai; khóa riêng lưu ngoài repo, cần sao lưu ở nơi quản trị viên kiểm soát. CI có thể nhận khóa qua secret `VPN20_UPDATE_SIGNING_KEY_B64`. Không đưa khóa riêng vào commit, artifact công khai hoặc log.

Đính kèm `VPN20-updates.json` và `VPN20-updates.json.sig` cùng các bộ cài. Giữ lại bộ cài/manifest phiên bản trước để Client khôi phục. Khóa Ed25519 xác minh gói cập nhật, không thay thế Authenticode của Windows hoặc Developer ID/notarization của macOS. APK tiếp tục dùng chứng thư Android release hiện có.

Thông tin tải bản mới lấy qua HTTPS từ GitHub; hồ sơ VPN, khóa riêng và mã mời không gửi cho dịch vụ cập nhật.
