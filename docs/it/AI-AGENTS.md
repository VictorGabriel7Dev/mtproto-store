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

# Per agenti IA

mtproto-store è costruito per essere pilotato da script e agenti, non solo da umani. Questa pagina è il contratto rapido per un chiamante automatizzato. La specifica completa e autorevole è [CONTRACT.md](../../CONTRACT.md).

## Il contratto in un paragrafo

Ogni comando stampa esattamente un oggetto JSON su stdout e nient'altro. L'oggetto porta sempre un booleano `ok`. In caso di successo `ok` è `true` e i campi specifici del comando sono presenti. In caso di fallimento `ok` è `false`, vengono impostati un codice di errore `code` stabile e un `message` umano, e il processo esce con codice diverso da zero. Esegui il parse di stdout come JSON, ramifica in base a `ok`, e non fare mai scraping del testo umano. L'unica eccezione è `download --stdout`: scrive i byte dell'oggetto su stdout, non stampa JSON in caso di successo e invia l'oggetto di errore a stderr.

## Pilotarlo in sicurezza

- Leggi [CONTRACT.md](../../CONTRACT.md) per i campi esatti e i codici di errore di ogni comando prima di chiamarlo.
- Punta `MTPROTO_STORE_STATE` a un'archiviazione privata: contiene la sessione, che è una credenziale di account completa.
- Tratta `send-code` e poi `sign-in` come un login in due passi, lo stato di breve durata vive sotto la directory di stato tra i due.
- Per input grandi, lo strumento divide un oggetto in parti più un manifesto, quindi un chiamante lavora con l'unico handle restituito, non con le singole parti.
- Imposta `MTPROTO_STORE_AGE_PASSPHRASE` (o un destinatario) per archiviare testo cifrato, e conserva la chiave, senza di essa i dati non possono essere recuperati.
- Aspettati un backoff di FLOOD_WAIT durante il throttling di Telegram, concedi alle operazioni lunghe un timeout generoso (`MTPROTO_STORE_TIMEOUT_SEC`).
- Un `verify` completato restituisce `ok: true` anche quando l'oggetto è danneggiato. Controlla anche `verified`.

## Contribuire come agente

Le modifiche scritte da agenti sono benvenute e sottoposte allo stesso livello di revisione di quelle umane. Segui [CONTRIBUTING.md](../../CONTRIBUTING.md): mantieni lo scopo ristretto, mantieni stabile il contratto JSON, esegui `gofmt`, `go vet ./...`, `go test ./...` e `python3 scripts/check-sync.py`, e scrivi la pull request in inglese.
