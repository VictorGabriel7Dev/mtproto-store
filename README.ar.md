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

*استخدم Telegram بوصفه مساحة تخزين كائنات غير محدودة ومجزأة (chunked)، عبر بروتوكول MTProto الأصلي، كملف تنفيذي واحد ومكتفٍ ذاتيًا لواجهة سطر الأوامر (CLI).*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** [English](README.md) | [Português](README.pt.md) | [Español](README.es.md) | [Italiano](README.it.md) | [Deutsch](README.de.md) | [Français](README.fr.md) | [Русский](README.ru.md) | [Bahasa Indonesia](README.id.md) | [Türkçe](README.tr.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Svenska](README.sv.md) | [Čeština](README.cs.md) | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [فارسی](README.fa.md) | [हिन्दी](README.hi.md) | العربية | [ไทย](README.th.md) | [Українська](README.uk.md)

لا Python، ولا bot API، ولا أي بيئة تشغيل خارجية. ملف تنفيذي ثابت (static) واحد مكتوب بلغة Go يسجّل الدخول إلى حساب مستخدم على Telegram عبر MTProto ويخزّن ملفات اعتباطية على هيئة رفعات مجزأة في قناة خاصة.

## ماذا يفعل

- يسجّل الدخول إلى **حساب مستخدم** على Telegram (رقم الهاتف -> رمز الدخول -> كلمة مرور اختيارية للمصادقة الثنائية 2FA)، مع محاكاة عميل Telegram Desktop الرسمي، مما يبقي الجلسات مستقرة ويتجنّب تعارضات تسجيل الخروج مع العملاء الآخرين.
- يخزّن ملفات اعتباطية على هيئة **رفعات مجزأة** في قناة خاصة، متجاوزًا حدود الحجم الخاصة بالـ bot. يتسع كل مستند مخزَّن لما يصل إلى 1999 MiB، وتُقسَّم الملفات الأكبر تلقائيًا.
- ينشئ أو يعيد استخدام **قناة تخزين** خاصة به، موسومة بلاحقة قابلة للتهيئة، ولا يختار إلا القنوات التي أنشأها حسابك (أو القناة التي تحددها عبر `--channel-id`).
- يقسّم ملفات **بأي حجم** عبر عدة مستندات يربطها ملف بيان (manifest)، بحيث لا يحدّ السقف الأقصى لكل ملف أي كائن مفرد؛ وتُعاد الأجزاء تجميعها ويُتحقَّق من سلامتها عند التنزيل.
- يتحقق من السلامة بواسطة **sha256** مخزَّن (يُفحَص تلقائيًا عند التنزيل، ويعيد الأمر `verify` التحقق من كائن مخزَّن دون كتابته على القرص).
- **تشفير اختياري من جانب العميل** باستخدام [age](https://age-encryption.org) (اختياري التفعيل، معطَّل افتراضيًا)، يُبقي الحمولات خاصة عن الخادم.
- **يبث** الكائن مباشرةً من stdin (`upload --stdin`) أو إلى stdout (`download --stdout`)، بحيث يمكن للمنتج أو المستهلك تمرير بيانات بأي حجم عبر `tar` دون تخزين الكائن كاملًا مؤقتًا على القرص (يحتفظ الرفع بجزء واحد فقط في كل مرة داخل دليل الحالة).
- يسرد العناصر المخزَّنة، ويقاوم تقييد FLOOD_WAIT، ويطبع JSON قابلًا للقراءة آليًا على stdout (مع إنهاء بقيمة غير صفرية عند الخطأ) لتسهيل كتابة السكربتات.

مبني على [`gotd/td`](https://github.com/gotd/td) (تنفيذ MTProto بلغة Go خالصة).

## التثبيت

نزّل ملفًا تنفيذيًا مُسبَق البناء لمنصّتك من [أحدث إصدار](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest)، لنظام Linux (arm64، armv7، amd64، 386) و macOS (amd64، arm64) و Windows (amd64، arm64)، ويتضمّن كل إصدار أيضًا `SHA256SUMS.txt`. كما تعمل ملفات Linux التنفيذية الثابتة على Android. أو ابنِه من المصدر (أدناه).

## البناء (Build)

يتطلب Go 1.26 أو أحدث.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

يقوم `-ldflags="-s -w" -trimpath` بإزالة رموز التنقيح وجداول DWARF (نحو 23 ميغابايت -> 16 ميغابايت). وهو يُترجم تقاطعيًا بشكل ثابت لأي هدف (بدون CGO)، وتعمل الملفات التنفيذية الثابتة نفسها الخاصة بـ Linux على Android (arm64-v8a، armeabi-v7a، x86_64، x86):

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### حجم الملف التنفيذي

| البناء | الحجم (معمارية واحدة) |
|---|---|
| الافتراضي (`go build`) | ~23 MB |
| `-s -w -trimpath` | ~16 MB |
| ما سبق، ثم `upx --best --lzma` | ~5-6 MB |

تشكّل حزمة MTProto (أي `gotd/td` إضافةً إلى محلّل تمويه TLS يحاكي Telegram Desktop) الجزء الأكبر من الحجم. يضغط نظام التكامل المستمر (CI) ملفات إصدار Linux التنفيذية باستخدام **UPX**، الذي يفكّ ضغط نفسه ذاتيًا عند بدء التشغيل بعبء لا يُذكر. أما ملفات macOS و Windows التنفيذية فتُنشر غير مضغوطة. وإذا كنت تفضّل عدم توزيع ملفات تنفيذية مضغوطة، فإن بناء `-s -w` غير المضغوط هو البديل.

## الاستخدام

يطبع كل أمر كائن JSON واحدًا على stdout (`"ok": true | false`)، باستثناء `download --stdout` الذي يكتب الكائن نفسه.

| الأمر | الغرض |
|---|---|
| `send-code --phone <number>` | بدء تسجيل الدخول؛ يرسل Telegram رمز الدخول |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | إكمال تسجيل الدخول |
| `bot-login --token <token>` | تسجيل الدخول كبوت (محدود) |
| `check-auth` (الاسم البديل `status`) | الإبلاغ عن حالة المصادقة |
| `init-storage [--title <title>] [--channel-id <id>]` | إنشاء قناة التخزين الخاصة أو إعادة استخدامها |
| `upload --dir <path> [flags]` | يرفع ملفات مجلد على شكل أجزاء |
| `upload --stdin --name <name>` | يرفع تدفقًا يُقرأ من stdin ككائن واحد |
| `download --ref <id> --out <path> [flags]` | تنزيل كائن مخزَّن (يُعاد تجميعه ويُتحقَّق من سلامته) |
| `download --ref <id> --stdout` | يكتب كائنًا مخزَّنًا إلى stdout (الحمولة إلى stdout، والأخطاء إلى stderr) |
| `verify --ref <id>` | إعادة التحقق من sha256 لكائن مخزَّن دون كتابته على القرص (تُنقَل البيانات مع ذلك) |
| `delete --ref <id>[,<id>...]` | حذف عنصر أو أكثر من العناصر المخزَّنة (بما في ذلك أجزاء الكائن المقسَّم) |
| `list-remote` (الاسم البديل `list-backups`) | سرد العناصر المخزَّنة |
| `meta --ref <id>` | عرض البيانات الوصفية المخزَّنة لعنصر واحد دون تنزيله |
| `usage` | الإبلاغ عن عدد الكائنات والبايتات المخزَّنة |
| `version` (aliases `--version`, `-v`) | يطبع إصدار البناء ورقم الـ commit |
| `logout` | إنهاء الجلسة على Telegram وحذفها محليًا |

## التهيئة (متغيرات البيئة)

| المتغير | الافتراضي | المعنى |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | دليل الحالة (الجلسة، تهيئة الوجهة، السجلات) |
| `MTPROTO_STORE_TAG` | `MTPS` | اللاحقة التي تَسِم قنوات التخزين الخاصة بهذه الأداة |
| `MTPROTO_STORE_LABEL` | (لا شيء) | اسم اختياري يُحفَظ كـ `label` في بيانات كل عنصر مرفوع (يُعاد في `list-remote`) |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | `api_id` الخاص بك من my.telegram.org |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | `api_hash` الخاص بك |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | الحد الأقصى بالميغابايت (MiB) لكل جزء؛ ويُقسَّم الملف الأكبر إلى أجزاء مع ملف بيان (manifest) |
| `MTPROTO_STORE_THREADS` | `4` | عدد خيوط النقل المتوازية |
| `MTPROTO_STORE_PART_KB` | `512` | حجم جزء النقل، بالكيلوبايت (KiB) |
| `MTPROTO_STORE_AGE_PASSPHRASE` | (لا شيء) | عبارة مرور [age](https://age-encryption.org) اختيارية (تناظرية: تشفّر وتفكّ التشفير) |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | (لا شيء) | يقرأ عبارة مرور age من ملف بدلًا من البيئة (يُبقيها خارج `/proc/<pid>/environ`) |
| `MTPROTO_STORE_AGE_RECIPIENT` | (لا شيء) | مفتاح/مفاتيح age X25519 العامة للتشفير إليها (غير تناظري) |
| `MTPROTO_STORE_AGE_IDENTITY` | (لا شيء) | مفتاح age X25519 السري، أو مسار إليه، لفك التشفير |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | (لا شيء) | اضبطه على `1` لرفض تخزين أو استعادة أي شيء غير مشفَّر |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | مهلة عملية النقل أو السرد، بالثواني |

**ملاحظة بخصوص التشفير:** قنوات Telegram ليست مشفَّرة من طرف إلى طرف. اضبط `MTPROTO_STORE_AGE_PASSPHRASE` (أو `MTPROTO_STORE_AGE_PASSPHRASE_FILE`، أو مستلِمًا) لتخزين نص مشفَّر، وعندئذٍ تكون الحمولة خاصة عن الخادم، وإن لم تكن البيانات الوصفية للتسمية التوضيحية (الاسم والأحجام وتسمية العنصر ومعرّف العملية ووقت الرفع) كذلك. صيغة age موثَّقة، لذا يؤدي المفتاح الخاطئ أو أي عبث إلى فشل فك التشفير بدلًا من إنتاج بيانات تالفة، ولا تُخزَّن أي بصمة منفصلة للنص الأصلي. احتفظ بعبارة المرور/المفتاح في أمان: فبدونها لا يمكن استعادة الكائنات المشفَّرة.

**ملاحظة بخصوص شروط الخدمة:** تحاكي القيم الافتراضية المدمجة عميل Telegram Desktop الرسمي. ولعمليات النشر الخاصة بك، احصل على `api_id` / `api_hash` الخاص بك واضبطه على <https://my.telegram.org> وراجع شروط خدمة Telegram. أنت المسؤول عن كيفية استخدامك لحسابك.

### الجلسات والحالة

يحتفظ دليل الحالة بكل ما تبقيه الأداة بين عمليات التشغيل، تحت `$MTPROTO_STORE_STATE`:

| المسار | المحتوى |
|---|---|
| `creds/telegram.session` | **الجلسة** المصادَق عليها |
| `dests/telegram.json` | مرجع قناة التخزين، إضافةً إلى معرّف الحساب واسمه ورقم هاتفه |
| `staging/tg_auth.json` | حالة دخول قصيرة العمر (بين `send-code` و `sign-in`) |
| `staging/*.mtps` | ملفات رفع مؤقتة، تُحذَف عند انتهاء الرفع |
| `logs/progress-*.json` | تقدّم كل عملية على حدة |

**الجلسة بيانات اعتماد حساسة**: فأي شخص يستطيع قراءتها يتحكم في الحساب، دون أي مطالبة بكلمة مرور أو مصادقة ثنائية. تنشئ الأداة الدليل بالصلاحية `0700` (ويحتفظ الدليل الموجود مسبقًا بصلاحياته) وتكتب الجلسة بالصلاحية `0600`، لكن الحماية الحقيقية تكمن في *أين* توجّه `MTPROTO_STORE_STATE`. احتفظ بها على مساحة تخزين خاصة. وعلى Android تحديدًا، فضّل التخزين **المشفَّر ببيانات الاعتماد (Credential-Encrypted)** (مثلًا تحت `/data/misc_ce/<user>`)، الذي لا يُفتَح إلا بعد مصادقة المستخدم، على التخزين **المشفَّر بالجهاز (Device-Encrypted)** (مثل `/data/adb`، القابل للقراءة قبل أول فتح للقفل).

## شكر وتقدير

كُتب جوهر هذه الأداة في الأصل على يد **Ash ([@ash-iir](https://github.com/ash-iir))**، الذي صمّم عميل تخزين MTProto المُترجَم الذي بُنيت عليه. والفضل الكامل في العمل الأصلي يعود إلى مؤلفه. ويستخرج هذا المستودع ذلك العمل ويجرّده من العلامة التجارية ويعمّمه ليصبح أداة مستقلة وقابلة لإعادة الاستخدام.

## عملاء الذكاء الاصطناعي

يرحّب هذا المشروع بمساهمي الذكاء الاصطناعي والعملاء. الأداة بلا واجهة (headless) وقابلة للبرمجة النصية: يجيب كل أمر بصيغة JSON (`"ok": true | false`)، وهي موصوفة في [CONTRACT.md](CONTRACT.md) ومشروحة للأتمتة في [docs/AI-AGENTS.md](docs/AI-AGENTS.md). وتخضع التغييرات التي يكتبها العملاء لمعيار المراجعة نفسه الذي تخضع له تغييرات البشر، انظر [CONTRIBUTING.md](CONTRIBUTING.md).

## التوثيق

التوثيق الكامل موجود في [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki)، صفحة واحدة لكل لغة. عقد الأوامر القابل للقراءة آليًا في [CONTRACT.md](CONTRACT.md)، وتاريخ الإصدارات في [CHANGELOG.md](CHANGELOG.md)، وإرشادات الإبلاغ في [SECURITY.md](SECURITY.md). جميع صفحات الويكي مترجَمة باستثناء عقد الأوامر، اختر لغتك من أعلى الصفحة.

## انظر أيضًا

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop): أرشيف قابل للتصفح ومُحدَّث تلقائيًا لبيانات `build.prop` حقيقية من أجهزة Pixel.

## التواصل

- https://victorgabriel.dev
- **المشروع:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## الترخيص

**AGPL-3.0-or-later**، (C) Ash ([@ash-iir](https://github.com/ash-iir)) والمساهمون. انظر [LICENSE](LICENSE). إن تشغيل نسخة معدَّلة كخدمة شبكية يُلزمك بتقديم شِفرتها المصدرية.

## العلامات التجارية

Telegram علامة تجارية لشركة Telegram FZ-LLC. وMTProto بروتوكول طوّرته Telegram. هذا المشروع مستقل وليس تابعًا لـ Telegram ولا معتمَدًا منها ولا مموَّلًا من قِبلها. وجميع الأسماء والعلامات التجارية الأخرى ملك لأصحابها المعنيين.

## الوسوم

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
