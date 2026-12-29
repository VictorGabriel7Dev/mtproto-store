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

# Zu mtproto-store beitragen

Danke, dass du hilfst, mtproto-store zu verbessern. Menschliche sowie KI- oder Agenten-Beitragende sind gleichermaßen willkommen und werden an denselben Review-Maßstab gehalten (siehe [KI-Agenten](AI-AGENTS.md)).

## Grundregeln

- Öffne ein Issue (oder nutze einen der Kontakte unten) vor einer großen Änderung, damit die Richtung zuerst abgestimmt wird.
- Halte den Umfang eng: eine Korrektur oder Funktion pro Pull Request.
- Halte dich an die Konventionen des Projekts: idiomatisches Go (`gofmt`, `go vet` sauber), den Headless-JSON-Vertrag in [CONTRACT.md](../../CONTRACT.md), kurze Code-Kommentare, und das Projekt-Banner in jeder Quelldatei (Tests ausgenommen).
- Builds sind immer Release, niemals Debug.
- Übersetzungen müssen die diakritischen Zeichen bewahren (keine ASCII-Umwandlung), und die `CHANGELOG.md` bleibt ausschließlich auf Englisch.

## Eine Änderung einreichen

1. Erstelle einen Fork und einen Branch vom Standard-Branch (`main`).
2. Nimm die Änderung vor, führe dann die verfügbaren Prüfungen aus: `gofmt`, `go vet ./...`, `go test ./...` und `python3 scripts/check-sync.py`.
3. Beschreibe im Pull Request, was und warum. Halte die Commit-Nachrichten auf Englisch.

## Ein Problem melden

- Fehler: öffne ein Issue mit deiner Plattform, der Binärversion und den Schritten zur Reproduktion.
- Sicherheitsprobleme: öffne KEIN öffentliches Issue, siehe [SECURITY.md](SECURITY.md).

## Kontakte

- https://victorgabriel.dev
- **Projekt:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
