# it-grammar-de: review of the Italian grammar lessons explained in German

The 100 lessons are the reviewed lessons of `it-grammar` (three rounds of agents acting as native teachers of Italian,
its `REVIEW.md`), written again in German. **Reviewed by agents acting as native-speaker teachers, not yet by a
person** (the manifest notice says so).

## How it was made

1. **Translation.** Seven agents (Claude) acting as native German teachers of Italian wrote one fragment each from
   the English-explained source, with a guide: keep every id, row, Italian text, gap, wrong answer, `noOrder` and
   reading; write the explanations for German speakers (compare with German, not English, and name German speakers'
   mistakes); make every German translation leave only the right answer for its gap; run the build check.
2. **Review, three rounds.** Agents acting as native German speakers who teach Italian read every lesson against its
   English source: is the German correct and natural, does it teach the same rule, is every claim about German true,
   does a translation make a wrong answer right. Round 1 made 24 fixes, round 2 made 2, round 3 found one wording
   error. Between rounds 2 and 3 the Italian tense names were made masculine throughout (der passato prossimo).

## What changed

- False claims about German were corrected: German does not put zu before every infinitive; meins has no article,
  unlike il mio; German does not capitalise nationality adjectives.
- Translations that pointed at a wrong answer were fixed (dass ihr die Wahrheit sagtet, Wie lange wartest du schon?),
  and ci siamo conosciuti got its own German (kennengelernt).

The review logs are kept with the project's working files, not in the repository.

## Second teacher review (2026-12-29)

One fresh agent acting as a native teacher of standard Italian, who had not seen the material, read every item again for the owner's second review of all French, Italian, Spanish and Portuguese courses, grammar lessons and decks: the target language, the English and German explanations and translations, every check or distractor (exactly one right answer), the level and the readings. Blocking findings were fixed; minor ones were fixed where the reviewer was sure. The pack's version was raised so installed servers reimport it. The full log is kept with the project's review files (`second-review/it-grammar-*.md` in the project files).

Reviewed together with `it-grammar` (see its REVIEW.md): the same Italian fixes were applied here, plus German wording (a real reflexive example, *man wäscht sich*; *Le ho telefonato* / *L'ho chiamata*; *dass* left out in German). Both packs still share every example.

## Corrections carried over from the English pack (2026-12-31)

57 texts of `it-grammar` were corrected on 2026-12-31 (statements that were wrong or too absolute). One agent compared each with this
pack: 53 made the same statement and were corrected, 4 did not. A fresh agent then reviewed the decisions of all
German-explained Romance packs together (4 changed, 1 of them blocking), which were not reviewed again. Neither is a person. The examples, answers and readings did not change.
Logs: `docs/superpowers/reviews/2026-12-31-romance-grammar-translation-fixes/`.
