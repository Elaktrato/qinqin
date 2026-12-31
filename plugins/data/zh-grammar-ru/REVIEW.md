# Review state of zh-grammar-ru

`humanReviewed: false`. **An AI agent wrote the Russian text; agents acting as Russian-speaking teachers of Chinese
reviewed it (five rounds); no person has reviewed it.** The lessons, their Chinese examples, readings, gaps,
wrong answers and diagrams are those of `zh-grammar` (reviewed there); this pack adds the Russian titles,
summaries, patterns, explanations and example translations. The manifest's attribution and notice say so. Licence:
CC BY-SA 4.0 (`LICENSE`).

## How it was made (2026-12-29)

1. **Draft.** One writer agent per fragment (11) wrote the Russian for Russian speakers from the English lessons of
   `zh-grammar` after its second teacher review: the same rules, warnings and contrast examples, comparisons with
   Russian where they help (verbal aspect against 了 and 过, the missing copula of the present, cases against
   prepositions and word order, вы against 您),
   English-only comparisons dropped.
2. **Review rounds.** A fresh reviewer agent per fragment and round (a Russian native speaker teaching
   Chinese at a Russian university, from a different city each round), who did not read earlier reports, fixed clear errors in place and
   listed matters of taste as suggestions. From round 3 on only real errors counted as fixes. Rounds were repeated
   per fragment until a round found no error.

| Round | Fragments reviewed | Fixes |
| ----- | ------------------ | ----- |
| 1     | 11                 | 115   |
| 2     | 11                 | 45    |
| 3     | 11                 | 3     |
| 4     | 3                  | 1     |
| 5     | 1                  | 0     |

Rounds 1 and 2 mostly fixed example translations that lost or added meaning, false comparisons with Russian, calques
of the English and the house terms («комплемент» for 补语 instead of «дополнительный элемент», «счётное слово» for
量词). Rounds 3 and 4 fixed single errors: 子 called an «окончание» instead of a suffix, «никому» without «не»,
«ездить» for going on foot, and «то, что есть ещё» for 尚 ("still"). One pattern line of hsk-5 was shortened to the
builder's 120 characters.
Reports: [`docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/zh-ru/`](../../../docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/zh-ru/).

3. **Checked by the builder**: `node scripts/build-grammar-pack.mjs --pack zh-grammar-ru --complete` (every lesson,
   example, key word and level of `zh-grammar` present and the Chinese identical, no markup, lengths).

## Not covered

As in `zh-grammar`. Source issues the reviewers found in the English lessons are listed in their reports (for example
hsk2-together, whose contrast example said to use 和 alone also contains 一起, and hsk6-yu, which says 于 fuses with a
one-syllable verb while 毕业于 is among its examples). A Russian speaker's read-through is still welcome.
