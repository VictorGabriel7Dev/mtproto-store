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

*Gunakan Telegram sebagai penyimpanan objek tanpa batas berbasis potongan, melalui protokol MTProto native, sebagai satu biner CLI mandiri.*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** [English](README.md) | [Português](README.pt.md) | [Español](README.es.md) | [Italiano](README.it.md) | [Deutsch](README.de.md) | [Français](README.fr.md) | [Русский](README.ru.md) | Bahasa Indonesia | [Türkçe](README.tr.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Svenska](README.sv.md) | [Čeština](README.cs.md) | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [فارسی](README.fa.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [ไทย](README.th.md) | [Українська](README.uk.md)

Tanpa Python, tanpa API bot, tanpa runtime eksternal. Satu biner Go statis yang masuk ke akun pengguna Telegram melalui MTProto dan menyimpan berkas sembarang sebagai unggahan berpotongan di kanal privat.

## Apa fungsinya

- Masuk ke **akun pengguna** Telegram (nomor telepon -> kode login -> kata sandi 2FA opsional), meniru klien resmi Telegram Desktop, yang menjaga sesi tetap stabil dan menghindari konflik logout dengan klien lain.
- Menyimpan berkas sembarang sebagai **unggahan berpotongan** di kanal privat, melewati batas ukuran bot. Setiap dokumen tersimpan memuat hingga 1999 MiB, dan berkas yang lebih besar dipecah secara otomatis.
- Membuat atau menggunakan kembali **kanal penyimpanan** privatnya sendiri, ditandai dengan sufiks yang dapat dikonfigurasi, dan hanya memilih kanal yang dibuat oleh akun Anda (atau kanal yang Anda tetapkan dengan `--channel-id`).
- Memecah berkas **berukuran berapa pun** ke beberapa dokumen yang diikat oleh sebuah manifest, sehingga batas per berkas tidak pernah membatasi satu objek, dan bagian-bagiannya disusun ulang serta diperiksa integritasnya saat diunduh.
- Memverifikasi integritas dengan **sha256** tersimpan, yang diperiksa otomatis saat diunduh, dan perintah `verify` memeriksa ulang objek tersimpan tanpa menulisnya ke disk.
- **Enkripsi sisi klien** opsional dengan [age](https://age-encryption.org) (ikut serta, nonaktif secara bawaan), menjaga payload tetap privat dari server.
- Mengalirkan (**streaming**) objek langsung dari stdin (`upload --stdin`) atau ke stdout (`download --stdout`), sehingga produsen atau konsumen dapat menyalurkan data sebesar apa pun melalui `tar` tanpa menyimpan seluruh objek dahulu di disk (unggahan menyimpan satu bagian setiap kali di direktori status).
- Menampilkan daftar item tersimpan, menahan pembatasan FLOOD_WAIT, dan mencetak JSON yang dapat dibaca mesin ke stdout (kode keluar bukan nol saat terjadi galat) untuk memudahkan skrip.

Dibangun di atas [`gotd/td`](https://github.com/gotd/td) (MTProto murni Go).

## Instalasi

Unduh biner prabangun untuk platform Anda dari [rilis terbaru](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest), untuk Linux (arm64, armv7, amd64, 386), macOS (amd64, arm64) dan Windows (amd64, arm64), setiap rilis juga menyertakan `SHA256SUMS.txt`. Biner Linux statis juga berjalan di Android. Atau bangun dari sumber (di bawah).

## Membangun

Memerlukan Go 1.26 atau yang lebih baru.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

`-ldflags="-s -w" -trimpath` menghapus simbol debug dan tabel DWARF (sekitar 23 MB -> 16 MB). Ini melakukan kompilasi silang secara statis untuk target apa pun (tanpa CGO), dan biner Linux statis yang sama berjalan di Android (arm64-v8a, armeabi-v7a, x86_64, x86):

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### Ukuran biner

| Build | Ukuran (satu arsitektur) |
|---|---|
| bawaan (`go build`) | ~23 MB |
| `-s -w -trimpath` | ~16 MB |
| di atas, lalu `upx --best --lzma` | ~5-6 MB |

Stack MTProto (`gotd/td` ditambah resolver kamuflase TLS yang meniru Telegram Desktop) adalah bagian terbesar dari ukurannya. CI mengompresi biner rilis Linux dengan **UPX**, yang mengekstrak dirinya sendiri saat startup dengan overhead yang dapat diabaikan. Biner macOS dan Windows diterbitkan tanpa kompresi. Jika Anda lebih suka tidak mendistribusikan biner yang dikemas, build `-s -w` tanpa kompresi adalah cadangannya.

## Penggunaan

Setiap perintah mencetak satu objek JSON ke stdout (`"ok": true | false`), kecuali `download --stdout`, yang menulis objek itu sendiri.

| Perintah | Tujuan |
|---|---|
| `send-code --phone <number>` | Mulai login, Telegram mengirim kode login |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | Selesaikan login |
| `bot-login --token <token>` | Masuk sebagai bot (terbatas) |
| `check-auth` (alias `status`) | Laporkan status autentikasi |
| `init-storage [--title <title>] [--channel-id <id>]` | Buat atau gunakan kembali kanal penyimpanan privat |
| `upload --dir <path> [flags]` | Mengunggah berkas dalam direktori sebagai potongan |
| `upload --stdin --name <name>` | Mengunggah aliran yang dibaca dari stdin sebagai satu objek |
| `download --ref <id> --out <path> [flags]` | Unduh objek tersimpan (disusun ulang dan terverifikasi integritasnya) |
| `download --ref <id> --stdout` | Menulis objek tersimpan ke stdout (muatan ke stdout, galat ke stderr) |
| `verify --ref <id>` | Periksa ulang sha256 objek tersimpan tanpa menulisnya ke disk (datanya tetap ditransfer) |
| `delete --ref <id>[,<id>...]` | Hapus satu atau beberapa item tersimpan (termasuk bagian-bagian objek yang terbagi) |
| `list-remote` (alias `list-backups`) | Tampilkan daftar item tersimpan |
| `meta --ref <id>` | Tampilkan metadata tersimpan satu item tanpa mengunduh |
| `usage` | Laporkan berapa banyak objek dan byte yang tersimpan |
| `version` (aliases `--version`, `-v`) | Mencetak versi dan commit build |
| `logout` | Akhiri sesi di Telegram dan hapus secara lokal |

## Konfigurasi (lingkungan)

| Variabel | Bawaan | Arti |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | Direktori status (sesi, konfigurasi tujuan, log) |
| `MTPROTO_STORE_TAG` | `MTPS` | Sufiks yang menandai kanal penyimpanan alat ini |
| `MTPROTO_STORE_LABEL` | (tidak ada) | Nama opsional yang disimpan sebagai `label` di metadata setiap item yang diunggah (dikembalikan oleh `list-remote`) |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | `api_id` Anda sendiri dari my.telegram.org |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | `api_hash` Anda sendiri |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | MiB maksimum per bagian, berkas yang lebih besar dipecah menjadi beberapa bagian plus sebuah manifest |
| `MTPROTO_STORE_THREADS` | `4` | Thread transfer paralel |
| `MTPROTO_STORE_PART_KB` | `512` | Ukuran bagian transfer, dalam KiB |
| `MTPROTO_STORE_AGE_PASSPHRASE` | (tidak ada) | Frasa sandi [age](https://age-encryption.org) opsional (simetris: mengenkripsi dan mendekripsi) |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | (tidak ada) | Membaca frasa sandi age dari berkas alih-alih lingkungan (menjaganya tetap di luar `/proc/<pid>/environ`) |
| `MTPROTO_STORE_AGE_RECIPIENT` | (tidak ada) | Kunci publik age X25519 untuk mengenkripsi (asimetris) |
| `MTPROTO_STORE_AGE_IDENTITY` | (tidak ada) | Kunci rahasia age X25519, atau jalur ke salah satunya, untuk mendekripsi |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | (tidak ada) | Atur ke `1` untuk menolak menyimpan atau memulihkan apa pun yang tidak terenkripsi |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | Batas waktu transfer atau penampilan daftar, dalam detik |

**Catatan enkripsi:** Kanal Telegram tidak dienkripsi ujung-ke-ujung. Atur `MTPROTO_STORE_AGE_PASSPHRASE` (atau `MTPROTO_STORE_AGE_PASSPHRASE_FILE`, atau penerima) untuk menyimpan ciphertext, payload kemudian privat dari server, meskipun metadata keterangan (nama, ukuran, label, ID operasi, dan waktu unggah) tidak. age adalah format terautentikasi, sehingga kunci yang salah atau perubahan apa pun membuat dekripsi gagal alih-alih menghasilkan byte yang rusak, dan tidak ada hash teks asli terpisah yang disimpan. Jaga frasa sandi atau kunci tetap aman: tanpanya, objek terenkripsi tidak dapat dipulihkan.

**Catatan Ketentuan Layanan:** nilai bawaan yang tertanam meniru klien resmi Telegram Desktop. Untuk penerapan Anda sendiri, dapatkan dan atur `api_id` / `api_hash` Anda sendiri di <https://my.telegram.org> dan tinjau Ketentuan Layanan Telegram. Anda bertanggung jawab atas cara Anda menggunakan akun Anda.

### Sesi dan status

Direktori status menyimpan semua yang disimpan alat ini di antara proses, di bawah `$MTPROTO_STORE_STATE`:

| Jalur | Isi |
|---|---|
| `creds/telegram.session` | **sesi** yang terautentikasi |
| `dests/telegram.json` | referensi kanal penyimpanan, beserta ID, nama, dan nomor telepon akun |
| `staging/tg_auth.json` | status login berumur pendek (antara `send-code` dan `sign-in`) |
| `staging/*.mtps` | berkas unggahan sementara, dihapus saat unggahan berakhir |
| `logs/progress-*.json` | kemajuan per operasi |

**Sesi adalah kredensial sensitif**: siapa pun yang dapat membacanya mengendalikan akun, tanpa prompt kata sandi atau 2FA. Alat ini membuat direktori `0700` (direktori yang sudah ada tetap mempertahankan izinnya) dan menulis sesi `0600`, tetapi perlindungan yang sebenarnya adalah *di mana* Anda mengarahkan `MTPROTO_STORE_STATE`. Simpan di penyimpanan privat. Khususnya di Android, utamakan penyimpanan **Credential-Encrypted** (mis. di bawah `/data/misc_ce/<user>`), yang hanya terbuka setelah pengguna melakukan autentikasi, daripada penyimpanan **Device-Encrypted** (mis. `/data/adb`, yang dapat dibaca sebelum pembukaan kunci pertama).

## Kredit

Inti dari alat ini awalnya ditulis oleh **Ash ([@ash-iir](https://github.com/ash-iir))**, yang merancang klien penyimpanan MTProto terkompilasi yang menjadi dasarnya. Seluruh penghargaan atas karya asli diberikan kepada penulisnya. Repositori ini mengekstrak, menghapus merek, dan menggeneralisasi karya tersebut menjadi alat mandiri yang dapat digunakan kembali.

## Agen AI

Proyek ini menyambut kontributor AI dan agen. Alat ini tanpa antarmuka dan dapat diskrip: setiap perintah menjawab dalam JSON (`"ok": true | false`), yang dispesifikasikan dalam [CONTRACT.md](CONTRACT.md) dan dijelaskan untuk otomasi dalam [docs/AI-AGENTS.md](docs/AI-AGENTS.md). Perubahan yang ditulis oleh agen dinilai dengan standar tinjauan yang sama seperti perubahan manusia, lihat [CONTRIBUTING.md](CONTRIBUTING.md).

## Dokumentasi

Dokumentasi lengkap berada di [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki), satu halaman per bahasa. Kontrak perintah yang dapat dibaca mesin ada di [CONTRACT.md](CONTRACT.md), riwayat versi ada di [CHANGELOG.md](CHANGELOG.md), dan panduan pelaporan ada di [SECURITY.md](SECURITY.md). Setiap halaman wiki kecuali kontrak perintah telah diterjemahkan, pilih bahasa Anda di bagian atas halaman.

## Lihat juga

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop): arsip data `build.prop` Pixel asli yang dapat dijelajahi dan diperbarui otomatis.

## Kontak

- https://victorgabriel.dev
- **Proyek:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## Lisensi

**AGPL-3.0-or-later**, (C) Ash ([@ash-iir](https://github.com/ash-iir)) dan kontributor. Lihat [LICENSE](LICENSE). Menjalankan versi yang dimodifikasi sebagai layanan jaringan mewajibkan Anda menawarkan sumbernya.

## Merek dagang

Telegram adalah merek dagang dari Telegram FZ-LLC. MTProto adalah protokol yang dikembangkan oleh Telegram. Proyek ini independen dan tidak berafiliasi dengan, didukung oleh, atau disponsori oleh Telegram. Semua nama dan merek dagang lainnya adalah milik pemiliknya masing-masing.

## Tag

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
