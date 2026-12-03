# Server dashboard (#338)

`GET /api/admin/dashboard?days=30|90`: one page of server-wide totals for administrators. Administrators only
(anonymous 401, others 403), no access tokens, `Cache-Control: no-store`, never cached by the service worker,
maintenance class `read`. `days` is 30 (default) or 90; anything else is 400 `bad_request`.

**Privacy rule:** totals only. No part carries a user id, a name, an email, content or a per-user number; the audit
actions are counted by action word, never by who did them or to whom. Per-user numbers stay on the user overview
(`../user-overview/`). The field list of every part is in `dashboard.json` (`fields`); a live answer has exactly
those keys.

| Part | Meaning | Source |
|---|---|---|
| `users` | accounts, administrators, disabled; `active7`/`active30`: a study event in the last 7 / 30 × 24 h | `users`; the overview's activity (cached 60 s) |
| `usage` | one entry per UTC day of the window, oldest first, every day present: users with any study event, reviews (a changed grade counted once), sign-ups, journal entries | `study_events`, `users`, `journal_entries` |
| `storage` | totals of the last storage report (`../storage/`), or null before one; opening the dashboard starts a scan when the report is stale | the storage report in memory |
| `health` | counts of the health checks' findings per level (`../health/`), run now | the quick checks |
| `jobs` | maintenance mode on, the inactive account policy on, mails waiting (null: mail not set up), the last off-site backup run and the last update attempt (state and times; null before one) | `../maintenance/`, `../inactivity/`, the mail queue, `../offsite-backup/`, `../updates/` |
| `sinceStart` | the metrics' domain counters since the process started (`startedAt`): mails sent, failed, dropped; server backups ok, failed; failed sync rounds; failed AI calls; failed update checks; refused sign-ins | the same counters `/metrics` serves (#158) |
| `queues` | open reports, waiting sign-ups | `../safety/`, `../auth/registrations.json` |
| `adminActions` | audit log entries in the window per action, most first | `auth_audit` |

Group administrators have no dashboard; their group's activity is on the group page (#315).
