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

# Dành cho tác nhân AI

mtproto-store được xây dựng để được điều khiển bởi kịch bản và tác nhân, không chỉ con người. Trang này là hợp đồng nhanh dành cho một bên gọi tự động. Đặc tả đầy đủ và có thẩm quyền nằm trong [CONTRACT.md](../../CONTRACT.md).

## Hợp đồng trong một đoạn

Mỗi lệnh in chính xác một đối tượng JSON ra stdout và không gì khác. Đối tượng luôn mang một giá trị boolean `ok`. Khi thành công, `ok` là `true` và các trường riêng của lệnh hiện diện. Khi thất bại, `ok` là `false`, một mã lỗi `code` ổn định và một `message` cho con người được đặt, và tiến trình thoát với mã khác không. Hãy phân tích stdout dưới dạng JSON, rẽ nhánh theo `ok`, và không bao giờ bóc tách văn bản dành cho con người. Ngoại lệ duy nhất là `download --stdout`: lệnh này ghi các byte của đối tượng ra stdout, không in JSON khi thành công và gửi đối tượng lỗi ra stderr.

## Điều khiển nó một cách an toàn

- Hãy đọc [CONTRACT.md](../../CONTRACT.md) để biết các trường và mã lỗi chính xác của mỗi lệnh trước khi gọi nó.
- Trỏ `MTPROTO_STORE_STATE` tới bộ lưu trữ riêng tư: nó chứa phiên, vốn là một thông tin xác thực cho toàn bộ tài khoản.
- Hãy coi `send-code` rồi `sign-in` là một quy trình đăng nhập hai bước, trạng thái ngắn hạn giữa chúng nằm dưới thư mục trạng thái.
- Với đầu vào lớn, công cụ chia một đối tượng thành các phần cộng với một manifest, nên bên gọi làm việc với một định danh duy nhất được trả về, không phải từng phần riêng lẻ.
- Đặt `MTPROTO_STORE_AGE_PASSPHRASE` (hoặc một người nhận) để lưu trữ bản mã, và giữ khóa, nếu không có nó dữ liệu không thể khôi phục được.
- Hãy lường trước việc lùi thời gian FLOOD_WAIT khi Telegram điều tiết, hãy cho các thao tác dài một thời gian chờ rộng rãi (`MTPROTO_STORE_TIMEOUT_SEC`).
- Một lệnh `verify` đã hoàn tất trả về `ok: true` ngay cả khi đối tượng bị hỏng. Hãy kiểm tra cả `verified`.

## Đóng góp với tư cách một tác nhân

Các thay đổi do tác nhân tạo ra được hoan nghênh và phải đạt cùng tiêu chuẩn rà soát như của con người. Hãy tuân theo [CONTRIBUTING.md](../../CONTRIBUTING.md): giữ phạm vi hẹp, giữ hợp đồng JSON ổn định, chạy `gofmt`, `go vet ./...`, `go test ./...` và `python3 scripts/check-sync.py`, và viết pull request bằng tiếng Anh.
