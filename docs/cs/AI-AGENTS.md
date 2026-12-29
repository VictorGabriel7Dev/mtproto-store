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

# Pro AI agenty

mtproto-store je navrženo tak, aby ho řídily skripty a agenti, nejen lidé. Tato stránka je rychlý kontrakt pro automatizovaného volajícího. Úplná, závazná specifikace je v [CONTRACT.md](../../CONTRACT.md).

## Kontrakt v jednom odstavci

Každý příkaz vytiskne na stdout přesně jeden objekt JSON a nic jiného. Objekt vždy nese boolean `ok`. Při úspěchu je `ok` `true` a jsou přítomna pole specifická pro daný příkaz. Při selhání je `ok` `false`, je nastaven stabilní chybový kód `code` a lidská zpráva `message`, a proces skončí s nenulovým kódem. Parsujte stdout jako JSON, větvte podle `ok`, a nikdy nevytěžujte lidský text. Jedinou výjimkou je `download --stdout`: zapisuje bajty objektu na stdout, při úspěchu nevypisuje žádný JSON a chybový objekt posílá na stderr.

## Bezpečné ovládání

- Před voláním si přečtěte [CONTRACT.md](../../CONTRACT.md), kde najdete přesná pole a chybové kódy každého příkazu.
- Nasměrujte `MTPROTO_STORE_STATE` na soukromé úložiště: obsahuje relaci, což je přihlašovací údaj k celému účtu.
- Považujte `send-code` a poté `sign-in` za dvoukrokové přihlášení, krátkodobý stav mezi nimi žije pod adresářem stavu.
- U velkých vstupů nástroj rozdělí objekt na části plus manifest, takže volající pracuje s jediným vráceným odkazem, nikoli s jednotlivými částmi.
- Nastavte `MTPROTO_STORE_AGE_PASSPHRASE` (nebo příjemce) pro uložení šifrovaného textu, a uchovejte klíč, bez něj nelze data obnovit.
- Počítejte s backoffem FLOOD_WAIT při omezování ze strany Telegramu, dejte dlouhým operacím velkorysý časový limit (`MTPROTO_STORE_TIMEOUT_SEC`).
- Dokončený `verify` vrací `ok: true`, i když je objekt poškozený. Kontrolujte také `verified`.

## Přispívání jako agent

Změny vytvořené agentem jsou vítány a podléhají stejné laťce kontroly jako lidské. Řiďte se [CONTRIBUTING.md](../../CONTRIBUTING.md): udržujte úzký rozsah, udržujte kontrakt JSON stabilní, spusťte `gofmt`, `go vet ./...`, `go test ./...` a `python3 scripts/check-sync.py`, a pull request pište v angličtině.
