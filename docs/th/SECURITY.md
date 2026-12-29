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

# นโยบายความปลอดภัย

## เวอร์ชันที่รองรับ

รองรับเฉพาะ mtproto-store เวอร์ชันล่าสุดที่เผยแพร่เท่านั้น โปรดทำซ้ำปัญหาบนรีลีสล่าสุดก่อนรายงาน

## การรายงานช่องโหว่

รายงานเป็นการส่วนตัวผ่านช่องทางการติดต่อใดก็ได้ด้านล่าง โปรดอย่าเปิดอิชชูสาธารณะสำหรับปัญหาด้านความปลอดภัย กรุณาระบุเวอร์ชันไบนารี แพลตฟอร์มของคุณ และขั้นตอนการทำซ้ำ

## หมายเหตุเกี่ยวกับการจัดการ

- ไฟล์เซสชันในเครื่องเป็นข้อมูลรับรองที่ละเอียดอ่อน ใครก็ตามที่อ่านไฟล์นี้ได้จะควบคุมบัญชีได้โดยไม่ต้องใช้รหัสผ่านหรือการยืนยัน 2FA ใด ๆ ให้ถือว่าเซสชันที่รั่วไหลเป็นการบุกรุกบัญชีอย่างสมบูรณ์ และรัน `logout` เพื่อสิ้นสุดเซสชันนั้น หากคำตอบไม่ใช่ `"revoked": true` แสดงว่า Telegram ไม่ได้ยืนยัน ให้สิ้นสุดเซสชันจากรายการอุปกรณ์ในแอป Telegram
- แชนเนล Telegram ไม่ได้เข้ารหัสแบบต้นทางถึงปลายทาง การเข้ารหัส age ที่เป็นทางเลือกจะปกป้องเพย์โหลดจากเซิร์ฟเวอร์ แต่เมทาดาทาของคำบรรยาย (ชื่อ ขนาด ป้ายกำกับ รหัสการดำเนินการ และเวลาอัปโหลด) ไม่ได้ถูกเข้ารหัส age มีการยืนยันความถูกต้อง ดังนั้นการดัดแปลงไซเฟอร์เท็กซ์ที่จัดเก็บไว้จะทำให้การถอดรหัสล้มเหลวแทนที่จะให้ข้อความที่ผิด และไม่มีการเก็บแฮชของข้อความต้นฉบับไว้ในคำบรรยาย
- ความสมบูรณ์ของออบเจกต์ที่**ไม่ได้เข้ารหัส**ขึ้นอยู่กับ `sha256` ที่บันทึกไว้ในคำบรรยาย ซึ่งใครก็ตามที่โพสต์ในแชนเนลได้ก็เขียนค่านี้ได้เช่นกัน วิธีนี้เพียงพอสำหรับรูปแบบที่ตั้งใจไว้ (แชนเนลส่วนตัวที่คุณควบคุมเพียงผู้เดียว) หากแชร์แชนเนลกับผู้อื่น ให้ใช้การเข้ารหัส age ด้วยวลีรหัสผ่าน และตั้งค่า `MTPROTO_STORE_REQUIRE_ENCRYPTION=1` เพื่อให้ออบเจกต์ที่ไม่ได้เข้ารหัสซึ่งผู้อื่นโพสต์ถูกปฏิเสธ และให้ถือว่าสมาชิกทุกคนในแชนเนลเห็นชื่อและขนาดของออบเจกต์
- วลีรหัสผ่านหรือข้อมูลระบุตัวตนที่ส่งผ่าน `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY` สามารถอ่านได้จากสภาพแวดล้อมของโปรเซส (`/proc/<pid>/environ`) โดยใครก็ตามที่ตรวจสอบโปรเซสได้ บนเครื่องที่ใช้ร่วมกัน ควรใช้ `MTPROTO_STORE_AGE_PASSPHRASE_FILE` หรือไฟล์ข้อมูลระบุตัวตนแทน อาร์กิวเมนต์ของคำสั่ง (`--code`, `--password`, `--token`) ก็อ่านได้เช่นเดียวกันขณะที่คำสั่งกำลังทำงาน

## ช่องทางการติดต่อ

- https://victorgabriel.dev
- **โปรเจกต์:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
