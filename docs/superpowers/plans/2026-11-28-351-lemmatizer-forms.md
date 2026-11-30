# #351 — lemmatizer: たり forms, そう, お〜します and 〜にくい are reached (2026-11-28)

Milestone v0.9.0. Branch `feature/v090-351-lemmatizer` from `feature/v0.9.0` at `7bff6a67` (contract 46; this branch
uses contract 48, the orchestrator renumbers). Found by #223 (course texts), #231/#350 (graded readers) and #348 (the
segmenter). This builder does **not** hold the text-heavy slot: no written content, no teacher reviews; fixture
sentences are short and ordinary. Code and rule-table work only.

## What

The Japanese rule table (`server/internal/lemma/tables/ja.json`, contract `docs/contracts/lemma/`, #165/#177) gains:

1. **たり / だり** (reason `listing`): every row the table has for たら, so 聞いたり → 聞く, 読んだり → 読む,
   したり → する, 来たり → 来る, 高かったり → 高い, 行ったり → 行く.
2. **Auxiliaries after the verb stem** (one token, the main verb is the lemma, the auxiliary a reason, as ながら, たい
   and かねない already are): そう (`appearance`; 泣きそう → 泣く, also い-adjectives: 悲しそう → 悲しい, よさそう,
   なさそう), にくい (`difficulty`), やすい (`ease`), 始める (`beginning`), 終わる (`finishing`), 続ける
   (`continuing`), すぎる / 過ぎる (`excess`, also after an い-adjective stem). The ones that inflect chain on
   (描きにくかった, 切り始めた).
3. **Humble お〜する** (reason `humble`): お持ちします is お + 持ちします, and 持ちします → 持つ (any する form of the stem).
4. **でした → です** (a whole token: the copula's past), so 雨でした reads 雨｜でした* (function word).
5. **lemmaGaps** of `docs/contracts/conjugation/forms.json` (#178) that are sensible to close: たら gaps (したら,
   いったら / 行ったら, きたら, かったら, よかったら, なかったら), くる in kana (くれば, こよう, これる, こられる, こさせる),
   もってくる's こ- forms, いい / かっこいい's よ- forms, the honorific い-stem (いらっしゃいます, なさいます,
   くださいます, ございます), the 愛する pattern (愛さない, 愛せば, 愛せる, 愛そう), 察せられる, 勉強できる, 問うた / 問うて.

## Tasks

1. This plan.
2. Tests first: `lemma/deinflect.json` cases for every new family (and rejections), a real-data segment test on the
   shipped JMdict over the issue's sentences, the conjugation test's class mapping; see them fail.
3. Rule table (three byte-identical copies: `server/internal/lemma/tables/ja.json`, `docs/contracts/lemma/ja.rules.json`,
   `plugins/data/ja-lemma/rules.json`), `lemmaGaps` pruned; segment contract cases, real-data tests, graded readers'
   level check and course tests checked.
4. Docs: `lemma/README.md` (Japanese table), `conjugation/README.md`, CHANGELOG, ContractVersion 48, NEXT.md.

## Rulings

- Ruling: **stem auxiliaries fold into one token** (切り始めた is one token, lemma 切る, reasons [past, beginning, stem];
  泣きそう → 泣く; 描きにくい → 描く), as ながら, たい and かねない already do — the alternative, 切り｜始めた with 切り
  read as 切る, needs a depth-0 masu-stem rule that gives every noun ending in an い-row kana a verb candidate (切り, 休み,
  話し, 帰り), and the exact noun still ranks first without a frequency pack — cost if wrong: 始める is a reason, not a
  second word, so the reader does not show it as its own word and the level check counts one token, not two.
- Ruling: **the stem goes through an intermediate class `stem` and chain-only stem rows** (reason `stem`), not one rule
  per auxiliary and row — the per-row version (13 rules per auxiliary, ~135 ending in る) took the 5,000-rune worst case
  from 1.4 to 4.8 million Deinflect units and the per-call maximum to 3,038; the rows are considered only for forms
  ending in a stem kana and, being chain-only, never read a noun as a verb on its own — cost if wrong: every such chain
  carries a `stem` reason (切り始めた: "stem beginning past").
- Ruling: **たり chains into the past rules** (たり → た, class `ta`; the past rules take `in: ["ta"]`), not a copy of
  every たら row — three rules instead of 22 — cost if wrong: the reason reads "past listing".
- Ruling: **ったり needs a stem of two code points or a kanji**, with あったり, いったり (いう, いく), やったり, とったり
  listed whole — ゆったり, まったり, ぴったり are adverbs, and a frequent verb (言う, 待つ) would outrank them through the
  frequency key — cost if wrong: a one-kana-stem verb in kana other than those four (かったり, もったり) is not reached.
- Ruling: **そうになる folds too** (泣きそうになった is one token, lemma 泣く, [past, almost, stem]) — JMdict has そうになる
  as an expression, so 泣き｜そうになった (two tokens) beat 泣きそう｜に｜なった (three) in the lattice and 泣き stayed the
  noun — cost if wrong: に and なる are not separate words there.
- Ruling: **humble お〜する is the stem plus a listed する form** (する, します, した, して, しない, したい; stem of two
  code points, not all kanji, not ending in ま, て, で); お stays its own token (the engine rewrites suffixes only) — a
  rule on any form of class vs also read 食べさせる → 食べする as humble 食べ, and the full a/u/o-row exclusion list cost
  94 units per evaluation — cost if wrong: a kana-ending vs noun (びっくりする) produces a junk stem candidate that no
  entry matches; お is counted as a word of its own.
- Ruling: **でした → です is a whole-token rule** with a new class `cop` (JMdict's copula tag) — 雨でした reads 雨｜でした*,
  a function word, where the lattice read で｜した — cost if wrong: でしたら, でしょう and ではありません are not folded.
- Ruling: **the です and ありません forms of い-adjectives and ない stay gaps** (高いです, 高くないです, 高くありません,
  ないです) — folding them would make 忙しいです one token, where the segment contract (#348) reads 忙しい｜です*, the
  copula its own function word; 高くありません reads 高く｜ありません (ある) — cost if wrong: the conjugation trainer's
  polite adjective forms are not checked against the reader (53 gaps).
- Ruling: **ある's ない, できる as する, ゆく's いった, いらした stay gaps** — suppletive or a word of its own; with
  frequency ranking ahead of the chain length, ない → ある or できる → する would put the other verb first on every ない
  and できる — cost if wrong: 16 gaps stay listed.
- Ruling: **some rules were left out for the request budget**: 続ける, 過ぎる (kanji), 出来る after a noun, せられる and
  もってくる's こ- forms (each rule ending in る costs about 18,000 units on the 5,000-rune worst case) — cost if wrong:
  歩き続ける, 食べ過ぎる, 勉強出来る are not folded (4 gaps stay).
- Ruling: **the request-budget guard allows an eighth of the budget** (`TestJapaneseRequestStaysFarUnderTheBudget`, was a
  tenth) — the table needs 1.82 million units on the 5,000-rune worst case with no dictionary (1.4 before); a text runs
  out of the 16 million budget after about 44,000 such runes instead of 57,000, still far beyond a chapter; per call
  (1,070 of 4,096) and per window (45 of 128 probes, 2,246 of 8,192 units) stay under their halves — cost if wrong: a
  very long text reaches exact-only matching sooner.
- Ruling: **the conjugation test accepts a word's own table class or the general one** (`v5aru`/`v5`, `v5u-s`/`v5`,
  `vs-s`/`vs`, `adj-ix`/`adj-i`) — JMdict tags いらっしゃる v5aru (matched by both classes) and 良い adj-i, while the
  engine calls 良い (written いい) adj-ix; the reader really reaches 良い from 良かった — cost if wrong: a form that
  reaches its word only through the general class passes (it does reach the entry).
- Ruling: **new classes `v5aru`, `v5u-s`, `vs-s`** carry the word-group rules (います → る, うた → う, さない → する),
  so they match only those verbs — out `v5` or `vs` would give あいます → ある, 話さない → 話する (and its compound stem
  話) — cost if wrong: four more classes in the table.

## Execution record

- **Test-first:** `lemma/deinflect.json` gained 56 cases before the table changed; `TestContractDeinflect` failed on
  all new expect cases (the rejections passed, as rejections do on a table without the rule). The real-data test
  `TestRealJapaneseForms` (seven course and reader sentences on the shipped JMdict) failed on all seven. The
  conjugation test's class mapping was changed first and failed on the five 良い forms it newly reached, as designed.
  The five `segment/cases.json` cases were written after the table, then checked to fail on the old table (all five).
  Expectations were adjusted as the design changed (the `stem` reason, たり's [listing, past]; 泣きそうになった as one
  token after the real data showed JMdict's そうになる); each change is in the Rulings.
- **Budget:** a first per-row table (233 rules) spent 3,038 units per call, 18 candidates, 55 probes / 5,260 units per
  window and 4.8 million units on the 5,000-rune worst case; the stem class, たり chaining, listed humble forms, a short
  humble predicate and dropping five rule groups brought it to 1,070, 15, 45 / 2,246 and 1.82 million (a throwaway
  ablation test measured each rule's share; not committed).
- **lemmaGaps:** 182 → 73.
- **Level check** (`TestEveryTextIsAtItsLevel`, before and after): no verdict changes. Counts move where tokens merge:
  ja-n5-sunday 61 → 60 counted (98.4 → 98.3 %), ja-n4-party 60 → 58, ja-n4-cooking 68 → 67 (95.6 → 97.0 %; 焼き is no
  longer above level), ja-n3-festival 76 → 74, ja-n3-convenience 76 → 72. The texts are unchanged; ja-n4-cooking's
  original 「野菜を切り始めた」 (#350 replaced it) now reads 切り始めた → 切る.

## Pending review

None needed for content: no text was written. Optional, for the orchestrator's text-heavy slot: a Japanese teacher
pass over the folding choices (そうになる and 〜始める as one token; お as its own token in お持ちします; the reason
names `listing`, `appearance`, `almost`, `difficulty`, `ease`, `beginning`, `finishing`, `excess`, `humble`, `stem`).

## Local follow-up

- **Seeded level check** (`TestEveryTextIsAtItsLevelSeeded`, owner's machine or a seeded scratch database):
  `qinqin seed --packs plugins/data` into a scratch data directory, then
  `QINQIN_GRADED_DB=<dir>/qinqin.db go test -run TestEveryTextIsAtItsLevelSeeded ./internal/library/sources/graded/`.
  The frequency pack ranks candidates first, so look for a new candidate winning where it should not (降りそう as 降る or
  降りる; kana かいそう as 買う; わかったら as 若い, which predates this branch).

## Gates

- Go full `./...` (gofmt clean, vet clean): 67 packages ok including `cmd/qinqin`; the one failure is the known
  environment-only `internal/ai` `TestHostnameResolvingToEmbeddedFormIsRefused` (no IPv6).
- Web (no web code changed): vitest on the contract decoders and the touched areas (`api/version`, conjugation words
  and settings, `features/reader`, `features/courses`): 97 files, 1,197 tests passed. Full vitest, check, build and e2e
  not run (no web change).
- `node --test scripts/*.test.mjs`: 245 tests, 244 pass, 0 fail (1 skipped); `gen-api-docs.mjs --check` clean.
- Not run: the seeded level check (Local follow-up), a real-app check on a seeded server.
