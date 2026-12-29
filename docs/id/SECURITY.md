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

# Kebijakan Keamanan

## Versi yang didukung

Hanya versi rilis terbaru dari mtproto-store yang didukung. Mohon reproduksi pada rilis terbaru sebelum melaporkan.

## Melaporkan kerentanan

Laporkan secara pribadi melalui salah satu kontak di bawah. Mohon jangan membuka issue publik untuk masalah keamanan. Sertakan versi biner, platform Anda dan langkah-langkah untuk mereproduksi.

## Catatan penanganan

- Berkas sesi lokal adalah kredensial sensitif: siapa pun yang dapat membacanya mengendalikan akun itu, tanpa permintaan kata sandi atau 2FA. Perlakukan sesi yang bocor sebagai kompromi akun penuh dan jalankan `logout` untuk mengakhirinya. Jika jawabannya bukan `"revoked": true`, Telegram tidak mengonfirmasinya: akhiri sesi dari daftar perangkat di aplikasi Telegram.
- Kanal Telegram tidak terenkripsi ujung-ke-ujung. Enkripsi age opsional melindungi muatan dari server, tetapi metadata keterangan (nama, ukuran, label, ID operasi, dan waktu unggah) tidak dienkripsi. age terautentikasi, sehingga mengubah ciphertext yang tersimpan membuat dekripsi gagal alih-alih menghasilkan teks yang salah. Tidak ada hash teks asli yang disimpan di keterangan.
- Integritas objek yang **tidak dienkripsi** bergantung pada `sha256` yang tercatat di keterangannya, yang juga dapat ditulis oleh siapa pun yang bisa memposting ke kanal. Ini memadai untuk model yang dimaksud (kanal privat yang hanya Anda kendalikan). Jika kanal dibagikan, gunakan enkripsi age dengan frasa sandi dan atur `MTPROTO_STORE_REQUIRE_ENCRYPTION=1`, sehingga objek tak terenkripsi yang diposting orang lain ditolak, dan anggap nama serta ukuran objek terlihat oleh semua anggota kanal.
- Frasa sandi atau identitas yang diberikan melalui `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY` dapat dibaca di lingkungan proses (`/proc/<pid>/environ`) oleh siapa pun yang dapat memeriksanya. Pada mesin bersama, gunakan `MTPROTO_STORE_AGE_PASSPHRASE_FILE` atau berkas identitas. Argumen perintah (`--code`, `--password`, `--token`) sama mudahnya dibaca selama perintah berjalan.

## Kontak

- https://victorgabriel.dev
- **Proyek:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
