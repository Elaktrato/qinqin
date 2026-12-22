# European Portuguese Starter test data

A cut of the Portuguese packs the Starter set `starter-pt.json` is resolved against (#748): every `pt-words` entry of a
written form the set uses (so every entry the resolver could choose between: colher the noun and the verb, sumo the
summit and the juice), with only its `grammar` and `variety` attrs (no conjugation or comparison tables), and those
entries' meanings in `enwiktionary-pt-en` and `dewiktionary-pt-de`. Built by the `portuguese-packs` workflow
(`go run ./tools/portuguesepacks build`) from kaikki.org's extracts of English and German Wiktionary, CC BY-SA 4.0
(credit "English Wiktionary contributors", "German Wiktionary contributors", via kaikki.org; the legal code is
`plugins/data/wiktionary-pitch/LICENSE`), with the project's reviewed overrides. `pt-words` is a remote pack, not
repository content, so the tests keep this cut.

Rewrite it after the set or the packs change: download the workflow's `portuguese-packs` artifact, then run
`QINQIN_PT_PACKS=<artifact dir> go test ./internal/starter -run TestWritePortugueseFixture` from `server/` and read the
diff.
