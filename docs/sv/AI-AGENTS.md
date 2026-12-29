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

# För AI-agenter

mtproto-store är byggt för att drivas av skript och agenter, inte bara människor. Den här sidan är det snabba kontraktet för en automatiserad anropare. Den fullständiga, auktoritativa specifikationen finns i [CONTRACT.md](../../CONTRACT.md).

## Kontraktet i ett stycke

Varje kommando skriver ut exakt ett JSON-objekt till stdout och inget annat. Objektet bär alltid en boolesk `ok`. Vid lyckat resultat är `ok` `true` och de kommandospecifika fälten finns med. Vid fel är `ok` `false`, en stabil felkod `code` och ett mänskligt `message` sätts, och processen avslutas med nollskild kod. Tolka stdout som JSON, grena på `ok`, och skrapa aldrig mänsklig text. Det enda undantaget är `download --stdout`: det skriver objektets byte till stdout, skriver inte ut någon JSON när det lyckas och skickar felobjektet till stderr.

## Köra det säkert

- Läs [CONTRACT.md](../../CONTRACT.md) för de exakta fälten och felkoderna för varje kommando innan du anropar det.
- Peka `MTPROTO_STORE_STATE` mot privat lagring: den innehåller sessionen, som är en autentiseringsuppgift för hela kontot.
- Behandla `send-code` och sedan `sign-in` som en tvåstegsinloggning, det kortlivade tillståndet lever under tillståndskatalogen mellan dem.
- För stora indata delar verktyget upp ett objekt i delar plus ett manifest, så en anropare arbetar med det enda returnerade handtaget, inte de enskilda delarna.
- Ange `MTPROTO_STORE_AGE_PASSPHRASE` (eller en mottagare) för att lagra chiffertext, och behåll nyckeln, utan den kan data inte återställas.
- Räkna med FLOOD_WAIT-backoff vid Telegram-strypning, ge långa operationer en generös tidsgräns (`MTPROTO_STORE_TIMEOUT_SEC`).
- En slutförd `verify` returnerar `ok: true` även när objektet är skadat. Kontrollera också `verified`.

## Bidra som en agent

Agentförfattade ändringar är välkomna och hålls till samma granskningskrav som mänskliga. Följ [CONTRIBUTING.md](../../CONTRIBUTING.md): håll omfattningen snäv, håll JSON-kontraktet stabilt, kör `gofmt`, `go vet ./...`, `go test ./...` och `python3 scripts/check-sync.py`, och skriv pull request-begäran på engelska.
