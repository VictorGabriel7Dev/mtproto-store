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

# Bijdragen aan mtproto-store

Bedankt voor het helpen verbeteren van mtproto-store. Menselijke en AI- of agentbijdragers zijn even welkom en worden aan dezelfde beoordelingslat gehouden (zie [AI agents](AI-AGENTS.md)).

## Basisregels

- Open een issue (of neem contact op via een van de contacten hieronder) vóór een grote wijziging, zodat de richting eerst wordt afgesproken.
- Houd de reikwijdte smal: één oplossing of functie per pull request.
- Volg de huisconventies: idiomatisch Go (`gofmt`, `go vet` schoon), het headless JSON-contract in [CONTRACT.md](../../CONTRACT.md), korte codecommentaren en de projectbanner op elk bronbestand (behalve tests).
- Builds zijn altijd release, nooit debug.
- Vertalingen moeten diakritische tekens behouden (geen ASCII-vouwing), en `CHANGELOG.md` blijft uitsluitend Engels.

## Een wijziging indienen

1. Fork en vertak vanaf de standaardtak (`main`).
2. Breng de wijziging aan, voer daarna de beschikbare controles uit: `gofmt`, `go vet ./...`, `go test ./...` en `python3 scripts/check-sync.py`.
3. Beschrijf wat en waarom in de pull request. Houd commitberichten in het Engels.

## Een probleem melden

- Bugs: open een issue met uw platform, de binaryversie en stappen om te reproduceren.
- Beveiligingsproblemen: open GEEN openbare issue, zie [SECURITY.md](SECURITY.md).

## Contacten

- https://victorgabriel.dev
- **Project:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
