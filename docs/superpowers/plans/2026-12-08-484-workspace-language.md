# #484: a workspace's interface language set to English stays Japanese

Issue: on an Android phone (owner, 2026-12-08), in the Chinese workspace, Settings → Workspaces → 表示言語 set to
English and saved (言語を保存); the interface stayed Japanese.

## Analysis (the whole path)

- **The save works.** `WorkspaceLanguageSettings` PUTs `{settings: {interfaceLanguage: 'en'}}`
  (`/api/workspaces/{id}`, a merge; the server checks `changeLanguage` only when the language changes and answers the
  workspace with its settings), the store replaces the current workspace with the answer, and
  `mirrorWorkspaceLanguage` writes `qq.interfaceLanguage.workspace.<id>` = `en`. The root layout's language effect sees
  the new setting and, wanted (`en`) ≠ running (`ja`), sets the marker `qq.interfaceLanguage.reloaded` and reloads.
- **The start after the reload loses it.** `routes/+layout.ts` decided "signed in" by `localStorage['qinqin.token']`.
  Since #377 a session is a cookie plus `qinqin.sessionKey`, and `setSessionKey` removes `qinqin.token`: every start of
  a cookie session was read as signed out, so `startupLanguage` ignored both mirrors and installed the browser's
  language (the phone: Japanese). The layout then wanted `en` again, but this start was the one the language reload
  caused (marker present): no second reload. The page stays Japanese, and every later start opens Japanese (one silent
  reload per start when the marker was gone). The same hit the account's own language (Settings → Account) whenever
  it differed from the browser's, and a workspace switch into another language.
- **Why tests missed it.** The load tests and the layout tests set the legacy `qinqin.token`; the e2e ran in an
  English browser with an English account, where the browser's language is the wanted one.
- **The marker can go stale** (flagged by #444): it was taken by the first `followInterfaceLanguage` of a start; a
  start after a language reload whose workspace list never loaded (offline) left it in sessionStorage, and a later
  start in that tab skipped a needed reload.
- **Checked, not the cause:** the #444 boot retry (a failed start reloads; it neither sets nor reads the marker); the
  Android shell loads the server's app in a WebView with no `server.url` override, and the service worker serves
  navigations network-first, so a deployed fix reaches the phone on its next start; the de/ja projects (a fresh
  account's mirrors resolve to the browser's language, as before).

## Tasks

1. Tests first, seen red: `routes/layoutLanguageSave.dom.test.ts` (the sequence with a cookie session: start, save,
   reload, later start; ja ↔ zh workspace switches; the stale marker), two cases in `layoutLoadWorkspace.dom.test.ts`
   (a cookie session starts in the workspace's and the account's mirror), and two e2e cases in
   `workspace-language.spec.ts` on a phone in Japanese with an account in Japanese.
2. `+layout.ts`: signed in = `getToken() !== null` (the session key, or a legacy token).
3. `interfaceLanguage.ts`: `beginStart` (called by the load once the catalogue is installed) moves the marker from
   sessionStorage into the page load; the first follow of that start uses it up.
4. Release note (NEXT.md, Fixed).

Rulings
- Ruling: "signed in" at start is `getToken()` from lib/api/client.ts, not another key list in the layout — one place
  knows where a session lives, so a later storage change cannot split them again — cost if wrong: none found; the
  client reads the same keys with the same blocked-storage handling.
- Ruling: the marker is taken at start, after the catalogue loaded, not at the first follow — a start that never
  follows cannot leave it behind, and a start that fails before (the boot retry) still hands it to the start that
  replaces it — cost if wrong: a page whose load ran but which never follows treats nothing as reloaded (no loop: the
  next start has no marker and the guard of the follow still requires the next start to pick the wanted language).
- Ruling: no change to the save (it already reloads through the layout) — the save and the reload were right; the
  start read the wrong session — cost if wrong: none for the reported sequence (e2e covers it).

## Local follow-up

- Not verified on the owner's Android phone (no device here): the e2e reproduces the exact sequence in Chromium at
  phone size with a Japanese browser and account.

## Execution record

- Red first: the three new DOM cases (`expected 'xx' to be 'en'` after the reload, and no reload after the stale
  marker), the two load cases, and both e2e cases (after 言語を保存 the page reloaded and stayed Japanese:
  `ワークスペース：中国語`; after a switch into the English workspace, the same).
- Green after the fix: the DOM and load cases; e2e `workspace-language` (3), `first-sign-in`, `boot-retry` in chromium:
  8 passed; the chromium-de and chromium-ja projects (phone-width, group-permissions): 70 passed.
- The start flag is module state like the catalogue's own language: allowed in the state-model lint with its reason.
- Gates: svelte-check 0 errors; vitest 1203 files, 21565 tests, 0 failed after the allowlist line (the lint was the
  one failure before it), no unhandled errors; go: gofmt and vet clean, go test only the two known `internal/ai`
  environment failures; schemadoc --check, gen-api-docs --check, check-sources clean; scripts 456 passed, 4 skipped.

## CI follow-up: group-permissions in chromium-de (build run 48074820470)

- The failure: the server administrator's first page (Server admin → Roles) ran in German; the test's `page.goto` to
  Groups right after it started a page in English, which stayed English (no reload in 10 s), so the German heading
  `Berechtigungen` was never there. The trace shows the second page's `<html lang="en" dir="ltr">` set by the root
  layout's load, i.e. its start language came from the mirrors, which only this branch reads for a cookie session.
  It passed in chromium-ja in the same run and never failed on develop.
- The gap: a page that decides on a language reload sets the marker and calls `location.reload()`; when another
  navigation replaces that reload (here the test's `page.goto`; for a person, a link or an address opened at that
  moment), the marker survives in sessionStorage and the next page's load took it as "this start is the reload". That
  page then never reloaded into its language, even though the mirrors the aborted reload had written made it start in
  another one. On develop the start ignored the mirrors (signed out at load), so the same leftover marker did no harm.
- Fix: `beginStart` counts the marker only when the page load is a reload (Navigation Timing `type === 'reload'`; a
  language reload always is one); a page reached another way drops it. A browser that cannot tell keeps the old guard.
  The loop bound is unchanged: every start a language reload causes is a reload and still sees its marker.
- Tests: `interfaceLanguage.reload.test.ts` (beginStart with a reload, another navigation, an unknown type;
  `pageLoadIsReload`) and a layout case in `layoutLanguageSave.dom.test.ts` (a reload that never ran, then another
  page in the mirrored language reloads once); both red on the old `beginStart`.
- Not established: why the first page wanted English (the account follows the browser, de-DE; a fresh admin has no
  workspace setting). The leftover marker is what kept the page in the wrong language; the fix restores the
  self-correction develop had.
