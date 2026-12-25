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
