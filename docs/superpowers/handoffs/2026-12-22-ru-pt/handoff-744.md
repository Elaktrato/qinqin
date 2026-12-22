# Handoff: P6 #744, European Portuguese example sentences

- Branch: `feature/744-pt-sentences` (worktree `/home/user/qinqin/.claude/worktrees/744`). It is pushed. Head
  `399add105011de13abb59a9985203841f0e21702`, the merge of origin/develop, has no uncommitted changes.
- **PR #829 is already open** (opened before the pause; left as it is): https://github.com/Elaktrato/qinqin/pull/829.
  Elaktrato is assigned. A review request was refused (422: the author is Elaktrato).
- Commits: `871ba22ba` refactor (the Russian filing renamed to language-neutral `filed_*.go`), `c1e44c840` feature,
  `399add105` merge of origin/develop (conflicts in the workflow, NEXT.md, the plan and Data-and-licences were resolved
  by keeping both sides).

## CI at the pause

On 399add105 these checks had passed: changes, go (govulncheck, licences), the npm jobs, and the stage jobs. Still
running: go, test, e2e 1–4 and axe, addon, analyze. **Next step: `/home/user/qq-tools/bin/waitci.sh 399add105…`, then
root-cause any failure.** Locally these passed: `make lint-go` (0 issues), `go test ./tools/tatoeba ./tools/portuguesepacks
./internal/sentences ./internal/pack`, `node --test scripts/*.test.mjs` (752 pass), `check-sources`, and the web
`tests/repo`.

## Done

- `go run ./tools/tatoeba portuguese` builds pt-sentences-tatoeba-en and pt-sentences-tatoeba-de.
  - Filing goes through pt-forms, through headwords and through the pt-lemma clitic rules.
  - The variety filter is `variety.go`. Its values are in `rules.json` under portuguese.variety.
  - The context rule is `context.go`, with agreement.
  - heldWords (16 E5 words plus trem) appear in the review sample as rank 0 and are kept out of the packs.
  - The build writes `check-pt.tsv` (`variety_check.go`).
- The portuguese-packs workflow downloads Tatoeba, builds both packs, and prints review-pt, variety-pt and
  check-pt (.tsv.gz.b64) into the job log. Both packs are added to the release ids.
- scripts: `pt-sentence-review.mjs`, plus the shared `sentence-review-cli.mjs` and `sentence-review-lib.mjs`.
  itemLine marks held items.
- Docs updated: REVIEW-pt.md, docs/sources.md, docs/wiki/Data-and-licences.md, LICENSING.md, NEXT.md, plan §8
  "P6 builder rulings" (P6.1–P6.7), and an empty skip-pt.tsv with its header.
- No ContractVersion change and no migration.

## Tests seen red first

- portuguese_test.go did not compile before the implementation.
- TestPortugueseFiling failed with nounAfter/verbAfter removed.
- TestPortugueseHeldWords, TestPortugueseCheckSample, TestVarietyTag (compile), and the *suco de abacaxi* phrase case
  failed.
- In TestPortugueseFiling, the trem-held case failed.
- In the pt-sentence-review tests, itemLine held and TASK "held" failed.

These were written after the code: TestVarietyMarkers, TestSplitWordsStart, TestSentenceParts, and part of
TestPortugueseContext.

## Review status (agents, humanReviewed false). Files: review-744/

- **Round 0:** the fixture sample, 112 lines (`round0/`, committed under `testdata/portuguese/review/`). Two teachers
  and an adjudicator reviewed it, which gave 8 skip lines.
- **Rules round 1** (`rules1/`): prompts plus answer-a (Lisbon), answer-b (Porto), and answer-c (the adjudicator's
  final values), all implemented.
- **Rules round 2** (`rules2/answer-c.md`): the adjudicator checked the implementation and found no blocking issue.
  Its changes D2, D5, D7, D8, D9, D10, 2.2 and D6 are applied.
- No German prose and no de/ja UI strings were added, so no German or UI review was needed.
- `genfixture.py` writes testdata/portuguese; the golden files come from `UPDATE_GOLDEN=1`.

## Decisions

- fato is held instead of the clothing-signal rule (stricter). The adjudicator accepted this.
- gerundNotAfter leaves out nos, os and as.
- trem is held permanently.
- Phrases are bounded by non-letters, `^` means sentence start, and `\b` is refused.
- Only the ê/ô phrase is masked (`"masked": true`).
- The review ranks words by Tatoeba frequency.

## Left

1. Wait for CI on #829 and fix any failure I caused. (#770's emulator FontsProvider failure is a known issue, not mine.)
2. Owner or orchestrator, after merge:
   1. Run portuguese-packs.
   2. Decode the 3 TSVs from the log (the command is in REVIEW-pt.md).
   3. Run the blocking checks (real tag names, check-pt.tsv) as a rules round.
   4. Run the sentence review (`node scripts/pt-sentence-review.mjs plan/run a/b/c/apply`), commit skip-pt.tsv, and
      rerun the workflow.
   5. Upload the zips to a data-<date> pre-release.
   6. Pin with gloss `-` and `de`.
3. Follow-up issue (adjudicator "LATER"): rank sentences by European evidence and by owner, limit você, …
