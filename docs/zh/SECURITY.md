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

# 安全策略

## 受支持的版本

仅支持 mtproto-store 的最新发布版本。报告前请在最新发布版上复现。

## 报告漏洞

请通过下方任一联系方式私下报告。请勿为安全问题开公开 issue。请附上二进制版本、你的平台和复现步骤。

## 处理说明

- 本地会话文件是一项敏感凭据：任何能读取它的人都能控制该账户，且不会有任何密码或 2FA 提示。请将泄露的会话视为账户的完全失陷，并运行 `logout` 将其结束。如果返回的不是 `"revoked": true`，说明 Telegram 未确认该操作：请在 Telegram 应用的设备列表中结束该会话。
- Telegram 频道不是端到端加密的。可选的 age 加密保护负载不被服务器读取，但说明文字的元数据（名称、大小、标签、操作 ID 和上传时间）未被加密。age 带有认证，因此篡改已存储的密文会导致解密失败，而不会得到错误的明文。说明文字中不存储任何明文摘要。
- **未加密**对象的完整性依赖于其说明文字中记录的 `sha256`，而任何能在频道中发帖的人都可以写入该值。这对于预期的使用方式（只有您控制的私密频道）是可靠的。如果频道与他人共享，请使用带口令的 age 加密，并设置 `MTPROTO_STORE_REQUIRE_ENCRYPTION=1`，这样他人发布的未加密对象会被拒绝，同时将对象的名称和大小视为对所有频道成员可见。
- 通过 `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY` 传入的口令或身份，任何能够检查该进程的人都可以从进程环境（`/proc/<pid>/environ`）中读取。在共享主机上，请优先使用 `MTPROTO_STORE_AGE_PASSPHRASE_FILE` 或身份文件。命令参数（`--code`、`--password`、`--token`）在命令运行期间同样可以被读取。

## 联系方式

- https://victorgabriel.dev
- **项目：** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub：** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram：** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord：** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **电子邮件：** contato@victorgabriel.dev
