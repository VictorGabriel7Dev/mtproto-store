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

# Wkład w mtproto-store

Dziękujemy za pomoc w ulepszaniu mtproto-store. Współtwórcy będący ludźmi oraz sztuczną inteligencją lub agentami są jednakowo mile widziani i podlegają tej samej poprzeczce recenzji (zobacz [AI agents](AI-AGENTS.md)).

## Zasady podstawowe

- Otwórz zgłoszenie (lub skontaktuj się przez jeden z kontaktów poniżej) przed dużą zmianą, aby najpierw uzgodnić kierunek.
- Utrzymuj wąski zakres: jedna poprawka lub funkcja na pull request.
- Trzymaj się konwencji projektu: idiomatyczny Go (czysty `gofmt`, `go vet`), bezgłowy kontrakt JSON w [CONTRACT.md](../../CONTRACT.md), krótkie komentarze w kodzie oraz baner projektu w każdym pliku źródłowym (z wyjątkiem testów).
- Kompilacje są zawsze wydaniowe, nigdy debugowe.
- Tłumaczenia muszą zachowywać znaki diakrytyczne (bez spłaszczania do ASCII), a `CHANGELOG.md` pozostaje wyłącznie po angielsku.

## Przesyłanie zmiany

1. Rozwidl i utwórz gałąź od gałęzi domyślnej (`main`).
2. Wprowadź zmianę, a następnie uruchom dostępne kontrole: `gofmt`, `go vet ./...`, `go test ./...` i `python3 scripts/check-sync.py`.
3. Opisz co i dlaczego w pull requeście. Komunikaty commitów utrzymuj po angielsku.

## Zgłaszanie problemu

- Błędy: otwórz zgłoszenie z podaniem swojej platformy, wersji binarium i kroków do odtworzenia.
- Problemy bezpieczeństwa: NIE otwieraj publicznego zgłoszenia, zobacz [SECURITY.md](SECURITY.md).

## Kontakty

- https://victorgabriel.dev
- **Projekt:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
