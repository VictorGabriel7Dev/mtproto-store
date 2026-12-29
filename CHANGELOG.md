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

# Changelog

All notable changes to mtproto-store are documented here.

## v1.5.1 - 2026-12-29

Protects the login when two commands overlap. Commands, flags, JSON shapes and stored objects are unchanged.

- **Two commands at the same time can no longer replace a valid session.** The session file was emptied before each save, so a command that read it at that moment found no session, created a new one and saved it over the valid one. The account then looked logged out. The file is now replaced in one step, and flushed to disk so that a power cut cannot leave it empty.
- **The saved channel, the login state and the progress file get the same protection.** They were replaced in one step, but two commands shared the same temporary file.
- **`logout` also removes temporary copies of the session** that a killed command may have left.

## v1.5.0 - 2026-12-29

Much faster downloads, fixes found in a full review of every command, and an option that refuses anything unencrypted. Stored objects are unchanged. JSON shapes only gain fields (`skipped`, `revoked`).

**Faster downloads**

- **Downloads use Telegram's file servers and fetch several parts at a time.** They asked for one 512 KiB part on the main connection, waited for it and asked for the next. A 60 MB object that took about 2 minutes on a phone over Wi-Fi now takes under 25 seconds. Parts are still written in order, so piping to `tar` works as before. `verify` gains the same.
- **The pace follows the connection.** It starts with one part and grows only while answers come back quickly, up to `MTPROTO_STORE_THREADS` (4 by default), so a slow connection is not flooded with repeated requests. Memory stays bounded when the reader is slower than the network.
- **A network that blocks the file servers still works**, over the main connection.
- **A document that ends before its recorded size is reported as an error** even when it carries no sha256.

**32-bit builds**

- **`linux-armv7` and `linux-386` start on a device that reports a newer kernel than it runs.** They crashed or hung at startup there, since the Go runtime trusts that version to choose a system call. The release builds now check that the call exists.

**Which channel is used**

- **`check-auth` and `sign-in` no longer replace the saved channel.** They saved the first channel whose title ends in the storage tag, so a channel pinned with `--channel-id` could be swapped for another, and later uploads and listings went there. If stored objects seemed to vanish from `list-remote`, they are still in the previous channel: pin it again with `init-storage --channel-id`.
- **`init-storage` never creates a second channel because of a failed lookup.** It fails with `ERR_INIT_STORAGE` instead.
- **A channel is only discovered by its tag if your account created it.** A group or someone else's channel with a matching name is ignored. Any channel can still be pinned by id.
- **`--dest <channel id>` is honored.** It was ignored whenever a channel was saved, so a `delete` could reach the wrong one.

**Data safety**

- **`delete` keeps a manifest it cannot read.** v1.4.2 covered the part list, but a failure one step earlier still deleted the manifest and left its parts behind.
- **`delete` removes only parts.** A forged manifest in a shared channel could name other objects and take them along.
- **A failed upload leaves no object that looks complete.** When the answer to the last step was lost, the parts were deleted but the manifest stayed listed.
- **A file that changes while it is being uploaded is refused.** It was stored with a sha256 that no longer matched, and could never be downloaded.
- **`upload --dir` reports what it leaves out** in `skipped`, and fails on a file it cannot read. Dangling links were dropped silently, and a FIFO blocked the command forever.
- **A failed `download` leaves no decrypted temp file behind**, and `--out` refuses to replace a directory or special file.

**Security**

- **New `MTPROTO_STORE_REQUIRE_ENCRYPTION`.** Set to `1`, it refuses to store or restore anything unencrypted, for example when the passphrase variable turned out empty.
- **`logout` tells whether Telegram ended the session** (`revoked`). It answered `ok` even when the server could not be reached and the session stayed valid. It also refuses arguments, so `logout --help` no longer logs out.
- **A forged object can no longer demand gigabytes of memory** to check its passphrase.

**Errors and limits**

