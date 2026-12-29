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

# For AI agents

mtproto-store is built to be driven by scripts and agents, not only humans. This page is the quick contract for an automated caller. The full, authoritative specification is [CONTRACT.md](../CONTRACT.md).

## The contract in one paragraph

Every command prints exactly one JSON object to stdout and nothing else. The object always carries a boolean `ok`. On success `ok` is `true` and the command-specific fields are present. On failure `ok` is `false`, a stable error `code` and a human `message` are set, and the process exits non-zero. Parse stdout as JSON, branch on `ok`, and never scrape human text. The one exception is `download --stdout`: it writes the object's bytes to stdout, prints no JSON on success, and sends the error object to stderr.

## Driving it safely

- Read [CONTRACT.md](../CONTRACT.md) for the exact fields and error codes of each command before calling it.
- Point `MTPROTO_STORE_STATE` at private storage: it holds the session, which is a full-account credential.
- Treat `send-code` then `sign-in` as a two-step login, the short-lived state lives under the state directory between them.
- For large inputs the tool splits an object into parts plus a manifest, so a caller works with the single returned handle, not the individual parts.
- Set `MTPROTO_STORE_AGE_PASSPHRASE` (or a recipient) to store ciphertext, and keep the key, without it the data cannot be recovered.
- Expect FLOOD_WAIT backoff on Telegram throttling, give long operations a generous timeout (`MTPROTO_STORE_TIMEOUT_SEC`).
- A finished `verify` returns `ok: true` even when the object is damaged. Check `verified` too.

## Contributing as an agent

Agent-authored changes are welcome and held to the same review bar as human ones. Follow [CONTRIBUTING.md](../CONTRIBUTING.md): keep the scope narrow, keep the JSON contract stable, run `gofmt`, `go vet ./...`, `go test ./...` and `python3 scripts/check-sync.py`, and write the pull request in English.
