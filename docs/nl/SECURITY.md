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

- Het lokale sessiebestand is een gevoelige inloggegeven: iedereen die het kan lezen, beheert het account, zonder wachtwoord- of 2FA-prompt. Behandel een gelekte sessie als een volledige accountcompromittering en log uit om deze ongeldig te maken.
- Telegram-kanalen zijn niet end-to-end versleuteld. De optionele age-versleuteling beschermt de payload tegen de server, maar bijschriftmetadata (naam, groottes) worden niet versleuteld.

## Contacten

- https://victorgabriel.dev
- **Project:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
