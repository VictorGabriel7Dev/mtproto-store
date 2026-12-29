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

# Політика безпеки

## Підтримувані версії

Підтримується лише найновіша випущена версія mtproto-store. Будь ласка, відтворіть проблему на найновішому релізі перед звітуванням.

## Повідомлення про вразливість

Повідомляйте приватно через будь-який з контактів нижче. Будь ласка, не відкривайте публічний тікет щодо проблеми безпеки. Вкажіть версію бінарного файлу, вашу платформу та кроки відтворення.

## Примітки щодо обробки

- Локальний файл сесії є чутливими обліковими даними: будь-хто, хто може його прочитати, керує обліковим записом без жодного пароля чи запиту 2FA. Вважайте витік сесії повною компрометацією облікового запису та виконайте `logout`, щоб її завершити. Якщо у відповіді немає `"revoked": true`, Telegram не підтвердив завершення: завершіть сесію зі списку пристроїв у застосунку Telegram.
- Канали Telegram не мають наскрізного шифрування. Необов'язкове шифрування age захищає корисне навантаження від сервера, але метадані підпису (назва, розміри, мітка, ідентифікатор операції та час вивантаження) не зашифровані. age використовує автентифікацію, тому втручання в збережений шифротекст спричиняє помилку розшифрування, а не неправильний текст. Хеш відкритого тексту в підписі не зберігається.
- Цілісність **незашифрованого** об'єкта спирається на `sha256`, записаний у його підписі, а його може записати будь-хто, хто має право публікувати в каналі. Для передбаченої моделі (приватний канал, який контролюєте лише ви) цього достатньо. Якщо канал спільний, використовуйте шифрування age з парольною фразою та задайте `MTPROTO_STORE_REQUIRE_ENCRYPTION=1`, щоб незашифрований об'єкт, опублікований кимось іншим, було відхилено, і вважайте імена та розміри об'єктів видимими всім учасникам каналу.
- Парольну фразу або ключ, передані через `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY`, може прочитати в середовищі процесу (`/proc/<pid>/environ`) кожен, хто здатний його переглядати. На спільній машині використовуйте `MTPROTO_STORE_AGE_PASSPHRASE_FILE` або файл із ключем. Аргументи команд (`--code`, `--password`, `--token`) так само доступні для читання, поки команда виконується.

## Контакти

- https://victorgabriel.dev
- **Проєкт:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
