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

# Bidra till mtproto-store

Tack för att du hjälper till att förbättra mtproto-store. Människor och AI- eller agentbidragsgivare är lika välkomna och hålls till samma granskningsnivå (se [AI agents](AI-AGENTS.md)).

## Grundregler

- Öppna ett ärende (eller kontakta någon nedan) innan en stor ändring, så att inriktningen fastställs först.
- Håll omfånget smalt: en rättelse eller funktion per pull request.
- Följ husets konventioner: idiomatisk Go (`gofmt`, `go vet` rent), det huvudlösa JSON-kontraktet i [CONTRACT.md](../../CONTRACT.md), korta kodkommentarer och den fullständiga kontaktkedjebannern på varje källfil.
- Byggen är alltid release, aldrig debug.
- Översättningar måste bevara diakritiska tecken (ingen ASCII-vikning), och `CHANGELOG.md` förblir enbart på engelska.

## Skicka in en ändring

1. Forka och grena från standardgrenen (`main`).
2. Gör ändringen, kör sedan de tillgängliga kontrollerna: `gofmt`, `go vet ./...`, `go test ./...` och `python3 scripts/check-sync.py`.
3. Beskriv vad och varför i pull requesten. Håll commit-meddelanden på engelska.

## Rapportera ett problem

- Buggar: öppna ett ärende med din plattform, binärversionen och steg för att återskapa.
- Säkerhetsproblem: öppna INTE ett offentligt ärende, se [SECURITY.md](SECURITY.md).

## Kontakter

- https://victorgabriel.dev
- **Projekt:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-post:** contato@victorgabriel.dev
