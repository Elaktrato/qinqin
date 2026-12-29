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
import sys

HERE = os.path.dirname(os.path.abspath(__file__))


def text_of(spec):
    """The library a book's or section's text is from: {library, url} (docs/contracts/audiobooks/README.md)."""
    if "aozora" in spec:
        return {"library": "Aozora Bunko", "url": spec["aozora"]}
    if "wikisource" in spec:
        return {"library": "Wikisource", "url": spec["wikisource"]}
    if "libru" in spec:
        return {"library": "Lib.ru", "url": spec["libru"]}
    return {"library": "Project Gutenberg", "url": f"https://www.gutenberg.org/ebooks/{spec['gutenberg']}"}


def has_text(spec):
    return any(k in spec for k in ("gutenberg", "aozora", "wikisource", "libru"))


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
                "words": timing["words"],
            }
        )
        print(f"| {book['id']} | {sec['n']} {sec['title']} | {timing['matched']:.1%} | {len(timing['words'])} |")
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
