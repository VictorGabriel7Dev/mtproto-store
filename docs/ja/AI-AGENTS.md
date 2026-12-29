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

# AI エージェント向け

mtproto-store は、人間だけでなく、スクリプトやエージェントによって駆動されるように作られています。このページは、自動化された呼び出し側のための簡潔なコントラクトです。完全で信頼できる仕様は [CONTRACT.md](../../CONTRACT.md) にあります。

## 一段落で表すコントラクト

すべてのコマンドは、ちょうど 1 つの JSON オブジェクトを stdout に出力し、それ以外は何も出力しません。オブジェクトは常にブール値 `ok` を持ちます。成功時、`ok` は `true` で、そのコマンド固有のフィールドが存在します。失敗時、`ok` は `false` となり、安定したエラーコード `code` と人間向けの `message` が設定され、プロセスは非ゼロで終了します。stdout を JSON として解析し、`ok` で分岐し、人間向けのテキストを決してスクレイピングしないでください。唯一の例外は `download --stdout` です。オブジェクトのバイト列を stdout に書き込み、成功時は JSON を出力せず、エラーオブジェクトは stderr に送ります。

## 安全に駆動する

- 各コマンドを呼び出す前に、[CONTRACT.md](../../CONTRACT.md) を読んで、そのコマンドの正確なフィールドとエラーコードを確認してください。
- `MTPROTO_STORE_STATE` をプライベートなストレージに向けてください：そこにはセッションが保存されており、それはアカウント全体の資格情報です。
- `send-code` のあとに `sign-in` を行う二段階ログインとして扱ってください。その間の短命な状態は、状態ディレクトリの下に置かれます。
- 大きな入力に対して、ツールはオブジェクトを複数のパートとマニフェストに分割するため、呼び出し側は個々のパートではなく、返された単一のハンドルを扱います。
- 暗号文を保存するには `MTPROTO_STORE_AGE_PASSPHRASE`（または受信者）を設定し、鍵を保管してください。それがないとデータは復元できません。
- Telegram のスロットリング時には FLOOD_WAIT のバックオフを想定し、長い操作には余裕のあるタイムアウト（`MTPROTO_STORE_TIMEOUT_SEC`）を与えてください。
- `verify` は、完了すればオブジェクトが破損していても `ok: true` を返します。`verified` も確認してください。

## エージェントとして貢献する

エージェントが作成した変更は歓迎され、人間によるものと同じレビュー基準が適用されます。[CONTRIBUTING.md](../../CONTRIBUTING.md) に従ってください：スコープを狭く保ち、JSON コントラクトを安定に保ち、`gofmt`、`go vet ./...`、`go test ./...`、`python3 scripts/check-sync.py` を実行し、プルリクエストは英語で書いてください。
