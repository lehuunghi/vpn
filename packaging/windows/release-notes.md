# VPN20 1.5.1 — Tailcat duy nhất

- Bỏ dịch vụ tên miền tự động, Worker, VPS relay và API cấp WireGuard trực tiếp.
- Ghép Android/Windows bằng mã mời một lần; WireGuard chỉ mã hóa nội bộ.
- Chặn cổng WireGuard ngoài loopback, giữ database/khóa/IP/peer khi nâng cấp.
- Android dùng một runtime Go, hỗ trợ ELF 16 KB và APK ký release.
- Client Windows có launcher GUI không mở kèm console, dịch vụ tự kết nối lại.

Setup Windows chưa ký Authenticode; driver/runtime giữ chữ ký chính thức.
Xem hướng dẫn và báo cáo kiểm thử trong mã nguồn của tag phát hành.
