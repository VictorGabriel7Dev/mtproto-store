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

# Integration contract

`mtproto-store` is built to be driven by other programs and agents. This document is the stable machine contract: every command, its flags, the JSON it prints, and the error codes. English only (it describes literal identifiers).

## General shape

- One subcommand per invocation: `mtproto-store <command> [flags]`.
- Every command prints **exactly one JSON object** to **stdout**, always with a boolean `ok`. The sole exception is `download --stdout`, whose stdout is the object's raw bytes; there the JSON error (on failure) goes to stderr.
- On failure the object is `{ "ok": false, "code": "ERR_...", "message": "<human text>" }`. On success `ok` is `true` and the command-specific fields below are present. Exit code 1 accompanies every `ok:false`.
- Logs and diagnostics, if any, go to **stderr**; stdout is reserved for the single JSON result (or, for `download --stdout`, the payload), so a caller can parse stdout directly.
- Flags accept both `--flag value` and `--flag=value` (and the single-dash `-flag` forms). An unknown flag, a flag without its value or an extra argument fails with `ERR_INVALID_ARGS`. There is no `--help`.
- `--dest` takes a channel id (`-100…`) to use that channel instead of the saved one. If the account cannot see it, the command fails. Any other value, like the default `telegram`, means the saved channel.
- A number in the environment that cannot be parsed is ignored and the default applies.
- State (session, destination config, staging, progress) lives under `$MTPROTO_STORE_STATE` (see README). The default is `.mtproto-store` in the user's home directory, on Windows `%USERPROFILE%`. The `0600` and `0700` permissions do not apply there, so rely on the profile's own access control.

## Commands

### `send-code --phone <number>`
Begins login; Telegram sends the login code to the account. Writes short-lived staging state.
- **Success:** `{ "ok": true, "phone": "<normalized>", "phone_code_hash": "<hash>" }`
- **Already logged in:** `{ "ok": true, "phone": "<normalized>", "already_authorized": true }` (the session is already authenticated; no code is sent, and `sign-in` can be skipped)
- If the current session cannot be checked, no code is requested (a new login would end an active session) and the command fails with `ERR_CLIENT`.
- **Errors:** `ERR_INVALID_ARGS`, `ERR_INVALID_PHONE`, `ERR_SEND_CODE`, `ERR_CLIENT`

### `sign-in --phone <number> --code <code> [--password <2fa>]`
Completes login with the received code (and 2FA password if the account has one).
- **Success:** `{ "ok": true, "user": {…}, "channel": {…}|null }`
- **Errors:** `ERR_INVALID_ARGS`, `2FA_REQUIRED` (the account has 2FA; re-run with the same `--code` plus `--password`), `ERR_SIGN_IN`, `ERR_CLIENT`

### `bot-login --token <bot_token>`
Authenticates as a **bot** instead of a user account. **Limited mode:** a bot cannot create or discover channels and cannot read history, so bot mode only works against a channel that a user account already set up (saved in the destination config) and to which the bot has been added as an admin. `list-remote`, `usage` and channel creation do not work. The saved channel reference belongs to the account that created it, so Telegram may refuse it to the bot.
- **Success:** `{ "ok": true, "is_auth": true, "bot": true, "user": { "id": <int>, "first_name": "…", "username": "…" } }`
- **Errors:** `ERR_INVALID_ARGS`, `ERR_SIGN_IN`, `ERR_CLIENT`

### `check-auth` (alias `status`)
Reports whether a usable, authenticated session exists. **The authentication gate is the `is_auth` boolean, not the presence of `user`.**
- **Not authenticated:** `{ "ok": true, "is_auth": false }` (no `user` / `channel` fields)
- **Authenticated:** `{ "ok": true, "is_auth": true, "user": { "id": <int>, "first_name": "…", "username": "…", "phone": "…" }, "channel": { "id": "-100…", "title": "…" } | null }`
- `channel` is the saved one, if there is any. It is only looked up by its tag when none is saved.
- **Errors:** `ERR_CLIENT` (also when the server cannot be reached: that is never reported as `is_auth: false`)

