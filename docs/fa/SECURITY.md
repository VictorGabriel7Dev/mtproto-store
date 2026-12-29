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

# سیاست امنیتی

## نسخه‌های پشتیبانی‌شده

تنها آخرین نسخه منتشرشده mtproto-store پشتیبانی می‌شود. لطفاً پیش از گزارش، مشکل را روی آخرین نسخه بازتولید کنید.

## گزارش یک آسیب‌پذیری

به‌صورت خصوصی از طریق یکی از راه‌های تماس زیر گزارش دهید. لطفاً برای یک مشکل امنیتی ایشو عمومی باز نکنید. نسخه باینری، پلتفرم خود و گام‌های بازتولید را بنویسید.

## نکات مربوط به رسیدگی

- فایل نشست محلی یک اعتبارنامهٔ حساس است، هر کسی که بتواند آن را بخواند بدون هیچ رمز عبور یا درخواست 2FA کنترل حساب را در دست می‌گیرد. یک نشست لورفته را به‌عنوان لورفتن کامل حساب در نظر بگیرید و برای پایان‌دادن به آن `logout` را اجرا کنید. اگر پاسخ `"revoked": true` نباشد، Telegram آن را تأیید نکرده است: نشست را از فهرست دستگاه‌ها در یکی از برنامه‌های Telegram پایان دهید.
- کانال‌های Telegram رمزنگاری سرتاسری ندارند. رمزنگاری اختیاری age محموله را از دید سرور محافظت می‌کند، اما فرادادهٔ عنوان (نام، اندازه‌ها، برچسب، شناسهٔ عملیات و زمان آپلود) رمزنگاری نمی‌شود. قالب age احراز اصالت‌شده است، بنابراین دستکاری متن رمزشدهٔ ذخیره‌شده به‌جای تولید متن نادرست باعث شکست رمزگشایی می‌شود. هیچ چکیده‌ای از متن اصلی در عنوان ذخیره نمی‌شود.
- یکپارچگی یک شیء **رمزنشده** به `sha256` ثبت‌شده در عنوان آن متکی است و هر کسی که بتواند در کانال پست بگذارد می‌تواند آن را نیز بنویسد. این برای مدل موردنظر (کانالی خصوصی که فقط شما کنترلش می‌کنید) کافی است. اگر کانال با دیگران مشترک است، از رمزنگاری age با عبارت عبور استفاده کنید و `MTPROTO_STORE_REQUIRE_ENCRYPTION=1` را تنظیم کنید تا شیء رمزنشده‌ای که فرد دیگری پست کرده است رد شود، و نام و اندازهٔ اشیاء را برای همهٔ اعضای کانال قابل‌مشاهده بدانید.
- عبارت عبور یا هویتی که از طریق `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY` داده شود، در محیط فرایند (`/proc/<pid>/environ`) برای هر کسی که بتواند فرایند را بررسی کند خواندنی است. روی میزبان مشترک، `MTPROTO_STORE_AGE_PASSPHRASE_FILE` یا یک فایل هویت را ترجیح دهید. آرگومان‌های فرمان (`--code`، `--password`، `--token`) نیز تا زمانی که فرمان در حال اجراست به همان اندازه خواندنی‌اند.

## راه‌های تماس

- https://victorgabriel.dev
- **پروژه:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
