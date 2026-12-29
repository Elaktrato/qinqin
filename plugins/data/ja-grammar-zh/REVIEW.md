# Review state of ja-grammar-zh

`humanReviewed: false`. **An AI agent wrote the Chinese text; agents acting as Chinese-speaking teachers of Japanese
reviewed it (five rounds); no person has reviewed it.** The lessons, their Japanese examples, readings, gaps,
wrong answers and diagrams are those of `ja-grammar` (reviewed there); this pack adds the Chinese titles,
summaries, patterns, explanations and example translations. The manifest's attribution and notice say so. Licence:
CC BY-SA 4.0 (`LICENSE`).

## How it was made (2026-12-29)

1. **Draft.** One writer agent per fragment (10) wrote the Chinese for Chinese speakers from the English lessons of
   `ja-grammar` after its second teacher review: the same rules, warnings and contrast examples, comparisons with
   Chinese where they help, English-only comparisons dropped.
2. **Review rounds.** A fresh reviewer agent per fragment and round (a Chinese native speaker teaching Japanese at a Chinese university, a different one each round), who did not read earlier
   reports, fixed clear errors in place and listed matters of taste as suggestions. From round 3 on only real errors
   counted as fixes. Rounds were repeated per fragment until a round found no error.

| Round | Fragments reviewed | Fixes |
| ----- | ------------------ | ----- |
| 1     | 10                 | 53    |
| 2     | 10                 | 50    |
| 3     | 10                 | 7     |
| 4     | 6                  | 3     |
| 5     | 3                  | 0     |

The rounds mostly applied pack-wide rules: Japanese person names in their Simplified Chinese forms in the
explanations and translations (中岛, 山口) while quoted Japanese stays as written, さん as 先生 or 女士, Korean names in
the Latin script (Kim 女士), and no shared-kanji calques (a presentation is 报告 or 演讲, not 发表; 部長 is 部门经理, 社長
总经理, 連休 长假). They also replaced calques of the English.
Reports: [`docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ja-zh/`](../../../docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ja-zh/).

3. **Checked by the builder**: `node scripts/build-grammar-pack.mjs --pack ja-grammar-zh --complete` (every lesson,
   example, key word and level of `ja-grammar` present and the Japanese identical, no markup, lengths).

## Not covered

As in `ja-grammar`. Source issues the reviewers found in the English lessons are listed in their reports. A
Chinese speaker's read-through is still welcome.
