# Spanish topic labels: teacher review (#207)

`server/internal/topics/labels/es.json` gives the 2,662 words of ≈ A1–≈ B1 of `es-levels` their topics (the 49 themes
of `docs/contracts/topics/topics.json`), so the Spanish course can fill its units by theme. The course teaches the
Spanish of Spain: Latin American words and meanings are labelled in the dictionary, not taught, so they choose no
topic. Built by `node scripts/build-topic-labels.mjs` from the batches in this folder; the agent step is
`scripts/topic-agents.mjs` (`plan es` / `run es <stage>` with `--es <spanishpacks build or release packs>`), the
coverage report `node scripts/topic-coverage.mjs --es <dir>`. CC BY-SA 4.0 (keyed to English Wiktionary's Spanish
entries, the words chosen with FrequencyWords' list and the `es-levels` placements; `scripts/topics/NOTICE.md`).

**Status: reviewed by two teachers and an adjudicator (round 1 below).** `es-teacher-1` and `es-teacher-2` read every
word independently (`run es a`, `run es b`), `es-adjudicator` decided the 136 words where they differed (`run es c`);
all were run by hand with `--answers <dir>` (`claude -p` cannot run here). Stage `d` has nothing to check: Spanish
labels have no sense rows. Not yet read by a person (`humanReviewed: false`).

## The words

- **≈ A1–≈ B1 of `es-levels`** (559, 803 and 1,300 rows, 2,662 words): the teachers' placements
  (`server/tools/ptfrequency/es/levels-placements.tsv`) and FrequencyWords' `es_full.txt` at commit `525f9b5`.
  A row is the first `es-words` entry of its written form, as the level import resolves it (`BestWordReading`;
  `es-words` has no priorities), so each label is keyed to that entry.
- **No ≈ B2 words.** Portuguese also labelled the ≈ B2 words that have an OpenMoji picture, found with the picture
  matcher and CLDR's names; Spanish has no picture matching yet (no CLDR `es`/`es-ES` pin), so ≈ B2 is left for a later
  round (`plan es` adds only words no batch has).
- Labels are whole words: no sense rows (a word's senses come from its meaning pack, `enwiktionary-es-en` or
  `dewiktionary-es-de`) and no reading; a word with two common meanings in different themes gets both topics.

## Which build the keys come from

The release packs of 2026-12-23 (`es-words`, `enwiktionary-es-en`, `es-levels` version
`frequencywords@525f9b5+kaikki-2026-12-23+qinqin@eb61fbf71+levels@3e8a47b3e`). `plan es` on them adds no word and
`rekey es` moves no key. On a later build, run `rekey es`, `prune es` and `plan es` (as for Portuguese) and label only
the words that moved or are new.

## Who labelled

`es-labeller` (`scripts/topics/reviewers.json`): a native speaker of the Spanish of Spain from Madrid, a lexicographer
and ELE teacher (A1–B2, DELE). The suggestions were written by an agent acting in that role, reading each word with its
part of speech and its first English meaning, in 18 batches of up to 150 words.

## Rules the labeller followed

- The unit a learner first meets the word in comes first (*nombre*: greetings, language; *esperar*: time, thinking;
  *vale*: greetings, *¡Vale!*); function words, pronouns, determiners and conjunctions are `function`.
- The Spanish of Spain decides: *coche*, *móvil*, *ordenador*, *zumo*, *patata*, *gafas*, *aparcamiento* are taught;
  *bravo* is brave (character), not angry; *plata* is silver (nature), not money; *café* the adjective (brown) is
  Latin American and chooses no colour.
- Common slang counts (*tío*, *tía*: family first; *poli*: law), vulgar and rare meanings choose no topic; a rude word
  keeps the topic of its plain meaning (*cagar*: body).
- Film-subtitle vocabulary (the crime and war words of ≈ B1: *asesinar*, *detective*, *sargento*) goes to `law`.

## Open points for the reviewers

- **Homographs whose first entry is not the word the level means.** The key is the entry the form resolves to, but
  the topics were chosen for the word learners meet in that form (as the Portuguese round 1 did for *quartar*), unlike
  Portuguese ruling P13.7 (*a* labelled as the letter). Decide which rule Spanish follows:
  - letter names: *de*, *te*, *ese*, *a*, *o*, *e* (`|noun`, labelled `function` for the preposition, pronoun,
    determiner or conjunction);
  - *guapo|noun* (arrowroot; labelled `character`), *café|adjective* (brown, Latin American; labelled `drink`),
    *helado|adjective* (labelled `food`), *vale|noun* (voucher; labelled `greetings`), *chico|adjective* (labelled
    `people`), *móvil|adjective* (labelled `technology`), *cerdo|adjective* (labelled `animals`, `food`),
    *frigorífico|adjective*, *periódico|adjective*, *naranja|adjective* and similar adjective-first entries;
  - *les|article* and *os|interjection* (the pronouns *les* and *os*; labelled `function`), *cuál|determiner*
    (marked Latin American; the pronoun *cuál* is the A1 word).
- *media*, *metro*, *tienda*, *billete*: the first entry's first meaning (half, the measure, tent, banknote) is not the
  A1 meaning (stocking, the underground, shop, ticket); both topics were given where both are common.
- `law` is the largest topic (201 words) because of the subtitle corpus; check whether some belong in `society` or
  no unit at all.
- The Starter words that are not the first entry of their form (*café*, *cerdo*, *vestido*, *helado*, *móvil*, *chico*,
  *negro*, *rosa*, *naranja*) and *tranvía* (not in ≈ A1–≈ B1) have no label under their own key; the course places
  Starter words in section 0, so this is reported, not blocking.

## Coverage

`node scripts/topic-coverage.mjs --es <release packs>`: ≈ A1 559/559, ≈ A2 803/803, ≈ B1 1,300/1,300 (100 %).
`scripts/topic-coverage.test.mjs` checks in CI that every word of the batches has a label keyed to its `es-words`
entry and that every ≈ A1 and ≈ A2 placement has one.

## Round 1 (teachers)

- `es-teacher-1` changed 93 of the 2,662 suggestions, `es-teacher-2` 176; they agreed on 2,526 words (2,474 confirmed
  as suggested, 52 changed the same way), and the adjudicator decided the other 136.
- The open points above, as decided: homographs follow **the word learners meet in that form** (*de*, *te*, *les*,
  *os*, *cuál*: `function`; *guapo*: `character`; *vale*: `greetings`); the letter-name entries are not taught as
  letters at these levels, so the Portuguese ruling P13.7 is not followed. *café|adjective* became `drink`, `city`
  (the café as a place), not a colour. *media*, *metro*, *billete* keep both themes; *tienda* is `shopping` only.
- `law` lost verbs that only sound legal (*asegurar*, *armar*, *garantizar*, *conceder*, *enfrentar*: now actions,
  thinking or communication); it has 193 words, still mostly the subtitle corpus's crime vocabulary, which ≈ B1
  learners meet in films and series.
- With an adjective key, only the adjective's meanings count (*cuarto*, *pendiente*, *uniforme*, *desierto* lost their
  noun themes). Spain's senses decided where they differ (*servicios*, *puente*, *cumplir años*, *Reyes Magos*,
  *ingresar dinero*).
- Prompts and answers: kept outside the repository (as for Portuguese); the batch files hold every answer.

## Batch 19: the entries the level keys name (2026-12-24)

`batch-19.json` labels the 136 entries that `server/tools/ptfrequency/es/level-keys.tsv` names for a
shared written form of the level list (the right word where the dictionary's first entry was a rare sense; the
ptfrequency REVIEW.md, "Level keys"). Suggested by a labeller agent from each entry's English meanings, review
"suggested": no teacher stage yet. The labels of the first entries of those forms stay as they were.