- **A server that cannot be asked is `ERR_CLIENT`, never `ERR_NOT_AUTH`.** A network failure looked like a logged-out session. For the same reason `send-code` no longer requests a code when it could not check the current session.
- **An unreachable server ends the command on time.** It took up to 45 seconds beyond the timeout.
- **`download --stdout` honors the timeout when the reader stalls**, and reports every error on stderr, bad flags included. A full disk on the reading side is `ERR_DOWNLOAD`, not `ERR_DECRYPT`.
- **`list-remote` and `delete` follow `MTPROTO_STORE_TIMEOUT_SEC`** instead of 45 seconds, which a large channel could exceed. Commands with a fixed limit report their own error code when they reach it.
- **A flag without its value, an extra argument and an `--opid` that is a path are refused.** `delete --ref 5, 7` used to delete only 7.
- **`MTPROTO_STORE_PART_KB` below 512 works by itself.** Every transfer was refused unless `MTPROTO_STORE_CHUNK_MB` was lowered too.
- **SIGTERM ends every command with the usual JSON error**, not only transfers.

**Documentation**

- README, contract and security notes were checked statement by statement against the binary and corrected, in every language. The [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki) has working links and a language list on every page.

## v1.4.3 - 2026-12-28

Fixes the 32-bit builds. Commands, flags, JSON shapes and stored objects are unchanged.

- **The 32-bit binaries (`linux-armv7` and `linux-386`) work again.** They crashed with `panic: unaligned 64-bit atomic operation` as soon as they connected to Telegram, so every command that needs the network failed. The fault was in the MTProto library and is fixed by updating it. If you use a 32-bit build, update.
- **MTProto library updated (gotd/td v0.164.1 to v0.180.0).** A part whose connection drops mid-download is requested again on a new connection, and the client now reports a Telegram Desktop version that matches the protocol layer it speaks. Existing sessions keep working.
- **CI runs the tests as 32-bit too**, so a fault like this one stops a release. Building from source now needs Go 1.26.

## v1.4.2 - 2026-12-27

Bug fixes across the whole tool, including one that affects encryption. It also corrects three v1.4.1 fixes that did not hold up. Commands, flags and JSON shapes are unchanged. Some failures now carry a more precise error code.

**Security**

- **A passphrase file that cannot be read no longer turns encryption off.** With `MTPROTO_STORE_AGE_PASSPHRASE_FILE` pointing at a missing or empty file, the upload was stored unencrypted without any warning. It now fails with `ERR_ENCRYPT` and stores nothing. If you rely on the passphrase file, check that earlier uploads carry `"encrypted": true` in `list-remote`.

**Reliability**

- **An upload that times out now really removes its orphan parts.** v1.4.1 detached the cleanup from the deadline, but the connection itself closed at that same deadline, so the delete never reached the server. The connection now outlives the operation by up to 45 seconds, only to finish that cleanup. Covered by a test against an in-memory MTProto server.
- **A stopped upload cleans up after itself.** SIGTERM or Ctrl+C now cancels the upload, deletes the parts already posted, removes the temp files and exits non-zero with the usual JSON error. A second signal terminates at once.
- **`upload --stdin` honors the timeout while waiting for data.** A producer that stayed open without writing kept the command waiting forever.
- **`download`, `verify` and `usage` stop cleanly and keep their own error code.** A timeout was reported as `ERR_CLIENT`, and SIGTERM killed the process and left its temp file in the output directory. Both now end with the command's code (`ERR_DOWNLOAD`, `ERR_VERIFY`, `ERR_LIST`) and no leftover file.
- **`list-remote` and `usage` walk the history until an empty page.** A short page before the end no longer cuts the listing.
- **Deletes are sent in batches of 100 ids**, so an object split into more parts than one request takes can be removed. Parts go before the manifest, so a failed delete can be retried.
- **`delete` refuses to remove a manifest whose part list it could not fetch** (`ERR_DELETE`), since that would leave the parts behind with nothing pointing at them. Run it again.
- **An empty file or an empty stdin is refused up front** with a clear `ERR_UPLOAD`, before anything is sent. Telegram's upload API takes at least one part per document, so an empty one could only be rejected later by the server, for `upload --dir` after the earlier files had gone up. With encryption on nothing changes, since the ciphertext is never empty.
- **The progress file is replaced atomically**, so a host polling it never reads a half-written file.

