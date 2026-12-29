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

# Untuk agen AI

mtproto-store dibangun untuk digerakkan oleh skrip dan agen, bukan hanya manusia. Halaman ini adalah kontrak ringkas untuk pemanggil otomatis. Spesifikasi lengkap dan otoritatifnya ada di [CONTRACT.md](../../CONTRACT.md).

## Kontrak dalam satu paragraf

Setiap perintah mencetak tepat satu objek JSON ke stdout dan tidak ada yang lain. Objek itu selalu membawa boolean `ok`. Saat berhasil `ok` bernilai `true` dan bidang-bidang khusus perintah hadir. Saat gagal `ok` bernilai `false`, kode galat `code` yang stabil dan `message` untuk manusia disetel, serta proses keluar dengan kode bukan nol. Uraikan stdout sebagai JSON, bercabanglah berdasarkan `ok`, dan jangan pernah mengais teks manusia. Satu-satunya pengecualian adalah `download --stdout`: perintah ini menulis byte objek ke stdout, tidak mencetak JSON saat berhasil, dan mengirim objek galat ke stderr.

## Menggerakkannya dengan aman

- Baca [CONTRACT.md](../../CONTRACT.md) untuk mengetahui bidang dan kode galat yang tepat dari setiap perintah sebelum memanggilnya.
- Arahkan `MTPROTO_STORE_STATE` ke penyimpanan privat: ia menyimpan sesi, yang merupakan kredensial akun penuh.
- Perlakukan `send-code` lalu `sign-in` sebagai login dua langkah, status berumur pendek di antara keduanya berada di bawah direktori status.
- Untuk masukan besar, alat ini memecah objek menjadi beberapa bagian plus sebuah manifest, sehingga pemanggil bekerja dengan satu handle yang dikembalikan, bukan bagian-bagian individual.
- Atur `MTPROTO_STORE_AGE_PASSPHRASE` (atau penerima) untuk menyimpan ciphertext, dan simpan kuncinya, tanpanya data tidak dapat dipulihkan.
- Harapkan backoff FLOOD_WAIT saat Telegram membatasi laju, berikan operasi yang panjang batas waktu yang longgar (`MTPROTO_STORE_TIMEOUT_SEC`).
- `verify` yang selesai mengembalikan `ok: true` meskipun objeknya rusak. Periksa juga `verified`.

## Berkontribusi sebagai agen

Perubahan yang ditulis oleh agen disambut dan dinilai dengan standar tinjauan yang sama seperti perubahan manusia. Ikuti [CONTRIBUTING.md](../../CONTRIBUTING.md): jaga cakupannya sempit, jaga kontrak JSON tetap stabil, jalankan `gofmt`, `go vet ./...`, `go test ./...` dan `python3 scripts/check-sync.py`, serta tulis pull request dalam bahasa Inggris.
