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

*Používejte Telegram jako neomezené, na části rozdělené objektové úložiště přes nativní protokol MTProto, jako jediný samostatný binární soubor CLI.*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** [English](README.md) | [Português](README.pt.md) | [Español](README.es.md) | [Italiano](README.it.md) | [Deutsch](README.de.md) | [Français](README.fr.md) | [Русский](README.ru.md) | [Bahasa Indonesia](README.id.md) | [Türkçe](README.tr.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Svenska](README.sv.md) | Čeština | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [فارسی](README.fa.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [ไทย](README.th.md) | [Українська](README.uk.md)

Žádný Python, žádné bot API, žádné externí běhové prostředí. Jediný statický binární soubor Go, který se přihlásí k uživatelskému účtu Telegramu přes MTProto a ukládá libovolné soubory jako nahrávání rozdělená na části v soukromém kanálu.

## Co to dělá

- Přihlásí se k **uživatelskému účtu** Telegramu (telefonní číslo -> přihlašovací kód -> volitelné heslo 2FA), přičemž emuluje oficiálního klienta Telegram Desktop, což udržuje relace stabilní a zabraňuje konfliktům odhlášení s jinými klienty.
- Ukládá libovolné soubory jako **nahrávání rozdělená na části** v soukromém kanálu a obchází tak limity velikosti pro boty. Každý uložený dokument pojme až 1999 MiB a větší soubory se rozdělí automaticky.
- Vytváří nebo znovu používá vlastní soukromý **kanál úložiště**, označený konfigurovatelnou příponou, a vybírá jen kanály, které vytvořil váš účet (nebo ten, který určíte pomocí `--channel-id`).
- Rozděluje soubory **libovolné velikosti** na více dokumentů propojených manifestem, takže strop na jeden soubor nikdy neomezuje jediný objekt, a části se při stahování znovu složí a ověří na integritu.
- Ověřuje integritu pomocí uloženého **sha256**, kontrolovaného automaticky při stahování, a příkaz `verify` znovu ověří uložený objekt bez zápisu na disk.
- Volitelné **šifrování na straně klienta** pomocí [age](https://age-encryption.org) (dobrovolné, ve výchozím stavu vypnuté), což zachovává obsah soukromý před serverem.
- **Streamuje** objekt přímo ze stdin (`upload --stdin`) nebo na stdout (`download --stdout`), takže producent či konzument může přes `tar` posílat libovolně velká data, aniž by nejprve ukládal celý objekt na disk (při nahrávání je v adresáři stavu vždy jen jedna část).
- Vypisuje uložené položky, odolává omezování FLOOD_WAIT a tiskne strojově čitelný JSON na stdout (nenulový návratový kód při chybě) pro snadné skriptování.

Postaveno na [`gotd/td`](https://github.com/gotd/td) (čistý Go MTProto).

## Instalace

Stáhněte si předpřipravený binární soubor pro svou platformu z [posledního vydání](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest) pro Linux (arm64, armv7, amd64, 386), macOS (amd64, arm64) a Windows (amd64, arm64), přičemž každé vydání dodává i `SHA256SUMS.txt`. Statické binární soubory pro Linux běží i na Androidu. Nebo sestavte ze zdrojového kódu (níže).

## Sestavení

Vyžaduje Go 1.26 nebo novější.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

`-ldflags="-s -w" -trimpath` odstraní ladicí symboly a tabulky DWARF (z přibližně 23 MB na 16 MB). Staticky se křížově kompiluje pro libovolný cíl (bez CGO) a stejné statické binární soubory pro Linux běží na Androidu (arm64-v8a, armeabi-v7a, x86_64, x86):

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### Velikost binárního souboru

| Sestavení | Velikost (jedna architektura) |
|---|---|
| výchozí (`go build`) | ~23 MB |
| `-s -w -trimpath` | ~16 MB |
| výše uvedené, poté `upx --best --lzma` | ~5-6 MB |

Zásobník MTProto (`gotd/td` plus resolver s TLS kamufláží napodobující Telegram Desktop) tvoří většinu velikosti. CI komprimuje binární soubory vydání pro Linux pomocí **UPX**, který se při startu sám rozbalí se zanedbatelnou režií. Binární soubory pro macOS a Windows se publikují nekomprimované. Pokud raději nechcete dodávat zabalené binární soubory, záložní možností je nekomprimované sestavení `-s -w`.

## Použití

Každý příkaz vytiskne jediný objekt JSON na stdout (`"ok": true | false`), kromě `download --stdout`, který zapisuje samotný objekt.

| Příkaz | Účel |
|---|---|
| `send-code --phone <number>` | Zahájit přihlášení, Telegram odešle přihlašovací kód |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | Dokončit přihlášení |
| `bot-login --token <token>` | Přihlásit jako bot (omezené) |
| `check-auth` (alias `status`) | Nahlásit stav ověření |
| `init-storage [--title <title>] [--channel-id <id>]` | Vytvořit nebo znovu použít soukromý kanál úložiště |
| `upload --dir <path> [flags]` | Nahraje soubory z adresáře po částech |
| `upload --stdin --name <name>` | Nahraje proud načtený ze stdin jako jediný objekt |
| `download --ref <id> --out <path> [flags]` | Stáhnout uložený objekt (znovu složený a s ověřenou integritou) |
| `download --ref <id> --stdout` | Zapíše uložený objekt na stdout (data na stdout, chyby na stderr) |
| `verify --ref <id>` | Znovu ověřit sha256 uloženého objektu bez zápisu na disk (data se přesto přenášejí) |
| `delete --ref <id>[,<id>...]` | Smazat jednu nebo více uložených položek (i části rozděleného objektu) |
| `list-remote` (alias `list-backups`) | Vypsat uložené položky |
| `meta --ref <id>` | Zobrazit uložená metadata jedné položky bez stažení |
| `usage` | Nahlásit, kolik objektů a bajtů je uloženo |
| `version` (aliases `--version`, `-v`) | Vypíše verzi a commit sestavení |
| `logout` | Ukončit relaci v Telegramu a smazat ji místně |

## Konfigurace (prostředí)

| Proměnná | Výchozí | Význam |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | Adresář stavu (relace, konfigurace cíle, logy) |
| `MTPROTO_STORE_TAG` | `MTPS` | Přípona, která označuje kanály úložiště tohoto nástroje |
| `MTPROTO_STORE_LABEL` | (žádné) | Volitelný název uložený jako `label` v metadatech každé nahrané položky (vrací ho `list-remote`) |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | Váš vlastní `api_id` z my.telegram.org |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | Váš vlastní `api_hash` |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | Maximum MiB na část, větší soubor se rozdělí na části plus manifest |
| `MTPROTO_STORE_THREADS` | `4` | Paralelní přenosová vlákna |
| `MTPROTO_STORE_PART_KB` | `512` | Velikost přenosové části, v KiB |
| `MTPROTO_STORE_AGE_PASSPHRASE` | (žádné) | Volitelné heslo [age](https://age-encryption.org) (symetricky: šifruje i dešifruje) |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | (žádné) | Načte heslo age ze souboru místo z prostředí (nedostane se tak do `/proc/<pid>/environ`) |
| `MTPROTO_STORE_AGE_RECIPIENT` | (žádné) | Veřejný klíč(e) age X25519, pro který se šifruje (asymetricky) |
| `MTPROTO_STORE_AGE_IDENTITY` | (žádné) | Tajný klíč age X25519 nebo cesta k němu pro dešifrování |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | (žádné) | Nastavte na `1`, chcete-li odmítnout uložení nebo obnovení čehokoli nešifrovaného |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | Časový limit přenosu nebo výpisu, v sekundách |

**Poznámka k šifrování:** kanály Telegramu nejsou šifrovány end-to-end. Nastavte `MTPROTO_STORE_AGE_PASSPHRASE` (nebo `MTPROTO_STORE_AGE_PASSPHRASE_FILE`, nebo příjemce), abyste ukládali šifrovaný text, obsah je pak soukromý před serverem, i když metadata popisku (název, velikosti, štítek, identifikátor operace a čas nahrání) nikoli. age je autentizovaný formát, takže při nesprávném klíči nebo jakékoli manipulaci dešifrování selže, místo aby vrátilo chybná data, a žádný samostatný otisk otevřeného textu se neukládá. Heslo nebo klíč uchovávejte v bezpečí: bez něj nelze zašifrované objekty obnovit.

**Poznámka k podmínkám služby:** vestavěné výchozí hodnoty emulují oficiálního klienta Telegram Desktop. Pro vlastní nasazení získejte a nastavte vlastní `api_id` / `api_hash` na <https://my.telegram.org> a prostudujte si podmínky služby Telegramu. Nesete odpovědnost za to, jak svůj účet používáte.

### Relace a stav

Adresář stavu obsahuje vše, co si nástroj uchovává mezi spuštěními, v `$MTPROTO_STORE_STATE`:

| Cesta | Obsah |
|---|---|
| `creds/telegram.session` | ověřená **relace** |
| `dests/telegram.json` | odkaz na kanál úložiště a také identifikátor, jméno a telefonní číslo účtu |
| `staging/tg_auth.json` | krátkodobý stav přihlášení (mezi `send-code` a `sign-in`) |
| `staging/*.mtps` | dočasné soubory nahrávání, po jeho skončení se odstraní |
| `logs/progress-*.json` | průběh pro každou operaci |

**Relace je citlivý přihlašovací údaj**: kdokoli, kdo ji dokáže přečíst, ovládá účet, bez výzvy k zadání hesla nebo 2FA. Nástroj vytvoří adresář s právy `0700` (již existující si ponechá svá práva) a zapíše relaci s právy `0600`, ale skutečnou ochranou je to, *kam* nasměrujete `MTPROTO_STORE_STATE`. Uchovávejte ji v soukromém úložišti. Konkrétně na Androidu preferujte úložiště **Credential-Encrypted** (např. pod `/data/misc_ce/<user>`), které se odemkne až po ověření uživatele, před úložištěm **Device-Encrypted** (např. `/data/adb`, čitelným před prvním odemčením).

## Poděkování

Jádro tohoto nástroje původně napsal **Ash ([@ash-iir](https://github.com/ash-iir))**, který navrhl klienta úložiště na zkompilovaném MTProto, na němž je postaven. Veškeré uznání za původní práci patří jejímu autorovi. Tento repozitář extrahuje, odstraňuje branding a zobecňuje tuto práci do samostatného, znovupoužitelného nástroje.

## AI agenti

Tento projekt vítá přispěvatele z řad AI a agentů. Nástroj je bezhlavý a skriptovatelný: každý příkaz odpovídá ve formátu JSON (`"ok": true | false`), což je specifikováno v [CONTRACT.md](CONTRACT.md) a vysvětleno pro automatizaci v [docs/AI-AGENTS.md](docs/AI-AGENTS.md). Změny vytvořené agentem podléhají stejné laťce kontroly jako lidské, viz [CONTRIBUTING.md](CONTRIBUTING.md).

## Dokumentace

Úplná dokumentace se nachází ve [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki), jedna stránka na jazyk. Strojově čitelný kontrakt příkazů je v [CONTRACT.md](CONTRACT.md), historie verzí v [CHANGELOG.md](CHANGELOG.md) a pokyny k hlášení v [SECURITY.md](SECURITY.md). Každá stránka wiki kromě kontraktu příkazů je přeložena, vyberte si svůj jazyk nahoře na stránce.

## Viz také

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop): procházitelný, automaticky aktualizovaný archiv skutečných dat `build.prop` z Pixelů.

## Kontakty

- https://victorgabriel.dev
- **Projekt:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## Licence

**AGPL-3.0-or-later**, (C) Ash ([@ash-iir](https://github.com/ash-iir)) a přispěvatelé. Viz [LICENSE](LICENSE). Provozování upravené verze jako síťové služby vás zavazuje nabídnout její zdrojový kód.

## Ochranné známky

Telegram je ochranná známka společnosti Telegram FZ-LLC. MTProto je protokol vyvinutý společností Telegram. Tento projekt je nezávislý a není spojen s Telegramem, jím podporován ani sponzorován. Všechna ostatní jména a ochranné známky jsou majetkem svých příslušných vlastníků.

## Štítky

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
