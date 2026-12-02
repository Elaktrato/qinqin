# #319 — admin: permissions per group (2026-12-02)

Issue #319 (milestone v0.10.0, folded in from the former v0.11.0 administration work). Branch
`feature/v0100-319-group-perms` from `feature/v0100-313-groups` at `4d5de952`. **Contract 92, migration 081** (the
orchestrator renumbers).

## Inputs read

- The issue and its comment "Owner decisions (2026-11-27)": with several groups a permission is granted if any of
  the user's groups allows it, unless another group explicitly denies it. The v0.11.0 plan's row adds: group admins
  can only narrow. The orchestrator's prompt repeats both and asks for server-decided defaults for users in no
  group, one enforcement helper, a matrix walk, audit and the UI in Settings → Admin → Groups.
- The issue's list of switches: import personal dictionaries; upload books and texts; AI features with their own
  key; publish shared decks (#142); share books and texts; share journal entries (#59); the social features
  (#236); change their own interface language and theme.
- #313's plan and code: `internal/groups` (`ActiveMemberships` in join order, `StandingOf`, `IsGroupAdminOf`),
  `requireGroup`/`requireGroupAdmin`, the owner `group` and access class `group-admin`, the authz matrix probes,
  `groups.Store.Delete` (explicit deletes, nothing cascades), the audit vocabulary (`groupId`, never names).
- The routes the switches touch today: `POST /api/library/upload`, `POST /api/library/import`; every AI call goes
  through `runAI`, `SpeakerFor` (speech) or `validateAIKey` (key put/test); `PUT /api/me/interface-language` and
  the workspace setting `interfaceLanguage` (`PUT /api/workspaces/{id}`); the theme is the user-global keyed row
  `appearance` (`PUT|DELETE /api/rows/appearance` and `POST /api/sync/push`, whose `dataRefused` already refuses
  single rows).

## Design

### The keys (contract 92, `docs/contracts/group-permissions/keys.json`)

Shipped now, each enforced on every route that does the thing:

| key | what it gates | routes |
|---|---|---|
| `uploadTexts` | upload books and import own texts (file, paste, URL) | `POST /api/library/upload`, `POST /api/library/import` |
| `aiOwnKey` | AI features with the user's own key | the key and selection routes, speech, examples, sentence translation, journal review, suggestions, conversations, follow-ups, AI prompts and the translation review; and inside `runAI` and `SpeakerFor` (every AI call, the photo transcription's AI engine included) |
| `changeLanguage` | change the own interface language | `PUT /api/me/interface-language`; a workspace's `interfaceLanguage` changed through `PUT /api/workspaces/{id}` |
| `changeTheme` | change the own theme | the theme choice of the `appearance` row: `PUT /api/rows/appearance` that changes it, `DELETE`, and such a row in `POST /api/sync/push` (refused alone, counted in `dataRefused`) |

Reserved (named now, added with their feature and a contract bump; the server refuses them until then):
`importDictionaries` (#318 personal dictionaries), `publishDecks` (#142), `shareTexts` (the shared reading
library), `shareJournal` (#59), `social` (#236). #329 (safety) and #187 (classes) add theirs the same way.

### The rule (`resolve.json`, replayed by Go and the web)

- Per group and key the server admin sets `inherit` (no row), `allow` or `deny`; a group admin may additionally
  **narrow**: a flag that turns the group's value into `deny`. A group's value is `deny` if narrowed, else the
  server admin's value.
- A user's active groups (pending ones never count): any `deny` → **not granted**; else any `allow` → granted;
  else the **server default** of the key. A user in no group gets the server default.
- Server defaults are server settings, all `allowed` out of the box (today's behaviour).
- **Server administrators are always granted** (reason `serverAdmin`).
- The answer carries a reason: `default`, `group` (a group allows), `denied` (a group denies), `serverAdmin`.

### Enforcement

- One helper: `s.permitted(ctx, user, key)` reads the user's active memberships, the group values and the defaults
  in one query and applies `permissions.Resolve`; `s.requirePermission(w, r, user, key)` writes the error.
- **Whole routes** are declared in one table (`gatedRoutes`, pattern → key) and wrapped in `handler()` (inside the
  token gate): signed in and not granted → **403 `permission_denied`** with `permission: <key>`, before the body is
  read. Anonymous and restricted callers pass through to the handler's own 401/403.
- **Parts of a route** call the helper in the handler: the workspace setting, the `appearance` row, and `runAI` /
  `SpeakerFor` (defence in depth: an AI route missing from the table still cannot call the provider).
- The keys contract lists every gated route; a Go test checks it equals `gatedRoutes`.

### Routes

- `GET /api/account/permissions` (user, self): `{permissions: {key: {allowed, reason}}}` for the web to hide.
- `GET|PUT /api/admin/permissions` (admin): the keys and the server defaults.
- `GET|PUT /api/admin/groups/{id}/permissions` (admin): a group's values and narrowing; the admin sets
  `inherit|allow|deny` and may lift a narrowing (`narrowed: false`).
- `GET|PUT /api/groups/{id}/permissions` (group-admin, owner `group`): what the server admin gives the group and
  the narrowing; the group admin sets `narrowed` only.
- No token on any of them; no service-worker caching.

### Audit

`permission_default_changed` (`field` = key, `enabled`), `group_permission_changed` (`groupId`, `field`, `to` =
`inherit|allow|deny`), `group_permission_narrowed` (`groupId`, `field`, `enabled`). The keys are constants; no user
text.

### Stored data (migration 081)

- `permission_defaults (perm_key PRIMARY KEY, allowed, updated_at)`: rows only for changed defaults; storage group
  server.
- `group_permissions (group_id, perm_key, value NULL|'allow'|'deny', narrowed, updated_at)`, PK `(group_id,
  perm_key)`; a row with `inherit` and no narrowing is deleted. Storage group server (it belongs to the group, not
  to a person).
- Delete rules: a group deleted → its rows in the same transaction (`groups.Store.Delete`). No user column, so
  account deletion, the deletion preview and the personal backup are untouched. Server backup: a copy of the
  database (tested). Unknown keys read from the database are ignored (a downgrade keeps working).

### Web

- `lib/permissions/`: the API client, `resolve.ts` (tested against `resolve.json`), a store loaded with the session
  (record 0009) and `can(key)`.
- Hidden when not granted: the library's upload and import, AI key settings and AI buttons, the interface
  language choices, the theme settings; each with a short note "your group's settings turn this off".
- Settings → Admin → **Permissions** defaults (in the Groups tab), and a **Permissions** section in the admin's group
  view (inherit/allow/deny per key, the group admin's narrowing shown and liftable).
- `/groups/[id]`: a group admin's **Permissions** section to narrow (on/off per key the group is given).
- en/de/ja with notes; two teacher reviews per language.

## Tasks

1. Plan (this file).
2. `internal/permissions`: keys, `Resolve`, the store (defaults, group values, narrowing, audit), migration 081,
   storage groups, group delete; tests first.
3. API: the helper, `gatedRoutes` and the wrapper, `runAI`/`SpeakerFor`, the partial gates, the six routes, error
   code, route rows, probes, fixtures; the matrix walk and per-key tests.
4. Contract 92 (README, `keys.json`, `resolve.json`, `api.json`), CHANGELOG, version bump, errors catalogue, API
   docs.
5. Web: client, store, hiding, admin and group admin views, tests, phone-width, e2e.
6. i18n en/de/ja + notes, two teacher reviews per language, REVIEW.md.
7. Wiki, NEXT.md, merge `feature/v0.10.0`, gates, execution record.

## Rulings

- Ruling: only keys whose feature exists ship; the issue's other switches are reserved names their issues add —
  a switch that gates nothing would tell the admin a lie — cost if wrong: #318, #142, #59, #236 each add one row and
  a contract bump.
- Ruling: three values per group (`inherit`, `allow`, `deny`), and `deny` is the hard deny that beats another
  group's `allow`; `inherit` grants nothing by itself — the issue's "unless a group marks it as a hard deny" — cost
  if wrong: none.
- Ruling: a group admin's narrowing is a hard deny too — a teacher's "no AI in this class" must hold even when the
  pupil is also in a family group that allows it; the member accepted the group (pending first) — cost if wrong: a
  pupil in two groups loses a permission another group gave; the server admin can lift the narrowing.
- Ruling: server defaults are all `allowed` — an upgrade must not take features away from existing users; admins
  narrow from there — cost if wrong: none (the admin turns a default off).
- Ruling: server administrators are always granted — a group (or its group admin) must not restrict the person who
  can change every setting — cost if wrong: an admin in a children's group sees the AI buttons.
- Ruling: denied whole routes answer 403 `permission_denied` with `permission`, before the body is read; anonymous
  callers still get 401 — the caller is known and the reason is theirs, not a secret — cost if wrong: none.
- Ruling: `runAI` and `SpeakerFor` check `aiOwnKey` as well as the route table — an AI route added later and
  forgotten in the table still cannot reach the provider — cost if wrong: one extra query per AI call.
- Ruling: deleting a stored AI key stays allowed when `aiOwnKey` is off; `GET /api/ai/status` too — removing one's
  own secret is always the private choice — cost if wrong: none.
- Ruling: denying `changeLanguage` or `changeTheme` keeps the user's current choice; fixing it to a group's value is
  #314 (defaults) — no value exists yet to fix it to — cost if wrong: the class sees whatever each pupil chose before.
- Ruling: `changeTheme` gates only the theme choice of the `appearance` row (mode, each slot's theme and accent,
  compared after the contract's parse rules), not the whole row — the same row holds the reading and accessibility
  settings (#234: contrast, a dyslexia-friendly font, sizes); a class fixing the theme must never block them — cost
  if wrong: none; a second key could gate the adjustments later.
- Ruling: without `aiOwnKey` the AI status answers `available: false`, `reason: "permission_denied"` — every page
  that reads the status already hides its AI controls on `available: false`, so one server change hides them all —
  cost if wrong: an older client shows no banner text for the new reason (it still hides the controls).
- Ruling: library imports from the curated sources (`/api/library/sources/{source}/import`) and the graded library
  are not `uploadTexts` — the switch is about the user's own files and pasted or fetched text, the catalogue is
  vetted — cost if wrong: a later key for catalogue imports.
- Ruling: permission changes do not re-authenticate the admin; they are audited — they open or close learning
  features, not a sign-in protection — cost if wrong: a stolen admin session could also turn features on (it can do
  far worse already).
- Ruling: both new tables are storage group server and carry no user column — they belong to the group and the
  server; who changed what is in the audit log — cost if wrong: none.

## Local follow-up

- On a phone and in a browser with several test accounts: a server admin denies AI for a group, a group admin
  narrows uploads, a member in two groups sees the combined result; the hidden controls; the Android shell.

## Execution record

(filled in while building)
