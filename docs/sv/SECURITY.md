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

# Säkerhetspolicy

## Versioner som stöds

Endast den senast släppta versionen av mtproto-store stöds. Återskapa gärna problemet på den senaste utgåvan innan du rapporterar.

## Rapportera en sårbarhet

Rapportera privat via någon av kontakterna nedan. Öppna inte ett offentligt ärende för ett säkerhetsproblem. Ange binärversionen, din plattform och steg för att återskapa.

## Hanteringsanteckningar

- Den lokala sessionsfilen är en känslig autentiseringsuppgift: vem som helst som kan läsa den kontrollerar kontot, utan någon fråga om lösenord eller 2FA. Behandla en läckt session som en fullständig kontokompromettering och kör `logout` för att avsluta den. Om svaret inte är `"revoked": true` har Telegram inte bekräftat det: avsluta sessionen från enhetslistan i en Telegram-app.
- Telegram-kanaler är inte end-to-end-krypterade. Den valfria age-krypteringen skyddar nyttolasten från servern, men bildtextens metadata (namn, storlekar, etikett, operations-id och uppladdningstid) är inte krypterade. age är autentiserat, så manipulerad lagrad chiffertext gör att dekrypteringen misslyckas i stället för att ge felaktig text. Ingen hash av klartexten lagras i bildtexten.
- Integriteten hos ett **okrypterat** objekt vilar på den `sha256` som finns i bildtexten, och den kan skrivas av alla som får publicera i kanalen. Det räcker för den avsedda modellen (en privat kanal som bara du kontrollerar). Om en kanal delas med andra ska du använda age-kryptering med en lösenfras och ange `MTPROTO_STORE_REQUIRE_ENCRYPTION=1`, så att ett okrypterat objekt som någon annan har publicerat avvisas, och betrakta objektens namn och storlekar som synliga för alla kanalmedlemmar.
- En lösenfras eller identitet som anges via `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY` kan läsas i processmiljön (`/proc/<pid>/environ`) av alla som kan granska processen. Använd hellre `MTPROTO_STORE_AGE_PASSPHRASE_FILE` eller en identitetsfil på en delad dator. Kommandoargument (`--code`, `--password`, `--token`) är lika läsbara medan kommandot körs.

## Kontakter

- https://victorgabriel.dev
- **Projekt:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-post:** contato@victorgabriel.dev