**Error reporting**

- **`upload --stdin` reports the right error code.** With encryption on, a network failure was reported as `ERR_ENCRYPT`. It is `ERR_UPLOAD` again, and `ERR_ENCRYPT` is kept for a real encryption failure.
- **`download --stdout` reports `ERR_DECRYPT` for a wrong key or tampered data** (it was reported as `ERR_DOWNLOAD`).
- **`check-auth` reports an unreachable server as `ERR_CLIENT`.** It used to answer `"is_auth": false`, which reads as a logged-out session.
- **`download` without `--out` fails at once with `ERR_INVALID_ARGS`**, before any transfer.

## v1.4.1 - 2026-12-22

Hardening of the v1.4.0 streaming paths. Bug fixes only, no contract or behavior change.

- **`download --stdout` no longer hangs on a stdout write error.** When decrypting to stdout, a non-SIGPIPE write failure (for example a full disk) now unblocks the internal pipe and exits with an error instead of hanging forever.
- **An aborted large upload cleans up its orphan parts even on a timeout.** The orphan-part rollback now runs on a detached context, so a deadline (the common large or slow-upload failure) no longer leaves the already-posted part documents behind.
- **`upload --stdin` reports `ERR_ENCRYPT` for an encryption failure** (previously a mislabeled `ERR_UPLOAD`), and the encrypt worker no longer lingers when an upload aborts.

## v1.4.0 - 2026-12-13

Streaming transfers plus an audit pass (correctness, security, reliability). Backward-compatible: existing commands and JSON are unchanged, and new fields and flags are additive.

- **Streaming (`upload --stdin` / `download --stdout`).** Pipe an arbitrarily large object straight in from stdin or out to stdout, without staging the whole thing on disk (`tar -c . | mtproto-store upload --stdin --name x.tar`, and `download --ref <id> --stdout | tar -x`). The stream is chunked into a manifest plus part documents, the same on-wire shape as a split file. `--stdin` requires `--name`, and `--stdin`/`--dir` and `--stdout`/`--out` are mutually exclusive. For `download --stdout` the payload is stdout and errors go to stderr with a non-zero exit.
- **Honor the timeout knob on transfers.** `upload`/`download` now use `MTPROTO_STORE_TIMEOUT_SEC` instead of a fixed 30-minute deadline, so a large transfer on a slow link can be given the time it needs.
- **Encryption hardening.** The caption no longer stores the plaintext sha256 (it was a known-plaintext confirmation oracle). Integrity now rests on age's authenticated decryption plus the stored ciphertext sha256. New `MTPROTO_STORE_AGE_PASSPHRASE_FILE` reads the passphrase from a file instead of the environment.
- **Safer temp and output files.** All temp files are created unique and `0600` via `os.CreateTemp` (no predictable-name symlink clobber, no world-readable plaintext). The encryption temp lives under the state staging directory, not the upload directory, and created output directories are `0700`.
- **Reliability.** Channel discovery paginates the full dialog list (no 100-dialog cap). An empty whole-object sha256 now fails the upload instead of storing an unverifiable object. A manifest is read into memory with a bound (no OOM on a tampered manifest). A mid-batch upload failure reports the items already stored, and an aborted split removes its orphan parts. `MTPROTO_STORE_PART_KB` / `MTPROTO_STORE_CHUNK_MB` are validated with a clear error. `2FA_REQUIRED` now exits non-zero like every other `ok:false`. Stdout emits exactly one JSON object even if the session is lost right after a success.
- **`version` command** (aliases `--version`, `-v`) prints the build version and commit, stamped at release build time.
- **Contract fidelity.** `verify` of a manifest now returns the same `sha256`/`expected` shape as a single file (plus `parts`). Single-file caption metadata uses the `name` key (was `app`).
- **CI / tooling.** Release binaries are UPX-compressed deterministically (mandatory, so `SHA256SUMS.txt` is reproducible across re-runs of a tag). The build stamps version/commit, and the wiki-sync workflow no longer masks a real clone failure as an uninitialized wiki.

