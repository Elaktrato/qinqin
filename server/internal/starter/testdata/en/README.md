# English Starter test data

A cut of the English packs the Starter set `starter-en.json` is resolved against: every `en-words` entry of a written
form the set uses (so every entry the resolver could choose between: cat the noun, the verb and the adjective), with
only its `variety` attr (a word of North America only is `US`), and those entries' meanings in `enwiktionary-en-en`
(English definitions), `dewiktionary-en-de` (German), `enwiktionary-en-hr` and `en-hr-ai` (Croatian). Built by the
`english-packs` workflow (`go run ./tools/englishpacks`) from kaikki.org's extracts of English and German Wiktionary,
CC BY-SA 4.0 (credit "English Wiktionary contributors" and "German Wiktionary contributors", via kaikki.org; the legal
code is `plugins/data/wiktionary-pitch/LICENSE`), with the project's reviewed overrides, and from the project's
AI-written Croatian meanings (`en-hr-ai`, CC BY-SA 4.0 with the dictionary it fills). All five are remote packs, not
repository content, so the tests keep this cut.

Rewrite it after the set or the packs change: put the release packs (or an `englishpacks` build) in one directory, then
run `QINQIN_EN_PACKS=<dir> go test ./internal/starter -run TestWriteEnglishFixture` from `server/` and read the diff.
