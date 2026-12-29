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

# mtproto-store への貢献

mtproto-store の改善にご協力いただきありがとうございます。人間の貢献者も AI やエージェントの貢献者も等しく歓迎され、同じレビュー基準が適用されます（[AI agents](AI-AGENTS.md) を参照）。

## 基本ルール

- 大きな変更の前には、まず方向性を合意できるよう、issue を開いて（または下記の連絡先に連絡して）ください。
- 範囲は狭く保ってください。1 つの pull request につき修正または機能は 1 つです。
- プロジェクトの慣習に従ってください。慣用的な Go（`gofmt`、`go vet` がクリーン）、[CONTRACT.md](../../CONTRACT.md) にあるヘッドレスな JSON コントラクト、短いコードコメント、そしてすべてのソースファイル（テストを除く）に付けるプロジェクトのバナーです。
- ビルドは常に release であり、決して debug ではありません。
- 翻訳は発音区別符号を保持しなければならず（ASCII への簡略化は不可）、`CHANGELOG.md` は英語のみとします。

## 変更の提出

1. デフォルトブランチ（`main`）から fork してブランチを作成します。
2. 変更を行い、その後、利用可能なチェックを実行します。`gofmt`、`go vet ./...`、`go test ./...`、そして `python3 scripts/check-sync.py` です。
3. pull request で何をなぜ行ったかを説明してください。コミットメッセージは英語で記述してください。

## 問題の報告

- バグ：お使いのプラットフォーム、バイナリのバージョン、再現手順を添えて issue を開いてください。
- セキュリティの問題：公開の issue は開かないでください。[SECURITY.md](SECURITY.md) を参照してください。

## 連絡先

- https://victorgabriel.dev
- **プロジェクト：** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub：** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram：** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord：** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **メール：** contato@victorgabriel.dev
