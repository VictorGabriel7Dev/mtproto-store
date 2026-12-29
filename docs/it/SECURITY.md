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

# Politica di Sicurezza

## Versioni supportate

È supportata solo l'ultima versione rilasciata di mtproto-store. Per favore, riproduci il problema sull'ultima release prima di segnalare.

## Segnalare una vulnerabilità

Segnala in privato tramite uno qualsiasi dei contatti qui sotto. Per favore, non aprire una issue pubblica per un problema di sicurezza. Includi la versione del binario, la tua piattaforma e i passi per riprodurlo.

## Note di gestione

- Il file di sessione locale è una credenziale sensibile: chiunque possa leggerlo controlla l'account, senza alcuna richiesta di password o 2FA. Tratta una sessione trapelata come una compromissione totale dell'account ed esegui `logout` per terminarla. Se la risposta non è `"revoked": true`, Telegram non l'ha confermato: termina la sessione dall'elenco dei dispositivi di un'app Telegram.
- I canali Telegram non sono cifrati end-to-end. La cifratura opzionale di age protegge il contenuto dal server, ma i metadati della didascalia (nome, dimensioni, etichetta, id dell'operazione e ora di caricamento) non sono cifrati. age è autenticato, quindi manomettere il testo cifrato archiviato fa fallire la decifratura invece di produrre un testo errato. Nella didascalia non viene salvato alcun hash del testo in chiaro.
- L'integrità di un oggetto **non cifrato** si basa sullo `sha256` registrato nella didascalia, che chiunque possa pubblicare nel canale potrebbe anche scrivere. È adeguato al modello previsto (un canale privato che controlli solo tu). Se il canale è condiviso, usa la cifratura di age con una password e imposta `MTPROTO_STORE_REQUIRE_ENCRYPTION=1`, così un oggetto non cifrato pubblicato da qualcun altro viene rifiutato, e considera nomi e dimensioni degli oggetti visibili a tutti i membri del canale.
- Una password o identità passata tramite `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY` è leggibile nell'ambiente del processo (`/proc/<pid>/environ`) da chi può ispezionarlo. Su una macchina condivisa, preferisci `MTPROTO_STORE_AGE_PASSPHRASE_FILE` o un file di identità. Gli argomenti del comando (`--code`, `--password`, `--token`) sono altrettanto leggibili mentre il comando è in esecuzione.

## Contatti

- https://victorgabriel.dev
- **Progetto:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
