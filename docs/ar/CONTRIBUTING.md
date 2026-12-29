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

# المساهمة في mtproto-store

شكرًا لمساعدتك في تحسين mtproto-store. المساهمون من البشر ومن الذكاء الاصطناعي أو الوكلاء مرحَّب بهم على قدم المساواة ويخضعون لمعيار المراجعة نفسه (انظر [وكلاء الذكاء الاصطناعي](AI-AGENTS.md)).

## القواعد الأساسية

- افتح مسألة (أو تواصل عبر إحدى جهات الاتصال أدناه) قبل أي تغيير كبير، حتى يُتَّفق على الاتجاه أولًا.
- أبقِ النطاق محدودًا، إصلاح واحد أو ميزة واحدة لكل طلب سحب.
- التزم بأعراف المشروع، أي لغة Go اصطلاحية (`gofmt` و`go vet` دون أخطاء)، وعقد JSON بلا واجهة في [CONTRACT.md](../../CONTRACT.md)، وتعليقات قصيرة في الشيفرة، ولافتة المشروع في كل ملف مصدري (باستثناء الاختبارات).
- البناءات دائمًا نهائية، وليست للتنقيح أبدًا.
- يجب أن تحافظ الترجمات على العلامات التشكيلية (دون تبسيط إلى ASCII)، ويبقى `CHANGELOG.md` بالإنجليزية فقط.

## تقديم تغيير

1. أنشئ نسخة مفرَّعة وفرعًا من الفرع الافتراضي (`main`).
2. أجرِ التغيير، ثم شغّل الفحوص المتاحة، `gofmt` و`go vet ./...` و`go test ./...` و`python3 scripts/check-sync.py`.
3. اشرح ماذا ولماذا في طلب السحب. اكتب رسائل الالتزام بالإنجليزية.

## الإبلاغ عن مشكلة

- العلل: افتح مسألة مع ذكر منصتك وإصدار الملف الثنائي وخطوات إعادة الإنتاج.
- المشكلات الأمنية: لا تفتح مسألة عامة، انظر [SECURITY.md](SECURITY.md).

## جهات الاتصال

- https://victorgabriel.dev
- **المشروع:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
