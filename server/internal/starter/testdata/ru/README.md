# Russian Starter test data

A cut of the Russian packs the Starter set `starter-ru.json` is resolved against (#724): every `ru-words` entry of a
written form the set uses (so every entry the resolver could choose between: бе́лый the adjective and the noun, писа́ть
and пи́сать), without its declension and conjugation tables, and those entries' meanings in `openrussian-en` and
`openrussian-de`. Built from OpenRussian's published export (https://github.com/Badestrand/russian-dictionary at commit
50e210c, CC BY-SA 4.0; the legal code is `server/tools/russianpacks/testdata/openrussian/LICENSE`) by
`go run ./tools/russianpacks build`, with the project's reviewed corrections; credit "OpenRussian.org and its
contributors". `ru-words` is a remote pack, not repository content, so the tests keep this cut.

Rewrite it after the set or the packs change: build the packs, then run
`QINQIN_RU_PACKS=<build dir> go test ./internal/starter -run TestWriteRussianFixture` from `server/` and read the diff.
