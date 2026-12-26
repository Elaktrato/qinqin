# French Starter test data

A cut of the French packs the Starter set `starter-fr.json` is resolved against: every `fr-words` entry of a written
form the set uses (so every entry the resolver could choose between: livre the book and the pound, souris the mouse
and the smile, rose the flower and the colour), with only its `grammar` and `variety` attrs (no conjugation tables),
and those entries' meanings in `enwiktionary-fr-en` and `dewiktionary-fr-de`. Built by `go run ./tools/romancepacks
build --language fr` from kaikki.org's extracts of English and German Wiktionary, CC BY-SA 4.0 (credit "English
Wiktionary contributors", "German Wiktionary contributors", via kaikki.org; the legal code is
`plugins/data/wiktionary-pitch/LICENSE`), with the project's reviewed overrides of that build (the Starter words'
meaning fixes of `gloss-overrides-fr.tsv` reach it when it is rewritten from the next build). `fr-words` is a remote
pack, not repository content, so the tests keep this cut.

Rewrite it after the set or the packs change: put the release packs (or a `romancepacks` build, or the installed
`plugins/data`) in one directory, then run `QINQIN_FR_PACKS=<dir> go test ./internal/starter -run TestWriteFrenchFixture`
from `server/` and read the diff.
