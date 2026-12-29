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

# 面向 AI 代理

mtproto-store 的设计目标是由脚本和代理驱动，而不仅仅是人类。本页是面向自动化调用方的快速契约。完整、权威的规范见 [CONTRACT.md](../../CONTRACT.md)。

## 一段话讲清契约

每条命令都只向 stdout 打印一个 JSON 对象，别无其他。该对象始终携带一个布尔值 `ok`。成功时 `ok` 为 `true`，并包含该命令特有的字段。失败时 `ok` 为 `false`，会设置一个稳定的错误代码 `code` 和一条面向人类的 `message`，且进程以非零状态退出。请将 stdout 作为 JSON 解析，依据 `ok` 分支处理，绝不要抓取面向人类的文本。唯一的例外是 `download --stdout`：它将对象的字节写入 stdout，成功时不打印 JSON，并将错误对象发送到 stderr。

## 安全地驱动它

- 在调用任何命令之前，请阅读 [CONTRACT.md](../../CONTRACT.md)，了解每条命令的确切字段和错误代码。
- 将 `MTPROTO_STORE_STATE` 指向私有存储：它保存着会话，而会话是一项可完全访问账户的凭据。
- 把 `send-code` 然后 `sign-in` 视为两步登录，二者之间短暂的状态存放在状态目录下。
- 对于大输入，本工具会将一个对象拆分为多个分块加一个清单，因此调用方处理的是返回的单个句柄，而不是各个分块。
- 设置 `MTPROTO_STORE_AGE_PASSPHRASE`（或一个接收者）以存储密文，并妥善保管密钥，没有它数据无法恢复。
- 当 Telegram 限流时，请预期 FLOOD_WAIT 退避，为耗时较长的操作设置宽裕的超时（`MTPROTO_STORE_TIMEOUT_SEC`）。
- `verify` 执行完毕后，即使对象已损坏，也会返回 `ok: true`。请同时检查 `verified`。

## 作为代理参与贡献

欢迎由代理编写的更改，它们与人工更改遵循相同的审查标准。请遵循 [CONTRIBUTING.md](../../CONTRIBUTING.md)：保持范围狭窄，保持 JSON 契约稳定，运行 `gofmt`、`go vet ./...`、`go test ./...` 和 `python3 scripts/check-sync.py`，并用英文撰写拉取请求。
