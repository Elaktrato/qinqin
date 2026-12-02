# Defaults for new users and groups (#314, contract 99)

What a new account, or a new group member, starts with: the theme and appearance, the interface language, the
feature switches, starting workspaces with their study settings, study setup, daily goal and decks. A server
administrator sets the **server profile**; a server administrator or a group admin sets **their group's profile**.
**A default never overwrites a choice the user made.** Builds on user groups (`groups/`, #313: the join order) and
lives beside the permissions per group (`group-permissions/`, #319). Server: `server/internal/defaults`
(profile, precedence, plan, store, apply), `server/internal/api/handlers_defaults.go`; migration 087. Web:
`apps/web/src/lib/groups/defaults/`.

Files: `profile.json` (the profile and its checks; Go and web), `precedence.json` (the effective default; Go and
web), `apply.json` (what applying writes; Go).

## The profile (`profile.json`)

```json
{ "version": 1, "interfaceLanguage": "de",
  "appearance": { "version": 1, "mode": "dark" },
  "features": { "journal": false },
  "workspaces": [ { "language": "zh", "name": "Class",
      "settings": { "romanisation": { "pinyin": "never" } },
      "studySetup": { "version": 1, "decks": "all", "newLimit": 10 },
      "goal": { "metric": "flashcards:new", "target": 10 },
      "decks": [ { "type": "level", "packId": "hsk-words", "level": "HSK 1" }, { "type": "starter" } ] } ] }
```

Every member but `version` (1) is optional; an absent member is "no default here". Unknown members are refused.

| member | what it is | checks |
|---|---|---|
| `interfaceLanguage` | the account's interface language (`i18n/`) | a language tag, not empty |
| `appearance` | a whole `appearance` row (`themes/README.md`) | an object with an integer `version` ≥ 1, ≤ 8 KiB; no personal theme (`own-…`, #311: it is private to its owner) |
| `features` | feature id → on/off (`features/`) | known ids, booleans |
| `workspaces` | ≤ 20 workspaces, unique by language and (trimmed) name | a language code; a workspace name (`workspaces` name rule) |
| `….settings` | workspace settings keys (`settings/README.md`) | only `audioAutoplay`, `audioDeviceVoice`, `conjugation`, `dictation`, `gradeHaptics`, `hints`, `romanisation`, `starter`, `tones`, `visualAids`; not null; ≤ 8 KiB each |
| `….studySetup` | a whole `study-setup` row (`study/`) | an object with an integer `version` ≥ 1, ≤ 8 KiB |
| `….goal` | the daily goal `{metric, target}` (`goals/`) | `flashcards:new`, `flashcards:studyTime` or `activity:<type>`; target 1–9999 |
| `….decks` | ≤ 50 decks: `{type: "level", packId, level}` or `{type: "starter"}` (the language's Starter set) | no duplicates; `shared` is reserved for #142 |

The whole profile is at most 64 KiB. Errors are answered as `422 invalid_request` with `problem` = the code of
`profile.json` (`profile`, `version`, `unknownMember`, `interfaceLanguage`, `appearance`, `ownTheme`, `features`,
`workspaces`, `workspaceDuplicate`, `settingsKey`, `settingsValue`, `studySetup`, `goal`, `decks`, `tooLarge`).

## Precedence (`precedence.json`)

**The user's own choice, then the groups in the order joined (`join_seq`), then the server profile, then the app
defaults.** The effective default merges the profiles in that order: per member the first profile that has it wins
(`interfaceLanguage`, the whole `appearance`, each feature; per workspace, matched by language and name, each
settings key, the whole `studySetup`, the `goal`); decks are a union in order.

## What a default may write (`apply.json`)

The server keeps a ledger of every value a default wrote (`default_marks`). A value is **open** when it has no
value and no mark, or when it still equals its mark (canonical JSON). Only open values are written; everything
else is the user's own choice:

- the interface language `""` (follow the device) without a mark; a language the user picked, or `""` after a
  default's value, is a choice;
- the `appearance`, `study-setup` and `goals:workspace` rows: never written; **a tombstone is a choice** (reset);
- a feature switch row; a workspace settings key (the unit is the whole key, e.g. all of `romanisation`);
- workspaces are only created (language and name missing), never renamed or removed; a language the server does not
  offer is skipped;
- a deck is **granted** once: the client copies it with the ordinary add-to-deck plan (`decks/add-to-deck.json`,
  the level deck's or the Starter set's deterministic id) and says it is done; deleting the deck later is the user's
  choice and it is not granted again.

A goal is written as `{version: 1, showStreak: true, history: [{from: <the day before>, metric, target}]}`.

### When

- **An account is created** (registration, also with a group invite; an administrator creating it; `qinqin
  adduser`): the whole effective default (its groups, then the server).
- **Someone becomes an active member** (joining with a code, accepting a request, a server admin adding them): what
  the joined group's profile names, at its effective value (a group joined earlier still wins).
- **Apply to existing members** (explicit, per field, with a preview): the server profile to every active account
  (server admin) or a group's profile to its active members (server admin, or the group's group admin).
- Never at read time; leaving a group changes nothing.

### Sync

Keyed rows a default writes carry `updated_at` = now (a pull ships them, a round later within the same second) and
the edit time `modified_at` = **1970-01-01T00:00:00Z**: in `POST /api/sync/push`'s last write wins any edit a device
made beats it, even an offline edit from before the default was written. The interface language, the feature
switches and the workspace settings are written only through online routes; the server writes a default in one
transaction that re-reads the values, so a change in between wins.

### Permissions (#319)

A denied `changeTheme` or `changeLanguage` does not make a default a lock: a default fills an open value as for
anyone (the server's own write is not gated), and a value the user chose stays theirs.

## Fields (apply)

`interfaceLanguage`, `appearance`, `features`, `workspaces` (create missing ones), `settings`, `studySetup`,
`goal`, `decks`.

## Routes

No access token on any of them; the service worker caches none.

| Route | Who | Body → answer |
|---|---|---|
| `GET /api/admin/defaults` | server admin | → `{profile, fields, settingsKeys}` |
| `PUT /api/admin/defaults` | server admin | `{profile}` → as GET; 422 `invalid_request` + `problem` |
| `POST /api/admin/defaults/apply` | server admin | `{fields: [field…] (≥ 1), preview: bool}` → `{users, applied}` |
| `GET\|PUT /api/admin/groups/{id}/defaults` | server admin | as the server's; 404 `not_found` for no group |
| `POST /api/admin/groups/{id}/defaults/apply` | server admin | as the server's, the group's active members |
| `GET\|PUT /api/groups/{id}/defaults` | the group's group admins | as the admin's; a member 403, anyone else 404 |
| `POST /api/groups/{id}/defaults/apply` | the group's group admins | as the admin's |
| `GET /api/account/default-decks` | the caller | → `{decks: [{workspaceId, key, deck}]}` (pending grants, oldest first) |
| `POST /api/account/default-decks/done` | the caller | `{workspaceId, key}` → 204; 404 `not_found` when the caller has no such pending grant |

`users` is the number of members the apply changes (or would change). An empty profile deletes the stored one.

## Audit

`defaults_changed` (`groupId`, or none for the server profile) and `defaults_applied` (one row per field: `field`,
`count` = members changed, `groupId` or none). No profile content.

## Stored data (migration 087)

- `server_default_profile` (one row) and `group_default_profiles` (per group): storage group server; a group's row
  is deleted with the group. Server backups copy the database.
- `default_marks` (`user_id`, `workspace_id`, `target`, `value`, `pending`): user data; deleted with the account and
  with its workspace; never exported; dropped on a personal restore (afterwards every restored value counts as the
  user's own).
