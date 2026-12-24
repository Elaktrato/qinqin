# Test data of server/tools/wiktionary

- `kaikki-Chinese.jsonl`: a hand-written stand-in for the kaikki.org Chinese extract, in wiktextract's English-edition
  schema (one JSON object per line): the lines of `docs/contracts/origins/convert.json` plus a second etymology of
  好, a conflicting second entry of 日, an entry without a glyph origin (行), an astral character and one line with a
  wrongly typed field (the tool counts and skips it). Wording in Wiktionary's style, written for the tests (CC BY-SA 4.0,
  qinqin contributors), not copied from Wiktionary.
- `kaikki-Spanish.jsonl`: four Spanish entries for the dictionary mode (glosses with labels, a form-of entry, a
  no-gloss sense, inflected forms).
- `golden/`: the files the tool writes from them; `go test ./tools/wiktionary -update` rewrites them.
