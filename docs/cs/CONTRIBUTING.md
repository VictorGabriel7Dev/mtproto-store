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

# Přispívání do mtproto-store

Děkujeme, že pomáháte vylepšovat mtproto-store. Lidští i AI nebo agentní přispěvatelé jsou stejně vítáni a jsou drženi na stejné úrovni kontroly (viz [AI agents](AI-AGENTS.md)).

## Základní pravidla

- Před velkou změnou založte issue (nebo oslovte některý z kontaktů níže), aby se nejdříve dohodl směr.
- Udržujte úzký rozsah: jedna oprava nebo funkce na jeden pull request.
- Dodržujte domácí konvence: idiomatické Go (`gofmt`, `go vet` bez chyb), bezhlavý JSON kontrakt v [CONTRACT.md](../../CONTRACT.md), krátké komentáře v kódu a úplný banner s řetězcem kontaktů v každém zdrojovém souboru.
- Sestavení jsou vždy release, nikdy debug.
- Překlady musí zachovávat diakritiku (žádné ořezávání na ASCII) a `CHANGELOG.md` zůstává pouze v angličtině.

## Odeslání změny

1. Forkněte a vytvořte větev z výchozí větve (`main`).
2. Proveďte změnu a poté spusťte dostupné kontroly: `gofmt`, `go vet ./...`, `go test ./...` a `python3 scripts/check-sync.py`.
3. V pull requestu popište co a proč. Zprávy commitů pište v angličtině.

## Hlášení problému

- Chyby: založte issue s vaší platformou, verzí binárky a kroky k reprodukci.
- Bezpečnostní problémy: NEzakládejte veřejné issue, viz [SECURITY.md](SECURITY.md).

## Kontakty

- https://victorgabriel.dev
- **Projekt:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
