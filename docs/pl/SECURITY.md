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

# Polityka bezpieczeństwa

## Wspierane wersje

Wspierana jest tylko najnowsza wydana wersja mtproto-store. Prosimy odtworzyć problem na najnowszym wydaniu przed zgłoszeniem.

## Zgłaszanie podatności

Zgłaszaj prywatnie przez dowolny z kontaktów poniżej. Prosimy nie otwierać publicznego zgłoszenia dla problemu bezpieczeństwa. Dołącz wersję binarium, swoją platformę i kroki do odtworzenia.

## Uwagi dotyczące postępowania

- Lokalny plik sesji jest wrażliwym poświadczeniem: każdy, kto może go odczytać, kontroluje konto, bez monitu o hasło lub 2FA. Traktuj wyciekłą sesję jako pełne naruszenie konta i uruchom `logout`, aby ją zakończyć. Jeśli odpowiedź nie zawiera `"revoked": true`, Telegram tego nie potwierdził: zakończ sesję z listy urządzeń w aplikacji Telegram.
- Kanały Telegrama nie są szyfrowane end-to-end. Opcjonalne szyfrowanie age chroni ładunek przed serwerem, ale metadane podpisu (nazwa, rozmiary, etykieta, identyfikator operacji i czas przesłania) nie są szyfrowane. age jest uwierzytelniany, więc ingerencja w przechowywany szyfrogram powoduje błąd odszyfrowania zamiast zwrócenia niepoprawnego tekstu. W podpisie nie jest zapisywany skrót tekstu jawnego.
- Integralność obiektu **niezaszyfrowanego** opiera się na `sha256` zapisanym w jego podpisie, który może też zapisać każdy, kto może publikować na kanale. To wystarcza w zakładanym modelu (prywatny kanał, który kontrolujesz tylko ty). Jeśli kanał jest współdzielony, użyj szyfrowania age z hasłem i ustaw `MTPROTO_STORE_REQUIRE_ENCRYPTION=1`, aby niezaszyfrowany obiekt opublikowany przez kogoś innego został odrzucony, i traktuj nazwy oraz rozmiary obiektów jako widoczne dla wszystkich członków kanału.
- Hasło lub tożsamość przekazane przez `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY` może odczytać w środowisku procesu (`/proc/<pid>/environ`) każdy, kto może ten proces podejrzeć. Na współdzielonej maszynie wybierz `MTPROTO_STORE_AGE_PASSPHRASE_FILE` lub plik tożsamości. Argumenty poleceń (`--code`, `--password`, `--token`) można odczytać równie łatwo, dopóki polecenie działa.

## Kontakty

- https://victorgabriel.dev
- **Projekt:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
