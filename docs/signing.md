# Chữ ký Android và Windows

## Trạng thái Android 1.8.2, Windows 1.8.0

| Thành phần | Trạng thái đã xác minh |
|---|---|
| APK Android ARM64 | Ký bằng khóa release, RSA 3072, APK Signature Scheme v2; giữ cùng chứng thư để cài đè |
| Windows Server/Client installer và chương trình VPN20 | Chưa có Authenticode của nhà phát hành |
| Wintun/WireGuard đi kèm | Giữ chữ ký chính thức của upstream |
| Gói cập nhật | SHA-256 nằm trong manifest được ký Ed25519; Client ghim khóa công khai để xác minh |

Chữ ký APK hiện tại có SHA-256 chứng thư:

```text
26dd96cb60127a32b71eefda7795bc53178cc670d830557f9a646979afff9744
```

Chữ ký APK và chữ ký manifest bảo vệ tính toàn vẹn/cập nhật. Chúng không cấp
danh tính Authenticode cho file Windows. APK cài ngoài cửa hàng vẫn có thể
được Android yêu cầu cho phép nguồn cài và xác nhận cài đặt.

## Windows: cần gì để hiện nhà phát hành đã xác minh

Cần chứng thư Code Signing có chuỗi tin cậy phù hợp, thường do CA cung cấp
sau khi xác minh danh tính. Chứng thư có thể dùng khóa trong token/HSM hoặc
dịch vụ ký. Chứng thư tự tạo không được Windows trên máy khác mặc định tin
cậy; không tự thêm chứng thư vào Trusted Root của người dùng.

Ngay cả khi đã có chữ ký hợp lệ, ứng dụng mới vẫn có thể gặp cảnh báo
SmartScreen trong thời gian tích lũy uy tín. Không cam kết bỏ mọi cảnh báo.
Tham khảo [các lựa chọn ký của Microsoft](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/code-signing-options)
và [SmartScreen](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/smartscreen-reputation).

Không cần mua khóa mới cho APK. Giữ khóa Android release đang dùng, sao lưu
ngoài repo và tiếp tục dùng cấu hình ký hiện có. Xem [hướng dẫn Android](tailcat.md).

## Build Windows khi đã có chứng thư

Cài Windows SDK SignTool. Với chứng thư và khóa khả dụng trong
`Cert:\CurrentUser\My` (kể cả token/HSM tương thích với SignTool):

```powershell
$env:VPN20_REQUIRE_SIGNING = 'true'
$env:VPN20_SIGN_CERTIFICATE_THUMBPRINT = 'THUMBPRINT_CUA_CHUNG_THU'
.\packaging\windows\build-setups.ps1
```

Quy trình ký cả `vpn20.exe`, `vpn20-client.exe`, `vpn20-client-ui.exe`, hai
bộ cài Server/Client và uninstaller do Inno Setup tạo. Tất cả dùng SHA-256
và timestamp. Kiểm tra nhà ký, chuỗi tin cậy và timestamp trước khi nhận kết
quả. Driver/binary WireGuard upstream giữ nguyên chữ ký của họ.

GitHub Actions: nếu có PFX được phép sử dụng/export bởi nhà cấp chứng thư,
quản trị viên thêm hai repository secrets `VPN20_WINDOWS_PFX_BASE64` và
`VPN20_WINDOWS_PFX_PASSWORD`, rồi chạy thủ công workflow **Windows Server and
Client installers** với `require_signing=true`. Không đưa PFX, khóa hoặc mật
khẩu vào chat, commit hay artifact công khai. Token/HSM hoặc dịch vụ ký riêng
cần runner/adapter ký phù hợp; không giả định mọi chứng thư xuất được PFX.

Khi yêu cầu ký mà thiếu chứng thư, build dừng trước khi tải driver hoặc chạy
kiểm thử native. Khi chưa có chứng thư, các build kiểm thử thông thường vẫn
được tạo nhưng không được gọi là bản có Authenticode.

## Phát hành bản đã ký

Ký chương trình trước khi đóng gói; ký installer/uninstaller trong bước Inno
Setup. Sau khi mọi file đã ổn định mới tạo checksum và ký manifest cập nhật
theo [quy trình cập nhật](client-updates.md). Phát hành phiên bản mới, giữ bộ
cài/manifest cũ cho rollback; không thay các file 1.8.0 đã công bố.

Máy build hiện chưa có chứng thư Windows, nên chưa xác minh được một build
Authenticode thật. Các thay đổi chuẩn bị ký không thay đổi trạng thái ký của
bộ cài 1.8.0 đã phát hành.
