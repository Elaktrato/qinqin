# Storage overview (`/api/admin/storage*`)

Issue #310 (plan and rulings: `docs/superpowers/plans/2026-12-01-310-storage.md`). Shows an administrator where the
server's disk space goes: the total, each category, the database by table group, each user and each pack, with the
largest items. **Sizes and counts only**: an answer never names a file, a book, a photo, a clip, a date of an item or
any content; user names, pack names and table names are the only names in it.

Owner code: Go `server/internal/storage/` (the scan), `server/internal/api/handlers_admin_storage.go` (the cache, the
routes, the two actions); web `apps/web/src/lib/admin/StorageAdmin.svelte`, `storageView.ts`, `lib/api/adminStorage.ts`.

| File | Rule | Decoded by |
| --- | --- | --- |
| `storage.json` | `categories`, `userCategories`, `groups`, `phases`, `constants` | Go: `server/internal/api/storage_contract_test.go` |
| `storage.json` | `running`, `answer`, `usersPage`, `refresh`, `clearAIAudio`, `pruneBackups` (the live answers have exactly these keys) | Go: `server/internal/api/handlers_admin_storage_test.go` (`TestStorageAnswersMatchTheContract`) |
| `storage.json` | the answers, `categories`, `groups`, `constants` | web: `apps/web/src/lib/admin/storageView.test.ts` |

## What is measured

One **scan** stats every file under the data directory once (it never reads one, never follows a symlink and counts a
file with several hard links once) and reads the database's page usage once (SQLite's `dbstat`). Sizes are apparent
file sizes in bytes.

| Category | Files |
| --- | --- |
| `database` | `qinqin.db`, `qinqin.db-wal`, `qinqin.db-shm` |
| `packs` | `packs/<type>/<id>/` of every pack that is not local, the pack audio store `audio/`, the font store `fonts/` |
| `importedDictionaries` | `packs/<type>/<id>/` of a local pack (#299, `yomitan/README.md`) |
| `dataPackages` | `packages/` |
| `books` | `books/<user>/`: imported books and texts (#69) |
| `journalPhotos` | `journal/<user>/` |
| `avatars` | `avatars/<user>/` |
| `aiAudio` | `ai-speech/<user>/`: the AI voice clips (#301, `audio/README.md`) |
| `backups` | `backups/`: the safety exports a restore writes (`backups/pre-restore/<user>/`) |
| `cache` | `cache/` |
| `temporary` | `tmp/`, staged pack uploads (`packs/.stage-*`), a restore's book folder in flight, a picture being written |
| `other` | anything else |

The database's pages by **group**: `userData` (the tables of `auth.UserTables()` with a `user_id` column, and
`users`), `packContent` (the pack registries, their content tables and the shared lexicon), `searchIndex` (every table
whose name starts with `search_`), `server` (settings, the audit log, the package registry, the schema's
bookkeeping), `free` (pages no table uses), `other` (a table nobody classified; a guard test keeps it empty). The
groups add up to `pageBytes` (page count × page size). `tables` lists the 15 largest tables with their indexes.

**Per user**: the files of the five user categories (`userCategories`) under the user's id, and two database
shares: `database` (the user's rows of the user tables) and `searchIndex`. A share's `rows` are exact; its `bytes`
are an **estimate**: each table's bytes times the user's share of its rows. `totalBytes` adds the five file sizes and
both shares. Files under the id of a user who no longer exists are **orphans**, totals per category (`orphans`).

**Per pack**: every live registry row of `pack.All`, and every folder under `packs/<type>/<id>/` without one
(`installed: false`, `name` and `version` ""). `files` is its folder (all versions), `audio` its distinct clips (their
sizes as imported), `fonts` its distinct font slices, `database` its share of the registry and content tables
(estimated like a user's). Data packages are one category, not split per pack (the lexicon package is built from
every dictionary of a language).

**Largest items**: the 20 largest user items, largest first: a book (its content with its derived files), a journal
photo, a safety export, a user's profile picture, a user's AI voice cache. Each has its `category`, `userId`, the
`username` at answer time ("" when the user is gone) and `bytes`; nothing else.

## Cost: computed on request, cached for 10 minutes

The last report is kept in the server's memory (no table; a restart forgets it). `GET /api/admin/storage` answers it
at once and, when there is none, it is older than `freshSeconds` (600) or an action changed the disk, starts a scan in
the background. One scan runs at a time on the server; it is cancelled at shutdown. While it runs, `scan.running` is
true, with `startedAt` and `progress` (`phase`: `files`, `database`, `done`; the files and bytes seen so far). A failed
scan sets `scan.failed` and keeps the earlier report. `report.stale` is true when a newer scan is due. Clients poll
`GET` while a scan runs.

## Routes

Every route is for administrators: an anonymous caller gets 401 `unauthorized`, a signed-in non-admin 403
`forbidden`, a restricted session its restriction's 403, an access token 403 `token_not_allowed` (access
`admin-signed-in` in the route table). None is cached by the service worker.

| Route | Answer |
| --- | --- |
| `GET /api/admin/storage` | 200 `{scan, report \| null, freshSeconds}`; `report` holds the 20 largest users (`users`, with `userCount`), `largest`, `packs` (largest first), `database`, `categories`, `orphans`, `disk` (the data volume's total and free bytes, or null) |
| `POST /api/admin/storage/refresh` | 202 `{scan}`: starts a scan unless one runs |
| `GET /api/admin/storage/users?offset=&limit=` | 200 `{computedAt, total, users}`: every user of the last report, largest first (`limit` 1–200, default 50; `offset` ≥ 0; else 400 `bad_request`); before any scan `{computedAt: null, total: 0, users: []}`. It never starts a scan. Users deleted since the scan are left out |
| `DELETE /api/admin/storage/users/{id}/ai-audio` | 200 `{clips, bytes}`: the user's AI voice clips go, rows and files (a cache: made again on demand with the user's key); audited `ai_audio_cleared` with `{count, bytes}`; 404 `not_found` for an unknown user |
| `POST /api/admin/storage/backups/prune` | 200 `{files, bytes}`: every safety export goes except each user's newest (the one `POST /api/account/restore/safety-export` offers the user); audited `safety_exports_pruned` with `{count, bytes}` |

Neither action needs re-authentication, and neither removes a user's own content. Both make the report stale.

## Ties

- `qinqin doctor` (#309) reads the disk from `storage.DiskOf(dataDir)` and can run `storage.Scan` for sizes and
  orphans.
- The server dashboard (#338) reads the categories and the database sizes from the same report.
- File management and quotas (#317) build on the categories, the per-user numbers and the orphans.
