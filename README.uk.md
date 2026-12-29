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

*Використовуйте Telegram як безлімітне об'єктне сховище з розбиттям на частини, через нативний протокол MTProto, у вигляді єдиного самодостатнього CLI-бінарника.*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** [English](README.md) | [Português](README.pt.md) | [Español](README.es.md) | [Italiano](README.it.md) | [Deutsch](README.de.md) | [Français](README.fr.md) | [Русский](README.ru.md) | [Bahasa Indonesia](README.id.md) | [Türkçe](README.tr.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Svenska](README.sv.md) | [Čeština](README.cs.md) | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [فارسی](README.fa.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [ไทย](README.th.md) | Українська

Без Python, без bot API, без зовнішнього середовища виконання. Єдиний статичний Go-бінарник, який входить до користувацького акаунта Telegram через MTProto і зберігає довільні файли в приватному каналі у вигляді завантажень, розбитих на частини.

## Що він робить

- Входить до **користувацького акаунта** Telegram (номер телефону -> код входу -> необов'язковий пароль 2FA), емулюючи офіційний клієнт Telegram Desktop, що зберігає стабільність сесій і запобігає конфліктам виходу з іншими клієнтами.
- Зберігає довільні файли у вигляді **завантажень, розбитих на частини**, у приватному каналі, обходячи обмеження на розмір для ботів. Кожен збережений документ вміщує до 1999 МіБ, а більші файли розбиваються автоматично.
- Створює або повторно використовує власний приватний **канал сховища**, позначений налаштовуваним суфіксом, і вибирає лише канали, створені вашим акаунтом (або той, який ви закріпили за допомогою `--channel-id`).
- Розбиває файли **будь-якого розміру** на кілька документів, пов'язаних маніфестом, тож обмеження на розмір одного файлу ніколи не обмежує окремий об'єкт, частини перезбираються і перевіряються на цілісність під час завантаження.
- Перевіряє цілісність за допомогою збереженого **sha256** (перевіряється автоматично під час завантаження, команда `verify` повторно перевіряє збережений об'єкт без запису на диск).
- Необов'язкове **шифрування на стороні клієнта** за допомогою [age](https://age-encryption.org) (за бажанням, типово вимкнено), що зберігає вміст приватним від сервера.
- Передає об'єкт **потоком** прямо зі stdin (`upload --stdin`) або в stdout (`download --stdout`), щоб джерело чи споживач міг пропускати через `tar` дані будь-якого розміру без проміжного запису всього об'єкта на диск (під час вивантаження в каталозі стану зберігається по одній частині за раз).
- Виводить список збережених елементів, опирається обмеженню FLOOD_WAIT і друкує машиночитаний JSON у stdout (ненульовий код виходу в разі помилки) для зручного написання скриптів.

Побудований на [`gotd/td`](https://github.com/gotd/td) (чистий Go MTProto).

## Встановлення

Завантажте готовий бінарник для вашої платформи з [останнього релізу](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest), Linux (arm64, armv7, amd64, 386), macOS (amd64, arm64) і Windows (amd64, arm64), причому кожен реліз також постачається з `SHA256SUMS.txt`. Статичні Linux-бінарники також працюють на Android. Або зберіть із вихідного коду (нижче).

## Збірка

Потрібен Go 1.26 або новіший.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

`-ldflags="-s -w" -trimpath` видаляє налагоджувальні символи і таблиці DWARF (приблизно з 23 МБ до 16 МБ). Він статично крос-компілюється під будь-яку ціль (без CGO), і ті самі статичні Linux-бінарники працюють на Android (arm64-v8a, armeabi-v7a, x86_64, x86):

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### Розмір бінарника

| Збірка | Розмір (одна архітектура) |
|---|---|
| за замовчуванням (`go build`) | ~23 MB |
| `-s -w -trimpath` | ~16 MB |
| те саме, потім `upx --best --lzma` | ~5-6 MB |

Стек MTProto (`gotd/td` плюс резолвер з TLS-камуфляжем, що імітує Telegram Desktop) становить основну частину розміру. CI стискає релізні бінарники для Linux за допомогою **UPX**, який самостійно розпаковується під час запуску з незначними накладними витратами. Бінарники для macOS і Windows публікуються без стиснення. Якщо ви волієте не постачати запаковані бінарники, запасним варіантом є нестиснена збірка `-s -w`.

## Використання

Кожна команда друкує один об'єкт JSON у stdout (`"ok": true | false`), крім `download --stdout`, яка записує сам об'єкт.

| Команда | Призначення |
|---|---|
| `send-code --phone <number>` | Розпочати вхід, Telegram надсилає код входу |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | Завершити вхід |
| `bot-login --token <token>` | Увійти як бот (обмежено) |
| `check-auth` (alias `status`) | Повідомити стан автентифікації |
| `init-storage [--title <title>] [--channel-id <id>]` | Створити або повторно використати приватний канал сховища |
| `upload --dir <path> [flags]` | Завантажує файли з каталогу частинами |
| `upload --stdin --name <name>` | Завантажує потік, прочитаний зі stdin, як один об'єкт |
| `download --ref <id> --out <path> [flags]` | Завантажити збережений об'єкт (перезібраний і з перевіркою цілісності) |
| `download --ref <id> --stdout` | Записує збережений об'єкт у stdout (дані в stdout, помилки в stderr) |
| `verify --ref <id>` | Повторно перевірити sha256 збереженого об'єкта без запису на диск (дані все одно передаються) |
| `delete --ref <id>[,<id>...]` | Видалити один або кілька збережених елементів (зокрема частини розбитого об'єкта) |
| `list-remote` (alias `list-backups`) | Вивести список збережених елементів |
| `meta --ref <id>` | Показати збережені метадані одного елемента без завантаження |
| `usage` | Повідомити, скільки об'єктів і байтів збережено |
| `version` (aliases `--version`, `-v`) | Виводить версію та коміт збірки |
| `logout` | Завершити сесію в Telegram і видалити її локально |

## Конфігурація (середовище)

| Змінна | За замовчуванням | Значення |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | Каталог стану (сесія, конфігурація призначення, логи) |
| `MTPROTO_STORE_TAG` | `MTPS` | Суфікс, що позначає канали сховища цього інструмента |
| `MTPROTO_STORE_LABEL` | (немає) | Необов'язкова назва, що зберігається як `label` у метаданих кожного завантаженого елемента (повертається в `list-remote`) |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | Ваш власний `api_id` з my.telegram.org |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | Ваш власний `api_hash` |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | Максимум МіБ на частину, файл більшого розміру розбивається на частини плюс маніфест |
| `MTPROTO_STORE_THREADS` | `4` | Паралельні потоки передачі |
| `MTPROTO_STORE_PART_KB` | `512` | Розмір частини передачі, у КіБ |
| `MTPROTO_STORE_AGE_PASSPHRASE` | (немає) | Необов'язкова парольна фраза [age](https://age-encryption.org) (симетрично: шифрує і розшифровує) |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | (немає) | Читає пароль age з файлу замість середовища (не потрапляє до `/proc/<pid>/environ`) |
| `MTPROTO_STORE_AGE_RECIPIENT` | (немає) | Відкритий ключ(і) age X25519 для шифрування (асиметрично) |
| `MTPROTO_STORE_AGE_IDENTITY` | (немає) | Секретний ключ age X25519 або шлях до нього для розшифрування |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | (немає) | Задайте `1`, щоб відмовлятися зберігати або відновлювати будь-що незашифроване |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | Тайм-аут передачі або виведення списку, у секундах |

**Примітка щодо шифрування:** канали Telegram не мають наскрізного шифрування. Задайте `MTPROTO_STORE_AGE_PASSPHRASE` (або `MTPROTO_STORE_AGE_PASSPHRASE_FILE`, або отримувача), щоб зберігати шифротекст, тоді вміст буде приватним від сервера, хоча метадані підпису (ім'я, розміри, мітка, ідентифікатор операції та час вивантаження) ні. age є автентифікованим форматом, тому неправильний ключ або будь-яке втручання спричиняє помилку розшифрування, а не пошкоджені дані, і окремий хеш відкритого тексту не зберігається. Тримайте парольну фразу/ключ у безпеці: без них зашифровані об'єкти неможливо відновити.

**Примітка щодо Умов надання послуг:** вбудовані значення за замовчуванням емулюють офіційний клієнт Telegram Desktop. Для власних розгортань отримайте і задайте власні `api_id` / `api_hash` на <https://my.telegram.org> та ознайомтеся з Умовами надання послуг Telegram. Ви несете відповідальність за те, як використовуєте свій акаунт.

### Сесії та стан

Каталог стану містить усе, що інструмент зберігає між запусками, у `$MTPROTO_STORE_STATE`:

| Шлях | Вміст |
|---|---|
| `creds/telegram.session` | автентифікована **сесія** |
| `dests/telegram.json` | посилання на канал сховища, а також ідентифікатор, ім'я та номер телефону акаунта |
| `staging/tg_auth.json` | короткочасний стан входу (між `send-code` та `sign-in`) |
| `staging/*.mtps` | тимчасові файли вивантаження, видаляються після його завершення |
| `logs/progress-*.json` | прогрес за кожною операцією |

**Сесія є конфіденційними обліковими даними**: будь-хто, хто може її прочитати, керує акаунтом, без запиту пароля чи 2FA. Інструмент створює каталог з правами `0700` (наявний каталог зберігає свої права) і записує сесію з правами `0600`, але справжній захист у тому, *куди* ви спрямовуєте `MTPROTO_STORE_STATE`. Тримайте його у приватному сховищі. Зокрема, на Android віддавайте перевагу сховищу **Credential-Encrypted** (наприклад, під `/data/misc_ce/<user>`), яке розблоковується лише після автентифікації користувача, а не сховищу **Device-Encrypted** (наприклад, `/data/adb`, яке читається до першого розблокування).

## Подяки

Основу цього інструмента спочатку створив **Ash ([@ash-iir](https://github.com/ash-iir))**, який спроектував клієнт сховища на скомпільованому MTProto, що лежить у його основі. Уся заслуга за оригінальну роботу належить її авторові. Цей репозиторій видобуває, прибирає брендинг і узагальнює цю роботу в самостійний, придатний для повторного використання інструмент.

## AI-агенти

Цей проєкт вітає AI та агентів-контриб'юторів. Інструмент безголовий і придатний для скриптування: кожна команда відповідає у форматі JSON (`"ok": true | false`), який описано в [CONTRACT.md](CONTRACT.md) і пояснено для автоматизації в [docs/AI-AGENTS.md](docs/AI-AGENTS.md). Зміни, написані агентами, тримаються того самого рівня перевірки, що й людські, див. [CONTRIBUTING.md](CONTRIBUTING.md).

## Документація

Повна документація міститься у [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki), по одній сторінці на кожну мову. Машиночитаний контракт команд є в [CONTRACT.md](CONTRACT.md), історія версій у [CHANGELOG.md](CHANGELOG.md), а настанови щодо звітування у [SECURITY.md](SECURITY.md). Усі сторінки вікі, крім контракту команд, перекладено, оберіть свою мову вгорі сторінки.

## Дивіться також

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop): переглядуваний, автоматично оновлюваний архів справжніх даних `build.prop` для Pixel.

## Контакти

- https://victorgabriel.dev
- **Проєкт:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## Ліцензія

**AGPL-3.0-or-later**, (C) Ash ([@ash-iir](https://github.com/ash-iir)) та учасники. Див. [LICENSE](LICENSE). Запуск зміненої версії як мережевого сервісу зобов'язує вас надати її вихідний код.

## Торгові марки

Telegram є торговою маркою Telegram FZ-LLC. MTProto є протоколом, розробленим Telegram. Цей проєкт є незалежним і не пов'язаний з Telegram, не схвалений і не спонсорований ним. Усі інші назви та торгові марки є власністю їхніх відповідних власників.

## Теги

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
