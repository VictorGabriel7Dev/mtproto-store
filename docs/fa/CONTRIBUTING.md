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

# مشارکت در mtproto-store

از کمک شما برای بهبود mtproto-store سپاسگزاریم. مشارکت‌کنندگان انسانی و مشارکت‌کنندگان هوش مصنوعی یا عامل‌ها به یک اندازه پذیرفته می‌شوند و با همان معیار بازبینی سنجیده می‌شوند ([عامل‌های هوش مصنوعی](AI-AGENTS.md) را ببینید).

## قواعد پایه

- پیش از یک تغییر بزرگ، یک ایشو باز کنید (یا از طریق یکی از راه‌های تماس زیر اطلاع دهید)، تا ابتدا بر سر مسیر توافق شود.
- دامنه را محدود نگه دارید، در هر پول ریکوئست تنها یک رفع اشکال یا یک قابلیت.
- از قراردادهای پروژه پیروی کنید، یعنی کد Go به سبک رایج این زبان (`gofmt` و `go vet` بدون خطا)، قرارداد JSON بدون‌واسط در [CONTRACT.md](../../CONTRACT.md)، توضیحات کوتاه در کد، و بنر پروژه در هر فایل منبع (به‌جز تست‌ها).
- ساخت‌ها همیشه نسخه نهایی هستند، هرگز دیباگ نیستند.
- ترجمه‌ها باید علامت‌های آوایی را حفظ کنند (بدون ساده‌سازی به ASCII)، و `CHANGELOG.md` تنها به انگلیسی می‌ماند.

## ارسال یک تغییر

1. از شاخه پیش‌فرض (`main`) فورک و شاخه بگیرید.
2. تغییر را اعمال کنید، سپس بررسی‌های موجود را اجرا کنید، `gofmt`، `go vet ./...`، `go test ./...` و `python3 scripts/check-sync.py`.
3. در پول ریکوئست توضیح دهید چه چیزی و چرا تغییر کرده است. پیام‌های کامیت را به انگلیسی بنویسید.

## گزارش یک مشکل

- اشکال‌ها: یک ایشو باز کنید و پلتفرم، نسخه باینری و گام‌های بازتولید را بنویسید.
- مسائل امنیتی: یک ایشو عمومی باز نکنید، [SECURITY.md](SECURITY.md) را ببینید.

## راه‌های تماس

- https://victorgabriel.dev
- **پروژه:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
