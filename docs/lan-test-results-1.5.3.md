# Kiểm thử LAN và hiệu năng VPN20 1.5.3

## Tình huống thực tế

Người dùng: Windows Server `192.168.88.66`, máy LAN `192.168.88.77`, Android
qua 4G/5G. Người dùng xác nhận vào được bằng IP sau khi thêm tuyến LAN và
ghép lại; sau đó báo các dịch vụ gần như không dùng được khi app hiện Qua relay.
Người dùng chọn giữ split tunnel: Internet và IP công khai vẫn của 4G/5G.
Chưa đo lại trên thiết bị/mạng của người dùng sau bản sửa 1.5.3.

## Lỗi đã tái hiện và sửa

Nguồn sản phẩm: `a61f6c5`.

- `TestPacketLossDoesNotBlockLaterDatagrams`: làm mất mảnh cuối của 16 gói,
  sau đó gửi gói mới 24 byte hoặc 1500 byte. Cả hai trường hợp thất bại với
  bộ ghép cũ vì bị bỏ đến hết hạn 5 giây; đều qua sau sửa. Gói một mảnh đi
  thẳng; hàng đợi đầy loại gói thiếu mảnh cũ nhất, vẫn giữ giới hạn 16 gói.
- Bài WireGuard/Tailcat tới TCP LAN thật trong netstack nâng từ 14 KB lên
  5.600.000 byte echo mỗi chiều, ghi/đọc đồng thời để không tạo deadlock của
  chương trình thử. Trước sửa bị timeout 30 giây trên host Windows; sau sửa
  truyền đúng dữ liệu cả direct và ép DERP. Mạng thử là local, không phải
  DERP công cộng hoặc mạng di động thật.
- Trên host thử i9-13900HK, vòng echo sau sửa mất khoảng 123 ms direct và
  205 ms DERP local. Không suy diễn thành tốc độ hay cam kết trên 4G/5G.
- Bỏ SQL mỗi gói trong cầu UDP: tra danh tính/peer lúc mở luồng, sau đó
  kiểm tra peer hiện hành có khóa trong bộ nhớ ở mỗi gói. Benchmark riêng
  authorization: SQL khoảng 12.840 ns/560 B/16 allocations, bộ nhớ khoảng
  19,8 ns/0 B/0 allocations. Đây không phải mức tăng tốc end-to-end.
- Test tắt/bật, xóa và hết hạn vẫn chặn ngay. Test thu hồi một luồng Tailcat
  đang mở tiếp tục được giữ. Admission và watcher vẫn kiểm tra danh tính;
  không cache kết quả cho phép với TTL.
- Buffer UDP loopback tăng theo yêu cầu lên 1 MiB; hệ điều hành có thể giới
  hạn. Không giảm MTU 1280 hoặc đổi giao thức/framing v1.

## Các kiểm tra tự động

- [CI Go, web, trình duyệt, nftables](https://github.com/lehuunghi/vpn/actions/runs/47674375389):
  thêm LAN trong admin và lưu tuyến, phát hiện CIDR, API chỉ cho admin;
  nftables dùng `nft -c` thực cho guard và NAT LAN trên card khác WAN;
  kiểm tra truyền 5,6 MB trực tiếp và ép DERP, thu hồi và race detector.
- [Windows Server/Client](https://github.com/lehuunghi/vpn/actions/runs/47674375311):
  build, cài/nâng cấp/repair/gỡ, giữ dữ liệu, GUI thực và driver/tunnel thật
  trên runner dùng một lần; không thay mạng máy làm việc của người dùng.
- [Linux](https://github.com/lehuunghi/vpn/actions/runs/47674375317):
  amd64 và arm64 đóng gói; kiểm tra systemd trên amd64.
- [Android runtime](https://github.com/lehuunghi/vpn/actions/runs/47674375280):
  giả lập API 35, 36, 37 với trang nhớ 4 KB/16 KB; camera, native, Keystore,
  ghép, TCP tới LAN, nền với Battery Saver và kết nối lại.

APK ARM64 1.5.3 versionCode 4 ký cùng chứng thư release 1.5.1/1.5.2, SHA-256
`26dd96cb60127a32b71eefda7795bc53178cc670d830557f9a646979afff9744`.
Có kiểm tra chữ ký, ZIP 16 KB và ELF; chỉ một runtime Go. Cần cập nhật cả
Server và Client để sửa bộ ghép gói ở cả hai đầu. Không cần ghép lại nếu
profile đã có đúng tuyến LAN.

## Giới hạn

Chưa thử APK mới trên điện thoại thật/4G/CGNAT hoặc đo lại upload Server,
độ trễ, mất gói và DERP công cộng của người dùng. Bài 5,6 MB là local,
không thay thế kiểm thử thực tế đó. Android nền vẫn chịu chính sách hệ điều
hành/OEM; Buộc dừng dừng VPN. Windows setup chưa ký Authenticode.

Không có full tunnel, bridge Ethernet, tự dò broadcast/multicast hoặc tự
phân giải mọi tên LAN; DNS trong gói ghép Tailcat chưa được cấp. Truy cập
NAS/SMB, RDP và web theo IP/cổng, quyền và firewall dịch vụ. Hướng dẫn đầy đủ:
[Truy cập LAN](lan-access.md).
