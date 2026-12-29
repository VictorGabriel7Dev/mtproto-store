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

# Для ИИ-агентов

mtproto-store создан для того, чтобы им управляли скрипты и агенты, а не только люди. Эта страница представляет собой краткий контракт для автоматизированного вызывающего. Полная, авторитетная спецификация находится в [CONTRACT.md](../../CONTRACT.md).

## Контракт в одном абзаце

Каждая команда печатает ровно один JSON-объект в stdout и ничего больше. Объект всегда несёт булево значение `ok`. При успехе `ok` равно `true`, и присутствуют поля, специфичные для команды. При неудаче `ok` равно `false`, устанавливаются стабильный код ошибки `code` и человекочитаемое `message`, а процесс завершается с ненулевым кодом. Разбирайте stdout как JSON, ветвитесь по `ok` и никогда не считывайте человекочитаемый текст. Единственное исключение: `download --stdout` записывает байты объекта в stdout, при успехе не печатает JSON, а объект ошибки отправляет в stderr.

## Как управлять им безопасно

- Прочитайте [CONTRACT.md](../../CONTRACT.md), чтобы узнать точные поля и коды ошибок каждой команды, прежде чем её вызывать.
- Направьте `MTPROTO_STORE_STATE` на приватное хранилище: оно содержит сессию, которая является учётными данными с полным доступом к аккаунту.
- Рассматривайте `send-code`, а затем `sign-in` как двухшаговый вход, кратковременное состояние между ними живёт в каталоге состояния.
- Для больших входных данных инструмент разбивает объект на части плюс манифест, так что вызывающий работает с единственным возвращённым дескриптором, а не с отдельными частями.
- Задайте `MTPROTO_STORE_AGE_PASSPHRASE` (или получателя), чтобы хранить шифротекст, и сохраните ключ, без него данные невозможно восстановить.
- Ожидайте отката FLOOD_WAIT при ограничении со стороны Telegram, давайте длительным операциям щедрый тайм-аут (`MTPROTO_STORE_TIMEOUT_SEC`).
- Завершившаяся команда `verify` возвращает `ok: true`, даже если объект повреждён. Проверяйте также `verified`.

## Участие в роли агента

Изменения, созданные агентами, приветствуются и оцениваются по той же планке рецензирования, что и человеческие. Следуйте [CONTRIBUTING.md](../../CONTRIBUTING.md): держите область изменений узкой, сохраняйте стабильность JSON-контракта, запускайте `gofmt`, `go vet ./...`, `go test ./...` и `python3 scripts/check-sync.py`, а пулреквест пишите на английском языке.
