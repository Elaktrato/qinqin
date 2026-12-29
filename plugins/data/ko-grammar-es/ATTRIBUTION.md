# Korean grammar explained in Spanish (beginner to intermediate)

Grammar lessons for standard South Korean (표준어), with the explanations, the summaries and the translations of the
example sentences in Spanish (Spain), for Spanish speakers who learn Korean. 100 lessons in four levels of 25
(Nivel 1 · Primeras frases, Nivel 2 · Coreano cotidiano, Nivel 3 · Hablar con fluidez, Nivel 4 · Matices y estilo
indirecto), each with 4–8 example sentences that also make the fill-the-gap exercises. They are the lessons of
`ko-grammar` (explained in English), lesson for lesson, with the same Korean examples, written in Spanish (#766,
`translationOf`).

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the Spanish text from the English lessons of
  `ko-grammar`, for Spanish speakers (comparisons with Spanish where they help, not a word-for-word translation).
  Nothing was copied or paraphrased from a textbook, a website, TOPIK material or a published grammar list.
- **Not reviewed by a person.** Agents acting as Spanish-speaking teachers of Korean reviewed it in three rounds
  (`REVIEW.md`); the manifest notice says so. Corrections are welcome.
- Licence of the lessons: CC BY-SA 4.0, https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin
  contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## Levels and build

As in `ko-grammar`: the choice of grammar points per level and their order are qinqin's own, the levels are estimates
and no levels pack gives them a badge. The fragments are `authored/<level>-part-<x>.json`, with the same rows
(`COVERAGE.md`) and lesson ids as `ko-grammar`; `authored/twin.json` names the source pack and the Spanish level
names (`scripts/grammar-twins.mjs`). Build `ko-grammar` first, then
`node scripts/build-grammar-pack.mjs --pack ko-grammar-es --complete`; the build refuses a lesson, an example or a key
word that differs from `ko-grammar`. Never edit `lessons.json` by hand. A fix to the Korean goes into `ko-grammar`
and every `ko-grammar-*` twin together.

## Conventions

- Korean: as in `ko-grammar`.
- Spanish: the standard of Spain. Explanations address the learner with tú; example translations use usted for
  -(으)시- requests and notices and tú otherwise; Korean speech levels (해요체, 합니다체, 반말) are named in Hangul,
  explained once per lesson and not equated with tú/usted. Quotes «…», opening ¿ and ¡. Places Seúl, Busan; person
  names in the Latin form of the source (Kim Minsu). 동생 is «hermano menor» (or «hermana menor» when the context says
  so). Floors as in Spain: 1층 is the «planta baja», so 오 층 is the «cuarta planta».
