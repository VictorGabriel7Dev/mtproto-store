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

# mtproto-store

*ใช้ Telegram เป็นที่เก็บออบเจกต์แบบไม่จำกัดและแบ่งเป็นชิ้น, ผ่านโปรโตคอล MTProto ดั้งเดิม ในรูปแบบไฟล์ไบนารี CLI เดี่ยวที่สมบูรณ์ในตัว*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** [English](README.md) | [Português](README.pt.md) | [Español](README.es.md) | [Italiano](README.it.md) | [Deutsch](README.de.md) | [Français](README.fr.md) | [Русский](README.ru.md) | [Bahasa Indonesia](README.id.md) | [Türkçe](README.tr.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Svenska](README.sv.md) | [Čeština](README.cs.md) | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [فارسی](README.fa.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | ไทย | [Українська](README.uk.md)

ไม่ต้องใช้ Python ไม่ต้องใช้ bot API ไม่ต้องมีรันไทม์ภายนอก เป็นไฟล์ไบนารี Go แบบสแตติกไฟล์เดียวที่เข้าสู่ระบบบัญชีผู้ใช้ Telegram ผ่าน MTProto และจัดเก็บไฟล์ใดก็ได้เป็นการอัปโหลดแบบแบ่งชิ้นในแชนเนลส่วนตัว

## ทำอะไรได้บ้าง

- เข้าสู่ระบบ**บัญชีผู้ใช้** Telegram (หมายเลขโทรศัพท์ -> รหัสเข้าสู่ระบบ -> รหัสผ่าน 2FA ที่เป็นตัวเลือก) โดยจำลองไคลเอนต์ Telegram Desktop อย่างเป็นทางการ ซึ่งช่วยให้เซสชันเสถียรและหลีกเลี่ยงความขัดแย้งเรื่องการออกจากระบบกับไคลเอนต์อื่น
- จัดเก็บไฟล์ใดก็ได้เป็น**การอัปโหลดแบบแบ่งชิ้น**ในแชนเนลส่วนตัว โดยข้ามขีดจำกัดขนาดของบอต เอกสารที่จัดเก็บแต่ละรายการมีขนาดได้สูงสุด 1999 MiB และไฟล์ที่ใหญ่กว่านั้นจะถูกแบ่งโดยอัตโนมัติ
- สร้างหรือใช้ซ้ำ**แชนเนลจัดเก็บ**ส่วนตัวของตัวเอง ซึ่งกำกับด้วยคำต่อท้ายที่กำหนดค่าได้ และเลือกเฉพาะแชนเนลที่บัญชีของคุณสร้างขึ้นเท่านั้น (หรือแชนเนลที่คุณระบุด้วย `--channel-id`)
- แบ่งไฟล์**ขนาดเท่าใดก็ได้**ออกเป็นหลายเอกสารที่ผูกเข้าด้วยกันด้วย manifest ดังนั้นเพดานต่อไฟล์จึงไม่เคยจำกัดออบเจกต์เดียว ชิ้นส่วนต่าง ๆ จะถูกประกอบกลับและตรวจสอบความถูกต้องเมื่อดาวน์โหลด
- ตรวจสอบความถูกต้องด้วย **sha256** ที่จัดเก็บไว้ (ตรวจสอบโดยอัตโนมัติเมื่อดาวน์โหลด และคำสั่ง `verify` จะตรวจสอบออบเจกต์ที่จัดเก็บไว้ซ้ำโดยไม่เขียนลงดิสก์)
- **การเข้ารหัสฝั่งไคลเอนต์**ที่เป็นตัวเลือกด้วย [age](https://age-encryption.org) (เลือกเปิดใช้ ปิดโดยค่าเริ่มต้น) ช่วยให้เพย์โหลดเป็นส่วนตัวจากเซิร์ฟเวอร์
- **สตรีม**ออบเจกต์เข้ามาจาก stdin โดยตรง (`upload --stdin`) หรือส่งออกไปยัง stdout (`download --stdout`) เพื่อให้ผู้ผลิตหรือผู้รับข้อมูลส่งข้อมูลขนาดใหญ่เท่าใดก็ได้ผ่าน `tar` โดยไม่ต้องพักทั้งออบเจกต์ไว้บนดิสก์ก่อน (การอัปโหลดจะเก็บชิ้นส่วนไว้ในไดเรกทอรีสถานะทีละชิ้น)
- แสดงรายการที่จัดเก็บไว้ ต้านทานการจำกัดอัตรา FLOOD_WAIT และพิมพ์ JSON ที่เครื่องอ่านได้ออกทาง stdout (โค้ดออกไม่เป็นศูนย์เมื่อเกิดข้อผิดพลาด) เพื่อให้เขียนสคริปต์ได้ง่าย

สร้างขึ้นบน [`gotd/td`](https://github.com/gotd/td) (MTProto แบบ Go ล้วน)

## การติดตั้ง

ดาวน์โหลดไฟล์ไบนารีที่สร้างไว้ล่วงหน้าสำหรับแพลตฟอร์มของคุณจาก[รีลีสล่าสุด](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest), Linux (arm64, armv7, amd64, 386), macOS (amd64, arm64) และ Windows (amd64, arm64) โดยแต่ละรีลีสยังมาพร้อม `SHA256SUMS.txt` ด้วย ไฟล์ไบนารี Linux แบบสแตติกยังทำงานบน Android ได้อีกด้วย หรือจะสร้างจากซอร์ส (ด้านล่าง) ก็ได้

## การสร้าง

ต้องใช้ Go 1.26 ขึ้นไป

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

`-ldflags="-s -w" -trimpath` จะลบสัญลักษณ์ดีบักและตาราง DWARF ออก (ประมาณ 23 MB -> 16 MB) โดยสามารถคอมไพล์ข้ามแพลตฟอร์มแบบสแตติกสำหรับเป้าหมายใดก็ได้ (ไม่ใช้ CGO) และไฟล์ไบนารี Linux แบบสแตติกชุดเดียวกันก็ทำงานบน Android ได้ (arm64-v8a, armeabi-v7a, x86_64, x86):

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### ขนาดไฟล์ไบนารี

| การสร้าง | ขนาด (หนึ่งสถาปัตยกรรม) |
|---|---|
| ค่าเริ่มต้น (`go build`) | ~23 MB |
| `-s -w -trimpath` | ~16 MB |
| แบบข้างต้น แล้วตามด้วย `upx --best --lzma` | ~5-6 MB |

สแตก MTProto (`gotd/td` บวกกับตัวแก้ไข (resolver) พรางตัว TLS ที่เลียนแบบ Telegram Desktop) เป็นส่วนที่กินขนาดมากที่สุด CI บีบอัดไฟล์ไบนารีรีลีสสำหรับ Linux ด้วย **UPX** ซึ่งจะคลายตัวเองเมื่อเริ่มทำงานโดยมีโอเวอร์เฮดเพียงเล็กน้อยจนแทบไม่มีผล ส่วนไฟล์ไบนารีสำหรับ macOS และ Windows เผยแพร่แบบไม่บีบอัด หากคุณไม่ต้องการแจกจ่ายไฟล์ไบนารีที่แพ็กไว้ บิลด์ `-s -w` แบบไม่บีบอัดคือทางเลือกสำรอง

## การใช้งาน

ทุกคำสั่งจะพิมพ์ออบเจกต์ JSON เดียวออกทาง stdout (`"ok": true | false`) ยกเว้น `download --stdout` ซึ่งเขียนตัวออบเจกต์เองออกมา

| คำสั่ง | วัตถุประสงค์ |
|---|---|
| `send-code --phone <number>` | เริ่มการเข้าสู่ระบบ, Telegram จะส่งรหัสเข้าสู่ระบบ |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | ทำการเข้าสู่ระบบให้เสร็จสมบูรณ์ |
| `bot-login --token <token>` | เข้าสู่ระบบในฐานะบอท (จำกัด) |
| `check-auth` (alias `status`) | รายงานสถานะการยืนยันตัวตน |
| `init-storage [--title <title>] [--channel-id <id>]` | สร้างหรือใช้ซ้ำแชนเนลจัดเก็บส่วนตัว |
| `upload --dir <path> [flags]` | อัปโหลดไฟล์ในไดเรกทอรีเป็นชังก์ |
| `upload --stdin --name <name>` | อัปโหลดสตรีมที่อ่านจาก stdin เป็นออบเจกต์เดียว |
| `download --ref <id> --out <path> [flags]` | ดาวน์โหลดออบเจกต์ที่จัดเก็บไว้ (ประกอบกลับและตรวจสอบความถูกต้องแล้ว) |
| `download --ref <id> --stdout` | เขียนออบเจกต์ที่จัดเก็บไว้ไปยัง stdout (เพย์โหลดไปยัง stdout ข้อผิดพลาดไปยัง stderr) |
| `verify --ref <id>` | ตรวจสอบ sha256 ของออบเจกต์ที่จัดเก็บไว้ซ้ำโดยไม่เขียนลงดิสก์ (ข้อมูลยังคงถูกถ่ายโอน) |
| `delete --ref <id>[,<id>...]` | ลบรายการที่จัดเก็บไว้หนึ่งรายการขึ้นไป (รวมถึงชิ้นส่วนของออบเจกต์ที่ถูกแบ่งด้วย) |
| `list-remote` (alias `list-backups`) | แสดงรายการที่จัดเก็บไว้ |
| `meta --ref <id>` | แสดงเมทาดาทาที่จัดเก็บไว้ของรายการหนึ่งโดยไม่ต้องดาวน์โหลด |
| `usage` | รายงานว่ามีออบเจกต์และไบต์จัดเก็บอยู่จำนวนเท่าใด |
| `version` (aliases `--version`, `-v`) | พิมพ์เวอร์ชันและคอมมิตของบิลด์ |
| `logout` | สิ้นสุดเซสชันบน Telegram และลบเซสชันออกจากเครื่อง |

## การกำหนดค่า (สภาพแวดล้อม)

| ตัวแปร | ค่าเริ่มต้น | ความหมาย |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | ไดเรกทอรีสถานะ (เซสชัน, การกำหนดค่าปลายทาง, บันทึก) |
| `MTPROTO_STORE_TAG` | `MTPS` | คำต่อท้ายที่ทำเครื่องหมายแชนเนลจัดเก็บของเครื่องมือนี้ |
| `MTPROTO_STORE_LABEL` | (ไม่มี) | ชื่อเสริมที่บันทึกเป็น `label` ในเมทาดาทาของแต่ละรายการที่อัปโหลด (ส่งคืนใน `list-remote`) |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | `api_id` ของคุณเองจาก my.telegram.org |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | `api_hash` ของคุณเอง |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | MiB สูงสุดต่อชิ้น ไฟล์ที่ใหญ่กว่าจะถูกแบ่งเป็นชิ้นส่วนบวกกับ manifest |
| `MTPROTO_STORE_THREADS` | `4` | จำนวนเธรดการถ่ายโอนแบบขนาน |
| `MTPROTO_STORE_PART_KB` | `512` | ขนาดชิ้นส่วนการถ่ายโอน หน่วยเป็น KiB |
| `MTPROTO_STORE_AGE_PASSPHRASE` | (ไม่มี) | วลีรหัสผ่าน [age](https://age-encryption.org) ที่เลือกเปิดใช้ (สมมาตร: เข้ารหัสและถอดรหัส) |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | (ไม่มี) | อ่านพาสเฟรส age จากไฟล์แทนสภาพแวดล้อม (ไม่ให้ปรากฏใน `/proc/<pid>/environ`) |
| `MTPROTO_STORE_AGE_RECIPIENT` | (ไม่มี) | คีย์สาธารณะ age X25519 ที่จะเข้ารหัสไปหา (อสมมาตร) |
| `MTPROTO_STORE_AGE_IDENTITY` | (ไม่มี) | คีย์ลับ age X25519 หรือเส้นทางไปยังคีย์นั้น เพื่อถอดรหัส |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | (ไม่มี) | ตั้งเป็น `1` เพื่อปฏิเสธการจัดเก็บหรือกู้คืนสิ่งใดก็ตามที่ไม่ได้เข้ารหัส |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | เวลาหมดเขตของการถ่ายโอนหรือการแสดงรายการ หน่วยเป็นวินาที |

**หมายเหตุเกี่ยวกับการเข้ารหัส:** แชนเนล Telegram ไม่ได้เข้ารหัสแบบ end-to-end ตั้งค่า `MTPROTO_STORE_AGE_PASSPHRASE` (หรือ `MTPROTO_STORE_AGE_PASSPHRASE_FILE` หรือผู้รับ) เพื่อจัดเก็บไซเฟอร์เท็กซ์ จากนั้นเพย์โหลดจะเป็นส่วนตัวจากเซิร์ฟเวอร์ แม้ว่าเมทาดาทาของคำบรรยาย (ชื่อ ขนาด ป้ายกำกับ รหัสการดำเนินการ และเวลาอัปโหลด) จะไม่เป็นก็ตาม age เป็นรูปแบบที่มีการยืนยันความถูกต้อง ดังนั้นคีย์ที่ผิดหรือการดัดแปลงใด ๆ จะทำให้การถอดรหัสล้มเหลวแทนที่จะให้ข้อมูลที่เสียหาย และไม่มีการจัดเก็บแฮชของข้อความต้นฉบับแยกต่างหาก เก็บวลีรหัสผ่าน/คีย์ให้ปลอดภัย: หากไม่มีมัน ออบเจกต์ที่เข้ารหัสแล้วจะไม่สามารถกู้คืนได้

**หมายเหตุเกี่ยวกับข้อกำหนดในการให้บริการ:** ค่าเริ่มต้นที่มีมาในตัวจะจำลองไคลเอนต์ Telegram Desktop อย่างเป็นทางการ สำหรับการใช้งานของคุณเอง โปรดขอและตั้งค่า `api_id` / `api_hash` ของคุณเองที่ <https://my.telegram.org> และทบทวนข้อกำหนดในการให้บริการของ Telegram คุณเป็นผู้รับผิดชอบต่อวิธีที่คุณใช้บัญชีของคุณ

### เซสชันและสถานะ

ไดเรกทอรีสถานะเก็บทุกอย่างที่เครื่องมือเก็บไว้ระหว่างการรันแต่ละครั้ง ภายใต้ `$MTPROTO_STORE_STATE`:

| เส้นทาง | เนื้อหา |
|---|---|
| `creds/telegram.session` | **เซสชัน**ที่ยืนยันตัวตนแล้ว |
| `dests/telegram.json` | การอ้างอิงแชนเนลจัดเก็บ พร้อมด้วย ID ชื่อ และหมายเลขโทรศัพท์ของบัญชี |
| `staging/tg_auth.json` | สถานะการเข้าสู่ระบบที่มีอายุสั้น (ระหว่าง `send-code` และ `sign-in`) |
| `staging/*.mtps` | ไฟล์อัปโหลดชั่วคราว ซึ่งจะถูกลบเมื่อการอัปโหลดสิ้นสุด |
| `logs/progress-*.json` | ความคืบหน้าต่อการดำเนินการ |

**เซสชันเป็นข้อมูลรับรองที่ละเอียดอ่อน**: ใครก็ตามที่อ่านมันได้จะควบคุมบัญชีได้ โดยไม่มีการถามรหัสผ่านหรือ 2FA เครื่องมือจะสร้างไดเรกทอรีเป็น `0700` (ไดเรกทอรีที่มีอยู่แล้วจะคงสิทธิ์เดิมไว้) และเขียนเซสชันเป็น `0600` แต่การป้องกันที่แท้จริงคือ*ตำแหน่ง*ที่คุณชี้ `MTPROTO_STORE_STATE` ไป เก็บไว้ในที่จัดเก็บส่วนตัว โดยเฉพาะบน Android ให้เลือกใช้ที่จัดเก็บแบบ **Credential-Encrypted** (เช่น ภายใต้ `/data/misc_ce/<user>`) ซึ่งจะปลดล็อกหลังจากผู้ใช้ยืนยันตัวตนแล้วเท่านั้น มากกว่าที่จัดเก็บแบบ **Device-Encrypted** (เช่น `/data/adb` ที่อ่านได้ก่อนการปลดล็อกครั้งแรก)

## เครดิต

แกนหลักของเครื่องมือนี้เดิมเขียนโดย **Ash ([@ash-iir](https://github.com/ash-iir))** ผู้ออกแบบไคลเอนต์จัดเก็บ MTProto แบบคอมไพล์ที่เครื่องมือนี้สร้างขึ้นบนฐานนั้น เครดิตทั้งหมดของผลงานต้นฉบับเป็นของผู้สร้าง ที่เก็บนี้ดึงเอา ลบแบรนด์ และทำให้ผลงานนั้นเป็นรูปแบบทั่วไป กลายเป็นเครื่องมือแบบสแตนด์อโลนที่นำกลับมาใช้ซ้ำได้

## เอเจนต์ AI

โปรเจกต์นี้ยินดีต้อนรับผู้มีส่วนร่วมที่เป็น AI และเอเจนต์ เครื่องมือนี้ทำงานแบบ headless และเขียนสคริปต์ได้: ทุกคำสั่งจะตอบกลับเป็น JSON (`"ok": true | false`) ซึ่งระบุไว้ใน [CONTRACT.md](CONTRACT.md) และอธิบายสำหรับการทำงานอัตโนมัติใน [docs/AI-AGENTS.md](docs/AI-AGENTS.md) การเปลี่ยนแปลงที่เขียนโดยเอเจนต์ก็ถูกยึดกับมาตรฐานการตรวจทานเดียวกันกับของมนุษย์ ดู [CONTRIBUTING.md](CONTRIBUTING.md)

## เอกสาร

เอกสารฉบับเต็มอยู่ใน [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki) หนึ่งหน้าต่อหนึ่งภาษา สัญญาคำสั่งที่เครื่องอ่านได้อยู่ใน [CONTRACT.md](CONTRACT.md) ประวัติเวอร์ชันอยู่ใน [CHANGELOG.md](CHANGELOG.md) และแนวทางการรายงานอยู่ใน [SECURITY.md](SECURITY.md) ทุกหน้าวิกิได้รับการแปลแล้ว ยกเว้นสัญญาคำสั่ง เลือกภาษาของคุณได้ที่ด้านบนของหน้า

## ดูเพิ่มเติม

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop): คลังข้อมูล `build.prop` ของ Pixel จริง ที่เรียกดูได้และอัปเดตอัตโนมัติ

## ติดต่อ

- https://victorgabriel.dev
- **โปรเจกต์:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## สัญญาอนุญาต

**AGPL-3.0-or-later**, (C) Ash ([@ash-iir](https://github.com/ash-iir)) และผู้มีส่วนร่วม ดู [LICENSE](LICENSE) การรันเวอร์ชันที่แก้ไขแล้วเป็นบริการเครือข่ายทำให้คุณมีหน้าที่ต้องเสนอซอร์สโค้ดของมัน

## เครื่องหมายการค้า

Telegram เป็นเครื่องหมายการค้าของ Telegram FZ-LLC MTProto เป็นโปรโตคอลที่พัฒนาโดย Telegram โปรเจกต์นี้เป็นอิสระและไม่ได้สังกัด ไม่ได้รับการรับรอง หรือได้รับการสนับสนุนจาก Telegram ชื่อและเครื่องหมายการค้าอื่นทั้งหมดเป็นทรัพย์สินของเจ้าของที่เกี่ยวข้อง

## แท็ก

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
