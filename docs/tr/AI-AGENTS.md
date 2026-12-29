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

# Yapay zeka aracıları için

mtproto-store, yalnızca insanlar tarafından değil, betikler ve aracılar tarafından sürülecek şekilde yapılmıştır. Bu sayfa, otomatik bir çağırıcı için hızlı sözleşmedir. Tam ve yetkili belirtim [CONTRACT.md](../../CONTRACT.md) içindedir.

## Tek paragrafta sözleşme

Her komut stdout'a tam olarak bir JSON nesnesi yazar ve başka hiçbir şey yazmaz. Nesne her zaman bir boolean `ok` taşır. Başarıda `ok` değeri `true` olur ve komuta özgü alanlar bulunur. Başarısızlıkta `ok` değeri `false` olur, kararlı bir `code` hata kodu ile insana yönelik bir `message` ayarlanır ve işlem sıfır olmayan kodla çıkar. stdout'u JSON olarak ayrıştırın, `ok` değerine göre dallanın ve asla insana yönelik metni kazımayın. Tek istisna `download --stdout` komutudur: nesnenin baytlarını stdout'a yazar, başarıda JSON yazdırmaz ve hata nesnesini stderr'e gönderir.

## Onu güvenle sürmek

- Her komutu çağırmadan önce, tam alanlarını ve hata kodlarını öğrenmek için [CONTRACT.md](../../CONTRACT.md) dosyasını okuyun.
- `MTPROTO_STORE_STATE` değerini özel depolamaya yönlendirin: o, tam hesap kimlik bilgisi olan oturumu tutar.
- `send-code` ve ardından `sign-in` komutlarını iki adımlı bir giriş olarak ele alın, aralarındaki kısa ömürlü durum, durum dizini altında yaşar.
- Büyük girdiler için araç, bir nesneyi parçalara artı bir manifeste böler, böylece çağırıcı tek tek parçalarla değil, döndürülen tek bir tutamaçla çalışır.
- Şifreli metin depolamak için `MTPROTO_STORE_AGE_PASSPHRASE` (veya bir alıcı) ayarlayın ve anahtarı saklayın, onsuz veriler kurtarılamaz.
- Telegram hız kısıtlaması sırasında FLOOD_WAIT geri çekilmesini bekleyin, uzun işlemlere cömert bir zaman aşımı verin (`MTPROTO_STORE_TIMEOUT_SEC`).
- Tamamlanan bir `verify`, nesne hasarlı olsa bile `ok: true` döndürür. `verified` değerini de denetleyin.

## Aracı olarak katkıda bulunmak

Aracılar tarafından yazılan değişiklikler memnuniyetle karşılanır ve insanlarınkiyle aynı inceleme ölçütüne tabi tutulur. [CONTRIBUTING.md](../../CONTRIBUTING.md) dosyasını izleyin: kapsamı dar tutun, JSON sözleşmesini kararlı tutun, `gofmt`, `go vet ./...`, `go test ./...` ve `python3 scripts/check-sync.py` komutlarını çalıştırın ve çekme isteğini İngilizce yazın.
