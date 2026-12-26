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
| `health` | counts of the health checks' findings per level (`../health/`): those of a full quick run of the last five minutes for the same request view (the Health page's or one a page started after an earlier dashboard; a repair or a pack change drops them, and none are kept or shown while data packages build), else zeros with `healthRecent` false: the dashboard never runs the checks itself, and a client that wants the counts asks `GET /api/admin/health` after it (an older client shows the zeros) | the quick checks |
| `healthRecent` | `health` holds the counts of a recent run | the quick checks |
| `jobs` | maintenance mode on, the inactive account policy on, mails waiting (null: mail not set up), the last off-site backup run and the last update attempt (state and times; null before one) | `../maintenance/`, `../inactivity/`, the mail queue, `../offsite-backup/`, `../updates/` |
| `sinceStart` | the metrics' domain counters since the process started (`startedAt`): mails sent, failed, dropped; server backups ok, failed; failed sync rounds; failed AI calls; failed update checks; refused sign-ins | the same counters `/metrics` serves (#158) |
| `queues` | open reports, waiting sign-ups | `../safety/`, `../auth/registrations.json` |
| `adminActions` | audit log entries in the window per action, most first | `auth_audit` |

## A group's dashboard (#382)

`GET /api/groups/{id}/dashboard?days=30|90` (`group.json`): the same rule for one group's admins (access
`group-admin`: anonymous 401, a plain member 403, anyone else 404, the server's administrators too unless they are its
group admins; no access tokens, `Cache-Control: no-store`, maintenance class `read`). Totals over the group's active
members whose account is not disabled, as the activity board counts them (`../user-overview/`). No total may show one
person's days, so the usage chart:

- covers closed UTC days only (the window ends yesterday; today would change when someone leaves);
- counts a member's study only from the moment they joined (`joined_at`);
- keeps a closed day once worked out (`group_usage_days`) and never works it out again, so a member who leaves or is
  removed changes no past day;
- shows a day only when at least four of the counted members, the viewer included, had joined by its end (the totals
  less the admin's own numbers would otherwise be one or two people's days). Members only join later, so those are the
  window's last days: `usage` starts at the first of them, and is empty (`[]`) when there is none;
- hides a day on which fewer than four members studied, or only one to three of them reviewed (`hidden: true`, with
  `activeUsers` and `reviews` 0): with the viewer's own numbers known, the rest would be one or two people's day;
- keeps a closed day the first time the dashboard is opened after it ended: study a device sends later (made offline,
  or queued during maintenance) stays out of that day, so a kept day can count a little less than the server dashboard;
- works out and keeps no new day while maintenance is on (a read stores nothing): such a day shows as hidden until
  it can be kept.

| Part | Meaning |
|---|---|
| `members` | active members (`total`), its group admins, people asked to join who have not accepted (`pending`); `active7`/`active30` as the server dashboard's |
| `usage` | one entry per closed UTC day of the window (yesterday back) from the first day four members had joined, `hidden` when fewer than four studied or one to three reviewed: members with any study event, their reviews (a changed grade counted once) |
| `queues` | as the viewer's own queues count them: open reports about the group's content, never one about the viewer (`../safety/`); dictionary corrections suggested for the group and waiting, without those of someone the viewer blocked or who blocked them (`../corrections/`) |
| `dictionaryBytes` | the size of the group's own dictionaries (`../yomitan/` "Scopes") |

Each member's own numbers stay on the group's activity board (#315).
