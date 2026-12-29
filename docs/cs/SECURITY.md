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

# Bezpečnostní zásady

## Podporované verze

Podporována je pouze nejnovější vydaná verze mtproto-store. Před nahlášením problém prosím reprodukujte na nejnovějším vydání.

## Nahlášení zranitelnosti

Nahlaste ji soukromě přes některý z kontaktů níže. Nezakládejte prosím veřejné issue pro bezpečnostní problém. Uveďte verzi binárky, vaši platformu a kroky k reprodukci.

## Poznámky k zacházení

- Lokální soubor relace je citlivý přihlašovací údaj: kdokoli, kdo jej může přečíst, ovládá účet, bez jakékoli výzvy k zadání hesla nebo 2FA. Považujte uniklou relaci za úplné kompromitování účtu a spusťte `logout`, abyste ji ukončili. Pokud odpověď neobsahuje `"revoked": true`, Telegram to nepotvrdil: ukončete relaci ze seznamu zařízení v aplikaci Telegram.
- Kanály Telegramu nejsou šifrovány end-to-end. Volitelné šifrování age chrání užitečná data před serverem, ale metadata popisku (název, velikosti, štítek, identifikátor operace a čas nahrání) šifrována nejsou. age je autentizovaný, takže manipulace s uloženým šifrovaným textem způsobí selhání dešifrování místo vrácení chybného textu. V popisku se neukládá žádný otisk otevřeného textu.
- Integrita **nešifrovaného** objektu závisí na `sha256` v jeho popisku, který může zapsat i kdokoli s právem publikovat v kanálu. Pro zamýšlený model (soukromý kanál, který ovládáte jen vy) to stačí. Pokud je kanál sdílený, použijte šifrování age s heslem a nastavte `MTPROTO_STORE_REQUIRE_ENCRYPTION=1`, aby byl nešifrovaný objekt zveřejněný někým jiným odmítnut, a názvy i velikosti objektů považujte za viditelné pro všechny členy kanálu.
- Heslo nebo identitu předanou přes `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY` si může v prostředí procesu (`/proc/<pid>/environ`) přečíst každý, kdo může proces zkoumat. Na sdíleném počítači dejte přednost `MTPROTO_STORE_AGE_PASSPHRASE_FILE` nebo souboru s identitou. Argumenty příkazů (`--code`, `--password`, `--token`) jsou stejně dobře čitelné, dokud příkaz běží.

## Kontakty

- https://victorgabriel.dev
- **Projekt:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
