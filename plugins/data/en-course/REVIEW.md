# en-course: review of the English course

The course (a start section of 8 units with 13 notes, then 13 A1, 14 A2 and 12 B1 units with 39 reading texts) was
drafted by an AI model from the `en-words` dictionary, the `en-levels` word levels and the `en-grammar-de` lessons,
then reviewed by two agents: one acting as a teacher of British English to German-speaking adults (a native German
speaker), one as a teacher of British English to Croatian-speaking adults (a native speaker of standard Croatian).
Each read every note, text, example and sentence to build with its translation. **Reviewed by agents acting as
teachers, not yet by a person.** The owner reviews in use. The work files are kept outside the repository.

## What changed

- **German side** (about 70 changes): wrong claims about sounds fixed (German r after a vowel is weakened, not gone;
  the a of *Vater* is not a back vowel), muddled examples (*ship* and *sheep*), *have* and *half* replaced by *leave*
  and *leaf* as a minimal pair, *half to* removed from the clock note (British English says *half past* only), unit
  titles made natural, and the German translations brought in line with English lines the review changed.
- **Croatian side** (about 150 changes): calques and Serbian or Bosnian forms replaced (*Dobro došli na tečaj
  engleskoga*, *poučava* for teaches), unnatural word order and case endings, the same clock and minimal-pair fixes,
  and every Croatian line that no longer matched its English line after the German review (*materinski jezik*, *Ne
  igram.*, the farm's pony, the added line in *b1-plans*).
- **English texts**: the farm in *a2-weather* has a pony from the start; *b1-what-if* answers its own question;
  rewritten throughout so that each text uses at most four words the learner has not met yet (the check in
  `server/internal/courses/realdata_test.go`).

## Still open

These stay as they are because the better wording needs words above the text's new-word limit:

- *a1-day*: "she washes at six" (natural: *gets up* or *has a shower at six*).
- *a1-family*: "my dad thinks he's bad" (natural: *terrible*).
- *a1-shopping*: "many socks" in a positive sentence (natural: *lots of socks*), kept as the *much*/*many* example.
- *a1-about-me*: "he thinks about a girl" (better: *he often thinks about a girl*).
- *a1-hello*: *Goodnight* as one word in the text, *Good night* in the start notes (both are British spellings; two
  words would add *night* as a new word there).

Wording a teacher might still change:

- *b1-plans*: "his teacher at the university" (British usage: *his tutor* or *lecturer*).
