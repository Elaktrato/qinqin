# Permissions per group (#319, contract 92)

What members of a group may do: a server administrator decides per group (a children's group, a class), a group
admin can only narrow it, and the server enforces every permission. The web hides what is not granted; the server
is the authority. Builds on user groups (`groups/`, #313). Server: `server/internal/permissions` (keys, rule,
storage), `server/internal/api/permissions.go` (the enforcement helper and the routes); migration 081.

Files: `keys.json` (the keys, their defaults and every route each gates), `resolve.json` (the rule, replayed by Go
and the web), `api.json` (the answers).

## The keys

| key | what it gates |
|---|---|
| `uploadTexts` | uploading books and importing one's own texts (file, paste, subtitles, URL): `POST /api/library/upload`, `POST /api/library/import`. Imports from the curated sources and the graded library are not gated. |
| `aiOwnKey` | the AI features with one's own key: saving, testing and choosing a key (whole routes), and every call to the AI provider with one's own key from any route (AI voices, example sentences, sentence translation, journal review, suggestions, conversations, follow-up questions, AI prompts, the translation review, photo reading with the AI engine, comprehension questions). Denied, those calls go with the server's key when `aiServerKey` allows it (#342), else answer 403. Deleting a stored key and reading the AI status stay allowed; the status (and the journal capabilities) then say `available: false`, `reason: "permission_denied"` unless the server's key stands in, so every page that reads it hides its AI controls. |
| `aiServerKey` | AI with the key the administrator stored for the server (#342, `ai-server/README.md`), for a person with no key of their own selected (or whose `aiOwnKey` is denied), within their monthly budget. **Off by default** (the only such key): the administrator pays, so they allow it per group or turn its default on. |
| `changeLanguage` | changing one's interface language: `PUT /api/me/interface-language`, and a workspace's `interfaceLanguage` changed through `PUT /api/workspaces/{id}` (other settings still save). |
| `changeTheme` | changing one's theme: the **theme choice** of the user-global keyed row `appearance` (`themes/README.md`: `mode` and each slot's `theme` and `accent`, compared after the appearance parse rules). `PUT /api/rows/appearance` that changes it answers 403; `DELETE` is refused; in `POST /api/sync/push` such a row (or a deletion) is refused alone and counted in `dataRefused`, the rest of the push applies. Making or importing your own themes (#311: `PUT /api/themes/own/{id}`, `POST /api/themes/own/import`) is gated too; listing, exporting and deleting them stay free. The reading and accessibility settings in the same row (sizes, spacing, fonts, contrast, the reading ruler) stay free. |
| `importDictionaries` | importing personal dictionaries (#318, `yomitan/README.md` "Scopes"): `POST /api/account/dictionaries`. Listing and deleting one's own stay free; group dictionaries are a group admin's (not gated). |
| `social` | friends (#236, `friends/README.md`): every friends route; group challenges (#334, `challenges/README.md`): every challenge route but the group admins' switch. Its server default is the administrator's switch for the whole feature. A person whose `social` is denied is also out of reach for others: left out of their lists, 404 to their requests, nudges and goals. |
| `shareJournal` | journal sharing (#59, `journal-sharing/README.md`): every journal sharing route (sharing an entry, reading, commenting and correcting shared ones). A person whose `shareJournal` is denied is out of reach there: left out of lists, comments and notices, and 404 to every route about them. |
| `shareTexts` | the shared reading library (#322, `library-sharing/README.md`): sharing one's books with groups, the shared list, opening and group highlights. A person whose `shareTexts` is denied is out of reach there: their shared books are not listed, their highlights are left out, and books others shared do not open for them (also through the reader's own routes). |
| `shareNotes` | shared mnemonics and notes on entries (#332, `shared-notes/README.md`): publishing, editing, withdrawing, reading and voting. A person whose `shareNotes` is denied is out of reach there: their notes are left out of other people's lists. |
| `directContact` | #329's contact rule (`safety/README.md`): denied, a member reaches and is reached by only the group admins of their active groups, the members of groups they lead and server admins; every social route answers 404 across it. |
| `shareActivity` | the group activity feed (#335, `activity-feed/README.md`): sharing one's milestones with groups, reading a group's feed and reacting. A person whose `shareActivity` is denied is out of reach there: their items are left out of every feed. |
| `publishDecks` | publishing and updating shared decks (#142, `shared-decks/README.md`): `POST /api/shared-decks`. Browsing, importing, downloading and unpublishing one's own stay free. |

Denying `changeLanguage` or `changeTheme` keeps the person's current choice; fixing it to a group's value is #314
(defaults).

**Reserved** (refused until their issue adds them with a contract bump): none since `publishDecks` (#142) shipped. #187 (classes) adds its keys the same way.

### Adding a key (for later issues)

1. Add it to `keys.json` (with `default`, `routes`, `parts`) and remove it from `reserved` if it was there.
2. Add the constant to `permissions.Keys` (Go) and the same order to the web's key list (`lib/permissions/keys.ts`).
3. Whole routes: one line in `gatedRoutes` (`api/permissions.go`); the walk then covers them. Parts of routes: call
   `requirePermission` in the handler and add a test.
4. The labels in the catalogues (`permissions.key.<key>.*`), hide the feature with `can(key)` in the web, a
   CHANGELOG entry and a ContractVersion bump.

## The rule (`resolve.json`)

- Per group and key the server administrator sets **inherit** (the default), **allow** or **deny**. A group admin
  may **narrow** a key of their group: the group's value becomes deny. A group admin never widens: their route
  takes nothing but `narrowed`.
- A user's **active** groups combine (pending invitations never count): **any group that denies wins** (the
  server administrator's deny or a group admin's narrowing); otherwise **any group that allows grants**; otherwise
  the **server default** decides. A user in no group gets the server default.
- Server defaults are server settings, all allowed out of the box (the behaviour before #319), except `aiServerKey`
  (#342), which is off until an administrator allows it.
- **Server administrators are always granted.**
- Each decision has a reason: `default`, `group` (a group allows), `denied` (a group denies), `serverAdmin`.

## Enforcement

- One helper decides (`permitted`, `requirePermission`). Wholly gated routes are listed in `keys.json` and wrapped
  on the server: a signed-in caller (or an access token, which acts with its owner's permissions) who is not
  granted gets **403 `permission_denied`** with `permission: <key>`, before the body is read. An anonymous caller
  still gets 401, a restricted session its restriction.
- The walk (`api/permissions_walk_test.go`) calls every gated route as a user whose group denies every key, and
  checks the same routes for a user in no group and for a server administrator.

## Routes

| route | who | what |
|---|---|---|
| `GET /api/account/permissions` | signed in | the caller's decision per key (`{permissions: {key: {allowed, reason}}}`) |
| `GET|PUT /api/admin/permissions` | server admin | the keys and the server defaults; `PUT {defaults: {key: bool}}` changes the listed ones |
| `GET|PUT /api/admin/groups/{id}/permissions` | server admin | a group's values; `PUT {values: {key: inherit|allow|deny}, narrowed: {key: false}}` (a server admin lifts a narrowing; `true` is 422: deny restricts) |
| `GET|PUT /api/groups/{id}/permissions` | the group's group admins | the same view; `PUT {narrowed: {key: bool}}` only. Not in the group: 404; a plain member: 403 |

A group's view per key: `value`, `narrowed`, `default`, `given` (what the server administrator gives: allow, deny,
or the default for inherit) and `effective` (after the narrowing). Bodies are strict (an unknown member is 400); an
unknown or reserved key is 422 `invalid_request`. No route takes an access token; none is cached by the service
worker.

## Audit

`permission_default_changed` (`field`: the key, `enabled`), `group_permission_changed` (`groupId`, `field`, `to`:
inherit | allow | deny), `group_permission_narrowed` (`groupId`, `field`, `enabled`). One row per key that changed;
the actor is the server administrator or the group admin.

## Stored data

- `permission_defaults` (a row per changed default) and `group_permissions` (a row per group and key that is not
  inherit-and-not-narrowed): both storage group **server**; neither names a user (the audit log keeps who changed
  what), so account deletion, the deletion preview and the personal backup are unchanged.
- Deleting a group deletes its rows in the same transaction. The server backup holds both tables (tested). Rows of
  a key this version does not know are ignored.
