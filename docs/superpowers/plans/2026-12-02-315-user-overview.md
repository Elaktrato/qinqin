# #315 — admin: user overview (activity, storage, security state; numbers only) (2026-12-02)

Issue #315 (milestone v0.10.0, folded in from the former v0.11.0 administration work). Branch
`feature/v0100-315-overview` from `feature/v0.10.0` at `99e79e17`. **Contract 100 (first 98; set by the orchestrator), no migration** (the orchestrator
renumbers).

## Inputs read

- The issue (no comments). The v0.11.0 plan's owner decision: **numbers only; group admins see their groups.** The
  orchestrator's prompt: a server admin sees everyone; a group admin sees only active members of their groups and
  only the fields the issue allows group admins; matrix probes (a group admin of A gets 404 for B, a member 403);
  aggregate queries, paged, no N+1, tested with a few hundred users; the more private option when in doubt.
- #313 (`internal/groups`, `requireGroupAdmin`, the 404/403 rule, the consent of a pending membership: "a group
  admin will see members' numbers (#315)"), #319 (permissions; nothing to gate here), #310 (`internal/storage`: the
  per-user report kept in memory by `handlers_admin_storage.go`), #156 passkeys, #325 sessions (`SessionIdle`,
  `SessionMaxAge`), #328 token expiry (`access_tokens.expires_at`), the existing admin user list
  (`auth.ListUsers`: last seen, two-step state, passkeys), `internal/stats` (the activity rules, the replaced-review
  rule), `internal/studyday` (learner days).

## Design

### What is computed

All numbers come from existing data, on request; nothing is stored (no migration, no table).

