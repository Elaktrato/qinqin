# Russian and Portuguese run: paused 2026-12-22 ~07:00 UTC (owner's request)

This folder lives on branch `claude/project-thread-ysupg4` only (not on develop). It continues
`docs/superpowers/handoffs/2026-12-21-ru-pt/` on origin/develop: that README and its `builder-brief.md` still hold the
rules and the way the run works. Where they disagree, this file wins.

Nothing is running: every builder stopped at a safe point, branches are pushed, nothing is half-merged.

## State of develop

- ContractVersion **248**, last migration **144_deck_packs.sql**.
- Merged on 2026-12-21/22, in order (issues commented and closed by hand):
  #760 (241) · #798 (242) · #803 (243, migration 143) · #805 (244) · #813 (245) · #815 (closed #806) · #804 ·
  #820 (four e2e shards; #819) · #816 (246, migration 144) · #817 (247) · #818 (#799 first meanings; #799 commented,
  left open for its other parts) · #825 (npm advisories; #824) · #823 (OpenCorpora download errors; #822 open) ·
  #826 (P4, #742) · #827 (#770 Play services fonts provider) · #821 (R9 drills, 248, #722).

## Progress after the pause (new session, 2026-12-22 from ~07:00 UTC)

- #829 merged 07:12 UTC as `131d63e8e`, #744 closed.
- #828 merged as `08bd670f4` with **contract 249**, #745 closed. In the develop merge the `genders` drill moved from
  `genderAid === 'grammar'` to the profile's `grammarDrills` list (Russian: genders, aspect-pairs, case-endings), ruling
  P8.10: otherwise Portuguese's new gender aid offered the Russian m/f/n drill. **P9 adds `genders` to pt's
  `grammarDrills`** when its o/a drill exists. Next contract number: **250**.
- portuguese-packs dispatched on develop `131d63e8e` (run 51000205241). P13 waits for it so that it can key and level
  from the real build instead of the approximate ≈ B1 (handoff-747 "Left" 1 becomes `plan pt --pt <build>`).

## Merge queue (next contract number: 249)

1. **#829** P6 example sentences (#744), branch `feature/744-pt-sentences`, head `399add105`. Up to date with develop
   at the pause, no contract, no migration. CI was still running (go, test, e2e, addon, analyze): wait with
   `tools/waitci.sh 399add105011de13abb59a9985203841f0e21702`, root-cause anything red, merge, close #744.
   Details: `handoff-744.md`, reviews in `review/review-744/`.
2. **#828** P8 word page and cards (#745), branch `feature/745-pt-wordpage`, head `6e500da5f`. Ready, not draft.
   Contract 248 on the branch collides with develop: merge origin/develop in, renumber to **249** (version.go,
   version.json, CHANGELOG heading, plan rulings naming the number), 24 new screenshot baselines (no old one changed).
   The new e2e spec was written after the code (not seen red). Details: `handoff-745.md`, reviews in `review/review-745/`.
   If #829 merges first, #828 is merged second with 249; any later contract PR takes 250, and so on.

## Paused work in progress

- **P13 topic labels (#747)**: branch `feature/747-pt-topics`, head `20df6b44f` (WIP commit), **no PR**. Two new tests
  are red on purpose until `pt.json` exists (`TestShippedFilesParse` pt, `TestPortugueseLabels`, and the pt test in
  `scripts/topic-coverage.test.mjs`). Blocked in practice by the missing portuguese-packs build (below); the builder
  designed a `<form>|<pos>` keying with a `rekey pt --pt <build>` step for later. What is left, and the drafted
  rulings P13.1–P13.5: `handoff-747.md`; agent prompts and outputs: `review/review-747/review-747.tgz`.

## Data runs and reviews owed

- **portuguese-packs has never run successfully.** P4 (#826, merged), P6 (#829) and P13 all need its output. After #829
  merges: dispatch `portuguese-packs` (its timeout is now 120 minutes for the ~1 GB Wiktionary downloads), then
  - P4: teacher reads of `filled.tsv` and `gaps.tsv` from the job log; fixes go into `fill-checks.tsv`.
  - P6: decode `review-pt.tsv`, `variety-pt.tsv`, `check-pt.tsv`; run the blocking checks (real tag names,
    `check-pt.tsv`) as a rules round, run the sentence review, commit `skip-pt.tsv`, run the workflow again.
  - P13: `rekey pt` / `plan pt` on the build.
  - Then ask the owner to upload the zips to a data-<date> pre-release, and commit the pin lines.
- **Russian publishing is ON HOLD by the owner's choice** ("Hold publishing until I look"). The 2026-12-22 run of
  `russian-packs` failed: `https://opencorpora.org/files/export/dict/dict.opcorpora.xml.bz2` returns 404 and the
  downloads page is a default nginx page (#822, open; #823 made the error readable). Do not retry or work around it
  until the owner says so. Steps after that: run russian-packs; teacher reviews of stress-filled.tsv, gaps.tsv and the
  sentence sample from the job log; commit corrections; run again; owner uploads zips to a data-<date> pre-release;
  commit pin lines.

## Next items after the queue (one builder each, a few at a time)

P9 #746 (R9 is merged, so unblocked) · P15 #748 · P16 #749 · P17 #750 · R19 #728 · then R20 #729 · P19 #752 ·
P20 #753 · #812. P18 #751 and R18 #727 are closed (audio dropped). P13 #747 resumes from its branch.

## Open questions for the owner

- None blocking. Earlier note: a word that is only a slur (хач) starts with a plain description, then the labelled
  slur sense; the owner did not object.

## Tools (`tools/`)

Copies of the helper scripts. They assume `/home/user/qinqin` as the clone and `/home/user/qq-tools/bin/` as their
home (prep.sh calls `/home/user/qq-tools/bin/keepboth.py`): copy them there or fix the paths.

- `waitci.sh SHA`: waits until every check run on SHA is done, prints the failures.
- `prep.sh WT BRANCH NEWNUM`: worktree, merge origin/develop, keep both sides of CHANGELOG / plans / NEXT.md /
  i18n REVIEW.md, take ours on the version files, renumber ContractVersion. It does not `git add`: resolve MANUAL
  files, check for conflict markers, then add and commit.
- `keepboth.py FILE`: resolves a conflict by keeping both sides.
- `domerge.sh PR SHA ISSUE NOTE`: merge pinned to the head SHA (merge_method=merge), comment on the issue, close it.

Renumbering also covers plan rulings that name the number, and for courses `fillFormat` in
`server/internal/courses/gather.go`. Updating a PR branch from develop can also be done with
`gh api -X PUT repos/Elaktrato/qinqin/pulls/N/update-branch -f expected_head_sha=<head>` when there is no conflict and
no renumbering.

`env-notes.md`: the environment notes given to builders in the last container (Node 26 path, Go with
`GOTOOLCHAIN=auto`, Chrome for Testing 160 for baselines, locks, reviewer agents via `claude -p` with no tools).
Reinstall Node 26 (nodejs.org, SHASUMS256 check) and CfT 160 in a new container. Use the commit trailers of your own
session, not the ones in that file.

## Branches the owner may delete

Merged: fix/russian-packs-download-404, fix/addon-sign-parse5, fix/819-e2e-four-shards, fix/770-no-fonts-provider,
feature/722-ru-drills, feature/742-pt-german-meanings, plus those listed in the 2026-12-21 README.
