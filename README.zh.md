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

# mtproto-store

*把 Telegram 当作无限、分块的对象存储，通过原生 MTProto 协议，以单个自包含的 CLI 二进制文件实现。*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** [English](README.md) | [Português](README.pt.md) | [Español](README.es.md) | [Italiano](README.it.md) | [Deutsch](README.de.md) | [Français](README.fr.md) | [Русский](README.ru.md) | [Bahasa Indonesia](README.id.md) | [Türkçe](README.tr.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Svenska](README.sv.md) | [Čeština](README.cs.md) | [Tiếng Việt](README.vi.md) | 中文 | [日本語](README.ja.md) | [한국어](README.ko.md) | [فارسی](README.fa.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [ไทย](README.th.md) | [Українська](README.uk.md)

无需 Python，无需 bot API，无需外部运行时。单个静态 Go 二进制文件，通过 MTProto 登录 Telegram 用户账户，并以分块上传的方式将任意文件存储在私有频道中。

## 功能

- 登录 Telegram **用户账户**（手机号 -> 登录验证码 -> 可选的两步验证密码），模拟官方 Telegram Desktop 客户端，从而保持会话稳定，并避免与其他客户端发生登出冲突。
- 以**分块上传**的方式将任意文件存储在私有频道中，绕过 bot 的大小限制。每个存储的文档最多容纳 1999 MiB，更大的文件会自动拆分。
- 创建或复用自己的私有**存储频道**，并用可配置的后缀标记，且只会选用由你的账户创建的频道（或你用 `--channel-id` 指定的频道）。
- 将**任意大小**的文件拆分到由清单关联的多个文档中，因此单文件上限绝不会限制单个对象，各分块在下载时重新组装并校验完整性。
- 使用已存储的 **sha256** 校验完整性，下载时自动校验，并且 `verify` 命令可重新校验已存储的对象，而无需将其写入磁盘。
- 可选的基于 [age](https://age-encryption.org) 的**客户端加密**（可选启用，默认关闭），使载荷对服务器保持私密。
- 直接从 stdin **流式**写入对象（`upload --stdin`），或将对象流式输出到 stdout（`download --stdout`），使生产者或消费者可以通过 `tar` 管道传输任意大小的数据，而无需先将整个对象暂存到磁盘（上传时，状态目录中每次只保留一个分块）。
- 列出已存储的项目，抵御 FLOOD_WAIT 限流，并在 stdout 上打印机器可读的 JSON（出错时以非零状态退出），便于脚本处理。

基于 [`gotd/td`](https://github.com/gotd/td)（纯 Go 实现的 MTProto）构建。

## 安装

从[最新发行版](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest)下载适用于你平台的预构建二进制文件，支持 Linux（arm64、armv7、amd64、386）、macOS（amd64、arm64）和 Windows（amd64、arm64），每个发行版还附带 `SHA256SUMS.txt`。静态 Linux 二进制文件也可在 Android 上运行。或从源码构建（见下文）。

## 构建

需要 Go 1.26 或更高版本。

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

`-ldflags="-s -w" -trimpath` 会剥离调试符号和 DWARF 表（约 23 MB 降至 16 MB）。它可以为任意目标进行静态交叉编译（无需 CGO），并且同一个静态 Linux 二进制文件可在 Android 上运行（arm64-v8a、armeabi-v7a、x86_64、x86）：

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### 二进制文件大小

| 构建 | 大小（单一架构） |
|---|---|
| 默认（`go build`） | ~23 MB |
| `-s -w -trimpath` | ~16 MB |
| 上述构建，再经 `upx --best --lzma` | ~5-6 MB |

MTProto 栈（`gotd/td` 加上一个模拟 Telegram Desktop 的 TLS 伪装解析器）占了体积的大部分。CI 使用 **UPX** 压缩 Linux 发行版二进制文件，UPX 在启动时自解压，开销可忽略。macOS 和 Windows 二进制文件以未压缩形式发布。如果你不愿分发打包过的二进制文件，未压缩的 `-s -w` 构建是备选方案。

## 用法

每条命令都会向 stdout 打印一个 JSON 对象（`"ok": true | false`），但 `download --stdout` 除外，它写出的是对象本身。

| 命令 | 用途 |
|---|---|
| `send-code --phone <number>` | 开始登录，Telegram 发送登录验证码 |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | 完成登录 |
| `bot-login --token <token>` | 以机器人身份登录（受限） |
| `check-auth`（别名 `status`） | 报告认证状态 |
| `init-storage [--title <title>] [--channel-id <id>]` | 创建或复用私有存储频道 |
| `upload --dir <path> [flags]` | 将目录中的文件分块上传 |
| `upload --stdin --name <name>` | 将从 stdin 读取的流作为单个对象上传 |
| `download --ref <id> --out <path> [flags]` | 下载已存储的对象（重新组装并经过完整性校验） |
| `download --ref <id> --stdout` | 将已存储的对象写入 stdout（载荷到 stdout，错误到 stderr） |
| `verify --ref <id>` | 重新校验已存储对象的 sha256，不写入磁盘（数据仍会被传输） |
| `delete --ref <id>[,<id>...]` | 删除一个或多个已存储的项目（包括分块对象的各个分块） |
| `list-remote`（别名 `list-backups`） | 列出已存储的项目 |
| `meta --ref <id>` | 不下载即显示某个项目的已存储元数据 |
| `usage` | 报告已存储的对象数量和字节数 |
| `version` (aliases `--version`, `-v`) | 打印构建版本和提交 |
| `logout` | 在 Telegram 上结束会话，并删除本地会话 |

## 配置（环境变量）

| 变量 | 默认值 | 含义 |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | 状态目录（会话、目标配置、日志） |
| `MTPROTO_STORE_TAG` | `MTPS` | 标记本工具存储频道的后缀 |
| `MTPROTO_STORE_LABEL` | （无） | 可选名称，以 `label` 保存在每个上传项目的元数据中（由 `list-remote` 返回） |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | 你自己的 `api_id`，来自 my.telegram.org |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | 你自己的 `api_hash` |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | 每个分块的最大 MiB，更大的文件会被拆分为多个分块加一个清单 |
| `MTPROTO_STORE_THREADS` | `4` | 并行传输线程数 |
| `MTPROTO_STORE_PART_KB` | `512` | 传输分片大小（以 KiB 为单位） |
| `MTPROTO_STORE_AGE_PASSPHRASE` | （无） | 可选启用的 [age](https://age-encryption.org) 口令（对称：加密与解密） |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | （无） | 从文件而非环境变量读取 age 口令（避免其出现在 `/proc/<pid>/environ` 中） |
| `MTPROTO_STORE_AGE_RECIPIENT` | （无） | 用于加密的 age X25519 公钥（非对称） |
| `MTPROTO_STORE_AGE_IDENTITY` | （无） | 用于解密的 age X25519 私钥，或其路径 |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | （无） | 设为 `1` 时，拒绝存储或恢复任何未加密的内容 |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | 单次传输或列表操作的超时（以秒为单位） |

**加密说明：** Telegram 频道并非端到端加密。设置 `MTPROTO_STORE_AGE_PASSPHRASE`（或 `MTPROTO_STORE_AGE_PASSPHRASE_FILE`，或一个接收者）即可存储密文，此时载荷对服务器保持私密，但说明文字元数据（名称、大小、标签、操作 ID 和上传时间）并不私密。age 是一种带认证的格式，因此密钥错误或任何篡改都会导致解密失败，而不会产生错误的字节，并且不会另外存储明文摘要。请妥善保管口令或密钥：没有它，加密的对象将无法恢复。

**服务条款说明：** 内置默认值模拟官方 Telegram Desktop 客户端。对于你自己的部署，请在 <https://my.telegram.org> 获取并设置你自己的 `api_id` / `api_hash`，并查阅 Telegram 的服务条款。你需要为如何使用自己的账户负责。

### 会话与状态

状态目录保存了本工具在多次运行之间保留的一切内容，位于 `$MTPROTO_STORE_STATE` 下：

| 路径 | 内容 |
|---|---|
| `creds/telegram.session` | 已认证的**会话** |
| `dests/telegram.json` | 存储频道引用，以及账户的 ID、名称和电话号码 |
| `staging/tg_auth.json` | 短暂的登录状态（介于 `send-code` 与 `sign-in` 之间） |
| `staging/*.mtps` | 临时上传文件，上传结束时删除 |
| `logs/progress-*.json` | 每次操作的进度 |

**会话是一项敏感凭据**：任何能读取它的人都能控制该账户，无需密码或两步验证提示。本工具以 `0700` 创建目录（已存在的目录保留其原有权限），以 `0600` 写入会话，但真正的保护在于你把 `MTPROTO_STORE_STATE` *指向哪里*。请将其保存在私有存储上。特别是在 Android 上，相比**设备加密（Device-Encrypted）**存储（例如 `/data/adb`，在首次解锁前即可读取），应优先选择**凭据加密（Credential-Encrypted）**存储（例如 `/data/misc_ce/<user>` 下），后者只有在用户认证之后才会解锁。

## 鸣谢

本工具的核心最初由 **Ash ([@ash-iir](https://github.com/ash-iir))** 编写，他设计了它所基于的编译型 MTProto 存储客户端。原始作品的全部功劳归于其作者。本仓库将该作品提取、去品牌化并泛化为一个独立、可复用的工具。

## AI 代理

本项目欢迎 AI 和代理贡献者。本工具无界面且可脚本化：每条命令都以 JSON 作答（`"ok": true | false`），在 [CONTRACT.md](CONTRACT.md) 中有规范说明，并在 [docs/AI-AGENTS.md](docs/AI-AGENTS.md) 中针对自动化进行了讲解。由代理编写的更改与人工更改遵循相同的审查标准，参见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 文档

完整文档位于 [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki)，每种语言一个页面。机器可读的命令契约在 [CONTRACT.md](CONTRACT.md)，版本历史在 [CHANGELOG.md](CHANGELOG.md)，报告指南在 [SECURITY.md](SECURITY.md)。除命令契约外，每个 wiki 页面都有翻译，请在页面顶部选择你的语言。

## 另见

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop)：一个可浏览、自动更新的真实 Pixel `build.prop` 数据存档。

## 联系方式

- https://victorgabriel.dev
- **项目：** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## 许可证

**AGPL-3.0-or-later**，(C) Ash ([@ash-iir](https://github.com/ash-iir)) 及贡献者。参见 [LICENSE](LICENSE)。以网络服务方式运行修改后的版本，会使你有义务提供其源代码。

## 商标

Telegram 是 Telegram FZ-LLC 的商标。MTProto 是由 Telegram 开发的协议。本项目是独立的，与 Telegram 没有从属关系，未获其认可，也未受其赞助。所有其他名称和商标均为其各自所有者的财产。

## 标签

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
