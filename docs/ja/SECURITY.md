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

# セキュリティポリシー

## サポートされるバージョン

mtproto-store は最新のリリース版のみがサポートされます。報告の前に、最新のリリースで再現してください。

## 脆弱性の報告

下記のいずれかの連絡先から非公開で報告してください。セキュリティの問題については公開の issue を開かないでください。バイナリのバージョン、お使いのプラットフォーム、再現手順を記載してください。

## 取り扱いに関する注意

- ローカルのセッションファイルは機微な認証情報です。それを読める者は誰でも、パスワードや 2FA の入力を求められることなくアカウントを制御できます。漏洩したセッションはアカウントの完全な侵害とみなし、`logout` を実行して終了させてください。応答が `"revoked": true` でない場合、Telegram は終了を確認していません。Telegram アプリのデバイス一覧からそのセッションを終了してください。
- Telegram のチャンネルはエンドツーエンドで暗号化されていません。任意の age 暗号化はペイロードをサーバーから保護しますが、キャプションのメタデータ（名前、サイズ、ラベル、操作 ID、アップロード日時）は暗号化されません。age は認証付きなので、保存された暗号文が改ざんされると、誤った平文を返さずに復号が失敗します。キャプションに平文のハッシュは保存されません。
- **暗号化されていない**オブジェクトの完全性は、キャプションに記録された `sha256` に依存しますが、これはチャンネルに投稿できる人なら誰でも書き込めます。想定する使い方（自分だけが管理する非公開チャンネル）では十分です。チャンネルを他者と共有する場合は、パスフレーズによる age 暗号化を使い、`MTPROTO_STORE_REQUIRE_ENCRYPTION=1` を設定して、他人が投稿した暗号化されていないオブジェクトを拒否するようにしてください。また、オブジェクトの名前とサイズはすべてのチャンネルメンバーに見えるものと考えてください。
- `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY` で渡したパスフレーズや秘密鍵は、プロセスを調べられる人ならプロセス環境（`/proc/<pid>/environ`）から読み取れます。共有ホストでは `MTPROTO_STORE_AGE_PASSPHRASE_FILE` または鍵ファイルを使用してください。コマンドの引数（`--code`、`--password`、`--token`）も、コマンドの実行中は同じように読み取れます。

## 連絡先

- https://victorgabriel.dev
- **プロジェクト：** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub：** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram：** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord：** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **メール：** contato@victorgabriel.dev
