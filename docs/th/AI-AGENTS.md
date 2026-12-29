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

# สำหรับเอเจนต์ AI

mtproto-store ถูกสร้างขึ้นให้ขับเคลื่อนด้วยสคริปต์และเอเจนต์ ไม่ใช่เพียงมนุษย์เท่านั้น หน้านี้เป็นสัญญาฉบับย่อสำหรับผู้เรียกใช้อัตโนมัติ ข้อกำหนดฉบับเต็มที่เป็นทางการคือ [CONTRACT.md](../../CONTRACT.md)

## สัญญาในย่อหน้าเดียว

ทุกคำสั่งจะพิมพ์ออบเจกต์ JSON เพียงหนึ่งออบเจกต์ออกทาง stdout และไม่มีอะไรอื่น ออบเจกต์นี้จะมีค่าบูลีน `ok` อยู่เสมอ เมื่อสำเร็จ `ok` จะเป็น `true` และฟิลด์เฉพาะของคำสั่งจะปรากฏ เมื่อล้มเหลว `ok` จะเป็น `false` มีการตั้งค่ารหัสข้อผิดพลาด `code` ที่คงที่และ `message` ที่มนุษย์อ่านได้ และกระบวนการจะออกด้วยค่าที่ไม่เป็นศูนย์ ให้แจงออบเจกต์ stdout เป็น JSON แตกกิ่งตาม `ok` และอย่าขูดข้อความที่เขียนสำหรับมนุษย์เป็นอันขาด ข้อยกเว้นเดียวคือ `download --stdout` ซึ่งเขียนไบต์ของออบเจกต์ไปยัง stdout ไม่พิมพ์ JSON เมื่อสำเร็จ และส่งออบเจกต์ข้อผิดพลาดไปยัง stderr

## การขับเคลื่อนอย่างปลอดภัย

- อ่าน [CONTRACT.md](../../CONTRACT.md) เพื่อดูฟิลด์และรหัสข้อผิดพลาดที่แน่นอนของแต่ละคำสั่งก่อนเรียกใช้
- ชี้ `MTPROTO_STORE_STATE` ไปยังที่จัดเก็บส่วนตัว: มันเก็บเซสชันไว้ ซึ่งเป็นข้อมูลรับรองของทั้งบัญชี
- ปฏิบัติต่อ `send-code` แล้วตามด้วย `sign-in` เป็นการเข้าสู่ระบบสองขั้นตอน สถานะที่มีอายุสั้นจะอยู่ภายใต้ไดเรกทอรีสถานะในระหว่างทั้งสองขั้น
- สำหรับอินพุตขนาดใหญ่ เครื่องมือจะแบ่งออบเจกต์ออกเป็นชิ้นส่วนบวกกับ manifest ดังนั้นผู้เรียกใช้จะทำงานกับแฮนเดิลเดียวที่ส่งคืนมา ไม่ใช่กับชิ้นส่วนแต่ละชิ้น
- ตั้งค่า `MTPROTO_STORE_AGE_PASSPHRASE` (หรือผู้รับ) เพื่อจัดเก็บไซเฟอร์เท็กซ์ และเก็บคีย์ไว้ หากไม่มีมัน ข้อมูลจะไม่สามารถกู้คืนได้
- คาดหมายการถอยกลับ FLOOD_WAIT เมื่อ Telegram จำกัดอัตรา ให้เวลาหมดเขตที่เอื้อเฟื้อแก่การดำเนินการที่ยาวนาน (`MTPROTO_STORE_TIMEOUT_SEC`)
- `verify` ที่ทำงานเสร็จแล้วจะส่งคืน `ok: true` แม้ว่าออบเจกต์จะเสียหาย ให้ตรวจสอบ `verified` ด้วย

## การมีส่วนร่วมในฐานะเอเจนต์

การเปลี่ยนแปลงที่เขียนโดยเอเจนต์ได้รับการต้อนรับและถูกยึดกับมาตรฐานการตรวจทานเดียวกันกับของมนุษย์ ปฏิบัติตาม [CONTRIBUTING.md](../../CONTRIBUTING.md): รักษาขอบเขตให้แคบ รักษาสัญญา JSON ให้คงที่ รัน `gofmt`, `go vet ./...`, `go test ./...` และ `python3 scripts/check-sync.py` และเขียนพูลรีเควสต์เป็นภาษาอังกฤษ
