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

# لعملاء الذكاء الاصطناعي

صُمّمت mtproto-store لتُقاد بالسكربتات والعملاء، لا البشر وحدهم. هذه الصفحة هي العقد السريع لمُستدعٍ آلي. والمواصفة الكاملة والمرجعية هي [CONTRACT.md](../../CONTRACT.md).

## العقد في فقرة واحدة

يطبع كل أمر كائن JSON واحدًا بالضبط على stdout ولا شيء غير ذلك. ويحمل الكائن دائمًا قيمة منطقية `ok`. عند النجاح تكون `ok` بقيمة `true` وتحضر الحقول الخاصة بالأمر. وعند الفشل تكون `ok` بقيمة `false`، ويُضبَط رمز خطأ ثابت `code` و`message` مقروءة للبشر، وتنتهي العملية بقيمة غير صفرية. حلّل stdout على أنه JSON، وتفرّع بناءً على `ok`، ولا تقتطع أبدًا نصًا موجّهًا للبشر. الاستثناء الوحيد هو `download --stdout`: يكتب بايتات الكائن إلى stdout، ولا يطبع JSON عند النجاح، ويرسل كائن الخطأ إلى stderr.

## قيادتها بأمان

- اقرأ [CONTRACT.md](../../CONTRACT.md) للتعرف على الحقول ورموز الأخطاء الدقيقة لكل أمر قبل استدعائه.
- وجِّه `MTPROTO_STORE_STATE` إلى مساحة تخزين خاصة: فهي تحتفظ بالجلسة، وهي بيانات اعتماد كاملة للحساب.
- تعامل مع `send-code` ثم `sign-in` بوصفهما تسجيل دخول من خطوتين، إذ تعيش الحالة قصيرة العمر بينهما تحت دليل الحالة.
- بالنسبة للمدخلات الكبيرة، تقسّم الأداة الكائن إلى أجزاء مع ملف بيان (manifest)، فيعمل المُستدعي بالمقبض الواحد المُعاد، لا بالأجزاء المفردة.
- اضبط `MTPROTO_STORE_AGE_PASSPHRASE` (أو مستلِمًا) لتخزين نص مشفَّر، واحتفظ بالمفتاح، فبدونه لا يمكن استعادة البيانات.
- توقّع تراجع FLOOD_WAIT عند تقييد Telegram، وامنح العمليات الطويلة مهلة سخية (`MTPROTO_STORE_TIMEOUT_SEC`).
- يُرجع `verify` عند اكتماله `ok: true` حتى لو كان الكائن تالفًا. تحقق من `verified` أيضًا.

## المساهمة بوصفك عميلًا

التغييرات التي يكتبها العملاء مُرحَّب بها وتخضع لمعيار المراجعة نفسه الذي تخضع له تغييرات البشر. اتبع [CONTRIBUTING.md](../../CONTRIBUTING.md): أبقِ النطاق ضيقًا، وأبقِ عقد JSON مستقرًا، وشغّل `gofmt` و`go vet ./...` و`go test ./...` و`python3 scripts/check-sync.py`، واكتب طلب السحب بالإنجليزية.
