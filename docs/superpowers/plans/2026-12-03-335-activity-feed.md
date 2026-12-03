# #335 — community: group activity feed, milestones only, opt-in (2026-12-03)

Issue #335 (milestone v0.10.0, folded in from the former v0.11.0 community work). Branch
`feature/v0100-335-activity-feed` from `feature/v0.10.0` at `08b0c3d5` (groups #313, permissions #319, friends #236,
shared decks #142/#336, classes #187). **Contract 116, migration 102** (the orchestrator renumbers). #334 (group
challenges, contract 115, migration 101) runs in parallel and merges first: the social routes are declared through
`init()` in `activity_social.go`, the gated routes and maintenance classes in their own blocks.

## Inputs read

- The issue: items from milestones only (a unit or section finished, a level reached, a streak of 7, 30, 100 days,
  a challenge met, a deck published), never study content, reviews, journal text or mistakes; opt-in per person and
  per kind, all off; a preview shows exactly what others will see; shown on a group page and optionally as a Home
  widget; one small reaction (👏), no comments; only members of the groups the person shares with; block and report
  (#329); tests: nothing without opt-in, blocked users see nothing.
- Owner decision (2026-11-27 comment, v0.11.0 plan row): one reaction (👏), no comments; milestones only, opt-in
  per kind.
- Patterns: #236 (per-kind switches all off, `ExportSkip` links), #332 (one vote per person: the reaction), #329
  (`socialRoutes` via `init()`, `guardSocial`, `blockedPeers`, `requireInteract`, `blockProbes`, `PersonSafety`),
  #319 (adding a key), #313 (`requireGroup`, active memberships), #187 (`ForgetMemberSQL` / `ForgetGroupSQL`),
  #94/#225 (the milestone catalogue and its seen rows `milestone:<id>`).

## What

Server: `server/internal/activityfeed` (sharing, items, reactions, delete rules), `server/internal/api/handlers_activity.go`,
migration 102, a new permission key `shareActivity`. Web: `lib/api/activityFeed.ts`, `lib/activityfeed/` (rules and
`GroupFeed.svelte` on the group page: the feed, the reaction, report and block, and "What I share" with the switches
and the live preview). Contract `docs/contracts/activity-feed/` (116).

### Where items come from

An item is one of the person's **seen milestone rows** (`milestone:<id>` keyed rows, `docs/contracts/milestones/`,
#94/#225) of a shared family, or a **published shared deck** (#142):

| kind | source |
|---|---|
| `streak` | `streak:<n>` with n ≥ 7 |
| `unit` | `course-unit:<course>:<unit>` |
| `section` | `course-section:<course>:<section>`, `course-graduated:<course>` |
| `level` | `level-complete:<levelDeckId>` |
| `deck` | a published, not hidden shared deck of the person, server-wide or of this group |

The day is the row's `reachedDay` (the deck's publication day); only the last 30 days (by the server's date) show.
Titles are resolved on the server from the installed course and level packs (`courses`, `levels`); an id the server
cannot name is left out.

### Routes (all `accUser`, `noTok`, gated by `shareActivity`)

| route | owner | what | social guard |
|---|---|---|---|
| `GET /api/activity/sharing` | self | my switches `{kinds, groups}` | exempt: the caller's own |
| `PUT /api/activity/sharing` `{kinds, groups}` | self | save them (groups: active memberships only) | exempt: reaches nobody |
| `GET /api/groups/{id}/activity` | group | the feed of the group | list: each author (`blockedPeers` + reach) |
| `GET /api/groups/{id}/activity/preview` | group | every item of mine as this group would see it, each with its kind (the web filters by the switches) | exempt: the caller's own |
| `PUT /api/groups/{id}/activity/reaction` `{userId, item, reacted}` | group | 👏 or take it back: `{reactions, reacted}` | the item's author |

## Rulings

- Ruling: items come from the seen milestone rows, not a second derivation on the server — the milestone rules
  (streaks with vacations, course units by own work, level completion by replay) live in the clients and their
  fixtures; the rows carry the id and `reachedDay`, so the feed shows exactly what the learner celebrated — cost if
  wrong: a milestone shows in the feed only after its owner saw its card (Home or Stats → Week), and a client could
  write a fake row (as it could push fake events for #236's numbers).
- Ruling: kinds `streak`, `unit`, `section`, `level`, `deck`; counts (reviews, words, reading hours, journal entries,
  days active) are never shared and streaks only from 7 days — the issue's list, and the more private option —
  cost if wrong: a learner cannot share "1,000 reviews".
- Ruling: "a challenge met" (#334) is not a kind here: #334 is not in this branch's base; the orchestrator's re-merge
  (or a follow-up) adds a `challenge` kind from #334's own records — cost: the feed lacks challenges until then.
- Ruling: the switches are one set per person (all off) plus the groups shared with (none by default): the issue's
  "opt-in per person and per kind" and "only members of the groups the person shares with" — cost: no per-group kinds.
- Ruling: leaving or being removed from a group drops that group from the person's sharing (rejoining does not bring
  it back), and the group's deletion drops it from everyone's — the more private option — cost: a returning member
  switches it on again.
- Ruling: a new permission key `shareActivity`, not `social` — `social` is the friends switch (#236) and #334's
  challenges; a children's group must be able to turn the feed off alone (as #332's `shareNotes`) — cost: one more
  key in the group permissions list.
- Ruling: reach = both people's `shareActivity` and #329's `CanInteract`; an author out of reach is left out of the
  feed and 404 to a reaction — cost: none.
- Ruling: the item shows its day only (`YYYY-MM-DD`), the workspace's language, and the course, unit, section,
  level or deck title — never a time, a count or a study detail — cost: none.
- Ruling: a deck item shows in a group's feed only when the deck is visible there (server-wide or published to that
  group) and not hidden by a moderator — a group deck must not leak into another group's feed — cost: none.
- Ruling: one reaction per person and item (👏), not on one's own item (422), no budget (one row, like #332's
  votes); the count is everyone's reactions (a number naming nobody, also of people the viewer blocked, as #336's
  average); reacting needs the item visible to the caller in that group — cost: none.