| Part | Fields | Source | Viewer |
|---|---|---|---|
| account | `id`, `username`, `email` (null under the email policy `off`), `admin`, `disabled`, `mustChangePassword`, `createdAt`, `groups` (`[{id, name}]`, active memberships) | `users`, `group_members`, `user_groups` | server admin |
| activity | `daysSinceActive` (whole days since the newest study event, null: never), `reviews7`, `reviews30` (rolling 7 × 24 h and 30 × 24 h) | `study_events` | server admin, group admin |
| storage | `storageBytes` (the user's total in the last storage report, null before one) | #310's report in memory | server admin |
| security | `twoStep` (any second factor), `totp`, `emailCode`, `passkeys`, `sessions` (live sessions), `lastSignInAt` (newest live session's start), `lastSeenAt`, `tokens` (unexpired access tokens), `tokenNextExpiry` | `mfa_totp`, `users.mfa_email`, `passkeys`, `sessions`, `access_tokens` | server admin |
| group | `role`, `joinedAt` | `group_members` | group admin |

A review counts once: a review whose payload links the earlier one it `replaces` (a changed grade, #131) is not
counted again. Study events stamped in the future (a wrong device clock) are ignored.

**Detail (server admin):** the row, plus the last 30 learner days in the user's own study-day zone (reviews per day
and whether the day had any activity, through `stats.Activity` with the activity rules, exactly the numbers of the
learner's heatmap), `activeDays30`, the live sessions (device label, started, last used) and the unexpired tokens
(scope, created, expires, last used; never the token's name).

### Cost

- The expensive part (activity: two statements over `study_events`, each an index range per user) is cached in
  memory for **60 seconds**; the account, security and group parts are read on every request (cheap tables, and an
  action like disabling shows at once). Membership for the group view is always read live.
- Every part is one aggregate statement over all users (correlated subqueries on indexed columns), never one
  statement per user; filtering, sorting and paging happen in Go on the few hundred rows. A test counts statements
  for 3 and 300 users (the same number) and seeds 300 users with events.
- The admin view starts #310's storage scan when its report is missing or stale (as the Storage section does), in
  the background, one at a time; it never waits for one.

### Routes (contract 98, `docs/contracts/user-overview/`)

| Route | Access | Answer |
|---|---|---|
| `GET /api/admin/user-overview?offset&limit&sort&order&group&inactiveDays&noTwoStep&q` | `admin`, owner `admin` | `{computedAt, storageComputedAt, total, offset, limit, users: [row]}` |
| `GET /api/admin/user-overview/{id}` | `admin`, owner `admin` | `{computedAt, storageComputedAt, user: row, days: [{day, reviews, active}], activeDays30, sessions, tokens}`; 404 unknown |
| `GET /api/groups/{id}/overview?offset&limit&sort&order&inactiveDays` | `group-admin`, owner `group` | `{computedAt, total, offset, limit, members: [{id, username, role, joinedAt, daysSinceActive, reviews7, reviews30}]}` |

`limit` 1–200 (default 50), `offset` ≥ 0; `sort` one of the listed keys per view, `order` `asc`|`desc`; filters:
`group` (id, admin view), `inactiveDays` (1–3650: no study event for at least that many days, never active
included), `noTwoStep` (`1`), `q` (username or email contains, admin view). A bad value is 400 `bad_request`. No
route takes an access token; none is cached by the service worker. The group route: not a member → 404, a member →
403 (#313's `requireGroupAdmin`).

### Web

- Settings → Admin → **Overview** (new section after Users): a privacy note, filters (search, group, inactive for
  N days, no two-step), sort, a paged list of cards (phone first; a table is too wide at 360 px), CSV export of the
  filtered rows (all pages), and a detail dialog per user (30-day bar chart, sessions, tokens, groups, a link to
  the actions in Admin → Users).
- `/groups/[id]` for group admins: an **Activity** section with the members' numbers (sort, inactive filter).
- The consent texts (joining, accepting an invitation, the group admin's intro) say group admins see activity
  numbers.

## Tasks

1. Plan (this file).
2. `internal/overview`: activity (cached), accounts with security, groups, filter/sort/page, the detail; tests
   first (numbers, the replaced review, future stamps, statement counting, 300 users).
3. Routes and handlers; route rows, permissions fixture, authz probes, routes fixture, 401/isolation/no-content
   tests, API docs.
4. Contract 98 (`README.md`, `overview.json` with the answer shapes and the field list per viewer, decoded by Go and
   the web), version bump, CHANGELOG.
5. Web: API client, `overviewView.ts` (tested, CSV), `UserOverview.svelte` + detail, the group Activity section,
   admin section, i18n en/de/ja + notes, phone-width paths, e2e.
6. Wiki, `docs/releases/NEXT.md`, gates, execution record.

## Rulings

- Ruling: group admins see only activity numbers (`daysSinceActive`, `reviews7`, `reviews30`) with the username,
  role and join date of **active** members, never email, groups elsewhere, security state, storage or account
  state — the owner said "numbers only" and the issue says "only the numbers"; activity is what a class or family
  needs, the rest is the server admin's job — cost if wrong: a later issue adds a field and updates the consent text.
- Ruling: a member whose account is disabled is left out of the group view — the more private option; a disabled
  account is the server admin's matter — cost if wrong: a teacher does not see a disabled pupil.
- Ruling: activity is reported as **whole days since the last study event**, never a time of day or a date — the
  time someone studied is more than a number; "inactive for N days" needs no more — cost if wrong: none.
- Ruling: no streak column — the app's streak is derived on the client from goals, vacation days and freezes
  (#162); a server-side count would disagree with what the learner sees. Reviews 7/30 days and days since active
  answer "who is active"; the detail shows active days of 30 by the heatmap's rules — cost if wrong: a later issue
  computes the streak on the server from the goal rules.
- Ruling: reviews in the list are counted over rolling 7 and 30 × 24 h windows, a review with a `replaces` link not
  counted again — no zone per user is needed for a list of everyone; the detail uses the learner's own days and the
  heatmap's exact rules — cost if wrong: the list and the detail can differ by a review at a day's edge.
- Ruling: no "over quota" filter — quotas are #317 (off by default) and do not exist yet; the list sorts by storage
  instead — cost if wrong: #317 adds the filter.
- Ruling: the overview never shows a token's name or a session's IP; sessions show the device label the user's own
  session list shows — names are user text — cost if wrong: none.
- Ruling: "last sign-in" is the start of the newest live session — no sign-in history is kept (#325); a signed-out
  user's last sign-in is unknown — cost if wrong: shows "–" for someone who signed out.
- Ruling: the actions (disable, sign out everywhere, reset two-step, force a password change, delete, groups) stay
  in Admin → Users; the overview links there — one place per action, no second set of dialogs to keep in step —
  cost if wrong: one more click.
- Ruling: group admins get no per-member detail route — the table is the numbers they need; a detail with a chart
  is more than the consent text promises — cost if wrong: a later issue adds it.
- Ruling: CSV export is built in the browser from the paged answers (all pages of the current filter) — no second
  route and no download ticket; the numbers are already on the screen — cost if wrong: a very large server makes
  several requests.
- Ruling: the activity part is cached for 60 s for everyone; membership and account state are read live — a group
  admin removed a minute ago must not see numbers, and a disabled account shows at once — cost if wrong: activity
  numbers are up to a minute old.

## Local follow-up

- On a phone and in a browser with several test accounts and real study history: the Overview section, the CSV in a
  spreadsheet (German and Japanese interface), the group Activity section as a group admin, the Android shell's
  download of the CSV.

## i18n: not reviewed

No teacher reviews from 2026-12-02 (owner decision); for #376. Checked by hand against `docs/i18n/{de,ja}/GLOSSARY.md`
(Wiederholung/復習, Zwei-Faktor-Anmeldung/2段階認証, Zugriffstoken/アクセストークン, Anmeldesitzung/ログインセッション,
Aktivität/アクティビティ, du form, です/ます, no あなた, no spaces around placeholders in Japanese). The English CSV
column names are the API field names and are not translated.

- New (71): `admin.overview.apply`, `admin.overview.computedAt`, `admin.overview.count`, `admin.overview.detail.account`, `admin.overview.detail.activeDays`, `admin.overview.detail.chart`, `admin.overview.detail.created`, `admin.overview.detail.dayLine`, `admin.overview.detail.groups`, `admin.overview.detail.lastSignIn`, `admin.overview.detail.lastUsed`, `admin.overview.detail.manage`, `admin.overview.detail.neverUsed`, `admin.overview.detail.noSessions`, `admin.overview.detail.noSignIn`, `admin.overview.detail.noTokens`, `admin.overview.detail.sessionLine`, `admin.overview.detail.sessions`, `admin.overview.detail.title`, `admin.overview.detail.tokenLine`, `admin.overview.detail.tokens`, `admin.overview.details`, `admin.overview.detailsFor`, `admin.overview.empty`, `admin.overview.export`, `admin.overview.exportFailed`, `admin.overview.filter.activity`, `admin.overview.filter.allGroups`, `admin.overview.filter.everyone`, `admin.overview.filter.group`, `admin.overview.filter.inactiveFor`, `admin.overview.filter.noTwoStep`, `admin.overview.filters`, `admin.overview.intro`, `admin.overview.loadError`, `admin.overview.more`, `admin.overview.order.asc`, `admin.overview.order.desc`, `admin.overview.order.label`, `admin.overview.privacy`, `admin.overview.reviews`, `admin.overview.search`, `admin.overview.sessions`, `admin.overview.since.days`, `admin.overview.since.never`, `admin.overview.since.today`, `admin.overview.sort.createdAt`, `admin.overview.sort.daysSinceActive`, `admin.overview.sort.joinedAt`, `admin.overview.sort.label`, `admin.overview.sort.lastSeenAt`, `admin.overview.sort.lastSignInAt`, `admin.overview.sort.reviews30`, `admin.overview.sort.reviews7`, `admin.overview.sort.storage`, `admin.overview.sort.username`, `admin.overview.storage`, `admin.overview.storageAt`, `admin.overview.storageNone`, `admin.overview.storageOpen`, `admin.overview.storageUnknown`, `admin.overview.title`, `admin.overview.tokens`, `admin.overview.twoStep.email`, `admin.overview.twoStep.none`, `admin.overview.twoStep.some`, `admin.overview.twoStep.totp`, `groups.activity.intro`, `groups.activity.loadError`, `groups.activity.title`, `settings.admin.overview`.
- Changed (2, the consent texts now say group admins see activity numbers): `admin.groups.intro`, `groups.join.privacy`.

## Execution record

1. `846a5c11` plan.
2. `41d212e0` `internal/overview`: test-first (the package did not compile before `overview.go`/`query.go` existed);
   one test failed once on its own seed (`mfa_totp.created_at`), then all seven passed. The N+1 guard counts
   statements through `dbtest.Counting`: the same number for 3 and 300 users. A one-off timing run (not committed):
   400 users with 1,500 events each (600,000 events) read their activity in 247 ms; the plan uses the covering index
   `idx_study_events_user_type_ts` per user.
3. `859ab1af` routes, handlers, the authz probe (`GET /api/groups/{id}/overview`: group B 404, group C as a plain
   member 403; written before the fixtures were regenerated), `permissions.json`, the routes fixture, API docs.
   `handlers_overview_test.go` was written after the handlers; it caught that `admin` access answers an anonymous
   caller 403, so the two admin routes use `admin-signed-in` (401), like the storage overview.
4. `a9fd8b0c` contract 98: `overview.json` (field lists per viewer, bounds, answers), the Go key comparison against
   live answers, README, CHANGELOG, version.
5. `8f19107e` web: `lib/api/overview.ts`, `overviewView.ts` (written before its test), `UserOverview.svelte`,
   `UserOverviewDetail.svelte`, `GroupActivity.svelte`, Admin → Overview, the consent texts, 71 new and 2 changed
   strings, `user-overview.spec.ts`. The first catalogue run failed on a plural that was not the whole message
   (`admin.overview.detail.dayLine`). `6aa81503`: the full vitest run caught the CSV file name using the UTC day
   (`utcGuard`); it now uses the local day.
6. `f488ac7d` wiki (Users and registration, Settings tour), NEXT.md.

## Gates (`6aa81503`)

- Go (on `f488ac7d`, no Go change since): gofmt and vet clean; `go test -count=1 -p 2 ./...` 84 packages ok, one
  failure, the known no-IPv6 `TestHostnameResolvingToEmbeddedFormIsRefused`.
- Scripts: `node --test scripts/*.test.mjs` 405 tests, 399 pass, 0 fail, 6 skipped; `gen-api-docs --check` and
  `check-sources` clean; no conflict markers.
- Web: `npm run check` 0 errors (2,661 files); `npm run build` ok; full vitest on `f488ac7d`: 954 files, 18,828
  passed, 1 failed (`utcGuard`, fixed in `6aa81503`; the affected files then passed, the full suite was not run
  again); e2e `user-overview.spec.ts`, `groups.spec.ts` and `phone-width.spec.ts` in all three projects: 81 passed.
  The full e2e suite was not run (the shared web lock was busy for over an hour with six parallel builders).

## Merge of `feature/v0.10.0` at `08a2e4a7` (#316, #320) and gates

`451e737b` merge, both sides kept: Admin sections users, overview, groups, announcements, …; the contracts index,
read order, CHANGELOG (#315 and #320), notes and Settings tour; contract 98 kept (orchestrator renumbers);
permissions.json, the routes fixture and API-Routes.md regenerated; this branch's tests use #316's test password.
#316's "password change pending" is `mustChangePassword`, already in the row, the chip and the CSV.

Full gates on `451e737b`, in sequence: Go gofmt and vet clean, 84 packages ok, one failure (the known no-IPv6
`TestHostnameResolvingToEmbeddedFormIsRefused`); scripts 406 tests, 402 pass, 0 fail, 4 skipped; `gen-api-docs
--check`, `check-sources` clean, no conflict markers; `npm run check` 0 errors (2,694 files); build ok; full vitest
964 files, 18,964 passed, 3 skipped, 0 failed; full e2e 240 passed, 1 skipped, 1 failed:
`conventions.spec.ts` "no spec waits a fixed time" matched `test.setTimeout` in `user-overview.spec.ts`. Fixed by
`test.describe.configure({ timeout })`; `conventions.spec.ts` and `user-overview.spec.ts` rerun after the fix.

## Merge of `orch-batch-5` at `bfaef742` (#329, #340, #321, #314)

Both sides kept: the catalogues merged key by key (no key changed on both sides); Admin sections users, overview,
groups, announcements, reports, invites, signups, email, security, backup, storage, health, updates, maintenance;
`export_test.go`, the contracts index and read order, CHANGELOG, NEXT.md, the wiki. The three overview routes are
`mRead` in `maintenance_routes.go`. **Contract 100** (orchestrator). Generated files regenerated (permissions, routes,
maintenance routes, API-Routes.md).

**Note for #341 (merging after this):** #341 adds `account_activity.last_active_at`. The overview's
`daysSinceActive` reads the newest `study_events.ts` (`overview.Activities`, one statement for all users). When #341
lands, decide whether "last active" should be the newer of the two (a person who signs in but does not study) or stay
"last studied" as now; the labels say "studied", so keeping study events is consistent, and the group view must keep
showing whole days only, never a time.
