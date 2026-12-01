# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut.

## Upgrading

(nothing yet)

## New

- **Wiktionary converter** (#202, maintainers): `server/tools/wiktionary` turns kaikki.org extracts of English
  Wiktionary into packs: the character origins for #230 (`han-origins-wiktionary`, CC BY-SA 4.0, generated once the
  owner pins the Chinese extract) and, for local use, a dictionary from any language. The origin record is contract 74.
- **Find a character by drawing it** (#70): Search → Draw a character, in any stroke order; results follow every stroke
  and open the entry. Dictation cards can be answered by hand (**Write by hand**). New public route
  `GET /api/stroke-shapes?language=` (contract 69).
