# European Portuguese topic labels: teacher review (#747)

`server/internal/topics/labels/pt.json` gives 2,655 European Portuguese words their topics (the 49 themes of
`docs/contracts/topics/topics.json`), so the Portuguese course can fill its units by theme. Built by
`node scripts/build-topic-labels.mjs` from the batches in this folder; the agent step is `scripts/topic-agents.mjs`
(`plan pt` / `run pt <stage>` with `--pt <portuguesepacks build>` and `--cache <dir>`), the coverage report
`node scripts/topic-coverage.mjs --pt <portuguesepacks build>`. CC BY-SA 4.0 (keyed to English Wiktionary's Portuguese
entries, the words chosen with FrequencyWords' list, adapted in part from OpenMoji's groups; `scripts/topics/NOTICE.md`).
**Reviewed by agents acting as native-speaker teachers of European Portuguese, not yet by a person**
(`humanReviewed: false`).

## The words

- **≈ A1–≈ B1 of `pt-levels`** (the teachers' placements and FrequencyWords' list, #743): 502, 762 and 1,300 rows,
  2,564 `pt-words` entries. A row is the first entry of its written form, as the level import resolves it
  (`BestWordReading`; `pt-words` has no priorities), so a form is labelled as that entry: *a* is the letter
  (`a|noun`), *mesmo* and *feio* their nouns (plan ruling P13.7).
- **The other levelled words that have a picture**: 91 ≈ B2 words. Portuguese has no picture mapping, so
  `topic-agents.mjs` runs the picture matcher on every `pt-levels` form with `enwiktionary-pt-en`'s English meanings (a
  verb's with "to") and CLDR 49's emoji names, `pt-PT`'s over `pt`'s (*autocarro*, not *ônibus*); a matched picture's
  OpenMoji group (`openmoji-topics.tsv`) is shown to the agents as a hint (275 of the 2,655 words have one). Every one of
  these words is teacher-reviewed; none has basis `picture`, and nothing is written to the images packs' maps.
- **Not labelled**: six placements with no `pt-words` entry in this build (*em frente*, *melhor*, *pior*, *grelhado*,
  *calções*, *vários*), which `pt-levels` therefore lacks (`topic-coverage.test.mjs` names them).
- The agents read each word and its part of speech. Labels are whole words: no sense rows (a word's senses come from
  its meaning pack, so a sense number would name another meaning in an English and a German workspace) and no reading;
  a word with two common meanings in different themes gets both topics in `t`.

## Which build the keys come from

A local build of develop's `portuguesepacks` at `f686923a1` (the teachers' variety overrides and fill checks of the
second real build, #742), version `local-reads2`, on kaikki.org's extracts of 2026-12-22:

- English Wiktionary `kaikki.org/dictionary/Portuguese/`, 610,118,098 bytes, SHA-256
  `eae83ef2e7a683d60e4171514704b462be08b706381c4065a326f4dfa3614a64`;
- German Wiktionary `kaikki.org/dewiktionary/Portugiesisch/`, 8,990,926 bytes, SHA-256
  `e418a97024cd771140b98bf414de19bee7bb837ba4fc5e7e8cf2ef447fd7aa29`;
- `pt-words` 87,202 entries (`dictionary.json` SHA-256 `50d2a0cc7f3c41036796e4d7c07728ef63d47f18b4069380cae192c0e63c8d1f`);
- `pt-frequency` and `pt-levels` built from it with `go run ./tools/ptfrequency` and `ptfrequency levels` at this
  branch's base, FrequencyWords' `pt_full.txt` at the pinned commit `525f9b5` (version
  `local-reads2+levels@b520ae5f6`, `levels.json` SHA-256
  `a26019a2377caaac6fc0fb164736a750f1db432c303c416eec3e1be53278cae2`).

The CI run of `portuguese-packs` on develop (run 51056719839) builds from the same tools and overrides and should give
the same keys. On any later build, `node scripts/topic-agents.mjs rekey pt --pt <build>` moves the items whose form now
resolves to another entry and lists them, `plan pt --pt <build> --cache <dir>` adds the words no batch has, and only
those are labelled.

## Who reviewed

Agents with no tools, the prompts of `topic-agents.mjs` (plan §4; `scripts/topics/reviewers.json`):

- `pt-labeller`: a lexicographer and teacher of Português Língua Estrangeira in Portugal, suggests the topics;
- `pt-teacher-1`: a native speaker from Lisbon, fifteen years teaching PLE to adults (A1–B2, CAPLE), strict about the
  Portuguese of Portugal, the 1990 spelling as Portugal applies it and register, quick to flag Brazilianisms;
- `pt-teacher-2`: a native speaker from Porto who lived in Germany, teaches Portuguese to German- and English-speaking
  adults at A1–B1 and writes graded readers; checks false friends;
- `pt-adjudicator`: the head of a PLE department at a Portuguese university who designs its A1–B1 curriculum; decides
  where the teachers differ.

`claude -p` could not run in the builder's session, so the stages were run by hand (`run pt <stage> --answers <dir>`,
plan ruling P13.6): each batch's prompt went to an agent as it is, and its reply was read back unchanged.

