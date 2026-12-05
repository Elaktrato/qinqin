# Health checks (`qinqin doctor`)

What is wrong with your server, and how to fix it. Useful before and after an update, and whenever something behaves
oddly. The same checks run in two places:

- **Server admin → Health check** runs the *quick* checks: a summary, then per area what needs attention with its fix
  (a command to run on the server, a link to the right Admin section, or a **Repair** button), and the passed checks
  folded away.
- **`qinqin doctor`** on the server runs the *full* checks: SQLite's complete `integrity_check`, every audio clip,
  font slice and download package hashed, and the bundled files against their pinned checksums.

```sh
docker compose exec qinqin qinqin doctor            # text; exit code 1 when a check found a problem
docker compose exec qinqin qinqin doctor --json     # for scripts and monitoring
docker compose exec qinqin qinqin doctor --fix      # apply the safe repairs, then check again
```

## What is checked

| Area | Checks |
|---|---|
| Database | integrity (`integrity_check`, the web `quick_check`), rows pointing to missing rows, the database's migrations against this version, the size of the write-ahead log |
| Packs | each pack folder's manifest and whether the stored licence terms still match it, the licence files of every installed pack, the audio and font files of the packs, pack data of packs that are no longer installed |
| Download packages | built, current format and up to date with their packs; each file passes the four verification steps a client follows (the web: its size) |
| Search | journal entries and own sentences missing from the search index, the index's own consistency |
| Settings | `QINQIN_SECRET` set and able to decrypt every stored secret (by fingerprint: nothing is decrypted), the saved email settings, the web push key, the public URL, and from the web the reverse proxy's forwarded headers |
| Storage | free space on the data volume (warning below 10 % or 2 GiB, problem below 2 % or 500 MiB), folders of deleted accounts, the age of the last server backup made in Settings |
| Bundled packs | packs this version ships that are not installed or are at another version (the case of the missing Japanese sentences after v0.8.0, #288), an unfinished first-start seed, the pinned checksums of the bundled files (`UPSTREAM.sha256`, command line only) |

Each finding is **ok**, a **warning** or a **problem**, with one line and its fix.

## Repairs

`--fix` (and the Repair buttons) apply only safe repairs, and never delete anything you or your learners made:

- **Checkpoint**: writes the write-ahead log back into the database.
- **Rebuild download packages**: removes damaged package files (they are built from the database and never backed up)
  and builds every stale package again.
- **Rebuild the search index**: indexes the learners' texts again.

Each repair is logged and shows in the audit log (Settings → Server admin → Log). Folders of deleted accounts are removed
only with the explicit `qinqin doctor --remove-orphans` (the server also removes them at every start).

## Notes

- `qinqin doctor` never migrates the database and works on a stopped server. It may also run while the server runs: the
  checks read a snapshot, and the repairs take the same locks as the server.
- A repair is refused when the database's migrations are not this binary's (start the server once, or run the
  version that wrote it).
- The backup check sees only server backups made in Settings; `qinqin backup` from cron is not recorded.
- The page needs a request to check the reverse proxy; the command line reports that check as "web only".

Contract: [docs/contracts/health](https://github.com/Elaktrato/qinqin/tree/develop/docs/contracts/health).
