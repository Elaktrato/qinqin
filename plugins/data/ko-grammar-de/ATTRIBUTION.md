# Korean grammar explained in German (beginner to intermediate)

Grammar lessons for standard South Korean (표준어), with the explanations, the summaries and the translations of the
example sentences in German, for German speakers who learn Korean. 100 lessons in four levels of 25 (Stufe 1 · Erste
Sätze, Stufe 2 · Koreanisch im Alltag, Stufe 3 · Zusammenhängend sprechen, Stufe 4 · Nuancen und indirekte Rede), each
with 4–8 example sentences that also make the fill-the-gap exercises. They are the lessons of `ko-grammar` (explained
in English), lesson for lesson, with the same Korean examples, written in German (#766, `translationOf`).

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the lessons together with the English ones in
  `ko-grammar`. Nothing was copied or paraphrased from a textbook, a website, TOPIK material, the Basic Korean
  Dictionary or a published grammar list.
- **Not yet reviewed by a person.** Agents acting as native Korean teachers reviewed it in two rounds (`REVIEW.md`); the manifest notice says so.
  Corrections are welcome.
- Licence of the lessons: CC BY-SA 4.0, https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin
  contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## Levels and build

As in `ko-grammar`: the choice of grammar points per level and their order are qinqin's own, the levels are estimates
and no levels pack gives them a badge. The fragments are `authored/<level>-part-<x>.json`, with the same rows
(`COVERAGE.md`) and lesson ids as `ko-grammar`. Build `ko-grammar` first, then
`node scripts/build-grammar-pack.mjs --pack ko-de`; the build refuses a lesson `ko-grammar` does not have. Never edit
`lessons.json` by hand. Pronunciations, cloze gaps, `noOrder` and key words follow `ko-grammar`'s rules (its
`ATTRIBUTION.md`); explanations quote a pronunciation as "(gesprochen …)".

## Conventions

- Korean: as in `ko-grammar`.
- German: plain explanations addressed with "du" in examples between friends and "Sie" where the Korean is
  honorific; Korean grammar terms in Hangul (해요체, 반말) with a German gloss the first time.
