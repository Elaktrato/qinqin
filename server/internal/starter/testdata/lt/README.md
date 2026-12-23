# Lithuanian Starter test data

A cut of the Lithuanian packs the Starter set `starter-lt.json` is resolved against (#206): every `lt-words` and
`lt-words-ai` entry of a written form the set uses (so every entry the resolver could choose between), without its
tables, and those entries' meanings in `enwiktionary-lt-en`, `lt-en-ai`, `dewiktionary-lt-de` and `lt-de-ai`. Built by
the `lithuanian-packs` workflow (`go run ./tools/lithuanianpacks build`) from kaikki.org's extracts of English and
German Wiktionary, CC BY-SA 4.0 (credit "English Wiktionary contributors" and "German Wiktionary contributors", via
kaikki.org), and from the project's reviewed AI-written words and meanings (`lt-words-ai`, `lt-en-ai`, `lt-de-ai`,
CC BY-SA 4.0 with the dictionaries they fill). All are remote packs, not repository content, so the tests keep this cut.

Rewrite it after the set or the packs change: unpack the workflow's `lithuanian-packs-release` artifact (or the release
zips), then run `QINQIN_LT_PACKS=<dir> go test ./internal/starter -run TestWriteLithuanianFixture` from `server/` and
read the diff.