> The `user` object is `{ id, first_name, username, phone }` wherever it appears (here and in `sign-in`). Only `check-auth` carries `is_auth`; a successful `sign-in` implies authentication.

### `init-storage [--title <title>] [--channel-id <id>]`
Resolves the private storage channel, in this order: (1) `--channel-id` pins a specific channel by its id; (2) the saved destination config is reused if its channel still exists (robust to the channel being **renamed**, which a title scan would miss); (3) a channel created by this account whose title ends in the storage tag is reused; (4) otherwise a new channel is created (randomized name, or `--title`, which gets the tag appended). `--title` is ignored when a channel is reused. If a lookup fails the command fails with `ERR_INIT_STORAGE` and creates nothing. Idempotent and safe to call on every startup.
- **Success (reused):** `{ "ok": true, "channel": { "id": "-100…", "title": "…" }, "reused": true }`
- **Success (created):** `{ "ok": true, "channel": { "id": "-100…", "title": "…" }, "created": true }`
- **Errors:** `ERR_INVALID_ARGS`, `ERR_NOT_AUTH`, `ERR_INIT_STORAGE`, `ERR_CLIENT`

### `upload --dir <path> [--dest telegram] [--opid <id>]`
Uploads every file in the directory `<path>`, in name order, as chunked documents into the storage channel. Subdirectories are ignored. `--opid`, if given, makes the command write progress to `logs/progress-<opid>.json` (`opid`, `percent`, `phase`, `item`, `done`), so a host can poll a long transfer. It names a file, so it cannot contain a path. The file stays after the command ends, and `done` only turns `true` on success.
If `MTPROTO_STORE_LABEL` is set, its value is stored as `label` in each uploaded item's caption metadata (the `meta` that `list-remote` returns), so a host can attach a human-readable name (up to 128 characters) without putting it in the file name. Unset: no `label` key, exactly as before.
A file larger than the per-file ceiling (`MTPROTO_STORE_CHUNK_MB`, default 1900 MiB) is split into part documents plus a manifest document; the manifest's `message_id` is the handle, and its `uploaded` entry carries `"parts": <int>`. Optional client-side encryption is opt-in (off by default, byte-identical): set `MTPROTO_STORE_AGE_PASSPHRASE` (symmetric, or `MTPROTO_STORE_AGE_PASSPHRASE_FILE` to read it from a file) or `MTPROTO_STORE_AGE_RECIPIENT` (age X25519 public key) to store ciphertext. Once any of them is set, a key that cannot be used (a missing or empty passphrase file, a malformed recipient) fails with `ERR_ENCRYPT` and nothing is stored unencrypted. A passphrase takes precedence over a recipient. With `MTPROTO_STORE_REQUIRE_ENCRYPTION=1` an upload without any of them also fails with `ERR_ENCRYPT`, which covers a passphrase variable that turned out empty. The ciphertext of each file is written to the state directory first, so it needs that much free space. The caption records `encrypted:true` and the plaintext size (`plain_size`). No plaintext digest is stored (age is authenticated, so decryption fails closed on tampering; a cleartext plaintext hash would be a confirmation oracle). `size` is the stored (ciphertext, when encrypted) byte count. See README for the full environment table.
- **Success:** `{ "ok": true, "uploaded": [ { "name": "<file>", "size": <bytes>, "sha256": "<hex>", "message_id": <int>, "encrypted": <bool>, "parts"?: <int> }, … ], "skipped"?: [ "<name>", … ] }`. `skipped` names the entries that are not files (dangling links, FIFOs, sockets, devices). A directory without any file fails with `ERR_NO_FILES`.
- **File changed meanwhile:** a file modified while it is being uploaded fails with `ERR_UPLOAD` and is not stored, since what was sent no longer matches its sha256.
- **Empty file:** Telegram does not store a zero-byte document. Without encryption, a directory holding one is refused with `ERR_UPLOAD` before anything is sent (the same goes for an empty stdin in the streaming variant). With encryption on the ciphertext is never empty, so it uploads.
- **Partial failure:** `{ "ok": false, "code": "ERR_UPLOAD"|"ERR_ENCRYPT", "message": "…", "uploaded": [ … ] }` carries the items that already landed, so a host can reconcile the partial batch.
- **Errors:** `ERR_INVALID_ARGS`, `ERR_NO_FILES`, `ERR_NOT_AUTH`, `ERR_ENCRYPT`, `ERR_UPLOAD`, `ERR_CLIENT`

