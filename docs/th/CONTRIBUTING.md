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

# การมีส่วนร่วมใน mtproto-store

ขอบคุณที่ช่วยปรับปรุง mtproto-store ผู้มีส่วนร่วมที่เป็นมนุษย์และที่เป็น AI หรือเอเจนต์ได้รับการต้อนรับอย่างเท่าเทียมกันและอยู่ภายใต้มาตรฐานการตรวจทานเดียวกัน (ดู [เอเจนต์ AI](AI-AGENTS.md))

## กฎพื้นฐาน

- เปิดอิชชู (หรือติดต่อผ่านช่องทางด้านล่าง) ก่อนทำการเปลี่ยนแปลงครั้งใหญ่ เพื่อให้ตกลงทิศทางกันก่อน
- จำกัดขอบเขตให้แคบ หนึ่งการแก้ไขหรือหนึ่งฟีเจอร์ต่อหนึ่งพูลรีเควสต์
- ปฏิบัติตามแนวทางของโปรเจกต์ นั่นคือ โค้ด Go ตามแบบแผนของภาษา (`gofmt`, `go vet` ผ่านสะอาด), สัญญา JSON แบบไร้ส่วนติดต่อใน [CONTRACT.md](../../CONTRACT.md), ความคิดเห็นในโค้ดที่สั้น และแบนเนอร์ของโปรเจกต์ในทุกไฟล์ซอร์ส (ยกเว้นไฟล์ทดสอบ)
- การบิลด์เป็นรีลีสเสมอ ไม่เคยเป็นดีบัก
- การแปลต้องรักษาเครื่องหมายกำกับเสียงไว้ (ไม่ลดรูปเป็น ASCII) และ `CHANGELOG.md` คงเป็นภาษาอังกฤษเท่านั้น

## การส่งการเปลี่ยนแปลง

1. ฟอร์กและแตกแบรนช์จากแบรนช์เริ่มต้น (`main`)
2. ทำการเปลี่ยนแปลง จากนั้นรันการตรวจสอบที่มีอยู่, `gofmt`, `go vet ./...`, `go test ./...` และ `python3 scripts/check-sync.py`
3. อธิบายว่าเปลี่ยนอะไรและทำไมในพูลรีเควสต์ เขียนข้อความคอมมิตเป็นภาษาอังกฤษ

## การรายงานปัญหา

- บั๊ก: เปิดอิชชูพร้อมระบุแพลตฟอร์มของคุณ เวอร์ชันไบนารี และขั้นตอนการทำซ้ำ
- ปัญหาด้านความปลอดภัย: อย่าเปิดอิชชูสาธารณะ ดู [SECURITY.md](SECURITY.md)

## ช่องทางการติดต่อ

- https://victorgabriel.dev
- **โปรเจกต์:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
