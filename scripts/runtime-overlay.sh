#!/bin/sh
# ======================================================================
#  MTPROTO-STORE  ::  Telegram as unlimited object storage over MTProto
#  Runtime overlay for the 32-bit Linux builds: prints the file to pass to
#  "go build -overlay".
#
#  Copyright (C) 2026  VictorGabriel7Dev
#  SPDX-License-Identifier: AGPL-3.0-or-later
#
#  Free software under the GNU AGPL v3 or later. NETWORK COPYLEFT: run a
#  modified version, even as a service, and you MUST offer its source.
#
#  Site      : https://victorgabriel.dev
#  Source    : https://github.com/VictorGabriel7Dev/mtproto-store
#  GitHub    : @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
#  Telegram  : @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
#  E-mail    : contato@victorgabriel.dev
# ======================================================================
# On 32-bit Linux the Go runtime picks its futex call from the kernel release that uname
# reports. Where that string is newer than the real kernel (common on Android devices with
# a modified kernel) it picks one the kernel lacks, and the program crashes or hangs at
# startup. The overlay makes the runtime also confirm that the call exists.
#
# Usage: runtime-overlay.sh <empty dir>
set -eu
mkdir -p "$1"
dir=$(cd "$1" && pwd)
src=$(go env GOROOT)/src/runtime/os_linux32.go
sed 's/use64bitsTimeOn32bits = kv.GE(5, 1)$/use64bitsTimeOn32bits = kv.GE(5, 1) \&\& probeFutexTime64()/' "$src" > "$dir/os_linux32.go"
if cmp -s "$src" "$dir/os_linux32.go"; then
	echo "runtime-overlay: $src changed upstream, check whether the overlay is still needed" >&2
	exit 1
fi
printf '{"Replace":{"%s":"%s"}}\n' "$src" "$dir/os_linux32.go" > "$dir/overlay.json"
echo "$dir/overlay.json"
