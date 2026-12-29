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

# Güvenlik Politikası

## Desteklenen sürümler

mtproto-store'un yalnızca en son yayımlanan sürümü desteklenir. Lütfen bildirmeden önce en son sürümde yeniden üretin.

## Bir güvenlik açığını bildirme

Aşağıdaki iletişim adreslerinden herhangi biri aracılığıyla özel olarak bildirin. Lütfen bir güvenlik sorunu için herkese açık bir issue açmayın. İkili dosya sürümünü, platformunuzu ve yeniden üretme adımlarını ekleyin.

## İşleme notları

- Yerel oturum dosyası hassas bir kimlik bilgisidir: onu okuyabilen herkes, parola veya 2FA istemi olmadan hesabı denetler. Sızan bir oturumu tam bir hesap ele geçirilmesi olarak değerlendirin ve onu sonlandırmak için `logout` komutunu çalıştırın. Yanıt `"revoked": true` değilse Telegram bunu onaylamamıştır: oturumu bir Telegram uygulamasının cihaz listesinden sonlandırın.
- Telegram kanalları uçtan uca şifreli değildir. İsteğe bağlı age şifrelemesi veriyi sunucudan korur, ancak başlık üstverisi (ad, boyutlar, etiket, işlem kimliği ve yükleme zamanı) şifrelenmez. age kimlik doğrulamalıdır, bu nedenle saklanan şifreli metnin kurcalanması yanlış metin üretmek yerine şifre çözmeyi başarısız kılar. Başlıkta düz metnin özeti saklanmaz.
- **Şifrelenmemiş** bir nesnenin bütünlüğü, başlığında kayıtlı `sha256` değerine dayanır ve kanala gönderi yapabilen herkes bu değeri de yazabilir. Bu, amaçlanan model (yalnızca sizin denetlediğiniz özel bir kanal) için yeterlidir. Kanal başkalarıyla paylaşılıyorsa age şifrelemesini bir parolayla kullanın ve başkasının gönderdiği şifrelenmemiş bir nesnenin reddedilmesi için `MTPROTO_STORE_REQUIRE_ENCRYPTION=1` ayarlayın, ayrıca nesne adları ile boyutlarını tüm kanal üyelerine görünür kabul edin.
- `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY` ile verilen bir parola veya kimlik, süreci inceleyebilen herkes tarafından süreç ortamında (`/proc/<pid>/environ`) okunabilir. Paylaşılan bir makinede `MTPROTO_STORE_AGE_PASSPHRASE_FILE` ya da bir kimlik dosyası tercih edin. Komut argümanları da (`--code`, `--password`, `--token`) komut çalıştığı sürece aynı şekilde okunabilir.

## İletişim

- https://victorgabriel.dev
- **Proje:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
