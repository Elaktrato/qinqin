# Words that go together

A word's typical partners in short phrases (*eine Entscheidung treffen*, *bissiger Hund*, 打电话, 電話を切る), so an
entry page can show how the word is used, and the collocation drill can ask which partner goes with it. Contract 321
(the number is develop's at merge plus one; see `CHANGELOG.md`).

| Fixture | Rule | Go | Web |
|---|---|---|---|
| [`pack.json`](pack.json) | `collocations/pack`: reading a `collocations-tsv` file: comments, repeats, refused files | `internal/collocations/collocations_test.go` | — (server only) |
| [`choices.json`](choices.json) | `collocations/choices`: the wrong choices of a drill question (side, likeness, the word's own partners left out) | `internal/collocations/collocations_test.go` | — (server only) |
| [`answer.json`](answer.json) | `collocations/answer`: `GET /api/entries/{id}/collocations`, `POST /api/drills/collocations/words` and a client's lenient decode | `internal/api/handlers_collocations_test.go` | `lib/entry/collocations.test.ts` |

## The pack

A pack of type `collocations`, format `collocations-tsv`, states one `language` and holds `collocations.tsv` (or
`collocations.tsv.gz`): one **phrase** per line, five tab-separated columns:

1. the **word** the phrase is listed under (*Entscheidung*),
2. the **phrase** (*eine Entscheidung treffen*),
3. the **partner**: the part of the phrase that goes with the word, written in the phrase exactly so (*treffen*),
4. the phrase's **reading** (pinyin, kana; may be empty),
5. its **meaning** in English (may be empty).

Lines that are blank or start with `#` are skipped, and a repeated word and phrase counts once (the first line). A
phrase may stand under several words (*eine Entscheidung treffen* under *Entscheidung* with the partner *treffen*,
and under *treffen* with the partner *Entscheidung*). A word or partner is 1 to 100 bytes, a phrase 1 to 200, a reading
at most 200 and a meaning at most 300, of UTF-8 without control characters or surrounding space. A line without five
columns, a partner the phrase does not hold, a phrase that is only its word or its partner (or a partner that is the
word), more than 1,000 phrases of one word, more than 1,000,000 rows or 64 MiB of text refuse the pack. It builds no data package: the server answers per
entry.

The bundled packs are built by `server/tools/collocationpacks`:

- `zh-collocations`: the short usage examples of English Wiktionary's Chinese entries (kaikki.org's extract): Mandarin,
  in simplified characters, 2 to 8 characters, the head word at the start or the end, two words of pinyin.
- `ja-collocations`: JMdict's expressions that are a noun, を, が or に, and a verb or adjective, both JMdict words.
- `de-collocations`: the "Charakteristische Wortkombinationen" of German Wiktionary's German entries (the
  pages-articles dump), cut into phrases with one partner each.
- `es-`, `pt-`, `fr-`, `it-`, `ru-`, `en-` and `lt-collocations`: the short usage examples of English Wiktionary's
  entries (kaikki.org's extracts): 2 to 4 words, the head word (in the language's frequency pack, but for Lithuanian)
  and one partner besides function words; Russian and Lithuanian stress marks only in the reading.
- `ko-collocations`: the two-word phrase examples (구) of the Basic Korean Dictionary, a noun with its particle.

The packs of those eight languages list at most 30 phrases a word.

Each phrase is also listed under its partner when the partner is a word of the source.

## How a word's phrases are found

The installed packs of the entry's language (its primary subtag), by pack id: the first that lists the entry's
headword exactly; else, except in German, the first that lists its **key** (lower case, `ё` read as `е`; German letter case tells
words apart: *leben* never gets the phrases of *Leben*). The phrases are that pack's rows
of the word, in file order (at most 1,000, also when the key joins several spellings).

## The answer

`GET /api/entries/{id}/collocations` (signed in, no tokens) answers `{"collocations": [...], "total": n, "source":
{packId, name, license}}`: up to 40 phrases, each `{phrase, partner, reading, meaning}`, how many the pack has, and the
pack's credit. None is `{"collocations": [], "total": 0, "source": null}`.

A client shows the phrases with the partner marked, the reading and meaning when present, and credits the source; it
drops a phrase without a partner or whose partner it does not hold, reads a missing reading or meaning as empty, and
reads an unreadable answer as none.

`GET /api/collocation-packs` (public) lists the installed packs' credits for the Sources page.

## The drill's words

`POST /api/drills/collocations/words {"ids": [...]}` (signed in, no tokens; 1 to 500 entry ids) answers `{"words":
[...]}`: each asked entry whose headword a pack lists, once, in the order asked, as `{id, word, language,
collocations}`, with up to its first 3 phrases. Each phrase is `{phrase, partner, reading, meaning, choices}`: the
partner and 3 **wrong choices**, in an order fixed by the phrase. A phrase with fewer than 4 choices is left out
(only the entry's first 12 phrases are tried), and an entry with no phrase left too. A request spends a token of the
caller's `lookup` bucket, like `GET /api/lookup`: without one it is `429 rate_limited`.

The wrong choices come from the pack's 3,000 partners that most phrases share (each with the side of its first
phrase), worked out once per pack content and kept by the server. They are partners of other words of the same pack that stand on the same side of their word as the
partner does of this one (before it: *falsche* Entscheidung; after it: Entscheidung *treffen*; a phrase that does not
write the word as the pack spells it counts the partner as after the word unless the phrase starts with it). Never one
of the word's own partners, nor a text the phrase holds. The most alike come first: the same last two characters, the
same last one, the same capitalisation and the same length each count one; ties go by a hash of the phrase and the
candidate.

The drill (`collocations`, mode `choose`) hides the partner in the phrase and asks for it among the choices; right is
Good, wrong Again. Its item key is `<entryId>:<phrase>` with `_` for each run of white space (`7:eine_Entscheidung_treffen`; a
phrase too long for a 200-code-point key is not asked), so a phrase keeps its
schedule when a pack update adds, drops or reorders phrases.
