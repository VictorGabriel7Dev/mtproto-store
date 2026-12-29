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

# برای عامل‌های هوش مصنوعی

mtproto-store ساخته شده است تا توسط اسکریپت‌ها و عامل‌ها هدایت شود، نه فقط انسان‌ها. این صفحه قرارداد سریع برای یک فراخوانندهٔ خودکار است. مشخصات کامل و مرجع در [CONTRACT.md](../../CONTRACT.md) است.

## قرارداد در یک پاراگراف

هر فرمان دقیقاً یک شیء JSON را روی stdout چاپ می‌کند و هیچ چیز دیگری. این شیء همیشه یک بولینِ `ok` را حمل می‌کند. در صورت موفقیت `ok` برابر `true` است و فیلدهای مخصوص آن فرمان حضور دارند. در صورت شکست `ok` برابر `false` است، یک کد خطای پایدار `code` و یک `message` قابل‌فهم برای انسان تنظیم می‌شوند و فرایند با مقدار غیرصفر خارج می‌شود. stdout را به‌صورت JSON تجزیه کنید، بر اساس `ok` شاخه بزنید و هرگز متن انسانی را استخراج نکنید. تنها استثنا `download --stdout` است: بایت‌های شیء را روی stdout می‌نویسد، در صورت موفقیت JSON چاپ نمی‌کند و شیء خطا را به stderr می‌فرستد.

## هدایت ایمن آن

- برای فیلدها و کدهای خطای دقیقِ هر فرمان، پیش از فراخوانی آن [CONTRACT.md](../../CONTRACT.md) را بخوانید.
- `MTPROTO_STORE_STATE` را به فضای ذخیره‌سازی خصوصی اشاره دهید: نشست را نگه می‌دارد، که یک اعتبارنامهٔ کامل حساب است.
- `send-code` سپس `sign-in` را به‌عنوان یک ورود دومرحله‌ای در نظر بگیرید، وضعیت کوتاه‌عمر در فاصلهٔ میان آن‌ها زیر پوشهٔ وضعیت قرار دارد.
- برای ورودی‌های بزرگ، ابزار یک شیء را به چند بخش به علاوهٔ یک مانیفست تقسیم می‌کند، بنابراین فراخواننده با تنها دستهٔ بازگشتی کار می‌کند، نه با بخش‌های جداگانه.
- برای ذخیرهٔ متن رمزشده `MTPROTO_STORE_AGE_PASSPHRASE` (یا یک گیرنده) را تنظیم و کلید را نگه دارید، بدون آن داده‌ها قابل بازیابی نیستند.
- هنگام محدودسازی Telegram انتظار عقب‌نشینی FLOOD_WAIT را داشته باشید، به عملیات طولانی مهلتی سخاوتمندانه بدهید (`MTPROTO_STORE_TIMEOUT_SEC`).
- فرمان `verify` پس از پایان کار، حتی اگر شیء آسیب دیده باشد، `ok: true` برمی‌گرداند. `verified` را نیز بررسی کنید.

## مشارکت به‌عنوان یک عامل

تغییرهای نوشته‌شده توسط عامل‌ها خوش‌آمد هستند و به همان معیار بازبینیِ تغییرهای انسانی سنجیده می‌شوند. از [CONTRIBUTING.md](../../CONTRIBUTING.md) پیروی کنید: دامنه را باریک نگه دارید، قرارداد JSON را پایدار نگه دارید، `gofmt`، `go vet ./...`، `go test ./...` و `python3 scripts/check-sync.py` را اجرا کنید و درخواست کشش (pull request) را به انگلیسی بنویسید.
