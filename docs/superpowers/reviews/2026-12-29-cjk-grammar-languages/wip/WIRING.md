# Wiring a finished CJK grammar twin into the repo

Done once for ko-grammar-hr in commit 4d8fe4f86 (branch claude/project-thread-ug2zgq, local only, not pushed).
The limit raise (maxAlternates 16) and the twin mechanism are already in that commit; later packs only repeat steps 1-6.

## Files touched in 4d8fe4f86

Mechanism and limit (once only):
- scripts/grammar-twins.mjs (copied byte-for-byte from /mnt/project-files/grammar-twins/)
- scripts/build-grammar-pack.mjs (build-grammar-pack-main.diff applied byte-for-byte)
- server/internal/courses/course.go (maxAlternates 8 -> 16, doc comment), server/internal/courses/grammar_languages_test.go (new)
- docs/contracts/courses/README.md ("at most 16 packs, 16 languages each")
- server/internal/api/version.go (ContractVersion 329), docs/contracts/version/version.json (contract 329),
  docs/contracts/CHANGELOG.md (entry "contract 329"; renumber all three at merge = develop's + 1)
- scripts/build-grammar-pack.test.mjs (twin test for ko-grammar-hr at the end)
- scripts/check-sources.test.mjs (rule o allowed glosses: added 'hr'; add more codes when a Korean twin in another
  language comes: the test only accepts en, de, es, hr for KOREAN_PACKS)

Per pack (ko-grammar-hr):
- plugins/data/ko-grammar-hr/{manifest.json,LICENSE,ATTRIBUTION.md,REVIEW.md,COVERAGE.md,lessons.json,authored/*.json,authored/twin.json}
- plugins/data/ko-{course,travel,culture}/course.json (grammarLanguages "hr": "ko-grammar-hr") + their ATTRIBUTION.md
- server/cmd/qinqin/seed_notice_test.go (notice phrases), server/cmd/qinqin/autoseed_grammar_test.go (list per language)
- server/internal/grammar/translation_test.go (id -> {gloss, translationOf}), server/internal/grammar/bundled_test.go
  (TestBundledKoreanGrammarPacks now loops over ids; checkSameExamples per twin)
- scripts/check-sources.mjs (bundled list ~line 108 and map ~line 684: { kind: 'project', gloss: 'hr', licence: 'CC BY-SA 4.0' })
- Dockerfile (comment ~line 219), LICENSING.md (line ~93 list and ~497 table row), docs/sources.md (pack paragraph,
  "Bundled (committed)" sentence of the language section, table row in the language section), docs/wiki/Grammar-lessons.md,
  docs/wiki/Data-pack-format.md (glossLanguage examples), docs/wiki/Data-and-licences.md (table row + "What comes with
  the server"), docs/wiki/Courses.md, docs/contracts/grammar/README.md (translationOf examples), plugins/data/README.md (row)
- docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/{README.md (table row per pack), BRIEF-*.md, <pair>/r1..rN}

## Recipe for the next pack (example zh-grammar-de)

1. `cd /home/user/qinqin; D=plugins/data/zh-grammar-de; mkdir -p $D`
   `python3 /home/user/work/tools/sheet.py merge plugins/data/zh-grammar /home/user/work/out/zh-de $D`
   (arg order: <src-pack-dir> <sheets-dir> <dst-pack-dir>; it also copies authored/diagrams.json for zh/ja, which is
   language-neutral; row labels stay English like ko-grammar-de's).
2. authored/twin.json: {"of": "<PACKS key: zh | ja | ko>", "heading": "# Chinese grammar explained in German — coverage",
   "source": "<one line in English + the source pack's SOURCE_TAIL text>", "levels": {<every level id of the source>:
   "<name in the explanation language>"}}. Level ids: zh LEVELS (hsk-1 ... hsk-7-9), ja JA_LEVELS (n5 ... n1), ko
   level-1..4. Look at the source's level names in scripts/build-grammar-pack.mjs and translate them.
3. Build the source first, then the twin: `node scripts/build-grammar-pack.mjs --pack zh --complete` then
   `node scripts/build-grammar-pack.mjs --pack zh-grammar-de --complete`. The source rebuild must leave its
   lessons.json unchanged (git status).
4. manifest.json, LICENSE (copy from ko-grammar-hr, same CC BY-SA text), ATTRIBUTION.md, REVIEW.md (round table from
   `grep -h "FIXES" /home/user/work/reviews/<pair>/r*/*.md`). Name: German "Chinesische Grammatik auf Deutsch (HSK 1–9)",
   Croatian "Kineska gramatika na hrvatskom (HSK 1–9)", etc. The notice text must contain the phrases you put into
   seed_notice_test.go.
5. Courses: zh has no grammarLanguages yet. Add `"grammarLanguages": {"zh-grammar": {"de": "zh-grammar-de", ...}}`
   to zh-course, zh-travel, zh-culture, zh-business; for ja: ja-course, ja-culture, ja-goroawase, ja-keigo, ja-travel,
   ja-yakuwarigo (they name ja-grammar points; ja-course may also name ja-grammar-openjlpt: map only ja-grammar). Check
   whether a course.json is generated (its ATTRIBUTION.md says "edit the generator"); the generators are outside the
   repo, so edit the JSON and say so. Update each course's ATTRIBUTION.md sentence on grammar and docs/wiki/Courses.md.
6. Tests and docs as in the per-pack list above. zh: add a twin test like TestBundledKoreanGrammarPacks (or call
   checkSameExamples(t, "zh-grammar", "zh-grammar-de") from a new test); TestBundledGrammarPack imports only
   zh-grammar into an empty DB, so its "1 pack" check stays right. translation_test: add "zh-grammar-de": {"de",
   "zh-grammar"}. autoseed_grammar_test: the zh entry list gets every twin (check the current entry first; zh may not be
   listed yet). check-sources: KOREAN_PACKS-like rule-o tests exist per language; grep the test file for the
   language's pack table and allow the new gloss codes.
7. Checks: `go test -count=1 ./internal/grammar/... ./internal/courses/... ./cmd/qinqin/ ./internal/api/ -run 'TestVersion|Changelog'`,
   `node --test scripts/build-grammar-pack.test.mjs scripts/check-sources.test.mjs`, `node scripts/check-sources.mjs`
   (needs `make data`, done in this container), gofmt -l, `cd apps/web && npx vitest run tests/repo/` (node_modules
   installed). Pre-existing on this base: wikiDocs.test.ts fails 2 anchors (#practice-exams-japanese-chinese-german-and-korean),
   not ours. Prettier does not govern scripts/*.mjs (unchanged files fail it too).

## Notes
- Sizes: each zh twin adds ~1.5 MB lessons.json + ~1.5 MB authored (uncompressed), ja ~1.1 MB each.
- Seeding: every grammar pack of a study language is seeded; measure seed time for zh with many twins before adding 11.
- The round-2 commit d99fb4977 sits under 4d8fe4f86; drop it when rebasing onto develop after the round-2 PR merges.

## Done for zh-grammar-de and zh-grammar-hr (commit 9aa3a1fb9)
- Same touchpoints as ko-hr, plus: zh courses (zh-course, zh-travel, zh-culture, zh-business) got grammarLanguages
  via json load/dump (indent=1, round-trips byte-identical) and a sentence in each ATTRIBUTION.md (the generators
  live outside the repo: the entry must also go into gen.py when it is at hand); new Go test
  TestBundledChineseGrammarTwins in bundled_test.go (levels, lesson ids, no sameAs, checkSameExamples) — add the next
  zh twins to its id list; JS test 'the committed Chinese twins resolve…' in build-grammar-pack.test.mjs — add them
  there too; check-sources has no Chinese pack map, only PROJECT_PACKS.
- The builder caps a title at 120 characters (German ran over once: fixed in the repo's authored file only, so
  /home/user/work/out/zh-de/hsk-7-9-part-b.json still has the long title of hsk79-multiple-clauses; re-merging from
  out/ would bring it back). Check titles before merging: python over out/<pair>/*.json, len(title) <= 120.
- Seeding measured: /home/user/work/tools/SEED-MEASURE.md (12 zh grammar packs ≈ +2–10 s fresh, +23 MB DB, no RSS).
- For ja twins: ja courses ja-course, ja-culture, ja-goroawase, ja-keigo, ja-travel, ja-yakuwarigo; map only ja-grammar.

## Done for ja-grammar-de (commit 0e610f34f)
- bundled_test.go: checkGrammarTwins(t, src, twins...) now serves zh and ja (TestBundledChineseGrammarTwins,
  TestBundledJapaneseGrammarTwins): add a new twin id there. JS test for ja twins at the end of build-grammar-pack.test.mjs.
- ja courses (6) got grammarLanguages {"ja-grammar": {"de": ...}} via json indent=1 round-trip; ATTRIBUTION sentence each.
- autoseed test gained a "ja" entry. zh twins' LICENSE said "Hangul pronunciations" (copied from ko): fixed to "readings".
- out/zh-de/hsk-7-9-part-b.json now carries the repo's shortened title (re-merge is byte-identical).
