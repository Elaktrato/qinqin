#!/usr/bin/env python3
"""Fetches a shelf book's recordings and texts and cuts each section's text (shelf.json, docs/contracts/audiobooks).

Usage: prep.py --book de-grimm-maerchen --work /tmp/audiobooks [--texts-only]

For each section it writes <work>/<book>/<n>.mp3 (the LibriVox 64 kbit/s MP3, from archive.org) and <n>.txt (the
section's paragraphs from the Project Gutenberg text, one per block, blocks split by a blank line). The cut keeps the
lines after the `start` line up to the `end` line and cleans them: Gutenberg's [Illustration] and [Footnote] blocks,
footnote marks such as [1], italics underscores and #headings# are dropped, "--" becomes a dash. The heading itself is
the section's title (shelf.json) and is not part of the text.
"""

import argparse
import json
import os
import re
import sys
import time
import urllib.request

HERE = os.path.dirname(os.path.abspath(__file__))
UA = "qinqin-data-build (audiobooks shelf)"


def get(url, path):
    if os.path.exists(path) and os.path.getsize(path) > 0:
        return
    for attempt in range(5):
        try:
            req = urllib.request.Request(url, headers={"User-Agent": UA})
            with urllib.request.urlopen(req, timeout=120) as r, open(path + ".part", "wb") as f:
                while True:
                    chunk = r.read(1 << 16)
                    if not chunk:
                        break
                    f.write(chunk)
            os.replace(path + ".part", path)
            return
        except OSError as e:
            print(f"{url}: {e}, retrying", file=sys.stderr)
            time.sleep(5 * (attempt + 1))
    raise SystemExit(f"could not fetch {url}")


def shelf():
    with open(os.path.join(HERE, "shelf.json"), encoding="utf-8") as f:
        return json.load(f)


def librivox_sections(book_id, work):
    path = os.path.join(work, f"librivox-{book_id}.json")
    get(f"https://librivox.org/api/feed/audiobooks/?id={book_id}&format=json&extended=1", path)
    with open(path, encoding="utf-8") as f:
        return {int(s["section_number"]): s for s in json.load(f)["books"][0]["sections"]}


def gutenberg(n, work):
    path = os.path.join(work, f"pg{n}.txt")
    get(f"https://www.gutenberg.org/cache/epub/{n}/pg{n}.txt", path)
    with open(path, encoding="utf-8-sig") as f:
        return f.read().replace("\r\n", "\n")


FOOTMARK = re.compile(r"\[\d+\]")


def key(line):
    return FOOTMARK.sub("", line).strip()


def matches(line, marker):
    if marker.startswith("text:"):
        return marker[5:] in line
    return key(line) == marker


def cut(text, start, end):
    lines = text.split("\n")
    begin = next((i for i, l in enumerate(lines) if "*** START OF" in l), 0)
    found = [i for i in range(begin, len(lines)) if matches(lines[i], start)]
    if not found:
        raise SystemExit(f"start {start!r} not found")
    s = found[-1]
    e = next((i for i in range(s + 1, len(lines)) if matches(lines[i], end)), None)
    if e is None:
        raise SystemExit(f"end {end!r} not found after {start!r}")
    first = s if start.startswith("text:") else s + 1
    return "\n".join(lines[first:e])


def clean(body, language):
    body = re.sub(r"\[(Illustration|Footnote|Ilustración)[^\]]*\]", "", body, flags=re.S)
    body = FOOTMARK.sub("", body)
    body = re.sub(r"^#.*#\s*$", "", body, flags=re.M)
    body = body.replace("_", "")
    dash = "–" if language == "de" else "—"
    body = re.sub(r"[ \t]*--[ \t]*", f" {dash} " if language == "de" else dash, body)
    blocks = [" ".join(b.split()) for b in re.split(r"\n\s*\n", body)]
    # A part number on its own (I, II, ...) is a heading, not text.
    blocks = [b for b in blocks if not re.fullmatch(r"[IVXL]+\.?", b)]
    return [b for b in blocks if b and re.search(r"\w", b)]


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--book", required=True)
    ap.add_argument("--work", required=True)
    ap.add_argument("--texts-only", action="store_true", help="cut the texts, fetch no recording")
    args = ap.parse_args()
    book = next((b for b in shelf()["books"] if b["id"] == args.book), None)
    if book is None:
        raise SystemExit(f"no book {args.book} in shelf.json")
    out = os.path.join(args.work, book["id"])
    os.makedirs(out, exist_ok=True)
    sections = librivox_sections(book["librivox"], args.work)
    for sec in book["sections"]:
        lv = sections[sec["n"]]
        if not args.texts_only:
            get(lv["listen_url"].replace("http://", "https://"), os.path.join(out, f"{sec['n']:02d}.mp3"))
        text = gutenberg(sec.get("gutenberg", book["gutenberg"]), args.work)
        paragraphs = clean(cut(text, sec["start"], sec["end"]), book["language"])
        with open(os.path.join(out, f"{sec['n']:02d}.txt"), "w", encoding="utf-8") as f:
            f.write("\n\n".join(paragraphs) + "\n")
        print(f"{book['id']} {sec['n']:02d} {sec['title']}: {len(paragraphs)} paragraphs", file=sys.stderr)


if __name__ == "__main__":
    main()
