# #333 — dictionaries: suggest corrections for everyone, reviewed by an admin (2026-12-02)

Issue #333 (milestone v0.10.0, folded in from the former v0.11.0 community work). No comments on the issue; the
v0.11.0 plan row says "Reviewed by admins or group admins; a shared correction layer that survives pack updates".
Branch `feature/v0100-333-dict-corrections` from `feature/v0.10.0` at `47d68165` (contains #236, #59, #322, #332).
**Contract 111, migration 097** (the orchestrator renumbers).

## Inputs read

- The issue (suggest from the entry page with a reason and an optional source link, one step from a personal edit; a
  review queue for server admins or group admins with a before/after diff, approve, edit and approve, reject with a
  note back; an approved correction joins a shared layer, server-wide or per group, labelled "corrected on this
  server", surviving pack updates, flagged for review when an update changes the corrected field; export; share-alike
  licences; rate limits, report and block, every approval audited; tests of the layer order, a pack update conflict
  and reverting).
- #318 (scopes, `pack.LocalCondition`, the viewer on the context), #332 (the latest shared-content pattern), #329
  (`socialRoutes`, `guardSocial`, reserved content kind `correction`, `socialActions`), #321 (admin decision UI),
  #313 (group admins), #77 overlays (`internal/overlay`: written and readings only, applied after the shared rows).

## What

Server: `internal/corrections` (validation, the pure layer, the store, content kind `correction`), routes in
`internal/api/handlers_corrections.go`, migration 097 `dictionary_corrections`. The layer is applied on the lexicon
entry before the entry answer is built (entry page GET and PUT), to the readings of `POST /api/entries/bases`, and
to the lookup popup's results. Web: a suggest form on the entry page (also from a personal edit), "corrected" labels
and Report, "My suggestions" (`/corrections`), one review queue component for Settings → Admin → Corrections and the
group page. Contract `docs/contracts/corrections/` (111).

### A correction

`kind` ∈ `reading | meaning | partOfSpeech | measureWord | example`, with one patch shape per kind:

| kind | patch | applies to |
|---|---|---|
| reading | `readings: [{type, value}]` (1–10) | replaces the entry's readings |
| meaning, partOfSpeech, measureWord | `sense: {dictionaryId, ord, pos, glosses}`; `ord` −1 adds a sense | replaces sense `ord` (0-based, the dictionary's order on the entry) of that dictionary, or appends one |
| example | `example: {text, translation}` | listed under the entry as an added example |

A measure word is written the way CC-CEDICT writes it, as a `CL:` gloss of the sense (`CL:个[ge4]`), so the export to
CC-CEDICT needs nothing new.

### Layer order and conflicts

pack → server corrections (approval order) → the viewer's group corrections (group id, then approval order) →
the personal overlay. Each approved correction stores `base`: the pack's value of the corrected field when it was
approved (the readings; the sense's `pos` and `glosses`; nothing for an added sense or example). At read time a
correction whose `base` no longer equals the pack's current value is **not applied** and shows as **changed by a
dictionary update** in the review queue, where the reviewer approves it again (re-basing it on the current value),
edits and approves, or reverts it.

### Routes (all `accUser`, `noTok`)

| route | owner | what | social |
|---|---|---|---|
| `POST /api/entries/{id}/corrections` | self | suggest (201); budget `suggest` | reaches no one; the queues check each author |
| `GET /api/corrections/mine` | self | the caller's suggestions with status and the reviewer's note | not social (own) |
| `DELETE /api/corrections/{id}` | object | withdraw one's own pending suggestion | not social (own) |
| `GET /api/admin/corrections` | admin | the server queue (`?status=pending|approved|closed`) | list: each author (blockedPeers) |
| `POST /api/admin/corrections/{id}/decision` | admin | approve (optionally edited), reject, revert | the author (revert: across a block) |
| `GET /api/admin/corrections/export` | admin | the approved server corrections as a JSON file | names nobody |
| `GET /api/groups/{id}/corrections` | group admin | the group's queue | list: each author |
| `POST /api/groups/{id}/corrections/{correctionId}/decision` | group admin | as the admin route, for the group | as above |
| `GET /api/groups/{id}/corrections/export` | group admin | the group's approved corrections | names nobody |

## Rulings

- Ruling: a correction is one field of one entry (the issue's five kinds), with one patch shape per kind — the queue
  shows one clear diff and the export maps to one upstream change — cost if wrong: two fixes on one entry are two
  suggestions.
- Ruling: sense corrections address a sense by (dictionary, 0-based position on the entry), and every correction
  stores the pack's value it was approved over; when a pack update changes that value the correction stops applying
  and is flagged for review (not silently kept, not lost) — a renumbered sense must never receive another sense's fix
  — cost if wrong: a correction disappears from the page until a reviewer re-approves it.
- Ruling: scopes follow #318: a server correction may correct server dictionaries only; a group correction a server
  dictionary or that group's dictionaries; a personal dictionary is never corrected (422) — corrections must not show
  a scoped dictionary's text outside its scope — cost if wrong: none known.
- Ruling: server admins review the server scope only; a group's scope is reviewed by that group's group admins
  (#313's line: a server admin who is not a group admin sees no group content) — cost if wrong: a group without an
  active group admin keeps its suggestions waiting.
- Ruling: server corrections apply to every caller of the entry and lookup answers, anonymous ones included (they
  correct the shared dictionary); group corrections to the group's active members — cost if wrong: none.
- Ruling: no new permission key: a suggestion reaches only the scope's reviewers, never other learners; the budget
  `suggest` (30 a day, a new #329 social action and #158 throttle name) and at most 50 waiting suggestions per person
  bound it — cost if wrong: a children's group cannot switch suggesting off (the group admin rejects).
- Ruling: blocks: a reviewer who blocked or was blocked by the author does not see the author's suggestions and gets
  404 for approving or rejecting them (another reviewer decides); reverting works across a block (removing content
  ends contact) — #329's silent block — cost if wrong: a lone reviewer who blocked a person never decides that
  person's suggestions.
- Ruling: reports: an applied correction carries a Report button (content kind `correction`); the subject is the
  author, the group's admins moderate a group correction, server admins a server one; a hidden correction stops
  applying. A correction whose author deleted their account is not reportable (the reviewer reverts it) — cost if
  wrong: a reporter must ask an admin directly for such a correction.
- Ruling: the author is never named outside the review queue: the page says "corrected on this server" or "corrected
  in <group>", the export names no one, the author's list does not name the reviewer — the more private option —
  cost if wrong: contributors get no public credit (the export credits "contributors of this server").
- Ruling: licence: a correction of a sense takes the corrected dictionary's licence when it is share-alike (its
  licence text contains "SA"), otherwise CC BY 4.0 (the project's own content); a reading or an example takes the
  licence of the first share-alike dictionary among the entry's senses, otherwise CC BY 4.0. The form and the review
  dialog say which; the export carries it per correction — cost if wrong: a licence line to change.
- Ruling: account deletion removes the person's waiting and rejected suggestions; approved and reverted ones stay
  (server content, reviewed) with the author cleared; the reviewer column is cleared. A group's deletion removes its
  corrections; purging a scoped dictionary removes the corrections of its senses; a server dictionary's uninstall
  keeps them (they stop applying with its senses and return with a reinstall) — cost if wrong: none known.
- Ruling: never in a personal export (`ExportSkip`: shared server content), kept on restore; the server backup is the
  database copy — cost: moving servers loses one's suggestions.
- Ruling: no notice or mail to the author on a decision: the status and the note show in "My suggestions" — cost if
  wrong: the author learns of a decision only when they look.
- Ruling: the reader's furigana (`POST /api/segment`), the conjugation and counter drills and the offline data
  packages do not apply the correction layer yet; the entry page, the card lists (`POST /api/entries/bases`) and the
  lookup popup do. The popup applies but does not label corrections — cost if wrong: an offline or reader reading
  shows the pack value (Local follow-up).
- Ruling: limits: reason 1–500 characters, source empty or an http(s) URL up to 500, a reading's type and value up to
  100, up to 20 glosses of up to 300, up to 10 parts of speech of up to 50, example text and translation up to 300,
  the reviewer's note up to 500; lists answer at most 200 — cost: none.

## Tasks

1. Plan (this file).
2. `internal/corrections`: validation and the pure layer (test-first: layer order, conflict, revert), store, migration
   097, content kind, delete rules (account, group, scoped dictionary purge), deletion preview, budget `suggest`.
3. API routes, layer wiring (entry, bases, lookup), audit (`correction_approved|rejected|reverted`), social
   declarations and block probes, matrix probes, maintenance classes, fixtures.
4. Contract 111 (`docs/contracts/corrections/`), decoded by Go and web; version bump; CHANGELOG.
5. Web: rules, I/O, the suggest form and labels on the entry page, My suggestions, the review queue in Admin and on
   the group page; dom tests; e2e spec (not run locally); phone-width paths.
6. Wiki, NEXT.md, this plan's record.

## Local follow-up

- Two or three accounts on phones: suggest to the server and to a group (also from a personal edit), approve, edit and
  approve, reject with a note, revert, export; a pack re-import that changes a corrected sense (the flag); report and
  block across reviewer and author.
- The suggest form, the queue and My suggestions at 360 px and in the Android WebView (no browser was run here).
- Follow-ups: the correction layer in the reader's furigana, the drills and the offline data packages; labels in the
  lookup popup.

## i18n: not reviewed

Teacher reviews were not run (brief). 83 new keys in en, de and ja (notes.json for every one), self-checked
against the glossaries: Korrektur / 訂正 (a correction), Zählwort / 量詞 (measure word), freigeben / 承認 and ablehnen /
却下 (approve, reject), Gruppen-Admins / グループ管理者. Open point for #376: **Report** is 通報 here (as in #329's
safety strings) while #332's shared mnemonics say 報告; one of them should change.

`admin.audit.action.correctionApproved`, `admin.audit.action.correctionRejected`, `admin.audit.action.correctionReverted`, `admin.corrections.actionError`, `admin.corrections.after`, `admin.corrections.approve`, `admin.corrections.approveEdited`, `admin.corrections.approved`, `admin.corrections.authorGone`, `admin.corrections.before`, `admin.corrections.by`, `admin.corrections.closed`, `admin.corrections.conflict`, `admin.corrections.done`, `admin.corrections.edit`, `admin.corrections.export`, `admin.corrections.exportError`, `admin.corrections.introGroup`, `admin.corrections.introServer`, `admin.corrections.keep`, `admin.corrections.license`, `admin.corrections.loadError`, `admin.corrections.loading`, `admin.corrections.none`, `admin.corrections.noteLabel`, `admin.corrections.nothing`, `admin.corrections.now`, `admin.corrections.pending`, `admin.corrections.reason`, `admin.corrections.reject`, `admin.corrections.revert`, `admin.corrections.source`, `admin.corrections.statusLabel`, `admin.corrections.title`, `admin.delete.preview.corrections`, `entry.corrections.actionFailed`, `entry.corrections.applied`, `entry.corrections.correctedGroup`, `entry.corrections.form.addSense`, `entry.corrections.form.everyone`, `entry.corrections.form.exampleText`, `entry.corrections.form.exampleTranslation`, `entry.corrections.form.failed`, `entry.corrections.form.glosses`, `entry.corrections.form.kind`, `entry.corrections.form.license`, `entry.corrections.form.measureHint`, `entry.corrections.form.pos`, `entry.corrections.form.reading`, `entry.corrections.form.reason`, `entry.corrections.form.reviewed`, `entry.corrections.form.reviewedGroup`, `entry.corrections.form.scope`, `entry.corrections.form.sense`, `entry.corrections.form.sent`, `entry.corrections.form.source`, `entry.corrections.form.submit`, `entry.corrections.form.title`, `entry.corrections.fromEdit`, `entry.corrections.group`, `entry.corrections.kind.example`, `entry.corrections.kind.meaning`, `entry.corrections.kind.measureWord`, `entry.corrections.kind.partOfSpeech`, `entry.corrections.kind.reading`, `entry.corrections.loadFailed`, `entry.corrections.loading`, `entry.corrections.mine`, `entry.corrections.mineEmpty`, `entry.corrections.mineIntro`, `entry.corrections.note`, `entry.corrections.report`, `entry.corrections.reportName`, `entry.corrections.server`, `entry.corrections.status.approved`, `entry.corrections.status.pending`, `entry.corrections.status.rejected`, `entry.corrections.status.reverted`, `entry.corrections.suggest`, `entry.corrections.title`, `entry.corrections.withdraw`, `entry.corrections.withdrawn`, `settings.admin.corrections`

## Execution record

Built inline in one builder session; nothing pushed.

| task | commit | test-first? |
|---|---|---|
| 1 plan | a17441b3 | n/a |
| 2 corrections package, migration 097, delete rules | 1d0f0d87 | layer, validate and store tests written first (red at compile time); the group-delete and purge test after the delete rules |
| 3 API routes and the layer wiring | 820575d9 | no: handler, block and matrix tests written after the handlers |
| 4 contract 111 | de6a1c95 | contract tests with the fixtures |
| 5 web | d68c0c64 | the rules module test-first; the dom tests after the components |
| 6 docs | this commit | n/a |

Not run here: the e2e spec `dict-corrections.spec.ts` and the new phone-width path (owner rule, CI runs them); no
browser looked at the form, the queue or `/corrections`.
