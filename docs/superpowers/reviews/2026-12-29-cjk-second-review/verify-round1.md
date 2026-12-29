# Verify round 1: CJK content diff

Checked all 134 hunks in content.diff. Gap exercises were checked against their full sentence in the file. I compared every ko-grammar (en) exercise with its ko-grammar-de twin by text, reading, focus and distractors, and all eight file pairs are identical. The checks pass: build-grammar-pack `--check --complete` for zh, ja, ko and ko-de, and `go test ./internal/courses`.

## Changed

- plugins/data/zh-grammar/authored/hsk-1.json, hunk @@ -3275 (the predicate lesson, contrast paragraph)
  - before: "Only dates, ages and prices go without 是 (今天星期三, 我三岁)."
  - after: "Phrases of date, time, age or price can go without 是 (今天星期三, 我三岁)."
  - why: the word "Only" was false. Clock times (现在三点) also form noun predicates without 是, and so, colloquially, does a native place (他北京人). The new sentence keeps the point without the false limit.

## Doubtful but kept

- ja n2-part-b @@ -1495: the new distractor に沿いて is wrong in modern Japanese. It can still be met in old literary style (from 沿ひて), and the sibling exercise already uses 沿いて. Taken as wrong at N2, so kept.
- ko level-3-part-b @@ -181 (en and de): 그럼요 is now read 그럼뇨. This follows the standard pronunciation with ㄴ added. Many speakers actually say [그러묘], so both readings can be defended. Kept.
- ko-culture @@ -2616 (de): "(auf Koreanisch sonst 죽음)" is understandable but a bit loose; the English says "native Korean". It is not wrong, so kept.
- zh hsk-2 @@ -1852: the pattern "subject + 常 + one-syllable verb" is a little strict (常 also comes before two-syllable verbs in writing). The summary says "mostly", and every example fits, so kept.
- ja-goroawase @@ -2715: the new distractor よいふく for 4126 would need 6 read as く, which is not a normal reading. That makes it clearly wrong, which is what a distractor needs, so kept.

All other hunks: OK
