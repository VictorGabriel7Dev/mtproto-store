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

# mtproto-store

*Nutze Telegram als unbegrenzten, in Chunks aufgeteilten Objektspeicher über das native MTProto-Protokoll, als eine einzige eigenständige CLI-Binärdatei.*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** [English](README.md) | [Português](README.pt.md) | [Español](README.es.md) | [Italiano](README.it.md) | Deutsch | [Français](README.fr.md) | [Русский](README.ru.md) | [Bahasa Indonesia](README.id.md) | [Türkçe](README.tr.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Svenska](README.sv.md) | [Čeština](README.cs.md) | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [فارسی](README.fa.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [ไทย](README.th.md) | [Українська](README.uk.md)

Kein Python, keine Bot-API, keine externe Laufzeitumgebung. Eine einzige statische Go-Binärdatei, die sich über MTProto bei einem Telegram-Benutzerkonto anmeldet und beliebige Dateien als Chunk-Uploads in einem privaten Kanal speichert.

## Was es macht

- Meldet sich bei einem Telegram-**Benutzerkonto** an (Telefonnummer -> Login-Code -> optionales 2FA-Passwort) und emuliert den offiziellen Telegram-Desktop-Client, was die Sitzungen stabil hält und Logout-Konflikte mit anderen Clients vermeidet.
- Speichert beliebige Dateien als **Chunk-Uploads** in einem privaten Kanal und umgeht so die Größenlimits von Bots. Jedes gespeicherte Dokument fasst bis zu 1999 MiB, und größere Dateien werden automatisch aufgeteilt.
- Erstellt einen eigenen privaten **Speicherkanal** oder verwendet ihn wieder, markiert ihn mit einem konfigurierbaren Suffix und wählt nur Kanäle aus, die dein Konto erstellt hat (oder den, den du mit `--channel-id` festlegst).
- Teilt Dateien **beliebiger Größe** auf mehrere Dokumente auf, die durch ein Manifest verbunden sind, sodass die Obergrenze pro Datei ein einzelnes Objekt nie begrenzt, und die Teile werden beim Download wieder zusammengesetzt und auf Integrität geprüft.
- Prüft die Integrität mit einem gespeicherten **sha256**, der beim Download automatisch kontrolliert wird, und ein `verify`-Befehl prüft ein gespeichertes Objekt erneut, ohne es auf die Festplatte zu schreiben.
- Optionale **clientseitige Verschlüsselung** mit [age](https://age-encryption.org) (opt-in, standardmäßig aus), die die Payloads vor dem Server privat hält.
- **Streamt** ein Objekt direkt von stdin (`upload --stdin`) oder nach stdout (`download --stdout`), sodass ein Erzeuger oder Verbraucher beliebig große Daten durch `tar` leiten kann, ohne das ganze Objekt auf der Festplatte zwischenzuspeichern (ein Upload hält jeweils nur einen Teil im Statusverzeichnis).
- Listet gespeicherte Elemente auf, widersteht der FLOOD_WAIT-Drosselung und gibt maschinenlesbares JSON auf stdout aus (Exit-Code ungleich null bei Fehlern), was das Skripten erleichtert.

Aufgebaut auf [`gotd/td`](https://github.com/gotd/td) (reines Go-MTProto).

## Installation

Lade eine vorkompilierte Binärdatei für deine Plattform aus dem [neuesten Release](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest) herunter, für Linux (arm64, armv7, amd64, 386), macOS (amd64, arm64) und Windows (amd64, arm64), wobei jedes Release auch `SHA256SUMS.txt` mitliefert. Die statischen Linux-Binärdateien laufen auch auf Android. Oder baue aus dem Quellcode (unten).

## Build

Benötigt Go 1.26 oder neuer.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

`-ldflags="-s -w" -trimpath` entfernt die Debug-Symbole und die DWARF-Tabellen (von etwa 23 MB auf 16 MB). Es cross-kompiliert statisch für jedes Ziel (ohne CGO), und dieselben statischen Linux-Binärdateien laufen auf Android (arm64-v8a, armeabi-v7a, x86_64, x86):

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### Binärgröße

| Build | Größe (eine arch) |
|---|---|
| Standard (`go build`) | ~23 MB |
| `-s -w -trimpath` | ~16 MB |
| das Obige, dann `upx --best --lzma` | ~5-6 MB |

Der MTProto-Stack (`gotd/td` plus ein TLS-Tarnungs-Resolver, der Telegram Desktop nachahmt) macht den Großteil der Größe aus. Die CI komprimiert die Linux-Release-Binärdateien mit **UPX**, das sich beim Start mit vernachlässigbarem Overhead selbst entpackt. Die Binärdateien für macOS und Windows werden unkomprimiert veröffentlicht. Wenn du lieber keine gepackten Binärdateien ausliefern möchtest, ist der unkomprimierte `-s -w`-Build die Alternative.

## Verwendung

Jeder Befehl gibt ein einzelnes JSON-Objekt auf stdout aus (`"ok": true | false`), außer `download --stdout`, das das Objekt selbst schreibt.

| Befehl | Zweck |
|---|---|
| `send-code --phone <number>` | Startet den Login, Telegram sendet den Login-Code |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | Schließt den Login ab |
| `bot-login --token <token>` | Als Bot anmelden (eingeschränkt) |
| `check-auth` (Alias `status`) | Meldet den Authentifizierungsstatus |
| `init-storage [--title <title>] [--channel-id <id>]` | Erstellt oder verwendet den privaten Speicherkanal |
| `upload --dir <path> [flags]` | Lädt die Dateien eines Verzeichnisses als Chunks hoch |
| `upload --stdin --name <name>` | Lädt einen von stdin gelesenen Datenstrom als ein einzelnes Objekt hoch |
| `download --ref <id> --out <path> [flags]` | Lädt ein gespeichertes Objekt herunter (zusammengesetzt und integritätsgeprüft) |
| `download --ref <id> --stdout` | Schreibt ein gespeichertes Objekt nach stdout (Payload nach stdout, Fehler nach stderr) |
| `verify --ref <id>` | Prüft den sha256 eines gespeicherten Objekts erneut, ohne es auf die Festplatte zu schreiben (die Daten werden trotzdem übertragen) |
| `delete --ref <id>[,<id>...]` | Löscht ein oder mehrere gespeicherte Elemente (auch die Teile eines aufgeteilten Objekts) |
| `list-remote` (Alias `list-backups`) | Listet die gespeicherten Elemente auf |
| `meta --ref <id>` | Zeigt die gespeicherten Metadaten eines Elements an, ohne es herunterzuladen |
| `usage` | Meldet, wie viele Objekte und Bytes gespeichert sind |
| `version` (aliases `--version`, `-v`) | Gibt Version und Commit des Builds aus |
| `logout` | Beendet die Sitzung bei Telegram und löscht sie lokal |

## Konfiguration (Umgebung)

| Variable | Standard | Bedeutung |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | Statusverzeichnis (Sitzung, Zielkonfiguration, Logs) |
| `MTPROTO_STORE_TAG` | `MTPS` | Suffix, das die Speicherkanäle dieses Tools markiert |
| `MTPROTO_STORE_LABEL` | (keiner) | Optionaler Name, der als `label` in den Metadaten jedes hochgeladenen Elements gespeichert wird (von `list-remote` zurückgegeben) |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | Deine eigene `api_id` von my.telegram.org |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | Dein eigener `api_hash` |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | Maximale MiB pro Teil, eine größere Datei wird in Teile plus ein Manifest aufgeteilt |
| `MTPROTO_STORE_THREADS` | `4` | Parallele Übertragungs-Threads |
| `MTPROTO_STORE_PART_KB` | `512` | Größe des Übertragungsteils, in KiB |
| `MTPROTO_STORE_AGE_PASSPHRASE` | (keiner) | Optionale [age](https://age-encryption.org)-Passphrase (symmetrisch: verschlüsselt und entschlüsselt) |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | (keiner) | Liest die age-Passphrase aus einer Datei statt aus der Umgebung (hält sie aus `/proc/<pid>/environ` heraus) |
| `MTPROTO_STORE_AGE_RECIPIENT` | (keiner) | age-X25519-öffentliche-Schlüssel, zu denen verschlüsselt wird (asymmetrisch) |
| `MTPROTO_STORE_AGE_IDENTITY` | (keiner) | age-X25519-geheimer-Schlüssel, oder ein Pfad dazu, zum Entschlüsseln |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | (keiner) | Auf `1` setzen, um das Speichern oder Wiederherstellen von Unverschlüsseltem zu verweigern |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | Timeout einer Übertragung oder Auflistung, in Sekunden |

**Hinweis zur Verschlüsselung:** Telegram-Kanäle sind nicht Ende-zu-Ende-verschlüsselt. Setze `MTPROTO_STORE_AGE_PASSPHRASE` (oder `MTPROTO_STORE_AGE_PASSPHRASE_FILE` oder einen Empfänger), um Chiffretext zu speichern, sodass die Payload dann vor dem Server privat ist, auch wenn die Beschriftungs-Metadaten (Name, Größen, Label, Vorgangs-ID und Upload-Zeitpunkt) es nicht sind. age ist ein authentifiziertes Format, daher schlägt die Entschlüsselung bei einem falschen Schlüssel oder einer Manipulation fehl, statt fehlerhafte Bytes zu liefern, und es wird kein separater Klartext-Hash gespeichert. Bewahre die Passphrase oder den Schlüssel sicher auf, ohne sie können verschlüsselte Objekte nicht wiederhergestellt werden.

**Hinweis zu den Nutzungsbedingungen:** Die eingebauten Standardwerte emulieren den offiziellen Telegram-Desktop-Client. Für deine eigenen Deployments beschaffe und setze deine eigene `api_id` / `api_hash` unter <https://my.telegram.org> und prüfe die Nutzungsbedingungen von Telegram. Du bist dafür verantwortlich, wie du dein Konto nutzt.

### Sitzungen und Status

Das Statusverzeichnis enthält alles, was das Tool zwischen den Läufen behält, unter `$MTPROTO_STORE_STATE`:

| Pfad | Inhalt |
|---|---|
| `creds/telegram.session` | die authentifizierte **Sitzung** |
| `dests/telegram.json` | die Speicherkanal-Referenz sowie ID, Name und Telefonnummer des Kontos |
| `staging/tg_auth.json` | kurzlebiger Login-Status (zwischen `send-code` und `sign-in`) |
| `staging/*.mtps` | temporäre Upload-Dateien, die nach Ende des Uploads entfernt werden |
| `logs/progress-*.json` | Fortschritt pro Vorgang |

Die **Sitzung ist ein sensibles Anmeldedatum**: Wer sie lesen kann, kontrolliert das Konto, ohne Passwort- oder 2FA-Abfrage. Das Tool erstellt das Verzeichnis als `0700` (ein bereits vorhandenes behält seine Berechtigungen) und schreibt die Sitzung als `0600`, aber der eigentliche Schutz ist, *wohin* du `MTPROTO_STORE_STATE` zeigen lässt. Halte es auf privatem Speicher. Speziell auf Android bevorzuge den **Credential-Encrypted**-Speicher (z. B. unter `/data/misc_ce/<user>`), der erst nach der Authentifizierung des Benutzers entsperrt wird, gegenüber dem **Device-Encrypted**-Speicher (z. B. `/data/adb`, der schon vor dem ersten Entsperren lesbar ist).

## Danksagungen

Der Kern dieses Tools wurde ursprünglich von **Ash ([@ash-iir](https://github.com/ash-iir))** geschrieben, der den kompilierten MTProto-Speicherclient entworfen hat, auf dem es aufbaut. Die volle Anerkennung für die ursprüngliche Arbeit gebührt ihrem Autor. Dieses Repository extrahiert, entfernt die Marke und verallgemeinert diese Arbeit zu einem eigenständigen, wiederverwendbaren Tool.

## KI-Agenten

Dieses Projekt begrüßt KI- und Agenten-Mitwirkende. Das Tool ist headless und skriptbar: Jeder Befehl antwortet in JSON (`"ok": true | false`), spezifiziert in [CONTRACT.md](CONTRACT.md) und für die Automatisierung erklärt in [docs/AI-AGENTS.md](docs/AI-AGENTS.md). Von Agenten verfasste Änderungen werden an denselben Prüfmaßstab gehalten wie menschliche, siehe [CONTRIBUTING.md](CONTRIBUTING.md).

## Dokumentation

Die vollständige Dokumentation befindet sich im [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki), eine Seite pro Sprache. Der maschinenlesbare Befehlsvertrag steht in [CONTRACT.md](CONTRACT.md), die Versionshistorie in [CHANGELOG.md](CHANGELOG.md), und die Hinweise zum Melden in [SECURITY.md](SECURITY.md). Alle Wiki-Seiten außer dem Befehlsvertrag sind übersetzt, wähle deine Sprache oben auf der Seite.

## Siehe auch

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop): ein durchsuchbares, automatisch aktualisiertes Archiv echter Pixel-`build.prop`-Daten.

## Kontakte

- https://victorgabriel.dev
- **Projekt:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## Lizenz

**AGPL-3.0-or-later**, (C) Ash ([@ash-iir](https://github.com/ash-iir)) und Mitwirkende. Siehe [LICENSE](LICENSE). Eine modifizierte Version als Netzwerkdienst zu betreiben verpflichtet dich, deren Quellcode anzubieten.

## Markenzeichen

Telegram ist eine Marke der Telegram FZ-LLC. MTProto ist ein von Telegram entwickeltes Protokoll. Dieses Projekt ist unabhängig und steht in keiner Verbindung zu Telegram, wird von ihm weder unterstützt noch gesponsert. Alle anderen Namen und Marken sind Eigentum ihrer jeweiligen Inhaber.

## Schlagwörter

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
