# Italian topic labels: teacher review

`server/internal/topics/labels/it.json` gives the 2,662 words of ≈ A1–≈ B1 of `it-levels` their topics (the 49 themes
of `docs/contracts/topics/topics.json`), so the Italian course can fill its units by theme. The course teaches standard
Italian: regional words and meanings choose no topic. Built by `node scripts/build-topic-labels.mjs` from the batches
in this folder; the agent step is `scripts/topic-agents.mjs` (`plan it` / `run it <stage>` with `--it <romancepacks
build or release packs>`). CC BY-SA 4.0 (keyed to English Wiktionary's Italian entries, the words chosen with
FrequencyWords' list and the `it-levels` placements; `scripts/topics/NOTICE.md`). **Reviewed by agents acting as
native-speaker teachers of Italian, not yet by a person** (`humanReviewed: false`).

## The words

- **≈ A1–≈ B1 of `it-levels`** (559, 803 and 1,300 words): the teachers' placements
  (`server/tools/ptfrequency/it/levels-placements.tsv`), then, in ≈ B1, the most frequent remaining words of
  FrequencyWords' Italian list. A row is keyed to the entry the level import resolves it to: the entry its own key names
  where it has one (63 rows: *riso* `riso|noun|2` the rice, *e* `e|conjunction`, *gelato* `gelato|noun`), else the
  first `it-words` entry of its written form.
- The agents read each word with its part of speech only (as for Spanish): the teachers know the words. Labels are whole
  words: no sense rows and no reading; a word with two common meanings in different themes gets both topics.
- The keys come from the romancepacks build of 2026-12-25 (the Italian meaning fixes of `gloss-overrides-it.tsv` change
  no key). On a later build, run `rekey it`, `prune it` and `plan it` and label only the words that moved or are new.

## Who labelled and reviewed

`it-labeller` (Florence) suggested the topics; `it-teacher-1` (Bologna, strict about standard Italian and register) and
`it-teacher-2` (Milan, teaching German- and English-speaking adults) reviewed every word independently; `it-adjudicator`
decided the 72 words where they differed (`scripts/topics/reviewers.json`). All were run by hand with `--answers <dir>`
(`claude -p` cannot run here). Result: 2,541 labels confirmed by both teachers, 49 changed by both alike, 72
adjudicated (counted after the data-2026-12-25.2 build below).

## What the review caught

- Common meanings a learner meets early: *portare* (to wear: clothing), *ragazzo* (boyfriend), *ho caldo / ho freddo*
  (body), *busta* (a shopping bag), *coincidenza* (a train connection), *ricordo* (a souvenir), *fede* (the wedding
  ring), *fissare un appuntamento* (calendar), *salvare un file* (technology).
- Set phrases go to greetings: *permesso?*, *figurati*, *ti prego*, *mi spiace*, *scusi il disturbo*, *volentieri*.
- The meaning first that a learner meets, where the entry's part of speech is not it: *piatto* (plate), *salutare*
  (to greet), *fine* (the end), *verso* (towards), *sicuro* (sure).
- Loose topics dropped: law on *rischiare*, *rischio*, *torto*; plants on *mela*; money on *tesoro*.

## Open points

- **Keyed rows.** The first plan keyed the 63 rows above to the first entry of their form (*gelato*, *medico*,
  *vestito*, *piatto* to an adjective entry; *e*, *o*, *a* to the letter names). The code review caught it; `rekey it`
  moved them to their level keys. The topics had been chosen for the word learners meet in that form; a topic that belongs
  to the other entry went (*riso* the rice: feelings; *piatto*, *spesso*, *comune*, *fine*, *mobile*: qualities; *rosa*
  the colour: plants; *piano* the adverb: home; *salutare* the verb: health; *metro* the underground: measures; *peccato*
  the interjection: culture; *permesso?*: law). Where the teachers had changed a label, the topic went from their answers
  only, so the label keeps its review status.
- ≈ B1 holds some noise of the subtitle corpus (*averla*, *starare*, *martin*, *carter*, *alice*), labelled by the plain
  meaning; the course's skip list keeps such words out of its units.
- `law` is large (123 words first) because of the subtitle corpus, as in Spanish.

## The build of data-2026-12-25.2

The Italian packs of release data-2026-12-25.2 (every meaning fix of `gloss-overrides-it.tsv`) move one word
of ≈ B1: *casino* came in and *umiliare* left (`prune it`, `plan it`). *casino* was labelled, reviewed and adjudicated as
the others were (batch 19: qualities, the mess; the gambling house is *casinò*). `rekey it` moved no key.
