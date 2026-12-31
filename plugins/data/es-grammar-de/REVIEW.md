# Spanish grammar explained in German: review notes (#207)

`humanReviewed: false`. The 91 lessons of ≈ A1–B1 and the 11 sounds-and-spelling lessons were written for qinqin by
an AI model and **reviewed by agents acting as native-speaker teachers of the Spanish of Spain (in `es-grammar`) and by
agents acting as native German speakers, not yet by a person**; the manifest's attribution and notice say so. Licence:
CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **From the reviewed English-explained lessons.** After the review of `es-grammar` had no blocking point left (five
   rounds, its `REVIEW.md`), AI agents (Claude) wrote each lesson again for German speakers, one chunk file at a time,
   with a writing guide: keep the structure, ids, row numbers and every Spanish text, gap, wrong answer, `noOrder`,
   `contrast` and reading unchanged; write the title, summary, pattern, explanation and translations in German as a
   German teacher of Spanish would for adults (du for the learner); replace English-only remarks with what matters to
   German speakers (du, ihr and Sie against tú, vosotros and usted, gender clashes such as el sol and die Sonne, sein
   against ser and estar, the Perfekt against the perfecto and indefinido, the Konjunktiv against the subjuntivo, false
   friends, verb-final word order); keep every point the English lesson teaches and teach no more.
2. **German review, round 1.** Three agents acting as native German speakers read every lesson next to its English
   source: one from Hamburg, an editor of adult-education course books who teaches Spanish at a Volkshochschule (the
   sounds and ≈ A1 lessons); one from Munich who studied in Madrid and teaches Spanish at a Volkshochschule (≈ A2); one
   from Leipzig, a Spanish–German translator and grammar-book editor (≈ B1). They checked correct, natural standard
   German, consistent terms, that each explanation teaches the same point and that its comparisons with German are
   true, and that each translation says what the Spanish says (person, tense, du, ihr and Sie).
3. **Adjudicator**, who decided every finding and applied it: **40 accepted, 6 of them blocking, none rejected**. The
   blocking points: „Tilde“ for the written accent ´ clashes with the German Tilde ~ (ñ), so the pack says „Akzent“
   throughout and names the Spanish term once (`sounds-stress-accent`, `sounds-diphthongs`); an ungrammatical
   sentence in `a1-gender-articles`; a false comparison of warum and weil in `a1-question-words`; que said to match
   every German relative pronoun, though it matches der, die, das only as subject and accusative object
   (`a2-relatives-que-donde`); and reported orders, which German gives with sollen, not dass and the indicative
   (`b1-subjunctive-influence`). Among the rest: Substantiv throughout (not Nomen), German quotation marks in the
   dialogues, das Indefinido and das Perfecto, the Imperfekt des Subjuntivo. A check against a copy of the files from before the edits confirmed that no
   Spanish, gap, wrong answer, `noOrder` or reading changed; the build (`--pack es-de --check`) passed.
4. **German review, round 2.** A fresh agent acting as a native German speaker from Cologne, a teacher of Spanish to
   adults and a course-book editor, read all seven files against their English source: **no blocking point**, 9 minor
   points, all applied by the builder without changing any Spanish: an ambiguous „in der Praxis“ (now „im Alltag“), the
   too absolute „kein eigenes Wort für kein“, a clumsy sein/sein sentence in `a1-possessives`, the colloquial
   am-Progressiv named in `a1-estar-gerund`, the gloss of Os veo mañana that hid os = euch, tres veces called a number
   rather than a duration, männlich and weiblich instead of maskulin and feminin in `b1-relatives-extended` and
   `b1-neuter-lo`, señora kept as „meine Dame“ in `b1-subjunctive-forms-3`, and Quedamos a las ocho translated as a
   statement („Wir treffen uns um acht, okay?“).

## Rounds

| Round | Reviewers | Accepted (blocking) | Rejected |
|---|---|---|---|
| de1 | three German reviewers (one per level) + adjudicator | 40 (6) | 0 |
| de2 | one fresh German reviewer | 9 minor, applied (no blocking point) | 0 |

## Names

The level names are Laute und Schreibung, Stufe A1 · Erste Sätze, Stufe A2 · Spanisch im Alltag and Stufe B1 ·
Zusammenhängend sprechen, and the pack's name is Spanische Grammatik auf Deutsch (Spanien, ≈ A1–B1), as for the
Portuguese pack.

## Second teacher review (2026-12-29)

One fresh agent acting as a native teacher of the Spanish of Spain, who had not seen the material, read every item again for the owner's second review of all French, Italian, Spanish and Portuguese courses, grammar lessons and decks: the target language, the English and German explanations and translations, every check or distractor (exactly one right answer), the level and the readings. Blocking findings were fixed; minor ones were fixed where the reviewer was sure. The pack's version was raised so installed servers reimport it. The full log is kept with the project's review files (`second-review/es-grammar-*.md` in the project files).

Reviewed together with `es-grammar` (see its REVIEW.md): the same Spanish fixes were applied here, plus German wording (quotation marks for „ich bin am Lesen“, the *si* clause summary, *miles de*, *cinco y veinte*, *-zco*). Both packs still share every example.

## Corrections carried over from the English pack (2026-12-31)

27 texts of `es-grammar` were corrected on 2026-12-31 (statements that were wrong or too absolute). One agent compared each with this
pack: 26 made the same statement and were corrected, 1 did not. A fresh agent then reviewed the decisions of all
German-explained Romance packs together (4 changed, 1 of them blocking), which were not reviewed again. Neither is a person. The unstressed *porque* in `a1-question-words` example 7 is now transcribed /poɾke/, as in every Spanish pack.
Logs: `docs/superpowers/reviews/2026-12-31-romance-grammar-translation-fixes/`.
