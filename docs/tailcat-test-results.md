# Kết quả kiểm tra VPN20 Tailcat — 06/12/2026

## Bộ cài Windows Server và Client 1.5.0-preview.1

[CI Windows hoàn tất thành công](https://github.com/lehuunghi/vpn/actions/runs/47633424656),
mã nguồn được kiểm tra: `37143daf143c54cce67a00c3de587556729a018f`.
Hai file setup phát hành được lấy trực tiếp từ artifact của lần chạy này.

- Build giao diện, `go vet`, toàn bộ test Go và build hai setup: thành công.
- Driver WireGuardNT thật: handshake/UDP hai chiều, ICMP và TCP 3389 qua
  tuyến VPN, WFP chặn peer truy cập lẫn nhau, DNS qua WinNAT: thành công.
- Server: cài mới, truy cập dashboard bằng IP LAN, firewall quản trị giới hạn
  LocalSubnet, nâng cấp từ listener loopback với cổng tùy chọn, restart và giữ
  dữ liệu, nâng cấp routed, báo lỗi khi cổng bị chiếm và phục hồi: thành công.
- Client: dịch vụ LocalSystem tự chạy khi chưa ghép, ACL dữ liệu riêng,
  giao diện đã cài, nâng cấp giữ danh tính và trạng thái ngắt kết nối,
  repair và gỡ im lặng giữ dữ liệu: thành công.
- Client đã cài dùng runtime WireGuard chính thức và cầu Tailcat trong SCM
  truyền luồng TCP mã hóa khoảng 15 KB tới LAN mô phỏng qua WireGuard thật.

Các bài trên chạy trên máy Windows dùng riêng của GitHub Actions. Chưa phải
kiểm thử Android trên điện thoại thật, chuyển Wi-Fi/di động hoặc hai máy thật
qua NAT/CGNAT của nhà mạng. Setup VPN20 chưa ký chứng thư nhà phát hành;
runtime/driver WireGuard giữ chữ ký chính thức. SHA-256 nằm trong
`SHA256SUMS-Windows.txt` của bản phát hành.

Bổ sung khi đóng gói Windows: đã ghim Tailcat tại commit
`1fde7741650034bd33085d2856b74188d9edf178` để sửa việc giữ đường UDP trực tiếp
cũ sau khi client khởi động lại cùng danh tính. Bài WireGuard/LAN trực tiếp đã
chạy lặp 6 lần thành công với bản sửa này. Các kết quả v0.8.0 dưới đây là
ảnh chụp kiểm tra bản cơ sở trước khi bổ sung bộ cài Windows đầy đủ.

Môi trường thực hiện: Windows amd64; Go 1.27.4, Tailcat v0.8.0,
gomobile/gobind `v0.0.0-20261202152028-1141fba19917`, JDK 21.0.9,
Gradle 8.11.1, Android SDK 35, NDK 27.2.12479018.

## APK hiện tại trong bản phát hành Windows 1.5.0-preview.1

APK đã được build sạch với Tailcat được ghim ở trên, vẫn ký **Android Debug**:

- `VPN20-Client-ARM64-debug.apk`: 44.074.841 byte.
- SHA-256: `fca4f15dd2ac92c37718bcdcb8e75e8770ae7ade1536d8cf38e887afedfe8f6b`.
- `apksigner verify` và `zipalign -c -P 16 4`: thành công.
- Chưa kiểm thử trên điện thoại thật; xem checksum công bố trong
  `SHA256SUMS-Windows.txt` tại trang phát hành.

## Android APK bản cơ sở trước đóng gói Windows

- Đã build AAR Go cho `android/arm64`, nhúng vào APK Kotlin cùng tunnel chính thức WireGuard.
- Đã chạy thành công nguyên `packaging/android/build.ps1`, gồm build lại AAR,
  Gradle wrapper có checksum, tự tạo debug keystore và `assembleDebug`.
- APK: `VPN20-Client-ARM64-debug.apk`, 44.058.457 byte.
- SHA-256: `3d1f2cd93891136c0ef645a3588d0da898e6a1e021ed4250e7f7131e2c134408`.
- `apksigner verify`: thành công, APK Signature Scheme v2, chứng thư **Android Debug**.
- SHA-256 chứng thư: `3390b69ae79342c46bf77a231eb601f8fe1de1ab81ffae7ff3b5045134899392`.
- `aapt dump badging`: application ID `vn.com.tn20.vpn20`, tên `VPN20 Client`,
  phiên bản `0.1.0-preview`, min SDK 26, target SDK 35, native ABI chỉ `arm64-v8a`.
- Manifest đóng gói chứa dịch vụ `VPN20Service` có `BIND_VPN_SERVICE`;
  service mặc định của GoBackend đã bị loại. Always-on bị tắt.
- `zipalign -c -P 16 -v 4`: thành công.
- Không có khóa ký release được cung cấp. Không commit debug/release keystore.

## Máy chủ và giao thức

- `go vet ./...`: thành công.
- `go test -count=1 -timeout=120s ./...` trên Windows: thành công.
  Các bài test driver/Docker có điều kiện riêng giữ cơ chế skip hiện có;
  không suy diễn rằng các điều kiện đó đã được kiểm tra.
- Kiểm tra mã mời: sai mã, sai nền tảng, hết hạn, dùng lại và 20 yêu cầu
  tiêu thụ đồng thời; chỉ một yêu cầu thành công. Database lưu hash.
- Kiểm tra binding: tồn tại sau mở lại database; tắt, hết hạn và xóa peer
  đều mất quyền Tailcat.
- Kiểm tra migration: API VPS relay trả 410; dữ liệu relay cũ, khóa riêng,
  khóa công khai, IP và cấu hình peer trực tiếp giữ nguyên; có hướng dẫn ghép lại.
- Khởi động hai lần với cùng database/DERP region: cả địa chỉ VPN lẫn đăng ký
  giữ nguyên.
- Kiểm tra framing UDP trên socket thật: 1–9.000 byte, ranh giới datagram,
  frame lỗi và từ chối gói quá 65.535 byte.
- Tích hợp dùng DERP/STUN cục bộ, Tailcat thật, khóa do client sinh,
  đăng ký thật và gói UDP hai chiều. Thử dùng lại invitation bị từ chối.
- Hai WireGuard userspace thực hiện bắt tay mã hóa, truyền khoảng 14 KB qua
  TCP tới IP LAN mô phỏng `192.168.200.1`, MTU 1280, qua cầu Tailcat.
- Bài tích hợp mặc định xác nhận `DiscoPing` báo **direct**.
- Chạy riêng với `VPN20_TEST_FORCE_DERP=1`: bài tích hợp xác nhận đường **relay**
  và TCP LAN vẫn truyền đúng. Không dựa vào trạng thái socket loopback để kết luận.
- Tắt peer chặn gói trong flow đã mở và từ chối kết nối lại; bật lại cho phép
  dùng cùng danh tính.
- Bổ sung kiểm tra client chỉ Ping Tailcat, chưa mở flow UDP: tắt peer cũng
  xóa danh tính đó khỏi danh sách peer Tailcat trong vòng một giây.

## Xác nhận GitHub CI

Bản cơ sở `e88988892ed2db8327a59ea5298a42842db8f496` đã hoàn tất thành công:

- [CI Linux/Docker](https://github.com/lehuunghi/vpn/actions/runs/47624526310):
  web, Go vet, toàn bộ test Go trên Linux, test ép DERP, race detector cho
  store/framer, govulncheck, Chromium, Docker image build và kiểm tra thay thế/
  rollback container.
- [Android/Windows Client](https://github.com/lehuunghi/vpn/actions/runs/47624526320):
  build APK ARM64 từ script và kiểm tra DPAPI/build Windows Client.

Bản sửa thu hồi phiên Tailcat rỗi được bổ sung sau đó và đã chạy lại các test
đường trực tiếp, WireGuard/LAN và khởi động lại/thu hồi danh tính tại máy này.
Xem lịch sử Actions trên nhánh để biết kết quả CI của commit mới nhất.

## Windows Client và giao diện

- Đã build executable bridge Windows amd64. Kiểm tra DPAPI: mã hóa/giải mã,
  không chứa plaintext, từ chối blob bị sửa và dữ liệu rỗng đều thành công.
- Đã cross-compile máy chủ Linux amd64, build máy chủ Windows amd64.
- Giao diện: TypeScript + Vite build thành công; 5 bài test ngôn ngữ thành công.
- Chromium thật: trang Tailcat, form chọn Android/Windows, lỗi hướng dẫn khi
  Tailcat chưa bật, bỏ ô mật khẩu VPS, không có lỗi JavaScript và không tràn
  màn hình rộng 390 px đều thành công. Test dùng backend mock cho dashboard;
  test Tailcat/WireGuard ở trên chạy riêng với stack thực.

## Chưa kiểm tra trên thiết bị/hạ tầng thật

- `adb devices` không có thiết bị kết nối. Chưa cài/chạy APK trên điện thoại:
  camera/QR, hộp thoại quyền VPN, Android Keystore, callback protect của OS,
  thông báo foreground và chuyển Wi-Fi ↔ 4G/5G cần kiểm tra thực tế.
- Chưa chạy điện thoại qua mạng di động tới LAN thật sau NAT/CGNAT; chưa
  đo việc Internet thường đi ngoài VPN bằng thiết bị thật, throughput,
  pin, mất gói hoặc MTU trên các nhà mạng khác nhau. Test tuyến split chỉ
  xác nhận cấu hình không chứa route Internet và lọc prefix riêng đúng.
- Chưa cài dịch vụ Windows Client vào SCM hoặc chạy WireGuard tunnel service
  trên máy người dùng; executable hiện là bản preview chưa ký Authenticode.
- Máy làm việc không có Docker CLI/daemon; image build và cập nhật/rollback
  đã chạy trên GitHub CI. Chưa thử Tailcat trong container với LAN thật sau CGNAT.
- Race detector không chạy tại máy Windows này; job race store/framer đã qua trên CI Linux.

Đây là bản thử nghiệm có APK build được và kiểm thử tự động dọc luồng. Chỉ
đánh dấu sẵn sàng triển khai rộng sau khi hoàn thành các kiểm tra thiết bị và
hạ tầng thật nêu trên. Hướng dẫn build/cài/nâng cấp ở [tailcat.md](tailcat.md).
