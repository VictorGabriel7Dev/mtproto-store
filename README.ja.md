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

*Telegram を無制限かつチャンク分割されたオブジェクトストレージとして、ネイティブの MTProto プロトコル経由で、単一の自己完結型 CLI バイナリとして利用。*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** [English](README.md) | [Português](README.pt.md) | [Español](README.es.md) | [Italiano](README.it.md) | [Deutsch](README.de.md) | [Français](README.fr.md) | [Русский](README.ru.md) | [Bahasa Indonesia](README.id.md) | [Türkçe](README.tr.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Svenska](README.sv.md) | [Čeština](README.cs.md) | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | 日本語 | [한국어](README.ko.md) | [فارسی](README.fa.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [ไทย](README.th.md) | [Українська](README.uk.md)

Python も bot API も外部ランタイムも不要。MTProto 経由で Telegram ユーザーアカウントにログインし、任意のファイルをプライベートチャンネルへチャンク分割アップロードとして保存する、単一の静的 Go バイナリです。

## 機能

- Telegram の**ユーザーアカウント**にログインします（電話番号 -> ログインコード -> 任意の 2FA パスワード）。公式の Telegram Desktop クライアントをエミュレートするため、セッションが安定し、他のクライアントとのログアウト競合を回避できます。
- 任意のファイルをプライベートチャンネルに**チャンク分割アップロード**として保存し、bot のサイズ制限を回避します。保存される各ドキュメントの上限は 1999 MiB で、それより大きいファイルは自動的に分割されます。
- 設定可能なサフィックスでタグ付けされた、自分専用のプライベート**ストレージチャンネル**を作成または再利用します。選択するのは、自分のアカウントが作成したチャンネル（または `--channel-id` で固定したチャンネル）だけです。
- **任意のサイズ**のファイルを、マニフェストで束ねた複数のドキュメントに分割するため、1 ファイルあたりの上限が単一のオブジェクトを制限することはありません。パートはダウンロード時に再結合され、整合性が検証されます。
- 保存した **sha256** で整合性を検証します。ダウンロード時に自動でチェックされ、`verify` コマンドはディスクに書き込まずに保存済みオブジェクトを再確認します。
- [age](https://age-encryption.org) による任意の**クライアント側暗号化**（オプトイン、デフォルトは無効）で、ペイロードをサーバーから秘匿します。
- オブジェクトを stdin から直接**ストリーミング**で取り込み（`upload --stdin`）、または stdout へ出力（`download --stdout`）できるため、生成側や利用側はオブジェクト全体をディスクに一時保存せずに、任意の大きさのデータを `tar` 経由でパイプできます（アップロード時は、状態ディレクトリにパートを 1 つずつ保持します）。
- 保存済みの項目を一覧表示し、FLOOD_WAIT スロットリングに耐え、スクリプト処理を容易にするために機械可読な JSON を stdout に出力します（エラー時は非ゼロ終了）。

[`gotd/td`](https://github.com/gotd/td)（純粋な Go による MTProto）を基盤としています。

## インストール

お使いのプラットフォーム向けのビルド済みバイナリを[最新リリース](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest)からダウンロードできます。Linux（arm64、armv7、amd64、386）、macOS（amd64、arm64）、Windows（amd64、arm64）に対応し、各リリースには `SHA256SUMS.txt` も付属します。静的な Linux バイナリは Android でも動作します。あるいはソースからビルドします（下記参照）。

## ビルド

Go 1.26 以降が必要です。

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

`-ldflags="-s -w" -trimpath` はデバッグシンボルと DWARF テーブルを取り除きます（約 23 MB から 16 MB へ）。CGO なしで任意のターゲット向けに静的クロスコンパイルでき、同じ静的 Linux バイナリが Android でも動作します（arm64-v8a、armeabi-v7a、x86_64、x86）：

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### バイナリサイズ

| ビルド | サイズ（1 アーキテクチャ） |
|---|---|
| デフォルト（`go build`） | ~23 MB |
| `-s -w -trimpath` | ~16 MB |
| 上記のうえに `upx --best --lzma` | ~5-6 MB |

MTProto スタック（`gotd/td` に、Telegram Desktop を模倣する TLS カモフラージュ用リゾルバを加えたもの）がサイズの大半を占めます。CI は Linux 向けリリースバイナリを **UPX** で圧縮します。UPX は起動時に自己展開し、オーバーヘッドはごくわずかです。macOS と Windows のバイナリは非圧縮で公開されます。パックされたバイナリを配布したくない場合は、非圧縮の `-s -w` ビルドが代替となります。

## 使い方

すべてのコマンドは、単一の JSON オブジェクトを stdout に出力します（`"ok": true | false`）。ただし `download --stdout` は例外で、オブジェクトそのものを書き出します。

| コマンド | 目的 |
|---|---|
| `send-code --phone <number>` | ログインを開始する。Telegram がログインコードを送信する |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | ログインを完了する |
| `bot-login --token <token>` | ボットとしてログイン（制限あり） |
| `check-auth`（エイリアス `status`） | 認証状態を報告する |
| `init-storage [--title <title>] [--channel-id <id>]` | プライベートストレージチャンネルを作成または再利用する |
| `upload --dir <path> [flags]` | ディレクトリ内のファイルをチャンクに分けてアップロード |
| `upload --stdin --name <name>` | stdin から読み取ったストリームを単一のオブジェクトとしてアップロード |
| `download --ref <id> --out <path> [flags]` | 保存済みのオブジェクトをダウンロードする（再結合され、整合性が検証されます） |
| `download --ref <id> --stdout` | 保存済みのオブジェクトを stdout に書き出す（ペイロードは stdout、エラーは stderr） |
| `verify --ref <id>` | 保存済みオブジェクトの sha256 を、ディスクに書き込まずに再確認する（データの転送は発生します） |
| `delete --ref <id>[,<id>...]` | 保存された項目を1つ以上削除する（分割されたオブジェクトのパートも含む） |
| `list-remote`（エイリアス `list-backups`） | 保存済みの項目を一覧表示する |
| `meta --ref <id>` | ダウンロードせずに1つの項目の保存済みメタデータを表示する |
| `usage` | 保存されているオブジェクト数とバイト数を報告する |
| `version` (aliases `--version`, `-v`) | ビルドのバージョンとコミットを表示する |
| `logout` | Telegram 側のセッションを終了し、ローカルからも削除する |

## 設定（環境変数）

| 変数 | デフォルト | 意味 |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | 状態ディレクトリ（セッション、宛先設定、ログ） |
| `MTPROTO_STORE_TAG` | `MTPS` | このツールのストレージチャンネルを示すサフィックス |
| `MTPROTO_STORE_LABEL` | （なし） | アップロードした各項目のメタデータに `label` として保存される任意の名前（`list-remote` で返されます） |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | my.telegram.org で取得した自分専用の `api_id` |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | 自分専用の `api_hash` |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | パートあたりの最大 MiB。これより大きいファイルは複数のパートとマニフェストに分割されます |
| `MTPROTO_STORE_THREADS` | `4` | 並列転送スレッド数 |
| `MTPROTO_STORE_PART_KB` | `512` | 転送パートのサイズ（KiB 単位） |
| `MTPROTO_STORE_AGE_PASSPHRASE` | （なし） | オプトインの [age](https://age-encryption.org) パスフレーズ（対称方式：暗号化と復号の両方） |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | （なし） | age のパスフレーズを環境変数ではなくファイルから読み取る（`/proc/<pid>/environ` に現れないようにする） |
| `MTPROTO_STORE_AGE_RECIPIENT` | （なし） | 暗号化先の age X25519 公開鍵（非対称方式） |
| `MTPROTO_STORE_AGE_IDENTITY` | （なし） | 復号用の age X25519 秘密鍵、またはそのパス |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | （なし） | `1` に設定すると、暗号化されていないものの保存と復元をすべて拒否する |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | 転送または一覧取得のタイムアウト（秒単位） |

**暗号化に関する注意：** Telegram のチャンネルはエンドツーエンドで暗号化されていません。暗号文を保存するには `MTPROTO_STORE_AGE_PASSPHRASE`（または `MTPROTO_STORE_AGE_PASSPHRASE_FILE`、もしくは受信者）を設定してください。そうすればペイロードはサーバーから秘匿されますが、キャプションのメタデータ（名前、サイズ、ラベル、操作 ID、アップロード日時）はそうではありません。age は認証付きの形式なので、鍵の誤りや改ざんがあると不正なバイト列を返さずに復号が失敗し、平文のハッシュが別途保存されることもありません。パスフレーズや鍵は安全に保管してください：それがないと、暗号化されたオブジェクトは復元できません。

**利用規約に関する注意：** 組み込みのデフォルト値は公式の Telegram Desktop クライアントをエミュレートします。自分自身のデプロイでは、<https://my.telegram.org> で自分専用の `api_id` / `api_hash` を取得して設定し、Telegram の利用規約を確認してください。アカウントをどう利用するかは、あなた自身の責任です。

### セッションと状態

状態ディレクトリは、ツールが実行の合間に保持するすべてを `$MTPROTO_STORE_STATE` の下に保存します：

| パス | 内容 |
|---|---|
| `creds/telegram.session` | 認証済みの**セッション** |
| `dests/telegram.json` | ストレージチャンネルの参照と、アカウントの ID、名前、電話番号 |
| `staging/tg_auth.json` | 短命のログイン状態（`send-code` と `sign-in` の間） |
| `staging/*.mtps` | アップロード用の一時ファイル。アップロードが終わると削除されます |
| `logs/progress-*.json` | 操作ごとの進捗 |

**セッションは機微な資格情報です**：これを読める者は誰でも、パスワードや 2FA の入力なしにアカウントを制御できます。ツールはディレクトリを `0700` で作成し（既存のディレクトリの権限は変更しません）、セッションを `0600` で書き込みますが、本当の保護は `MTPROTO_STORE_STATE` を*どこに*向けるかにかかっています。プライベートなストレージに保管してください。特に Android では、（最初のロック解除前でも読み取れる `/data/adb` などの）**デバイス暗号化（Device-Encrypted）**ストレージよりも、ユーザーの認証後にのみロック解除される（`/data/misc_ce/<user>` 配下などの）**資格情報暗号化（Credential-Encrypted）**ストレージを優先してください。

## クレジット

このツールの中核は、もともと **Ash ([@ash-iir](https://github.com/ash-iir))** によって書かれました。本ツールの基盤となっている、コンパイル済み MTProto ストレージクライアントを設計したのは彼です。オリジナルの成果に対するすべての功績は、その作者に帰します。本リポジトリは、その成果を抽出し、ブランド要素を取り除き、スタンドアロンで再利用可能なツールへと一般化したものです。

## AI エージェント

本プロジェクトは AI およびエージェントによる貢献を歓迎します。本ツールはヘッドレスでスクリプト化が可能です：すべてのコマンドは JSON で応答し（`"ok": true | false`）、[CONTRACT.md](CONTRACT.md) に仕様が定められ、自動化向けの解説は [docs/AI-AGENTS.md](docs/AI-AGENTS.md) にあります。エージェントが作成した変更は、人間によるものと同じレビュー基準が適用されます。[CONTRIBUTING.md](CONTRIBUTING.md) を参照してください。

## ドキュメント

完全なドキュメントは [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki) にあり、1 言語につき 1 ページです。機械可読なコマンドコントラクトは [CONTRACT.md](CONTRACT.md)、バージョン履歴は [CHANGELOG.md](CHANGELOG.md)、報告に関するガイダンスは [SECURITY.md](SECURITY.md) にあります。コマンドコントラクトを除くすべての wiki ページが翻訳されています。ページ上部でお使いの言語を選んでください。

## 関連情報

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop)：実際の Pixel の `build.prop` データを閲覧でき、自動更新されるアーカイブ。

## 連絡先

- https://victorgabriel.dev
- **プロジェクト:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## ライセンス

**AGPL-3.0-or-later**、(C) Ash ([@ash-iir](https://github.com/ash-iir)) およびコントリビューター。[LICENSE](LICENSE) を参照してください。改変版をネットワークサービスとして運用する場合、そのソースを提供する義務が生じます。

## 商標

Telegram は Telegram FZ-LLC の商標です。MTProto は Telegram が開発したプロトコルです。本プロジェクトは独立したものであり、Telegram との提携関係はなく、同社による推奨や後援も受けていません。その他のすべての名称および商標は、それぞれの所有者に帰属します。

## タグ

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
