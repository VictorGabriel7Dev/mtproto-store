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

# سياسة الأمان

## الإصدارات المدعومة

يُدعَم فقط أحدث إصدار صادر من mtproto-store. يُرجى إعادة إنتاج المشكلة على أحدث إصدار قبل الإبلاغ.

## الإبلاغ عن ثغرة

أبلِغ بشكل خاص عبر إحدى جهات الاتصال أدناه. يُرجى عدم فتح مسألة عامة بخصوص مشكلة أمنية. اذكر إصدار الملف الثنائي ومنصتك وخطوات إعادة الإنتاج.

## ملاحظات حول المعالجة

- ملف الجلسة المحلي هو بيانات اعتماد حساسة، فأي شخص يستطيع قراءته يتحكم في الحساب دون أي كلمة مرور أو مطالبة بالتحقق بخطوتين. عامِل أي جلسة مسرَّبة على أنها اختراق كامل للحساب وشغّل `logout` لإنهائها. إذا لم يكن الرد `"revoked": true`، فإن Telegram لم يؤكد ذلك: أنهِ الجلسة من قائمة الأجهزة في أحد تطبيقات Telegram.
- قنوات Telegram ليست مشفَّرة من طرف إلى طرف. يحمي تشفير age الاختياري الحمولة من الخادم، لكن بيانات التعريف الخاصة بالتسمية التوضيحية (الاسم والأحجام وتسمية العنصر ومعرّف العملية ووقت الرفع) غير مشفَّرة. صيغة age موثَّقة، لذا يؤدي العبث بالنص المشفَّر المخزَّن إلى فشل فك التشفير بدلًا من إنتاج نص خاطئ. ولا تُخزَّن أي بصمة للنص الأصلي في التسمية التوضيحية.
- تعتمد سلامة الكائن **غير المشفَّر** على `sha256` المسجَّل في تسميته التوضيحية، والذي يستطيع كتابته أيضًا أي شخص يمكنه النشر في القناة. هذا كافٍ للنموذج المقصود (قناة خاصة تتحكم فيها وحدك). إذا كانت القناة مشتركة مع آخرين، فاستخدم تشفير age مع عبارة مرور واضبط `MTPROTO_STORE_REQUIRE_ENCRYPTION=1`، بحيث يُرفَض أي كائن غير مشفَّر ينشره شخص آخر، واعتبر أسماء الكائنات وأحجامها مرئية لجميع أعضاء القناة.
- يمكن لأي شخص قادر على فحص العملية قراءة عبارة المرور أو الهوية الممرَّرة عبر `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY` من بيئة العملية (`/proc/<pid>/environ`). على جهاز مشترك، يُفضَّل استخدام `MTPROTO_STORE_AGE_PASSPHRASE_FILE` أو ملف هوية. كما أن وسائط الأوامر (`--code` و`--password` و`--token`) قابلة للقراءة بالقدر نفسه أثناء تشغيل الأمر.

## جهات الاتصال

- https://victorgabriel.dev
- **المشروع:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
