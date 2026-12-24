# koreanpacks test data

`krdict/001.xml` is a small excerpt of the Basic Korean Dictionary's full XML export (한국어기초사전, National Institute
of Korean Language, export of 2026-06-19 as mirrored at https://github.com/spellcheck-ko/korean-dict-nikl commit
42c0d01, CC BY-SA 2.0 KR): 31 entries picked to cover the build's rules, with their examples, media links and the
equivalents in languages the packs do not use removed. It has the five homonyms 배 (belly, ship, pear, times, glass),
two homonyms 사랑, the particles 가 and 이 and their homonyms, the ending -아서 and the grammar expressions -거든요 and
-게 되다, a 하다 verb (공부하다), irregular verbs (듣다 ㄷ, 춥다 ㅂ, 모르다 르, 짓다 ㅅ, 그렇다 ㅎ), a word with two
standard pronunciations (맛있다), a pronunciation that differs from the spelling (값 [갑]), a loanword origin
(텔레비전 television), a Hanja-with-Hangul origin (가감하다 加減하다), the copula 이다, and the idioms and proverbs
that the export lists under their head word's id (갈수록 태산, 갈 길이 멀다 under 가다; 배가 부르다; 사랑은
내리사랑). One English lemma (배 pear) holds a stray U+0008, as the real export has a few, so the control-character
stripper is tested.

`overrides.tsv` is the excerpt's meaning-overrides file, empty: the tests build with it (`--overrides`) because the
real `../overrides.tsv` names entries the excerpt lacks, and a build fails on an override that matches nothing.

`pin.json` pins the excerpt as `pin.json` beside the tool pins the real export. `golden/` is the build of the excerpt
(`go test ./tools/koreanpacks -run TestGolden -update` rewrites it after a deliberate change).

`ai/ai-glosses-de.jsonl` is a few answer lines in the format of `../ai-glosses-de.jsonl.gz` for the tests of `aipack`
(`ai_test.go`) against the excerpt's ko-words build: German meanings for six of its words, a line naming the wrong
headword, one naming a key the excerpt lacks, an empty answer, a gloss in Hangul, repeated and padded glosses and a
blank line. Its German was written for qinqin by an AI model (Claude) from the excerpt's krdict equivalents and
definitions (CC BY-SA 2.0 KR, like the excerpt). `golden-ai/` is what aipack makes of it
(`go test ./tools/koreanpacks -run TestAIPackGolden -update`).
