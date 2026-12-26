# Korean Starter test data

A cut of the Korean packs the Starter set `starter-ko.json` is resolved against (#209): every `ko-words` entry of a
written form the set uses (so every entry the resolver could choose between: 사과 the apple and the apology, 차 the tea
and the car, 눈 the eye and the snow), with only its `homonym` and `level` attrs (no related words, sample forms or
grammar notes), and those entries' meanings in `krdict-en`. Built by `go run ./tools/koreanpacks build` from the National
Institute of Korean Language's Basic Korean Dictionary (한국어기초사전, https://krdict.korean.go.kr; the XML export of
2026-06-19 as mirrored at https://github.com/spellcheck-ko/korean-dict-nikl, commit 42c0d01), CC BY-SA 2.0 KR (credit
"National Institute of Korean Language (국립국어원), Basic Korean Dictionary"; the legal code is in the `LICENSE` of
each built pack, and at https://creativecommons.org/licenses/by-sa/2.0/kr/legalcode). `ko-words` is a remote pack (built by `koreanpacks`,
published as a release zip), not repository content, so the tests keep this cut.

Rewrite it after the set or the packs change: build the packs, then run
`QINQIN_KO_PACKS=<build dir> go test ./internal/starter -run TestWriteKoreanFixture` from `server/` and read the diff. Owed: the cut predates the
meaning build's sense rules of the ko-decks review (entities decoded; placeholder, romanization-only and repeated senses
dropped), so it still shows krdict's raw senses until the next Korean data build is at hand.
