# #754: the browser add-on gets new versions from GitHub releases (2026-12-20)

Issue #754 holds the owner's decisions (2026-12-20): **Chromium (Chrome, Edge) gets a notice only**, on by default
with a switch on the options page; **Firefox is signed as unlisted on addons.mozilla.org** when a release is
published, with a self-hosted update manifest, so Firefox updates the add-on itself. The Android equivalent is #731
(built in parallel); the wording and the rules follow it where they meet. Branch `feature/754-addon-updates`.

## 1. Shape

- **The rules are pure web code** in `apps/web/src/lib/features/reader/addon/update.ts`: the version comparison (the
  server's `update/semver.go`, held to `docs/contracts/version/update-check.json` `relation`), the bounded release
  parser, the once-a-day rule, the notice, and whether a build updates itself. `updateCheck.ts` sends the one
  request; `toolbarIcon.ts` paints the badge.
- **The background** (`apps/extension/src/background.ts`) checks when it starts and when a page asks it for its
  settings, at most once a day, never in a build that updates itself (Firefox's manifest names an `update_url`).
- **The toolbar panel and the options page** show one line, "Version X is available.", the two update steps, the
  release page and **Later**; the options page has the switch "Check for add-on updates" (Chromium only).
- **Firefox:** the manifest gets `browser_specific_settings.gecko.update_url`. A new workflow,
  `.github/workflows/addon-sign.yml`, runs when a release is published (not a pre-release), signs the release's
  Firefox add-on with `web-ext sign --channel=unlisted` and attaches the signed `.xpi` and `updates.json`.
  `scripts/addon-update-manifest.mjs` checks the signed file and writes the manifest.
- **Tests:** unit tests for each rule (hostile release answers among them), the background with a fake browser, the
  panel and options page in the DOM, the update manifest and the signed-file check, the workflow rules in
  `scripts/workflows.test.mjs`, and screenshot baselines of the panel and the options page with the notice, Day and
  Night.
- **Docs:** `docs/wiki/Browser-Add-on.md`, `docs/release-checklist.md` (the owner's one-time AMO step and the two
  secrets), `docs/releases/NEXT.md`, LICENSING.md (web-ext as a CI-only tool).

## 2. Rulings

### 2026-12-20

1. **The update manifest's address is a release asset behind `releases/latest/download/`:**
   `https://github.com/Elaktrato/qinqin/releases/latest/download/updates.json`. Checked in Firefox's source
   (`toolkit/mozapps/extensions/internal/AddonUpdateChecker.sys.mjs` and `toolkit/modules/CertUtils.sys.mjs`, main,
   2026-12-20; extensionworkshop.com is not reachable from here): the manifest is fetched with an XHR that follows
   redirects (`BadCertHandler.asyncOnChannelRedirect` lets every redirect through, checking only that the old
   channel's certificate chains to a built-in root where Firefox asks for that), and its content type is ignored
   (`overrideMimeType("text/plain")`, then `JSON.parse`). GitHub answers that address with a redirect to the newest
   published, non-pre-release release's asset, so no branch needs a bot commit, a draft or a pre-release never
   reaches Firefox, and the manifest moves only when the owner publishes. The raw.githubusercontent.com branch file
   was the other candidate; it needs a workflow that pushes to a branch (a write token on a ref) and gains nothing.
   While a just-published release has no `updates.json` yet (the signing job runs for a few minutes, or failed),
   Firefox's check fails quietly and tries again on its next round.
2. **The manifest's form** (the same source, `parseJSONManifest`): `{"addons": {"<gecko id>": {"updates": [{"version",
   "update_link", "update_hash": "sha256:<hex>", "applications": {"gecko": {"strict_min_version": "128.0"}}}]}}}`.
   The link is the release's own asset (`releases/download/v<version>/qinqin-addon-firefox-<version>.xpi`), https, and
   the hash is always given. One entry: the newest version.
3. **Signing runs in its own workflow, on `release: released`, never in `build.yml`.** `build.yml` runs on pull
   requests, and the repository's rule (`secretProblems` in `scripts/workflows.test.mjs`) keeps every secret but
   `GITHUB_TOKEN` out of such a workflow; loosening it is not allowed. `released` fires when a release is published
   and when a pre-release becomes a release; the job also refuses any ref that is not a `v*` tag and any
   pre-release. The AMO secrets are in the env of the one signing step only, read by web-ext from
   `WEB_EXT_API_KEY`/`WEB_EXT_API_SECRET` (not the command line), never echoed. Without them the step says so as a
   notice and in the job summary and ends green: the release keeps its unsigned zip.
4. **Pre-releases are never signed.** AMO keeps every version number it signed, and a pre-release's manifest version
   is its numbers only (`0.9.0-rc.1` → `0.9.0`): signing a release candidate would use up the release's number.
5. **web-ext from its own lockfile** (`scripts/addon-sign/`, a dev dependency, `npm ci --ignore-scripts`, covered by
   Dependabot and the security workflow's npm checks), pinned to 10.9.0 (17 days old; 10.10.0 is 9 days old). It is
   Mozilla's tool and the issue names it; a hand-written AMO client would be smaller but cannot be tried here.
   `winreg` (a Windows-only dependency of web-ext's Firefox runner, never used by `sign`) is overridden to 1.2.5,
   whose licence is declared as BSD-2-Clause; 0.0.12 says only "BSD" and ships no licence text.
6. **The signed file is checked before it is published:** a zip whose `manifest.json` has the add-on's gecko id and
   the release's version and that carries Mozilla's signature (`META-INF/mozilla.rsa` or `META-INF/cose.sig`). Its
   SHA-256 goes into `updates.json` and as a line into the release's `SHA256SUMS`. A rerun for a release that already
   has its `.xpi` does not sign again (AMO would refuse the same version): it rewrites `updates.json` from that file.
7. **No new permission.** The check is a CORS request to `api.github.com`, which answers
   `Access-Control-Allow-Origin: *`; an extension page or worker needs no host permission for it. No `alarms`
   permission either: the background checks when it starts (browser start, install, and every wake) and when a page
   asks for its settings, which a browser in use does many times a day; "at most once a day" is kept in
   `storage.local`.
8. **What counts, as #731:** `GET https://api.github.com/repos/Elaktrato/qinqin/releases/latest` (no pre-releases),
   `Accept: application/vnd.github+json`, no credentials, no referrer, no cookie, no version, no per-person id (the
   browser adds its user agent and the `Origin`, the Chromium add-on's address, the same for everyone). At most 1 MiB is
   read. A release counts when it is no draft and no pre-release, and its tag is `v` and a semantic version without a
   pre-release part; it is newer than the add-on's own version by the server's comparison. The release page is built
   from the tag (`https://github.com/Elaktrato/qinqin/releases/tag/v<version>`), never taken from the answer. Every
   request sent counts for the day, answered or not; a clock set back (the last request "in the future") makes the
   check due. Offline (`navigator.onLine` false), with the switch off, or in a build that updates itself, nothing is
   sent.
9. **Three storage keys,** each with one writer: `updateCheck` (the switch, the options page), `updateStatus`
   (`{checkedAt, latest}`, the background), `updateDismissed` (Later, the panel or the options page). Only a stored
   `false` turns the check off, as the lookups switch.
10. **The notice:** "Version X is available." with the two steps ("Unzip it over the add-on's folder, then press
    Reload on the add-on in chrome://extensions."), **Release page** and **Later**; a dot on the toolbar button's
    badge while it shows. Later hides it until a newer version. The switch off hides it too. Nothing else nags.
11. **Firefox shows no notice and no switch**: a build whose manifest names an `update_url` is updated by Firefox (a
    signed install) or is a temporary development load. Unsigned loads keep working as before.
12. **Strings in en, de and ja** (reviewed); es, hr and zh-Hans show the English until they are translated, as the
    catalogue's rule allows. Two reviewer agents per language, two rounds (records in `docs/i18n/{de,ja}/REVIEW.md`);
    they changed the English too: the steps name the Chromium zip ("Unzip it" had no file), and the privacy line says
    GitHub sees "your IP address and which browser you use" instead of "nothing else is sent". "Later" stays: the
    owner's word, as the Android notice.
13. **An answer never overwrites a newer status.** The checker writes `updateStatus` before it asks and again with the
    answer, but only while the stored `checkedAt` is still its own; a check of another start that ran meanwhile wins.
14. **No test reaches GitHub.** The e2e and screenshot launches map `api.github.com` to nothing
    (`--host-resolver-rules`); a test that wants an answer routes the request (Playwright routes the add-on's service
    worker requests too). The screenshots seed the stored status instead, with the check from now (not due).
15. **Firefox's data consent declaration: `data_collection_permissions: {required: ["websiteContent"]}`.** Mozilla's
    linter (addons-linter in web-ext 10.9.0, `MISSING_DATA_COLLECTION_PERMISSIONS`) says the key is required for every
    new Firefox add-on, so AMO would refuse the first signing without it. The add-on sends the sentence the person
    points at (website content) to the server they chose, which may be run by someone else; nothing else leaves the
    browser in Firefox (no update check there). Firefox 140 and newer show it when the add-on is installed; 128-139
    ignore the key (the linter warns about that, no error). `web-ext lint --self-hosted` on the Firefox build: no
    errors (warnings: the icon sizes, an innerHTML in the bundle, the key's minimum version), and the same lint
    without `--self-hosted` errs only on `update_url`, which AMO allows for unlisted add-ons.
