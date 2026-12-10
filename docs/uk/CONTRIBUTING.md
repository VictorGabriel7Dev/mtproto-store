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

# Внесок у mtproto-store

Дякуємо, що допомагаєте покращувати mtproto-store. Люди та дописувачі у вигляді ШІ чи агентів однаково вітаються й оцінюються за тими самими критеріями рецензування (див. [ШІ-агенти](AI-AGENTS.md)).

## Основні правила

- Перед великою зміною відкрийте тікет (або звʼяжіться через один з контактів нижче), щоб спершу узгодити напрямок.
- Тримайте обсяг вузьким, одне виправлення або одна функція на один пулреквест.
- Дотримуйтеся угод проєкту, тобто ідіоматичний Go (`gofmt`, `go vet` без зауважень), безголовий контракт JSON у [CONTRACT.md](../../CONTRACT.md), короткі коментарі в коді та повний банер ланцюжка контактів у кожному файлі з вихідним кодом.
- Збірки завжди релізні, ніколи не зневаджувальні.
- Переклади мусять зберігати діакритичні знаки (без спрощення до ASCII), а `CHANGELOG.md` залишається лише англійською.

## Надсилання зміни

1. Зробіть форк і гілку від типової гілки (`main`).
2. Внесіть зміну, потім запустіть доступні перевірки, `gofmt`, `go vet ./...`, `go test ./...` та `python3 scripts/check-sync.py`.
3. Опишіть у пулреквесті, що і чому змінено. Повідомлення комітів пишіть англійською.

## Повідомлення про проблему

- Вади: відкрийте тікет із зазначенням вашої платформи, версії бінарного файлу та кроків відтворення.
- Проблеми безпеки: НЕ відкривайте публічний тікет, див. [SECURITY.md](SECURITY.md).

## Контакти

- https://victorgabriel.dev
- **Проєкт:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
