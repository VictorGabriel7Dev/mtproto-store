#!/usr/bin/env python3
# ======================================================================
#  MTPROTO-STORE  ::  Telegram as unlimited object storage over MTProto
#  Conformance guard: the CONTRACT must match the binary, and no upstream
#  branding may leak. Runs in CI and locally. Durable fix for doc drift.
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
"""
Fails (exit 1) if the docs drift from the binary:
  - a CLI verb exists in the switch but is not documented in CONTRACT.md (or
    vice versa), aliases included;
  - an ERR_* / 2FA_REQUIRED code is emitted in code but not in CONTRACT.md (or
    vice versa);
  - a command flag parsed in code is not documented in CONTRACT.md;
  - an MTPROTO_STORE_* environment variable read in code is not documented in
    README.md;
  - a translated README is missing a command row present in the reference;
  - a translated document lags its English source: every `code` span, web link and
    heading count must match (prose is free, facts are not);
  - any upstream branding leaks into a tracked file.
The binary is read across every non-test .go file, not just main.go.
"""
import glob
import os
import re
import subprocess
import sys
from collections import Counter

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
os.chdir(ROOT)

code = "\n".join(open(f, encoding="utf-8").read()
                 for f in sorted(glob.glob("*.go")) if not f.endswith("_test.go"))
contract = open("CONTRACT.md", encoding="utf-8").read()
readme = open("README.md", encoding="utf-8").read()
fail = []

# --- CLI verbs: switch cases vs ### headings + "alias `x`" (CONTRACT) ---
verbs_code = set()
for m in re.findall(r'\n\tcase ((?:"[a-z0-9-]+"(?:, )?)+):', code):
    verbs_code |= set(re.findall(r'"([a-z0-9-]+)"', m))
verbs_doc = set(re.findall(r'^### `([a-z0-9-]+)', contract, re.M))
verbs_doc |= set(re.findall(r'alias `([a-z0-9-]+)`', contract))
if verbs_code - verbs_doc:
    fail.append("verb(s) in code but missing from CONTRACT.md: %s" % sorted(verbs_code - verbs_doc))
if verbs_doc - verbs_code:
    fail.append("verb(s) in CONTRACT.md but missing from code: %s" % sorted(verbs_doc - verbs_code))

# --- error codes: printError(code), fail(code), a literal "code" field, 2FA ---
errs_code = set(re.findall(r'printError\("([A-Z0-9_]+)"', code))
errs_code |= set(re.findall(r'\bfail\("([A-Z0-9_]+)"', code))
errs_code |= set(re.findall(r'"code":\s*"([A-Z0-9_]+)"', code))
if '"2FA_REQUIRED"' in code:
    errs_code.add("2FA_REQUIRED")
errs_doc = set(re.findall(r'`(ERR_[A-Z0-9_]+|2FA_REQUIRED)`', contract))
if errs_code - errs_doc:
    fail.append("error code(s) in code but missing from CONTRACT.md: %s" % sorted(errs_code - errs_doc))
if errs_doc - errs_code:
    fail.append("error code(s) in CONTRACT.md but missing from code: %s" % sorted(errs_doc - errs_code))

# --- command flags: parsed in code (fs.String and "--x" literals) must be in CONTRACT ---
flags_code = set(re.findall(r'fs\.String\("([a-z][a-z0-9-]*)"', code))
flags_code |= set(re.findall(r'"--([a-z][a-z0-9-]*)"', code))
flags_code |= set(re.findall(r'"([a-z][a-z0-9-]*)": &', code))  # parseArgs tables
flags_doc = set(re.findall(r'--([a-z][a-z0-9-]*)', contract))
missing_flags = flags_code - flags_doc
if missing_flags:
    fail.append("flag(s) parsed in code but missing from CONTRACT.md: %s" % sorted(missing_flags))

# --- environment variables read in code must be documented in README.md ---
env_code = set(re.findall(r'MTPROTO_STORE_[A-Z0-9_]+', code))
env_doc = set(re.findall(r'MTPROTO_STORE_[A-Z0-9_]+', readme))
missing_env = env_code - env_doc
if missing_env:
    fail.append("env var(s) read in code but missing from README.md: %s" % sorted(missing_env))

# --- no upstream branding in any tracked file ---
tracked = subprocess.check_output(["git", "ls-files"]).decode().split()
# Assembled from split string literals on purpose: this guard file must not itself
# contain the forbidden substrings, not even the bare brand prefix (the hardened
# identity guard matches it word-bounded), or a naive branding grep would flag the
# guard. The prefix is split "v" "d" so this source carries no contiguous occurrence
# of it; at runtime the alternatives match the upstream project's name and its tag and
# module-path variants.
brand = re.compile("|".join([
    "v" "d" "171", "v" "d" "backup", "v" "d" "[-_]backup", "telegram-" "v" "d" "b",
]), re.I)
for f in tracked:
    if f in ("go.sum",) or f.startswith("scripts/check-sync"):
        continue
    try:
        text = open(f, encoding="utf-8", errors="ignore").read()
    except OSError:
        continue
    for i, ln in enumerate(text.splitlines(), 1):
        if brand.search(ln):
            fail.append("upstream branding leak in %s:%d -> %s" % (f, i, ln.strip()[:60]))

# --- every translated README carries the same command rows (i18n doc-sweep guard) ---
primary = sorted(verbs_code - {"status", "list-backups"})  # aliases live in prose, not their own row
for rf in [f for f in tracked if re.match(r'README(\.[a-z]{2})?\.md$', f)]:
    rtext = open(rf, encoding="utf-8").read()
    for v in primary:
        if "`" + v not in rtext:
            fail.append("%s is missing the `%s` command row" % (rf, v))

# --- a translation carries every fact of its English source ---
def facts(path):
    text = open(path, encoding="utf-8").read()
    spans = re.findall(r'`([^`\n]+)`', text)
    links = re.findall(r'\]\((https?://[^)\s]+)\)', text)
    return Counter(spans + links), len(re.findall(r'^#+ ', text, re.M))


sources = {f: "README.md" for f in tracked if re.match(r'README\.[a-z]{2}\.md$', f)}
for f in tracked:
    m = re.match(r'docs/[a-z]{2}/([^/]+\.md)$', f)
    if m:
        sources[f] = next((c for c in ("docs/" + m.group(1), m.group(1)) if os.path.exists(c)), None)
for f, src in sorted(sources.items()):
    if src is None:
        fail.append("%s has no English source" % f)
        continue
    (want, heads), (got, got_heads) = facts(src), facts(f)
    if want != got:
        fail.append("%s lags %s: missing %s, extra %s"
                    % (f, src, sorted((want - got).elements()), sorted((got - want).elements())))
    if heads != got_heads:
        fail.append("%s has %d headings, %s has %d" % (f, got_heads, src, heads))

if fail:
    print("FAILED: contract / translations / branding mismatch")
    for x in fail:
        print("  - " + x)
    sys.exit(1)
print("OK: contract matches the binary, translations match their source, no branding leak.")
