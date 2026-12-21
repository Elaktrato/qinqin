# Russian and European Portuguese: handoff (2026-12-21)

This is the state of the Russian (#705) and European Portuguese (#732) work in milestone v0.14.0, written so another
orchestrator can take over at any point. Plans: [Russian](../../plans/2026-12-20-russian-plan.md) and
[Portuguese](../../plans/2026-12-20-portuguese-plan.md); the rulings are in each plan's §8 and the owner's answers in §9.
The builder brief every builder follows is [`builder-brief.md`](builder-brief.md); the merge queue script is
[`mergeq.sh`](mergeq.sh).

## How the run works

- **The orchestrator merges; builders never do.** Each item is one builder, one branch, one PR into `develop`, with
  the brief's rules: tests seen red first, never skip or loosen a test, no rebase, no force-push, no stash, merge commits
  only, the owner's commit trailers, `gh api` REST only.
- **Merging:** a PR merges only when every check has passed on a head with `behind_by` 0 against `develop`:
  `gh api -X PUT repos/Elaktrato/qinqin/pulls/N/merge -f merge_method=merge -f sha=<head>`. Then comment on and close
  the issue by hand (a PR into `develop` closes nothing). `mergeq.sh N…` does this in order: it updates the branch,
  waits for CI and merges, and stops on conflicts or a failed check.
- **Failed checks:** rerun only the emulator's "DevTools socket closed" error, once. Any other failure is root-caused
  in its own issue and PR, without loosening the test (#765, #767, #771, #785, #786 and #806 went this way). The owner
  approved one tolerance change, in #776.
- **ContractVersion must rise at each merge.** Open PRs hold the numbers below; renumber at merge time if the order
  changes (`version.go`, `version.json`, the CHANGELOG entry at the top; `TestContractVersionMatchesTheChangelog`).
- **Content rule (owner):** everything learners see in Russian or Portuguese is reviewed by subagents acting as native
  teachers (two plus an adjudicator, notes in a `REVIEW.md`, `humanReviewed: false`). German prose and interface
  strings also get native-German reviewer agents; de and ja interface strings get two reviewer agents each.
- **Owner rulings of 2026-12-21:** rude words, slurs and vulgar meanings stay in the dictionaries, labelled and never
  first; stoplists only steer decks. Common slang counts as a normal meaning. CC BY-SA 3.0 data is accepted in general.
  One language pair per dictionary pack; shared data in language-only packs. Explanations in English and German.
  European Portuguese, with the 1990 spelling as Portugal applies it.
- **Blocked in this sandbox:** creating releases or uploading release assets (the owner does it); kaikki.org,
  dumps.wikimedia.org, tatoeba.org, opencorpora.org, openrussian.org and Commons (the `russian-packs` and
  `portuguese-packs` workflows reach them on GitHub's runners); CI artifact downloads (job logs are readable, and the
  workflows print review samples into them).

## Merged

Russian (14 of 22 items): R0 #708, R1 #709, R2 #710, R3 #716, R4 #717, R5a #715, R5b #718, R6 #720, R7 #719, R11 #712,
R12 #713, R13 #723, R14 #714, plus #783/#784 (rude words kept), #778/#791 (gloss overrides), #789/#795 (rude labels in
the app, contract 240). Portuguese (7 of 20): P0 #734, P1 #735, P2 #736, P5a #737, P10 #738, P14 #740 (and P0 via #779).
Others: #731 Android self-update, #754 add-on updates, flake fixes #765, #767, #771, #785, #786.

## Open PRs, in merge order

`develop` is at ContractVersion 240. An integrator agent was taking #760, #798, #803 and #805 one at a time.

| PR | Item | Contract | State |
|---|---|---|---|
| #760 | R10 Cyrillic trainer | 241 | green; merge develop, then merge |
| #798 | P12 IPA face | 242 | green; after #760 |
| #803 | P3 Portuguese forms and clitics | 242 → **243** (and migration 143) | after #798 |
| #805 | R15 Russian starter set | 243 → **244** | after #803 |
| #811 | Server: sync cursor behind long imports and restores (#806, part 1) | none | green; in the queue |
| #813 | R8 Russian word page and cards | check the PR | report not read yet |
| #804 | P5b Portuguese levels (estimated) | none | waits for the #806 client fix (an unrelated e2e flake) |

In progress when this was written (their PRs may appear): R16 course (#725), R17 theme decks (#726), #799 first-meaning
fixes (Russian), #806 part 2 (the web study cache's lost refresh, branch `fix/806-study-cache-refresh`).

## Next items

- Russian: R9 drills (#722, after R8), R18 audio (#727, owner's machine), R19 extras (#728), R20 end-to-end and
  handoff (#729).
- Portuguese, each after its Russian twin: P4 (#742), P6 (#744), P8 (#745), P9 (#746), P13 (#747), P15 (#748),
  P16 (#749), P17 (#750), P18 (#751, owner's machine), P19 (#752), P20 (#753). Then #812 (pt-frequency
  decontaminated counts).
- Follow-ups: #766 (explanation language per workspace), #799 (rest), #770 (Play services fonts provider).

## Publishing the data (owner steps)

**Russian:** after #799 merges:
1. Run `russian-packs`.
2. The teacher reviews read the run's output, from the job log: `stress-filled.tsv`, the flagged lines of `gaps.tsv`,
   and the sentence sample (`scripts/ru-sentence-review.mjs`, `server/tools/tatoeba/REVIEW-ru.md`).
3. Commit the corrections and run the workflow again.
4. The owner uploads the zips to a `data-<date>` pre-release.
5. Commit the pin lines to `plugins/data/remote-packs.tsv`.

The levels CSV is the asset `data-2026-12-21/words-levels.csv`, uploaded and verified against `levels-pin.json`.

**Portuguese:** the same with `portuguese-packs`, including a round-4 teacher review of `REPORT-levels.md`.

## Waiting on the owner

- **The Lingua Libre audio run on the owner's machine:** commons-audio-ru (#727) and commons-audio-pt (#751). The
  prompt was given in the session.
- **Device checks before release:**
  - Russian voices say писа́ть, not пи́сать (the starter set);
  - the on-screen keyboard and fonts on a phone;
  - Android self-update from release N to N+1.
- **AMO credentials** for Firefox signing (secrets `AMO_JWT_ISSUER`, `AMO_JWT_SECRET`), deferred.
- **Leftover branches to delete:** `render-screenshots/754-addon`, `render-screenshots/754-addon-2`, `diag/771-1`,
  `diag/771-2`, `diag/771-3` and `feature/711-cyrillic-on-713`. The proxy refuses deletion from here.
