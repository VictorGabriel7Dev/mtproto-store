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

# 为 mtproto-store 做贡献

感谢你帮助改进 mtproto-store。人类与 AI 或代理贡献者同样受到欢迎，并遵循相同的审查标准（参见 [AI agents](AI-AGENTS.md)）。

## 基本规则

- 在进行重大更改之前，请先开一个 issue（或联系下方的某个联系人），以便先就方向达成一致。
- 保持范围狭窄：每个 pull request 只做一个修复或一个功能。
- 遵循项目惯例：地道的 Go（`gofmt`、`go vet` 无报错）、[CONTRACT.md](../../CONTRACT.md) 中的无界面 JSON 契约、简短的代码注释，以及每个源文件上的项目横幅（测试文件除外）。
- 构建始终为 release，绝不为 debug。
- 翻译必须保留变音符号（不得折叠为 ASCII），并且 `CHANGELOG.md` 仅保留英文。

## 提交更改

1. 从默认分支（`main`）fork 并创建分支。
2. 进行更改，然后运行可用的检查：`gofmt`、`go vet ./...`、`go test ./...` 和 `python3 scripts/check-sync.py`。
3. 在 pull request 中说明做了什么以及为什么。commit 信息请使用英文。

## 报告问题

- 缺陷：开一个 issue，附上你的平台、二进制版本和复现步骤。
- 安全问题：请勿开公开 issue，参见 [SECURITY.md](SECURITY.md)。

## 联系方式

- https://victorgabriel.dev
- **项目：** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub：** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram：** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord：** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **电子邮件：** contato@victorgabriel.dev
