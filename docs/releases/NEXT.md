# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut.

## Upgrading

(nothing yet)

## New

- **Japanese vertical text (縦書き)** (#150): a Japanese book can be read top to bottom, right to left, as one column
  that scrolls sideways; Display → **Writing direction**, remembered per book. An epub that declares vertical opens
  that way. Up to two digits stand upright (縦中横); lookup, ruby, highlights, bookmarks, the reading position and read
  aloud work as before. Chinese books are unchanged (contract 72).

- **Find a character by drawing it** (#70): Search → Draw a character, in any stroke order; results follow every stroke
  and open the entry. Dictation cards can be answered by hand (**Write by hand**). New public route
  `GET /api/stroke-shapes?language=` (contract 69).
