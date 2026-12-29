<!--
  ======================================================================
   mtproto-store  ::  Telegram as unlimited object storage over MTProto
   A single self-contained CLI: log in, upload, download, list, verify,
   split and optionally encrypt, over the native MTProto protocol.

   Copyright (C) 2026  Ash (@ash-iir) & VictorGabriel7Dev
   SPDX-License-Identifier: AGPL-3.0-or-later

   Originally authored by @ash-iir; full credit for the original work
   goes to its author. Packaged and maintained by VictorGabriel7Dev.

   Free software under the GNU AGPL v3 or later. NETWORK COPYLEFT: run a
   modified version, even as a service, and you MUST offer its source.

   Site      : https://victorgabriel.dev
   Project   : https://victorgabriel.dev/projetos/mtproto-store/
   Source    : https://github.com/VictorGabriel7Dev/mtproto-store
   GitHub    : @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
   Telegram  : @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
   Discord   : @VictorGabriel.dev https://discord.com/users/1481407654458036265
   LinkedIn  : in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
   Instagram : @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
   WhatsApp  : @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
   E-mail    : contato@victorgabriel.dev
  ======================================================================
-->

# Chính sách bảo mật

## Các phiên bản được hỗ trợ

Chỉ phiên bản phát hành mới nhất của mtproto-store được hỗ trợ. Vui lòng tái hiện trên bản phát hành mới nhất trước khi báo cáo.

## Báo cáo một lỗ hổng

Hãy báo cáo riêng tư qua bất kỳ đầu mối liên hệ nào bên dưới. Vui lòng không mở issue công khai cho một vấn đề bảo mật. Hãy nêu phiên bản tệp nhị phân, nền tảng của bạn và các bước tái hiện.

## Ghi chú xử lý

- Tệp phiên cục bộ là một thông tin xác thực nhạy cảm: bất kỳ ai đọc được nó đều kiểm soát tài khoản, mà không có lời nhắc mật khẩu hay 2FA nào. Hãy coi một phiên bị rò rỉ là việc tài khoản bị xâm phạm hoàn toàn và chạy `logout` để kết thúc phiên đó. Nếu câu trả lời không phải là `"revoked": true`, Telegram chưa xác nhận: hãy kết thúc phiên từ danh sách thiết bị trong một ứng dụng Telegram.
- Các kênh Telegram không được mã hóa đầu cuối. Mã hóa age tùy chọn bảo vệ dữ liệu khỏi máy chủ, nhưng siêu dữ liệu chú thích (tên, kích thước, nhãn, mã thao tác và thời điểm tải lên) thì không được mã hóa. age có xác thực, nên việc can thiệp vào bản mã đã lưu sẽ khiến giải mã thất bại thay vì trả về nội dung sai. Không có mã băm nào của bản rõ được lưu trong chú thích.
- Tính toàn vẹn của một đối tượng **không mã hóa** dựa vào `sha256` ghi trong chú thích, mà bất kỳ ai được đăng vào kênh cũng có thể ghi. Điều này phù hợp với mô hình dự kiến (một kênh riêng tư chỉ bạn kiểm soát). Nếu kênh được chia sẻ, hãy dùng mã hóa age với một cụm mật khẩu và đặt `MTPROTO_STORE_REQUIRE_ENCRYPTION=1`, để đối tượng không mã hóa do người khác đăng bị từ chối, và coi tên cùng kích thước đối tượng là hiển thị với mọi thành viên kênh.
- Cụm mật khẩu hoặc danh tính truyền qua `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY` có thể bị đọc trong môi trường tiến trình (`/proc/<pid>/environ`) bởi bất kỳ ai có thể kiểm tra tiến trình đó. Trên máy dùng chung, hãy ưu tiên `MTPROTO_STORE_AGE_PASSPHRASE_FILE` hoặc một tệp danh tính. Các đối số lệnh (`--code`, `--password`, `--token`) cũng dễ bị đọc như vậy trong khi lệnh đang chạy.

## Liên hệ

- https://victorgabriel.dev
- **Dự án:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
