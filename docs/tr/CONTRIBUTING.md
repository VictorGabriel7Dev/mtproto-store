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

# mtproto-store'a katkıda bulunma

mtproto-store'u geliştirmeye yardım ettiğiniz için teşekkürler. İnsan katkıcılar ile yapay zeka veya ajan katkıcıları eşit şekilde karşılanır ve aynı inceleme ölçütünde tutulur (bkz. [AI agents](AI-AGENTS.md)).

## Temel kurallar

- Yön önceden kararlaştırılsın diye, büyük bir değişiklikten önce bir issue açın (veya aşağıdaki bir iletişim adresinden ulaşın).
- Kapsamı dar tutun: her pull request için bir düzeltme veya özellik.
- Projenin alışkanlıklarına uyun: deyimsel Go (`gofmt`, `go vet` temiz), [CONTRACT.md](../../CONTRACT.md) içindeki başsız JSON sözleşmesi, kısa kod yorumları ve her kaynak dosyadaki tam iletişim zinciri başlığı.
- Yapılar daima yayım sürümüdür, asla hata ayıklama değildir.
- Çeviriler aksan işaretlerini korumalıdır (ASCII'ye indirgeme yok), ve `CHANGELOG.md` yalnızca İngilizce kalır.

## Bir değişiklik gönderme

1. Varsayılan daldan (`main`) fork alın ve dallanın.
2. Değişikliği yapın, sonra mevcut denetimleri çalıştırın: `gofmt`, `go vet ./...`, `go test ./...` ve `python3 scripts/check-sync.py`.
3. Pull request'te neyi ve neden yaptığınızı açıklayın. Commit mesajlarını İngilizce tutun.

## Bir sorunu bildirme

- Hatalar: platformunuzu, ikili dosya sürümünü ve yeniden üretme adımlarını içeren bir issue açın.
- Güvenlik sorunları: herkese açık bir issue AÇMAYIN, bkz. [SECURITY.md](SECURITY.md).

## İletişim

- https://victorgabriel.dev
- **Proje:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
