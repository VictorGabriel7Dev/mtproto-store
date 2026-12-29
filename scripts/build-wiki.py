#!/usr/bin/env python3
# ======================================================================
#  MTPROTO-STORE  ::  Telegram as unlimited object storage over MTProto
#  Wiki builder: turns the repository documents into wiki pages, with links
#  that resolve inside the wiki and a language switcher on every page.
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
Usage: build-wiki.py <output dir>

The documents are written for the repository, where links are relative paths. A wiki is
flat, so copying them as they are breaks every such link. Each one becomes a link to the
matching page (in the same language when it is translated), or to the file on GitHub when
it is not a page. A link that resolves to nothing fails the build (exit 1), so CI runs
this too.
"""
import os
import posixpath
import re
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
REPO = "https://github.com/VictorGabriel7Dev/mtproto-store"
# Wiki page -> English source, in the order they are listed.
PAGES = {
    "AI-AGENTS": "docs/AI-AGENTS.md",
    "CONTRACT": "CONTRACT.md",
    "CONTRIBUTING": "CONTRIBUTING.md",
    "SECURITY": "SECURITY.md",
    "CODE_OF_CONDUCT": "CODE_OF_CONDUCT.md",
}


def read(path):
    with open(os.path.join(ROOT, path), encoding="utf-8") as f:
        return f.read()


def languages():
    """Code -> native name, in README switcher order. English is the empty code."""
    line = re.search(r"^> \*\*Languages:\*\* (.+)$", read("README.md"), re.M).group(1)
    return {"": "English"} | {c: n for n, c in re.findall(r"\[([^\]]+)\]\(README\.(\w+)\.md\)", line)}


def page_name(doc, lang):
    return "%s-%s" % (lang, doc) if lang else doc


def main(out):
    langs = languages()
    sources = {}  # repository path -> (document, language)
    for doc, src in PAGES.items():
        sources[src] = (doc, "")
        for lang in langs:
            path = "docs/%s/%s.md" % (lang, doc)
            if lang and os.path.exists(os.path.join(ROOT, path)):
                sources[path] = (doc, lang)
    broken = []

    def convert(src, doc, lang):
        def link(m):
            target, _, anchor = m.group(1).partition("#")
            if not target or re.match(r"[a-z]+:", target):
                return m.group(0)
            path = posixpath.normpath(posixpath.join(posixpath.dirname(src), target))
            anchor = anchor and "#" + anchor
            if path in sources:
                to, to_lang = sources[path]
                if not to_lang and "docs/%s/%s.md" % (lang, to) in sources:
                    to_lang = lang
                return "](%s%s)" % (page_name(to, to_lang), anchor)
            if not os.path.exists(os.path.join(ROOT, path)):
                broken.append("%s -> %s" % (src, target))
            return "](%s/blob/main/%s%s)" % (REPO, path, anchor)

        text = re.sub(r"\]\(([^)\s]+)\)", link, read(src))
        have = [l for l in langs if any(s == (doc, l) for s in sources.values())]
        if len(have) > 1:
            names = ["**%s**" % langs[l] if l == lang else "[%s](%s)" % (langs[l], page_name(doc, l))
                     for l in have]
            text = re.sub(r"^(# .+)$", lambda m: m.group(1) + "\n\n> **Languages:** " + " | ".join(names),
                          text, count=1, flags=re.M)
        return text

    os.makedirs(out, exist_ok=True)
    pages = {page_name(d, l) + ".md": convert(s, d, l) for s, (d, l) in sources.items()}
    listing = "\n".join("- [%s](%s)" % (d.replace("_", " ").replace("-", " "), d) for d in PAGES)
    table = ["| Language | " + " | ".join(d for d in PAGES if d != "CONTRACT") + " |",
             "|---" * len(PAGES) + "|"]
    for lang, name in langs.items():
        cells = ["[%s](%s)" % (d, page_name(d, lang)) for d in PAGES if d != "CONTRACT"]
        table.append("| %s | %s |" % (name, " | ".join(cells)))
    pages["Home.md"] = (
        "# mtproto-store Wiki\n\nThese pages mirror the documents of the [repository](%s), where they are "
        "edited. The command contract is in English only, since it describes literal identifiers.\n\n%s\n\n"
        "## By language\n\n%s\n" % (REPO, listing, "\n".join(table)))
    pages["_Sidebar.md"] = "[Home](Home)\n\n%s\n\n[Other languages](Home#by-language)\n" % listing

    if broken:
        print("FAILED: broken links\n  - " + "\n  - ".join(sorted(set(broken))))
        return 1
    # Translated pages whose source is gone. Pages this script does not own are left alone.
    for name in os.listdir(out):
        if re.match(r"[a-z]{2}-[A-Z_-]+\.md$", name) and name not in pages:
            os.remove(os.path.join(out, name))
    for name, text in pages.items():
        with open(os.path.join(out, name), "w", encoding="utf-8") as f:
            f.write(text)
    print("OK: %d wiki pages, every link resolves." % len(pages))
    return 0


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit(__doc__.strip())
    sys.exit(main(sys.argv[1]))
