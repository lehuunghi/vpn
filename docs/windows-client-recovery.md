# Windows Client: ghép lại và khay hệ thống

Bản vá trong working tree sau 1.5.3; chưa công bố bản ổn định trên GitHub.

## Chẩn đoán từ phản hồi người dùng

Server/Client đều 1.5.3, mạng Windows khác LAN Server. Server còn bật peer,
Android kết nối được cùng Server. Windows báo `bridgeRunning=true`,
`wireguardRunning=true`, `paired=true`, `connected=false`, `path=connecting`.
Thử bind loopback UDP 51830 trả `UDP51830_FREE`.

Như vậy chưa mở được đường Tailcat từ Windows, chưa tới bước định tuyến LAN.
Chưa có đủ dữ liệu khẳng định nguyên nhân gốc là mạng dưới LocalSystem,
danh tính cũ hay Server từ chối. Không coi đây là lỗi cổng đã được xác nhận.

## Thay đổi

- Không bỏ qua lỗi của mobile.Connect: lưu mã lỗi cố định và lần thử, giữ lỗi
  qua các lần retry, hiển thị đúng giai đoạn thay vì chỉ Đang kết nối lại.
- Không đưa lỗi mạng raw có thể chứa địa chỉ Tailcat bí mật ra JSON/log.
- Windows cho phép ghép lại bằng mã mới. Đăng ký từ xa phải thành công trước
  khi dừng dịch vụ/thay cấu hình cũ. Mã sai/hết hạn/dùng lại giữ cấu hình cũ.
- DPAPI bổ sung bản cấu hình tunnel làm nguồn khôi phục. Ghi file tạm và
  rename; nếu commit profile thất bại, giữ danh tính cũ và phục hồi tunnel.
- Kết nối lại nạp lại cấu hình và danh tính hiện hành, không để cầu đang chạy
  giữ danh tính cũ sau khi ghép lại. Giữ tương thích profile cũ.
- Bấm X/Thu nhỏ ẩn xuống khay; không gửi lệnh ngắt VPN, không hủy tác vụ đang
  ghép. Icon có tooltip trạng thái, menu Mở/Ngắt/Thoát giao diện giữ VPN.
  Khôi phục icon khi Explorer tạo lại taskbar. Mở shortcut khôi phục cửa sổ.
  Nếu shell chưa sẵn sàng, để cửa sổ thu nhỏ ở taskbar để vẫn mở lại được.

## Kiểm tra

Go test và go vet hai package Windows chạy cục bộ, không sửa dịch vụ/mạng.
Kiểm tra rollback DPAPI, giữ profile khi mã mời thất bại, phân loại lỗi,
trạng thái tạm dừng và ABI Win32/NOTIFYICONDATAW x64.

`--tray-self-test` chỉ tạo icon/cửa sổ, thử ẩn, khôi phục, tạo lại icon và
WM_CLOSE; không chạy CLI, driver hay dịch vụ. Kịch bản cài trong CI bổ sung
kiểm tra PID dịch vụ giữ nguyên khi thao tác khay và ghép thực qua Tailcat,
mã dùng lại thất bại giữ cấu hình, ghép lại và truyền LAN sau ghép lại.
Kịch bản CI mới chưa chạy: bước ngoài sandbox bị hệ thống duyệt tự động từ
chối vì workspace hết credits; đây là lỗi duyệt, không phải đánh giá an toàn.
Chưa xác minh trên máy Windows/mạng của người dùng.

Nếu có bộ cài TEST đi kèm, đó là build cục bộ dùng runtime WireGuard được
kiểm chữ ký và cache đã có; chưa phải release chính thức/đã kiểm cài trong CI.
Không đổi Server hoặc APK để thử bản vá Client này. Sao lưu thư mục dữ liệu
trước khi thử; giữ profile, không xóa khóa. Tạo mã mời mới rồi Ghép thiết bị;
chỉ thu hồi peer cũ sau khi kết nối mới hoạt động. Nếu còn lỗi, gửi `status`
với errorCode/attempts; không gửi QR, .conf, JSON mời hay device.dpapi.

Kết quả cục bộ: Go test và go vet đã qua; GUI --self-test exit 0.
Tray --tray-self-test SKIP (exit 77) vì phiên sandbox không có Explorer
Shell_TrayWnd tương tác. Chưa quan sát/kiểm thử khay trên desktop thật.
Bộ cài TEST build offline bằng Inno Setup, runtime WireGuard cache kiểm
chữ ký Valid; VPN20 setup chưa ký Authenticode. Không cài thử lên máy làm việc.
