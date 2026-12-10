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

- 本地会话文件是一项敏感凭据：任何能读取它的人都能控制该账户，且不会有任何密码或 2FA 提示。请将泄露的会话视为账户的完全失陷，并登出以使其失效。
- Telegram 频道不是端到端加密的。可选的 age 加密保护负载不被服务器读取，但说明文字的元数据（名称、大小）未被加密。

## 联系方式

- https://victorgabriel.dev
- **项目：** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub：** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram：** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord：** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **电子邮件：** contato@victorgabriel.dev
