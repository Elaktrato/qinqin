# Italian Starter test data

A cut of the Italian packs the Starter set `starter-it.json` is resolved against (Italian plan I7): every `it-words`
entry of a written form the set uses (so every entry the resolver could choose between: riso the laughter and the
rice, rosa the flower and the colour), with only its `grammar` and `variety` attrs (no conjugation tables), and those
entries' meanings in `enwiktionary-it-en` and `dewiktionary-it-de`. Built by `go run ./tools/romancepacks build --language it` from
kaikki.org's extracts of English and German Wiktionary, CC BY-SA 4.0 (credit "English Wiktionary contributors",
"German Wiktionary contributors", via kaikki.org; the legal code is `plugins/data/wiktionary-pitch/LICENSE`), with the
project's reviewed overrides of that build (the Starter words' meaning fixes of `gloss-overrides-it.tsv` reach it
when it is rewritten from the next build). `it-words` is a remote pack, not repository content, so the tests keep this cut.

Rewrite it after the set or the packs change: put the release packs (or a `romancepacks` build) in one directory, then
run `QINQIN_IT_PACKS=<dir> go test ./internal/starter -run TestWriteItalianFixture` from `server/` and read the diff.
