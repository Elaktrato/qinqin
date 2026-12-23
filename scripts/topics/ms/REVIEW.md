# Malay topic labels: teacher review (#210)

`server/internal/topics/labels/ms.json` gives the 3,454 Malay words of the batches their topics (the 49 themes of
`docs/contracts/topics/topics.json`), so the Malay course can fill its units by theme. Built by
`node scripts/build-topic-labels.mjs` from the batches in this folder; the agent step is `scripts/topic-agents.mjs`
(`plan ms` / `run ms <stage>` with `--ms <malaypacks build>`). CC BY-SA 4.0 (keyed to English Wiktionary's Malay
entries, the words chosen with FrequencyWords' list; `scripts/topics/NOTICE.md`). **Reviewed by agents acting as
native-speaker teachers of Malay, not yet by a person** (`humanReviewed: false`).

## The words

- **A1–B1 of the `ms-levels` placements** (`server/tools/malaypacks/levels-placements.tsv`): 524, 1,174 and 1,756
  words, in level then file order, each keyed by its written form, the key of `enwiktionary-ms-en` and `ms-en-ai`.
- The agents read each word with its first four English meanings from the final dictionary build of 2026-12-23
  (malay-packs run 51323076291, with the everyday meaning first); AI-written meanings were marked "(AI)". Labels are
  whole words: no sense rows (the two packs number their senses differently) and no reading; a word with two common
  meanings in different themes gets both topics in `t`. No picture hints (Malay's Starter pictures are for cards).

## Who labelled and reviewed

`ms-labeller` suggested the topics; `ms-teacher-1` (Kuala Lumpur) and `ms-teacher-2` (Johor Bahru, watching for
Indonesian meanings) reviewed every word independently; `ms-adjudicator` decided the 129 words where they disagreed
(`scripts/topics/reviewers.json`). Result: 3,101 labels confirmed by both teachers, 224 changed by both alike, 129
adjudicated.

## What the review caught

- In two batches (004 from about word 472, 006 from word 763) the suggestion stage had shifted its answers onto the
  wrong words (Sabtu as food, papa as qualities). Both teachers relabelled each of those words on its own, so every one
  is "changed" or "adjudicated", never the shifted suggestion.
- Words whose dictionary meaning misses the learner's meaning were labelled by the Malaysian one: Ahad (Sunday, not
  "one"), Jepun (Japan, not a fish), raya (Hari Raya), menarik (interesting), batal (cancelled), pasal (about), stor
  (storeroom), lencana (school badge), juri (no jury trials in Malaysia: sports and arts).
- Jobs put "work" first (pilot, pramugari, peguam); counters "measures" first (biji, sebatang).

The prompts and answers of every stage are kept with the project's working files, not in the repository; the batches
here hold the words and every answer.
