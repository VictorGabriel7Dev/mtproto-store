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

# Berkontribusi ke mtproto-store

Terima kasih telah membantu meningkatkan mtproto-store. Kontributor manusia maupun AI atau agen sama-sama disambut dan dipegang pada standar peninjauan yang sama (lihat [AI agents](AI-AGENTS.md)).

## Aturan dasar

- Buka sebuah issue (atau hubungi salah satu kontak di bawah) sebelum perubahan besar, agar arahnya disepakati lebih dulu.
- Jaga cakupan tetap sempit: satu perbaikan atau fitur per pull request.
- Ikuti konvensi proyek: Go yang idiomatis (`gofmt`, `go vet` bersih), kontrak JSON headless di [CONTRACT.md](../../CONTRACT.md), komentar kode yang singkat, dan banner proyek pada setiap berkas sumber (kecuali pengujian).
- Build selalu rilis, tidak pernah debug.
- Terjemahan harus mempertahankan diakritik (tanpa pelipatan ke ASCII), dan `CHANGELOG.md` tetap hanya dalam bahasa Inggris.

## Mengirim perubahan

1. Fork dan buat cabang dari cabang default (`main`).
2. Lakukan perubahan, lalu jalankan pemeriksaan yang tersedia: `gofmt`, `go vet ./...`, `go test ./...` dan `python3 scripts/check-sync.py`.
3. Jelaskan apa dan mengapa di pull request. Jaga pesan commit tetap dalam bahasa Inggris.

## Melaporkan masalah

- Bug: buka sebuah issue dengan platform Anda, versi biner dan langkah-langkah untuk mereproduksi.
- Masalah keamanan: JANGAN membuka issue publik, lihat [SECURITY.md](SECURITY.md).

## Kontak

- https://victorgabriel.dev
- **Proyek:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
