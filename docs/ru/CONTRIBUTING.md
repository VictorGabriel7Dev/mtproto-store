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

# Вклад в mtproto-store

Спасибо за помощь в улучшении mtproto-store. Люди и участники в виде ИИ или агентов одинаково приветствуются и оцениваются по той же планке рецензирования (см. [AI agents](AI-AGENTS.md)).

## Основные правила

- Откройте issue (или свяжитесь по одному из контактов ниже) перед крупным изменением, чтобы сначала согласовать направление.
- Держите область изменений узкой: одно исправление или одна функция на пулреквест.
- Соблюдайте принятые в проекте соглашения: идиоматичный Go (чистый `gofmt`, `go vet`), безголовый JSON-контракт в [CONTRACT.md](../../CONTRACT.md), короткие комментарии в коде и полный баннер цепочки контактов в каждом исходном файле.
- Сборки всегда релизные, никогда не отладочные.
- Переводы обязаны сохранять диакритику (без сведения к ASCII), а `CHANGELOG.md` остаётся только на английском языке.

## Отправка изменения

1. Сделайте форк и ответвитесь от ветки по умолчанию (`main`).
2. Внесите изменение, затем запустите доступные проверки: `gofmt`, `go vet ./...`, `go test ./...` и `python3 scripts/check-sync.py`.
3. Опишите, что и почему, в пулреквесте. Сообщения коммитов держите на английском языке.

## Сообщение о проблеме

- Ошибки: откройте issue с указанием вашей платформы, версии бинарника и шагов воспроизведения.
- Проблемы безопасности: НЕ открывайте публичный issue, см. [SECURITY.md](SECURITY.md).

## Контакты

- https://victorgabriel.dev
- **Проект:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
