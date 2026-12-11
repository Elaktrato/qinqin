# Home prompts stay dismissed: the level-check snooze and the milestones watermark

Owner request 2026-12-08. Branch `fix/home-prompt-snooze` from `develop`. Home, "What you are learning": the
level-check offer ("Check your level", experimental) and the milestones card ("You reached 8 milestones … Hide")
came back after being dismissed, for example after switching workspaces or reopening Home.

## Cause

- **Level check, "Not now"**: stored only in this browser's localStorage, per workspace
  (`qinqin.levelcheck.dismissed.<workspaceId>`). Another workspace (even one of the same language) offered it
  again, and so did every other device, the Android app and a new browser profile. It was never per account.
- **Milestones, "Hide"**: marks every milestone the card covered as seen with one synced keyed row per milestone,
  `milestone:<id>`, **in the workspace it was shown in**. Milestones are computed per workspace, so another
  workspace's card shows that workspace's own unseen ones ("You reached 8 milestones" again), however long ago they
  were reached. Hiding in one workspace never told the others.

## Design

One new **user-global keyed row `home-prompts`** (synced, last write wins, backed up with the other user-global
keyed rows; contract `settings/home-prompts.json`):

```json
{"version": 1, "levelCheck": {"zh": "2026-12-08T09:30:00.000Z"}, "milestonesHiddenAt": "2026-12-08T09:30:00.000Z"}
```

- `levelCheck`: workspace language → when "Not now" was last chosen. The offer stays away for **30 days** in every
  workspace of that language, on every device. Per language, not per workspace or account: the check is about one
  language's level lists, so a second Chinese workspace asks nothing new, while a Japanese workspace's check is a
  different question the learner has not declined yet.
- `milestonesHiddenAt`: when "Hide" was last chosen, in any workspace. Home's card then shows only unseen milestones
  reached **after** it, so it returns only for a new milestone; the older unseen ones of other workspaces stay in the
  milestone history ("New"), just not on Home. The per-milestone seen rows are written as before.
- A write re-reads the row, keeps every other key and a newer `version`, and never moves a stamp back (the later of
  stored and new wins), so two devices converge.
- **Device mirror**: the last known row is kept in localStorage per user (`qinqin.homePrompts.<userId>`, wrapped in
  try/catch). A dismissal lands there first, so a remount, a workspace switch or a reload while offline already
  honours it; the next successful read merges the mirror back into the row.
- **Legacy key**: a `qinqin.levelcheck.dismissed.<workspaceId>` of `1` counts as a "Not now" now (written to the row,
  the old key removed), so nobody sees the offer again on the day this ships.

## Rulings

- Ruling: 30 days — long enough not to nag (the owner dismissed it more than once), short enough that the learner
  has studied enough since for the coverage figure to have moved, which is when the check is worth offering again —
  cost if wrong: one constant (`LEVEL_CHECK_SNOOZE_DAYS`).
- Ruling: a synced keyed row, not localStorage alone — the existing user-global keyed rows (`workspace-order`,
  `nav-layout`, `widget-options`) are the mechanism for a person's own view state across devices; localStorage was
  the cause of the level-check bug — cost: a new key family, so a contract change (contract 163; 161 and 162 are taken
  by open branches).
- Ruling: privacy — the row holds two kinds of time stamps and language codes, only the learner's own, nothing the
  server reads or reports; it goes with the account like any keyed row — cost if wrong: drop the row, keep the mirror.
- Ruling: one row with both prompts rather than a row per prompt — fewer rows, one re-read-before-write — cost: a
  write of one member rewrites the other's (last write wins per row, as for `nav-layout`).
- Ruling: the watermark is the moment of "Hide", not the newest milestone it covered — the owner's words ("only for
  milestones newer than the dismissal") — cost: a milestone of another workspace reached earlier the same day is not
  announced on Home (still in its history).

## Tasks

1. Contract: `settings/home-prompts.json` (row, parse, write, snooze, card), `keyed/families.json` + README,
   `settings/README.md`, `overview.md`, `milestones/README.md`, CHANGELOG, contract 163 (`version.go`,
   `version/version.json`), `server/internal/keyed/families.go`, `core_rows_test.go`.
2. Tests first (seen red): `lib/home/homePrompts.test.ts` (fixture), `lib/home/homePromptsStore.test.ts`
   (mirror, merge, offline), `LevelCheckOffer.dom.test.ts` (snooze across a workspace switch of the same language
   and a remount, expiry after 30 days, the legacy key), `loadMilestones.test.ts` / a HomeMilestones DOM test
   (hidden across a workspace switch and a remount, back only for a newer milestone).
3. Code: `lib/home/homePrompts.ts` (pure), `lib/home/homePromptsStore.ts` (I/O), `ROW_FAMILIES`, LevelCheckOffer,
   HomeMilestones and `loadMilestones` (`hiddenBefore`).
4. `docs/releases/NEXT.md` "Fixed". No new interface text, so no i18n.

## Execution record

- Red first: with the new DOM tests and the component still on the old helpers, `LevelCheckOffer.dom.test.ts` failed
  (9 failed in placement + home); `HomeMilestones.dom.test.ts` failed with HomeMilestones.svelte reverted (no row
  written on Hide). Green after the change.
- One mistake of my own on the way: the test rows carried `updatedAt: 't'`, which `readableRow` rightly refuses
  (the row read as missing); the fixtures now use an RFC 3339 stamp.
- Contract 163: origin/develop is at 160, origin/fix/490-client-500 at 161, origin/fix/503-dictionary-order at 162.
- The README gallery (`e2e/readme/gallery.spec.ts`) still answers the level check through the old device key; the
  app turns it into the snooze, so the gallery is unchanged (comment updated). No screenshot baseline dismisses either
  prompt, so none should change.
- No new interface text, so no i18n.
