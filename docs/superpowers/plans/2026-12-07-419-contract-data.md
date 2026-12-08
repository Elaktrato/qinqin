# #419 — contract data for the web API modules that have none (2026-12-07)

Issue #419 (v0.11.0, after the run: #420 → #417 → #419 → #418 → #455). Branch `maint/419-contract-data` from
`develop` at `f8d2b2ad4` (#417 merged). Milestone plan §3 row #419: fixtures for the 19 web API modules without one,
checked on both sides; search, lookup and the entry first (#455 builds its offline copies on them). Generated types
are #458 (after v1.0).

**Goal:** every module of `apps/web/src/lib/api` that reads a server answer has a fixture under `docs/contracts/`
that a Go test compares with the real handler's answer and a web test decodes through the module and its types, as
the other modules already do (`friends/api.json`: `contract_friends_test.go` and `lib/api/friends.test.ts`).

## Inputs read

- Issue #419 (no comments); milestone plan §3 row #419.
- `docs/contracts/README.md` (fixture formats, the guard), `CHANGELOG.md`, `overview.md` (read order), the wiki's
  Architecture overview ("Contracts and how CI keeps the docs honest") and API overview ("Contracts for client
  implementers").
- The guard `apps/web/tests/repo/contractsDocs.test.ts` (a README row and a read-order place per folder, every
  fixture named by a test).
- The existing two-sided pattern: `friends/api.json` with `shapeOf` (`server/internal/api/contract_friends_test.go`)
  and `lib/api/friends.test.ts`; `dashboard/dashboard.json` with `contract_dashboard_test.go`.
- `apps/web/src/lib/api/types.ts` and the 19 modules below; their handlers in `server/internal/api`.

## Which 19

The survey of 2026-12-04 that counted "76 modules, 19 without a fixture" is not in the repository, and neither the
issue nor the guard says how it counted (the guard checks fixtures, not modules). Counted again: a module **has
contract data** when a fixture under `docs/contracts/` holds the answer of one of its routes (or, for a helper with
no route, the answers it reads) and a test decodes it. That gives the 11 modules the issue names and 8 more; the other
modules have one (often decoded through `lib/<area>/` rather than `lib/api/`), or read no server answer (`client`,
`types`, `apiErrors`, `authErrors`, `userError`, `svg`, `workspaceContents`, which counts through other modules).

| # | Module | Routes | Fixture |
| --- | --- | --- | --- |
| 1 | `search.ts` | `GET /api/search` | `dictionary/search.json` |
| 2 | `lookup.ts` | `GET /api/lookup` | `dictionary/lookup.json` |
| 3 | `entries.ts` | `GET /api/entries/{id}`, `GET /api/entries/{id}/chars`, the sentence routes | `dictionary/entry.json` |
| 4 | `edit.ts` | `PUT /api/entries/{id}` | `dictionary/edit.json` |
| 5 | `characters.ts` | `GET /api/characters` | `dictionary/characters.json` |
| 6 | `entryBases.ts` | `POST /api/entries/bases` | `dictionary/entry-bases.json` |
| 7 | `homophones.ts` | `GET /api/entries/{id}/homophones` | `dictionary/homophones.json` |
| 8 | `schemes.ts` | `GET /api/schemes`, `.../characters`, `.../entries` | `dictionary/schemes.json` |
| 9 | `segment.ts` | `POST /api/segment`, `POST /api/segment/at` | `segment/api.json` |
| 10 | `stats.ts` | `GET /api/stats/activity` | `stats/activity-api.json` |
| 11 | `languages.ts` | `GET /api/languages` | `languages/api.json` |
| 12 | `adminLanguages.ts` | `/api/admin/languages`, `/usage` | `languages/admin-api.json` |
| 13 | `adminSettings.ts` | `/api/admin/settings/auth`, `/smtp`, `/api/admin/audit`, `/api/admin/invites` | `auth/admin-settings-api.json` |
| 14 | `upload.ts` | the refusals of the upload routes (the success answer is each route's own) | `uploads/answers.json` (with the codes of `uploads/intake.json`) |
| 15 | `dictionaries.ts` | `/api/account/dictionaries`, the group and scoped lists | `yomitan/scopes-api.json` |
| 16 | `frequency.ts` | `/api/frequency-packs`, `/top`, `/api/entries/frequency-ranks` | `frequency/api.json` |
| 17 | `starter.ts` | `GET /api/starter-sets`, `GET /api/starter-sets/{id}` | `starter/api.json` |
| 18 | `audio.ts` | `GET /api/audio/entries/{id}`, `POST /api/audio/resolve` | `audio/api.json` |
| 19 | `eligibility.ts` | `POST /api/study/eligibility` | `cards/eligibility-api.json` |

## Rulings

- Ruling: **the friends pattern, one fixture per module.** Each fixture has `version`, `rule`, `note` (the routes,
  who may call, the seeded data), then one member per route with `route` and `answer`. Values are made up and
  obviously fake (`example.org`, `ann`, `ben`); no secret, token or real address.
- Ruling: **the Go side compares a live answer by shape.** Each Go test seeds a real server (`newServer`,
  `seedEntries`, the existing seed helpers), calls the route through HTTP and compares the member paths of the live
  answer with the fixture's (`shapeOf`, the helper of `contract_friends_test.go`), both ways. Values that depend on
  the seed are not compared; the handler tests already pin them.
- Ruling: **the web side decodes through the module.** Each web test stubs `fetch` with the fixture's answer, calls
  the module's function and checks what it returns. The types are checked twice: at compile time the answer is
  assigned to the module's type (a declared member the fixture lacks or types differently fails `npm run check`),
  and at run time every answer's members equal the type's members (an exhaustive `Record<keyof T, true>`, so a member
  added to the type without the fixture fails too) plus a named list of members the server sends and the client does
  not read (`types.ts`: "Only the fields the web client reads are declared"). A member in that list is not a
  disagreement; a member the type declares and the server never sends, or types differently, is.
- Ruling: **a disagreement is fixed on the wrong side, normally the TS type.** The server is fixed only when it
  contradicts its own documented contract or the wiki, and only after stopping to report when real clients depend on
  the answer. Every disagreement is listed below with the side fixed and why.
- Ruling: **one contract version for the issue: 157.** The changelog logs "a new or retired fixture" (README: "One
  entry per change that a client must follow"); the new fixtures document answers the server already gives, but a
  second client builds from them, so one entry `#419` (contract 157) lists them and `ContractVersion` becomes 157.
  No answer changes unless a disagreement says so.
- Ruling: **a new folder `dictionary/`** for the dictionary reads (search, lookup, the entry and its edit,
  characters, entry bases, homophones, schemes): there is no folder for them today, and #455 copies exactly these
  answers. The other fixtures join the folder of their area. `dictionary/` gets a README, a row in
  `docs/contracts/README.md` and its place in `overview.md`'s read order (after `languages/`).
- Ruling: no release-notes line unless a server answer changes; fixtures and tests are invisible to users.

## Steps (one module or a small group per commit)

1. This plan.
2. `search.ts`: the `dictionary/` folder, README, index row, read order, changelog entry, contract 157.
3. `lookup.ts`.
4. `entries.ts` and `edit.ts` (the entry answer is shared).
5. `characters.ts`, `entryBases.ts`, `homophones.ts`, `schemes.ts`.
6. `segment.ts`.
7. `stats.ts`.
8. `languages.ts`, `adminLanguages.ts`.
9. `adminSettings.ts`.
10. `upload.ts`.
11. `dictionaries.ts`, `frequency.ts`, `starter.ts`, `audio.ts`, `eligibility.ts`.
12. The full gates.

## Verification after each commit

- Go: `cd server && flock /tmp/qinqin-go.lock go test -count=1 ./internal/api/ -run '<the new tests>'` plus the
  package of any changed server file; `gofmt -l` empty.
- Web: `cd apps/web && flock /tmp/qinqin-web.lock npx vitest run <the new tests> tests/repo/contractsDocs.test.ts`;
  `npm run check` when a type changed.
- At the end, the full gates of the brief (Go fmt, vet, test; web check and the full vitest; the script tests;
  `gen-api-docs --check`; `schemadoc --check`; `check-sources`; the repo guards). Playwright and the screenshot suite
  are not run locally (owner's rule); CI runs them.

## Disagreements found

Filled in as the steps land: the module, what the fixture showed, which side was wrong and why.

- **`entries.ts`, `Entry.pictureTargets`** (TS fixed). The server sends `pictureTargets` on every entry answer
  (`entry_view.go`, contract `images/`, #274) and the web reads it (`packages/offlinePictures.ts`), but through its own
  `OfflineEntry` interface: `Entry` did not declare it. `Entry` now declares `pictureTargets?: string[]` (optional: an
  entry answer the worker saved before #274 lacks it) and `OfflineEntry` is `Pick<Entry, 'language' |
  'pictureTargets'>`. The server is right: it is its documented contract.
- **`entryBases.ts`, the rows of `POST /api/entries/bases`** (TS fixed). The web always asks `with: ['glosses',
  'levels']` (`BASE_EXTRAS`) and reads both (the lookup history's gloss, the card browser's rows), but
  `loadEntryBases` typed the rows `EntryBase`, so its readers cast (`historyView.ts`, `browseRows.ts`). The new
  `EntryBaseRow` (`types.ts`) declares `glosses?: string[]` and `levels?: SearchLevel[]` (present only when asked:
  the server's documented rule); the cache and `loadEntryBases` use it and the casts are gone.
- **`starter.ts`, `StarterSetBody.wordCount`** (TS fixed). `StarterSetBody` extended `StarterSetInfo`, so it
  required `wordCount`; `GET /api/starter-sets/{id}` does not send it, as `starter/README.md` documents (`{id,
  language, name, license, attribution, humanReviewed, entries}`), and no caller reads it from a set. The server
  follows its contract; `StarterSetBody` is now `Omit<StarterSetInfo, 'wordCount'>` plus `entries`.

Not disagreements, left as they are (the type is looser than the answer, and the fixture tests pin the answer):
optional members the server always sends — `SearchHit.glosses` and `levels`; `Entry.forms`, `senseGroups`,
`characters`; `Scheme.packId`, `version`, `license`, `attribution`, `notice` (its comment already says the server
always sends `packId`); the `flags` of a lookup result's forms and readings; `AuthSettings.mfaEnforcedEffective` and
`commonPasswords`, `SmtpSettings.usersDependOnMail`, `InviteDto.group` (older servers); `StarterSetEntry.reading`,
`StarterEntry.gloss`, `FrequencyPack.notice` and `local`. Several are optional on purpose (an answer cached or sent by
an older server); tightening them is a question for the generated types (#458). Members the server sends and the web
does not read (`updatedAt` and `deletedAt` of entry bases, sentences, schemes and levels; a level's `schemeId`) are
named in the web tests as unread, per `types.ts`.

Also noted, consistent with the documented contract: a reading sent in an overlay reads back `plain: ""`
(`overlays/README.md`); an anonymous caller of an administrator route gets 403 `forbidden`, not 401
(`auth/README.md`).

## Result

All 19 modules have a fixture compared with a live handler (`server/internal/api/contract_dictionary_test.go`; each
test also checks that it compares every route member of its fixture) and a web test that decodes it through the
module (`apps/web/src/lib/api/<module>.contract.test.ts`, with `lib/testing/contract.ts`). Contract 157.

