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

*Usa Telegram come archiviazione di oggetti illimitata e a chunk sul protocollo nativo MTProto, sotto forma di un singolo binario CLI autonomo.*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** [English](README.md) | [Português](README.pt.md) | [Español](README.es.md) | Italiano | [Deutsch](README.de.md) | [Français](README.fr.md) | [Русский](README.ru.md) | [Bahasa Indonesia](README.id.md) | [Türkçe](README.tr.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Svenska](README.sv.md) | [Čeština](README.cs.md) | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [فارسی](README.fa.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [ไทย](README.th.md) | [Українська](README.uk.md)

Niente Python, niente bot API, niente runtime esterno. Un singolo binario Go statico che accede a un account utente Telegram su MTProto e archivia file arbitrari come caricamenti a chunk in un canale privato.

## Cosa fa

- Accede a un **account utente** Telegram (numero di telefono -> codice di accesso -> password 2FA opzionale), emulando il client ufficiale Telegram Desktop, il che mantiene le sessioni stabili ed evita conflitti di logout con altri client.
- Archivia file arbitrari come **caricamenti a chunk** in un canale privato, aggirando i limiti di dimensione dei bot. Ogni documento archiviato contiene fino a 1999 MiB, e i file più grandi vengono divisi automaticamente.
- Crea o riutilizza il proprio **canale di archiviazione** privato, contrassegnato con un suffisso configurabile, e sceglie solo canali creati dal tuo account (o quello che fissi con `--channel-id`).
- Divide file **di qualsiasi dimensione** su più documenti legati da un manifesto, in modo che il tetto per file non limiti mai un singolo oggetto, e le parti vengono riassemblate e verificate nell'integrità al download.
- Verifica l'integrità con uno **sha256** archiviato, controllato automaticamente al download, e un comando `verify` ricontrolla un oggetto archiviato senza scriverlo su disco.
- **Cifratura lato client** opzionale con [age](https://age-encryption.org) (opt-in, disattivata di default), mantenendo i payload privati rispetto al server.
- Trasmette in **streaming** un oggetto direttamente da stdin (`upload --stdin`) o verso stdout (`download --stdout`), così un produttore o un consumatore può convogliare dati arbitrariamente grandi attraverso `tar` senza salvare prima l'intero oggetto su disco (un caricamento tiene una parte alla volta nella directory di stato).
- Elenca gli elementi archiviati, resiste al throttling di FLOOD_WAIT e stampa JSON leggibile dalla macchina su stdout (uscita diversa da zero in caso di errore) per facilitare lo scripting.

Costruito su [`gotd/td`](https://github.com/gotd/td) (MTProto puro in Go).

## Installazione

Scarica un binario precompilato per la tua piattaforma dall'[ultima release](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest), per Linux (arm64, armv7, amd64, 386), macOS (amd64, arm64) e Windows (amd64, arm64), e ogni release include anche `SHA256SUMS.txt`. I binari Linux statici funzionano anche su Android. Oppure compila dal codice sorgente (sotto).

## Compilazione

Richiede Go 1.26 o successivo.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

`-ldflags="-s -w" -trimpath` rimuove i simboli di debug e le tabelle DWARF (da circa 23 MB a 16 MB). Compila in modo incrociato e statico per qualsiasi destinazione (senza CGO), e gli stessi binari Linux statici funzionano su Android (arm64-v8a, armeabi-v7a, x86_64, x86):

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### Dimensione del binario

| Build | Dimensione (una arch) |
|---|---|
| predefinito (`go build`) | ~23 MB |
| `-s -w -trimpath` | ~16 MB |
| quanto sopra, poi `upx --best --lzma` | ~5-6 MB |

Lo stack MTProto (`gotd/td` più un resolver di camuffamento TLS che imita Telegram Desktop) è la gran parte della dimensione. Il CI comprime i binari di release per Linux con **UPX**, che si auto-estrae all'avvio con un overhead trascurabile. I binari per macOS e Windows sono pubblicati non compressi. Se preferisci non distribuire binari impacchettati, il build `-s -w` non compresso è l'alternativa.

## Uso

Ogni comando stampa un singolo oggetto JSON su stdout (`"ok": true | false`), tranne `download --stdout`, che scrive l'oggetto stesso.

| Comando | Scopo |
|---|---|
| `send-code --phone <number>` | Avvia il login, Telegram invia il codice di accesso |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | Completa il login |
| `bot-login --token <token>` | Accedi come bot (limitato) |
| `check-auth` (alias `status`) | Riporta lo stato di autenticazione |
| `init-storage [--title <title>] [--channel-id <id>]` | Crea o riutilizza il canale di archiviazione privato |
| `upload --dir <path> [flags]` | Carica i file di una directory come chunk |
| `upload --stdin --name <name>` | Carica un flusso letto da stdin come un singolo oggetto |
| `download --ref <id> --out <path> [flags]` | Scarica un oggetto archiviato (riassemblato e verificato nell'integrità) |
| `download --ref <id> --stdout` | Scrive un oggetto archiviato su stdout (payload su stdout, errori su stderr) |
| `verify --ref <id>` | Ricontrolla lo sha256 di un oggetto archiviato senza scriverlo su disco (i dati vengono comunque trasferiti) |
| `delete --ref <id>[,<id>...]` | Elimina uno o più elementi archiviati (anche le parti di un oggetto diviso) |
| `list-remote` (alias `list-backups`) | Elenca gli elementi archiviati |
| `meta --ref <id>` | Mostra i metadati archiviati di un elemento senza scaricarlo |
| `usage` | Riporta quanti oggetti e byte sono archiviati |
| `version` (aliases `--version`, `-v`) | Stampa la versione e il commit della build |
| `logout` | Termina la sessione su Telegram e la elimina localmente |

## Configurazione (ambiente)

| Variabile | Predefinito | Significato |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | Directory di stato (sessione, config di destinazione, log) |
| `MTPROTO_STORE_TAG` | `MTPS` | Suffisso che contrassegna i canali di archiviazione di questo strumento |
| `MTPROTO_STORE_LABEL` | (nessuno) | Nome opzionale salvato come `label` nei metadati di ogni elemento caricato (restituito da `list-remote`) |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | Il tuo `api_id` da my.telegram.org |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | Il tuo `api_hash` |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | MiB massimi per parte, un file più grande viene diviso in parti più un manifesto |
| `MTPROTO_STORE_THREADS` | `4` | Thread di trasferimento paralleli |
| `MTPROTO_STORE_PART_KB` | `512` | Dimensione della parte di trasferimento, in KiB |
| `MTPROTO_STORE_AGE_PASSPHRASE` | (nessuno) | Password [age](https://age-encryption.org) opzionale (simmetrica: cifra e decifra) |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | (nessuno) | Legge la password age da un file invece che dall'ambiente (la tiene fuori da `/proc/<pid>/environ`) |
| `MTPROTO_STORE_AGE_RECIPIENT` | (nessuno) | Chiave(i) pubblica(e) X25519 di age verso cui cifrare (asimmetrica) |
| `MTPROTO_STORE_AGE_IDENTITY` | (nessuno) | Chiave segreta X25519 di age, o un percorso a essa, per decifrare |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | (nessuno) | Impostalo a `1` per rifiutare di archiviare o ripristinare qualsiasi cosa non cifrata |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | Timeout di un trasferimento o di un elenco, in secondi |

**Nota sulla cifratura:** i canali Telegram non sono cifrati end-to-end. Imposta `MTPROTO_STORE_AGE_PASSPHRASE` (o `MTPROTO_STORE_AGE_PASSPHRASE_FILE`, o un destinatario) per archiviare testo cifrato, così il payload resta privato rispetto al server, anche se i metadati della didascalia (nome, dimensioni, etichetta, id dell'operazione e ora di caricamento) non lo sono. age è un formato autenticato, quindi una chiave errata o qualsiasi manomissione fa fallire la decifratura invece di produrre byte errati, e non viene archiviato alcun hash separato del testo in chiaro. Conserva la password o la chiave al sicuro, senza di essa gli oggetti cifrati non possono essere recuperati.

**Nota sui Termini di Servizio:** i valori predefiniti integrati emulano il client ufficiale Telegram Desktop. Per i tuoi deployment, ottieni e imposta il tuo `api_id` / `api_hash` su <https://my.telegram.org> e rivedi i Termini di Servizio di Telegram. Sei responsabile di come usi il tuo account.

### Sessioni e stato

La directory di stato contiene tutto ciò che lo strumento mantiene tra le esecuzioni, sotto `$MTPROTO_STORE_STATE`:

| Percorso | Contenuto |
|---|---|
| `creds/telegram.session` | la **sessione** autenticata |
| `dests/telegram.json` | il riferimento del canale di archiviazione, più l'id, il nome e il numero di telefono dell'account |
| `staging/tg_auth.json` | stato di login di breve durata (tra `send-code` e `sign-in`) |
| `staging/*.mtps` | file temporanei di caricamento, rimossi al termine del caricamento |
| `logs/progress-*.json` | avanzamento per operazione |

La **sessione è una credenziale sensibile**: chiunque possa leggerla controlla l'account, senza richiesta di password o 2FA. Lo strumento crea la directory come `0700` (se esiste già, mantiene i suoi permessi) e scrive la sessione come `0600`, ma la protezione reale è *dove* punti `MTPROTO_STORE_STATE`. Tienila su archiviazione privata. Su Android in particolare, preferisci l'archiviazione **Credential-Encrypted** (ad esempio sotto `/data/misc_ce/<user>`), che viene sbloccata solo dopo che l'utente si autentica, rispetto all'archiviazione **Device-Encrypted** (ad esempio `/data/adb`, leggibile prima del primo sblocco).

## Crediti

Il nucleo di questo strumento è stato originariamente scritto da **Ash ([@ash-iir](https://github.com/ash-iir))**, che ha progettato il client di archiviazione MTProto compilato su cui è costruito. Tutto il credito per il lavoro originale va al suo autore. Questo repository estrae, rimuove il marchio e generalizza quel lavoro in uno strumento autonomo e riutilizzabile.

## Agenti IA

Questo progetto accoglie contributori IA e agenti. Lo strumento è headless e automatizzabile: ogni comando risponde in JSON (`"ok": true | false`), specificato in [CONTRACT.md](CONTRACT.md) e spiegato per l'automazione in [docs/AI-AGENTS.md](docs/AI-AGENTS.md). Le modifiche scritte da agenti sono sottoposte allo stesso livello di revisione di quelle umane, vedi [CONTRIBUTING.md](CONTRIBUTING.md).

## Documentazione

La documentazione completa si trova nella [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki), una pagina per lingua. Il contratto dei comandi leggibile dalla macchina è in [CONTRACT.md](CONTRACT.md), la cronologia delle versioni in [CHANGELOG.md](CHANGELOG.md), e la guida alle segnalazioni in [SECURITY.md](SECURITY.md). Tutte le pagine della wiki, tranne il contratto dei comandi, sono tradotte, scegli la tua lingua in cima alla pagina.

## Vedi anche

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop): un archivio navigabile e aggiornato automaticamente di dati reali `build.prop` di Pixel.

## Contatti

- https://victorgabriel.dev
- **Progetto:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## Licenza

**AGPL-3.0-or-later**, (C) Ash ([@ash-iir](https://github.com/ash-iir)) e collaboratori. Vedi [LICENSE](LICENSE). Eseguire una versione modificata come servizio di rete ti obbliga a offrirne il codice sorgente.

## Marchi registrati

Telegram è un marchio registrato di Telegram FZ-LLC. MTProto è un protocollo sviluppato da Telegram. Questo progetto è indipendente e non è affiliato, approvato né sponsorizzato da Telegram. Tutti gli altri nomi e marchi registrati sono proprietà dei rispettivi titolari.

## Etichette

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
