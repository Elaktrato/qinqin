# Malay Starter test data

A cut of the Malay packs the Starter set `starter-ms.json` is resolved against (#210): every `enwiktionary-ms-en` and
`ms-en-ai` entry of a written form the set uses (so every entry the resolver could choose between). Built by the
`malay-packs` workflow (`go run ./tools/malaypacks build`) from kaikki.org's extract of English Wiktionary, CC BY-SA 4.0
(credit "English Wiktionary contributors", via kaikki.org), and from the project's reviewed AI-written meanings
(`ms-en-ai`, CC BY-SA 4.0 with the dictionary it fills). Both are remote packs, not repository content, so the tests keep
this cut.

Rewrite it after the set or the packs change: unpack the workflow's `malay-packs` artifact (or the release zips), then
run `QINQIN_MS_PACKS=<dir> go test ./internal/starter -run TestWriteMalayFixture` from `server/` and read the diff.
