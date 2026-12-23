# ptfrequency test data

Hand-made, for the tests of `server/tools/ptfrequency` (#737): `pt-words/` is a pt-words pack in the shape
`portuguesepacks build` (P2, #736) is expected to write (`dictionary.json` entries with `written`, `key`, `pos` and
attrs `variety` and the tables of `tableAttrs`), `list.txt` a list in FrequencyWords' format, `pin.json` its pin,
`stoplist.tsv` and `spellings.tsv` small versions of the reviewed files, and `golden/` the expected output
(`go test ./tools/ptfrequency -update` rewrites it). Written for qinqin; no third-party data.

For the levels command (#743): `levels-placements.tsv` is a small placements file (placed words, a `-` line, and lines
the build must refuse: a pre-1990 spelling, Brazilian words, a word `pt-words` lacks); the levels are built from
`pt-words/` and the golden `pt-frequency` (`golden/pt-frequency`), and `golden-levels/` is the expected output (`go test
./tools/ptfrequency -update` rewrites it).
