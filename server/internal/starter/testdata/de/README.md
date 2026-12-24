# German Starter test data

A cut of the German packs the Starter set `starter-de.json` is resolved against: every `enwiktionary-de-en`,
`dewiktionary-hr` and `de-hr-ai` entry of a written form the set uses (so every entry the resolver could choose
between), without the entries' attrs (inflection tables). Built by the `german-packs` workflow
(`go run ./tools/germanpacks`) from kaikki.org's extracts of English Wiktionary and German Wiktionary, CC BY-SA 4.0
(credit "English Wiktionary contributors" and "German Wiktionary contributors", via kaikki.org), and from the
project's AI-written Croatian meanings (`de-hr-ai`, CC BY-SA 4.0 with the dictionary it fills). All three are remote
packs, not repository content, so the tests keep this cut.

Rewrite it after the set or the packs change: fetch the packs (`go run ./tools/datapacks fetch -languages de -meanings
hr` from `server/`), then run `QINQIN_DE_PACKS=$PWD/../plugins/data go test ./internal/starter -run
TestWriteGermanFixture` from `server/` and read the diff.
