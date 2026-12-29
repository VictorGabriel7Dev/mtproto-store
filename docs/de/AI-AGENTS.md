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

# Für KI-Agenten

mtproto-store ist dafür gebaut, von Skripten und Agenten gesteuert zu werden, nicht nur von Menschen. Diese Seite ist der Kurzvertrag für einen automatisierten Aufrufer. Die vollständige, maßgebliche Spezifikation ist [CONTRACT.md](../../CONTRACT.md).

## Der Vertrag in einem Absatz

Jeder Befehl gibt genau ein JSON-Objekt auf stdout aus und nichts anderes. Das Objekt trägt immer einen booleschen Wert `ok`. Bei Erfolg ist `ok` `true` und die befehlsspezifischen Felder sind vorhanden. Bei Fehlschlag ist `ok` `false`, ein stabiler Fehlercode `code` und eine menschliche `message` werden gesetzt, und der Prozess endet mit einem Exit-Code ungleich null. Parse stdout als JSON, verzweige anhand von `ok`, und scrape niemals menschlichen Text. Die einzige Ausnahme ist `download --stdout`: Es schreibt die Bytes des Objekts nach stdout, gibt bei Erfolg kein JSON aus und sendet das Fehlerobjekt an stderr.

## Sichere Steuerung

- Lies [CONTRACT.md](../../CONTRACT.md) für die genauen Felder und Fehlercodes jedes Befehls, bevor du ihn aufrufst.
- Richte `MTPROTO_STORE_STATE` auf einen privaten Speicher: Er enthält die Sitzung, die eine vollständige Kontozugangsinformation ist.
- Behandle `send-code` und dann `sign-in` als einen Login in zwei Schritten, der kurzlebige Status liegt dazwischen unter dem Statusverzeichnis.
- Bei großen Eingaben teilt das Tool ein Objekt in Teile plus ein Manifest auf, sodass ein Aufrufer mit dem einzigen zurückgegebenen Handle arbeitet, nicht mit den einzelnen Teilen.
- Setze `MTPROTO_STORE_AGE_PASSPHRASE` (oder einen Empfänger), um Chiffretext zu speichern, und bewahre den Schlüssel auf, ohne ihn können die Daten nicht wiederhergestellt werden.
- Rechne beim Telegram-Throttling mit FLOOD_WAIT-Backoff, gib langen Vorgängen ein großzügiges Timeout (`MTPROTO_STORE_TIMEOUT_SEC`).
- Ein abgeschlossenes `verify` liefert `ok: true`, auch wenn das Objekt beschädigt ist. Prüfe zusätzlich `verified`.

## Als Agent mitwirken

Von Agenten verfasste Änderungen sind willkommen und werden an denselben Prüfmaßstab gehalten wie menschliche. Folge [CONTRIBUTING.md](../../CONTRIBUTING.md): halte den Umfang eng, halte den JSON-Vertrag stabil, führe `gofmt`, `go vet ./...`, `go test ./...` und `python3 scripts/check-sync.py` aus, und schreibe den Pull Request auf Englisch.