### `upload --stdin --name <name> [--dest telegram] [--opid <id>]`
Streaming variant: stores whatever arrives on **stdin** as a single object, so a producer can pipe an arbitrarily large stream in without staging the whole thing on disk (one part at a time is kept in the state directory, up to `MTPROTO_STORE_CHUNK_MB`; e.g. `tar -c . | mtproto-store upload --stdin --name backup.tar`). The stream is chunked at `MTPROTO_STORE_CHUNK_MB` into a manifest plus part documents, the same on-wire shape as a split file (even when it fits in one part), so `download`/`verify`/`delete` treat it identically. `--stdin` and `--dir` are mutually exclusive, and `--name` is required. Encryption (as above) is honored by piping stdin through age before chunking.
- **Success:** `{ "ok": true, "message_id": <int>, "name": "<name>", "size": <bytes>, "parts": <int>, "encrypted": <bool> }` (`message_id` is the manifest handle; `size` is the stored byte count)
- **Errors:** `ERR_INVALID_ARGS`, `ERR_NOT_AUTH`, `ERR_ENCRYPT`, `ERR_UPLOAD`, `ERR_CLIENT`

### `download --ref <message_id> --out <path> [--dest telegram] [--opid <id>]`
Downloads a stored document (identified by its `message_id`, as returned by `list-remote`/`upload`) to `--out`, replacing an existing file and creating missing parent directories. A directory or special file there is refused. The download is atomic: bytes land in a unique temp file and are renamed onto `--out` only after the transfer completes, and when the caption carries a `sha256` it is verified before the file is published (a mismatch fails with `ERR_VERIFY` and leaves no file). A manifest ref reassembles its parts, verifying each part and the whole. An encrypted object is decrypted onto `--out` (needs `MTPROTO_STORE_AGE_PASSPHRASE`, `MTPROTO_STORE_AGE_PASSPHRASE_FILE` or `MTPROTO_STORE_AGE_IDENTITY`, and room for both copies next to `--out`). Without a usable key it fails before the transfer. age authenticates the ciphertext, so a wrong key or any tampering fails with `ERR_DECRYPT`. With `MTPROTO_STORE_REQUIRE_ENCRYPTION=1`, an object that is not encrypted is refused with `ERR_DECRYPT`. Output files and the temps are created `0600`.
- **Success:** `{ "ok": true, "file": "<out path>", "size": <bytes>, "verified": <bool>, "sha256": "<hex>", "decrypted"?: <bool>, "parts"?: <int> }`. `size` and `sha256` describe the stored bytes, so for an encrypted object they differ from the output file (its size is `meta.plain_size`). `sha256` is `""` when none was stored.
- **Errors:** `ERR_INVALID_ARGS`, `ERR_INVALID_REF`, `ERR_NOT_AUTH`, `ERR_DOWNLOAD`, `ERR_VERIFY`, `ERR_DECRYPT`, `ERR_CLIENT`

### `download --ref <message_id> --stdout [--dest telegram] [--opid <id>]`
Streaming variant: writes the stored object straight to **stdout** (reassembling and decrypting on the fly, no temp file), so a consumer can pipe it into `tar`/extract without staging it on disk. `--stdout` and `--out` are mutually exclusive. Because stdout carries the payload, this mode is the one exception to the stdout-is-JSON rule: **on success it writes raw bytes and prints no JSON**, and on failure the JSON error object goes to **stderr** with a non-zero exit. Part and whole-object sha256 are verified as the stream is produced; a late mismatch surfaces after some bytes have already been written, so a non-zero exit means "discard what you read".
- **Success:** the object's bytes on stdout, exit 0, no JSON.
- **Errors (on stderr, non-zero exit):** `ERR_INVALID_ARGS`, `ERR_INVALID_REF`, `ERR_NOT_AUTH`, `ERR_DOWNLOAD`, `ERR_VERIFY`, `ERR_DECRYPT`, `ERR_CLIENT`

