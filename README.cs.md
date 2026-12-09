[English](README.md) | [Português](README.pt.md) | [Español](README.es.md) | [Italiano](README.it.md) | [Deutsch](README.de.md) | [Français](README.fr.md) | [Русский](README.ru.md) | [Bahasa Indonesia](README.id.md) | [Türkçe](README.tr.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Svenska](README.sv.md) | **Čeština** | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [فارسی](README.fa.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [ไทย](README.th.md) | [Українська](README.uk.md)

# mtproto-store

*Používejte Telegram jako neomezené objektové úložiště s rozdělením na části - přes nativní protokol MTProto, jako jediný samostatný binární soubor CLI.*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

Žádný Python, žádné bot API, žádné externí běhové prostředí. Jediný statický binární soubor Go, který se přihlásí k uživatelskému účtu Telegramu přes MTProto a ukládá libovolné soubory jako nahrávání rozdělená na části v soukromém kanálu.

## Co to dělá

- Přihlásí se k **uživatelskému účtu** Telegramu (telefonní číslo -> přihlašovací kód -> volitelné heslo 2FA), přičemž emuluje oficiálního klienta Telegram Desktop, což udržuje relace stabilní a zabraňuje konfliktům odhlášení s jinými klienty.
- Ukládá libovolné soubory jako **nahrávání rozdělená na části** v soukromém kanálu a obchází tak limity velikosti pro boty (až 2 GB na soubor nebo 4 GB s Telegram Premium).
- Vytváří nebo znovu používá vlastní soukromý **kanál úložiště**, označený konfigurovatelnou příponou, takže pracuje vždy jen s vlastními kanály.
- Rozděluje soubory **libovolné velikosti** na více dokumentů propojených manifestem, takže strop na jeden soubor nikdy neomezuje jediný objekt; části se při stahování znovu složí a ověří na integritu.
- Ověřuje integritu pomocí uloženého **sha256** (kontroluje se automaticky při stahování; příkaz `verify` znovu ověří uložený objekt bez jeho stažení).
- Volitelné **šifrování na straně klienta** pomocí [age](https://age-encryption.org) (dobrovolné, ve výchozím stavu vypnuté), což zachovává obsah soukromý před serverem.
- Streamuje stahování zpět, vypisuje uložené položky, odolává omezování FLOOD_WAIT a tiskne strojově čitelný JSON na stdout (nenulový návratový kód při chybě) pro snadné skriptování.

Postaveno na [`gotd/td`](https://github.com/gotd/td) (čistý Go MTProto).

## Instalace

Stáhněte si předpřipravený binární soubor pro svou platformu z [posledního vydání](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest) - Linux (arm64, armv7, amd64, 386), macOS (amd64, arm64) a Windows (amd64, arm64), přičemž každé vydání dodává i `SHA256SUMS.txt`. Statické binární soubory pro Linux běží i na Androidu. Nebo sestavte ze zdrojového kódu (níže).

## Sestavení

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

Zásobník MTProto (`gotd/td` plus resolver s TLS kamufláží napodobující Telegram Desktop) tvoří většinu velikosti. CI publikuje **UPX komprimované** binární soubory vydání pro každý cíl; UPX se při startu sám rozbalí se zanedbatelnou režií. Pokud raději nechcete dodávat zabalené binární soubory, záložní možností je nekomprimované sestavení `-s -w`.

## Použití

Každý příkaz vytiskne jediný objekt JSON na stdout (`"ok": true | false`).

| Příkaz | Účel |
|---|---|
| `send-code --phone <number>` | Zahájit přihlášení; Telegram odešle přihlašovací kód |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | Dokončit přihlášení |
| `bot-login --token <token>` | Přihlásit jako bot (omezené) |
| `check-auth` (alias `status`) | Nahlásit stav ověření |
| `init-storage [--title <title>] [--channel-id <id>]` | Vytvořit nebo znovu použít soukromý kanál úložiště |
| `upload --dir <path> [flags]` | Nahraje soubory z adresáře po částech |
| `download --ref <id> --out <path> [flags]` | Stáhnout uložený objekt (znovu složený a s ověřenou integritou) |
| `verify --ref <id>` | Znovu ověřit sha256 uloženého objektu bez jeho stažení |
| `delete --ref <id>[,<id>...]` | Smazat jednu nebo více uložených položek (i části rozděleného objektu) |
| `list-remote` (alias `list-backups`) | Vypsat uložené položky |
| `meta --ref <id>` | Zobrazit uložená metadata jedné položky bez stažení |
| `usage` | Nahlásit, kolik objektů a bajtů je uloženo |
| `logout` | Zrušit místní relaci |

## Konfigurace (prostředí)

| Proměnná | Výchozí | Význam |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | Adresář stavu (relace, konfigurace cíle, logy) |
| `MTPROTO_STORE_TAG` | `MTPS` | Přípona, která označuje kanály úložiště tohoto nástroje |
| `MTPROTO_STORE_LABEL` | - | Volitelný název uložený jako `label` v metadatech každé nahrané položky (vrací ho `list-remote`) |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | Váš vlastní `api_id` z my.telegram.org |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | Váš vlastní `api_hash` |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | Maximum MiB na část; větší soubor se rozdělí na části plus manifest |
| `MTPROTO_STORE_THREADS` | `4` | Paralelní přenosová vlákna |
| `MTPROTO_STORE_PART_KB` | `512` | Velikost přenosové části, v KiB |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | Časový limit na operaci, v sekundách |
| `MTPROTO_STORE_AGE_PASSPHRASE` | - | Volitelné heslo [age](https://age-encryption.org) (symetricky: šifruje i dešifruje) |
| `MTPROTO_STORE_AGE_RECIPIENT` | - | Veřejný klíč(e) age X25519, pro který se šifruje (asymetricky) |
| `MTPROTO_STORE_AGE_IDENTITY` | - | Tajný klíč age X25519 nebo cesta k němu pro dešifrování |

**Poznámka k šifrování:** kanály Telegramu nejsou šifrovány end-to-end. Nastavte `MTPROTO_STORE_AGE_PASSPHRASE` (nebo příjemce), abyste ukládali šifrovaný text; obsah je pak soukromý před serverem, i když metadata popisku (název, velikosti) nikoli. Heslo/klíč uchovávejte v bezpečí: bez něj nelze zašifrované objekty obnovit.

**Poznámka k podmínkám služby:** vestavěné výchozí hodnoty emulují oficiálního klienta Telegram Desktop. Pro vlastní nasazení získejte a nastavte vlastní `api_id` / `api_hash` na <https://my.telegram.org> a prostudujte si podmínky služby Telegramu. Nesete odpovědnost za to, jak svůj účet používáte.

### Relace a stav

Adresář stavu obsahuje vše, co si nástroj uchovává mezi spuštěními, v `$MTPROTO_STORE_STATE`:

| Cesta | Obsah |
|---|---|
| `creds/telegram.session` | ověřená **relace** |
| `dests/telegram.json` | vyřešený odkaz na kanál úložiště |
| `staging/tg_auth.json` | krátkodobý stav přihlášení (mezi `send-code` a `sign-in`) |
| `logs/progress-*.json` | průběh pro každou operaci |

**Relace je citlivý přihlašovací údaj**: kdokoli, kdo ji dokáže přečíst, ovládá účet, bez výzvy k zadání hesla nebo 2FA. Nástroj vytvoří adresář s právy `0700` a zapíše relaci s právy `0600`, ale skutečnou ochranou je to, *kam* nasměrujete `MTPROTO_STORE_STATE`. Uchovávejte ji v soukromém úložišti. Konkrétně na Androidu preferujte úložiště **Credential-Encrypted** (např. pod `/data/misc_ce/<user>`), které se odemkne až po ověření uživatele, před úložištěm **Device-Encrypted** (např. `/data/adb`, čitelným před prvním odemčením).

## Poděkování

Jádro tohoto nástroje původně napsal **Ash ([@ash-iir](https://github.com/ash-iir))**, který navrhl klienta úložiště na zkompilovaném MTProto, na němž je postaven. Veškeré uznání za původní práci patří jejímu autorovi. Tento repozitář extrahuje, odstraňuje branding a zobecňuje tuto práci do samostatného, znovupoužitelného nástroje.

## Viz také

- [**build.prop**](https://github.com/VictorGabriel7Dev/build.prop) - procházitelný, automaticky aktualizovaný archiv skutečných dat `build.prop` z Pixelů.
- [**telegram-antispam-bot**](https://github.com/VictorGabriel7Dev/telegram-antispam-bot) - moderační bot proti spamu pro skupiny Telegramu.

## Kontakt

- https://victorgabriel.dev
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## Licence

**AGPL-3.0-or-later** - (C) Ash ([@ash-iir](https://github.com/ash-iir)) a přispěvatelé. Viz [LICENSE](LICENSE). Provozování upravené verze jako síťové služby vás zavazuje nabídnout její zdrojový kód.

---

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `mtproto-store`
