# #320 — admin: announcements to everyone or a group (2026-12-02)

Issue #320 (milestone v0.10.0, folded in from the former v0.11.0 administration work; plan row "#320: as written").
Branch `feature/v0100-320-announcements` from `feature/v0.10.0` at `bba47220` (groups #313 merged). **Contract 97,
migration 085** (the orchestrator renumbers).

## Inputs read

- The issue (no comments): title, short text (plain text with links), audience (everyone, or one or more groups),
  start and end, importance (info or important); a dismissible banner at the top until dismissed or ended;
  important ones also on the sign-in page; past announcements under the account menu; optional email when mail is
  set up; group admins announce to their own groups; optional translations in other interface languages, users see
  theirs; tests for audience filtering, per-user dismissal and the end time.
- The builder brief (2026-12-02; no teacher reviews, keys listed for #376), the v0.10.0 progress handoff (Lessons),
  the v0.11.0 plan ("when in doubt, the more private and the more secure option"), #313's plan and code
  (`internal/groups`, `requireGroup`/`requireGroupAdmin`, owner `group`, access `group-admin`, the matrix seed),
  #323's matrix walk, the user-table registry (`auth/delete.go`), `storage/tables.go`, the mail service and the
  reminder scheduler, records 0001 and 0009, the service worker's classifier (`bypass` by default).
- The orchestrator's notes: #326's strict CSP is coming (no inline styles or scripts, Trusted Types): no `{@html}`
  with user content; #340 maintenance mode builds a banner in parallel: a generic banner component.

## Design

### Model (migration 085)

- `announcements`: `group_id` (NULL: the server's; set: the group's own, written by its group admins), `audience`
  `all` | `groups`, `severity` `info` | `important`, `lang` (the main text's language tag), `title`, `body`,
  `starts_at`, `ends_at` (NULL: no end), `email` (0/1), `mail_cursor` (the last user id mailed), `mail_done_at`,
  `created_by` (NULL once the author's account is deleted), `created_at`, `updated_at`.
- `announcement_texts (announcement_id, lang, title, body)`: translations into other interface languages.
- `announcement_groups (announcement_id, group_id)`: the audience when it is `groups` (a group's own announcement
  lists exactly its group, so one query decides visibility).
- `announcement_dismissals (announcement_id, user_id, dismissed_at)`.
- Storage groups: the first three **server**, the dismissals **user data**.

### Limits and texts

Title 1–120 characters, no control characters; body 1–2,000 characters, line breaks allowed, no other control
characters; language tags as the interface language setting; at most 8 translations, none in the main language,
no duplicates. Times RFC 3339, stored in UTC to the second; `startsAt` defaults to now; `endsAt` must be after it. At
most 200 server announcements and 50 per group (409 `announcement_limit`).

**Body format:** plain text. The web shows it as text nodes; `http://` and `https://` addresses become links
(`rel="noopener noreferrer nofollow"`, new tab); nothing else is interpreted (no HTML, no Markdown). The split is a
shared rule with fixtures (`body.json`). Never `{@html}`.

### Audience, resolved at read time

A signed-in user sees an announcement when it has started and its audience is `all`, or the user is an **active**
member of one of its groups **now**. Joining a group later shows its announcements (current and past); leaving
hides them. Pending members see nothing. Server administrators see announcements as users only through their own
memberships; they manage all of them through the admin routes.

`GET /api/announcements` lists what the caller sees: current and past (newest first, at most 50), each with
`active` (started, not ended) and `dismissed`. The banner shows the active, undismissed ones (important first).
The past list is `/announcements`, linked from the account menu.

**The sign-in page** (`GET /api/announcements/public`, anonymous) shows only **active, important announcements to
everyone**: a group announcement never reaches someone who has not signed in.

### Who writes

| | server admin | group admin of G | member | anyone else |
|---|---|---|---|---|
| announce to everyone or any groups | `/api/admin/announcements` | — | — | — |
| announce to G (the group's own) | yes (admin routes) | `/api/groups/{G}/announcements` | 403 | 404 |
| list, edit, delete G's own | yes | yes | 403 | 404 |
| edit or delete a server announcement | yes | — | — | — |
| ask for email | yes | — | — | — |

A group admin's announcement belongs to the group, not to its author: any group admin of the group edits or
deletes it; removing the author's role keeps it.

### Email

`email: true` (server administrators only, only when mail is configured: 409 `mail_unavailable` (the existing code)) mails the
audience once, after the start: one mail per recipient (no shared recipient list), in the recipient's interface
language (and that language's translation when there is one). Recipients: active accounts with a **verified**
address, in the audience when the mail goes, who have not dismissed it. A scheduler (`internal/announcements`,
every minute) works through recipients by user id with a stored cursor, so a restart never mails anyone twice; the
mail service's hourly cap paces it (a capped round continues in the next). The subject names no user text
("An announcement from {site}"). Turning `email` off stops further mails; an announcement that ends or is deleted
stops them too. Push is not used (the issue asks for email only).

### Delete rules

- **An announcement deleted:** its translations, groups and dismissals go in the same transaction.
- **A group deleted** (`groups.Store.Delete`'s transaction): the group's own announcements go; it leaves the
  audience of the server's announcements; one whose last group goes is **deleted, never widened to everyone**.
- **A user deleted** (registry): their dismissals go; announcements they wrote stay with `created_by` cleared (they
  speak for the server or the group).
- **Account export:** neither table is exported (dismissals are display state of this server's messages); a
  restore keeps them. **Server backup:** a copy of the database, tested.

### Routes

| Route | Access | Owner |
|---|---|---|
| `GET /api/announcements` | user | self |
| `POST /api/announcements/{id}/dismiss` | user | object (not visible: 404) |
| `GET /api/announcements/public` | public | server |
| `GET\|POST /api/groups/{id}/announcements` | group-admin | group |
| `PATCH\|DELETE /api/groups/{id}/announcements/{announcementId}` | group-admin | group |
| `GET\|POST /api/admin/announcements` | admin | admin |
| `PATCH\|DELETE /api/admin/announcements/{id}` | admin | admin |

No route takes an access token (`noTok`); the service worker bypasses them all (offline: no banner). Audit:
`announcement_created`, `announcement_updated`, `announcement_deleted`, new key `announcementId` (never the text).

### Contract 97: `docs/contracts/announcements/`

`README.md`; `announcements.json` (the answers, decoded by Go and the web); `visibility.json` (audience, time and
dismissal cases replayed by Go against the store and by the web's banner rule); `body.json` (the link split,
replayed by the web; Go replays the validation of each case).

### Web

- `lib/api/announcements.ts`; `lib/announcements/` (pure: `body.ts` split, `pick.ts` language choice, `rules.ts`
  banner selection; `AnnouncementsState` in the session; components).
- **Generic banner** `lib/ui/Banner.svelte` (tone `info` | `important`, a heading, content, an optional dismiss
  button; no inline styles): #340's maintenance banner can use it.
- The root layout shows the session's banners at the top of the panel; `/announcements` (all, past included);
  the account menu links it; the sign-in page shows the public ones.
- Settings → Admin → **Announcements** (server administrators); the group page's **Announcements** section for its
  group admins; one editor component for both.

## Tasks

1. Plan (this file).
2. Migration 085, `internal/announcements` (model, validation, visibility, dismissal, group deletion), registry
   rows, storage groups, group deletion hook, server backup test.
3. Routes (user, public, group admin, server admin), audit key, route rows, `permissions.json`, route fixture,
   matrix probes and seed, 401 and isolation tests.
4. Email: `mail` kind `announcement`, the scheduler, wiring in `serve`.
5. Contract 97 (README, fixtures replayed by Go), CHANGELOG, version bump, API docs.
6. Web: API client, pure modules with tests (fixtures), banner, session state, layout, `/announcements`, account
   menu, sign-in page, admin section, group section, XSS test, phone-width, e2e.
7. i18n en/de/ja + notes (self-checked against the glossaries; listed below for #376).
8. Wiki, `docs/releases/NEXT.md`, gates, execution record.

## Rulings

- Ruling: the body is plain text; only `http(s)://` addresses become links, built as elements, never HTML —
  the issue asks for "plain text with links", and #326's CSP and Trusted Types forbid `{@html}` — cost if wrong: an
  admin who wants bold text or a list asks for a Markdown subset later.
- Ruling: the audience is resolved at read time from active memberships — the issue's "a user who joins later sees
  current announcements"; leaving a group hides its announcements again, the more private option — cost if wrong:
  a person who left no longer finds an old class note.
- Ruling: pending members see no group announcement — they have not accepted the group — cost if wrong: none.
- Ruling: the sign-in page shows only active, important announcements to everyone — a group's announcement must
  not reach a signed-out visitor — cost if wrong: an important group note shows only after sign-in.
- Ruling: a group admin's announcement belongs to its group (any of its group admins edits it; it survives the
  author's role and account) and its audience is exactly that group — one group admin's notes are the group's
  communication; multi-group announcements are the server administrator's — cost if wrong: a teacher of two
  classes writes two announcements.
- Ruling: email is for server administrators only — a group admin mailing the whole group repeatedly is a spam
  and cost risk that the server's hourly cap would share with sign-in codes — cost if wrong: a teacher asks the
  server administrator, or a later setting opens it per group.
- Ruling: announcement mails go only to verified addresses, one recipient per mail, subject without user text —
  an unverified address may be someone else's (#325), a shared list would leak addresses, and a subject is a
  header shown on lock screens — cost if wrong: an unverified user reads the banner instead.
- Ruling: the mail run keeps a cursor per announcement instead of a per-recipient log — no personal table for a
  one-off delivery, and a restart never mails twice — cost if wrong: someone who joins the group mid-run with a
  lower user id gets no mail (they still see the banner).
- Ruling: no unsubscribe link in announcement mails; the mail says why it came — they are rare, administrator-sent
  service messages, not a subscription — cost if wrong: a later per-user opt-out.
- Ruling: deleting a group deletes the server announcements whose audience was only that group, never widening them
  to everyone — the more private option — cost if wrong: the administrator rewrites the announcement.
- Ruling: an author's account deletion keeps their announcements with the author cleared — they speak for the
  server or the group, like the audit log keeps names — cost if wrong: a deleted admin's words stay visible until
  someone deletes them.
- Ruling: dismissals are not in the personal export and a restore keeps them — they name this server's
  announcement ids and mean nothing elsewhere — cost if wrong: after a restore on a new server old banners do not
  apply anyway.
- Ruling: readers see where an announcement comes from (the server, or the group's name), never the author's
  username — the more private option — cost if wrong: none.
- Ruling: translations are picked on the device from its interface language (negotiated, else the main text) and
  in mail from the recipient's stored interface language — the issue asks that users see theirs — cost if wrong:
  none.
- Ruling: the service worker never caches announcement routes (default `bypass`) — offline the banner simply does
  not show — cost if wrong: an offline start misses a banner until online.
- Ruling: `GET /api/announcements` returns at most the 50 newest started announcements — a bound on the list and
  the payload — cost if wrong: very old ones are not listed.

## Local follow-up

- A real SMTP server: an announcement with email to a group reaches each verified member once, in their language;
  the hourly cap paces a large audience.
- On a phone (360 px) and in the Android shell: the banner, dismissing it, links opening outside the app, the
  sign-in page notice.

## i18n: not reviewed (for #376)

No teacher reviews (owner decision 2026-12-02). Checked by hand against `docs/i18n/{de,ja}/GLOSSARY.md`: de uses
„Ankündigung“ (the glossary's „Mitteilung“ is notifications), „Gruppen-Admin“, „die Administration“ for the server
admin, „ausblenden“ for dismiss (as `app.notice.dismiss`), du; ja uses お知らせ, グループ管理者, サーバー管理者,
閉じる (as `app.notice.dismiss`), です/ます, no あなた, no spaces around placeholders (full-width colons).

New web keys (en, de, ja, notes), 63:

- `announcements.audience.all`
- `announcements.audience.groups`
- `announcements.banner.dismiss`
- `announcements.banner.label`
- `announcements.editor.addTranslation`
- `announcements.editor.audience`
- `announcements.editor.body`
- `announcements.editor.bodyHint`
- `announcements.editor.cancel`
- `announcements.editor.edit`
- `announcements.editor.email`
- `announcements.editor.emailHint`
- `announcements.editor.emailOff`
- `announcements.editor.end`
- `announcements.editor.endHint`
- `announcements.editor.groupAudience`
- `announcements.editor.lang`
- `announcements.editor.langHint`
- `announcements.editor.new`
- `announcements.editor.noGroups`
- `announcements.editor.problem.end`
- `announcements.editor.problem.groups`
- `announcements.editor.problem.languages`
- `announcements.editor.problem.text`
- `announcements.editor.publish`
- `announcements.editor.removeTranslation`
- `announcements.editor.save`
- `announcements.editor.severity`
- `announcements.editor.signInHint`
- `announcements.editor.start`
- `announcements.editor.startHint`
- `announcements.editor.title`
- `announcements.editor.translations`
- `announcements.editor.translationsHint`
- `announcements.ended`
- `announcements.error.delete`
- `announcements.error.dismiss`
- `announcements.error.load`
- `announcements.error.save`
- `announcements.from.group`
- `announcements.from.server`
- `announcements.manage.by`
- `announcements.manage.confirmDelete`
- `announcements.manage.delete`
- `announcements.manage.deleteNamed`
- `announcements.manage.edit`
- `announcements.manage.editNamed`
- `announcements.manage.introGroup`
- `announcements.manage.introServer`
- `announcements.manage.mailed`
- `announcements.manage.mailing`
- `announcements.manage.none`
- `announcements.manage.title`
- `announcements.menu`
- `announcements.none`
- `announcements.severity.important`
- `announcements.severity.info`
- `announcements.state.ended`
- `announcements.state.scheduled`
- `announcements.state.showing`
- `announcements.title`
- `apiError.announcementLimit`
- `settings.admin.announcements`

New mail keys (server `internal/mail/messages/{en,de,ja}.json`): `mail.announcement.subject`, `mail.announcement.body`.

## Rulings added while building

- Ruling: email without a mail server answers the existing 409 `mail_unavailable` instead of a new code — one code
  for "this needs mail" — cost if wrong: none.
- Ruling: tabs are allowed in a body (with line breaks) — pasted text often carries them; they are whitespace and end
  a link — cost if wrong: none.
- Ruling: a link starts only after a character that is not an ASCII letter or digit — `xhttps://` stays text, while
  Japanese or Chinese text right before an address still links (`詳細はhttps://…`) — cost if wrong: a rare false link.
- Ruling: on a group's page the editor's Publish button is a secondary button — the page keeps one primary action
  (the base components' rule) — cost if wrong: none.
- Ruling: the banner loads once per session and again when the tab comes back into view; no polling — a courtesy
  message needs no timer (and the e2e conventions forbid them) — cost if wrong: a new announcement shows at the next
  visit, not within seconds.
- Ruling: the banners' coloured start edge is 1 px — the base components' rule allows wider borders only for focus
  and error bars — cost if wrong: none.

## Execution record

1. `1881a997` plan.
2. `9afb90db` migration 085, `internal/announcements` (model, validation, `Visible`, `Public`, `Dismiss`, `Pick`,
   `ForgetGroup` in the group deletion), registry rows (`announcement_dismissals` deleted, `announcements` kept with
   the author cleared), storage groups, audit key `announcementId`, server backup test. **Not test-first:** the
   package and its tests were written together and passed at their first run; the registry guards
   (`TestSchemaGuardEveryUserTableIsListed`) failed first and drove the seed rows.
3. `c0139105` routes (11), matrix seed (`annB`, bob's group's own, id 1) and probes (404 outside the group, 403 for a
   plain member, 404 for another group's announcement under her own group), leak paths, end-to-end and 401 tests,
   `permissions.json`, route fixture, API docs, `announcement_limit`. The 401 test failed first on the admin routes
   (they answer 403 anonymously by design, like every `admin` route); the test was corrected.
4. `2b02b005` mail kind `announcement` (catalogue test extended first: failed on the missing kind) and the mail run
   with its tests (verified only, pending excluded, dismissed skipped, cursor across the cap, failure not retried,
   ended / turned off / unconfigured stop), wired into `serve`.
5. `800a3364` contract 97: README, `announcements.json` (replayed against a server), `visibility.json` (13 cases,
   replayed by Go against the store and by the web's banner rule), `body.json` (16 cases; Go replays validity, the
   web the split). CHANGELOG, version bump, overview and README.
6. `a8b21726` web: API client (decoded against the fixture), `body.ts` (the split; the fixture's Japanese case failed
   first and fixed the word-boundary rule), `rules.ts`, `editor.ts`, the session's `Announcements` state, the generic
   `Banner` base component (#340 can use it), `AnnouncementBody` (text nodes and `<a>` only; the **XSS test** renders
   seven attack bodies and finds no element but text and http(s) links, no inline style or `on*` attribute), the
   banners in the layout, `/announcements`, the account menu item, the sign-in page's public list, Admin →
   Announcements, the group page's section, 63 strings in en/de/ja + notes, phone-width paths, `announcements.spec.ts`.
7. `ecb774b0` wiki (Admin users and registration, Settings tour), NEXT.md, the i18n list.
8. `d3688a13` merged `feature/v0.10.0` at `99e79e17` (#319): both sides kept everywhere (route rows, probes, the
   group deletion, storage groups, session state, account menu, group page, error keys, docs); contract 97 kept above
   92; generated files regenerated. `470eb426` the new key area `announcements` (the catalogue scheme test).
9. `7fc8d984` the full vitest run found the Banner missing from the gallery, three 2–3 px edges (border lint) and the
   folder rules; fixed. The full e2e found `/announcements` without an `h1` (phone-width) and the sign-in check's
   context inheriting the learner's session; fixed in the next commit.
10. The fix commit: `/announcements` gets its `h1`; the sign-in check uses a context without the learner's session.

## Gates (after the merge of `99e79e17`)

- Go: `gofmt -l` clean, `go vet ./...` clean; `go test -count=1 -p 2 ./...`: 84 packages ok, one failure, the known
  no-IPv6 `internal/ai` `TestHostnameResolvingToEmbeddedFormIsRefused`. (The first full run hit a full disk in four
  packages; `go clean -cache` under the lock, then `api`, `backup`, `datapkg`, `stats` passed.)
- Scripts: `node --test scripts/*.test.mjs` 405 tests, 401 pass, 0 fail, 4 skipped; `gen-api-docs --check` and
  `check-sources` clean; no conflict markers.
- Web: `npm run check` 0 errors (2,678 files); `npm run build` ok; full vitest 959 files: 18,888 passed, 3 skipped, 4
  failed (gallery, folder rules ×2, border lint), all fixed in `7fc8d984` and rerun green (the ui, repo and
  announcements folders: 45 files, 3,513 passed); the full suite was not run again.
- e2e: the full suite 233 passed, 1 skipped, 7 failed (the new `/announcements` without an `h1` in phone-width ×3
  projects, its banner test ×3, the sign-in check in `announcements.spec.ts`); after the fix `announcements.spec.ts`
  and `phone-width.spec.ts` in all three projects: 82 passed. The full suite was not run again.
