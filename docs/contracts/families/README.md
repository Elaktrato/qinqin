# Word families

Which word of a language is made from which (*Fahrer* and *Abfahrt* from *fahren*, *учительница* from *учитель*), so
an entry page can show the words of its family together: learn one, recognise five. Contract 303 (the number is
develop's at merge plus one; see `CHANGELOG.md`).

| Fixture | Rule | Go | Web |
|---|---|---|---|
| [`pack.json`](pack.json) | `families/pack`: reading a `families-tsv` file: comments, repeats, refused files | `internal/families/families_test.go` | — (server only) |
| [`lookup.json`](lookup.json) | `families/lookup`: a word's families from a pack's links (roots, members, depth, the word each comes from, order) | `internal/families/store_test.go` | — (server only) |
| [`answer.json`](answer.json) | `families/answer`: `GET /api/entries/{id}/families` (which words are shown, their order, the entry left out) and a client's lenient decode | `internal/api/handlers_families_test.go` | `lib/entry/families.test.ts` |

## The pack

A pack of type `families`, format `families-tsv`, states one `language` and holds `families.tsv` (or
`families.tsv.gz`): one **link** per line, two tab-separated columns, the word and a word it is made from. Lines that
are blank or start with `#` are skipped, a repeated line counts once, and a word may have several lines (a compound
is made from each of its parts: *Kindergarten* from *Kind* and from *Garten*). A word is 1 to 100 bytes of UTF-8,
without control characters or surrounding space; a word made from itself, a line without exactly two columns, more
than 1,000,000 links or 64 MiB of text refuse the pack. It builds no data package: the server answers per entry.

The bundled packs (`de-families`, `ru-families`, `es-families`, `pt-families`, `fr-families`, `it-families`) are built by
`server/tools/familypacks` from kaikki.org's extracts of English Wiktionary: a word's etymology templates that split it
into words ({{af}}, {{compound}}, {{suffix}}' base, {{ety|…|:af|…}}), its meanings that name a derivation ("agent noun
of", "female equivalent of") and the other word's "Derived terms". Both words are dictionary words of the extract (no
names, phrases, affixes or inflected forms only), the source is more than one letter (Italian *a* in *attraverso*) and
no function word (*über*, *ab*, *не*), and a particle verb is not linked to its particle (*zurückfahren* not from
*zurück*).

## How a word's families are found

1. **The pack**: the installed packs of the entry's language (its primary subtag), by pack id; the first that names
   the word in a link (as word or source) is used.
2. **The spelling**: the word as written when a link names it; else every spelling whose **key** equals the word's
   (lower case, `ё` read as `е`), the first 64 by code point: *Essen* finds *essen* when no link names *Essen*.
3. **The roots**: walk up the links from the spelling, at most 6 links; every word reached that is made from nothing is
   a root (the word itself, when it is made from nothing); the first 24 roots by code point are weighed. A walk that only goes round in a loop takes the spelling as
   its root.
4. **The members** of a root: every word reached walking down the links from it, at most 6 links and 3,000 words, each
   once at its least depth with the word it is made from there (of several at that depth, the first by code point).
   They are listed by depth, then by code point.
5. A root whose members are only the asked spelling(s) is no family. At most 3 families are kept: the most members
   first, then by root (code point).

## The answer

`GET /api/entries/{id}/families` (signed in, no tokens) answers `{"families": [...]}`, `[]` when none. Each family:

- `root`: `{word, from: "", entry}`.
- `words`: up to 24 members, ranked by the installed frequency packs (the first pack's rank that has the word; a word no
  pack ranks after every ranked one), then by depth, among the 96 best-ranked; only members a dictionary of the language
  has as a word entry (the entry whose headword is the member exactly, else the first word entry by id), never the
  entry asked about, and never an entry whose meanings are all rude (vulgar, derogatory: folded sensitive senses,
  `docs/contracts/senses/`). Each is `{word, from, entry}` with `entry` as a word map compound: the entry's base and the
  first gloss of each dictionary, the interface language's first.
- `total`: how many members the family has in all.
- `source`: `{packId, name, license}`.

`entry` is `null` for a root no dictionary has. A client shows each family's root and words, links each word with an
entry to its page, and credits the source; it drops a family or word it cannot read rather than failing.

`GET /api/family-packs` (public) lists the installed packs' credits for the Sources page.
