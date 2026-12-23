# German topic labels: teacher review

`server/internal/topics/labels/de.json` gives 5,017 German words their topics (the 49 themes of
`docs/contracts/topics/topics.json`), so the German course (`de-course`) can fill its units by theme. Built by
`node scripts/build-topic-labels.mjs` from the batches in this folder. CC BY-SA 4.0 (keyed to the German dictionary
packs' headwords, from German Wiktionary; `scripts/topics/NOTICE.md`). **Reviewed by agents acting as teachers of
German, not yet by a person** (`humanReviewed: false`).

## The words

- **≈ A1–B2 of `de-levels`** (5,017 words: A1 697, A2 845, B1 1,402 in round 1, 43 ≈ A1–B1 nouns in round 2, B2 2,030
  in the ≈ B2 round), each keyed to the entry the server resolves the level row to (the headword of `dewiktionary-hr`
  or `de-hr-ai`).
- Labels are whole words, no sense rows: the two German meaning packs number their senses differently. A word with two
  common meanings in different themes gets both topics.
- The agents read each word, its level and the packs' Croatian meanings (partly AI-written; the agents were told to
  trust their own German where the meanings are thin). German has no picture mapping; no label has basis `picture`.

## Who reviewed

Agent personas (`scripts/topics/reviewers.json`), each given the topic list, the rules and its batch:

- `de-labeller`: a lexicographer and teacher of German as a foreign language, suggests the topics;
- `de-teacher-1`: a native Croatian speaker from Zagreb, fifteen years teaching German to Croatian adults (A1–B2),
  builds theme-based units;
- `de-teacher-2`: a native German speaker from Munich who lived in Vienna and teaches German to Croatian adults in
  Split; writes graded readers, checks meanings and false friends;
- `de-adjudicator`: the head of a German department at a Zagreb language school; decides where the teachers differ.

## Round 1 (2026-12-22): every word

Six batches of up to 500 words. One batch's first suggestion came back misaligned (labels shifted to the wrong words)
and was labelled again with each answer naming its word. The two teachers reviewed every suggestion independently;
the adjudicator decided the 129 words where they differed.

## Round 2 (2026-12-22): the nouns the dictionary-gaps fill added

The dictionary-gaps fill gave 43 basic nouns an entry and an ≈ A1–B1 level (Abendessen, Klasse, T-Shirt, S-Bahn,
Staatsangehörigkeit, Fest, Recht, Mittel, ...): `batch-07.json`, same personas and rules. The teachers agreed on 41
words (36 as suggested, 5 changed alike: Klasse also transport for erste/zweite Klasse, Recht also thinking for Recht
haben, Mittel health and money, Tempo movement and transport, Tropfen health and weather); the adjudicator decided
Staatsangehörigkeit (society, geography) and Felsen (nature).

## ≈ B2 round (2026-12-22): the 2,030 ≈ B2 words

Batches 8–12 (406 words each). The agents read the packs' Croatian meanings and the English meanings of
`enwiktionary-de-en`, with the same topic list and rules. The two teachers reviewed every suggestion independently
(each changed 2 to 17 words a batch); the adjudicator decided the 50 words where they differed.
