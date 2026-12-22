# Release checklist

Two parts: the **server and image** (browser walk-through) and the **Android APK** (sideloaded). Tags are cut from
`main` after a `release/<version>` branch ([Development](wiki/Development.md#branches-and-releases)); pushing a
`v*` tag builds the image and creates the GitHub Release as a **draft**. The APK is **not** built in CI: the owner
builds and signs it on their own machine with `apps/android/scripts/release-local.sh`, uploads it to the draft and
publishes. The keystore never leaves that machine and no Android signing secret exists in GitHub. The one signing
secret GitHub holds is Mozilla's, for the Firefox add-on (below, "Firefox signing"). Never put a keystore, a password
or a secret value in the repository, an issue or a pull request.

## The owner flow in short

1. Bump and changelog on the `release/<version>` branch (below), merge to `main`, tag `vX.Y.Z` and push the tag.
2. Wait for the `build` workflow: the image is pushed and the **draft** GitHub Release exists (the `release` job),
   with the browser add-on's `qinqin-addon-chromium-<version>.zip`, `qinqin-addon-firefox-<version>.zip` and their
   `SHA256SUMS` attached ([Browser add-on](wiki/Browser-Add-on.md)), and the image's SBOMs
   `qinqin-<tag>-image.spdx.json` and `qinqin-<tag>-image.cdx.json` (#327). The image job scans the image with Trivy
   before it pushes; a red scan means a HIGH or CRITICAL finding with a fix: update, or accept it in
   `.github/vulnerability-exceptions.json` with a reason and a review date, then re-run.
   (No draft, for example on a fork? Create it by hand: `gh release create <tag> --draft --verify-tag --title
   "qinqin <tag>" --notes-file docs/releases/<tag>.md`.)
3. Locally: `git fetch --tags && git checkout <tag>`, then
   `apps/android/scripts/release-local.sh <tag>` (see "Building the APK locally").
4. Smoke-test the APK on a phone (below).
5. Upload with the command the script prints: `gh release upload <tag> dist/qinqin-<version>.apk
   dist/qinqin-<version>.apk.sha256 --clobber`.
6. Check the draft (image tag, APK, `.sha256`, notes with the signing fingerprint) and **publish** it
   (`gh release edit <tag> --draft=false`, or the button; a hyphenated tag stays a pre-release).
   Do not publish before the APK is attached: a public release without its APK is what the draft avoids.
   **Installed apps update from it** (#731): once published as the latest release, every app with "Check for app
   updates" on offers it within a day. Both files must be attached under exactly these names
   (`qinqin-<version>.apk`, `qinqin-<version>.apk.sha256`), or the app ignores the release. A release that should not
   reach phones is published as a **pre-release** (GitHub's "Set as a pre-release"); the app only ever takes the
   latest full release. The rules are in [`contracts/version`](contracts/version/README.md#android-release-assets-731).
7. Publishing starts the `addon-sign` workflow (#754): Mozilla signs the Firefox add-on (unlisted) and the release
   gets `qinqin-addon-firefox-<version>.xpi`, `updates.json` and a `SHA256SUMS` with the `.xpi`'s line. Firefox
   installs of the add-on update themselves from it within a day. Pre-releases are never signed. Without the two
   secrets (below) the job only says so, and the release keeps its unsigned zip.

## Owner-only prerequisites (before the first APK release)

Full steps: [`docs/superpowers/plans/2026-11-25-android-release-apk.md`](superpowers/plans/2026-11-25-android-release-apk.md).

- [ ] **Package id and app name** chosen and set in `apps/android/identity.json` (`appId`, `appName`). The file
  still holds a placeholder (`io.github.elaktrato.qinqin`, `qinqin`). The id can never change once an APK is
  installed anywhere: a different id is a different app.
- [ ] **Signing keystore** created once, offline, **outside the repository** (`keytool -genkeypair -v -keystore
  qinqin-release.jks -alias qinqin -keyalg RSA -keysize 4096 -validity 10000`), with a backup and the passwords in a
  password manager. A lost keystore means no more updates for installed phones. It stays on your machine: nothing
  is uploaded to GitHub (no secrets, no environment, no repository variable for it).
- [ ] **Toolchain** on the release machine: Node 26, a JDK 17 or newer (the project uses 21; `JAVA_HOME`), the
  Android SDK with platform 35 and build-tools (`ANDROID_HOME`), `git`, and the `gh` CLI logged in for the upload.
  The script stops with a clear message when one is missing.
- [ ] **Signing fingerprint** (the script prints the SHA-256 of the certificate): after the **first** release commit
  it, as one line, to `apps/android/release-fingerprint.txt` (public; `#` comment lines are allowed). From then on
  the script refuses to produce an APK signed with any other key. Until the file exists the script only warns.

## Firefox signing (once, before the first signed add-on)

Firefox keeps an add-on installed, and updates it, only when Mozilla signed it. The `addon-sign` workflow has
addons.mozilla.org (AMO) sign the release's Firefox add-on as **unlisted**: it is not public on AMO, it is only
signed, and the release hosts it (docs/superpowers/plans/2026-12-20-754-addon-updates.md).

- [ ] Sign in to [addons.mozilla.org](https://addons.mozilla.org) with the project's Firefox account (create one if
  needed) and accept the developer agreement (Tools → Submit a New Add-on asks for it the first time).
- [ ] Open [Manage API Keys](https://addons.mozilla.org/developers/addon/api/key/) and **Generate new credentials**.
  The page shows a **JWT issuer** (`user:12345:67`) and a **JWT secret** (shown once; generate new ones if lost).
- [ ] In the repository: Settings → Secrets and variables → Actions → **New repository secret**, twice:
  `AMO_JWT_ISSUER` (the JWT issuer) and `AMO_JWT_SECRET` (the JWT secret). Nothing else: no environment, no
  variable. Only the signing step of `.github/workflows/addon-sign.yml` reads them; pull requests never get them.
- [ ] The first signed release registers the add-on id `lookup-addon@qinqin` on AMO under that account. The id never
  changes: Firefox updates an installed add-on only from the same id. Keep the account; a new account cannot sign
  this id.
- [ ] If AMO's reviewers ever ask for the source of a signed version, it is the tag's repository and
  `node scripts/build-extension.mjs --version <version>` (docs/wiki/Browser-Add-on.md, "Building it yourself").
- [ ] To sign a release published before the secrets existed: Actions → `addon-sign` → its run → **Re-run jobs**.

## Building the APK locally

```sh
export JAVA_HOME=/path/to/jdk-21 ANDROID_HOME=/path/to/android-sdk
export QINQIN_KEYSTORE_FILE=$HOME/keys/qinqin-release.jks QINQIN_KEY_ALIAS=qinqin
# the two passwords are asked for (no echo) unless QINQIN_KEYSTORE_PASSWORD / QINQIN_KEY_PASSWORD are set
git checkout v0.7.0
apps/android/scripts/release-local.sh v0.7.0
```

It validates the tag (`version-code.mjs`), requires a clean tree at the tag commit (`QINQIN_ALLOW_OFF_TAG=1`
overrides, with a loud warning), prepares `apps/web` (`npm ci` and `svelte-kit sync`: the Android tests and the
first-run build import its sources, and its `tsconfig.json` extends the generated `$app/tsconfig`, which a fresh
checkout lacks; both outputs are gitignored), then runs `npm ci`, `npm test` and `npm run sync` in `apps/android`,
all with no signing input in the environment, then Gradle `assembleRelease` with the version from the tag. It verifies with `apksigner` (v2 signature
verified, signer SHA-256 printed, debug certificate refused), compares the certificate with
`apps/android/release-fingerprint.txt`, checks versionCode and versionName with `aapt2`, writes
`dist/qinqin-<version>.apk` and `dist/qinqin-<version>.apk.sha256` (`dist/` is not committed) and prints the upload
command. The release build is shrunk by R8, so it also keeps `dist/qinqin-<version>-mapping.txt`, which turns a stack
trace from that APK back into class names: keep it with the release, do not upload it. The passwords are never
printed, logged or written to disk; keystore files are gitignored.

## Before tagging

### Version

Set from the tag, nothing to edit: the image version (`build.yml` strips the `v`; the tag must be
`vMAJOR.MINOR.PATCH[-pre]`, else the image job fails) and the APK's `versionName` (the tag without `v`) and
`versionCode` (`apps/android/scripts/version-code.mjs`). The code is `major*1000000 + minor*10000 + patch*100 +
slot`: release 99, `alpha.N` 1-29, `beta.N` 30-59, `rc.N` 60-89, so a pre-release is always below its release.
`node apps/android/scripts/version-code.mjs v0.7.0` prints the pair (`70099`). The local script runs it first and
refuses a pre-release other than exactly `alpha.N`, `beta.N` or `rc.N` (no leading zeros: `rc`, `rc1` and `rc.01`
are refused), and minor or patch above 99. Check the tag with it before pushing it: the image job accepts any
semver tag, so a tag the APK script refuses would still publish an image.

Edited by hand:

- [ ] `docs/releases/<tag>.md` (the GitHub Release text; without it GitHub generates notes) and the matching
  upgrade notes, moved in from `docs/releases/NEXT.md`.
- [ ] `server/internal/api/version.go`: `ContractVersion` (and `BridgeLevel`/`bridgeFeatures` if the web app
  started to use more of the shell), together with `docs/contracts/version/` fixtures and a
  `docs/contracts/CHANGELOG.md` entry; a Go test compares the constant with the newest `(contract N)` heading.
- [ ] Wiki and roadmap statements that name the release (`docs/wiki/Android.md` status line, `docs/ROADMAP.md`).
- Not bumped per release: `apps/android/package.json` `version` (the default of a local build, versionCode 1).

### Changelog and notes

- [ ] Every user-visible change since the last tag is in the release notes; breaking or one-way changes (new
  migrations, new environment variables, removed routes) are under "Upgrading", read from `git log <last-tag>..` and
  `docs/contracts/CHANGELOG.md`.
- [ ] The notes say what was verified only by hand (see the checklists below) and what is not part of the release.

### Shell and server compatibility

The shell is an APK that loads **the user's server**, so any installed shell meets any server version. Decide per
release, using `GET /api/version` (`contract`, `bridge.level`, `bridge.features`) and
`docs/contracts/version/bridge-compat.json`:

- **Server bridge level above the shell's, or the server lists a feature the shell lacks:** the shell's first-run
  screen warns that the app is outdated (`shellOutdated`, with the missing features named). Ship a new APK in the
  same release, and say in the notes that the app must be updated.
- **Shell level above the server's:** `serverOutdated`, a warning to update the server.
- **A feature is optional** (the web app also runs in a browser): a missing one is a warning, not a break. A level bump
  is for the web app starting to need a shell behaviour an older shell lacks: avoid it, or ship the new APK with it.
- **Contract version** (`contract`): bumped when a client must follow a new `CHANGELOG.md` entry. The shell never
  reads it: its compatibility check compares only the bridge (`level` and `features`,
  `apps/android/src/firstrun/verify.ts`, the rule of `bridge-compat.json`). Since the app is the server's own web
  app, a new server brings its own UI to an old APK; only a change of the native bridge needs a new APK.
- [ ] Walk the cases: new server with the previous APK (warning at most, app opens), new APK with the previous server
  (the same), and the new pair.

### Server and image

- [ ] CI green on the release branch (`go test`, web tests, `e2e`, the emulator jobs if the shell changed).
- [ ] The browser walk-through below.

## Smoke test of the APK on a clean device

On a phone (or emulator) with **no earlier qinqin install** and a server reachable over https, with a test account:

- [ ] Install the locally built, signed APK (`dist/qinqin-<version>.apk`, before uploading it; `adb install` or copy
  it over);
  Android asks for "Install unknown apps" once.
- [ ] First start: the server address screen. A wrong address, a non-qinqin address and a plain-http address on the
  public internet are refused with a clear message; the real address shows the server version and opens the app.
- [ ] Sign in, study a few cards, grade (haptics), speak a word with the device voice, share a word out and share a
  text in, take or choose a photo, save a backup through the save screen. See [Android](wiki/Android.md#phone-features).
- [ ] Offline: with the server stopped or flight mode on, force-stop and reopen the app; decks open, a session is
  graded, and the reviews reach the server once it is back ([Android](wiki/Android.md#offline)). Over plain http there
  is no offline start; that is documented, not a defect.
- [ ] Reminders: turn them on (Settings, Notifications), allow the permission, **Send a test**
  ([Reminders](wiki/Reminders.md)).
- [ ] Change server (account menu or the launcher shortcut) returns to the first screen.
- [ ] App update (#731), after publishing: a phone with the **previous** release installed shows "Version <version> is
  ready" within a day of the app's start, **Update** downloads it and
  Android's install screen appears; after installing, Settings, About and licences shows the new version. With
  **Check for app updates** off no request is made (see [Android](wiki/Android.md#app-updates)).
- [ ] The hand checklists, on a physical phone: [`android-pages.md`](superpowers/checklists/android-pages.md) (both
  themes) and [`android-ime.md`](superpowers/checklists/android-ime.md) (real keyboards and handwriting). CI cannot
  verify these; the writing pad on touch and real keyboards rest on them.

## Verify the artifacts

The script has already done these checks; repeat them on the downloaded release files if you want a second look.
With the APK and its `.sha256` in one folder:

```sh
sha256sum --check qinqin-<version>.apk.sha256        # qinqin-<version>.apk: OK
apksigner verify --verbose --print-certs qinqin-<version>.apk   # Android SDK build-tools
aapt2 dump badging qinqin-<version>.apk | grep '^package:'      # versionCode / versionName from the tag
```

- [ ] `sha256sum` says OK. The checksum file sits beside the APK, so it proves integrity, not origin.
- [ ] `apksigner` verifies, and the SHA-256 certificate digest equals `apps/android/release-fingerprint.txt`. It
  must not be "Android Debug", and it must be the same on every release.
- [ ] `package` shows the owner's package id, `versionName` is the tag without `v`, `versionCode` is the
  `version-code.mjs` value. (The script already fails a build where these differ.)
- [ ] The release lists the image tag, the APK and the `.sha256`, the two add-on zips and `SHA256SUMS`, and the two
  image SBOMs; a tag with a hyphen is a pre-release.
- [ ] After publishing: the `addon-sign` run is green and the release has `qinqin-addon-firefox-<version>.xpi` and
  `updates.json`; `curl -sL https://github.com/Elaktrato/qinqin/releases/latest/download/updates.json` names the new
  version. In Firefox, about:addons → the add-on → **Check for updates** installs it on a profile with the previous
  signed version.
- [ ] The image's cosign signature verifies for the tag's digest with the release identity (#450,
  [Verifying the image](wiki/Admin-hardening.md#verifying-the-image)); on the first signed release (v0.11.0) also
  `cosign verify-attestation --type spdxjson` with the same options.
- [ ] The `security` workflow is green on the tagged commit, and no entry in `.github/vulnerability-exceptions.json`
  is close to its review date.
- [ ] **The signing fingerprint is in the release notes** (the first Android release: from the script's output;
  later ones: `release-fingerprint.txt`) and **the DRAFT banner is removed** from `docs/releases/<tag>.md` before the
  tag is pushed.

### Smoke-testing before the final tag

The APK is built after the tag, from the tag, and the release stays a draft until you publish it, so the smoke test
happens between building and uploading (flow above). To try a whole release first, push an `-rc.N` tag (for example
`v0.7.0-rc.1`: same key, a pre-release with a lower versionCode than the final release), build and test that APK,
then tag the final version. A flawed build of a final tag is fixed by building again from the same tag and uploading
with `--clobber`, as long as nobody has downloaded it; otherwise ship a new patch tag.

## Updating an installed APK

Install the new APK over the old one: the server address and local data stay. Android accepts it only when the
**signing certificate is the same** and the **versionCode is higher**. So: always release from the same keystore; a
debug or dry-run build never updates a release install (uninstall it first); any later tag has a higher code by
construction (`rc` below its release). Check on a phone that has the previous release installed before announcing.

## Rollback

- **APK:** Android refuses to install a lower versionCode over an installed app. Either uninstall first (this deletes
  the app's local data: the saved server address, offline decks and any reviews not yet sent; sign in again and the
  server restores the rest), or ship the old code again as a new tag with a **higher** versionCode (for example a
  patch release), which updates in place. Prefer the second. Withdraw a bad release by marking the GitHub Release as
  a pre-release or deleting it; an installed copy is not affected.
- **Server:** migrations are one-way and **downgrading is not supported** ([Upgrading](wiki/Admin-upgrading.md)): going
  back needs the backup taken before the upgrade. A restored older server has a lower contract and bridge, so check
  the compatibility rules above against the APKs in use: an APK ahead of the server warns (`serverOutdated`), it does
  not stop working.

## Browser walk-through (server and image)

CI proves the embed is servable and the stroke data is reachable
(`scripts/smoke-embed.sh`) and drives the main flows in Chromium (the `e2e`
job), but it does not look at pixels. Before tagging a
release, run the built image or `go run ./cmd/qinqin serve` with a fresh build
and walk through this in a real browser (desktop Chrome or Firefox, plus one
phone-width window):

1. Sign in; the home page loads without console errors.
2. Open a character entry (for example 好). The stroke diagram appears; **Play**
   draws the strokes in order and stops; **Loop** repeats until switched off;
   a character with many strokes (for example 趣) animates to the end.
3. Open a Japanese kanji entry: the stroke diagram and readings render.
4. The heatmap widget on the home page renders cells for the last weeks and
   shows a value on hover or focus.
5. Reload a deep link (for example `/entry/5`): the page loads, not a 404.
6. Sources page lists the packs; each licence text link
   (`/ARPHICPL.TXT`, `/OPENCC-JS-LICENSE.TXT`, `/FIGTREE-OFL.TXT`) opens.
7. A hard reload after the previous release picks up the new UI (index is
   `no-store`; hashed assets are cached for a year).

## What the browser suite already covers

The `e2e` CI job (`apps/web/e2e`, [Development](wiki/Development.md#browser-end-to-end-tests)) drives
Chromium through signing in, a study session (grade changes, mixed card types), the reader popup, offline
study and its sync, and the phone bottom bar. It does not look at pixels, stroke animations, the heatmap or
licence texts, and runs no other browser, so the walk-through above stays; the wiki page lists everything the
suite leaves to a person.
