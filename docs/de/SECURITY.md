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

# Sicherheitsrichtlinie

## Unterstützte Versionen

Nur die neueste veröffentlichte Version von mtproto-store wird unterstützt. Bitte reproduziere das Problem in der neuesten Release, bevor du es meldest.

## Eine Schwachstelle melden

Melde sie privat über einen der Kontakte unten. Bitte öffne kein öffentliches Issue für ein Sicherheitsproblem. Gib die Binärversion, deine Plattform und die Schritte zur Reproduktion an.

## Hinweise zur Handhabung

- Die lokale Sitzungsdatei ist eine sensible Zugangsinformation: Wer sie lesen kann, kontrolliert das Konto, ohne Abfrage von Passwort oder 2FA. Behandle eine geleakte Sitzung als vollständige Kompromittierung des Kontos und führe `logout` aus, um sie zu beenden. Lautet die Antwort nicht `"revoked": true`, hat Telegram das nicht bestätigt: Beende die Sitzung dann über die Geräteliste einer Telegram-App.
- Telegram-Kanäle sind nicht Ende-zu-Ende-verschlüsselt. Die optionale age-Verschlüsselung schützt den Inhalt vor dem Server, aber die Metadaten der Beschriftung (Name, Größen, Label, Vorgangs-ID und Upload-Zeitpunkt) sind nicht verschlüsselt. age ist authentifiziert, daher schlägt die Entschlüsselung bei manipuliertem Chiffretext fehl, statt falschen Klartext zu liefern. In der Beschriftung wird kein Klartext-Hash gespeichert.
- Die Integrität eines **unverschlüsselten** Objekts beruht auf dem `sha256` in seiner Beschriftung, den auch jeder schreiben könnte, der im Kanal posten darf. Für das vorgesehene Modell (ein privater Kanal, den nur du kontrollierst) genügt das. Wird ein Kanal mit anderen geteilt, verwende die age-Verschlüsselung mit einer Passphrase und setze `MTPROTO_STORE_REQUIRE_ENCRYPTION=1`, damit ein von jemand anderem gepostetes unverschlüsseltes Objekt abgelehnt wird, und betrachte Namen und Größen der Objekte als für alle Kanalmitglieder sichtbar.
- Eine über `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY` übergebene Passphrase oder Identität ist in der Prozessumgebung (`/proc/<pid>/environ`) für jeden lesbar, der den Prozess einsehen kann. Verwende auf einem gemeinsam genutzten Rechner lieber `MTPROTO_STORE_AGE_PASSPHRASE_FILE` oder eine Identitätsdatei. Befehlsargumente (`--code`, `--password`, `--token`) sind genauso lesbar, solange der Befehl läuft.

## Kontakte

- https://victorgabriel.dev
- **Projekt:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
