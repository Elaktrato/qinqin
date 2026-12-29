# Health checks (`qinqin doctor`)

What is wrong with your server, and how to fix it. Useful before and after an update, and whenever something behaves
oddly. The same checks run in two places:

- **Server admin → Health check** runs the *quick* checks: a summary, then per area what needs attention with its fix
  (a command to run on the server, a link to the right Admin section, or a repair button), and the passed checks
  folded away. **Check again** runs them once more. Most checks answer at once; the three that read the whole
  database (its integrity, rows pointing to missing rows, leftover pack data) take seconds on a large server (about
  12 s with every language installed), so the server runs them about once a day in the background and the page shows
  that run's findings with their age ("The slower database checks ran 3 hours ago"). **Check again** runs them now,
  as does a visit after a repair or a pack change; the page then says they are still running and fills them in when
  they are done. The admin home and dashboard show the
  counts of a run of the last five minutes, else start one and show its counts when it ends.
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
| Settings | `QINQIN_SECRET` set and able to decrypt every stored secret (by fingerprint: nothing is decrypted), the saved email settings, the web push key, the public URL (`QINQIN_PUBLIC_URL`, else the public URL of the email settings), from the web the reverse proxy's forwarded headers, and the key exchange your proxy offers at the public https address (post-quantum or classical, below) |
| Storage | free space on the data volume (warning below 10 % or 2 GiB, problem below 2 % or 500 MiB), folders of deleted accounts and files of books or journal photos that belong to no entry any more ([Storage](Admin-storage#orphaned-files)), the age of the last server backup made in Settings |
| Bundled packs | packs this version ships for the server's languages (picked in Setup or by `QINQIN_SEED_LANGUAGES`) that are not installed, installed bundled packs at another version (the case of the missing Japanese sentences after v0.8.0, #288), a server still waiting for its first administrator to pick the languages, an unfinished first-start seed, the pinned checksums of the bundled files (`UPSTREAM.sha256`, command line only) |

Each finding is **ok**, a **warning** or a **problem**, with one line and its fix.

## Repairs

`--fix` (and the page's repair buttons) apply only safe repairs, and never delete anything you or your learners made:

- **Run a checkpoint**: writes the write-ahead log back into the database.
- **Rebuild download packages**: removes damaged package files (they are built from the database and never backed up)
  and builds every stale package again.
- **Rebuild the search index**: indexes the learners' texts again.

Each repair is logged and shows in the audit log (Settings → Server admin → Activity log). Folders of deleted accounts are removed
only with the explicit `qinqin doctor --remove-orphans` (the server also removes them at every start).

## Notes

- A fresh server with `QINQIN_SECRET`, `QINQIN_PUBLIC_URL` and a first server backup made in Settings shows no
  warning on the page (#578). The public URL check uses `QINQIN_PUBLIC_URL` when it is set, the public URL of the email
  settings otherwise, like the links in mails and push reminders.
- After an upgrade, a bundled pack that is new in this version (for example `wiktionary-pitch`, new in v0.13.0) shows
  as not installed until `qinqin seed` runs once; **Run seed** on the Updates page refreshes installed packs only.

- `qinqin doctor` never migrates the database and works on a stopped server. It may also run while the server runs: the
  checks read a snapshot, and the repairs take the same locks as the server.
- A repair is refused when the database's migrations are not this binary's (start the server once, or run the
  version that wrote it).
- The backup check sees only server backups made in Settings; `qinqin backup` from cron is not recorded.
- The page needs a request to check the reverse proxy; the command line reports that check as "web only".
- **Post-quantum key exchange** (#449): the server connects to its public https address (`QINQIN_PUBLIC_URL`, else the
  public URL of the email settings) with its own TLS settings and reads the key exchange the reverse proxy chose. OK
  for TLS 1.3 with X25519MLKEM768 or another ML-KEM hybrid; a **warning** for a classical exchange (such as X25519) or
  TLS 1.2, with a link to [Post-quantum key exchange at the proxy](Admin-hardening#post-quantum-key-exchange-at-the-proxy);
  **not checked** without a public address, with an `http://` one, or when the address is (or resolves only to)
  loopback, a private network or link-local: the server never connects there, so a home server on its LAN is not
  checked; a **warning** with the reason (the name does not resolve, the connection is refused or times out, the
  certificate is not trusted) when the server cannot complete the handshake. Only the handshake is made, nothing is
  sent. A server that cannot reach its own public name from inside shows the warning although browsers connect fine
  (the exit code of `qinqin doctor` stays 0): check from outside with the `openssl` command on that page.

Contract: [docs/contracts/health](https://github.com/Elaktrato/qinqin/tree/develop/docs/contracts/health).
