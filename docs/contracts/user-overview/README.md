# User overview (`/api/admin/user-overview*`, `/api/groups/{id}/overview`)

Issue #315 (plan and rulings: `docs/superpowers/plans/2026-12-02-315-user-overview.md`). Helps a server admin, or a
group admin for their group (#313), see who is active and who needs help. **Numbers only:** an answer never holds a
deck, card, note, journal entry, book, search, study payload, a token's name or any text a user wrote. User names,
email addresses (server admin only) and group names are the only names in it.

Owner code: Go `server/internal/overview/` (the reads, filters, sorting), `server/internal/api/handlers_overview.go`
(the cache, the routes); web `apps/web/src/lib/admin/UserOverview.svelte`, `UserOverviewDetail.svelte`,
`overviewView.ts`, `lib/groups/GroupActivity.svelte`, `lib/api/overview.ts`.

| File | Rule | Decoded by |
| --- | --- | --- |
| `overview.json` | `fields` (what each viewer gets per row), `query` (bounds, sort keys, admin-only filters), `freshSeconds`, `detailDays` | Go: `server/internal/api/contract_user_overview_test.go` (`TestUserOverviewFixtureFieldsAndBounds`) |
| `overview.json` | `adminPage`, `adminDetail`, `groupPage` (the live answers have exactly these keys) | Go: `TestUserOverviewAnswersMatchTheContract`; web: `apps/web/src/lib/admin/overviewView.test.ts` |

## What each viewer sees

| Part | Fields | Server admin | Group admin |
| --- | --- | --- | --- |
| who | `id`, `username` | yes | yes (active members of the group, accounts not disabled) |
| account | `email` (null under the email policy `off`), `admin`, `disabled`, `mustChangePassword`, `createdAt`, `groups` (active memberships, `{id, name}`) | yes | no |
| group | `role` (`member`, `groupAdmin`), `joinedAt` | no | yes |
| activity | `activity.daysSinceActive`, `activity.reviews7`, `activity.reviews30` | yes | yes |
| storage | `storageBytes` | yes | no |
| security | `security.*` | yes | no |

A member agreed to this when joining: the join and invitation texts say group admins see activity numbers. Pending
memberships never show.

## The numbers

- **`daysSinceActive`**: whole days (24 h) since the user's newest study event of any type, null when there is none.
  Never a time of day or a date. Events stamped after the answer's time (a wrong device clock) are ignored.
- **`reviews7`, `reviews30`**: reviews in the last 7 × 24 h and 30 × 24 h. A review that replaces an earlier one (a
  changed grade, `events/review-replace.json`) is not counted again.
- **`storageBytes`**: the user's `totalBytes` in the last storage report (`storage/README.md`), null before one or
  for a user created since; `storageComputedAt` says when it was measured. A request starts a scan when the report
  is missing or stale (as `GET /api/admin/storage` does), in the background.
- **`security`**: `totp` (a confirmed authenticator), `emailCode` (emailed codes), `passkeys` (count), `twoStep`
  (any of them); `sessions` (live: used within 90 days and younger than 365 days), `lastSignInAt` (the newest live
  session's start; no sign-in history is kept, so null after signing out everywhere), `lastSeenAt` (the newest use
  of any session); `tokens` (unexpired access tokens) and `tokenNextExpiry` (the soonest expiry among them).
- **Detail** (`GET /api/admin/user-overview/{id}`): the row, `days` (the last 30 learner days in the user's own
  study-day zone history, oldest first: `reviews` and `active`, by the heatmap's activity rules, `stats/`),
  `activeDays30`, `sessions` (live: `device` label, `createdAt`, `lastUsedAt`) and `tokens` (unexpired: `scope`,
  `createdAt`, `expiresAt`, `lastUsedAt`; never the name or hint).

There is no streak: the learner's streak is derived on the client from goals, vacation days and freezes.

## Cost: computed on request

The activity part (the only part that reads `study_events`) is computed for every user in two aggregate statements
and kept in memory for `freshSeconds` (60); `computedAt` says when. The account, security and membership parts are
read on every request (an action like disabling shows at once, a group admin removed a minute ago sees nothing). No
statement runs per user; filtering, sorting and paging happen on the server in memory.

## Routes

| Route | Access | Answer |
| --- | --- | --- |
| `GET /api/admin/user-overview` | server admin (`admin-signed-in`: anonymous 401, others 403) | 200 `{computedAt, storageComputedAt, total, offset, limit, users}` |
| `GET /api/admin/user-overview/{id}` | server admin (`admin-signed-in`) | 200 `{computedAt, storageComputedAt, user, days, activeDays30, sessions, tokens}`; 404 `not_found` |
| `GET /api/groups/{id}/overview` | group admin of the group (`group-admin`: not in the group 404, a member 403) | 200 `{computedAt, total, offset, limit, members}` |

Query: `offset` (≥ 0), `limit` (1–200, default 50), `sort` (`adminSorts` or `groupSorts`), `order` (`asc`, the
default, or `desc`; ties by username, then id, ascending), `inactiveDays` (1–3650: no study event for at least that
many days, never active included). The server admin's view also takes `group` (a group id: its active members),
`noTwoStep` (`1`: no second factor) and `q` (username or email contains, case-insensitive, at most 200
characters); the group view refuses them. A bad value is 400 `bad_request`. Sorting by `daysSinceActive` counts
"never" as the longest; by `storage`, "not measured" as the smallest. No route takes an access token; none is
cached by the service worker. The web builds the CSV export from these answers (every page of the current filter).
