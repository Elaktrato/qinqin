# Handoff: Portuguese P13, topic labels (#747)

- Branch `feature/747-pt-topics` (from origin/develop at `3e9a8ab26`), pushed head **`20df6b44f9e9e1991feffcbbd1a69fd089884522`** (a WIP commit). **No PR opened.**
- Worktree: `/home/user/qinqin/.claude/worktrees/747`. Scratch: `/home/user/qinqin/.claude/worktrees/review-747/`. The scratch is also saved as `/mnt/project-files/ru-pt-handoff/review-747/review-747.tgz` (tools, forms list, agent prompts and outputs).
- Twin: R13 (#723), PR #802, commit `99619df6f`. It is the model for the docs, the credit, REVIEW.md, the rulings and the PR body.

## The blocker shaping the design
The `portuguese-packs` workflow has **never run**: no successful run exists, and no `pt-words`, `enwiktionary-pt-en` or `pt-levels` build exists anywhere. kaikki.org is blocked here. As a result:
- the label keys (`<headword>|<pos>`, with `|<n>` for numbered homographs, taken from the first pt-words entry of the form) cannot be read from data;
- ≈ B1 cannot be known. It is entirely a frequency fill, 1,300 words (`ptfrequency levels`), and has no placement lines.

The committed data is `server/tools/ptfrequency/levels-placements.tsv`: A1 has 505 words, A2 765, B2 10 and `-` 696.

Following the P2 and P5b precedent, the design works now and re-keys later:
- `topic-agents.mjs plan pt --list <levels.json> --words <tsv form/pos/gloss> --cache <dir>` labels from the builder's word list, with the key `<form>|<pos>`.
- Once a real build exists, `rekey pt --pt <build>` moves each item's key to the entry its form resolves to, and lists the changes and the forms with no entry. `plan pt --pt <build>` then adds any real-B1 words that are missing.
- The PR must say exactly what the owner runs: dispatch `portuguese-packs`, then `rekey` / `plan` / `run` on its artifacts.

## Done (committed)
- `scripts/topics-lib.mjs`:
  - `senseRows('pt')` is false: whole words, no sense rows, no reading.
  - New: `PT_POS`, `ptWordInfo` (build), `ptListInfo` (TSV with header `form\tpos\tgloss`; an unknown pos throws), `ptTargets` (≈ A1–≈ B1, then other levels' forms with a picture), `ptRekey`, `overlayAnnotations` (CLDR pt-PT over pt).
- `scripts/topic-agents.mjs`:
  - pt support in `plan`, `run` and the new `rekey`. `run pt` reads the words only from the batches. Items carry `picture` hints. Identity is the form.
  - The prompt shows `number | word (pos) | picture`. `RULES_PT` covers pt-PT, the A1–B1 meanings met in Portugal, no Brazilian, rare or vulgar meanings choosing a topic, and rude words getting the topic of their plain meaning.
  - A shared `concepts()` helper is now used by ru as well.
- `scripts/topic-coverage.mjs`: pt with `--pt <build>` (by key) or `--pt-list <levels.json>` (by form). `LEVELS.pt` is `≈ A1/≈ A2/≈ B1`.
- `scripts/images/pins.json`: CLDR 49 `pt` and `pt-PT` annotations are pinned, with the SHA-256 checked.
- `scripts/topics/reviewers.json`: the `pt` attribution (English Wiktionary keys, FrequencyWords plus the placements chose the words, OpenMoji) and the reviewers `pt-labeller`, `pt-teacher-1` (Lisbon), `pt-teacher-2` (Porto/Germany) and `pt-adjudicator`, with roles from plan §4.
- `docs/contracts/topics/README.md`: the pt key, no reading, no sense rows. This is not a contract change, the same as R13.2, so there is no ContractVersion bump.
- `sources.core.topicLabels` in en, de, ja, es, hr and zh-Hans now names European Portuguese and English Wiktionary. `coreCredits.ts` attribution and comment are updated.
- Tests:
  - `server/internal/topics/realdata_test.go`: `TestShippedFilesParse` now includes pt, and there is a new `TestPortugueseLabels` (key regex, no reading or sense, pão→food, autocarro→transport).
  - `scripts/topic-coverage.test.mjs`: the new pt test requires more than 2,000 batch items all labelled, and every A1/A2 placement labelled by form.
  - `scripts/topics-lib.test.mjs`: 6 new pt tests.

## Tests seen red first
- `node --test scripts/topics-lib.test.mjs`: red (the imports were missing), then green with 30/30.
- `go test ./internal/topics`: `TestShippedFilesParse` (pt: nil) and `TestPortugueseLabels` are red, and **still red**: no `pt.json` exists yet.
- `topic-coverage.test.mjs` Portuguese test: red, and **still red**: there are no batches yet.

## Agent passes in the scratch (not committed)
- `data/forms.tsv`: the top 15,000 lower-case forms of FrequencyWords pt_full.txt. Its SHA-256 matches `ptfrequency/pin.json`. Stoplist, brazilian and spellings forms are removed.
- `lemma/NNN.prompt|out`: the lemma pass (form → headword, pos and gloss, or an x-mark). **17 of 50 done**; the rest was stopped. Rerun with `node tools/ask.mjs lemma 8` from the scratch: it skips files that already have a `.out`.
- `pos/`: the pos and gloss pass for the 1,280 A1/A2/B2 placement words. **4 of 5 done** (004 missing).
- Planned next step (not written yet): rank lemmas by summed form counts. Drop placed words, `-` words and x-marked forms. Take the top 1,300 as approximate ≈ B1 and the next 2,000 as approximate ≈ B2, the B2 part only for words with a picture. Write a `levels.json` (`≈ A1`/`≈ A2` from the placements) and `words.tsv`, then run `plan pt --list … --words … --cache <scratch>/cache`.
  - The cache needs the OpenMoji json and zip and the CLDR files under their pinned names. They were pre-downloaded in `review-747/cache`. Node fetch may not use the proxy, so pre-download them with curl.

## Interface string reviews
- de: two reviewers, both OK as drafted.
- ja: two reviewers, both OK. Applied for consistency: 「英語版Wiktionary」, because the app writes Wiktionary in Latin letters everywhere.
- es: one reviewer. Applied: "docentes nativos de chino, japonés, ruso y portugués europeo", and "el Wiktionary en inglés" for consistency with the app.
- hr: one reviewer suggested "Wječnik". Not applied: the app uses "Wiktionaryja" elsewhere, so the string says "engleskog Wiktionaryja".
- zh-Hans: one reviewer, OK. Applied for consistency: "英文 Wiktionary".
- A second look on the final ja/es/hr/zh strings (`i18n2/`) was started. The outputs for ja-r1, ja-r2 and zh-r1 exist (unread); es and hr were stopped. Read them and record them in `docs/i18n/{de,ja,es,hr,zh-Hans}/REVIEW.md` (not written yet).

## Left
1. Finish the lemma and pos passes, build the approximate list and words.tsv, then run `plan pt`.
2. Run `run pt suggest|a|b|c`, then a round 2 adjudicator read of everything grouped by topic, repeated until nothing blocks. Then `build-topic-labels.mjs` with `LANGS` plus `'pt'` and the header comment updated.
3. Write `scripts/topics/pt/REVIEW.md` (rounds, coverage, the approximate B1, the rekey follow-up).
4. Documentation:
   - `docs/sources.md` "Topic labels": a Portuguese bullet, with CLDR pt/pt-PT read only for this.
   - `LICENSING.md` topic labels paragraph.
   - `scripts/topics/NOTICE.md` (pt/ batches).
   - `docs/wiki/Data-and-licences.md`.
   - Comments in the `server/internal/topics/topics.go` package doc and the `TopicsForKey` doc.
   - The `docs/i18n/*/REVIEW.md` entries.
   - `docs/releases/NEXT.md` line.
   - Rulings "P13 builder rulings" in plan §8 (decisions below).
5. `make format`, `make lint`, the tests; open the PR with the attribution first line; wait for CI with `waitci.sh`.

## Decisions taken (to write as P13.x rulings)
- P13.1: whole words, no sense rows, no reading, the same as R13.1, because the meaning packs differ per pair and pt-levels names no reading.
- P13.2: a key is the pt-words entry a level row resolves to, the first of its form. Without a build, it is `<form>|<pos>` from the builder's list, and `rekey` fixes it after the first real build. There is no contract change.
- P13.3: words with a picture come from the picture matcher, using English glosses (verbs with "to") and CLDR 49 names with pt-PT over pt (autocarro, not ônibus). It gives only a hint; every word is teacher-reviewed.
- P13.4: ≈ B1 (frequency fill) is approximated from the pinned FrequencyWords list, using the agents' lemmatisation, until the real pt-levels exists. `plan pt --pt` then adds whatever the real list has that the batches lack.
- P13.5: the Sources credit names English Wiktionary. FrequencyWords is credited in the file's attribution.