- Ruling: report and block name the person (`user` kind with the group's id, `PersonSafety`); an item has no text of
  its own, so the reserved `feedItem` kind stays unused — cost: none.
- Ruling: no Home widget in this issue — the issue marks it optional and the group page carries the feed; a widget
  needs a cross-group route and a registry entry — cost: members open the group page to see the feed.
- Ruling: reactions stay when an item leaves the 30-day window or its kind is switched off (they show again with
  it); they go with either account; reactions on a deleted workspace's or deck's items stay until the account goes
  (ids are never reused: AUTOINCREMENT) — cost: a few orphan rows.
- Ruling: all three tables are user data removed with the account, never in a personal export (`ExportSkip`, links
  to other people of this server), kept on restore; the server backup is the database copy — cost: moving servers
  loses the switches.

## Tasks

1. Plan (this file).
2. Store and migration 102 (`internal/activityfeed`): sharing, items, reactions, the delete rules (account, group,
   leaving or removal), storage, `shareActivity`. Test-first.
3. Routes, guard declarations, block probes, matrix probes, maintenance classes, fixtures; contract 116. Test-first.
4. Web: client, rules, `GroupFeed.svelte`, permission label, i18n, jsdom tests, e2e spec (not run locally).
5. Wiki, NEXT.md, this plan's record.

## Local follow-up

- Two or three accounts in a group on phones: switch kinds and the group on, see the preview, reach a 7-day streak
  or finish a course unit (dismiss the card), see the item in the group, react, report and block, leave the group.
- Follow-up (orchestrator, 2026-12-03): a `challenge` kind ("a challenge met") from #334's records, now merged in.
- The group page's feed at 360 px and in the Android WebView (no browser was run here; the e2e spec runs in CI).

## i18n: not reviewed

Changed after CI (orchestrator, 2026-12-03): `groups.feed.mine.save` is now "Save sharing" / „Auswahl speichern“ / 「共有設定を保存」, named apart from `groups.settings.save` on the same page (two "Save" buttons broke `groups.spec.ts` and are ambiguous for screen readers; „Freigabe“ means approval in the German glossary, so it was not used).

No teacher reviews (owner decision 2026-12-02); de and ja written here and self-checked against the glossaries
(milestone = Meilenstein / マイルストーン, streak = Serie / 連続記録, day streak = Tage in Folge / {n}日連続, course /
unit / section = Kurs / Einheit / Abschnitt and コース / ユニット / セクション, level = Stufe / 級, deck = Deck / デッキ;
du; です/ます, no あなた, no spaces around placeholders). 30 new keys (en, de, ja, notes), none changed — for #376.
Open terms: "applaud" (applaudieren / 拍手する) is in neither glossary; the permission label "Activity feed" is
"Aktivitäten" / 「アクティビティ」 and may be confused with #315's group admins' "Activity" view; German "Was du teilst".

- `groups.feed.clap`
- `groups.feed.clapNamed`
- `groups.feed.intro`
- `groups.feed.item.deck`
- `groups.feed.item.graduated`
- `groups.feed.item.level`
- `groups.feed.item.section`
- `groups.feed.item.streak`
- `groups.feed.item.unit`
- `groups.feed.kind.deck`
- `groups.feed.kind.level`
- `groups.feed.kind.section`
- `groups.feed.kind.streak`
- `groups.feed.kind.unit`
- `groups.feed.loadFailed`
- `groups.feed.mine.group`
- `groups.feed.mine.kinds`
- `groups.feed.mine.kindsHint`
- `groups.feed.mine.save`
- `groups.feed.mine.saveFailed`
- `groups.feed.mine.saved`
- `groups.feed.mine.title`
- `groups.feed.none`
- `groups.feed.preview.none`
- `groups.feed.preview.off`
- `groups.feed.preview.title`
- `groups.feed.reactFailed`
- `groups.feed.title`
- `groups.permissions.key.shareActivity.hint`
- `groups.permissions.key.shareActivity.label`

## Execution record

- Task 1 (plan) — 302f3541.
- Task 2 (store, migration 102, delete rules: account, leaving, removal, group deletion) — 54b4d2fd. `feed_test.go` was
  written first and red at compile time (no package), then one red run (the test's own deck seeds broke a unique
  index), then green. `LevelDeckID` is checked against `decks/system-deck-ids.json`.
- Task 3 (routes, `shareActivity`, guard declarations in `activity_social.go`, block probes, matrix probes,
  maintenance classes, fixtures, contract 116) — 2023d150. The handler tests were written before the handlers but
  first run after them (red only at compile time); the fixture and permission walk failures were then fixed by
  regenerating and by adding the key to `group-permissions/api.json`.
- Task 4 (web: client, rules, `GroupFeed.svelte`, permission label, 30 i18n keys, jsdom tests, e2e spec) — 387ab4f7.
  `feed.test.ts` (the contract replay) was red first (no module), then green; the component's jsdom tests were
  written with it. Two catalogue rules caught on the way: one primary action per page (Save is secondary) and
  sentence case ("What I share" → "Your sharing").
- Task 5 (wiki `Group-activity-feed.md`, sidebar, NEXT.md) and this record; the folder rules and the contracts
  overview learned `activityfeed` / `activity-feed/` after the full vitest named them.
- Gates (2026-12-03, this worktree): Go gofmt 0 files, vet clean, `go test -p 2 ./...` 100 packages ok, 0 failures
  (the known IPv6 test did not fail here); `npm run check` 0 errors 0 warnings (2874 files); `npm run build` ok; full
  vitest 1016 files / 19608 tests passed, 0 errors (after the folder-rule and overview fix; the run before failed only
  those two repo tests); `node --test scripts/*.test.mjs` 402 pass 0 fail; `gen-api-docs --check` ok;
  `check-sources` ok; no conflict markers.
- Not built: the Home widget (ruling), the `challenge` kind (#334, ruling).
- Not verified in a browser (owner rule: no local Playwright): the group page's feed and sharing form at 360 px and in
  the Android WebView; `e2e/tests/activity-feed.spec.ts` was written, not run (CI runs it; `/groups/{id}` is already in
  `phone-width.spec.ts`).
