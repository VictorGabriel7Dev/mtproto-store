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

*Använd Telegram som obegränsad, uppdelad objektlagring via det inbyggda MTProto-protokollet, som en enda fristående CLI-binär.*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** [English](README.md) | [Português](README.pt.md) | [Español](README.es.md) | [Italiano](README.it.md) | [Deutsch](README.de.md) | [Français](README.fr.md) | [Русский](README.ru.md) | [Bahasa Indonesia](README.id.md) | [Türkçe](README.tr.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | Svenska | [Čeština](README.cs.md) | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [فارسی](README.fa.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [ไทย](README.th.md) | [Українська](README.uk.md)

Inget Python, inget bot-API, ingen extern körmiljö. En enda statisk Go-binär som loggar in på ett Telegram-användarkonto över MTProto och lagrar godtyckliga filer som uppdelade uppladdningar i en privat kanal.

## Vad det gör

- Loggar in på ett Telegram-**användarkonto** (telefonnummer -> inloggningskod -> valfritt 2FA-lösenord) och emulerar den officiella Telegram Desktop-klienten, vilket håller sessionerna stabila och undviker utloggningskonflikter med andra klienter.
- Lagrar godtyckliga filer som **uppdelade uppladdningar** i en privat kanal och kringgår botens storleksgränser. Varje lagrat dokument rymmer upp till 1999 MiB, och större filer delas upp automatiskt.
- Skapar eller återanvänder sin egen privata **lagringskanal**, märkt med ett konfigurerbart suffix, och väljer bara kanaler som ditt konto har skapat (eller den du låser med `--channel-id`).
- Delar upp filer **av valfri storlek** över flera dokument som binds samman av ett manifest, så att taket per fil aldrig begränsar ett enskilt objekt, och delarna sätts ihop igen och integritetskontrolleras vid nedladdning.
- Verifierar integriteten med en lagrad **sha256**, kontrollerad automatiskt vid nedladdning, och kommandot `verify` kontrollerar ett lagrat objekt på nytt utan att skriva det till disk.
- Valfri **klientsidig kryptering** med [age](https://age-encryption.org) (tillval, av som standard), som håller nyttolasterna privata från servern.
- **Strömmar** ett objekt direkt från stdin (`upload --stdin`) eller till stdout (`download --stdout`), så att en producent eller konsument kan skicka godtyckligt stora data genom `tar` utan att först lagra hela objektet på disk (en uppladdning håller en del i taget i tillståndskatalogen).
- Listar lagrade objekt, står emot FLOOD_WAIT-strypning och skriver ut maskinläsbar JSON på stdout (nollskild avslutningskod vid fel) för enkel skriptning.

Byggd på [`gotd/td`](https://github.com/gotd/td) (ren Go-MTProto).

## Installation

Ladda ner en förbyggd binär för din plattform från den [senaste releasen](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest), för Linux (arm64, armv7, amd64, 386), macOS (amd64, arm64) och Windows (amd64, arm64), och varje release levererar även `SHA256SUMS.txt`. De statiska Linux-binärerna körs även på Android. Eller bygg från källkod (nedan).

## Bygga

Kräver Go 1.26 eller senare.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

`-ldflags="-s -w" -trimpath` tar bort felsökningssymbolerna och DWARF-tabellerna (cirka 23 MB ner till 16 MB). Den korskompilerar statiskt för valfri målplattform (ingen CGO), och samma statiska Linux-binärer körs på Android (arm64-v8a, armeabi-v7a, x86_64, x86):

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### Binärstorlek

| Bygge | Storlek (en arkitektur) |
|---|---|
| standard (`go build`) | ~23 MB |
| `-s -w -trimpath` | ~16 MB |
| samma som ovan, sedan `upx --best --lzma` | ~5-6 MB |

MTProto-stacken (`gotd/td` plus en TLS-kamouflageresolver som efterliknar Telegram Desktop) står för merparten av storleken. CI komprimerar release-binärerna för Linux med **UPX**, som packar upp sig själv vid start med försumbar overhead. Binärerna för macOS och Windows publiceras okomprimerade. Om du föredrar att inte distribuera packade binärer är den okomprimerade `-s -w`-byggningen reservalternativet.

## Användning

Varje kommando skriver ut ett enda JSON-objekt till stdout (`"ok": true | false`), utom `download --stdout`, som skriver själva objektet.

| Kommando | Syfte |
|---|---|
| `send-code --phone <number>` | Starta inloggning, Telegram skickar inloggningskoden |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | Slutför inloggning |
| `bot-login --token <token>` | Logga in som bot (begränsat) |
| `check-auth` (alias `status`) | Rapportera autentiseringstillstånd |
| `init-storage [--title <title>] [--channel-id <id>]` | Skapa eller återanvänd den privata lagringskanalen |
| `upload --dir <path> [flags]` | Laddar upp filerna i en katalog i delar |
| `upload --stdin --name <name>` | Laddar upp en ström läst från stdin som ett enda objekt |
| `download --ref <id> --out <path> [flags]` | Ladda ner ett lagrat objekt (sätts ihop igen och integritetsverifieras) |
| `download --ref <id> --stdout` | Skriver ett lagrat objekt till stdout (nyttolast till stdout, fel till stderr) |
| `verify --ref <id>` | Kontrollera ett lagrat objekts sha256 på nytt utan att skriva det till disk (data överförs ändå) |
| `delete --ref <id>[,<id>...]` | Ta bort ett eller flera lagrade objekt (även delarna av ett uppdelat objekt) |
| `list-remote` (alias `list-backups`) | Lista lagrade objekt |
| `meta --ref <id>` | Visa ett objekts lagrade metadata utan att ladda ner |
| `usage` | Rapportera hur många objekt och byte som lagras |
| `version` (aliases `--version`, `-v`) | Skriver ut byggets version och commit |
| `logout` | Avsluta sessionen hos Telegram och radera den lokalt |

## Konfiguration (miljö)

| Variabel | Standard | Betydelse |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | Tillståndskatalog (session, destinationskonfiguration, loggar) |
| `MTPROTO_STORE_TAG` | `MTPS` | Suffix som markerar det här verktygets lagringskanaler |
| `MTPROTO_STORE_LABEL` | (ingen) | Valfritt namn som sparas som `label` i metadata för varje uppladdat objekt (returneras av `list-remote`) |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | Ditt eget `api_id` från my.telegram.org |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | Ditt eget `api_hash` |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | Max MiB per del, en större fil delas upp i delar plus ett manifest |
| `MTPROTO_STORE_THREADS` | `4` | Parallella överföringstrådar |
| `MTPROTO_STORE_PART_KB` | `512` | Överföringens delstorlek, i KiB |
| `MTPROTO_STORE_AGE_PASSPHRASE` | (ingen) | Valfri [age](https://age-encryption.org)-lösenfras (symmetrisk: krypterar och dekrypterar) |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | (ingen) | Läser age-lösenfrasen från en fil i stället för miljön (håller den borta från `/proc/<pid>/environ`) |
| `MTPROTO_STORE_AGE_RECIPIENT` | (ingen) | age X25519-publik(a) nyckel(nycklar) att kryptera till (asymmetriskt) |
| `MTPROTO_STORE_AGE_IDENTITY` | (ingen) | age X25519-hemlig nyckel, eller en sökväg till en, för att dekryptera |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | (ingen) | Sätt till `1` för att vägra lagra eller återställa något okrypterat |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | Tidsgräns för en överföring eller listning, i sekunder |

**Krypteringsnot:** Telegram-kanaler är inte totalsträckskrypterade. Ange `MTPROTO_STORE_AGE_PASSPHRASE` (eller `MTPROTO_STORE_AGE_PASSPHRASE_FILE`, eller en mottagare) för att lagra chiffertext, så är nyttolasten privat från servern, men bildtextens metadata (namn, storlekar, etikett, operations-id och uppladdningstid) är det inte. age är ett autentiserat format, så en felaktig nyckel eller manipulation gör att dekrypteringen misslyckas i stället för att ge felaktiga byte, och ingen separat hash av klartexten lagras. Håll lösenfrasen eller nyckeln säker: utan den kan krypterade objekt inte återställas.

**Villkor för tjänsten (not):** de inbyggda standardvärdena emulerar den officiella Telegram Desktop-klienten. För dina egna driftsättningar, skaffa och ange ditt eget `api_id` / `api_hash` på <https://my.telegram.org> och läs igenom Telegrams användarvillkor. Du är ansvarig för hur du använder ditt konto.

### Sessioner och tillstånd

Tillståndskatalogen innehåller allt som verktyget behåller mellan körningar, under `$MTPROTO_STORE_STATE`:

| Sökväg | Innehåll |
|---|---|
| `creds/telegram.session` | den autentiserade **sessionen** |
| `dests/telegram.json` | referensen till lagringskanalen samt kontots id, namn och telefonnummer |
| `staging/tg_auth.json` | kortlivat inloggningstillstånd (mellan `send-code` och `sign-in`) |
| `staging/*.mtps` | tillfälliga uppladdningsfiler, tas bort när uppladdningen är klar |
| `logs/progress-*.json` | förlopp per operation |

**Sessionen är en känslig autentiseringsuppgift**: vem som helst som kan läsa den kontrollerar kontot, utan lösenord eller 2FA-fråga. Verktyget skapar katalogen `0700` (en som redan finns behåller sina rättigheter) och skriver sessionen `0600`, men det verkliga skyddet är *var* du pekar `MTPROTO_STORE_STATE`. Håll den på privat lagring. Specifikt på Android, föredra **Credential-Encrypted**-lagring (t.ex. under `/data/misc_ce/<user>`), som låses upp först efter att användaren autentiserat sig, framför **Device-Encrypted**-lagring (t.ex. `/data/adb`, läsbar före första upplåsningen).

## Erkännanden

Kärnan i det här verktyget skrevs ursprungligen av **Ash ([@ash-iir](https://github.com/ash-iir))**, som designade den kompilerade MTProto-lagringsklient som det bygger på. All heder för det ursprungliga arbetet går till dess upphovsperson. Det här arkivet extraherar det arbetet, tar bort varumärkningen och generaliserar det till ett fristående, återanvändbart verktyg.

## AI-agenter

Det här projektet välkomnar AI- och agentbidragsgivare. Verktyget är huvudlöst och skriptbart: varje kommando svarar i JSON (`"ok": true | false`), specificerat i [CONTRACT.md](CONTRACT.md) och förklarat för automatisering i [docs/AI-AGENTS.md](docs/AI-AGENTS.md). Agentförfattade ändringar hålls till samma granskningskrav som mänskliga, se [CONTRIBUTING.md](CONTRIBUTING.md).

## Dokumentation

Den fullständiga dokumentationen finns i [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki), en sida per språk. Det maskinläsbara kommandokontraktet finns i [CONTRACT.md](CONTRACT.md), versionshistoriken i [CHANGELOG.md](CHANGELOG.md) och rapporteringsvägledningen i [SECURITY.md](SECURITY.md). Alla wiki-sidor utom kommandokontraktet är översatta, välj ditt språk högst upp på sidan.

## Se även

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop): ett bläddringsbart, automatiskt uppdaterat arkiv med riktiga Pixel-`build.prop`-data.

## Kontakter

- https://victorgabriel.dev
- **Projekt:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## Licens

**AGPL-3.0-or-later**, (C) Ash ([@ash-iir](https://github.com/ash-iir)) och bidragsgivare. Se [LICENSE](LICENSE). Att köra en modifierad version som en nätverkstjänst förpliktar dig att erbjuda dess källkod.

## Varumärken

Telegram är ett varumärke som tillhör Telegram FZ-LLC. MTProto är ett protokoll utvecklat av Telegram. Det här projektet är oberoende och är inte anslutet till, rekommenderat av eller sponsrat av Telegram. Alla andra namn och varumärken tillhör sina respektive ägare.

## Taggar

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
