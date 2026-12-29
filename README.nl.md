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

*Gebruik Telegram als onbeperkte, in stukken verdeelde objectopslag, via het native MTProto-protocol, als een enkele zelfstandige CLI-binary.*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** [English](README.md) | [Português](README.pt.md) | [Español](README.es.md) | [Italiano](README.it.md) | [Deutsch](README.de.md) | [Français](README.fr.md) | [Русский](README.ru.md) | [Bahasa Indonesia](README.id.md) | [Türkçe](README.tr.md) | [Polski](README.pl.md) | Nederlands | [Svenska](README.sv.md) | [Čeština](README.cs.md) | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [فارسی](README.fa.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [ไทย](README.th.md) | [Українська](README.uk.md)

Geen Python, geen bot-API, geen externe runtime. Een enkele statische Go-binary die zich aanmeldt bij een Telegram-gebruikersaccount via MTProto en willekeurige bestanden als in stukken verdeelde uploads opslaat in een privékanaal.

## Wat het doet

- Meldt zich aan bij een Telegram-**gebruikersaccount** (telefoonnummer -> inlogcode -> optioneel 2FA-wachtwoord) en emuleert daarbij de officiële Telegram Desktop-client, wat sessies stabiel houdt en uitlogconflicten met andere clients voorkomt.
- Slaat willekeurige bestanden op als **in stukken verdeelde uploads** in een privékanaal en omzeilt zo de groottelimieten voor bots. Elk opgeslagen document bevat maximaal 1999 MiB, en grotere bestanden worden automatisch gesplitst.
- Maakt of hergebruikt zijn eigen privé-**opslagkanaal**, gemarkeerd met een configureerbaar achtervoegsel, en kiest alleen kanalen die door jouw account zijn aangemaakt (of het kanaal dat je vastzet met `--channel-id`).
- Splitst bestanden **van elke grootte** over meerdere documenten die door een manifest zijn verbonden, zodat de limiet per bestand nooit een enkel object beperkt, en onderdelen worden bij het downloaden weer samengevoegd en op integriteit gecontroleerd.
- Verifieert de integriteit met een opgeslagen **sha256**, automatisch gecontroleerd bij het downloaden, en een `verify`-commando hercontroleert een opgeslagen object zonder het naar schijf te schrijven.
- Optionele **versleuteling aan de clientzijde** met [age](https://age-encryption.org) (optioneel, standaard uit), waardoor payloads privé blijven voor de server.
- **Streamt** een object rechtstreeks vanaf stdin (`upload --stdin`) of naar stdout (`download --stdout`), zodat een producent of consument willekeurig grote gegevens door `tar` kan leiden zonder eerst het hele object op schijf te zetten (een upload bewaart telkens één onderdeel in de toestandsmap).
- Toont een lijst van opgeslagen items, weerstaat FLOOD_WAIT-beperking en drukt machineleesbare JSON af op stdout (niet-nul exitcode bij een fout) voor eenvoudig scripten.

Gebouwd op [`gotd/td`](https://github.com/gotd/td) (pure-Go MTProto).

## Installatie

Download een vooraf gebouwde binary voor je platform van de [nieuwste release](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest), voor Linux (arm64, armv7, amd64, 386), macOS (amd64, arm64) en Windows (amd64, arm64), waarbij elke release ook `SHA256SUMS.txt` levert. De statische Linux-binaries draaien ook op Android. Of bouw vanaf de bron (hieronder).

## Bouwen

Vereist Go 1.26 of nieuwer.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

`-ldflags="-s -w" -trimpath` verwijdert de debugsymbolen en DWARF-tabellen (van ongeveer 23 MB naar 16 MB). Het cross-compileert statisch voor elk doel (zonder CGO), en dezelfde statische Linux-binaries draaien op Android (arm64-v8a, armeabi-v7a, x86_64, x86):

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### Grootte van de binary

| Bouw | Grootte (één architectuur) |
|---|---|
| standaard (`go build`) | ~23 MB |
| `-s -w -trimpath` | ~16 MB |
| het bovenstaande, daarna `upx --best --lzma` | ~5-6 MB |

De MTProto-stack (`gotd/td` plus een TLS-camouflageresolver die Telegram Desktop nabootst) vormt het grootste deel van de grootte. CI comprimeert de release-binaries voor Linux met **UPX**, dat zichzelf bij het opstarten uitpakt met verwaarloosbare overhead. De binaries voor macOS en Windows worden ongecomprimeerd gepubliceerd. Als je liever geen ingepakte binaries levert, is de ongecomprimeerde `-s -w`-build de terugvaloptie.

## Gebruik

Elk commando drukt één JSON-object af op stdout (`"ok": true | false`), behalve `download --stdout`, dat het object zelf schrijft.

| Commando | Doel |
|---|---|
| `send-code --phone <number>` | Start het inloggen, Telegram stuurt de inlogcode |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | Voltooi het inloggen |
| `bot-login --token <token>` | Inloggen als bot (beperkt) |
| `check-auth` (alias `status`) | Rapporteer de authenticatiestatus |
| `init-storage [--title <title>] [--channel-id <id>]` | Maak of hergebruik het privé-opslagkanaal |
| `upload --dir <path> [flags]` | Uploadt de bestanden in een map in delen |
| `upload --stdin --name <name>` | Upload een stream gelezen van stdin als één object |
| `download --ref <id> --out <path> [flags]` | Download een opgeslagen object (weer samengevoegd en op integriteit geverifieerd) |
| `download --ref <id> --stdout` | Schrijft een opgeslagen object naar stdout (payload naar stdout, fouten naar stderr) |
| `verify --ref <id>` | Controleer de sha256 van een opgeslagen object opnieuw zonder het naar schijf te schrijven (de gegevens worden wel overgedragen) |
| `delete --ref <id>[,<id>...]` | Verwijder een of meer opgeslagen items (ook de onderdelen van een gesplitst object) |
| `list-remote` (alias `list-backups`) | Toon een lijst van opgeslagen items |
| `meta --ref <id>` | Toon de opgeslagen metadata van één item zonder te downloaden |
| `usage` | Rapporteer hoeveel objecten en bytes zijn opgeslagen |
| `version` (aliases `--version`, `-v`) | Toont de versie en commit van de build |
| `logout` | Beëindig de sessie bij Telegram en verwijder haar lokaal |

## Configuratie (omgeving)

| Variabele | Standaard | Betekenis |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | Toestandsmap (sessie, bestemmingsconfiguratie, logs) |
| `MTPROTO_STORE_TAG` | `MTPS` | Achtervoegsel dat de opslagkanalen van dit hulpmiddel markeert |
| `MTPROTO_STORE_LABEL` | (geen) | Optionele naam die als `label` wordt opgeslagen in de metadata van elk geüpload item (teruggegeven door `list-remote`) |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | Je eigen `api_id` van my.telegram.org |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | Je eigen `api_hash` |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | Maximaal MiB per onderdeel, een groter bestand wordt gesplitst in onderdelen plus een manifest |
| `MTPROTO_STORE_THREADS` | `4` | Parallelle overdrachtsthreads |
| `MTPROTO_STORE_PART_KB` | `512` | Grootte van het overdrachtsonderdeel, in KiB |
| `MTPROTO_STORE_AGE_PASSPHRASE` | (geen) | Optionele [age](https://age-encryption.org)-wachtwoordzin (symmetrisch: versleutelt en ontsleutelt) |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | (geen) | Leest de age-wachtwoordzin uit een bestand in plaats van de omgeving (houdt deze buiten `/proc/<pid>/environ`) |
| `MTPROTO_STORE_AGE_RECIPIENT` | (geen) | age X25519-publieke sleutel(s) om naar te versleutelen (asymmetrisch) |
| `MTPROTO_STORE_AGE_IDENTITY` | (geen) | age X25519-geheime sleutel, of een pad daarnaartoe, om te ontsleutelen |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | (geen) | Stel in op `1` om te weigeren iets onversleutelds op te slaan of te herstellen |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | Time-out van een overdracht of het opvragen van een lijst, in seconden |

**Opmerking over versleuteling:** Telegram-kanalen zijn niet end-to-end versleuteld. Stel `MTPROTO_STORE_AGE_PASSPHRASE` (of `MTPROTO_STORE_AGE_PASSPHRASE_FILE`, of een ontvanger) in om cijfertekst op te slaan, de payload is dan privé voor de server, al geldt dat niet voor de bijschriftmetadata (naam, groottes, label, bewerkings-id en uploadtijd). age is een geauthenticeerd formaat, dus bij een verkeerde sleutel of manipulatie mislukt de ontsleuteling in plaats van foutieve bytes op te leveren, en er wordt geen aparte hash van de leesbare tekst opgeslagen. Bewaar de wachtwoordzin of sleutel veilig: zonder deze kunnen versleutelde objecten niet worden hersteld.

**Opmerking over de servicevoorwaarden:** de ingebouwde standaardwaarden emuleren de officiële Telegram Desktop-client. Verkrijg en stel voor je eigen implementaties je eigen `api_id` / `api_hash` in op <https://my.telegram.org> en bekijk de servicevoorwaarden van Telegram. Je bent zelf verantwoordelijk voor hoe je je account gebruikt.

### Sessies en toestand

De toestandsmap bevat alles wat het hulpmiddel tussen uitvoeringen bewaart, onder `$MTPROTO_STORE_STATE`:

| Pad | Inhoud |
|---|---|
| `creds/telegram.session` | de geauthenticeerde **sessie** |
| `dests/telegram.json` | de verwijzing naar het opslagkanaal, plus de id, de naam en het telefoonnummer van het account |
| `staging/tg_auth.json` | kortstondige inlogtoestand (tussen `send-code` en `sign-in`) |
| `staging/*.mtps` | tijdelijke uploadbestanden, verwijderd zodra de upload eindigt |
| `logs/progress-*.json` | voortgang per bewerking |

De **sessie is een gevoelige credential**: iedereen die haar kan lezen, beheert het account, zonder vraag om wachtwoord of 2FA. Het hulpmiddel maakt de map aan met `0700` (een map die al bestaat, behoudt haar rechten) en schrijft de sessie weg met `0600`, maar de echte bescherming is *waar* je `MTPROTO_STORE_STATE` naar laat wijzen. Houd die op privéopslag. Geef specifiek op Android de voorkeur aan **Credential-Encrypted**-opslag (bijv. onder `/data/misc_ce/<user>`), die pas wordt ontgrendeld nadat de gebruiker zich heeft geauthenticeerd, boven **Device-Encrypted**-opslag (bijv. `/data/adb`, die leesbaar is vóór de eerste ontgrendeling).

## Dankbetuigingen

De kern van dit hulpmiddel is oorspronkelijk geschreven door **Ash ([@ash-iir](https://github.com/ash-iir))**, die de op gecompileerde MTProto gebaseerde opslagclient ontwierp waarop het is gebouwd. Alle eer voor het oorspronkelijke werk gaat naar de auteur ervan. Deze repository extraheert, de-brandt en generaliseert dat werk tot een zelfstandig, herbruikbaar hulpmiddel.

## AI-agents

Dit project verwelkomt AI- en agentbijdragers. Het hulpmiddel is headless en scriptbaar: elk commando antwoordt in JSON (`"ok": true | false`), gespecificeerd in [CONTRACT.md](CONTRACT.md) en voor automatisering toegelicht in [docs/AI-AGENTS.md](docs/AI-AGENTS.md). Door agents geschreven wijzigingen worden aan dezelfde reviewlat gehouden als die van mensen, zie [CONTRIBUTING.md](CONTRIBUTING.md).

## Documentatie

Volledige documentatie staat in de [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki), één pagina per taal. Het machineleesbare commandocontract staat in [CONTRACT.md](CONTRACT.md), de versiegeschiedenis in [CHANGELOG.md](CHANGELOG.md) en richtlijnen voor rapportage in [SECURITY.md](SECURITY.md). Elke wikipagina behalve het commandocontract is vertaald, kies je taal bovenaan de pagina.

## Zie ook

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop): een doorzoekbaar, automatisch bijgewerkt archief van echte Pixel-`build.prop`-gegevens.

## Contact

- https://victorgabriel.dev
- **Project:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## Licentie

**AGPL-3.0-or-later**, (C) Ash ([@ash-iir](https://github.com/ash-iir)) en bijdragers. Zie [LICENSE](LICENSE). Het draaien van een gewijzigde versie als netwerkdienst verplicht je de broncode ervan aan te bieden.

## Handelsmerken

Telegram is een handelsmerk van Telegram FZ-LLC. MTProto is een protocol ontwikkeld door Telegram. Dit project is onafhankelijk en is niet gelieerd aan, goedgekeurd door of gesponsord door Telegram. Alle andere namen en handelsmerken zijn eigendom van hun respectieve eigenaren.

## Labels

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
