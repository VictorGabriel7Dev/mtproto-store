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

*Używaj Telegrama jako nieograniczonego, dzielonego na części magazynu obiektów, przez natywny protokół MTProto, jako pojedynczy samodzielny plik binarny CLI.*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** [English](README.md) | [Português](README.pt.md) | [Español](README.es.md) | [Italiano](README.it.md) | [Deutsch](README.de.md) | [Français](README.fr.md) | [Русский](README.ru.md) | [Bahasa Indonesia](README.id.md) | [Türkçe](README.tr.md) | Polski | [Nederlands](README.nl.md) | [Svenska](README.sv.md) | [Čeština](README.cs.md) | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [فارسی](README.fa.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [ไทย](README.th.md) | [Українська](README.uk.md)

Bez Pythona, bez bot API, bez zewnętrznego środowiska uruchomieniowego. Pojedynczy statyczny plik binarny Go, który loguje się do konta użytkownika Telegrama przez MTProto i przechowuje dowolne pliki jako przesłania dzielone na części w prywatnym kanale.

## Co robi

- Loguje się do **konta użytkownika** Telegrama (numer telefonu -> kod logowania -> opcjonalne hasło 2FA), emulując oficjalnego klienta Telegram Desktop, co utrzymuje stabilność sesji i zapobiega konfliktom wylogowania z innymi klientami.
- Przechowuje dowolne pliki jako **przesłania dzielone na części** w prywatnym kanale, omijając limity rozmiaru dla botów. Każdy przechowywany dokument mieści do 1999 MiB, a większe pliki są dzielone automatycznie.
- Tworzy lub ponownie wykorzystuje własny prywatny **kanał magazynu**, oznaczony konfigurowalnym sufiksem, i wybiera tylko kanały utworzone przez Twoje konto (lub ten, który wskażesz za pomocą `--channel-id`).
- Dzieli pliki **dowolnego rozmiaru** na wiele dokumentów powiązanych manifestem, tak że limit na pojedynczy plik nigdy nie ogranicza pojedynczego obiektu, a części są ponownie składane i sprawdzane pod kątem integralności przy pobieraniu.
- Weryfikuje integralność za pomocą zapisanego **sha256**, sprawdzanego automatycznie przy pobieraniu, a polecenie `verify` ponownie sprawdza przechowywany obiekt bez zapisywania go na dysku.
- Opcjonalne **szyfrowanie po stronie klienta** za pomocą [age](https://age-encryption.org) (opcjonalne, domyślnie wyłączone), co zachowuje prywatność ładunków wobec serwera.
- Przesyła obiekt **strumieniowo** prosto ze stdin (`upload --stdin`) lub na stdout (`download --stdout`), dzięki czemu producent lub odbiorca może przepuścić dowolnie duże dane przez `tar` bez zapisywania najpierw całego obiektu na dysku (przy przesyłaniu w katalogu stanu znajduje się naraz tylko jedna część).
- Wyświetla listę przechowywanych elementów, opiera się ograniczaniu FLOOD_WAIT i wypisuje czytelny maszynowo JSON na stdout (niezerowy kod wyjścia w razie błędu), co ułatwia tworzenie skryptów.

Zbudowany na [`gotd/td`](https://github.com/gotd/td) (czysty Go MTProto).

## Instalacja

Pobierz gotowy plik binarny dla swojej platformy z [najnowszego wydania](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest), dla Linuksa (arm64, armv7, amd64, 386), macOS (amd64, arm64) i Windows (amd64, arm64), przy czym każde wydanie dostarcza też `SHA256SUMS.txt`. Statyczne pliki binarne Linuksa działają również na Androidzie. Albo zbuduj ze źródeł (poniżej).

## Budowanie

Wymaga Go 1.26 lub nowszego.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

`-ldflags="-s -w" -trimpath` usuwa symbole debugowania i tablice DWARF (z około 23 MB do 16 MB). Kompiluje się statycznie i skrośnie dla dowolnego celu (bez CGO), a te same statyczne pliki binarne Linuksa działają na Androidzie (arm64-v8a, armeabi-v7a, x86_64, x86):

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### Rozmiar pliku binarnego

| Budowanie | Rozmiar (jedna architektura) |
|---|---|
| domyślnie (`go build`) | ~23 MB |
| `-s -w -trimpath` | ~16 MB |
| powyższe, następnie `upx --best --lzma` | ~5-6 MB |

Stos MTProto (`gotd/td` plus resolver z kamuflażem TLS naśladujący Telegram Desktop) stanowi większość rozmiaru. CI kompresuje pliki binarne wydań dla Linuksa za pomocą **UPX**, który samorozpakowuje się przy starcie z pomijalnym narzutem. Pliki binarne dla macOS i Windows są publikowane bez kompresji. Jeśli wolisz nie dostarczać spakowanych plików binarnych, rozwiązaniem awaryjnym jest nieskompresowana kompilacja `-s -w`.

## Użycie

Każde polecenie wypisuje pojedynczy obiekt JSON na stdout (`"ok": true | false`), z wyjątkiem `download --stdout`, które zapisuje sam obiekt.

| Polecenie | Przeznaczenie |
|---|---|
| `send-code --phone <number>` | Rozpocznij logowanie, Telegram wysyła kod logowania |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | Dokończ logowanie |
| `bot-login --token <token>` | Zaloguj jako bot (ograniczone) |
| `check-auth` (alias `status`) | Zgłoś stan uwierzytelnienia |
| `init-storage [--title <title>] [--channel-id <id>]` | Utwórz lub ponownie wykorzystaj prywatny kanał magazynu |
| `upload --dir <path> [flags]` | Przesyła pliki z katalogu we fragmentach |
| `upload --stdin --name <name>` | Przesyła strumień odczytany ze stdin jako pojedynczy obiekt |
| `download --ref <id> --out <path> [flags]` | Pobierz przechowywany obiekt (ponownie złożony i ze sprawdzoną integralnością) |
| `download --ref <id> --stdout` | Zapisuje przechowywany obiekt do stdout (dane do stdout, błędy do stderr) |
| `verify --ref <id>` | Ponownie sprawdź sha256 przechowywanego obiektu bez zapisywania go na dysku (dane i tak są przesyłane) |
| `delete --ref <id>[,<id>...]` | Usuń jeden lub więcej przechowywanych elementów (także części podzielonego obiektu) |
| `list-remote` (alias `list-backups`) | Wyświetl listę przechowywanych elementów |
| `meta --ref <id>` | Pokaż przechowywane metadane jednego elementu bez pobierania |
| `usage` | Zgłoś, ile obiektów i bajtów jest przechowywanych |
| `version` (aliases `--version`, `-v`) | Wypisuje wersję i commit kompilacji |
| `logout` | Zakończ sesję w Telegramie i usuń ją lokalnie |

## Konfiguracja (środowisko)

| Zmienna | Domyślnie | Znaczenie |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | Katalog stanu (sesja, konfiguracja celu, logi) |
| `MTPROTO_STORE_TAG` | `MTPS` | Sufiks oznaczający kanały magazynu tego narzędzia |
| `MTPROTO_STORE_LABEL` | (brak) | Opcjonalna nazwa zapisywana jako `label` w metadanych każdego wysłanego elementu (zwracana przez `list-remote`) |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | Twój własny `api_id` z my.telegram.org |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | Twój własny `api_hash` |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | Maksymalnie MiB na część, większy plik jest dzielony na części plus manifest |
| `MTPROTO_STORE_THREADS` | `4` | Równoległe wątki transferu |
| `MTPROTO_STORE_PART_KB` | `512` | Rozmiar części transferu, w KiB |
| `MTPROTO_STORE_AGE_PASSPHRASE` | (brak) | Opcjonalne hasło [age](https://age-encryption.org) (symetrycznie: szyfruje i odszyfrowuje) |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | (brak) | Czyta hasło age z pliku zamiast ze środowiska (dzięki czemu nie trafia do `/proc/<pid>/environ`) |
| `MTPROTO_STORE_AGE_RECIPIENT` | (brak) | Klucz(e) publiczny age X25519, do którego szyfrować (asymetrycznie) |
| `MTPROTO_STORE_AGE_IDENTITY` | (brak) | Klucz tajny age X25519 lub ścieżka do niego, do odszyfrowania |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | (brak) | Ustaw na `1`, aby odmawiać zapisania lub przywrócenia czegokolwiek niezaszyfrowanego |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | Limit czasu transferu lub listowania, w sekundach |

**Uwaga o szyfrowaniu:** kanały Telegrama nie są szyfrowane end-to-end. Ustaw `MTPROTO_STORE_AGE_PASSPHRASE` (lub `MTPROTO_STORE_AGE_PASSPHRASE_FILE`, lub odbiorcę), aby przechowywać szyfrogram, ładunek jest wtedy prywatny wobec serwera, choć metadane podpisu (nazwa, rozmiary, etykieta, identyfikator operacji i czas przesłania) już nie. age to format uwierzytelniony, więc błędny klucz lub jakakolwiek ingerencja powoduje niepowodzenie odszyfrowania zamiast zwrócenia błędnych bajtów, a osobny skrót tekstu jawnego nie jest przechowywany. Przechowuj hasło lub klucz bezpiecznie: bez niego zaszyfrowanych obiektów nie da się odzyskać.

**Uwaga o Warunkach korzystania z usługi:** wbudowane wartości domyślne emulują oficjalnego klienta Telegram Desktop. W przypadku własnych wdrożeń uzyskaj i ustaw własne `api_id` / `api_hash` pod adresem <https://my.telegram.org> oraz zapoznaj się z Warunkami korzystania z usługi Telegrama. Odpowiadasz za to, jak używasz swojego konta.

### Sesje i stan

Katalog stanu przechowuje wszystko, co narzędzie zachowuje między uruchomieniami, w `$MTPROTO_STORE_STATE`:

| Ścieżka | Zawartość |
|---|---|
| `creds/telegram.session` | uwierzytelniona **sesja** |
| `dests/telegram.json` | odniesienie do kanału magazynu oraz identyfikator, nazwa i numer telefonu konta |
| `staging/tg_auth.json` | krótkotrwały stan logowania (między `send-code` a `sign-in`) |
| `staging/*.mtps` | tymczasowe pliki przesyłania, usuwane po jego zakończeniu |
| `logs/progress-*.json` | postęp dla każdej operacji |

**Sesja to poufne poświadczenie**: każdy, kto może ją odczytać, kontroluje konto, bez pytania o hasło ani 2FA. Narzędzie tworzy katalog z uprawnieniami `0700` (już istniejący zachowuje swoje uprawnienia) i zapisuje sesję z uprawnieniami `0600`, ale prawdziwą ochroną jest to, *gdzie* kierujesz `MTPROTO_STORE_STATE`. Trzymaj go w prywatnym magazynie. W szczególności na Androidzie preferuj magazyn **Credential-Encrypted** (np. pod `/data/misc_ce/<user>`), który jest odblokowywany dopiero po uwierzytelnieniu użytkownika, zamiast magazynu **Device-Encrypted** (np. `/data/adb`, odczytywalnego przed pierwszym odblokowaniem).

## Podziękowania

Rdzeń tego narzędzia został pierwotnie napisany przez **Ash ([@ash-iir](https://github.com/ash-iir))**, który zaprojektował oparty na skompilowanym MTProto klient magazynu, na którym jest ono zbudowane. Pełne uznanie za oryginalną pracę należy do jej autora. To repozytorium wyodrębnia, usuwa branding i uogólnia tę pracę w samodzielne, nadające się do ponownego użycia narzędzie.

## Agenci AI

Ten projekt z zadowoleniem przyjmuje współtwórców w postaci AI i agentów. Narzędzie jest bezinterfejsowe i skryptowalne: każde polecenie odpowiada w formacie JSON (`"ok": true | false`), co jest określone w [CONTRACT.md](CONTRACT.md) i wyjaśnione pod kątem automatyzacji w [docs/AI-AGENTS.md](docs/AI-AGENTS.md). Zmiany autorstwa agentów podlegają tej samej poprzeczce recenzji co ludzkie, zobacz [CONTRIBUTING.md](CONTRIBUTING.md).

## Dokumentacja

Pełna dokumentacja znajduje się w [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki), po jednej stronie na język. Czytelny maszynowo kontrakt poleceń znajduje się w [CONTRACT.md](CONTRACT.md), historia wersji w [CHANGELOG.md](CHANGELOG.md), a wskazówki dotyczące zgłaszania w [SECURITY.md](SECURITY.md). Każda strona wiki oprócz kontraktu poleceń jest przetłumaczona, wybierz swój język na górze strony.

## Zobacz także

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop): przeglądalne, automatycznie aktualizowane archiwum prawdziwych danych `build.prop` z Pixeli.

## Kontakt

- https://victorgabriel.dev
- **Projekt:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## Licencja

**AGPL-3.0-or-later**, (C) Ash ([@ash-iir](https://github.com/ash-iir)) i współtwórcy. Zobacz [LICENSE](LICENSE). Uruchamianie zmodyfikowanej wersji jako usługi sieciowej zobowiązuje cię do udostępnienia jej kodu źródłowego.

## Znaki towarowe

Telegram jest znakiem towarowym Telegram FZ-LLC. MTProto jest protokołem opracowanym przez Telegram. Ten projekt jest niezależny i nie jest powiązany z Telegramem, przez niego wspierany ani sponsorowany. Wszystkie pozostałe nazwy i znaki towarowe są własnością ich odpowiednich właścicieli.

## Tagi

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
