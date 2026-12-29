# Dictionary answers (#419)

The answers of the dictionary routes the web client reads, as a second client (Android, the offline copies of #455)
must decode them. Each fixture holds one live answer per route, made from a small seeded server; the values are
examples, the **members and their JSON types** are the contract. Server: `server/internal/api/handlers_search.go`,
`handlers_lookup.go`, `handlers_entries.go`, `entry_view.go` and the other handlers named below. Web:
`apps/web/src/lib/api/` and its types (`types.ts`).

Format: `{"version": 1, "rule": "dictionary/<name>", "note": …, "<member>": {"route": "<METHOD> <path>", "answer": …}}`.
Go (`server/internal/api/contract_dictionary_test.go`) seeds a server, calls each route and requires exactly the
fixture's members and value types (an array of the fixture's length element by element, another against the
fixture's first element; an empty array matches only an empty one). Web (`lib/api/*.contract.test.ts`)
answers `fetch` with the fixture, calls the module's function and compares each answer's members with the module's
type: every declared member, plus the members a fixture test names as sent but not read by the web client
(`types.ts` declares only what the web reads; a second client may read them).

## Shared shapes

- **Entry base** (`EntryBase`): `id`, `language`, `kind` (`character` or `word`), `written` (the display form),
  `readings` (`[{type, value, plain, ord}]`, never null), `attrs` (string map, never null), `radicalId` (an entry id
  or null), `updatedAt` (RFC 3339), `deletedAt` (null on every live answer). Search hits, variants, entry bases and
  the characters under a radical carry it.
- Lists are never null: an empty answer is `[]`.

## Fixtures

| File | Routes | Web module |
| --- | --- | --- |
| `search.json` | `GET /api/search` (public): the entry base plus `source` (`written`, `gloss`, a reading type, or `form`: #835, in a language with a live form index, when a query is written as an entry with no meaning of its own, `lemma/README.md` "Variant yields", and is also an inflected form of these words: the query's written entries with a meaning of their own come first, then these words, then the query's entries with no meaning of their own, then every other hit in its order; server only, the device's search has no form index; and, contract 290, the words the lookup reads the whole query as an inflected form of, after the hits written exactly as typed (capitals, stress and accent marks the query adds aside) and #835's words and before every other hit (a word found as a prefix moves up): `comí` finds comer before cómic; an inflection only (also with an attached pronoun; not a spelling or accents alone, a clitic's pronoun, a contraction's part or a variant-only entry); not for `kind=character`, a `scheme` filter, a query with a space, zh or ja; it spends a token of the `lookup` rate limit and is left out, not refused, without one; server only), `mark` (#789: only on a gloss hit found only by vulgar or derogatory meanings, which ranks after the other gloss hits and whose `glosses` are the rude ones that matched; `searchMeaning`, `senses/README.md` "Search from a meaning"), `glosses` (`[{dictionaryId, gloss, glossLanguage}]`: the first gloss of every dictionary, no cap, those glossed in the caller's interface language first, then English; `glossLanguage` is the dictionary's gloss language) and `levels` (`[{scheme, level}]`) | `search.ts` |
| `lookup.json` | `GET /api/lookup` (signed in): the entries at an offset, with `matched`, `start`/`end`, `reasons`, `frequencies` (`display` only when the pack gives one), `senses` (`rich` only for a Yomitan sense) and `levels` (as in search) | `lookup.ts` |
| `entry.json` | `GET /api/entries/{id}` (public; signed in with the caller's overlay and own sentences): the entry base plus `forms`, `senses`, `senseGroups`, `variants`, `badges`, `sentences`, `characters`, `pictureTargets`, `grammar` (the grammar lessons naming the entry among their key words, `grammar/`), `corrections` (only when one applies); `sentences` list the caller's own first, newest first, then pack sentences; `GET /api/entries/{id}/chars`; the sentence routes (`POST …/sentences` 201, `PUT …/translation`, `DELETE` 204) | `entries.ts` |
| `edit.json` | `PUT /api/entries/{id}` (signed in): the caller's overlay replaced, the entry answered as `GET` answers the caller | `edit.ts` |
| `characters.json` | `GET /api/characters` (public): the compact character rows of a language (`i`, `c` always; the other keys only when the character has them) and `stale` only while a re-seed is needed | `characters.ts` |
| `entry-bases.json` | `POST /api/entries/bases` (signed in): the entry bases of up to 500 ids, the overlay applied; `glosses` (strings) and `levels` only when `with` names them | `entryBases.ts` |
| `homophones.json` | `GET /api/entries/{id}/homophones` (signed in): `{homophones}`, each an entry base with `glosses` as in search | `homophones.ts` |
| `schemes.json` | `GET /api/schemes`, `GET /api/schemes/{id}/characters`, `GET /api/schemes/{id}/entries?level=` (public; `&direct=1`, contract 336: only the entries the pack lists, no derived characters, as a words deck studies them, `levels/README.md`) | `schemes.ts` |
