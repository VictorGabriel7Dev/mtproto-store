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

*از Telegram به عنوان یک فضای ذخیره‌سازی شیءگرای نامحدود و تکه‌تکه (chunked) استفاده کنید، از طریق پروتکل بومی MTProto، به صورت یک باینری CLI مستقل و خودبسنده.*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** [English](README.md) | [Português](README.pt.md) | [Español](README.es.md) | [Italiano](README.it.md) | [Deutsch](README.de.md) | [Français](README.fr.md) | [Русский](README.ru.md) | [Bahasa Indonesia](README.id.md) | [Türkçe](README.tr.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Svenska](README.sv.md) | [Čeština](README.cs.md) | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | فارسی | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [ไทย](README.th.md) | [Українська](README.uk.md)

نه Python، نه bot API و نه هیچ محیط اجرای خارجی. یک باینری ایستای Go واحد که از طریق MTProto به یک حساب کاربری Telegram وارد می‌شود و فایل‌های دلخواه را به صورت آپلودهای تکه‌تکه در یک کانال خصوصی ذخیره می‌کند.

## چه کاری انجام می‌دهد

- به یک **حساب کاربری** Telegram وارد می‌شود (شماره تلفن -> کد ورود -> رمز اختیاری ۲ مرحله‌ای)، و کلاینت رسمی Telegram Desktop را شبیه‌سازی می‌کند که نشست‌ها را پایدار نگه می‌دارد و از تداخل خروج با سایر کلاینت‌ها جلوگیری می‌کند.
- فایل‌های دلخواه را به صورت **آپلودهای تکه‌تکه** در یک کانال خصوصی ذخیره می‌کند و محدودیت‌های حجمی bot را دور می‌زند. هر سند ذخیره‌شده حداکثر 1999 MiB را در خود جای می‌دهد و فایل‌های بزرگ‌تر به‌طور خودکار تقسیم می‌شوند.
- **کانال ذخیره‌سازی** خصوصی خودش را می‌سازد یا دوباره استفاده می‌کند، که با یک پسوند قابل‌پیکربندی برچسب‌گذاری شده است، و تنها کانال‌هایی را برمی‌گزیند که حساب شما ساخته است (یا کانالی که با `--channel-id` تعیین می‌کنید).
- فایل‌هایی **با هر اندازه** را در چندین سند که با یک مانیفست به هم پیوند خورده‌اند تقسیم می‌کند، به طوری که سقف هر فایل هرگز یک شیء واحد را محدود نمی‌کند؛ بخش‌ها هنگام دانلود بازسازی و از نظر صحت بررسی می‌شوند.
- صحت را با یک **sha256** ذخیره‌شده تأیید می‌کند (هنگام دانلود به‌طور خودکار بررسی می‌شود، و فرمان `verify` یک شیء ذخیره‌شده را بدون نوشتن آن روی دیسک دوباره بررسی می‌کند).
- **رمزنگاری اختیاری سمت‌کلاینت** با [age](https://age-encryption.org) (اختیاری، به‌طور پیش‌فرض خاموش)، که محموله‌ها را از دید سرور خصوصی نگه می‌دارد.
- یک شیء را مستقیماً از stdin (`upload --stdin`) یا به stdout (`download --stdout`) به‌صورت **جریانی** منتقل می‌کند، تا تولیدکننده یا مصرف‌کننده بتواند داده‌هایی با هر اندازه را بدون ذخیرهٔ موقت کل شیء روی دیسک از `tar` عبور دهد (هنگام آپلود، در هر لحظه تنها یک بخش در پوشهٔ وضعیت نگه داشته می‌شود).
- موارد ذخیره‌شده را فهرست می‌کند، در برابر محدودسازی FLOOD_WAIT مقاومت می‌کند و برای سهولت اسکریپت‌نویسی، JSON قابل‌خواندن توسط ماشین را روی stdout چاپ می‌کند (در صورت خطا با کد خروج غیرصفر).

ساخته‌شده بر پایهٔ [`gotd/td`](https://github.com/gotd/td) (پیاده‌سازی MTProto به صورت کاملاً Go).

## نصب

یک باینری از پیش‌ساخته برای پلتفرم خود را از [آخرین انتشار](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest) دانلود کنید، برای Linux (arm64، armv7، amd64، 386)، macOS (amd64، arm64) و Windows (amd64، arm64)، و هر انتشار همچنین `SHA256SUMS.txt` را ارائه می‌دهد. باینری‌های ایستای Linux روی Android نیز اجرا می‌شوند. یا از منبع بسازید (در ادامه).

## ساخت (Build)

به Go 1.26 یا جدیدتر نیاز دارد.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

`-ldflags="-s -w" -trimpath` نمادهای اشکال‌زدایی و جداول DWARF را حذف می‌کند (حدود ۲۳ مگابایت -> ۱۶ مگابایت). این دستور به صورت ایستا برای هر هدفی کراس‌کامپایل می‌شود (بدون CGO)، و همان باینری‌های ایستای Linux روی Android هم اجرا می‌شوند (arm64-v8a، armeabi-v7a، x86_64، x86):

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### اندازهٔ باینری

| ساخت | اندازه (یک معماری) |
|---|---|
| پیش‌فرض (`go build`) | ~23 MB |
| `-s -w -trimpath` | ~16 MB |
| مورد بالا، سپس `upx --best --lzma` | ~5-6 MB |

پشتهٔ MTProto (یعنی `gotd/td` به علاوهٔ یک تحلیل‌گر استتار TLS که Telegram Desktop را تقلید می‌کند) بخش عمدهٔ حجم را تشکیل می‌دهد. CI باینری‌های انتشار Linux را با **UPX** فشرده می‌کند، که هنگام راه‌اندازی خودش را با سرباری ناچیز باز می‌کند. باینری‌های macOS و Windows فشرده‌نشده منتشر می‌شوند. اگر ترجیح می‌دهید باینری‌های بسته‌بندی‌شده را توزیع نکنید، ساخت فشرده‌نشدهٔ `-s -w` گزینهٔ جایگزین است.

## استفاده

هر فرمان یک شیء JSON واحد را روی stdout چاپ می‌کند (`"ok": true | false`)، به‌جز `download --stdout` که خود شیء را می‌نویسد.

| فرمان | هدف |
|---|---|
| `send-code --phone <number>` | آغاز ورود؛ Telegram کد ورود را می‌فرستد |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | تکمیل ورود |
| `bot-login --token <token>` | ورود به‌عنوان بات (محدود) |
| `check-auth` (نام مستعار `status`) | گزارش وضعیت احراز هویت |
| `init-storage [--title <title>] [--channel-id <id>]` | ساخت یا استفادهٔ دوباره از کانال ذخیره‌سازی خصوصی |
| `upload --dir <path> [flags]` | فایل‌های یک پوشه را تکه‌تکه بارگذاری می‌کند |
| `upload --stdin --name <name>` | جریانی را که از stdin خوانده می‌شود به‌عنوان یک شیء واحد بارگذاری می‌کند |
| `download --ref <id> --out <path> [flags]` | دانلود یک شیء ذخیره‌شده (بازسازی‌شده و با صحت تأییدشده) |
| `download --ref <id> --stdout` | یک شیء ذخیره‌شده را در stdout می‌نویسد (داده در stdout، خطاها در stderr) |
| `verify --ref <id>` | بررسی دوبارهٔ sha256 یک شیء ذخیره‌شده بدون نوشتن آن روی دیسک (داده‌ها همچنان منتقل می‌شوند) |
| `delete --ref <id>[,<id>...]` | حذف یک یا چند مورد ذخیره‌شده (از جمله بخش‌های یک شیء تقسیم‌شده) |
| `list-remote` (نام مستعار `list-backups`) | فهرست‌کردن موارد ذخیره‌شده |
| `meta --ref <id>` | نمایش فراداده ذخیره‌شده یک مورد بدون دانلود آن |
| `usage` | گزارش تعداد اشیاء و بایت‌های ذخیره‌شده |
| `version` (aliases `--version`, `-v`) | نسخه و کامیت ساخت را چاپ می‌کند |
| `logout` | پایان‌دادن به نشست در Telegram و حذف آن از دستگاه محلی |

## پیکربندی (متغیرهای محیطی)

| متغیر | پیش‌فرض | معنی |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | پوشهٔ وضعیت (نشست، پیکربندی مقصد، لاگ‌ها) |
| `MTPROTO_STORE_TAG` | `MTPS` | پسوندی که کانال‌های ذخیره‌سازی این ابزار را نشانه‌گذاری می‌کند |
| `MTPROTO_STORE_LABEL` | (هیچ) | نام اختیاری که به‌صورت `label` در فراداده هر مورد بارگذاری‌شده ذخیره می‌شود (در `list-remote` برگردانده می‌شود) |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | `api_id` شخصی شما از my.telegram.org |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | `api_hash` شخصی شما |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | حداکثر MiB برای هر بخش؛ فایل بزرگ‌تر به چند بخش به علاوهٔ یک مانیفست تقسیم می‌شود |
| `MTPROTO_STORE_THREADS` | `4` | تعداد رشته‌های انتقال موازی |
| `MTPROTO_STORE_PART_KB` | `512` | اندازهٔ بخش انتقال، بر حسب KiB |
| `MTPROTO_STORE_AGE_PASSPHRASE` | (هیچ) | عبارت‌عبور [age](https://age-encryption.org) اختیاری (متقارن: رمزگذاری و رمزگشایی) |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | (هیچ) | عبارت عبور age را به‌جای محیط از یک فایل می‌خواند (آن را از `/proc/<pid>/environ` دور نگه می‌دارد) |
| `MTPROTO_STORE_AGE_RECIPIENT` | (هیچ) | کلید(های) عمومی age X25519 برای رمزگذاری به سوی آن (نامتقارن) |
| `MTPROTO_STORE_AGE_IDENTITY` | (هیچ) | کلید خصوصی age X25519، یا مسیری به آن، برای رمزگشایی |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | (هیچ) | برای خودداری از ذخیره یا بازیابی هر چیز رمزنشده، آن را روی `1` تنظیم کنید |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | مهلت یک انتقال یا فهرست‌گیری، بر حسب ثانیه |

**نکتهٔ مربوط به رمزنگاری:** کانال‌های Telegram رمزنگاری سرتاسری ندارند. برای ذخیرهٔ متن رمزشده `MTPROTO_STORE_AGE_PASSPHRASE` (یا `MTPROTO_STORE_AGE_PASSPHRASE_FILE`، یا یک گیرنده) را تنظیم کنید، آنگاه محموله از دید سرور خصوصی است، هرچند فرادادهٔ عنوان (نام، اندازه‌ها، برچسب، شناسهٔ عملیات و زمان آپلود) چنین نیست. قالب age احراز اصالت‌شده است، بنابراین کلید نادرست یا هرگونه دستکاری به‌جای تولید بایت‌های خراب باعث شکست رمزگشایی می‌شود و هیچ چکیدهٔ جداگانه‌ای از متن اصلی ذخیره نمی‌شود. عبارت‌عبور/کلید را ایمن نگه دارید: بدون آن، اشیاء رمزشده قابل بازیابی نیستند.

**نکتهٔ مربوط به شرایط خدمات:** مقادیر پیش‌فرض داخلی، کلاینت رسمی Telegram Desktop را شبیه‌سازی می‌کنند. برای استقرارهای خودتان، `api_id` / `api_hash` شخصی خود را در <https://my.telegram.org> دریافت و تنظیم کنید و شرایط خدمات Telegram را مرور کنید. شما مسئول نحوهٔ استفاده از حساب خود هستید.

### نشست‌ها و وضعیت

پوشهٔ وضعیت هر چیزی را که ابزار بین اجراها نگه می‌دارد، در زیر `$MTPROTO_STORE_STATE` ذخیره می‌کند:

| مسیر | محتوا |
|---|---|
| `creds/telegram.session` | **نشست** احراز هویت‌شده |
| `dests/telegram.json` | ارجاع کانال ذخیره‌سازی، به‌علاوهٔ شناسه، نام و شمارهٔ تلفن حساب |
| `staging/tg_auth.json` | وضعیت کوتاه‌عمر ورود (بین `send-code` و `sign-in`) |
| `staging/*.mtps` | فایل‌های موقت آپلود، که با پایان آپلود حذف می‌شوند |
| `logs/progress-*.json` | پیشرفت به ازای هر عملیات |

**نشست یک اعتبارنامهٔ حساس است**: هر کسی که بتواند آن را بخواند، بدون هیچ درخواست رمز یا ۲ مرحله‌ای، حساب را در کنترل می‌گیرد. ابزار پوشه را با `0700` می‌سازد (پوشه‌ای که از قبل وجود دارد مجوزهای خود را حفظ می‌کند) و نشست را با `0600` می‌نویسد، اما محافظت واقعی به این بستگی دارد که `MTPROTO_STORE_STATE` را به *کجا* اشاره می‌دهید. آن را روی فضای ذخیره‌سازی خصوصی نگه دارید. به‌طور خاص در Android، فضای ذخیره‌سازی **رمزنگاری‌شده با اعتبارنامه (Credential-Encrypted)** را (برای نمونه زیر `/data/misc_ce/<user>`) که تنها پس از احراز هویت کاربر باز می‌شود، به فضای ذخیره‌سازی **رمزنگاری‌شده با دستگاه (Device-Encrypted)** (برای نمونه `/data/adb` که پیش از نخستین باز شدن قفل هم قابل‌خواندن است) ترجیح دهید.

## سپاسگزاری

هستهٔ این ابزار در اصل توسط **Ash ([@ash-iir](https://github.com/ash-iir))** نوشته شده است، کسی که کلاینت ذخیره‌سازی کامپایل‌شدهٔ MTProto را که این ابزار بر پایهٔ آن ساخته شده طراحی کرد. تمام اعتبارِ کار اصلی به نویسندهٔ آن تعلق دارد. این مخزن آن کار را استخراج، از نشان تجاری پاک و به یک ابزار مستقل و قابل‌استفادهٔ دوباره تعمیم می‌دهد.

## عامل‌های هوش مصنوعی

این پروژه از مشارکت‌کنندگان هوش مصنوعی و عامل‌ها استقبال می‌کند. این ابزار بدون رابط گرافیکی (headless) و قابل‌اسکریپت است: هر فرمان به‌صورت JSON پاسخ می‌دهد (`"ok": true | false`)، که در [CONTRACT.md](CONTRACT.md) مشخص شده و برای خودکارسازی در [docs/AI-AGENTS.md](docs/AI-AGENTS.md) توضیح داده شده است. تغییرهای نوشته‌شده توسط عامل‌ها نیز به همان معیار بازبینیِ تغییرهای انسانی سنجیده می‌شوند، به [CONTRIBUTING.md](CONTRIBUTING.md) مراجعه کنید.

## مستندات

مستندات کامل در [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki) قرار دارد، یک صفحه برای هر زبان. قرارداد فرمانِ قابل‌خواندن توسط ماشین در [CONTRACT.md](CONTRACT.md)، تاریخچهٔ نسخه‌ها در [CHANGELOG.md](CHANGELOG.md) و راهنمای گزارش‌دهی در [SECURITY.md](SECURITY.md) است. همهٔ صفحه‌های ویکی به‌جز قرارداد فرمان ترجمه شده‌اند، زبان خود را در بالای صفحه انتخاب کنید.

## همچنین ببینید

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop): یک آرشیو قابل‌مرور و به‌طور خودکار به‌روزرسانی‌شده از دادهٔ واقعی `build.prop` دستگاه‌های Pixel.

## تماس‌ها

- https://victorgabriel.dev
- **پروژه:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## مجوز

**AGPL-3.0-or-later**، (C) Ash ([@ash-iir](https://github.com/ash-iir)) و مشارکت‌کنندگان. به [LICENSE](LICENSE) مراجعه کنید. اجرای یک نسخهٔ تغییریافته به عنوان یک سرویس شبکه‌ای، شما را موظف می‌کند که کد منبع آن را ارائه دهید.

## علائم تجاری

Telegram علامت تجاری Telegram FZ-LLC است. MTProto پروتکلی است که توسط Telegram توسعه داده شده است. این پروژه مستقل است و به Telegram وابسته نیست و مورد تأیید یا حمایت مالی آن قرار ندارد. همهٔ نام‌ها و علائم تجاری دیگر، دارایی صاحبان مربوط به خودشان هستند.

## برچسب‌ها

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
