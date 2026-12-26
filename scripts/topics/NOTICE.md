# Notice for `scripts/topics/`

- `openmoji-groups.tsv` lists, for each OpenMoji emoji the picture mapping uses (`scripts/images/openmoji/map.tsv`),
  its group and subgroup as given in OpenMoji 17.0.0 `data/openmoji.json` (<https://openmoji.org>, **CC BY-SA 4.0**,
  <https://creativecommons.org/licenses/by-sa/4.0/>; the group names of Unicode emoji are those of the Unicode emoji
  data, Copyright Unicode, Inc., Unicode License v3, `scripts/images/openmoji/LICENSE-UNICODE.txt`). It is made by
  `node scripts/build-topic-labels.mjs --groups <openmoji.json>` from the pinned file (`scripts/images/pins.json`) and
  is distributed under CC BY-SA 4.0.
- `openmoji-topics.tsv` (group and subgroup → topic), `reviewers.json` and the batch files `zh/`, `ja/`, `ru/`, `pt/`, `es/`, `ms/`, `lt/`, `en/`, `it/` and `fr/` (the
  words to label and the answers of the labelling and teacher agents) are written for qinqin (qinqin contributors) and,
  like the labels built from them, are shared under **CC BY-SA 4.0**: the batches are keyed to CC-CEDICT, JMdict and
  OpenRussian words and English Wiktionary's Portuguese, Spanish, Malay, Lithuanian, English, Italian and French entries (forms, readings, JMdict sequence numbers,
  `ru-words`, `pt-words`, `es-words`, `lt-words`, `en-words`, `it-words` and `fr-words` keys; no dictionary glosses), all CC BY-SA 4.0. `ru/REVIEW.md` records the Russian teacher review
  (#723), `pt/REVIEW.md` the European Portuguese one (#747), `ms/REVIEW.md` the Malay one (#210), `lt/REVIEW.md` the Lithuanian one (#206), `en/REVIEW.md` the English one, `it/REVIEW.md` the Italian one, `fr/REVIEW.md` the French one, `es/REVIEW.md` the
  Spanish labels, which await their teacher review (#207).
- The labels files built from them, `server/internal/topics/labels/<lang>.json`, are **CC BY-SA 4.0**: adapted from
  OpenMoji's groups and keyed to CC-CEDICT, JMdict, OpenRussian and English Wiktionary; each file's `attribution` credits them (see `docs/sources.md`,
  "Topic labels", and `LICENSING.md`). Legal code: <https://creativecommons.org/licenses/by-sa/4.0/legalcode>, the
  same text as `plugins/data/cedict/LICENSE`.
- **Korean** (#209): `ko-categories.tsv` (the Basic Korean Dictionary's semantic categories, optionally by part of
  speech or for listed words → topics), `ko-krdict-topics.tsv` (its topics → topics), the batch files `ko/` (the beginner and intermediate
  entries of `ko-words` with their `krdict:<id>` keys, written forms, parts of speech, semantic categories and krdict
  topics, and the labeller's answers; no glosses) and the labels file built from them, `labels/ko.json`, are written
  for qinqin (qinqin contributors) and adapted from the **Basic Korean Dictionary** (한국어기초사전, National Institute
  of Korean Language (국립국어원), <https://krdict.korean.go.kr>, export of 2026-06-19), so they are shared under its
  licence, **CC BY-SA 2.0 KR** (<https://creativecommons.org/licenses/by-sa/2.0/kr/>; legal code: the same text as
  `server/tools/koreanpacks/templates/CC-BY-SA-2.0-KR.txt`), not CC BY-SA 4.0. `ko/REVIEW.md` says how they were made;
  they are suggested labels, checked in samples by agents acting as Korean teachers, not yet by a person.
