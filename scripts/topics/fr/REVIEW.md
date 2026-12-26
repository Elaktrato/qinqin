# French topic labels: teacher review

`server/internal/topics/labels/fr.json` gives the 2,847 words of ≈ A1–≈ B1 of `fr-levels` their topics (the 49 themes
of `docs/contracts/topics/topics.json`), so the French course can fill its units by theme. The course teaches the
standard French of France: Belgian, Swiss, Quebec and other regional-only meanings choose no topic. Built by
`node scripts/build-topic-labels.mjs` from the batches in this folder; the agent step is `scripts/topic-agents.mjs`
(`plan fr` / `run fr <stage>` with `--fr <romancepacks build or release packs>`). CC BY-SA 4.0 (keyed to English
Wiktionary's French entries, the words chosen with FrequencyWords' list and the `fr-levels` placements;
`scripts/topics/NOTICE.md`). **Reviewed by agents acting as native-speaker teachers of French, not yet by a person**
(`humanReviewed: false`).

## The words

- **≈ A1–≈ B1 of `fr-levels`** (595, 952 and 1,300 words; batches 01–04, 04–11 and 11–19): the teachers' placements
  (`server/tools/ptfrequency/fr/levels-placements.tsv`), then, in ≈ B1, the most frequent remaining words of
  FrequencyWords' French list. A row is keyed to the entry the level import resolves it to: the entry
  `server/tools/ptfrequency/fr/level-keys.tsv` names for its form where it names one (68 of the words: *pas*
  `pas|adverb` the negation, *la* `la|determiner`, *dîner* `dîner|noun`, *portable* `portable|noun`), else the first
  `fr-words` entry of its written form. The rows were keyed this way from the first plan, so no rekey was needed.
- The agents read each word with its part of speech only (as for Spanish and Italian): the teachers know the words.
  Labels are whole words: no sense rows and no reading; a word with two common meanings in different themes gets both
  topics.
- The keys come from the romancepacks build of 2026-12-25. On a later build, run `rekey fr`, `prune fr` and `plan fr`
  and label only the words that moved or are new.

## Who labelled and reviewed

`fr-labeller` (Lyon) suggested the topics; `fr-teacher-1` (Paris, strict about standard French and register) and
`fr-teacher-2` (Toulouse, teaching English- and German-speaking adults) reviewed every word independently;
`fr-adjudicator` decided the 74 words where they differed (`scripts/topics/reviewers.json`; batch 10 had none). All
were run by hand with `--answers <dir>` (`claude -p` cannot run here). Result: 2,744 labels confirmed by both teachers,
29 changed by both alike, 74 adjudicated (70 taking one teacher's answer, 4 the adjudicator's own: *entendre*, *beau*,
*cher*, *livre*). No word is left disputed.

## What the review caught

- Common meanings a learner meets early: *avoir chaud / avoir froid* (body), *il fait doux* (weather), *garçon* (son;
  the waiter is dated, *serveur* is taught), *livre* (500 g at the market), *manquer le train* (transport), *espèces*
  (cash), *changement* (a change of trains), *code* (PIN, door code, the driving theory test), *les charges* (on top of
  the rent), *une grande surface* (a supermarket), *heures de pointe* (rush hour), *orange pressée* (drink), *parfum*
  (the flavour of an ice cream), *serviette* (the table napkin), *ligne* (a bus or métro line, *en ligne*).
- Set phrases go to greetings: *je m'appelle*, *je vous présente*, *excusez-moi de vous déranger*, *je vous en prie*,
  *bonne chance*, *bon courage*, *pas de souci*.
- False friends and classroom French: *passer un examen* (take, not pass: school), *le présent* and *l'article* (the
  grammar terms: language), *la liaison* (pronunciation, not an affair), *sécher les cours*, *pomper* (to crib),
  *s'inscrire à un cours*.
- Informal French of France learners hear: *rigoler* (joke), *canon* (gorgeous), *mater* (to look at).
- Loose topics dropped: city on *maison*, *appartement*, *voie*, *palais*; law on *juste*, *aide*, *faute*, *acte*,
  *code*, *réclamer*; nature on *argent* (silver), *verre*, *milieu*; qualities on *chose*, *problème*; the ministerial
  *cabinet*, the military *base*, voltage on *tension*, the love affair on *liaison*.

## Open points

- **The ≈ B1 tail of `fr-levels`** (follow-up for the levels data, not for the labels): past the placements it reads
  like film-subtitle vocabulary (*tuer*, *arme*, *tueur*, *cadavre*), and it holds *sommer* (to summon), which comes
  from *nous sommes* being counted under the verb's form, not a word a ≈ B1 learner needs. They are labelled by the
  plain meaning; the levels data (`server/tools/ptfrequency/fr/`) should drop or demote such rows, and until then the
  course's skip list can keep them out of its units.
- `law` is large (203 words, 132 with it first) because of the subtitle corpus, as in Spanish and Italian.
