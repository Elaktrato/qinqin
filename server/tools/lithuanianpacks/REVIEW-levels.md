# lt-levels: how the levels were placed

`levels-placements.tsv` gives 4,728 Lithuanian words an estimated level, A1 to B2, in 4,738 entries (10 words are
placed under two entries; a spelling with two accents, áukštas and aũkštas, counts as two words). It is qinqin's own estimate, not official levels: no openly licensed Lithuanian CEFR word list exists (`docs/sources.md`, "Lithuanian (#206)"), and the
VDU learner corpus, its CEFR database and the course books' word lists were not consulted or reproduced. The placements
were made and reviewed by agents acting as native-speaker teachers of Lithuanian as a foreign language (2026-12-23),
not yet by a person.

A placement names the word, its accented spelling where the dictionary gives one (else the word itself, as for every
`lt-words-ai` word) and its entry key (`matyti|verb`, not the adverb `matyti|adverb` spelt and accented alike),
so of two words spelt alike only the placed one gets the level.

## Candidates

The words of `lt-words` and `lt-words-ai` that `lt-frequency` ranks (a build of 2026-12-23), most frequent first: about
7,200 rows, each shown with its accented spelling, part of speech and first English meanings.

## Round 1: placing (7 teachers, about 1,000 words each)

Each word got A1, A2, B1, B2, C (above B2: no level) or `-` (not a card of its own: inflected forms and participles with
a dictionary form of their own, names, subtitle noise, vulgar words). Result: A1 395, A2 914, B1 2,052, B2 1,948,
C 1,432, `-` 413.

## Round 2: A1 and A2, then B1

Each level was read as a whole against target sizes (A1 about 650, A2 850, B1 1,400, B2 2,000). The A1/A2 reviewer
moved function words, numbers, days, family, food and body words down and added 18 set phrases and basic words the
subtitle list ranks low, each a headword of the dictionary packs (laba diena, labas rytas, iki pasimatymo, viso gero,
šiek tiek, taip pat, ką tik, vis tiek, į sveikatą, darbadienis, skalbimo mašina, dantų pasta, ...): 581 changes. The B1
reviewer moved less central words up to B2 and everyday ones down to A2: 655 changes. Where both moved a word, the
lower placement stood, except three settled by hand (pradžioje `-`, a form of pradžia; planeta and kunigas B1).

## Round 3: B2

One teacher read B2 as a whole: 172 central words down to B1 (teisė, valdžia, visuomenė, likimas, liepti, kilti,
tuomet), 540 rare, literary, technical or genre words up to C (senatorius, riteris, vienuolynas, infliacija, the rarer
member of a doublet: šmėkla beside vaiduoklis, ola beside urvas), and 21 to `-` (participles such as pamišęs and
ginkluotas, duplicate entries, the abbreviations JT and DNR). B2 ended below its target: the list's rarer half is
mostly words of film genres, not of a course.

After round 3: A1 653, A2 860, B1 1,398, B2 1,819 placements.

## Round 4: choosing the entry

The rounds placed a word with its accented spelling. 63 of those spellings are shared by two to four entries of
`lt-words` (a conjunction and a particle *ir̃*, the verb and the adverb *matýti*, the boat and the oat panicle
*váltis*), and the build at first took one of them blindly. Each was chosen by its meanings instead: the meaning
placed keeps the level (*matyti* the verb, *valtis* the boat, *plonas* the adjective, *takas* the path, *gaidys* the
rooster, *kasa* the cash register, *abeji* the adverb, the entry with an English meaning). Where the entries are one
word under several parts of speech with the same meaning (*kur* adverb and pronoun, "where"), one entry takes the level,
since each entry is a card of its own; ten words whose entries mean different things are placed under both (*ir* "and"
and "even", *tai* "that" and "then", *ar*, *nors*, *už* "for" and "behind", *iki* "until" and "bye", *vienas*,
*žiedas* "blossom" and "ring", *artimas*, *gesti*). *liū́tas* "rainy", placed by mistake beside the lion *liū̃tas*,
was dropped, and so was *šukuotis*: the dictionary has only a noun of that spelling, not the verb "to comb one's hair"
the teachers meant.

Final: A1 659, A2 860, B1 1,399, B2 1,820 entries.

## Known gaps

The teachers noted meanings in `enwiktionary-lt-en` that mislead a learner (sumuštinis, liūtas, lietus), and 66 placed
words have no English meaning in either English pack (berniukas, truputį, ponia, aplankyti); those are fixed in the
meaning packs, not here. A basic word that neither `lt-words` nor `lt-words-ai` has cannot be placed.

The round files (batches, answers, moves) are kept outside git; changing a level is an edit of
`levels-placements.tsv` and a rebuild (`docs/wiki/Data-and-licences.md`, "Lithuanian").
