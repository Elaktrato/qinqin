# fr-grammar-de: review of the French grammar lessons explained in German

The 101 lessons are the reviewed lessons of `fr-grammar` (seven rounds of agents acting as native teachers of French,
its `REVIEW.md`), written again in German. **Reviewed by agents acting as native-speaker teachers, not yet by a
person** (the manifest notice says so).

## How it was made

1. **Translation.** Seven agents (Claude) acting as native German teachers of French wrote one fragment each from the
   English-explained source, with a guide: keep every id, row, French text, gap, wrong answer, `noOrder` and reading;
   write the explanations for German speakers (compare with German, not English, and name German speakers' mistakes);
   make every German translation leave only the right answer for its gap; run the build check.
2. **Review, five rounds.** Agents acting as native German speakers who teach French read every lesson against its
   English source: is the German correct and natural, does it teach the same rule, is every claim about German true,
   does a translation make a wrong answer right. Round 1 made 12 fixes, round 2 made 9, round 3 made 4, round 4 made
   2, and round 5 found nothing.

## What changed

- False or overstated claims about German were corrected: German does drop the subject pronoun in casual speech (komme
  gleich); German says Hunger and Durst haben; Problem is stressed on its last syllable; German i, u and ü are short
  only before consonant groups; Champagner has n plus j, not one sound; ich werde fertig sein is a Futur I.
- Translations were fixed where they pointed at a wrong answer or changed the meaning (heute Abend werde ich mir einen
  Film ansehen, Angst vor der Dunkelheit, der Vortrag for la conférence).

The review logs are kept with the project's working files, not in the repository.

## Second teacher review (2026-12-29)

One fresh agent acting as a native teacher of the French of France, who had not seen the material, read every item again for the owner's second review of all French, Italian, Spanish and Portuguese courses, grammar lessons and decks: the target language, the English and German explanations and translations, every check or distractor (exactly one right answer), the level and the readings. Blocking findings were fixed; minor ones were fixed where the reviewer was sure. The pack's version was raised so installed servers reimport it. The full log is kept with the project's review files (`second-review/fr-grammar-*.md` in the project files).

Reviewed together with `fr-grammar` (see its REVIEW.md): the same French fixes were applied here, plus German wording (*halb vier*, *Wohnung*, *Bonn* and *bon*, *in der ich geboren bin*, the passive in *würde abgesagt werden*). Both packs still share every example.

## Corrections carried over from the English pack (2026-12-31)

66 texts of `fr-grammar` were corrected on 2026-12-31 (statements that were wrong or too absolute). One agent compared each with this
pack: 63 made the same statement and were corrected, 3 did not. A fresh agent then reviewed the decisions of all
German-explained Romance packs together (4 changed, 1 of them blocking), which were not reviewed again. Neither is a person. The examples, answers and readings did not change.
Logs: `docs/superpowers/reviews/2026-12-31-romance-grammar-translation-fixes/`.
