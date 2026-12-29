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

# Beveiligingsbeleid

## Ondersteunde versies

Alleen de nieuwste uitgebrachte versie van mtproto-store wordt ondersteund. Reproduceer het probleem alstublieft op de nieuwste release voordat u het meldt.

## Een kwetsbaarheid melden

Meld privé via een van de contacten hieronder. Open alstublieft geen openbare issue voor een beveiligingsprobleem. Vermeld de binaryversie, uw platform en stappen om te reproduceren.

## Afhandelingsnotities

- Het lokale sessiebestand is een gevoelig inloggegeven: iedereen die het kan lezen, beheert het account, zonder wachtwoord- of 2FA-prompt. Behandel een gelekte sessie als een volledige accountcompromittering en voer `logout` uit om deze te beëindigen. Als het antwoord niet `"revoked": true` is, heeft Telegram dit niet bevestigd: beëindig de sessie dan via de apparatenlijst van een Telegram-app.
- Telegram-kanalen zijn niet end-to-end versleuteld. De optionele age-versleuteling beschermt de payload tegen de server, maar bijschriftmetadata (naam, groottes, label, bewerkings-id en uploadtijd) worden niet versleuteld. age is geauthenticeerd, dus knoeien met de opgeslagen cijfertekst laat de ontsleuteling mislukken in plaats van foutieve tekst op te leveren. Er wordt geen hash van de leesbare tekst in het bijschrift opgeslagen.
- De integriteit van een **onversleuteld** object berust op de `sha256` in het bijschrift, die iedereen die in het kanaal mag plaatsen ook zou kunnen schrijven. Voor het beoogde model (een privékanaal dat alleen jij beheert) is dat voldoende. Wordt een kanaal gedeeld, gebruik dan age-versleuteling met een wachtwoordzin en stel `MTPROTO_STORE_REQUIRE_ENCRYPTION=1` in, zodat een onversleuteld object dat door iemand anders is geplaatst, wordt geweigerd, en ga ervan uit dat namen en groottes van objecten zichtbaar zijn voor alle kanaalleden.
- Een wachtwoordzin of identiteit die via `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY` wordt doorgegeven, is in de procesomgeving (`/proc/<pid>/environ`) leesbaar voor iedereen die het proces kan inspecteren. Gebruik op een gedeelde machine liever `MTPROTO_STORE_AGE_PASSPHRASE_FILE` of een identiteitsbestand. Commandoargumenten (`--code`, `--password`, `--token`) zijn net zo goed leesbaar zolang het commando draait.

## Contacten

- https://victorgabriel.dev
- **Project:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
