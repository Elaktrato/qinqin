# German course: review notes

`course.json` (a start section of 8 units, ≈ A1 13 units, ≈ A2 15, ≈ B1 13, ≈ B2 11, 28 reading texts) was written
for qinqin for Croatian speakers and **reviewed by agents acting as Croatian-speaking teachers of German, native German
teachers and a Croatian copy editor, not yet by a person**; the manifest's attribution and notice say so. Licence:
CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **Draft (2026-12-22).** The start section "Before the words" / "Prije riječi" (alphabet and spelling, long and
   short vowels and the weak e, ä ö ü, ei ie eu au, consonants with the two kinds of ch, r, ng and final devoicing,
   stress, regional words, du and Sie with greetings, numbers and the clock) with its notes and checks in English and
   Croatian; the level sections, their units' themes (topic ids) and the placement of every `de-grammar-hr` lesson of
   the level, once; one short text per unit of ≈ A1–A2 with English and Croatian translations.
2. **Fill.** The units were filled on a scratch server seeded with `de-levels`, `dewiktionary-hr`, `de-hr-ai`,
   `de-frequency`, `de-lemma` and `de-grammar-hr`, with the German topic labels (`server/internal/topics/labels/de.json`,
   built for this course). Every text was then fitted to the words reached by its unit: at most four others, a name
   counting as one (`server/internal/courses/realdata_test.go`; an inflected form of a reached word, read from the
   entry's inflection tables, is not new, and nor are the contractions am, im, ins, zum, zur, beim, vom, ans, aufs).
3. **Review, three rounds**, each with the whole course as the learner sees it in both languages (from round 2 with
   the words of each unit and each text's unmet words):
   - a Croatian teacher of German (a different persona each round: Zagreb, Osijek, Rijeka), strict about correct
     German, pronunciation descriptions for Croatian speakers and checks with one right answer;
   - a native German teacher who lives in Croatia and writes graded readers (Munich, Hamburg, Leipzig), checking the
     texts, the translations and the regional notes;
   - a Croatian copy editor (lektor) checking the Croatian: ijekavian standard, cases, clitics, punctuation,
     terminology, gender agreement and faithful translation;
   - an adjudicator, the head of a German department at a Zagreb language school, who decided every point and applied
     it.

## Rounds

| Round | Teacher (hr) | Teacher (de) | Copy editor | Applied | Rejected | Word placement |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | 35 | 35 | 74 | 142 | 2 | – |
| 2 | 22 | 27 | 34 | 70 | 4 | 9 |
| 3 | 1 | 2 | 2 | 5 | 0 | – |

Round 3 reported blocking and "should" points only; none was blocking. The word-placement points of round 2 (food,
calendar, technology and animal words landing in other units) were met by giving more units a second theme; B1 and
B2 words without a fitting unit still fill by frequency order.

## Main changes

- **Round 1.** Letter names (fau, ve, tset; Ypsilon), the ß/ss rule, the weak e not dropped, a page for ph, th, dt, x,
  -tion, Chef and c; regional greetings (Grüezi, Servus, Moin) and the clock; please and thanks split; the grammar of
  the first units reordered (yes/no questions, Sie and sie); texts simplified; Croatian dialogue punctuation with
  dashes and terminology fixed throughout.
- **Round 2.** The two errors of ich (iš and the hard Croatian h), closed long e and o, unstressed ie (Familie),
  capital SS and ẞ, Austrian letter names, the Austrian and eastern clock (viertel neun, dreiviertel neun), a note on
  regional words (Semmel, Paradeiser, Jänner, Sonnabend); English sentences that began with a lowercase German word
  rewritten; texts and translations corrected.
- **Round 3.** One check whose wrong answer could be defended (s for š), habitual English in two texts, two Croatian
  wordings.

## Left for later

- The German dictionaries give a few sensitive B2 words no register note (Rasse, schwul, geil, verdammt, Kerl); they
  belong to the dictionary packs, not the course.
- The text check does not tie jeden to jeder; it counts it as new (every text stays within the limit).
- ≈ B2 has no topic labels yet: its words fill the units in frequency order.

## The English side for English speakers (2026-12-23)

The course was first written for Croatian speakers, and its English side explained German through Croatian. The
English of the start section (notes, checks, example translations) was written again for English speakers: German
sounds described with English reference points where they exist and honestly where they don't, letter names, the
decimal comma, halb acht (and British "half eight"), du and Sie; every check keeps one right answer. A script checked
that no Croatian text, German text, id or structure changed. A fresh agent acting as an English-speaking teacher of
German (UK, trained in phonetics) reviewed it: no blocking point, six small wording fixes. `grammarLanguages` now
names `de-grammar-en`, so the grammar steps show the English-explained lessons for an English explanation language.