### `verify --ref <message_id> [--dest telegram]`
Streams a stored document into a hasher and compares the result with the `sha256` recorded in its caption, without writing the file to disk. Detects corruption or tampering of a stored object. A manifest ref reassembles and re-hashes its parts and the whole; its result adds `"parts": <int>`.
- **Success:** `{ "ok": true, "verified": <bool>, "sha256": "<hex>", "expected": "<hex>", "size": <bytes>, "parts"?: <int> }` 
- **A mismatch is not an error:** it returns `ok: true`, `verified: false` and exit code 0, so always check `verified`. Without a stored sha256 the result is also `verified: false`, with a `message` and no `sha256` or `expected`. `ERR_VERIFY` means that the check could not be completed.
- **Errors:** `ERR_INVALID_ARGS`, `ERR_INVALID_REF`, `ERR_NOT_AUTH`, `ERR_VERIFY`, `ERR_CLIENT`

### `delete --ref <message_id>[,<id>...] [--dest telegram]`
Deletes one or more stored items by `message_id` (comma-separated for a batch, e.g. `--ref 2,5,7`).
- **Success:** `{ "ok": true, "deleted": [ <int>, … ], "affected": <int> }` (`deleted` echoes the requested ids; `affected` is how many messages the server actually removed, the parts of split objects included)
- A manifest takes its parts with it, and nothing else: an id in its list that is not a part is left alone. Parts go first, in batches, so after a failure some may be gone. Run it again.
- **Errors:** `ERR_INVALID_ARGS`, `ERR_INVALID_REF`, `ERR_NOT_AUTH`, `ERR_DELETE`, `ERR_CLIENT`

### `list-remote` (alias `list-backups`) `[--dest telegram]`
Lists the documents stored in the channel, newest first. The parts of a split object are not listed, only the object. Documents that someone else posted in the channel are listed too.
- **Success:** `{ "ok": true, "backups": [ { "message_id": <int>, "name": "<file>", "size": <bytes>, "date": <unix>, "meta": {…}|null, "parts"?: <int> }, … ] }` (`meta` is `null` for a document this tool did not store)
- **Errors:** `ERR_INVALID_ARGS`, `ERR_NOT_AUTH`, `ERR_LIST`, `ERR_CLIENT`

### `meta --ref <message_id> [--dest telegram]`
Returns the stored metadata (caption `meta`, filename, size) for one object, without downloading its payload.
- **Success:** `{ "ok": true, "message_id": <int>, "name": "<file>", "size": <bytes>, "meta": {…}|null, "parts"?: <int> }`
- **Errors:** `ERR_INVALID_ARGS`, `ERR_INVALID_REF`, `ERR_NOT_AUTH`, `ERR_META`, `ERR_CLIENT`

### `usage [--dest telegram]`
Reports how many objects and bytes the storage channel holds (walks the full paginated history).
- **Success:** `{ "ok": true, "objects": <int>, "bytes": <int> }`
- **Errors:** `ERR_INVALID_ARGS`, `ERR_NOT_AUTH`, `ERR_LIST`, `ERR_CLIENT`

### `logout`
Ends the session on Telegram and deletes the local session, the login state and the saved channel. Takes no arguments.
- **Success:** `{ "ok": true, "revoked": <bool> }`. With `revoked: false` (Telegram unreachable, or no session to end) the local files are gone all the same, but a copy of the session would still work: end it from the device list of a Telegram app.
- **Errors:** `ERR_INVALID_ARGS`

### `version` (aliases `--version`, `-v`)
Prints the build version and commit, stamped at build time (`dev`/`none` for a plain `go build`). Works without a session.
- **Success:** `{ "ok": true, "version": "<tag>", "commit": "<short-sha>" }`

## Error codes

