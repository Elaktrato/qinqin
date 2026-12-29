# Review state of zh-grammar-ko

`humanReviewed: false`. **An AI agent wrote the Korean text; agents acting as Korean-speaking teachers of Chinese
reviewed it (five rounds); no person has reviewed it.** The lessons, their Chinese examples, readings, gaps,
wrong answers and diagrams are those of `zh-grammar` (reviewed there); this pack adds the Korean titles,
summaries, patterns, explanations and example translations. The manifest's attribution and notice say so. Licence:
CC BY-SA 4.0 (`LICENSE`).

## How it was made (2026-12-29)

1. **Draft.** One writer agent per fragment (11) wrote the Korean for Korean speakers from the English lessons of
   `zh-grammar` after its second teacher review: the same rules, warnings and contrast examples, comparisons with
   Korean where they help, English-only comparisons dropped.
2. **Review rounds.** A fresh reviewer agent per fragment and round (a Korean native speaker teaching Chinese to Korean learners), who did not read earlier
   reports, fixed clear errors in place and listed matters of taste as suggestions. From round 3 on only real errors
   counted as fixes. Rounds were repeated per fragment until a round found no error.

| Round | Fragments reviewed | Fixes |
| ----- | ------------------ | ----- |
| 1     | 11                 | 134   |
| 2     | 11                 | 251   |
| 3     | 11                 | 10    |
| 4     | 6                  | 2     |
| 5     | 2                  | 0     |

Round 2's count is high because one reviewer moved about 180 example translations of `hsk-7-9-part-a` from 한다체 to
해요체 or 합니다체, to match the other fragments; the other fixes per fragment are in the reports. Decisions that held
for the whole pack: 합니다체 explanations, glosses in ‘…’, particles after Chinese words by the pinyin reading, Chinese
names in Hangul (베이징, 샤오왕), no 당신 for 你, 격식체 only for Korean speech levels.

Reports:
[`docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/zh-ko/`](../../../docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/zh-ko/).

3. **Checked by the builder**: `node scripts/build-grammar-pack.mjs --pack zh-grammar-ko --complete` (every lesson,
   example, key word and level of `zh-grammar` present and the Chinese identical, no markup, lengths).

## Not covered

As in `zh-grammar`. Source issues the reviewers found in the English lessons are listed in their reports, among them:
`hsk2-together` (its contrast example has 一起 too), `hsk2-verb-complement-phrase` (the 想完面条 remark may be a slip for
吃完面条) and the row-number cross-references in HSK 3 lessons. A
Korean speaker's read-through is still welcome.
