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

# AI एजेंट के लिए

mtproto-store को स्क्रिप्ट और एजेंट द्वारा चलाए जाने के लिए बनाया गया है, न कि केवल मनुष्यों द्वारा। यह पृष्ठ एक स्वचालित कॉलर के लिए त्वरित अनुबंध है। पूर्ण, आधिकारिक विनिर्देश [CONTRACT.md](../../CONTRACT.md) है।

## एक अनुच्छेद में अनुबंध

प्रत्येक कमांड stdout पर ठीक एक JSON ऑब्जेक्ट प्रिंट करता है और इसके अलावा कुछ नहीं। ऑब्जेक्ट हमेशा एक बूलियन `ok` रखता है। सफलता पर `ok` `true` होता है और कमांड-विशिष्ट फ़ील्ड मौजूद होते हैं। विफलता पर `ok` `false` होता है, एक स्थिर त्रुटि कोड `code` और एक मानव-पठनीय `message` सेट होते हैं, और प्रक्रिया गैर-शून्य कोड के साथ बाहर निकलती है। stdout को JSON के रूप में पार्स करें, `ok` पर शाखा बनाएँ, और मानव-पठनीय टेक्स्ट को कभी स्क्रैप न करें। एकमात्र अपवाद `download --stdout` है: यह ऑब्जेक्ट के बाइट stdout पर लिखता है, सफल होने पर कोई JSON प्रिंट नहीं करता और त्रुटि ऑब्जेक्ट को stderr पर भेजता है।

## इसे सुरक्षित रूप से चलाना

- किसी कमांड को कॉल करने से पहले उसके सटीक फ़ील्ड और त्रुटि कोड के लिए [CONTRACT.md](../../CONTRACT.md) पढ़ें।
- `MTPROTO_STORE_STATE` को निजी स्टोरेज की ओर इंगित करें: इसमें सत्र रहता है, जो एक पूर्ण-खाता प्रमाण-पत्र है।
- `send-code` फिर `sign-in` को दो-चरणीय लॉगिन मानें, अल्पकालिक स्थिति उनके बीच स्थिति निर्देशिका के अंतर्गत रहती है।
- बड़े इनपुट के लिए उपकरण एक ऑब्जेक्ट को कई भागों तथा एक मेनिफ़ेस्ट में विभाजित करता है, इसलिए कॉलर अलग-अलग भागों के साथ नहीं, बल्कि लौटाए गए एकल हैंडल के साथ काम करता है।
- सिफरटेक्स्ट संग्रहीत करने के लिए `MTPROTO_STORE_AGE_PASSPHRASE` (या एक प्राप्तकर्ता) सेट करें, और कुंजी को सुरक्षित रखें, इसके बिना डेटा पुनर्प्राप्त नहीं किया जा सकता।
- Telegram थ्रॉटलिंग पर FLOOD_WAIT बैकऑफ़ की अपेक्षा करें, लंबी संक्रियाओं को एक उदार टाइमआउट दें (`MTPROTO_STORE_TIMEOUT_SEC`)।
- पूरा हो चुका `verify` ऑब्जेक्ट के क्षतिग्रस्त होने पर भी `ok: true` लौटाता है। `verified` की भी जाँच करें।

## एक एजेंट के रूप में योगदान

एजेंट द्वारा लिखे गए परिवर्तनों का स्वागत है और उन्हें मानव परिवर्तनों के समान ही समीक्षा मानक पर रखा जाता है। [CONTRIBUTING.md](../../CONTRIBUTING.md) का पालन करें: दायरे को संकीर्ण रखें, JSON अनुबंध को स्थिर रखें, `gofmt`, `go vet ./...`, `go test ./...` और `python3 scripts/check-sync.py` चलाएँ, और पुल रिक्वेस्ट अंग्रेज़ी में लिखें।
