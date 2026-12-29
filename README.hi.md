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

*Telegram को असीमित, खंडित (chunked) ऑब्जेक्ट स्टोरेज के रूप में उपयोग करें, मूल MTProto प्रोटोकॉल के माध्यम से, एक अकेली स्व-निहित CLI बाइनरी के रूप में।*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** [English](README.md) | [Português](README.pt.md) | [Español](README.es.md) | [Italiano](README.it.md) | [Deutsch](README.de.md) | [Français](README.fr.md) | [Русский](README.ru.md) | [Bahasa Indonesia](README.id.md) | [Türkçe](README.tr.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Svenska](README.sv.md) | [Čeština](README.cs.md) | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [فارسی](README.fa.md) | हिन्दी | [العربية](README.ar.md) | [ไทย](README.th.md) | [Українська](README.uk.md)

न Python, न bot API, न कोई बाहरी रनटाइम। एक अकेली स्थिर (static) Go बाइनरी जो MTProto के माध्यम से एक Telegram उपयोगकर्ता खाते में लॉग इन करती है और मनमानी फ़ाइलों को एक निजी चैनल में खंडित अपलोड के रूप में संग्रहीत करती है।

## यह क्या करता है

- एक Telegram **उपयोगकर्ता खाते** में लॉग इन करता है (फ़ोन नंबर -> लॉगिन कोड -> वैकल्पिक 2FA पासवर्ड), जो आधिकारिक Telegram Desktop क्लाइंट का अनुकरण करता है, जिससे सत्र स्थिर रहते हैं और अन्य क्लाइंट के साथ लॉगआउट का टकराव नहीं होता।
- मनमानी फ़ाइलों को एक निजी चैनल में **खंडित अपलोड** के रूप में संग्रहीत करता है, जिससे bot की आकार सीमाएँ पार हो जाती हैं। प्रत्येक संग्रहीत दस्तावेज़ में अधिकतम 1999 MiB आता है, और इससे बड़ी फ़ाइलें अपने आप विभाजित हो जाती हैं।
- अपना स्वयं का निजी **स्टोरेज चैनल** बनाता या पुनः उपयोग करता है, जिसे एक विन्यास-योग्य प्रत्यय से टैग किया जाता है, और केवल वही चैनल चुनता है जो आपके खाते ने बनाए हैं (या वह चैनल जिसे आप `--channel-id` से तय करते हैं)।
- **किसी भी आकार** की फ़ाइलों को एक मेनिफ़ेस्ट से जुड़े कई दस्तावेज़ों में विभाजित करता है, जिससे प्रति-फ़ाइल सीमा किसी एक ऑब्जेक्ट को कभी सीमित नहीं करती, भागों को डाउनलोड के समय पुनः जोड़ा जाता है और अखंडता की जाँच की जाती है।
- एक संग्रहीत **sha256** से अखंडता सत्यापित करता है (डाउनलोड पर स्वतः जाँचा जाता है, `verify` कमांड किसी संग्रहीत ऑब्जेक्ट को डिस्क पर लिखे बिना उसकी फिर से जाँच करता है)।
- [age](https://age-encryption.org) के साथ वैकल्पिक **क्लाइंट-साइड एन्क्रिप्शन** (वैकल्पिक रूप से सक्षम, डिफ़ॉल्ट रूप से बंद), जो पेलोड को सर्वर से निजी बनाए रखता है।
- किसी ऑब्जेक्ट को सीधे stdin से (`upload --stdin`) या stdout पर (`download --stdout`) **स्ट्रीम** करता है, ताकि डेटा बनाने या लेने वाला प्रोग्राम पूरे ऑब्जेक्ट को पहले डिस्क पर रखे बिना कितना भी बड़ा डेटा `tar` के ज़रिए पाइप कर सके (अपलोड के दौरान स्थिति निर्देशिका में एक समय में केवल एक भाग रहता है)।
- संग्रहीत वस्तुओं की सूची बनाता है, FLOOD_WAIT थ्रॉटलिंग का सामना करता है, और स्क्रिप्टिंग को आसान बनाने के लिए मशीन-पठनीय JSON को stdout पर प्रिंट करता है (त्रुटि पर गैर-शून्य एग्ज़िट के साथ)।

[`gotd/td`](https://github.com/gotd/td) (शुद्ध-Go MTProto) पर आधारित।

## इंस्टॉल

अपने प्लेटफ़ॉर्म के लिए एक पूर्व-निर्मित बाइनरी [नवीनतम रिलीज़](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest) से डाउनलोड करें, Linux (arm64, armv7, amd64, 386), macOS (amd64, arm64) और Windows (amd64, arm64) के लिए, तथा प्रत्येक रिलीज़ `SHA256SUMS.txt` भी प्रदान करती है। स्थिर Linux बाइनरियाँ Android पर भी चलती हैं। या स्रोत से बिल्ड करें (नीचे)।

## बिल्ड

Go 1.26 या उसके बाद का संस्करण आवश्यक है।

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

`-ldflags="-s -w" -trimpath` डिबग प्रतीकों और DWARF तालिकाओं को हटा देता है (लगभग 23 MB -> 16 MB)। यह किसी भी लक्ष्य के लिए स्थिर रूप से क्रॉस-कंपाइल होता है (बिना CGO के), और वही स्थिर Linux बाइनरियाँ Android पर भी चलती हैं (arm64-v8a, armeabi-v7a, x86_64, x86):

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### बाइनरी का आकार

| बिल्ड | आकार (एक आर्किटेक्चर) |
|---|---|
| डिफ़ॉल्ट (`go build`) | ~23 MB |
| `-s -w -trimpath` | ~16 MB |
| उपर्युक्त, फिर `upx --best --lzma` | ~5-6 MB |

MTProto स्टैक (`gotd/td` के साथ एक TLS-छद्मावरण रिज़ॉल्वर जो Telegram Desktop की नकल करता है) ही आकार का अधिकांश भाग है। CI Linux की रिलीज़ बाइनरियों को **UPX** से संपीड़ित करता है, जो प्रारंभ के समय नगण्य ओवरहेड के साथ स्वयं को विसंपीड़ित कर लेता है। macOS और Windows की बाइनरियाँ असंपीड़ित रूप में प्रकाशित होती हैं। यदि आप पैक की गई बाइनरियाँ वितरित नहीं करना चाहते, तो असंपीड़ित `-s -w` बिल्ड एक विकल्प है।

## उपयोग

प्रत्येक कमांड stdout पर एक अकेला JSON ऑब्जेक्ट प्रिंट करता है (`"ok": true | false`), सिवाय `download --stdout` के, जो स्वयं ऑब्जेक्ट को लिखता है।

| कमांड | उद्देश्य |
|---|---|
| `send-code --phone <number>` | लॉगिन शुरू करें, Telegram लॉगिन कोड भेजता है |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | लॉगिन पूरा करें |
| `bot-login --token <token>` | बॉट के रूप में लॉग इन करें (सीमित) |
| `check-auth` (उपनाम `status`) | प्रमाणीकरण स्थिति की रिपोर्ट करें |
| `init-storage [--title <title>] [--channel-id <id>]` | निजी स्टोरेज चैनल बनाएँ या पुनः उपयोग करें |
| `upload --dir <path> [flags]` | एक डायरेक्टरी की फ़ाइलें चंक में अपलोड करता है |
| `upload --stdin --name <name>` | stdin से पढ़ी गई स्ट्रीम को एकल ऑब्जेक्ट के रूप में अपलोड करता है |
| `download --ref <id> --out <path> [flags]` | संग्रहीत ऑब्जेक्ट डाउनलोड करें (पुनः जोड़ा गया और अखंडता-सत्यापित) |
| `download --ref <id> --stdout` | संग्रहीत ऑब्जेक्ट को stdout में लिखता है (पेलोड stdout में, त्रुटियाँ stderr में) |
| `verify --ref <id>` | किसी संग्रहीत ऑब्जेक्ट को डिस्क पर लिखे बिना उसके sha256 की फिर से जाँच करें (डेटा फिर भी स्थानांतरित होता है) |
| `delete --ref <id>[,<id>...]` | एक या अधिक संग्रहीत आइटम हटाएँ (विभाजित ऑब्जेक्ट के भाग भी) |
| `list-remote` (उपनाम `list-backups`) | संग्रहीत वस्तुओं की सूची बनाएँ |
| `meta --ref <id>` | बिना डाउनलोड किए किसी एक आइटम का संग्रहीत मेटाडेटा दिखाएँ |
| `usage` | बताएँ कि कितने ऑब्जेक्ट और बाइट संग्रहीत हैं |
| `version` (aliases `--version`, `-v`) | बिल्ड का संस्करण और कमिट प्रिंट करता है |
| `logout` | Telegram पर सत्र समाप्त करें और उसे स्थानीय रूप से हटाएँ |

## विन्यास (एनवायरनमेंट)

| वेरिएबल | डिफ़ॉल्ट | अर्थ |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | स्थिति निर्देशिका (सत्र, गंतव्य विन्यास, लॉग) |
| `MTPROTO_STORE_TAG` | `MTPS` | प्रत्यय जो इस उपकरण के स्टोरेज चैनलों को चिह्नित करता है |
| `MTPROTO_STORE_LABEL` | (कोई नहीं) | वैकल्पिक नाम जो हर अपलोड किए गए आइटम के मेटाडेटा में `label` के रूप में सहेजा जाता है (`list-remote` में लौटता है) |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | my.telegram.org से प्राप्त आपका अपना `api_id` |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | आपका अपना `api_hash` |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | प्रति भाग अधिकतम MiB, इससे बड़ी फ़ाइल को कई भागों तथा एक मेनिफ़ेस्ट में विभाजित किया जाता है |
| `MTPROTO_STORE_THREADS` | `4` | समानांतर स्थानांतरण थ्रेड |
| `MTPROTO_STORE_PART_KB` | `512` | स्थानांतरण भाग का आकार, KiB में |
| `MTPROTO_STORE_AGE_PASSPHRASE` | (कोई नहीं) | वैकल्पिक [age](https://age-encryption.org) पासफ़्रेज़ (सममित: एन्क्रिप्ट और डिक्रिप्ट दोनों करता है) |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | (कोई नहीं) | age पासफ़्रेज़ को एनवायरनमेंट के बजाय फ़ाइल से पढ़ता है (इसे `/proc/<pid>/environ` से बाहर रखता है) |
| `MTPROTO_STORE_AGE_RECIPIENT` | (कोई नहीं) | जिसके लिए एन्क्रिप्ट करना है वह age X25519 सार्वजनिक कुंजी (असममित) |
| `MTPROTO_STORE_AGE_IDENTITY` | (कोई नहीं) | डिक्रिप्ट करने के लिए age X25519 गुप्त कुंजी, या उसका पथ |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | (कोई नहीं) | किसी भी अनएन्क्रिप्टेड चीज़ को संग्रहीत या पुनर्स्थापित करने से इनकार करने के लिए `1` पर सेट करें |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | किसी स्थानांतरण या सूची बनाने का टाइमआउट, सेकंड में |

**एन्क्रिप्शन संबंधी टिप्पणी:** Telegram चैनल एंड-टू-एंड एन्क्रिप्टेड नहीं होते। सिफरटेक्स्ट संग्रहीत करने के लिए `MTPROTO_STORE_AGE_PASSPHRASE` (या `MTPROTO_STORE_AGE_PASSPHRASE_FILE`, या एक प्राप्तकर्ता) सेट करें, तब पेलोड सर्वर से निजी रहता है, हालाँकि कैप्शन मेटाडेटा (नाम, आकार, लेबल, संक्रिया आईडी और अपलोड का समय) निजी नहीं रहता। age एक प्रमाणित फ़ॉर्मेट है, इसलिए गलत कुंजी या किसी भी छेड़छाड़ पर खराब बाइट देने के बजाय डिक्रिप्शन विफल हो जाता है, और प्लेनटेक्स्ट का कोई अलग हैश संग्रहीत नहीं होता। पासफ़्रेज़/कुंजी को सुरक्षित रखें: इसके बिना, एन्क्रिप्टेड ऑब्जेक्ट पुनर्प्राप्त नहीं किए जा सकते।

**सेवा की शर्तों से संबंधित टिप्पणी:** अंतर्निहित डिफ़ॉल्ट मान आधिकारिक Telegram Desktop क्लाइंट का अनुकरण करते हैं। अपनी स्वयं की तैनाती के लिए, <https://my.telegram.org> पर अपना स्वयं का `api_id` / `api_hash` प्राप्त करके सेट करें और Telegram की सेवा की शर्तों की समीक्षा करें। आप अपने खाते का उपयोग कैसे करते हैं, इसके लिए आप स्वयं उत्तरदायी हैं।

### सत्र और स्थिति

स्थिति निर्देशिका वह सब कुछ रखती है जिसे उपकरण रन के बीच `$MTPROTO_STORE_STATE` के अंतर्गत संजोकर रखता है:

| पथ | सामग्री |
|---|---|
| `creds/telegram.session` | प्रमाणित **सत्र** |
| `dests/telegram.json` | स्टोरेज चैनल का संदर्भ, साथ ही खाते की आईडी, नाम और फ़ोन नंबर |
| `staging/tg_auth.json` | अल्पकालिक लॉगिन स्थिति (`send-code` और `sign-in` के बीच) |
| `staging/*.mtps` | अस्थायी अपलोड फ़ाइलें, अपलोड समाप्त होने पर हटा दी जाती हैं |
| `logs/progress-*.json` | प्रति-संक्रिया प्रगति |

**सत्र एक संवेदनशील प्रमाण-पत्र है**: जो कोई भी इसे पढ़ सकता है, वह बिना किसी पासवर्ड या 2FA संकेत के खाते को नियंत्रित कर लेता है। उपकरण निर्देशिका को `0700` पर बनाता है (पहले से मौजूद निर्देशिका की अनुमतियाँ वैसी ही रहती हैं) और सत्र को `0600` पर लिखता है, परंतु असली सुरक्षा इस बात में है कि आप `MTPROTO_STORE_STATE` को *कहाँ* इंगित करते हैं। इसे निजी स्टोरेज पर रखें। विशेष रूप से Android पर, **डिवाइस-एन्क्रिप्टेड (Device-Encrypted)** स्टोरेज (उदाहरण के लिए `/data/adb`, जो पहली बार अनलॉक होने से पहले भी पठनीय है) की तुलना में **क्रेडेंशियल-एन्क्रिप्टेड (Credential-Encrypted)** स्टोरेज (उदाहरण के लिए `/data/misc_ce/<user>` के अंतर्गत) को प्राथमिकता दें, जो केवल उपयोगकर्ता के प्रमाणीकरण के बाद ही अनलॉक होती है।

## श्रेय

इस उपकरण का मूल भाग मूल रूप से **Ash ([@ash-iir](https://github.com/ash-iir))** द्वारा लिखा गया था, जिन्होंने उस संकलित-MTProto स्टोरेज क्लाइंट को डिज़ाइन किया जिस पर यह आधारित है। मूल कार्य का पूरा श्रेय उसके लेखक को जाता है। यह रिपॉज़िटरी उस कार्य को निकालकर, उसकी ब्रांडिंग हटाकर और उसे एक स्वतंत्र, पुनः उपयोग-योग्य उपकरण के रूप में सामान्यीकृत करती है।

## AI एजेंट

यह परियोजना AI और एजेंट योगदानकर्ताओं का स्वागत करती है। यह उपकरण हेडलेस और स्क्रिप्ट-योग्य है: प्रत्येक कमांड JSON में उत्तर देता है (`"ok": true | false`), जो [CONTRACT.md](CONTRACT.md) में निर्दिष्ट है और स्वचालन के लिए [docs/AI-AGENTS.md](docs/AI-AGENTS.md) में समझाया गया है। एजेंट द्वारा लिखे गए परिवर्तन भी मानव परिवर्तनों के समान ही समीक्षा मानक पर रखे जाते हैं, [CONTRIBUTING.md](CONTRIBUTING.md) देखें।

## दस्तावेज़ीकरण

संपूर्ण दस्तावेज़ीकरण [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki) में है, प्रति भाषा एक पृष्ठ। मशीन-पठनीय कमांड अनुबंध [CONTRACT.md](CONTRACT.md) में, संस्करण इतिहास [CHANGELOG.md](CHANGELOG.md) में, और रिपोर्टिंग मार्गदर्शन [SECURITY.md](SECURITY.md) में है। कमांड अनुबंध को छोड़कर प्रत्येक विकी पृष्ठ अनूदित है, पृष्ठ के शीर्ष पर अपनी भाषा चुनें।

## यह भी देखें

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop): वास्तविक Pixel `build.prop` डेटा का एक ब्राउज़-योग्य, स्वतः-अद्यतन संग्रह।

## संपर्क

- https://victorgabriel.dev
- **प्रोजेक्ट:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## लाइसेंस

**AGPL-3.0-or-later**, (C) Ash ([@ash-iir](https://github.com/ash-iir)) और योगदानकर्ता। [LICENSE](LICENSE) देखें। किसी संशोधित संस्करण को एक नेटवर्क सेवा के रूप में चलाने पर आप उसका स्रोत प्रस्तुत करने के लिए बाध्य होते हैं।

## ट्रेडमार्क

Telegram, Telegram FZ-LLC का एक ट्रेडमार्क है। MTProto, Telegram द्वारा विकसित एक प्रोटोकॉल है। यह परियोजना स्वतंत्र है और Telegram से संबद्ध नहीं है, न ही उसके द्वारा समर्थित या प्रायोजित है। अन्य सभी नाम और ट्रेडमार्क अपने-अपने संबंधित स्वामियों की संपत्ति हैं।

## टैग

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
