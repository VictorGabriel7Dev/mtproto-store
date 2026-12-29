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

# Voor AI-agents

mtproto-store is gemaakt om aangestuurd te worden door scripts en agents, niet alleen door mensen. Deze pagina is het beknopte contract voor een geautomatiseerde aanroeper. De volledige, gezaghebbende specificatie staat in [CONTRACT.md](../../CONTRACT.md).

## Het contract in één alinea

Elk commando drukt precies één JSON-object af op stdout en niets anders. Het object draagt altijd een boolean `ok`. Bij succes is `ok` gelijk aan `true` en zijn de commando-specifieke velden aanwezig. Bij een fout is `ok` gelijk aan `false`, worden een stabiele foutcode `code` en een menselijke `message` ingesteld, en verlaat het proces met een niet-nul code. Parseer stdout als JSON, vertak op `ok` en schraap nooit menselijke tekst. De enige uitzondering is `download --stdout`: dit schrijft de bytes van het object naar stdout, drukt bij succes geen JSON af en stuurt het foutobject naar stderr.

## Het veilig aansturen

- Lees [CONTRACT.md](../../CONTRACT.md) voor de exacte velden en foutcodes van elk commando voordat je het aanroept.
- Richt `MTPROTO_STORE_STATE` op privéopslag: het bevat de sessie, die een credential met volledige accounttoegang is.
- Behandel `send-code` en vervolgens `sign-in` als een tweestaps-login, de kortstondige toestand ertussen leeft onder de toestandsmap.
- Voor grote invoer splitst het hulpmiddel een object in onderdelen plus een manifest, zodat een aanroeper werkt met de enkele teruggegeven handle, niet met de afzonderlijke onderdelen.
- Stel `MTPROTO_STORE_AGE_PASSPHRASE` (of een ontvanger) in om cijfertekst op te slaan, en bewaar de sleutel, zonder deze kunnen de gegevens niet worden hersteld.
- Verwacht FLOOD_WAIT-backoff bij Telegram-beperking, geef lange bewerkingen een ruime time-out (`MTPROTO_STORE_TIMEOUT_SEC`).
- Een voltooide `verify` geeft `ok: true` terug, ook als het object beschadigd is. Controleer ook `verified`.

## Bijdragen als agent

Door agents geschreven wijzigingen zijn welkom en worden aan dezelfde reviewlat gehouden als die van mensen. Volg [CONTRIBUTING.md](../../CONTRIBUTING.md): houd de scope smal, houd het JSON-contract stabiel, voer `gofmt`, `go vet ./...`, `go test ./...` en `python3 scripts/check-sync.py` uit, en schrijf de pull request in het Engels.