| Code | Meaning |
|---|---|
| `ERR_NO_COMMAND` | No subcommand given |
| `ERR_UNKNOWN_VERB` | Unknown subcommand |
| `ERR_INVALID_ARGS` | Missing or malformed flags |
| `ERR_INVALID_PHONE` | Phone number could not be parsed |
| `ERR_INVALID_REF` | `--ref` is missing or is not a positive message id |
| `ERR_NO_FILES` | Upload found nothing to send |
| `ERR_NOT_AUTH` | No authenticated session (run `send-code` + `sign-in`). A server that cannot be reached is `ERR_CLIENT` |
| `ERR_SEND_CODE` | Telegram rejected the login-code request |
| `ERR_SIGN_IN` | Sign-in failed (wrong or expired code) |
| `2FA_REQUIRED` | The account has two-factor auth; re-run `sign-in` with the same `--code` plus `--password` |
| `ERR_INIT_STORAGE` | Could not create or resolve the storage channel |
| `ERR_UPLOAD` | Upload failed. A missing storage channel is reported by the code of each command: run `init-storage` |
| `ERR_DOWNLOAD` | Download failed, or its output could not be written |
| `ERR_VERIFY` | `download`: the bytes did not match the stored sha256. `verify`: the check could not be completed |
| `ERR_LIST` | Listing the channel failed |
| `ERR_META` | Could not fetch the object's metadata |
| `ERR_ENCRYPT` | Could not encrypt the payload (bad age recipient or passphrase), or encryption is required and not configured |
| `ERR_DECRYPT` | Object is encrypted and could not be decrypted (missing or wrong key), or encryption is required and the object is not encrypted |
| `ERR_DELETE` | Deleting one or more messages failed, or a message or part list could not be read (nothing was deleted in that case, retry) |
| `ERR_CLIENT` | MTProto client could not be created or connected, or Telegram did not answer in time |

## Notes for integrators

- Treat `message_id` as the opaque handle for a stored item; pass it back as `--ref` to download.
- `init-storage` is idempotent: it reuses an existing tagged channel, so it is safe to call on every startup.
- Progress files (`--opid`) are best-effort and may lag; the authoritative result is the final JSON on stdout.
- The process is cancellable by the host. On SIGTERM (or Ctrl+C) every command stops, removes its temp files and reports the failure (`ok: false`, exit code 1). An upload also deletes the parts of the object in progress, while files of the same batch that were already complete stay stored and are listed in `uploaded`. If it cannot tell whether that object's manifest was stored, it keeps the parts and says so in `message`. A second signal terminates it immediately. SIGKILL cannot clean up.
- `MTPROTO_STORE_TIMEOUT_SEC` bounds `upload` (the wait for data on stdin included), `download`, `verify`, `list-remote`, `usage` and `delete`. The other commands have fixed limits: 5 seconds for `check-auth`, 10 for `logout`, 45 for the rest. A command that runs out of time fails with its own code (`ERR_UPLOAD`, `ERR_DOWNLOAD`, `ERR_VERIFY`, `ERR_LIST`, …). An upload may stay up to 45 seconds longer for its cleanup, so give an external watchdog that margin.
- A command that cannot connect fails with `ERR_CLIENT`. `upload`, `download` and `verify` keep trying for the whole timeout, the others for up to 45 seconds.
- `MTPROTO_STORE_PART_KB` takes 4, 8, 16, 32, 64, 128, 256 or 512. A document holds at most 3999 of those parts, so below 512 the default for `MTPROTO_STORE_CHUNK_MB` shrinks to fit, and a larger value set by hand is refused with `ERR_INVALID_ARGS`.
- Encrypting to a recipient hides the content but does not prove who wrote it: anyone who has the public key can create such an object. A passphrase does both. `MTPROTO_STORE_AGE_RECIPIENT` takes several X25519 keys separated by spaces.
- Commands can overlap in the same state directory, for example a `check-auth` during an `upload`. Run the ones that change the login or the channel (`send-code`, `sign-in`, `bot-login`, `init-storage`, `logout`) by themselves.
- A damaged session file is reported as `ERR_CLIENT`. `logout` removes it, so that a new login can start.
