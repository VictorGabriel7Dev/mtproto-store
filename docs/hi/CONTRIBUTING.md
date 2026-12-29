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

# mtproto-store में योगदान

mtproto-store को बेहतर बनाने में मदद करने के लिए धन्यवाद। मनुष्य और AI या एजेंट योगदानकर्ता समान रूप से स्वागत योग्य हैं और उन्हें समान समीक्षा मानक पर रखा जाता है ([AI एजेंट](AI-AGENTS.md) देखें)।

## बुनियादी नियम

- किसी बड़े बदलाव से पहले एक इशू खोलें (या नीचे दिए गए किसी संपर्क तक पहुँचें), ताकि दिशा पर पहले सहमति बन जाए।
- दायरा सीमित रखें, प्रति पुल रिक्वेस्ट केवल एक सुधार या एक सुविधा।
- परियोजना की परंपराओं का पालन करें, यानी Go की प्रचलित शैली (`gofmt`, `go vet` साफ़), [CONTRACT.md](../../CONTRACT.md) में हेडलेस JSON अनुबंध, छोटी कोड टिप्पणियाँ, और हर स्रोत फ़ाइल पर परियोजना का बैनर (टेस्ट फ़ाइलों को छोड़कर)।
- बिल्ड हमेशा रिलीज़ होते हैं, कभी डीबग नहीं।
- अनुवादों में विशेषक चिह्न सुरक्षित रहने चाहिए (ASCII में सरलीकरण नहीं), और `CHANGELOG.md` केवल अंग्रेज़ी में रहती है।

## बदलाव प्रस्तुत करना

1. डिफ़ॉल्ट ब्रांच (`main`) से फ़ोर्क और ब्रांच बनाएँ।
2. बदलाव करें, फिर उपलब्ध जाँचें चलाएँ, `gofmt`, `go vet ./...`, `go test ./...` और `python3 scripts/check-sync.py`।
3. पुल रिक्वेस्ट में बताएँ कि क्या और क्यों बदला। कमिट संदेश अंग्रेज़ी में रखें।

## समस्या की रिपोर्ट करना

- बग: अपने प्लेटफ़ॉर्म, बाइनरी संस्करण और पुनरुत्पादन के चरणों के साथ एक इशू खोलें।
- सुरक्षा समस्याएँ: सार्वजनिक इशू न खोलें, [SECURITY.md](SECURITY.md) देखें।

## संपर्क

- https://victorgabriel.dev
- **परियोजना:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
