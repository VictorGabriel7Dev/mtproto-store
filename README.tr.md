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

*Telegram'ı sınırsız, parçalı nesne depolaması olarak kullanın, yerel MTProto protokolü üzerinden, tek ve kendi kendine yeten bir CLI ikili dosyası olarak.*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** [English](README.md) | [Português](README.pt.md) | [Español](README.es.md) | [Italiano](README.it.md) | [Deutsch](README.de.md) | [Français](README.fr.md) | [Русский](README.ru.md) | [Bahasa Indonesia](README.id.md) | Türkçe | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Svenska](README.sv.md) | [Čeština](README.cs.md) | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [فارسی](README.fa.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [ไทย](README.th.md) | [Українська](README.uk.md)

Python yok, bot API yok, harici çalışma zamanı yok. MTProto üzerinden bir Telegram kullanıcı hesabına giriş yapan ve rastgele dosyaları özel bir kanalda parçalı yüklemeler olarak depolayan tek bir statik Go ikili dosyası.

## Ne yapar

- Bir Telegram **kullanıcı hesabına** giriş yapar (telefon numarası -> giriş kodu -> isteğe bağlı 2FA parolası) ve resmi Telegram Desktop istemcisini taklit eder, bu da oturumları kararlı tutar ve diğer istemcilerle oturum kapatma çakışmalarını önler.
- Rastgele dosyaları özel bir kanalda **parçalı yüklemeler** olarak depolar ve bot boyut sınırlarını aşar. Depolanan her belge en fazla 1999 MiB alır, daha büyük dosyalar otomatik olarak bölünür.
- Kendi özel **depolama kanalını** oluşturur veya yeniden kullanır, onu yapılandırılabilir bir sonekle etiketler ve yalnızca hesabınızın oluşturduğu kanalları (veya `--channel-id` ile sabitlediğiniz kanalı) seçer.
- **Herhangi bir boyuttaki** dosyaları bir manifest ile bağlanan birden fazla belgeye böler, böylece dosya başına üst sınır tek bir nesneyi asla kısıtlamaz, parçalar indirme sırasında yeniden birleştirilir ve bütünlükleri doğrulanır.
- Depolanan bir **sha256** ile bütünlüğü doğrular, bu indirmede otomatik olarak denetlenir, ayrıca bir `verify` komutu depolanan bir nesneyi diske yazmadan yeniden denetler.
- [age](https://age-encryption.org) ile isteğe bağlı **istemci tarafı şifreleme** (tercihe bağlı, varsayılan olarak kapalı), yükleri sunucudan gizli tutar.
- Bir nesneyi doğrudan stdin'den (`upload --stdin`) alarak veya stdout'a (`download --stdout`) vererek **akış** hâlinde aktarır, böylece bir üretici ya da tüketici istediği büyüklükte veriyi, nesnenin tamamını önce diske yazmadan `tar` üzerinden geçirebilir (yükleme sırasında durum dizininde aynı anda yalnızca bir parça tutulur).
- Depolanan öğeleri listeler, FLOOD_WAIT kısıtlamasına direnir ve kolay betik yazımı için stdout'a makine tarafından okunabilir JSON yazar (hata durumunda sıfır olmayan çıkış kodu).

[`gotd/td`](https://github.com/gotd/td) (saf Go MTProto) üzerine kurulmuştur.

## Kurulum

Platformunuz için önceden derlenmiş bir ikili dosyayı [en son sürümden](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest), Linux (arm64, armv7, amd64, 386), macOS (amd64, arm64) ve Windows (amd64, arm64) için indirin, her sürüm ayrıca `SHA256SUMS.txt` ile gelir. Statik Linux ikili dosyaları Android'de de çalışır. Ya da kaynaktan derleyin (aşağıda).

## Derleme

Go 1.26 veya üstü gerekir.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

`-ldflags="-s -w" -trimpath`, hata ayıklama sembollerini ve DWARF tablolarını kaldırır (yaklaşık 23 MB -> 16 MB). Herhangi bir hedef için statik olarak çapraz derlenir (CGO yok) ve aynı statik Linux ikili dosyaları Android'de çalışır (arm64-v8a, armeabi-v7a, x86_64, x86):

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### İkili dosya boyutu

| Derleme | Boyut (tek mimari) |
|---|---|
| varsayılan (`go build`) | ~23 MB |
| `-s -w -trimpath` | ~16 MB |
| yukarıdaki, ardından `upx --best --lzma` | ~5-6 MB |

MTProto yığını (`gotd/td` artı Telegram Desktop'u taklit eden bir TLS kamuflaj çözücüsü) boyutun büyük bölümünü oluşturur. CI, Linux sürüm ikili dosyalarını **UPX** ile sıkıştırır, UPX ihmal edilebilir bir ek yükle başlangıçta kendini açar. macOS ve Windows ikili dosyaları sıkıştırılmadan yayımlanır. Paketlenmiş ikili dosyalar dağıtmamayı tercih ederseniz, sıkıştırılmamış `-s -w` derlemesi yedek seçenektir.

## Kullanım

Her komut, stdout'a tek bir JSON nesnesi yazar (`"ok": true | false`), nesnenin kendisini yazan `download --stdout` bunun dışındadır.

| Komut | Amaç |
|---|---|
| `send-code --phone <number>` | Girişi başlat, Telegram giriş kodunu gönderir |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | Girişi tamamla |
| `bot-login --token <token>` | Bot olarak oturum aç (sınırlı) |
| `check-auth` (alias `status`) | Kimlik doğrulama durumunu bildir |
| `init-storage [--title <title>] [--channel-id <id>]` | Özel depolama kanalını oluştur veya yeniden kullan |
| `upload --dir <path> [flags]` | Bir dizindeki dosyaları parçalar hâlinde yükler |
| `upload --stdin --name <name>` | stdin'den okunan bir akışı tek bir nesne olarak yükler |
| `download --ref <id> --out <path> [flags]` | Depolanan bir nesneyi indir (yeniden birleştirilir ve bütünlüğü doğrulanır) |
| `download --ref <id> --stdout` | Depolanan bir nesneyi stdout'a yazar (yük stdout'a, hatalar stderr'e) |
| `verify --ref <id>` | Depolanan bir nesnenin sha256'sını diske yazmadan yeniden denetle (veri yine de aktarılır) |
| `delete --ref <id>[,<id>...]` | Bir veya daha fazla depolanan öğeyi sil (bölünmüş bir nesnenin parçaları dahil) |
| `list-remote` (alias `list-backups`) | Depolanan öğeleri listele |
| `meta --ref <id>` | Bir öğenin depolanan meta verisini indirmeden göster |
| `usage` | Kaç nesnenin ve baytın depolandığını bildir |
| `version` (aliases `--version`, `-v`) | Yapı sürümünü ve commit'ini yazdırır |
| `logout` | Oturumu Telegram'da sonlandır ve yerel olarak sil |

## Yapılandırma (ortam)

| Değişken | Varsayılan | Anlamı |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | Durum dizini (oturum, hedef yapılandırması, günlükler) |
| `MTPROTO_STORE_TAG` | `MTPS` | Bu aracın depolama kanallarını işaretleyen sonek |
| `MTPROTO_STORE_LABEL` | (yok) | Yüklenen her öğenin meta verisinde `label` olarak saklanan isteğe bağlı ad (`list-remote` tarafından döndürülür) |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | my.telegram.org adresinden kendi `api_id` değeriniz |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | Kendi `api_hash` değeriniz |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | Parça başına en fazla MiB, daha büyük bir dosya parçalara ve bir manifeste bölünür |
| `MTPROTO_STORE_THREADS` | `4` | Paralel aktarım iş parçacıkları |
| `MTPROTO_STORE_PART_KB` | `512` | Aktarım parça boyutu, KiB cinsinden |
| `MTPROTO_STORE_AGE_PASSPHRASE` | (yok) | İsteğe bağlı [age](https://age-encryption.org) parolası (simetrik: şifreler ve şifre çözer) |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | (yok) | age parolasını ortam yerine bir dosyadan okur (parolayı `/proc/<pid>/environ` dışında tutar) |
| `MTPROTO_STORE_AGE_RECIPIENT` | (yok) | Şifrelemek için age X25519 genel anahtar(lar)ı (asimetrik) |
| `MTPROTO_STORE_AGE_IDENTITY` | (yok) | Şifre çözmek için age X25519 gizli anahtarı veya ona giden bir yol |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | (yok) | Şifrelenmemiş herhangi bir şeyi depolamayı veya geri yüklemeyi reddetmek için `1` olarak ayarlayın |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | Bir aktarımın veya listelemenin zaman aşımı, saniye cinsinden |

**Şifreleme notu:** Telegram kanalları uçtan uca şifreli değildir. Şifreli metin depolamak için `MTPROTO_STORE_AGE_PASSPHRASE` (veya `MTPROTO_STORE_AGE_PASSPHRASE_FILE` ya da bir alıcı) ayarlayın, yük o zaman sunucudan gizlidir, ancak başlık meta verisi (ad, boyutlar, etiket, işlem kimliği ve yükleme zamanı) değildir. age kimliği doğrulanmış bir biçimdir, bu nedenle yanlış anahtar veya herhangi bir kurcalama bozuk bayt üretmek yerine şifre çözmeyi başarısız kılar ve düz metnin ayrı bir özeti saklanmaz. Parolayı veya anahtarı güvende tutun: onsuz, şifrelenmiş nesneler kurtarılamaz.

**Hizmet Şartları notu:** yerleşik varsayılanlar resmi Telegram Desktop istemcisini taklit eder. Kendi dağıtımlarınız için <https://my.telegram.org> adresinden kendi `api_id` / `api_hash` değerinizi edinip ayarlayın ve Telegram'ın Hizmet Şartları'nı inceleyin. Hesabınızı nasıl kullandığınızdan siz sorumlusunuz.

### Oturumlar ve durum

Durum dizini, aracın çalıştırmalar arasında sakladığı her şeyi `$MTPROTO_STORE_STATE` altında tutar:

| Yol | İçerik |
|---|---|
| `creds/telegram.session` | kimliği doğrulanmış **oturum** |
| `dests/telegram.json` | depolama kanalı referansı ile hesabın kimliği, adı ve telefon numarası |
| `staging/tg_auth.json` | kısa ömürlü giriş durumu (`send-code` ile `sign-in` arasında) |
| `staging/*.mtps` | geçici yükleme dosyaları, yükleme bitince silinir |
| `logs/progress-*.json` | işlem başına ilerleme |

**Oturum hassas bir kimlik bilgisidir**: onu okuyabilen herkes, parola veya 2FA istemi olmadan hesabı denetler. Araç dizini `0700` olarak oluşturur (zaten var olan bir dizin izinlerini korur) ve oturumu `0600` olarak yazar, ancak gerçek koruma `MTPROTO_STORE_STATE` değerini *nereye* yönlendirdiğinizdir. Onu özel depolamada tutun. Özellikle Android'de, kullanıcı kimlik doğrulaması yaptıktan sonra kilidi açılan **Credential-Encrypted** depolamayı (örn. `/data/misc_ce/<user>` altında), ilk kilit açılmadan önce okunabilen **Device-Encrypted** depolamaya (örn. `/data/adb`) tercih edin.

## Teşekkür

Bu aracın çekirdeği başlangıçta **Ash ([@ash-iir](https://github.com/ash-iir))** tarafından yazılmıştır, üzerine inşa edildiği derlenmiş MTProto depolama istemcisini o tasarlamıştır. Orijinal çalışmanın tüm kredisi yazarına aittir. Bu depo, o çalışmayı çıkararak, markasını kaldırarak ve genelleştirerek bağımsız, yeniden kullanılabilir bir araca dönüştürür.

## Yapay zeka aracıları

Bu proje, yapay zeka ve aracı katkıcılarını memnuniyetle karşılar. Araç arayüzsüzdür ve betiklenebilir: her komut JSON ile yanıt verir (`"ok": true | false`), bu da [CONTRACT.md](CONTRACT.md) içinde belirtilir ve otomasyon için [docs/AI-AGENTS.md](docs/AI-AGENTS.md) içinde açıklanır. Aracılar tarafından yazılan değişiklikler, insanlarınkiyle aynı inceleme ölçütüne tabidir, bkz. [CONTRIBUTING.md](CONTRIBUTING.md).

## Belgelendirme

Tam belgeler [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki) içinde, her dil için bir sayfa olarak bulunur. Makine tarafından okunabilir komut sözleşmesi [CONTRACT.md](CONTRACT.md) içinde, sürüm geçmişi [CHANGELOG.md](CHANGELOG.md) içinde ve raporlama kılavuzu [SECURITY.md](SECURITY.md) içinde yer alır. Komut sözleşmesi dışındaki tüm wiki sayfaları çevrilmiştir, dilinizi sayfanın üst kısmından seçin.

## Ayrıca bakınız

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop): gerçek Pixel `build.prop` verilerinin göz atılabilir, otomatik güncellenen bir arşivi.

## İletişim

- https://victorgabriel.dev
- **Proje:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## Lisans

**AGPL-3.0-or-later**, (C) Ash ([@ash-iir](https://github.com/ash-iir)) ve katkıda bulunanlar. [LICENSE](LICENSE) dosyasına bakın. Değiştirilmiş bir sürümü ağ hizmeti olarak çalıştırmak, sizi kaynağını sunmaya mecbur eder.

## Ticari markalar

Telegram, Telegram FZ-LLC'nin tescilli markasıdır. MTProto, Telegram tarafından geliştirilen bir protokoldür. Bu proje bağımsızdır ve Telegram ile bağlantılı değildir, Telegram tarafından onaylanmamış veya desteklenmemiştir. Diğer tüm adlar ve ticari markalar ilgili sahiplerinin mülkiyetindedir.

## Etiketler

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
