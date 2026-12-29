#!/usr/bin/env python3
"""Fetches a shelf book's recordings and texts and cuts each section's text (shelf.json, docs/contracts/audiobooks).

Usage: prep.py --book de-grimm-maerchen --work /tmp/audiobooks [--texts-only]

For each section it writes <work>/<book>/<n>.mp3 (the LibriVox 64 kbit/s MP3, from archive.org) and <n>.txt (the
section's paragraphs, one per block, blocks split by a blank line). The text comes from the section's or the book's
library (`gutenberg`: a Project Gutenberg book number; `aozora`: an Aozora Bunko XHTML file; `wikisource`: a Wikisource
page; `libru`: a page of Lib.ru's classics), made into plain lines first (<work>/<book>/sources/<n>.txt, kept so a maintainer can choose the markers). The
cut keeps the lines after the `start` line up to the `end` line and cleans them: Gutenberg's [Illustration] and
[Footnote] blocks, footnote marks such as [1], italics underscores and #headings# are dropped, "--" becomes a dash.
The heading itself is the section's title (shelf.json) and is not part of the text. In Chinese and Japanese the lines
of a block join without a space; `"wrap": "double"` reads a text whose lines are split by one blank line and whose
paragraphs by two (some Gutenberg Chinese books), `"wrap": "lines"` one whose every line is a paragraph. A book's
`fix` pairs mend the printed text where the Gutenberg file lost something (a drop capital), and its `drop` lines (picture
captions) are left out. With --texts-only, a marker that is not found is reported and the
section skipped, so one run fetches every source for the maintainer to look at.
"""

import argparse
import html
import html.parser
import json
import os
import re
import sys
import time
import urllib.parse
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


CJK = ("ja", "zh")


class _Lines(html.parser.HTMLParser):
    """An HTML page as plain lines: blocks and headings on lines of their own, a blank line between blocks."""

    BLOCKS = {"p", "div", "h1", "h2", "h3", "h4", "h5", "h6", "li", "dd", "dt", "tr", "blockquote", "table", "center"}
    SKIP = {"script", "style", "head", "rt", "rp", "sup", "noscript"}

    def __init__(self, br_breaks):
        super().__init__(convert_charrefs=True)
        self.out = []
        self.skip = 0
        self.br = "\n\n" if br_breaks else "\n"

    def handle_starttag(self, tag, attrs):
        cls = dict(attrs).get("class") or ""
        if tag in self.SKIP or (self.skip and tag in ("span", "div")) or "notes" in cls.split() or "mw-editsection" in cls:
            self.skip += 1
            return
        if tag == "br":
            self.out.append(self.br)
        elif tag in self.BLOCKS:
            self.out.append("\n\n")

    def handle_startendtag(self, tag, attrs):
        if tag == "br" and not self.skip:
            self.out.append(self.br)

    def handle_endtag(self, tag):
        if self.skip:
            if tag in self.SKIP or tag in ("span", "div"):
                self.skip -= 1
            return
        if tag in self.BLOCKS:
            self.out.append("\n\n")

    def handle_data(self, data):
        if not self.skip:
            self.out.append(data.replace("\n", " "))


def html_lines(page, br_breaks):
    p = _Lines(br_breaks)
    p.feed(page)
    lines = [" ".join(l.split()) if l.strip() else "" for l in "".join(p.out).split("\n")]
    return re.sub(r"\n{3,}", "\n\n", "\n".join(lines)).strip("\n")


def aozora(url, work):
    """An Aozora Bunko XHTML file (Shift_JIS) as lines: its main text, ruby readings and notes left out."""
    if not re.fullmatch(r"https://www\.aozora\.gr\.jp/cards/\d{6}/files/\d+_\d+\.html", url):
        raise SystemExit(f"not an Aozora Bunko file: {url}")
    path = os.path.join(work, "aozora-" + url.rsplit("/", 1)[-1])
    get(url, path)
    with open(path, "rb") as f:
        page = f.read().decode("cp932", errors="replace")
    m = re.search(r'<div class="main_text">(.*?)<div class="bibliographical_information">', page, re.S)
    if not m:
        raise SystemExit(f"{url}: no main_text")
    return "*** START OF\n" + html_lines(m.group(1), True) + "\n*** END OF"