## v1.3.0 - 2026-12-09

Major release: unlimited object size, integrity verification, opt-in encryption, reliability, and new management commands. Backward-compatible, existing commands and JSON are unchanged, new fields are additive.

- **Unlimited object size (split + manifest).** A file larger than the per-file ceiling is split into part documents plus a manifest, download reassembles and verifies the parts and the whole. Tune with `MTPROTO_STORE_CHUNK_MB` (default 1900).
- **Integrity verification.** A download verifies the stored `sha256` before publishing the file (atomic temp + rename, a mismatch fails with `ERR_VERIFY` and leaves no file). The new `verify` command re-checks a stored object without downloading it.
- **Opt-in client-side encryption (age).** `MTPROTO_STORE_AGE_PASSPHRASE` (symmetric) or `MTPROTO_STORE_AGE_RECIPIENT` / `MTPROTO_STORE_AGE_IDENTITY` (X25519) encrypt payloads before upload and decrypt on download. Off by default (byte-identical). New `ERR_ENCRYPT` / `ERR_DECRYPT`.
- **Reliability.** A FLOOD_WAIT middleware honors Telegram's rate limits and retries instead of aborting a bulk transfer. `list-remote` and channel discovery paginate the full history (no 100-item cap). Single-object downloads are multi-threaded, `MTPROTO_STORE_THREADS` / `MTPROTO_STORE_PART_KB` / `MTPROTO_STORE_TIMEOUT_SEC` are tunable.
- **New commands.** `verify`, `meta` (metadata without downloading), `usage` (object and byte totals).
- **Correctness.** Non-zero exit status on any error, `bot-login` bad flags now return JSON instead of a silent exit, the `logs/` progress directory is created (the `--opid` feature previously only worked by accident) and progress files are `0600`, `delete` reports `affected` and cascades a split object's parts, `upload` includes dotfiles.
- **Security.** Bumped `andybalholm/brotli` and `klauspost/compress` to patched versions (GO-2026-6888, GO-2026-6865), `govulncheck` runs clean and gates CI.
- **CI / tooling.** Workflow triggers on `main`, the release is gated on the conformance guard, actions are SHA-pinned, jobs are least-privilege, release assets ship `SHA256SUMS.txt`, and the matrix adds `windows/arm64`. The conformance guard now also checks flags and environment variables across all `.go` files.

