# Review record: the Portuguese grammar drills' data (pt.json, #746)

`pt.json` holds what the Portuguese drills of Practice say in Portuguese beyond the dictionary: the articles of the
gender drill (o, a), the sentence frames of the verb-form drill (one per tense and person) and the words the drills
leave out. The item rules (which nouns and verbs are asked, the plural drill's wrong choices built from the ending) are
in the code (`genders/items.ts`, `plurals/items.ts`, `verbForms/items.ts`) and in `docs/contracts/drills/README.md`;
the teachers review them too, on real `pt-words` entries.

Process (Portuguese plan §4): two agents acting as native European Portuguese teachers (`pt-teacher-1`, Lisbon, PLE
teacher; `pt-teacher-2`, Porto, lived in Germany) read the whole item, then an adjudicator (`pt-adjudicator`, head of
a PLE department) decides every point; the builder applies the decisions and records them here. `humanReviewed` stays
`false`: **reviewed by agents acting as native-speaker teachers, not yet by a person.**

## How the draft was made (2026-12-22)

- The rules were run over the real `pt-words` build (pt-reads2, English and German meanings) for the 3,000 most
  frequent forms of `pt-frequency`: 1,660 gender items, 373 plural items, 826 verbs. The skip lists were chosen from
  that run: function words and nominalised infinitives the dictionary also tags as nouns (`nouns`), nouns whose gender
  goes with their meaning (`genders`), verbs said of no person (`verb-forms`).
- Data problems seen and left to the data (not to the drills): `mapa` is tagged common gender (so not asked),
  `juiz`'s plural list holds its feminine forms (only the first plural is used), `coração` has a second entry tagged
  feminine (its gloss "blushing" is shown, so the question is not ambiguous).

## Rounds

Round 1: pending (prompts written 2026-12-22; the answers are applied here when they come).
