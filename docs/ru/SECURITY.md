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

# Политика безопасности

## Поддерживаемые версии

Поддерживается только последняя выпущенная версия mtproto-store. Пожалуйста, воспроизведите проблему на последнем релизе перед тем, как сообщать о ней.

## Сообщение об уязвимости

Сообщайте приватно по любому из контактов ниже. Пожалуйста, не открывайте публичный issue по проблеме безопасности. Укажите версию бинарника, вашу платформу и шаги воспроизведения.

## Замечания по обращению

- Локальный файл сессии является чувствительными учётными данными: любой, кто может его прочитать, управляет аккаунтом, без запроса пароля или 2FA. Рассматривайте утёкшую сессию как полную компрометацию аккаунта и выполните `logout`, чтобы её завершить. Если в ответе нет `"revoked": true`, Telegram не подтвердил завершение: завершите сессию из списка устройств в приложении Telegram.
- Каналы Telegram не имеют сквозного шифрования. Опциональное шифрование age защищает полезную нагрузку от сервера, но метаданные подписи (имя, размеры, метка, идентификатор операции и время загрузки) не шифруются. age использует аутентификацию, поэтому изменение сохранённого шифротекста приводит к ошибке расшифровки, а не к неверному тексту. Хеш открытого текста в подписи не хранится.
- Целостность **незашифрованного** объекта опирается на `sha256`, записанный в его подписи, а его может записать любой, кто вправе публиковать в канале. Для предусмотренной модели (частный канал, который контролируете только вы) этого достаточно. Если канал доступен другим, используйте шифрование age с парольной фразой и задайте `MTPROTO_STORE_REQUIRE_ENCRYPTION=1`, чтобы незашифрованный объект, опубликованный кем-то другим, был отклонён, и считайте имена и размеры объектов видимыми всем участникам канала.
- Парольную фразу или ключ, переданные через `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY`, может прочитать в окружении процесса (`/proc/<pid>/environ`) любой, кто способен его просматривать. На общей машине используйте `MTPROTO_STORE_AGE_PASSPHRASE_FILE` или файл с ключом. Аргументы команд (`--code`, `--password`, `--token`) так же доступны для чтения, пока команда выполняется.

## Контакты

- https://victorgabriel.dev
- **Проект:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
