# Portuguese grammar drills: review notes (#746)

`pt.json` holds the project's part of the three European Portuguese drills of Practice (Noun gender, Plurals, Verb
forms): each gender's definite articles, the tenses the verb drill asks with one person cue per tense and person, and
the skip lists. The words, their genders, plurals, tables and meanings are not in it: the drills read them from the
installed `pt-words` and meaning packs (Wiktionary via kaikki.org, CC BY-SA 4.0). The file was written for qinqin and
**reviewed by agents acting as native European Portuguese teachers, not yet by a person** (`humanReviewed: false`;
the `attribution` says so). Licence: CC BY-SA 4.0 (`NOTICE`).

## How it was reviewed

Two teachers and an adjudicator (agents, read-only), on the design and on samples the drill code wrote from the real
packs (portuguese-packs run 51056719839 on develop: pt-words, pt-levels, enwiktionary-pt-en): every gender question of
the ≈ A1–B1 nouns (1,543 entries), every plural question of the ≈ A1–B2 nouns with the asked endings (385), the right
forms of every ≈ A1–B1 verb for the five persons in the three tenses (674 verbs) and the level words the drills leave
out. The review files are kept outside the repository (`review-746/round1/`: design, samples, the two reviews, the
adjudication).

- `pt-teacher-1`: Lisbon, 15 years of PLE for adults, CAPLE A1–B2; strict about European usage and the 1990 spelling
  as Portugal applies it.
- `pt-teacher-2`: Porto, grew up partly in Germany; teaches German- and English-speaking adults, writes graded readers;
  flags Brazilian usage and typical learner errors.
- `pt-adjudicator`: head of a PLE department at a Lisbon university; decides every point and gives the final content.

## Round 1

Both teachers found every right plural and every verb form correct for Portugal (irregular verbs, the preterite's
-ámos of the -ar verbs) and no wrong plural choice that is in fact also accepted. Blocking, decided by the adjudicator
and applied:

- **Frames.** `Normalmente / Ontem / Antigamente, eu ___.` made non-sentences for copulas, auxiliaries and verbs that
  need a complement (`Normalmente, eu sou.`, `Ontem, eu pus.`, `Normalmente, eu costumo.`) and false ones for event
  verbs (`Normalmente, eu nasço.`). New: the bare person cue `eu ___`, `tu ___`, `ele ___`, `nós ___`, `eles ___` for
  every tense (lower case, no full stop), as conjugation tables write it; the tense's name is shown above it. `ele`,
  not `você` (socially delicate in Portugal); `tu`; no `vós`. The adverbs belong to a later drill that mixes tenses.
- **Tenses** stay the present, the preterite and the imperfect; not the perfeito composto (in Portugal a repeated action
  up to now, not a perfect).
- **Entry-level skips.** A homograph entry with a wrong article or plural beside the right one (`o cor` "heart" beside
  `a cor`; `o uva`, `a coração`, `o irmã`, `o pá`, `a grama` (Brazilian; the gram is `o grama`), `o corrente`,
  `o visão`; cão "khan" with `os cãos`) is skipped by `word:gender` or `word:plural`, since entry ids differ between
  servers. `duche` is `o duche` in Portugal: its feminine entry is skipped until the data is fixed.
- **Plural-only nouns** shown with a singular article (`a calças`, `o óculos`, `a férias`, `o parabéns`, `o pais`,
  possessives such as `meus`) are skipped by name: the data has no plural-only tag.
- **Not nouns, or both articles**: `cima`, `trás`, `nele`; `refém` (o/a refém).
- **Verbs**: `far` (an invented table), `explodir` (defective: expludo), `suicidar` and `arrepender` (tables mixing
  forms with and without the pronoun), the verbs used only with a pronoun (queixar, atrever, aperceber, candidatar,
  apaixonar, ambientar, comportar, inteirar), impersonal verbs and about 40 homograph verbs a learner never studied as
  verbs (matched from a noun or adjective: solar, militar, popular …).

Minor, applied: numerals, letters, function words and adjectives the dictionary also lists as nouns. In all: 187
gender skips, 20 plural skips, 73 verb skips (75 after round 2).

## Round 2

The same two teachers on the applied file, samples made again from the real data and the phone screens (English and
German). Blocking, applied: `acercar` and `esforçar` are said only with a pronoun (acercar-se, esforçar-se) and join
the verb skips (rule of round 1). Teacher 1 found the nine `word:gender` skips without effect: the sample script had
not passed the gender, the app does (unit test `cor:m`); the sample made again shows them gone. No other blocking
point; the screens were found right. Minor: both noted that German speakers know Imperfekt and Präteritum as one
tense; the Portuguese names in brackets tell them apart (`docs/i18n/de/REVIEW.md`).

## Follow-ups

Follow-ups (data and later design, not in `pt.json`): entries with the same article or plural as the good one but an
odd or offensive sense (cão "khan", dano "Dane", bife, preto) cannot be singled out by `word:detail` and stay, the
answer being right; the shown sense should skip offensive labels (a code filter on the pack's labels); a gender fix for
duche and a gender override for mapa, alface and other common-gender A1–A2 nouns; a plural-only tag; first meanings
that are Brazilian, dated or wrong for Portugal (médico, ementa, galão, bica, conduzir …); verbs matched by form;
reflexive verbs with their clitic (B1+); a tense-choice drill with time markers and distractors such as falamos /
falámos; the imperative and the present subjunctive later.
