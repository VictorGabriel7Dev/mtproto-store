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

# Для AI-агентів

mtproto-store створено так, щоб ним керували скрипти та агенти, а не лише люди. Ця сторінка є коротким контрактом для автоматизованого викликача. Повною авторитетною специфікацією є [CONTRACT.md](../../CONTRACT.md).

## Контракт в одному абзаці

Кожна команда друкує рівно один об'єкт JSON у stdout і більше нічого. Об'єкт завжди несе булеве `ok`. У разі успіху `ok` дорівнює `true` і присутні поля, специфічні для команди. У разі невдачі `ok` дорівнює `false`, встановлюються стабільний код помилки `code` і людиночитане `message`, а процес завершується з ненульовим кодом. Парсіть stdout як JSON, розгалужуйтесь за `ok` і ніколи не вишкрібайте людиночитаний текст. Єдиний виняток: `download --stdout` записує байти об'єкта в stdout, у разі успіху не друкує JSON, а об'єкт помилки надсилає в stderr.

## Безпечне керування ним

- Перед викликом команди прочитайте [CONTRACT.md](../../CONTRACT.md), щоб дізнатися точні поля та коди помилок кожної команди.
- Спрямуйте `MTPROTO_STORE_STATE` на приватне сховище: воно містить сесію, яка є обліковими даними повного доступу до акаунта.
- Трактуйте `send-code`, а потім `sign-in` як двоетапний вхід, короткочасний стан живе під каталогом стану між ними.
- Для великих вхідних даних інструмент розбиває об'єкт на частини плюс маніфест, тож викликач працює з єдиним поверненим дескриптором, а не з окремими частинами.
- Задайте `MTPROTO_STORE_AGE_PASSPHRASE` (або отримувача), щоб зберігати шифротекст, і зберігайте ключ, без нього дані неможливо відновити.
- Очікуйте відступ FLOOD_WAIT при обмеженні з боку Telegram, давайте тривалим операціям щедрий тайм-аут (`MTPROTO_STORE_TIMEOUT_SEC`).
- Завершена команда `verify` повертає `ok: true`, навіть якщо об'єкт пошкоджено. Перевіряйте також `verified`.

## Внесок як агента

Зміни, написані агентами, вітаються і тримаються того самого рівня перевірки, що й людські. Дотримуйтесь [CONTRIBUTING.md](../../CONTRIBUTING.md): тримайте обсяг вузьким, тримайте контракт JSON стабільним, запускайте `gofmt`, `go vet ./...`, `go test ./...` і `python3 scripts/check-sync.py`, а запит на злиття (pull request) пишіть англійською.