Packaged and maintained by VictorGabriel7Dev, original work and the upload-label feature by Ash ([@ash-iir](https://github.com/ash-iir)).

## v1.2.0

New: an optional upload label, plus correctness and robustness fixes.

- **`MTPROTO_STORE_LABEL` (optional).** When set, its value is stored as `label` in each uploaded item's caption metadata and returned by `list-remote` in `meta`, so a host can attach a human-readable name without encoding it into the file name. An environment variable (not a flag), so an older binary ignores it, capped at 128 characters. Contributed by Ash ([@ash-iir](https://github.com/ash-iir)).
- **Bad flags return JSON, not a silent exit.** `send-code`, `sign-in`, `init-storage` and `bot-login` parsed flags in a mode that exited the process (code 2, empty stdout) on an unknown or malformed flag. They now emit `{ok:false, code:"ERR_INVALID_ARGS"}` like every other command.
- **`upload` requires `--dir`.** A missing `--dir` previously globbed the current working directory and could upload its contents, it now returns `ERR_INVALID_ARGS` before touching the filesystem.
- **Correct `ERR_NOT_AUTH`.** `upload`, `download` and `list-remote` now verify the session first and return `ERR_NOT_AUTH` when unauthenticated, instead of a misleading `ERR_UPLOAD` / `ERR_DOWNLOAD` / `ERR_LIST`.
- **`check-auth` hardened.** It no longer dereferences a nil user on an authorized-but-userless session, and reports `ERR_CLIENT` (not `is_auth:false`) when it cannot connect, so a transient network error is not mistaken for a logged-out account.
- **`upload` fails loudly** instead of returning a `message_id:0` handle it could not resolve (now tolerant of both `Updates` and `UpdatesCombined`), and emits `uploaded: []` rather than `null` for an empty set.
- **Stricter references.** `download --ref` rejects non-positive ids as `ERR_INVALID_REF`, `delete` rejects an invalid id inside a batch (e.g. `2,abc,5`) instead of silently dropping it.
- **Unknown flags are rejected** across `upload` / `download` / `list-remote` / `delete` instead of being swallowed as positional arguments.
- **Connection failures report `ERR_CLIENT`.** Every command now separates a transport/connect failure (reported as `ERR_CLIENT`, as the contract states) from a command-level error, instead of labelling a dropped connection with the command's own code.
- **`send-code` on an already-authenticated session** returns `{ok:true, already_authorized:true}` instead of an empty `phone_code_hash`, so a host can skip `sign-in`.
- CONTRACT documents the `sha256` field in `upload` results, the `already_authorized` response, and the per-command `ERR_INVALID_ARGS` code.

## v1.1.1

Maintenance release. No functional change to the CLI, the binary is unchanged from v1.1.0.

- **CI conformance guard:** a new `check` job (`gofmt` + `go vet` + `scripts/check-sync.py`) runs on every push and pull request. The guard fails the build if the documented commands or error codes drift from the binary, if upstream branding leaks into a tracked file, or if a translated README drops a command row, a durable fix for documentation drifting out of sync with the code.

## v1.1.0

- **New `delete` verb:** `delete --ref <message_id>[,<id>...]` removes one or more stored items (comma-separated for a batch), completing the CRUD cycle. JSON: `{ok, deleted:[...]}`.
- **`init-storage` continuity:** it now reuses the saved destination channel by id before falling back to a title scan, so renaming the storage channel in Telegram no longer splits backups into a new channel. New `--channel-id <id>` flag pins a specific channel.
- **Bot authentication:** new `bot-login --token <token>` authenticates as a bot. Limited mode (works against a pre-configured channel where the bot is an admin, no channel creation or listing), see CONTRACT.md.
- `list-remote` now returns an empty array (`[]`) instead of `null` for an empty channel.

## v1.0.0

First stable release. The full flow is validated end-to-end against live Telegram: login (phone, code, 2FA password), storage-channel creation, chunked upload, listing, and download, with a byte-exact round-trip and the Telegram Desktop emulation confirmed. Documentation corrected (`upload` takes `--dir`, `2FA_REQUIRED` is documented). No breaking changes from v0.1.0.

## v0.1.0

Initial release.

- Telegram as unlimited, chunked object storage over native MTProto, as a single self-contained Go binary, no Python, no bot API, no external runtime. Built on gotd/td.
- Commands: `send-code`, `sign-in`, `check-auth` / `status`, `init-storage`, `upload`, `download`, `list-remote` / `list-backups`, `logout`. Each prints a single JSON object to stdout (see CONTRACT.md).
- Official Telegram Desktop emulation for stable sessions and no logout conflicts, `api_id` / `api_hash` overridable via `MTPROTO_STORE_API_ID` / `MTPROTO_STORE_API_HASH`.
- Configurable storage-channel tag, state directory and credentials via environment (`MTPROTO_STORE_TAG`, `MTPROTO_STORE_STATE`, ...).
- Chunked uploads/downloads bypassing bot size limits (up to 2 GB per file, or 4 GB with Telegram Premium), automatic private storage-channel discovery and reuse.
- Cross-compiled static binaries for the Android ABIs (arm64-v8a, armeabi-v7a, x86_64, x86) and desktop (Linux, macOS, Windows), UPX-compressed release builds.
- README available in 22 languages.

Originally authored by Ash (@ash-iir), extracted into a standalone, de-branded, reusable tool.
