# Problem reports

People tell this server's administrators about a problem in the app from **Settings → Report a problem**, without a
GitHub account: a kind, a one-line summary, what happened in their own words and, when they agree, the app's
diagnostics. Reports wait in **Settings → Server admin → Problem reports** with a status. An administrator who wants
an AI (or any program) to turn them into GitHub issues makes a **reader key** for it: the key lists the reports and
sets their status, issue address and note, and does nothing else.

## The report

| Field | Form |
|---|---|
| `kind` | `bug` (something does not work), `content` (wrong or missing content), `idea`, `other` |
| `summary` | 1 to 120 characters, one line (no control characters), trimmed |
| `details` | at most 4,000 characters, line breaks and tabs allowed, trimmed; `\r\n` becomes `\n` |
| `diagnostics` | `null` (the person did not agree), or the object below |

**Diagnostics** say what runs where, never who or what the person was studying. Each field is in a closed form, and
a field out of it refuses the whole report (422 `invalid_request`):

| Field | Form |
|---|---|
| `version` | the web app's build id, `^[A-Za-z0-9._+-]{1,64}$` |
| `client` | `web`, or `android` inside the Android app |
| `platform` | browser and system in a few words (`Chrome 131 / Android`), `^[A-Za-z0-9 ._()/-]{0,64}$`; `""` unknown. Never the user agent string |
| `screen` | the window in CSS pixels, `390x844`; `""` unknown |
| `language` | the interface language (`en`, `zh-Hans`) |
| `studyLanguage` | the open workspace's language; `""` without one |
| `online`, `installed` | booleans: a connection when the report was written; running as an installed app |
| `errors` | at most 10 errors this tab saw before, oldest first: `{at, route, name, message}`. `route`, `name` and `message` have the forms of a client error report ([client-errors](../client-errors/README.md)); the server scrubs `message` again and writes `at` (RFC 3339) in UTC |

`reports.json` holds bodies the server takes, what it stores of them, and bodies it refuses. Go:
`server/internal/api/handlers_problem_reports_test.go`; web: `apps/web/src/lib/problems/report.test.ts`.

## Statuses

`new` → `seen` → `filed` (the report keeps the issue's https address, `issueUrl`) or `closed`. Any status can be set
from any other. The inbox lists `?status=open` (new and seen, the default), `done` (filed and closed), `all`, or one
status, newest first; `?before=<id>` and `?limit=` (1 to 500, default 100) page it. The admin home's Problem reports
tile shows the count of new ones (`queues.newProblemReports` of the dashboard).

## Routes

| Route | Who | What |
|---|---|---|
| `POST /api/problem-reports` | a full session | 201 `{report}` (the author's view: `id, kind, summary, status, issueUrl, createdAt`). At most 5 an account an hour (429 `rate_limited`; a refused body does not count) and 20 waiting as `new` a person (409 `problem_report_limit`); the server keeps 5,000 |
| `GET /api/problem-reports` | a full session | `{reports}`: the caller's own, newest first, at most 50, in the author's view |
| `GET /api/admin/problem-reports` | admin | `{reports: [{report, reporter}]}`; `reporter` is `{id, name}`, null once the account is gone |
| `PATCH /api/admin/problem-reports/{id}` | admin | `{status?, issueUrl?, note?}`: a member left out is unchanged; `issueUrl` `""` clears it; 200 `{report: {report, reporter}}` |
| `DELETE /api/admin/problem-reports/{id}` | admin | 204 |
| `GET /api/admin/problem-reports/export` | admin | the page (default limit 500) as one Markdown file, a download: no reporter, email addresses as `<email>`; everything people wrote is inert (the summary with Markdown and HTML characters backslash-escaped, the details and the note in fenced code blocks longer than any backtick run in them, error messages in code spans) |
| `GET /api/admin/problem-reports/keys` | admin | `{keys: [{id, name, hint, createdAt, lastUsedAt}]}`, never a key |
| `POST /api/admin/problem-reports/keys` | admin | `{name}` (1 to 60 characters) and the administrator's re-authentication (`auth/admin-reauth.json`, contract 260): 201 `{key, info}`; the key is in this answer only. At most 5 keys (409 `problem_report_limit`) |
| `DELETE /api/admin/problem-reports/keys/{id}` | admin | 204; the key stops working at once |
| `GET /api/problem-reports/reader` | a reader key | `{reports: [report]}` with the inbox's query; never the reporter; email addresses in `summary`, `details` and `note` as `<email>` |
| `PATCH /api/problem-reports/reader/{id}` | a reader key | as the admin's PATCH; 200 `{report}` in the reader's view |

The `report` of the inbox and the reader: `id, kind, summary, details, diagnostics, status, issueUrl, note,
createdAt, updatedAt`. The body caps: 32 KiB a report, 16 KiB a PATCH.

## Reader keys

A reader key is `qq_prk_` and 64 lowercase hex digits, sent as `Authorization: Bearer <key>`. The server keeps its
SHA-256 and its first 6 hex digits (`hint`) and the time of its last use. The reader routes are `access: public` and
check the key themselves (like the unsubscribe token): no session and no access token opens them, and a missing,
wrong or revoked key is 401 `reader_key_invalid` with `WWW-Authenticate: Bearer realm="problem-reports"`. Wrong keys
spend the sign-in budget of the client address (429 `rate_limited`); a good key gives its token back. Every accepted
request records the key's last use (`lastUsedAt`), during maintenance too. Personal access
tokens have no admin scope on purpose; a reader key reaches these two routes only.

A key outlives sessions, so it ends with them where an administrator ends everything: signing everyone out (the
two-step switch's **Sign everyone else out now**) deletes every reader key with the access tokens, and a key stops
working (401 `reader_key_invalid`) once the administrator who made it is no longer an active administrator (demoted,
disabled or deleted: migration 146 deletes it then, so promoting them again does not bring it back). Making a key
re-authenticates the administrator (contract 260). These deletions write no `problem_report_key_revoked` row; the
sign-out or the role change is logged.

## Audit and accounts

`problem_report_updated` (detail `problemReportId`, `to` the new status; `keyId` and actor `reader-key` when a reader
key changed it), `problem_report_deleted`, `problem_report_key_created`, `problem_report_key_revoked` (`keyId`). Never the
person's text, the note, the issue address or a key's name.

A deleted account's reports stay, without the reporter; they are not in the personal export (they were told to this
server's administrators). No route is cached by the service worker. Maintenance: reads `read`, the rest `write`.
