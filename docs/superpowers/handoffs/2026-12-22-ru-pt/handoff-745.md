# Handoff: #745 (P8, Portuguese word page and cards)

- Branch `feature/745-pt-wordpage`, pushed head `6e500da5fc603bf62c21760e44c6773de4be4ae2`. Nothing is uncommitted.
- PR #828 (https://github.com/Elaktrato/qinqin/pull/828) is already open (draft: no, ready). It was opened before the
  pause; it is left as is. Elaktrato is the assignee. (A review request was refused: Elaktrato is the PR author.)
- CI at the pause: 22 success, 3 skipped, others still running. waitci.sh was stopped. Next: run
  `/home/user/qq-tools/bin/waitci.sh 6e500da5fc603bf62c21760e44c6773de4be4ae2` and fix any failure the branch caused.
  If `emulator (core)` fails on FontsProvider, note that #827 (fix for #770) is now merged into this branch.

## Done
- Everything in plan rulings P8.1–P8.9 (docs/superpowers/plans/2026-12-20-portuguese-plan.md, "P8 builder rulings"):
  pt gender aid `grammar`, the grammar line, the variety labels and links, the Brazil chip on meanings, the profile
  member `ipa` plus the workspace setting `ipaCards` (back/never), the IPA in the popup, the vós fold, and slip notes on
  the reverse, dictation and cloze cards.
- Contract 247 → 248 (version.go, version.json, CHANGELOG, profiles.json, settings/ipa-cards.json,
  workspace-settings.json, and the hints cases). No migration. The orchestrator renumbers at merge (develop was 247 at
  the pause).
- NEXT.md, wiki (Settings-tour, Searching-and-entries), and 24 new screenshot baselines pt-word-* (CfT 160,
  looked at). No existing baseline changed.
- Merged origin/develop up to 884a8b71b (#827).
- Local: `make lint` clean, `make docs-check` passes, vitest (entry, flashcards, settings, languages, reader, i18n,
  aids) passes, go test (lang, api, defaults) passes, e2e chromium (portuguese-words, portuguese-workspace,
  portuguese-reader, russian-words, hints) passes, and the portuguese-words screenshots pass.

## Seen red first
- Go TestPortugueseWordPageProfile, the profiles fixture test, ipaCards.test.ts, the hints contract pt case, and
  VocabCard.ipa (3 of 4).
- Against develop's components: the WordFacts Portuguese tests (4), ReverseCard.slip (3), the Senses Brazil test, the
  EntryInflection vós test, the popupIpa tests (2), and IpaCardsSettings.
- glossVariety was red only as a missing module.
- The e2e spec portuguese-words.spec.ts was written after the code and was NOT seen red.

## Reviews
- P8 needs no teacher review (plan: layout; the labels are interface strings).
- de and ja: one round, two reviewer agents each (`claude -p --effort high`, no tools).
  - Prompts and outputs: review-745/prompt-{de,ja}.txt and review-{de,ja}-{1,2}.txt.
  - Keys and values: keys1.json, applied with addkeys.py.
  - Applied and recorded in docs/i18n/de/REVIEW.md and docs/i18n/ja/REVIEW.md ("Portuguese word page and cards").
- Decisions:
  - All four reviewers asked to name the 1990 agreement, so English, German and Japanese now say "before the 1990
    agreement".
  - German keeps „Schreibung“ (the app uses it in 14 strings).
  - Japanese keeps 綴り and 「ポルトガルでは：」.

## Left
- Wait for CI on the head and fix failures this branch caused.
- Follow-ups, listed in the PR:
  - an "In Portugal: autocarro" data column for Brazilian words;
  - the "Brazilian word" typed note (ruling 8.6);
  - whether German IPA follows ipaCards (owner's call), and ipaCards as an admin default;
  - the CJK face for the Latin study word in a ja/zh interface (P8.9).
