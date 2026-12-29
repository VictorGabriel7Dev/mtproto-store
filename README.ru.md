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

*Используйте Telegram как безлимитное объектное хранилище с разбиением на части, через нативный протокол MTProto, в виде единого самодостаточного CLI-бинарника.*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** [English](README.md) | [Português](README.pt.md) | [Español](README.es.md) | [Italiano](README.it.md) | [Deutsch](README.de.md) | [Français](README.fr.md) | Русский | [Bahasa Indonesia](README.id.md) | [Türkçe](README.tr.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Svenska](README.sv.md) | [Čeština](README.cs.md) | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [فارسی](README.fa.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [ไทย](README.th.md) | [Українська](README.uk.md)

Без Python, без bot API, без внешней среды выполнения. Единый статический Go-бинарник, который входит в пользовательский аккаунт Telegram по MTProto и хранит произвольные файлы в приватном канале в виде загрузок, разбитых на части.

## Что он делает

- Входит в **пользовательский аккаунт** Telegram (номер телефона -> код входа -> необязательный пароль 2FA), эмулируя официальный клиент Telegram Desktop, что сохраняет стабильность сессий и предотвращает конфликты выхода с другими клиентами.
- Хранит произвольные файлы в виде **загрузок, разбитых на части**, в приватном канале, обходя ограничения на размер для ботов. Каждый сохранённый документ вмещает до 1999 МиБ, а файлы большего размера разбиваются автоматически.
- Создаёт или повторно использует собственный приватный **канал хранилища**, помеченный настраиваемым суффиксом, и выбирает только каналы, созданные вашим аккаунтом (или тот, который вы закрепили с помощью `--channel-id`).
- Разбивает файлы **любого размера** на несколько документов, связанных манифестом, так что ограничение на размер одного файла никогда не ограничивает отдельный объект, а части пересобираются и проверяются на целостность при скачивании.
- Проверяет целостность с помощью сохранённого **sha256**, который проверяется автоматически при скачивании, а команда `verify` повторно проверяет сохранённый объект без записи на диск.
- Необязательное **шифрование на стороне клиента** с помощью [age](https://age-encryption.org) (по желанию, по умолчанию выключено), что сохраняет содержимое приватным от сервера.
- Передаёт объект **потоком** прямо из stdin (`upload --stdin`) или в stdout (`download --stdout`), чтобы источник или получатель мог пропускать через `tar` данные любого размера без промежуточной записи всего объекта на диск (при загрузке в каталоге состояния хранится по одной части за раз).
- Выводит список сохранённых элементов, сопротивляется ограничению FLOOD_WAIT и печатает машиночитаемый JSON в stdout (ненулевой код выхода при ошибке) для удобного написания скриптов.

Построен на [`gotd/td`](https://github.com/gotd/td) (чистый Go MTProto).

## Установка

Скачайте готовый бинарник для вашей платформы из [последнего релиза](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest), для Linux (arm64, armv7, amd64, 386), macOS (amd64, arm64) и Windows (amd64, arm64), причём каждый релиз также поставляется с `SHA256SUMS.txt`. Статические Linux-бинарники также работают на Android. Либо соберите из исходного кода (ниже).

## Сборка

Требуется Go 1.26 или новее.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

`-ldflags="-s -w" -trimpath` удаляет отладочные символы и таблицы DWARF (примерно с 23 МБ до 16 МБ). Он статически кросс-компилируется под любую цель (без CGO), и те же статические Linux-бинарники работают на Android (arm64-v8a, armeabi-v7a, x86_64, x86):

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### Размер бинарника

| Сборка | Размер (одна архитектура) |
|---|---|
| по умолчанию (`go build`) | ~23 MB |
| `-s -w -trimpath` | ~16 MB |
| то же, затем `upx --best --lzma` | ~5-6 MB |

Стек MTProto (`gotd/td` плюс резолвер с TLS-камуфляжем, имитирующий Telegram Desktop) составляет основную часть размера. CI сжимает релизные бинарники для Linux с помощью **UPX**, который самораспаковывается при запуске с пренебрежимо малыми накладными расходами. Бинарники для macOS и Windows публикуются без сжатия. Если вы предпочитаете не поставлять упакованные бинарники, запасным вариантом служит несжатая сборка `-s -w`.

## Использование

Каждая команда печатает один JSON-объект в stdout (`"ok": true | false`), кроме `download --stdout`, которая записывает сам объект.

| Команда | Назначение |
|---|---|
| `send-code --phone <number>` | Начать вход, Telegram отправляет код входа |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | Завершить вход |
| `bot-login --token <token>` | Вход как бот (ограниченно) |
| `check-auth` (alias `status`) | Сообщить состояние аутентификации |
| `init-storage [--title <title>] [--channel-id <id>]` | Создать или повторно использовать приватный канал хранилища |
| `upload --dir <path> [flags]` | Загружает файлы из каталога по частям |
| `upload --stdin --name <name>` | Загружает поток, прочитанный из stdin, как один объект |
| `download --ref <id> --out <path> [flags]` | Скачать сохранённый объект (пересобранный и с проверкой целостности) |
| `download --ref <id> --stdout` | Записывает сохранённый объект в stdout (данные в stdout, ошибки в stderr) |
| `verify --ref <id>` | Повторно проверить sha256 сохранённого объекта без записи на диск (данные всё равно передаются) |
| `delete --ref <id>[,<id>...]` | Удалить один или несколько сохранённых элементов (в том числе части разбитого объекта) |
| `list-remote` (alias `list-backups`) | Вывести список сохранённых элементов |
| `meta --ref <id>` | Показать сохранённые метаданные одного элемента без скачивания |
| `usage` | Сообщить, сколько объектов и байтов сохранено |
| `version` (aliases `--version`, `-v`) | Выводит версию и коммит сборки |
| `logout` | Завершить сессию в Telegram и удалить её локально |

## Конфигурация (окружение)

| Переменная | По умолчанию | Значение |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | Каталог состояния (сессия, конфигурация назначения, логи) |
| `MTPROTO_STORE_TAG` | `MTPS` | Суффикс, помечающий каналы хранилища этого инструмента |
| `MTPROTO_STORE_LABEL` | (нет) | Необязательное имя, сохраняемое как `label` в метаданных каждого загруженного элемента (возвращается в `list-remote`) |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | Ваш собственный `api_id` с my.telegram.org |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | Ваш собственный `api_hash` |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | Максимум МиБ на часть, файл большего размера разбивается на части плюс манифест |
| `MTPROTO_STORE_THREADS` | `4` | Параллельные потоки передачи |
| `MTPROTO_STORE_PART_KB` | `512` | Размер части передачи, в КиБ |
| `MTPROTO_STORE_AGE_PASSPHRASE` | (нет) | Необязательная парольная фраза [age](https://age-encryption.org) (симметрично: шифрует и расшифровывает) |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | (нет) | Читает пароль age из файла вместо окружения (не попадает в `/proc/<pid>/environ`) |
| `MTPROTO_STORE_AGE_RECIPIENT` | (нет) | Открытый ключ(и) age X25519 для шифрования (асимметрично) |
| `MTPROTO_STORE_AGE_IDENTITY` | (нет) | Секретный ключ age X25519 или путь к нему для расшифровки |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | (нет) | Задайте `1`, чтобы отказываться сохранять или восстанавливать что-либо незашифрованное |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | Тайм-аут передачи или вывода списка, в секундах |

**Примечание о шифровании:** каналы Telegram не имеют сквозного шифрования. Задайте `MTPROTO_STORE_AGE_PASSPHRASE` (или `MTPROTO_STORE_AGE_PASSPHRASE_FILE`, или получателя), чтобы хранить шифротекст, тогда содержимое будет приватным от сервера, хотя метаданные подписи (имя, размеры, метка, идентификатор операции и время загрузки) нет. age является аутентифицированным форматом, поэтому неверный ключ или любое вмешательство приводит к ошибке расшифровки, а не к повреждённым данным, и отдельный хеш открытого текста не сохраняется. Храните парольную фразу или ключ в безопасности: без них зашифрованные объекты невозможно восстановить.

**Примечание об Условиях обслуживания:** встроенные значения по умолчанию эмулируют официальный клиент Telegram Desktop. Для собственных развёртываний получите и задайте свои `api_id` / `api_hash` на <https://my.telegram.org> и ознакомьтесь с Условиями обслуживания Telegram. Вы несёте ответственность за то, как используете свой аккаунт.

### Сессии и состояние

Каталог состояния содержит всё, что инструмент сохраняет между запусками, в `$MTPROTO_STORE_STATE`:

| Путь | Содержимое |
|---|---|
| `creds/telegram.session` | аутентифицированная **сессия** |
| `dests/telegram.json` | ссылка на канал хранилища, а также идентификатор, имя и номер телефона аккаунта |
| `staging/tg_auth.json` | кратковременное состояние входа (между `send-code` и `sign-in`) |
| `staging/*.mtps` | временные файлы загрузки, удаляются по её завершении |
| `logs/progress-*.json` | прогресс по каждой операции |

**Сессия является конфиденциальными учётными данными**: любой, кто может её прочитать, управляет аккаунтом, без запроса пароля или 2FA. Инструмент создаёт каталог с правами `0700` (уже существующий сохраняет свои права) и записывает сессию с правами `0600`, но реальная защита заключается в том, *куда* вы направляете `MTPROTO_STORE_STATE`. Храните его в приватном хранилище. В частности, на Android предпочитайте хранилище **Credential-Encrypted** (например, под `/data/misc_ce/<user>`), которое разблокируется только после аутентификации пользователя, вместо хранилища **Device-Encrypted** (например, `/data/adb`, читаемого до первой разблокировки).

## Благодарности

Основа этого инструмента изначально создана **Ash ([@ash-iir](https://github.com/ash-iir))**, который спроектировал клиент хранилища на скомпилированном MTProto, лежащий в его основе. Все заслуги за оригинальную работу принадлежат её автору. Этот репозиторий извлекает, устраняет брендинг и обобщает эту работу в самостоятельный, переиспользуемый инструмент.

## ИИ-агенты

Этот проект приветствует участников в лице ИИ и агентов. Инструмент работает без интерфейса и пригоден для написания скриптов: каждая команда отвечает в формате JSON (`"ok": true | false`), что описано в [CONTRACT.md](CONTRACT.md) и разъяснено для автоматизации в [docs/AI-AGENTS.md](docs/AI-AGENTS.md). Изменения, созданные агентами, оцениваются по той же планке рецензирования, что и человеческие, см. [CONTRIBUTING.md](CONTRIBUTING.md).

## Документация

Полная документация находится в [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki), по одной странице на каждый язык. Машиночитаемый контракт команд приведён в [CONTRACT.md](CONTRACT.md), история версий задокументирована в [CHANGELOG.md](CHANGELOG.md), а указания по составлению отчётов даны в [SECURITY.md](SECURITY.md). Все страницы вики, кроме контракта команд, переведены, выберите свой язык вверху страницы.

## Смотрите также

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop): просматриваемый, автоматически обновляемый архив настоящих данных `build.prop` для Pixel.

## Контакты

- https://victorgabriel.dev
- **Проект:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## Лицензия

**AGPL-3.0-or-later**, (C) Ash ([@ash-iir](https://github.com/ash-iir)) и участники. См. [LICENSE](LICENSE). Запуск изменённой версии в качестве сетевого сервиса обязывает вас предоставить её исходный код.

## Товарные знаки

Telegram является товарным знаком компании Telegram FZ-LLC. MTProto представляет собой протокол, разработанный Telegram. Этот проект независим и не аффилирован с Telegram, не одобрен и не спонсируется им. Все прочие имена и товарные знаки являются собственностью их соответствующих владельцев.

## Теги

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
