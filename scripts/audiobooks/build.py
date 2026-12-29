#!/usr/bin/env python3
"""Writes a shelf book into the server (docs/contracts/audiobooks/README.md) from prep.py's texts and align.py's timings.

Usage: build.py --book de-grimm-maerchen --work /tmp/audiobooks --out server/internal/library/sources/librivox/books

It reads <work>/<book>/<n>.txt and <n>.timing.json for every section of the book in shelf.json, the LibriVox
catalogue entry prep.py saved (readers, file names, the book's page) and writes <out>/<book>.json. A Markdown line per
section (its share of letters heard as written) goes to standard output for the workflow's summary.
"""

import argparse
import json
import os
import re
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
# The server refuses a paragraph over 4000 characters (librivox.go maxParagraphRunes); longer ones are cut at
# sentence ends into pieces of at most this many.
PIECE = 3000
SENTENCE_END = re.compile(r"[.!?…。！？][»”“\"')）」』]*\s+")


def in_order(words, duration):
    """Keeps word times rising and inside the recording, as the server checks: a word heard a frame before the one
    ahead of it (letters spread over the frames of their characters can overlap) starts where that one starts."""
    out, last = [], 0
    for w in words:
        start = min(max(w[3], last), duration)
        out.append([*w[:3], start, min(max(w[4], start), duration)])
        last = start
    return out


def split_long(paragraphs, words):
    """Cuts paragraphs over PIECE characters at sentence ends, moving each word's [p, start, end] with its text."""
    out, where = [], []
    for p in paragraphs:
        cuts = [0]
        if len(p) > PIECE:
            ends = [m.end() for m in SENTENCE_END.finditer(p)]
            while len(p) - cuts[-1] > PIECE:
                fits = [e for e in ends if cuts[-1] < e <= cuts[-1] + PIECE]
                if not fits:
                    break
                cuts.append(fits[-1])
        pieces = []
        for a, b in zip(cuts, cuts[1:] + [len(p)]):
            pieces.append((len(out), a))
            out.append(p[a:b].strip())
        where.append(pieces)
    moved = []
    for w in words:
        index, shift = next(x for x in reversed(where[w[0]]) if x[1] <= w[1])
        moved.append([index, w[1] - shift, w[2] - shift, *w[3:]])
    return out, moved


def text_of(spec):
    """The library a book's or section's text is from: {library, url} (docs/contracts/audiobooks/README.md)."""
    if "aozora" in spec:
        return {"library": "Aozora Bunko", "url": spec["aozora"]}
    if "wikisource" in spec:
        return {"library": "Wikisource", "url": spec["wikisource"]}
    return {"library": "Project Gutenberg", "url": f"https://www.gutenberg.org/ebooks/{spec['gutenberg']}"}


def has_text(spec):
    return any(k in spec for k in ("gutenberg", "aozora", "wikisource"))


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--book", required=True)
    ap.add_argument("--work", required=True)
    ap.add_argument("--out", required=True)
    args = ap.parse_args()
    with open(os.path.join(HERE, "shelf.json"), encoding="utf-8") as f:
        book = next(b for b in json.load(f)["books"] if b["id"] == args.book)
    with open(os.path.join(args.work, f"librivox-{book['librivox']}.json"), encoding="utf-8") as f:
        lv = json.load(f)["books"][0]
    sections = {int(s["section_number"]): s for s in lv["sections"]}
    chapters = []
    for sec in book["sections"]:
        base = os.path.join(args.work, book["id"], f"{sec['n']:02d}")
        with open(base + ".txt", encoding="utf-8") as f:
            paragraphs = [p for p in f.read().split("\n\n") if p.strip()]
        paragraphs = [p.strip() for p in paragraphs]
        with open(base + ".timing.json", encoding="utf-8") as f:
            timing = json.load(f)
        paragraphs, words = split_long(paragraphs, in_order(timing["words"], timing["durationMs"]))
        s = sections[sec["n"]]
        readers = [r["display_name"] for r in s.get("readers") or []]
        chapters.append(
            {
                "title": sec["title"],
                "textUrl": text_of(sec if has_text(sec) else book)["url"],
                "readers": readers,
                "file": s["listen_url"].rsplit("/", 1)[-1],
                "durationMs": timing["durationMs"],
                "matched": timing["matched"],
                "paragraphs": paragraphs,
                "words": words,
            }
        )
        print(f"| {book['id']} | {sec['n']} {sec['title']} | {timing['matched']:.1%} | {len(words)} |")
    out = {
        "id": book["id"],
        "language": book["language"],
        "level": book["level"],
        "title": book["title"],
        "author": book["author"],
        "authorDied": book["authorDied"],
        "edition": book["edition"],
        "librivox": {"id": book["librivox"], "url": lv["url_librivox"], "archive": book["archive"]},
        "text": text_of(book),
        "chapters": chapters,
    }
    os.makedirs(args.out, exist_ok=True)
    with open(os.path.join(args.out, book["id"] + ".json"), "w", encoding="utf-8") as f:
        json.dump(out, f, ensure_ascii=False, separators=(",", ":"))
        f.write("\n")
    print(f"{book['id']}: {len(chapters)} chapters", file=sys.stderr)


if __name__ == "__main__":
    main()
