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

# सुरक्षा नीति

## समर्थित संस्करण

mtproto-store का केवल नवीनतम जारी संस्करण समर्थित है। रिपोर्ट करने से पहले कृपया नवीनतम रिलीज़ पर समस्या को पुनरुत्पादित करें।

## भेद्यता की रिपोर्ट करना

नीचे दिए गए किसी भी संपर्क के माध्यम से निजी तौर पर रिपोर्ट करें। कृपया सुरक्षा समस्या के लिए सार्वजनिक इशू न खोलें। बाइनरी संस्करण, अपना प्लेटफ़ॉर्म और पुनरुत्पादन के चरण शामिल करें।

## निपटान संबंधी टिप्पणियाँ

- स्थानीय सत्र फ़ाइल एक संवेदनशील प्रमाण-पत्र है, जो कोई भी इसे पढ़ सकता है वह बिना किसी पासवर्ड या 2FA संकेत के खाते को नियंत्रित कर लेता है। लीक हुए सत्र को पूरे खाते पर किसी और का नियंत्रण हो जाने के बराबर मानें और इसे समाप्त करने के लिए `logout` चलाएँ। यदि उत्तर `"revoked": true` नहीं है, तो Telegram ने इसकी पुष्टि नहीं की: किसी Telegram ऐप की डिवाइस सूची से सत्र समाप्त करें।
- Telegram चैनल एंड-टू-एंड एन्क्रिप्टेड नहीं हैं। वैकल्पिक age एन्क्रिप्शन पेलोड को सर्वर से सुरक्षित रखता है, लेकिन कैप्शन मेटाडेटा (नाम, आकार, लेबल, संक्रिया आईडी और अपलोड का समय) एन्क्रिप्टेड नहीं होता। age प्रमाणित है, इसलिए संग्रहीत सिफरटेक्स्ट से छेड़छाड़ होने पर गलत टेक्स्ट देने के बजाय डिक्रिप्शन विफल हो जाता है। कैप्शन में प्लेनटेक्स्ट का कोई हैश संग्रहीत नहीं होता।
- किसी **अनएन्क्रिप्टेड** ऑब्जेक्ट की अखंडता उसके कैप्शन में दर्ज `sha256` पर निर्भर करती है, जिसे चैनल में पोस्ट कर सकने वाला कोई भी व्यक्ति लिख सकता है। अपेक्षित मॉडल (एक निजी चैनल जिसे केवल आप नियंत्रित करते हैं) के लिए यह पर्याप्त है। यदि चैनल दूसरों के साथ साझा है, तो पासफ़्रेज़ के साथ age एन्क्रिप्शन का उपयोग करें और `MTPROTO_STORE_REQUIRE_ENCRYPTION=1` सेट करें, ताकि किसी और का पोस्ट किया हुआ अनएन्क्रिप्टेड ऑब्जेक्ट अस्वीकार हो जाए, और ऑब्जेक्ट के नाम व आकार को चैनल के सभी सदस्यों के लिए दृश्य मानें।
- `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY` के ज़रिए दी गई पासफ़्रेज़ या पहचान को प्रोसेस एनवायरनमेंट (`/proc/<pid>/environ`) में वह हर व्यक्ति पढ़ सकता है जो प्रोसेस की जाँच कर सकता है। साझा होस्ट पर `MTPROTO_STORE_AGE_PASSPHRASE_FILE` या पहचान फ़ाइल को प्राथमिकता दें। कमांड के आर्ग्युमेंट (`--code`, `--password`, `--token`) भी कमांड के चलते समय उतने ही पठनीय होते हैं।

## संपर्क

- https://victorgabriel.dev
- **परियोजना:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