def wikisource(url, work):
    """A Wikisource page as lines, through the MediaWiki API (the page's rendered text, edit links left out)."""
    m = re.fullmatch(r"https://([a-z]{2})\.wikisource\.org/wiki/(.+)", url)
    if not m:
        raise SystemExit(f"not a Wikisource page: {url}")
    lang, title = m.group(1), urllib.parse.unquote(m.group(2))
    path = os.path.join(work, "wikisource-" + re.sub(r"[^\w.-]+", "_", f"{lang}-{title}")[:120] + ".json")
    api = f"https://{lang}.wikisource.org/w/api.php?action=parse&format=json&formatversion=2&prop=text&redirects=1&page="
    get(api + urllib.parse.quote(title), path)
    with open(path, encoding="utf-8") as f:
        page = json.load(f)["parse"]["text"]
    return "*** START OF\n" + html_lines(page, False) + "\n*** END OF"


def libru(url, work):
    """A page of Lib.ru's classics (az.lib.ru, Windows-1251) as lines."""
    if not re.fullmatch(r"https://az\.lib\.ru/[a-z]/[a-z0-9_]+/text_[0-9a-z_-]+\.shtml", url):
        raise SystemExit(f"not an az.lib.ru page: {url}")
    path = os.path.join(work, "libru-" + url.split("az.lib.ru/", 1)[1].replace("/", "_"))
    get(url, path)
    with open(path, "rb") as f:
        page = f.read().decode("cp1251", errors="replace")
    return "*** START OF\n" + html_lines(page, False) + "\n*** END OF"


LIBRARIES = ("gutenberg", "aozora", "wikisource", "libru")


def source(spec, work):
    """The text of a section's library as lines."""
    if "libru" in spec:
        return libru(spec["libru"], work)
    if "aozora" in spec:
        return aozora(spec["aozora"], work)
    if "wikisource" in spec:
        return wikisource(spec["wikisource"], work)
    return gutenberg(spec["gutenberg"], work)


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


def clean(body, language, wrap=None):
    if wrap == "lines":
        body = re.sub(r"\n", "\n\n", body)
    if wrap == "double":
        body = re.sub(r"\n[ \t\u3000]*\n(?![ \t\u3000]*\n)", "\n", body)
    body = re.sub(r"\[(Illustration|Illustrazione|Ilustración|Ilustração|Gravura|Footnote|Nota)[^\]]*\]", "", body, flags=re.S)
    body = FOOTMARK.sub("", body)
    body = re.sub(r"^#.*#\s*$", "", body, flags=re.M)
    body = body.replace("_", "")
    dash = "–" if language == "de" else "—"
    body = re.sub(r"[ \t]*--[ \t]*", f" {dash} " if language == "de" else dash, body)
    joiner = "" if language in CJK else " "
    blocks = [joiner.join(b.split()) for b in re.split(r"\n\s*\n", body)]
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
        spec = sec if any(k in sec for k in LIBRARIES) else book
        text = source(spec, args.work)
        os.makedirs(os.path.join(out, "sources"), exist_ok=True)
        with open(os.path.join(out, "sources", f"{sec['n']:02d}.txt"), "w", encoding="utf-8") as f:
            f.write(text)
        try:
            body = cut(text, sec["start"], sec["end"])
        except SystemExit as e:
            if not args.texts_only:
                raise
            print(f"{book['id']} {sec['n']:02d}: {e}", file=sys.stderr)
            continue
        for old, new in book.get("fix", []):
            if old not in body and old not in text:
                raise SystemExit(f"{book['id']}: fix {old!r} not found")
            body = body.replace(old, new)
        paragraphs = clean(body, book["language"], book.get("wrap"))
        paragraphs = [p for p in paragraphs if p not in book.get("drop", [])]
        with open(os.path.join(out, f"{sec['n']:02d}.txt"), "w", encoding="utf-8") as f:
            f.write("\n\n".join(paragraphs) + "\n")
        print(f"{book['id']} {sec['n']:02d} {sec['title']}: {len(paragraphs)} paragraphs", file=sys.stderr)


if __name__ == "__main__":
    main()