## Round 1 (2026-12-22): every word

18 batches of up to 150 words. The two teachers reviewed every suggestion independently (teacher 1 changed 70,
teacher 2 changed 93); the adjudicator decided the 83 words where they differed (batches 3 and 6 had none).

- **Outcome:** 2,539 confirmed by both (confidence 0.95), 33 changed the same way by both (0.90), 77 adjudicated to one
  teacher's version (0.80: 48 teacher 2's, 29 teacher 1's), 6 adjudicated to the adjudicator's own (0.70: *culpa* →
  feelings, law; *estou* → communication, greetings; *passa* → food, the raisin of *passas de fim de ano*; *atrair* →
  relationships, actions; *negra* → people, health, a bruise; *armadilha* → animals, law). The notes of every changed or
  adjudicated word are in the labels file.
- **Changes, by kind:** the unit a learner first meets the word in comes first (*nome*, *chamar*, *chamo-me*:
  greetings; *sorte* in *Boa sorte!*; *esperar* as waiting: time; *vida* as *a vida diária*: routine; *confiança*:
  relationships before feelings); the part of speech decides the meaning (*quarto*, *segundo* adjectives: numbers;
  *laranja* adjective: colours; *natal* adjective: native, geography, not Christmas; *costa*: the coast, the back is
  *costas*; *gelado* adjective: ice-cold, not ice cream); Brazilianisms dropped (*bala* is a bullet, not a sweet;
  *dirigir* is to manage, driving is *conduzir*; *bravo* is brave, not angry; *peitar* is to bribe); everyday Portugal
  added (*câmara municipal*: city; *carta de condução*: transport; *carreira* as a bus route; *a Baixa* and *estar de
  baixa*; *água com gás*; *sócio do Benfica*: sports; *período* as the school term; *empregada de mesa*: food;
  *pasta de dentes*: routine; *que seca!*: feelings); common slang kept (*massa* as money); rare senses choose no topic
  (*raiva* as rabies, *acordar* as agree, *pena* as feather, *transmissão* as a gearbox); loose associations dropped
  (*contrato*, *cigarro*, *descobrir*, *possuir*, *iniciar*, *surgir*, *dragão* out of animals).
- **Not applied (adjudicator):** *massa* without money (slang counts as a normal meaning); *chuveiro* in routine (the
  routine phrase is *tomar duche*); *quer* in thinking (the conjunction *quer… quer*, the verb form belongs to
  *querer*); *inteirar*, *bolar* and *secretar* moved to the topics of *inteiro*, *bola* and *secreto* (a verb is not
  labelled by the forms of another word).
- **Odd entries kept:** some forms resolve to rare verbs in this build (*quartar*, *soldar*, *amantar*); they are
  labelled for the words learners meet in those forms (*quarto*, *quarta-feira*; *soldado*) as the teachers agreed, and
  a later build's `rekey` moves them.

## Round 2: the whole result

_Open: both teachers (`pt-teacher-1`, `pt-teacher-2`) read all 2,655 labels grouped by their first topic (three prompts
each, the prompts of R13's round 2 with the teacher's role), blocking points only (a word in a clearly wrong unit, a
plainly wrong or missing first topic), common slang counting as a normal meaning and vulgar or rare meanings choosing
no topic. Their answers and what was applied go here._

## Coverage

`node scripts/topic-coverage.mjs --pt <build>` on the build above: ≈ A1 502/502, ≈ A2 762/762, ≈ B1 1,300/1,300 rows
have a topic (100 %), each row counted through the entry it resolves to, as the course fill reads the labels
(`TopicsForKey`). `scripts/topic-coverage.test.mjs` checks in CI that every word of the batches has a label keyed to
its `pt-words` entry (`pt-levels` is not in git, so the per-level floor runs only where a build is at hand).

## Follow-ups

- `pt-words` lists the letter *a* before the article, pronoun and preposition, and the nouns *mesmo* and *feio* before
  the adjective; ordering the homographs (or giving `pt-levels` rows a part of speech) would let the course word be the
  card, after which `rekey` moves the labels.
- The form *a* resolves to the letter (`a|noun`), so the course's article, pronoun and preposition *a* carries the
  letter's label until the homographs are ordered (above).
- *melhor*, *pior* and *vários* (with *em frente*, *grelhado* and *calções*) have no `pt-words` entry in this build, so
  they have no label; they need an entry (or a form that resolves to *bom*, *mau*, *vário*) in a later build, then
  `plan pt` labels them.
- A Portuguese picture mapping for the images packs would let the build add picture-basis labels for words outside the
  levels; nothing here depends on it.
- The owner's check (plan §6): the course units the labels fill.
