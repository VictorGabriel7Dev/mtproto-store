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

# Đóng góp cho mtproto-store

Cảm ơn bạn đã giúp cải thiện mtproto-store. Người đóng góp là con người và AI hoặc tác nhân đều được chào đón như nhau và được giữ ở cùng một mức rà soát (xem [AI agents](AI-AGENTS.md)).

## Quy tắc cơ bản

- Hãy mở một issue (hoặc liên hệ một đầu mối bên dưới) trước khi thực hiện thay đổi lớn, để thống nhất hướng đi trước.
- Giữ phạm vi hẹp: mỗi pull request chỉ một bản sửa lỗi hoặc một tính năng.
- Tuân theo quy ước của dự án: Go đúng chuẩn (`gofmt`, `go vet` sạch lỗi), hợp đồng JSON không giao diện trong [CONTRACT.md](../../CONTRACT.md), chú thích mã ngắn gọn, và banner của dự án trên mọi tệp nguồn (trừ các tệp kiểm thử).
- Các bản dựng luôn là release, không bao giờ là debug.
- Bản dịch phải giữ nguyên dấu phụ (không rút gọn về ASCII), và `CHANGELOG.md` chỉ dùng tiếng Anh.

## Gửi một thay đổi

1. Fork và tạo nhánh từ nhánh mặc định (`main`).
2. Thực hiện thay đổi, sau đó chạy các kiểm tra có sẵn: `gofmt`, `go vet ./...`, `go test ./...` và `python3 scripts/check-sync.py`.
3. Mô tả cái gì và tại sao trong pull request. Giữ thông điệp commit bằng tiếng Anh.

## Báo cáo một vấn đề

- Lỗi: mở một issue kèm nền tảng của bạn, phiên bản tệp nhị phân và các bước tái hiện.
- Vấn đề bảo mật: KHÔNG mở issue công khai, xem [SECURITY.md](SECURITY.md).

## Liên hệ

- https://victorgabriel.dev
- **Dự án:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
