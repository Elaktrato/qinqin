# Inflection tables

A dictionary entry can carry its inflection tables as entry attrs (`attrs` of the entry base, `dictionary/`), each
attr a JSON object in a string. The German dictionary packs write them (`server/tools/germanpacks/tables.go`, from
German Wiktionary's inflection tables via kaikki.org); the importer keeps a `json` pack's `attrs` as they are
(`server/internal/dict/import.go`, at most 16 KiB a value; the first line of a word that has an attr gives it).

| Attr | Shape | Example |
| --- | --- | --- |
| `declension` | `{"<number>": {"<case>": [cells]}}`: numbers `singular`, `plural`; cases `nominative`, `genitive`, `dative`, `accusative`; a cell is the article and the form | `{"singular":{"nominative":["das Haus"],"dative":["dem Haus","dem Hause"],…},"plural":{…}}` |
| `conjugation` | tenses `present`, `past` (Präteritum), `perfect`, `subjunctive-ii` (the simple Konjunktiv II), each `{"<person>": [forms]}` with persons `1s` `2s` `3s` `1p` `2p` `3p`; `imperative` (`{"2s": […], "2p": […]}`), `participle` and `auxiliary` (lists) | `{"present":{"1s":["gehe"],…},"participle":["gegangen"],"auxiliary":["sein"]}` |
| `comparison` | `comparative`, `superlative` (lists) | `{"comparative":["besser"],"superlative":["am besten"]}` |

The writer: a noun's number column only when all four cases have a form; a tense only with all six persons, except
the present of a verb whose page has only the overview table with exactly three present forms (ich, du, er/sie/es, a shared form kept twice); alternative spellings, passive,
Konjunktiv I, the pluperfect and the futures are not tabled. Keys are sorted (Go's JSON), forms in the source's order.

The reader (`tables.json` `cases`, web `lib/entry/inflection.ts`): a value that is not a JSON object, or a member
that should be a list and is not, is no table (`null`); an unknown member, number, case, tense or person is skipped,
and so is a non-string form; an empty list is skipped. Rows come in the table order above, whatever the key order.
