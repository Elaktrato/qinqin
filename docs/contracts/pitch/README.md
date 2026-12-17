# Pitch accent (Japanese)

The pitch-accent pattern of each reading of a Japanese word: where the pitch falls (the downstep), which morae are
high and low, and several accents per reading where a dictionary gives several (#182). The entry page and the cards
draw pitch lines from it (#281). Contract 128.

| Fixture | Rule | Go | Web |
|---|---|---|---|
| [`morae.json`](morae.json) | `pitch/morae`: what a reading is, how it splits into morae, its lookup key | `internal/pitch/pitch_test.go` | `lib/pitch/pitch.test.ts` |
| [`patterns.json`](patterns.json) | `pitch/pattern`: a downstep → the H/L letters of each mora and the particle, and its kind | `internal/pitch/pitch_test.go` | `lib/pitch/pitch.test.ts` |
| [`accents.json`](accents.json) | `pitch/accents`: the accents column (several downsteps, part-of-speech tags) and its canonical form | `internal/pitch/pitch_test.go` | `lib/pitch/pitch.test.ts` |
| [`pack.json`](pack.json) | `pitch/pack`: reading a `pitch-tsv` file: comments, merging, skipped rows, refused files | `internal/pitch/pack_test.go` | — (server only) |
| [`answer.json`](answer.json) | `pitch/answer`: which pack rows belong to an entry's readings, `GET /api/entries/{id}/pitch`, a client's lenient decode | `internal/pitch/store_test.go`, `internal/api/handlers_pitch_test.go` | `lib/pitch/answer.test.ts` |

The fixtures' rows are written for the tests (the accents are those of common dictionaries, facts, not copied rows).

## Notation

- **Mora** (`morae.json`): a reading is hiragana (U+3041–U+3096), katakana (U+30A1–U+30FA) and the long-vowel mark ー
  only. Each kana is one mora, except the small ゃゅょゎぁぃぅぇぉ / ャュョヮァィゥェォ, which join the mora before
  them (きょ, ティ, ヴァ); at the start of a reading a small kana is a mora of its own. っ/ッ, ん/ン, ー and the small
  ヵヶゕゖ are a mora each. The **key** of a reading is the reading with katakana U+30A1–U+30F6 turned into hiragana;
  readings meet on their keys (テレビ and てれび).
- **Downstep** (`patterns.json`): the number of the last high mora before the pitch falls; 0 is no fall (平板). It is
  never above the number of morae.
- **Pattern**: one letter per mora, `H` high or `L` low, and one more for a particle after the word (が, は). For
  downstep 0 the first mora is low and the rest and the particle high (`LHHH`); for 1 the first is high and the rest
  and the particle low (`HLLL`); for n ≥ 2 the first is low, morae 2…n high, the rest and the particle low (`LHHL`
  for 3 of 3 morae, `LHLL` for 2 of 3). The **kind** names it: `heiban` (0), `atamadaka` (1), `odaka` (n = the number
  of morae, n ≥ 2), `nakadaka` (any other). A client draws the line from `pattern` and labels it from `downstep`
  ("downstep after the 2nd mora"; 0: "no downstep"). Odaka and heiban have the same letters on the word's own morae
  and differ only on the particle (`LHL` against `LHH`), so a client must draw the particle to show the difference;
  the speaking feedback (#213) gives no verdict for an odaka word said without a particle.
- The speaking feedback's `PitchAccentPattern {morae, downstep}` (web `lib/speaking/japanese.ts`) uses the same
  numbering; web `accentPatterns` (`lib/pitch/answer.ts`) makes it from a served reading, and #213's `countMorae`
  counts by the mora rule above.
- **Accents** (`accents.json`): a reading can have several accents, the more usual first. A pack writes them as
  `0,2`; a part-of-speech tag in round brackets applies to its item and the untagged items after it: `(副)1,(形動)0`.
  Tags are the source's own labels, served as given (`tag`), never translated by the server.

## The pitch pack

A pack of manifest **type `pitch`**, **format `pitch-tsv`**, one language (Japanese packs: `ja`), uploadable, with one
data file **`pitch.tsv`** or **`pitch.tsv.gz`** (gzip; if both are present the `.gz` is read)
(`docs/contracts/packages/pack-types.json`: registry `pitch_packs`, data package `pitch`).

`pitch.tsv` (`pack.json`): UTF-8; a leading byte order mark and a trailing CR are ignored; blank lines and lines that
start with `#` are skipped. Every other line is three tab-separated columns: **term** (the written word, 1–200
bytes, no control characters), **reading** (kana; empty means the term is its own reading) and **accents**. This is
the layout of Kanjium's `accents.txt`, which an administrator can install unchanged as a local pack (see
`docs/sources.md`).

- A file that breaks the layout is refused whole, naming the line: a wrong number of columns, an empty term, an
  accents column that breaks `accents.json`, no rows at all, more than 1,000,000 rows or more than 64 MiB of text.
- A row whose reading is not kana (`reading`) or whose downstep is past the reading's last mora (`downstep`) is
  **skipped** and counted; the import result says how many rows were skipped.
- A term and reading that repeat are merged into the first row (accents appended, exact repeats dropped). Whenever
  accents are merged (here and in the entry rule below), untagged accents move before tagged ones, keeping their
  order, so the canonical form, where a tag carries over, reads back the same.

The import (Go `pitch.Import`) stores each row with its key and canonical accents (`pitch_accents`); re-importing an
unchanged pack writes nothing (record 0008). The data package `pitch.<packId>` holds the table
`pitch (term, reading, key, accents)` in file order (`docs/contracts/packages/schemas.json`), so an offline client
applies the same matching rule below.

## Which accents belong to an entry (`answer.json` "lookups")

For each **kana reading** of the entry, in the entry's order, leaving out search-only readings (flag `sk`):

1. Only the installed pitch packs of the entry's **language** (primary subtag) count, by pack id. The **first pack
   that has a matching row** for the reading gives all of its accents; packs are never mixed for one reading.
2. A row matches when its key is the reading's key and either its term is one of the entry's written forms, or its
   term is kana with the same key and the entry has no written form or is usually written in kana (JMdict `uk`).
   A word with written forms never takes a kana term's accent otherwise (はし alone does not tell 橋 from 箸).
3. The accents of the matching rows are joined in this order: rows of the forms in the entry's form order, then the
   kana term; an exact repeat (downstep and tag) is dropped.

A reading with no matching row is left out.

## `GET /api/entries/{id}/pitch`

Signed-in users only (401 otherwise), or a read access token (scope `read`, any workspace limit; #504, so the
browser add-on draws the lines); the same answer for every user. An unknown entry is 404.
The answer is `{"pitch": [...]}`, an empty list when nothing matches (any non-Japanese entry, no pack):

```json
{"pitch": [{"reading": "はし", "morae": ["は", "し"],
  "accents": [{"downstep": 2, "kind": "odaka", "pattern": "LHL"}],
  "source": {"packId": "unidic-pitch", "name": "UniDic accent types", "license": "BSD-3-Clause"}}]}
```

- `reading` is the entry's reading as stored (kana; the answer carries no romanisation), `morae` its morae.
- `accents[]`: `downstep`, `kind`, `pattern` and `tag` when the source gives one.
- `source` is the pack the accents come from; the client credits it with its licence wherever it draws the line.
- A client decodes leniently (`answer.json` "decode"): unknown keys are ignored; a reading whose morae are not the
  reading's, with no accents, an accent whose kind or pattern breaks `patterns.json`, or a source without `packId`,
  `name` or `license` is dropped; an answer that is not an object with a `pitch` list shows no pitch. A failed request
  and offline (without the data package) show no pitch either; the service worker does not keep the route.

Many entries at once: `POST /api/entries/bases` with `"with": ["pitch"]` (contract 192, `decks/README.md` "Entry
bases") puts the same `pitch` list on every row; the hear-the-pitch drill sorts its words by kind with it.

`GET /api/pitch-packs` (public, no tokens) lists the installed packs by pack id: `packId`, `name`, `version`,
`language`, `license`, `attribution`, `notice` — the Sources page shows them.
