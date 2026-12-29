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

# Security Policy

## Supported versions

Only the latest released version of mtproto-store is supported. Please reproduce on the latest release before reporting.

## Reporting a vulnerability

Report privately through any of the contacts below. Please do not open a public issue for a security problem. Include the binary version, your platform and steps to reproduce.

## Handling notes

- The local session file is a sensitive credential: anyone who can read it controls the account, with no password or 2FA prompt. Treat a leaked session as a full account compromise and run `logout` to end it. If the answer is not `"revoked": true`, Telegram did not confirm it: end the session from the device list of a Telegram app.
- Telegram channels are not end-to-end encrypted. The optional age encryption protects the payload from the server, but caption metadata (name, sizes, label, operation id and upload time) is not encrypted. age is authenticated, so tampering with stored ciphertext fails decryption rather than yielding bad plaintext. No plaintext digest is stored in the caption.
- Integrity of an **unencrypted** object rests on the `sha256` recorded in its caption, which anyone who can post to the channel could also write. This is sound for the intended model (a private channel only you control). If a channel is shared with others, use age encryption with a passphrase and set `MTPROTO_STORE_REQUIRE_ENCRYPTION=1`, so an unencrypted object posted by someone else is refused, and treat object names and sizes as visible to every channel member.
- A passphrase or identity passed via `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY` is readable in the process environment (`/proc/<pid>/environ`) to anyone who can inspect the process. Prefer `MTPROTO_STORE_AGE_PASSPHRASE_FILE`, or an identity file, on a shared host. Command arguments (`--code`, `--password`, `--token`) are just as readable while the command runs.

## Contacts

- https://victorgabriel.dev
- **Project:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
