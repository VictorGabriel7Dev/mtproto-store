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

# Contributing to mtproto-store

Thanks for helping improve mtproto-store. Humans and AI or agent contributors are equally welcome and held to the same review bar (see [AI agents](docs/AI-AGENTS.md)).

## Ground rules

- Open an issue (or reach a contact below) before a large change, so the direction is agreed first.
- Keep the scope narrow: one fix or feature per pull request.
- Match the house conventions: idiomatic Go (`gofmt`, `go vet` clean), the headless JSON contract in [CONTRACT.md](CONTRACT.md), short code comments, and the project banner on every source file (tests excepted).
- Builds are always release, never debug.
- Translations must preserve diacritics (no ASCII folding), and `CHANGELOG.md` stays English-only.

## Submitting a change

1. Fork and branch from the default branch (`main`).
2. Make the change, then run the available checks: `gofmt`, `go vet ./...`, `go test ./...` and `python3 scripts/check-sync.py`.
3. Describe what and why in the pull request. Keep commit messages in English.

## Reporting a problem

- Bugs: open an issue with your platform, the binary version and steps to reproduce.
- Security issues: do NOT open a public issue, see [SECURITY.md](SECURITY.md).

## Contacts

- https://victorgabriel.dev
- **Project:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
