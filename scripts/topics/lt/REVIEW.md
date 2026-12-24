# Lithuanian topic labels: teacher review (#206)

`server/internal/topics/labels/lt.json` gives the 2,918 Lithuanian words of the batches their topics (the 49 themes of
`docs/contracts/topics/topics.json`), so the Lithuanian course can fill its units by theme. Built by
`node scripts/build-topic-labels.mjs` from the batches in this folder; the agent step is `scripts/topic-agents.mjs`
(`plan lt` / `run lt <stage>` with `--lt <lithuanianpacks build>`). CC BY-SA 4.0 (keyed to English Wiktionary's
Lithuanian entries, the words chosen with FrequencyWords' list; `scripts/topics/NOTICE.md`). **Reviewed by agents
acting as native-speaker teachers of Lithuanian, not yet by a person** (`humanReviewed: false`).

## The words

- **A1–B1 of the `lt-levels` placements** (`server/tools/lithuanianpacks/levels-placements.tsv`): 659, 860 and 1,399
  entries, in level then file order, each keyed by its `lt-words` entry key (`ir|conjunction` and `ir|particle` are two
  items, `žiedas|noun` and `žiedas|noun|2` too).
- The agents read each word with its part of speech and its first four English meanings from the dictionary build of
  2026-12-23 (lithuanian-packs run 51365053945, the release zips); meanings of `lt-en-ai` were marked "(AI)". Labels
  are whole words: no sense rows and no reading; a word with two common meanings in different themes gets both topics
  in `t`. No picture hints (the Starter pictures are for cards).

## Who labelled and reviewed

`lt-labeller` suggested the topics; `lt-teacher-1` (Vilnius) and `lt-teacher-2` (Kaunas, watching for rare or dated
dictionary senses) reviewed every word independently; `lt-adjudicator` decided the 100 words where they disagreed
(`scripts/topics/reviewers.json`). Result: 2,768 labels confirmed by both teachers, 50 changed by both alike, 100
adjudicated.

## What the review caught

- Words whose dictionary meanings miss the one a learner meets were labelled by that one: tik (only, not a call to
  chickens), šokti (to dance), prieš (before), istorija (story as well as history), tirpti (to melt; the pack's
  "to go numb" is wrong), narys (member), lapas (a sheet of paper), svetainė (a website as well as a living room),
  pora (a couple), atleisti (excuse me; to dismiss), mėnuo (month only: the moon is mėnulis), pati (herself; "wife" is
  dated), gegužė (May only: the cuckoo is gegutė).
- Greetings get the words they live in: sveikas, sektis (Kaip sekasi?), sėkmė (Sėkmės!), matytis, vardas, pavardė.
- Imported fruit, vegetables and spices are food only (avokadas, ananasas, imbieras); those of Lithuanian gardens keep
  plants (moliūgas, avietė).
- A sports contest is varžybos, so konkursas is hobbies and arts; liežuvis is the body (the language is kalba).

**Dictionary follow-ups** (next data refresh, not labels): 35 words reached the agents with no English meaning
(berniukas, truputį, neblogai, studentė, anūkė, ponia, pabusti, aplankyti, apsipirkti, sportuoti, žadintuvas, ragauti,
mažylis, pakilti, legenda, stumti, kentėti, baletas, plaktukas, praeivis, greipfrutas and others) and a few with the
wrong part of speech (nuoma and kosulys as verbs, grubus and šalti as nouns, praėjęs and ateinantis as verbs where
learners meet adjectives); kasa lacks its braid sense.

The prompts and answers of every stage are kept with the project's working files, not in the repository; the batches
here hold the words and every answer.
