# Spanish Starter test data

A cut of the Spanish packs the Starter set `starter-es.json` is resolved against (#207): every `es-words` entry of a
written form the set uses (so every entry the resolver could choose between: café the adjective and the noun, helado
the adjective and the ice cream), with only its `grammar` and `variety` attrs (no conjugation tables), and those
entries' meanings in `enwiktionary-es-en` and `dewiktionary-es-de`. Built by `go run ./tools/spanishpacks` from
kaikki.org's extracts of English and German Wiktionary, CC BY-SA 4.0 (credit "English Wiktionary contributors",
"German Wiktionary contributors", via kaikki.org; the legal code is `plugins/data/wiktionary-pitch/LICENSE`), with the
project's reviewed overrides. `es-words` is a remote pack, not repository content, so the tests keep this cut.

Rewrite it after the set or the packs change: put the release packs (or a `spanishpacks` build) in one directory, then
run `QINQIN_ES_PACKS=<dir> go test ./internal/starter -run TestWriteSpanishFixture` from `server/` and read the diff.
