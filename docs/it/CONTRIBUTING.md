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

# Contribuire a mtproto-store

Grazie per aiutare a migliorare mtproto-store. I contributori umani e quelli IA o agenti sono ugualmente benvenuti e tenuti allo stesso livello di revisione (vedi [agenti IA](AI-AGENTS.md)).

## Regole di base

- Apri una issue (o contatta tramite uno dei contatti qui sotto) prima di una modifica importante, così la direzione viene concordata prima.
- Mantieni l'ambito ristretto: una correzione o funzionalità per pull request.
- Rispetta le convenzioni del progetto: Go idiomatico (`gofmt`, `go vet` pulito), il contratto JSON headless in [CONTRACT.md](../../CONTRACT.md), commenti di codice brevi, e il banner completo della catena di contatti su ogni file sorgente.
- Le build sono sempre release, mai debug.
- Le traduzioni devono preservare i segni diacritici (nessuna conversione in ASCII), e il `CHANGELOG.md` resta solo in inglese.

## Inviare una modifica

1. Fai un fork e crea un branch dal branch predefinito (`main`).
2. Fai la modifica, poi esegui i controlli disponibili: `gofmt`, `go vet ./...`, `go test ./...` e `python3 scripts/check-sync.py`.
3. Descrivi cosa e perché nel pull request. Mantieni i messaggi di commit in inglese.

## Segnalare un problema

- Bug: apri una issue con la tua piattaforma, la versione del binario e i passi per riprodurlo.
- Problemi di sicurezza: NON aprire una issue pubblica, vedi [SECURITY.md](SECURITY.md).

## Contatti

- https://victorgabriel.dev
- **Progetto:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
