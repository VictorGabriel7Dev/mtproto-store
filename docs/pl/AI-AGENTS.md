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

# Dla agentów AI

mtproto-store został stworzony po to, aby był sterowany przez skrypty i agentów, a nie tylko przez ludzi. Ta strona to zwięzły kontrakt dla zautomatyzowanego wywołującego. Pełna, autorytatywna specyfikacja znajduje się w [CONTRACT.md](../../CONTRACT.md).

## Kontrakt w jednym akapicie

Każde polecenie wypisuje dokładnie jeden obiekt JSON na stdout i nic więcej. Obiekt zawsze niesie wartość logiczną `ok`. Przy powodzeniu `ok` ma wartość `true` i obecne są pola specyficzne dla polecenia. Przy niepowodzeniu `ok` ma wartość `false`, ustawiane są stabilny kod błędu `code` oraz przeznaczony dla człowieka `message`, a proces kończy się niezerowym kodem. Parsuj stdout jako JSON, rozgałęziaj się według `ok` i nigdy nie zeskrobuj tekstu przeznaczonego dla człowieka. Jedynym wyjątkiem jest `download --stdout`: zapisuje bajty obiektu na stdout, przy powodzeniu nie wypisuje JSON, a obiekt błędu wysyła na stderr.

## Jak sterować nim bezpiecznie

- Przeczytaj [CONTRACT.md](../../CONTRACT.md), aby poznać dokładne pola i kody błędów każdego polecenia, zanim je wywołasz.
- Skieruj `MTPROTO_STORE_STATE` na prywatny magazyn: przechowuje on sesję, która jest poświadczeniem z pełnym dostępem do konta.
- Traktuj `send-code`, a następnie `sign-in` jako dwuetapowe logowanie, krótkotrwały stan między nimi żyje w katalogu stanu.
- Dla dużych danych wejściowych narzędzie dzieli obiekt na części plus manifest, więc wywołujący pracuje z pojedynczym zwróconym uchwytem, a nie z poszczególnymi częściami.
- Ustaw `MTPROTO_STORE_AGE_PASSPHRASE` (lub odbiorcę), aby przechowywać szyfrogram, i zachowaj klucz, bez niego danych nie da się odzyskać.
- Spodziewaj się wycofania FLOOD_WAIT przy ograniczaniu przez Telegram, dawaj długim operacjom hojny limit czasu (`MTPROTO_STORE_TIMEOUT_SEC`).
- Ukończone `verify` zwraca `ok: true` nawet wtedy, gdy obiekt jest uszkodzony. Sprawdzaj też `verified`.

## Wkład jako agent

Zmiany autorstwa agentów są mile widziane i podlegają tej samej poprzeczce recenzji co ludzkie. Postępuj zgodnie z [CONTRIBUTING.md](../../CONTRIBUTING.md): utrzymuj wąski zakres, utrzymuj stabilność kontraktu JSON, uruchamiaj `gofmt`, `go vet ./...`, `go test ./...` i `python3 scripts/check-sync.py` oraz pisz pull request po angielsku.
