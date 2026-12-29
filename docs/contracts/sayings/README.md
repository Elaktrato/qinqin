# Sayings and idioms

A study language's sayings: Chinese **chengyu** (*画蛇添足*), Japanese **yojijukugo** (*一石二鳥*), **proverbs**
(*Ende gut, alles gut*) and **idioms** (*nicht die Bohne*), each with its reading, what it says word for word, what it
means, examples and, where known, where it comes from. The Sayings page lists and searches them; an entry page shows
the sayings that use its word. Contract 320 (the number is develop's at merge plus one; see `CHANGELOG.md`).

| Fixture | Rule | Go | Web |
|---|---|---|---|
| [`pack.json`](pack.json) | `sayings/pack`: reading a `sayings-jsonl` file: fields, repeats, refused lines | `internal/sayings/sayings_test.go` | — (server only) |
| [`search.json`](search.json) | `sayings/search`: which sayings a list (kind, search, page) and an entry page get, in which order | `internal/sayings/store_test.go` | — (server only) |
| [`answer.json`](answer.json) | `sayings/answer`: `GET /api/sayings` and `GET /api/entries/{id}/sayings` (entries, characters, credits, errors); the web decoder reads its answers | `internal/api/handlers_sayings_test.go` | `lib/sayings/sayings.test.ts` |

## The pack

A pack of type `sayings`, format `sayings-jsonl`, states one `language` and holds `sayings.jsonl` (or
`sayings.jsonl.gz`): one JSON object per line, blank lines skipped. Its fields (no others):

- `text` (required): the saying as the dictionary writes it, simplified Chinese for `zh`.
- `variants`: up to 6 other spellings (the traditional form, an alternative form), none equal to `text`.
- `reading`: pinyin, kana or the stressed Russian spelling; absent where the script shows the sound.
- `kind` (required): `chengyu`, `yojijukugo`, `proverb` or `idiom`.
- `literal`: what it says word for word.
- `meanings` (required): 1 to 8 meanings in English, the main one first.
- `examples`: up to 3 `{text, translation?}`.
- `origin`: where it comes from (a book, a story).
- `rude`: `true` for a vulgar or offensive saying.

Texts are valid UTF-8 without control characters or surrounding space: `text`, `reading` and a variant at most 300
bytes, `literal` 300, a meaning 500, an example's text or translation 600, `origin` 1,500, a line 16 KiB. A line with
the same `text` as an earlier one is skipped. A line that breaks a rule, more than 50,000 sayings or 64 MiB refuse the
pack. The file order is the pack's order: the most notable first. It builds no data package.

The bundled packs (`<lang>-sayings` for zh, ja, ko, de, es, pt, ru, lt, ms, en) are built by
`server/tools/sayingpacks` from kaikki.org's extracts of English Wiktionary (CC BY-SA 4.0): an entry Wiktionary files
as a Chinese chengyu (Mandarin senses only) or Japanese yojijukugo, a proverb (part of speech `proverb`), or an idiom (a
phrase of several words, or Japanese of three characters or more, with a sense tagged *idiomatic*). Forms of other
words, misspellings and obsolete senses are left out. The literal meaning is the etymology's `{{lit}}` or "Literally,
“…”"; a Chinese origin adds its story's translation. The most notable come first: more translations, descendants and
examples, a literal meaning, a longer entry; the rude last.

## The list

`Search(language, kind, q, offset, limit)`: the sayings of the installed packs of the language (its primary subtag),
of one `kind` when given, whose spelling, variants, reading, literal meaning or meanings contain `q` (both lower-cased,
`ё` read as `е`, typographic apostrophes and dashes as ASCII, and the accents and tone marks of Latin, Greek and
Cyrillic letters dropped: *hualong* finds *huàlóngdiǎnjīng*, *ausschutten* finds *ausschütten*; kana keep their
voicing marks). A reading also matches `q` with its spaces left out (*hua she* finds *huàshétiānzú*). Order: the not rude first, then by pack id, then the
pack's order. `total` counts every match of the kind; the per-kind counts are of every kind (matching `q`), so a client
can show its kind filters with numbers.

## An entry's sayings

`Containing(language, word)`: up to 12 sayings of the entry's language that use its headword, in the list's order. In
Chinese and Japanese the word is any run of characters of the text or a variant (*蛇* finds *画蛇添足*, a traditional
*畫* its variant); a Japanese headword without a kanji (*も*, *する*) finds none, since kana alone is in too many
sayings. In Korean the word starts a word of the text or a variant, as particles and endings are written onto it (*말*
finds *말이 씨가 된다*). Elsewhere it is a whole word of the text or a variant, lower-cased with `ё` as `е` and typographic apostrophes and
dashes as ASCII but accents kept (*Kind* finds *das
Kind mit dem Bade ausschütten*, not *Kindergarten*; punctuation splits words). In French, Italian and Portuguese a word
with an apostrophe also counts as its part after each apostrophe that has two letters or more, for elision (*enclume*
finds *être entre le marteau et l'enclume*, *occhio* finds *tenere d'occhio*, *aujourd'hui* finds
*jusqu'aujourd'hui*); other languages are left alone (English *y'all* is no *all*). The saying
that is the entry itself is left out.

## The answer

`GET /api/sayings?language=&kind=&q=&offset=&limit=` (signed in, no tokens) answers `{total, kinds, sayings}`:
`kinds` is `[{kind, count}]` in the order above, kinds with no saying left out. `language` is required; an unknown
`kind`, a `q` over 100 characters, a negative `offset` or a `limit` outside 1 to 100 (default 30) is 400 `bad_request`.
`GET /api/entries/{id}/sayings` answers `{sayings}`, `[]` when none. A saying:

- `id`: `<packId>:<line>`, the line counted from 0 among the pack's sayings.
- `text`, `variants` (`[]` when none), `reading`, `kind`, `literal`, `meanings`, `examples` (`[]`), `origin`, `rude`:
  the pack's fields, `""` and `false` when absent.
- `entryId`: the dictionary's word entry of the text, else of the first variant that has one (the entry whose headword
  is that spelling exactly, else the first word entry), `null` when none.
- `characters`: for a chengyu or yojijukugo, each Han character of the text once, in order, as `{char, entryId,
  gloss}`: its character entry (else a word entry written with it alone) and that entry's first meaning (the interface
  language's first), `null` and `""` when no dictionary has it; `[]` for the other kinds. A client shows them as the
  word-by-word meaning when `literal` is empty.
- `source`: `{packId, name, license}`.

A client shows the reading, the literal meaning (or the characters), the meanings, the examples and the origin, offers
"Add to deck" when `entryId` is set, labels a rude saying, and credits the source; it drops a saying it cannot read
rather than failing.

`GET /api/saying-packs` (public) lists the installed packs' credits for the Sources page.
