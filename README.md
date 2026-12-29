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

*Use Telegram as unlimited, chunked object storage over the native MTProto protocol, as a single self-contained CLI binary.*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** English | [Português](README.pt.md) | [Español](README.es.md) | [Italiano](README.it.md) | [Deutsch](README.de.md) | [Français](README.fr.md) | [Русский](README.ru.md) | [Bahasa Indonesia](README.id.md) | [Türkçe](README.tr.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Svenska](README.sv.md) | [Čeština](README.cs.md) | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [فارسی](README.fa.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [ไทย](README.th.md) | [Українська](README.uk.md)

No Python, no bot API, no external runtime. A single static Go binary that logs into a Telegram user account over MTProto and stores arbitrary files as chunked uploads in a private channel.

## What it does

- Logs into a Telegram **user account** (phone number -> login code -> optional 2FA password), emulating the official Telegram Desktop client, which keeps sessions stable and avoids logout conflicts with other clients.
- Stores arbitrary files as **chunked uploads** in a private channel, bypassing bot size limits. Each stored document holds up to 1999 MiB, and larger files are split automatically.
- Creates or reuses its own private **storage channel**, tagged with a configurable suffix, and picks only channels your account created (or the one you pin with `--channel-id`).
- Splits files **of any size** across multiple documents tied by a manifest, so the per-file ceiling never limits a single object, and parts are reassembled and integrity-checked on download.
- Verifies integrity with a stored **sha256**, checked automatically on download, and a `verify` command re-checks a stored object without writing it to disk.
- Optional **client-side encryption** with [age](https://age-encryption.org) (opt-in, off by default), keeping payloads private from the server.
- **Streams** an object straight in from stdin (`upload --stdin`) or out to stdout (`download --stdout`), so a producer or consumer can pipe arbitrarily large data through `tar` without staging the whole object on disk (an upload keeps one part at a time in the state directory).
- Lists stored items, resists FLOOD_WAIT throttling, and prints machine-readable JSON on stdout (non-zero exit on error) for easy scripting.

Built on [`gotd/td`](https://github.com/gotd/td) (pure-Go MTProto).

## Install

Download a prebuilt binary for your platform from the [latest release](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest), for Linux (arm64, armv7, amd64, 386), macOS (amd64, arm64) and Windows (amd64, arm64), each release also shipping `SHA256SUMS.txt`. The static Linux binaries also run on Android. Or build from source (below).

## Build

Needs Go 1.26 or later.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

`-ldflags="-s -w" -trimpath` strips the debug symbols and DWARF tables (about 23 MB down to 16 MB). It cross-compiles statically for any target (no CGO), and the same static Linux binaries run on Android (arm64-v8a, armeabi-v7a, x86_64, x86):

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### Binary size

| Build | Size (one arch) |
|---|---|
| default (`go build`) | ~23 MB |
| `-s -w -trimpath` | ~16 MB |
| the above, then `upx --best --lzma` | ~5-6 MB |

The MTProto stack (`gotd/td` plus a TLS-camouflage resolver that mimics Telegram Desktop) is the bulk of the size. CI compresses the Linux release binaries with **UPX**, which self-extracts at startup with negligible overhead. The macOS and Windows binaries are published uncompressed. If you prefer not to ship packed binaries, the uncompressed `-s -w` build is the fallback.

## Usage

Every command prints a single JSON object to stdout (`"ok": true | false`), except `download --stdout`, which writes the object itself.

| Command | Purpose |
|---|---|
| `send-code --phone <number>` | Begin login, Telegram sends the login code |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | Complete login |
| `bot-login --token <token>` | Log in as a bot (limited) |
| `check-auth` (alias `status`) | Report authentication state |
| `init-storage [--title <title>] [--channel-id <id>]` | Create or reuse the private storage channel |
| `upload --dir <path> [flags]` | Upload the files in a directory as chunks |
| `upload --stdin --name <name>` | Upload a stream read from stdin as a single object |
| `download --ref <id> --out <path> [flags]` | Download a stored object (reassembled and integrity-verified) |
| `download --ref <id> --stdout` | Write a stored object to stdout (payload to stdout, errors to stderr) |
| `verify --ref <id>` | Re-check a stored object's sha256 without writing it to disk (the data is still transferred) |
| `delete --ref <id>[,<id>...]` | Delete one or more stored items (a split object's parts too) |
| `list-remote` (alias `list-backups`) | List stored items |
| `meta --ref <id>` | Show one item's stored metadata without downloading |
| `usage` | Report how many objects and bytes are stored |
| `version` (aliases `--version`, `-v`) | Print the build version and commit |
| `logout` | End the session on Telegram and delete it locally |

## Configuration (environment)

| Variable | Default | Meaning |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | State directory (session, destination config, logs) |
| `MTPROTO_STORE_TAG` | `MTPS` | Suffix that marks this tool's storage channels |
| `MTPROTO_STORE_LABEL` | (none) | Optional name saved as `label` in the metadata of each uploaded item (returned by `list-remote`) |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | Your own `api_id` from my.telegram.org |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | Your own `api_hash` |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | Max MiB per part, a larger file is split into parts plus a manifest |
| `MTPROTO_STORE_THREADS` | `4` | Parallel transfer threads |
| `MTPROTO_STORE_PART_KB` | `512` | Transfer part size, in KiB |
| `MTPROTO_STORE_AGE_PASSPHRASE` | (none) | Opt-in [age](https://age-encryption.org) passphrase (symmetric: encrypts and decrypts) |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | (none) | Read the age passphrase from a file instead of the environment (keeps it out of `/proc/<pid>/environ`) |
| `MTPROTO_STORE_AGE_RECIPIENT` | (none) | age X25519 public key(s) to encrypt to (asymmetric) |
| `MTPROTO_STORE_AGE_IDENTITY` | (none) | age X25519 secret key, or a path to one, to decrypt |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | (none) | Set to `1` to refuse to store or restore anything unencrypted |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | Timeout of a transfer or listing, in seconds |

**Encryption note:** Telegram channels are not end-to-end encrypted. Set `MTPROTO_STORE_AGE_PASSPHRASE` (or `MTPROTO_STORE_AGE_PASSPHRASE_FILE`, or a recipient) to store ciphertext, so the payload is then private from the server, though the caption metadata (name, sizes, label, operation id and upload time) is not. age is an authenticated format, so a wrong key or any tampering fails decryption rather than yielding bad bytes, and no separate plaintext digest is stored. Keep the passphrase or key safe: without it, encrypted objects cannot be recovered.

**Terms of Service note:** the built-in defaults emulate the official Telegram Desktop client. For your own deployments, obtain and set your own `api_id` / `api_hash` at <https://my.telegram.org> and review Telegram's Terms of Service. You are responsible for how you use your account.

### Sessions and state

The state directory holds everything the tool keeps between runs, under `$MTPROTO_STORE_STATE`:

| Path | Contents |
|---|---|
| `creds/telegram.session` | the authenticated **session** |
| `dests/telegram.json` | the storage channel reference, plus the account's id, name and phone number |
| `staging/tg_auth.json` | short-lived login state (between `send-code` and `sign-in`) |
| `staging/*.mtps` | temporary upload files, removed when the upload ends |
| `logs/progress-*.json` | per-operation progress |

The **session is a sensitive credential**: anyone who can read it controls the account, with no password or 2FA prompt. The tool creates the directory `0700` (one that already exists keeps its permissions) and writes the session `0600`, but the real protection is *where* you point `MTPROTO_STORE_STATE`. Keep it on private storage. On Android specifically, prefer **Credential-Encrypted** storage (e.g. under `/data/misc_ce/<user>`), which is unlocked only after the user authenticates, over **Device-Encrypted** storage (e.g. `/data/adb`, readable before first unlock).

## Credits

The core of this tool was originally authored by **Ash ([@ash-iir](https://github.com/ash-iir))**, who designed the compiled-MTProto storage client it is built on. Full credit for the original work goes to its author. This repository extracts, de-brands and generalizes that work into a standalone, reusable tool.

## AI agents

This project welcomes AI and agent contributors. The tool is headless and scriptable: every command answers in JSON (`"ok": true | false`), specified in [CONTRACT.md](CONTRACT.md) and explained for automation in [docs/AI-AGENTS.md](docs/AI-AGENTS.md). Agent-authored changes are held to the same review bar as human ones, see [CONTRIBUTING.md](CONTRIBUTING.md).

## Documentation

Full documentation lives in the [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki), one page per language. The machine-readable command contract is in [CONTRACT.md](CONTRACT.md), the version history in [CHANGELOG.md](CHANGELOG.md), and reporting guidance in [SECURITY.md](SECURITY.md). Every wiki page except the command contract is translated, pick your language at the top of the page.

## See also

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop): a browsable, auto-updated archive of real Pixel `build.prop` data.

## Contacts

- https://victorgabriel.dev
- **Project:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## License

**AGPL-3.0-or-later**, (C) Ash ([@ash-iir](https://github.com/ash-iir)) and contributors. See [LICENSE](LICENSE). Running a modified version as a network service obliges you to offer its source.

## Trademarks

Telegram is a trademark of Telegram FZ-LLC. MTProto is a protocol developed by Telegram. This project is independent and is not affiliated with, endorsed by, or sponsored by Telegram. All other names and trademarks are the property of their respective owners.

## Tags

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
