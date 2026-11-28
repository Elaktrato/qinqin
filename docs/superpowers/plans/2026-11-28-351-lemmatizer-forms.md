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

(filled in during execution, below)

## Execution record

(below)
