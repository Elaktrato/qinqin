# #731: the Android app updates itself from GitHub releases (2026-12-20)

Issue #731 holds the owner's decisions (2026-12-20): the phone asks GitHub, the check is on by default with a switch to
turn it off; the app downloads the release's APK, checks it and Android asks the person to install it. This file is the
build plan and the rulings made while building. Branch `feature/731-android-self-update`.

## 1. Shape

- **Native: a plugin `QinqinUpdate`** in its own source folder (`apps/android/android/app/src/updater/`: Java and a
  manifest with `REQUEST_INSTALL_PACKAGES` and the install-status receiver). Gradle adds that folder only while the
  updater is on (`-PqinqinUpdater=off` leaves it out: no class, no permission, no receiver, for a store build).
  MainActivity registers the plugin when its class exists.
- **The pure rules are plain Java** (no `android.*`): the version comparison (`SemVer`, the server's
  `update/semver.go`), a bounded JSON reader, the release parser (asset names, hosts, sizes), the `.sha256` file, the
  host rule for downloads and redirects, the signer verdict and the once-a-day schedule. Unit tests with fixtures,
  hostile ones included (oversized, missing assets, wrong hosts), as Java test resources.
- **The web app shows it** (record 0010: no native screens): `lib/native/appUpdate.ts` is the door; the notice is one
  banner of `NoticeBanners` ("Version X is ready", the notes as plain text, **Update** and **Later**); Settings → About
  gets the line and the switch "Check for app updates" (only in the app with the updater).
- **Emulator suite `update`** (in the PR's `core` job): a fake release endpoint on the host, a second debug-signed APK
  with a higher version, one re-signed with another key; the notice, the checked download, Android's install prompt;
  a wrong SHA-256 and a wrong certificate refused; the switch off sends nothing.
- **Docs:** `docs/wiki/Android.md` (updates, privacy), record 0010, `docs/contracts/version/README.md` (the asset
  names), the release checklist, `docs/releases/NEXT.md`.

## 2. Rulings

### 2026-12-20

1. **The web app starts the check, the shell decides.** The page calls `QinqinUpdate.check()` when it starts, when it
   comes back to the front and when it goes online; the shell sends the request only when the switch is on, the
   updater is active, the phone has a connection and the last request is 24 hours old. A server whose web app predates
   #731 never calls it, so such an app sends nothing (it could not show the notice either). Never in the background.
2. **"At most once a day" counts every request sent**, answered or not: a failed check waits for the next day too.
   A clock set back (the last request "in the future") makes the check due again.
3. **Who checks at all.** Only a build whose installed signing certificate is the project's release certificate
   (`apps/android/release-fingerprint.txt`, built in as a constant): the owner's release APKs. A debug build, and a
   build anyone signs with their own key, never checks (Android would refuse that key's update anyway). The emulator's
   test build is the one exception: a debuggable build given `-PqinqinUpdateTestFeed=<origin>` asks that origin instead
   of GitHub and compares the download with its own (debug) certificate. The release build type's value is always
   empty whatever the property says, and the shell ignores it in a build that is not debuggable.
4. **What is accepted.** The request is `GET https://api.github.com/repos/Elaktrato/qinqin/releases/latest`
   (no pre-releases), with the user agent `qinqin-android-update-check`, `Accept: application/vnd.github+json`, no
   cookie, no version, no id. At most 1 MiB is read. A release counts when it is not a draft or pre-release, its tag is
   a semantic version without a pre-release part, newer than the installed `versionName` (the server's comparison), and
   it has exactly one `qinqin-<version>.apk` (at most 100 MiB) and one `qinqin-<version>.apk.sha256` (at most 1 KiB),
   each at `https://github.com/Elaktrato/qinqin/releases/download/<tag>/<name>`. Notes are kept as plain text, at most
   16 KiB like the server's; the release page link must be on `https://github.com/Elaktrato/qinqin/releases/`.
5. **Downloads.** Only `https://github.com` for the asset address, then at most three redirects, each `https://` to
   `objects.githubusercontent.com` or `release-assets.githubusercontent.com` (GitHub's release-asset hosts). The APK is
   written to the app's private cache (`cache/updates/`), hashed while it is written, stopped when it grows past the
   size GitHub named, and kept only when the size and the SHA-256 match the `.sha256` file.
6. **Before Android is asked**, the downloaded APK must have the app's package name, the release's `versionName`, a
   higher `versionCode` than the installed app, and exactly the installed app's signing certificates
   (`getPackageArchiveInfo` with `GET_SIGNING_CERTIFICATES`; `GET_SIGNATURES` on Android 8.x), which for a release build
   are the pinned fingerprint. An APK whose certificates cannot be read is refused.
7. **The file goes as soon as Android has it.** The checked APK is copied into a `PackageInstaller` session (hashed
   again on the way in; a different hash abandons the session) and deleted before the session is committed; any failure
   deletes it too, and every start empties `cache/updates/`. If the person cancels Android's prompt, **Update**
   downloads again.
8. **"Install unknown apps".** The first time, the notice says that Android needs qinqin to be allowed to install
   updates and its button opens that setting for qinqin; back in the app, the button installs.
9. **The notice.** One banner of `NoticeBanners` (its place: after maintenance and the web app's own update, before
   the social notices). It shows the notes' first 280 characters, cut at a line end, as plain text; the full notes are
   on the release page (About links it). **Later** hides it until a newer version; nothing else nags (no modal, no
   badge, no system notification). Every failure says what went wrong in one line and links the release page.
10. **No bridge feature, no contract bump.** The web app finds the plugin with `Capacitor.isPluginAvailable`; an older
    shell or a store build has none and nothing shows. The asset names are documented in
    `docs/contracts/version/README.md`; no server answer changes, so `ContractVersion` stays. The release-JSON
    fixtures are Java test resources: the contracts guard reads only Go and web tests.
11. **The switch** is stored on the phone (the shell's private preferences), not synced: it is about this phone.
12. **No cookie, either way.** java.net hands the WebView's cookies to every request of the process through the default
    CookieHandler (Capacitor's); the emulator suite's first run caught the server's session cookie going to the fake
    feed on the same host name. The updater's requests go through a wrapper of the default handler that sends and
    keeps no cookie on the updater's threads and leaves every other request alone (`Fetch.NoCookies`, FetchTest).
13. **A size that differs from the release's** is reported as the checksum failure ("did not match its checksum"): to
    the person both mean the file is not the release's, and the release page is linked.

