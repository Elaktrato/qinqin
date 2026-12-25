# 0010. Android shell and native bridge

## Status

Accepted

Touched by: #35, #36, #37, #148, #283, #456, #459, #468, #594, #731. A merge from one of these issues that changes what this record names updates the record.

## Context

The owner decided (2026-11-23, `docs/superpowers/specs/2026-11-23-android-shell-design.md`) that the Android app is
the web app in a native shell, not a Kotlin rebuild: every screen and rule exists once. #34 built the shell
(`docs/superpowers/plans/2026-11-25-android-shell.md` has the rulings and the manual checks). The shell must not
leak into the web app's structure (the same build runs in browsers), and the web app must not become a second
UI in native code.

## Decision

- **The shell is a Capacitor project, `apps/android`.** It bundles one small page, the first-run "Server
  address" screen (`apps/android/src/firstrun/`), and loads **the web app from the user's own server**: the
  server's API is reached with relative paths from its own origin, no CORS, and the web app's version is the
  server's. The one exception is a plain-http server on the local network, which gets the copy of the web app
  built into the APK (#456, below). Native code is added only where a WebView falls short, through Capacitor
  plugins.
- **Loading from a runtime address.** Capacitor's `server.url` is a build-time value, so MainActivity
  (`apps/android/android/app/src/main/java/qinqin/shell/MainActivity.java`) builds Capacitor's configuration on every start:
  with a saved server, the server URL is that origin; without one (first run, after Change server, or when the
  saved server failed to load) it is the bundled screen at `http://localhost/first-run/index.html` (Capacitor's
  local server, scheme http, `ShellConfig.java`), which gets the failure kind in its query. The address is kept in private SharedPreferences (`ServerStore.java`) and changed only through
  the shell's own plugin `QinqinShell` (`ShellPlugin.java`), which restarts the activity.
- **The bridge is for one origin.** Capacitor injects its bridge with a document-start script and a message
  listener limited to the allowed origin rules, which here are the server's origin and the bundled screen's;
  `Bridge.launchIntent` sends every navigation to another host to the system browser. No other site gets
  the bridge. A WebView too old for these features (the web message listener and the document-start script) would make
  Capacitor fall back to an interface every frame can reach, so MainActivity refuses to open a remote server there and
  shows the first-run screen ("update Android System WebView"). Even the one origin with the bridge is limited:
  the plugin methods setServer and retry work only while the bundled first-run screen is the page (the server's own
  page cannot repoint the app); clearServer and `setBars` are callable from the server's page.
- **A failed load never shows Chrome's error page for the app's own origin.** `ShellWebViewClient.java` turns a
  main-frame failure of the saved server (no connection, timeout, certificate) into the first-run screen with
  Retry and Change server. When a service worker can serve the app offline, the navigation does not fail, so the
  web app's own offline start (#35) is untouched. The first page of a launch is retried once after a second, whatever
  the error (`LoadFailure.java`), with the WebView hidden meanwhile: on an offline cold start the worker sometimes
  misses the first navigation (Chromium then reports net::ERR_EMPTY_RESPONSE or net::ERR_SOCKET_NOT_CONNECTED: it asked
  the network, not the worker), and the second try is served by it. The emulator driver judges a cold start on the
  page that retry brings, not on the hidden error page before it (#771, `e2e/firstPage.mjs`).
  A saved origin that answers with something that is not qinqin
  (an HTTP error for the first page, or on an online start a native `GET /api/version` re-check, `ServerCheck.java`,
  that is not `"app": "qinqin"`) gets the same screen (`error=notQinqin`); a failure to reach it at all never does.
  A launcher shortcut "Change server" (long-press the icon) forgets the address from outside the web app.
- **Plain-http servers get the web app from the APK (#456, `docs/contracts/app-origin/`).** A plain-http origin is
  no secure context, so the server's own web app there gets no service worker and no offline start. For a saved
  server that is http on a private, non-loopback host (`BundleMode.eligible`), the shell runs the web app built
  into the APK (`apps/android/scripts/build-first-run.mjs` copies the web app's build into `www/` with a meta CSP from
  `apps/web/scripts/android-bundle.mjs`, and writes `www/bundle.json` with the contract it was built against) at
  a name of its own under localhost (`http://s<hash>.localhost`, `BundleMode.hostFor`), a secure context, so each
  server's session, data and outbox stay apart as they did in the server's own origin. That page reaches the server
  cross-origin (`lib/api/origin.ts`, told the
  server by `QinqinShell.bundledServer`) with a bearer session token and no cookie; the server allows the app
  origin by CORS (`QINQIN_APP_ORIGINS`, default `http://*.localhost`). https servers and loopback servers keep the
  server's web app. The native `/api/version` re-check sends that bundled origin as `Origin` and stores whether the
  server allows it and its contract (`ServerCheck.java`, `ServerStore.checked`); a server that refuses the origin
  or is older than the bundle's contract gets its own web app again. The two web apps keep their data in different
  origins, so the mode changes only once the web app of the current mode reported an empty outbox and no file kept only
  on the phone (Reader photos and PDFs, second subtitles, video line clips, kept recordings: never uploaded)
  (`QinqinShell.reportOutbox`, `lib/native/handover.ts`) after a check said OK, or on a server's very first start on an install that never ran a server before #456 (`ServerStore.noteInstall`)
  (`BundleMode.decide`); into the bundled web app on the activity's next start (never under a page in use), out of
  it (the server refuses the origin or is too old) at once, since that page cannot send its outbox anyway. That state is kept per server (`ServerStore.java`, its keys under `bundle|<origin>|`),
  so saving another server and coming back finds it again. The bundled
  page is not the first-run screen: it cannot call setServer or retry.
- **`apps/web/src/lib/native` is the web app's only door to the shell.** Every function does nothing in a
  normal browser (it checks `window.Capacitor.isNativePlatform()`), and nothing else in the web app mentions
  the shell or the global. It imports **no `@capacitor/*` package**: the same build runs in browsers, and the
  shell injects the plugins, which `lib/native/shell.ts` reaches through the injected global with local types.
  It offers: the back-button handler, the system-bar colours, and Change server. The only other mention of the
  shell is the account menu row that calls `canChangeServer()` and `changeServer()`.
- **Back button, in this order:** the innermost open overlay (`lib/ui/dismissStack.ts`: `Dialog`, `Sheet`,
  `Drawer` through `modal.ts`, and an open `Menu` register while open), then an Escape key press offered to
  overlays the stack does not know (a reader popup, the highlight editor), then the browser history, then the
  app goes to the background (`lib/native/back.ts`).
- **No title bar (#283).** The activity starts on the splash theme `AppTheme.NoActionBarLaunch`; the first call of
  `MainActivity.onCreate` is `SplashScreen.installSplashScreen`, which switches to `AppTheme.NoActionBar` before
  `EdgeToEdge.enable` builds the window's decor (a decor built under the launch theme kept a window title with the
  activity label). Every theme of the activity says no title and no action bar in both the AppCompat and the
  framework attributes (`apps/android/src/theme.test.ts`); the emulator job checks the window's view hierarchy
  for a title or action bar and that the WebView starts at or above the bottom of the status bar
  (`apps/android/e2e/chrome.mjs`; a title would add its height below the bar).
- **System bars follow the theme.** The bars are transparent over the page (edge to edge, Android 15+ enforces
  it; MainActivity enables it on older versions); the page paints under them and clears them with
  `env(safe-area-inset-*)`. That holds on Android System WebView 140 and later: Capacitor's built-in SystemBars
  plugin (insets handling `native`, its default from Capacitor 9) passes the insets through to the page only there
  (both of our pages declare `viewport-fit=cover`). On an older WebView, where `env(safe-area-inset-*)` is unreliable (Chromium bug 40699457), it pads the window by the
  system bar insets instead: the WebView starts right under the status bar and the insets the page sees are 0, so
  the same CSS still clears the bars (#283: the API 34 emulator job, Pixel 6 profile at 2.625x,
  put the WebView's top at 128 px, about the height of its status bar). `lib/native/bars.ts` maps the painted `--chrome` colour to the icon style (dark icons
  on a light colour) and sends it, with the colour, to `QinqinShell.setBars`, which sets the colour behind the
  bars (what shows where the WebView does not paint under them) and the icon appearance.
- **Bridge level and features** (`docs/contracts/version/`): the shell knows what it implements (SHELL_BRIDGE in
  `apps/android/src/firstrun/verify.ts`: level 1, features `files`, `haptics`, `keep-awake`, `local-notifications`,
  `print`, `share`, `status-bar`, `tts`; the server lists the features its web app uses when present, the same eight,
  contract 3; `print` since contract 307) and warns on its first-run screen when
  `bridgeCompatibility` against the server's `/api/version` says `shellOutdated` or `serverOutdated`. A server
  never refuses a shell, and the shell never refuses a server. The web app raises the level when it starts to
  rely on a shell behaviour an older shell lacks.
- **Offline and storage stay in the WebView (#35, measured in an emulator, `docs/superpowers/specs/2026-11-23-android-shell-design.md`).**
  The service worker registers over `http://localhost` or https (and, for a plain-http server, in the bundled web app
  at its name under localhost, its script URL naming the API origin) and the app starts offline from its cache; the
  quota is about 60 % of the disk and the web app stores 5 to 20 MB, so there is no native file storage. The session
  token stays in `localStorage` (no Keystore plugin). The manifest declares the network-state permission so the page's
  online and offline events fire. The emulator job (`.github/workflows/android-emulator.yml`) is the only place
  these run.
- **One source of screens.** No screen except the first-run one exists in native code. A feature of the web app
  is a feature of the app.
- **Cleartext.** Android cannot restrict cleartext to address ranges, so the manifest's network security config
  allows it and the shell enforces the rule in code, in two places: the first-run screen (`address.ts`) and the
  native `ServerStore.isAllowedOrigin` (https, or http on a private host: the same rule in Java), which every save and
  every read of the saved address passes. Requests the server's own page makes to other hosts are not restricted by the
  platform.
- **The local network (Android 17, #459).** The shell targets API 37, so it reaches a private host only with the
  ACCESS_LOCAL_NETWORK runtime permission. "Private" is the cleartext rule's `isPrivateHost` on both sides, not a
  second list. Only the first-run screen asks (`QinqinShell.requestLocalNetwork` and `.openAppSettings` refuse a
  server's page); the activity does not open a saved private server while the permission is missing but shows the
  first-run screen with `error=localNetwork`. Below API 37 the shell reports the permission as granted and never asks.

- **Native device features (#36, plan `docs/superpowers/plans/2026-11-25-native-features.md`).** Each is a small own
  Java plugin in `apps/android` (androidx and the Android framework only: no Play Services, no Firebase, no
  community plugin, no new Gradle dependency) behind one module of `lib/native/`, which does nothing in a browser:
  `QinqinSpeech` (the system text-to-speech engine: language availability, speak with a rate, the system voice settings,
  and a word spoken into a WAV in the app's cache directory, returned as base64 and deleted at once, for the model's
  wave in Say it, #519; `speech.ts`),
  `QinqinFiles` (Storage Access Framework save, chunked: `files.ts`), `QinqinShare` (share sheet, and the queue of
  what arrives from outside: shared text, "Look up in qinqin" from the text selection menu through an activity alias,
  a tapped notification's route: `share.ts`, `incoming.ts`), `QinqinPrint` (Android's print service for the page, whose
  dialog saves a PDF too, since the WebView ignores `window.print()`: `print.ts`), `QinqinNotifications` (permission, schedule, replace the
  whole planned set touching only what changed (#594), and cancel with AlarmManager inexact alarms and NotificationCompat, a boot receiver that arms stored ones again:
  `notifications.ts`), and `QinqinShell.keepAwake` and `.vibrate` (`awake.ts`, `haptics.ts`). The camera and the
  photo picker need no plugin: Capacitor's WebView file chooser serves `input[type=file]`, and the manifest does
  **not** declare the camera permission, so the system camera app takes the picture. Things that come in from outside are
  untrusted: cleaned in Java and again in the web app, capped, shown only as a search query or an in-app path, and
  held until the person is signed in and the workspaces are loaded.
- **The home-screen widget and the app shortcuts (#468).** `StudyWidget.java` (an Android widget provider) draws what the web
  app hands over through `QinqinShell.setWidget`: the cards due now, the new cards left today and the streak of the
  current workspace, when they were counted and when the learner's next day starts (`lib/home/phoneWidget.ts`
  computes them from the study cache on start, after a study change or a sync, back in the front, at the day change
  and on a workspace switch; `lib/native/widget.ts` is the door). The shell keeps them in its private preferences
  (`WidgetStore.java`, checked by `WidgetCounts.java`) and never asks the server: no request, no cookie outside the WebView, so
  the widget works offline and over http. From the start of the learner's next day it says "Open to update"
  (`WidgetRender.java` arms an inexact `AlarmManager.setWindow` alarm, RTC, no exact-alarm permission; the provider's
  update period, a reboot and a clock or time zone change redraw it too). The session's end in the web app (signing
  out) and Change server clear them (`QinqinShell.clearWidget`, `ServerStore.forget`). The widget's taps and the
  static app shortcuts (Study, Look up, Add a word) are fixed intent actions on `MainActivity.java` (`ShellActions.java`), each
  mapped to one fixed in-app route and queued like a notification's (`IncomingStore.takeAction`): an action names a
  screen, never a path, because `MainActivity.java` is exported. Look up and Add a word open Search with `?start=lookup`
  or `?start=add`; Search focuses its field and asks `QinqinShell.showKeyboard` to raise the keyboard
  (`lib/search/start`). `QinqinShell.widgetState` and `.pinWidget` serve the emulator suite.
- **The app's own update (#731, plan `docs/superpowers/plans/2026-12-20-731-android-self-update.md`).** A plugin
  `QinqinUpdate` in a source folder of its own (`apps/android/android/app/src/updater/`: the Java, and a manifest with
  the permission REQUEST_INSTALL_PACKAGES and the not-exported install receiver) that Gradle adds to every build type only while the
  updater is on; `-PqinqinUpdater=off` (a store build) leaves the code, the permission and the receiver out, and
  MainActivity registers the plugin by its class name only when it exists. The page (`lib/native/appUpdate.ts`, door;
  `lib/pwa/appUpdate.svelte.ts`, the app context's state) asks it to check on start, on coming back to the front and on
  going online, shows one notice (`lib/banners`) and the About line (`lib/pwa/AppUpdateSection.svelte`); the shell
  decides the rest (`Updater.java`): only a build signed with the pinned release certificate is active, at most one
  `GET https://api.github.com/repos/Elaktrato/qinqin/releases/latest` a day with a fixed user agent and nothing else,
  the answer read with limits (`Json.java`, `Release.java`), downloads only from the project's release-download
  address and GitHub's release-asset hosts (`Feed.java`, `Fetch.java`: redirects checked by hand, at most three),
  the size and SHA-256 of the `.sha256` file, the package, version and signing certificates of the APK
  (`ApkRules.java`, `Signers.java`) before a PackageInstaller session (`Installer.java`), the file deleted once the
  session has it. Versions compare as the server's release check (`SemVer.java`, its tests read
  `docs/contracts/version/update-check.json`). The emulator's test build alone takes `-PqinqinUpdateTestFeed` (a fake
  GitHub of the `update` suite). A server's page may call the plugin: it can ask for a check (still once a day), turn
  the switch, or start an update, which installs nothing but the release GitHub names, checked, after Android's own
  prompt.
- **Browsers keep what they have.** Without the shell, speech is the page's `speechSynthesis`, saving is an anchor
  download, sharing is `navigator.share` or the clipboard, the screen stays on through the Screen Wake Lock API, the
  grading buzz is `navigator.vibrate` on a touch device, and notifications are unsupported.

### Release build and signing (#148)

- The release APK is **built and signed locally by the owner**, not in CI (owner decision, replacing the first
  design of #148, which signed in GitHub Actions). `apps/android/scripts/release-local.sh vX.Y.Z` does it; a `v*` tag
  in `build.yml` publishes the image and the `release` job creates the GitHub release as a **draft**. The owner
  uploads `qinqin-<version>.apk` and `qinqin-<version>.apk.sha256` (`sha256sum` format) with `gh release upload`
  and publishes it. The keystore never leaves the owner's machine and GitHub holds no signing secret, environment
  or variable. Cost: a release depends on one person's machine and there is no reproducible CI artifact.
- versionName is the tag without its `v` (semver, checked like the image job's tag guard). versionCode is
  `major*1000000 + minor*10000 + patch*100 + slot`; slot is 99 for a release and orders `alpha.N` (1-29), `beta.N`
  (30-59) and `rc.N` (60-89) below it. `apps/android/scripts/version-code.mjs` holds the rule and its tests; any
  other pre-release label, or any spelling other than `rc.N`/`alpha.N`/`beta.N` without leading zeros, fails the build. Gradle reads -PqinqinVersionName and -PqinqinVersionCode; a build
  without them (local, debug) is `package.json`'s version with code 1. `package.json`'s `version` is therefore only
  that local default and need not be bumped per release.
- Signing reads four environment variables (QINQIN_KEYSTORE_FILE, QINQIN_KEYSTORE_PASSWORD, QINQIN_KEY_ALIAS,
  QINQIN_KEY_PASSWORD) and applies only when all four are set; `build.gradle` never names a key or a path. The
  script takes them from the environment (passwords: prompted with no echo when unset), keeps them in shell
  variables that are not exported, and hands them to the Gradle process alone: `npm ci`, `npm test` and `npm run
  sync` run before, with no signing input. Passwords are never printed, logged or written to disk, and a keystore
  inside the repository is refused (`*.jks` and `*.keystore` are gitignored as well).
- The script requires a clean tree at the tag commit, validates the tag with `version-code.mjs`, runs `npm run sync`
  before Gradle, then checks the APK: `apksigner verify` must report a verified v2 signature and a signer
  certificate digest (a release build without signing input is unsigned, so this fails), a debug certificate is
  refused, and the version is read back with `aapt2 dump badging`. The parsing and the fingerprint comparison are
  in `apps/android/scripts/release-checks.mjs` with tests. The same certificate is required for every release: the
  public file `apps/android/release-fingerprint.txt`, committed by the owner after the first release, pins it and a
  different certificate fails the script; while the file is absent the script prints the fingerprint and warns.
- Extension point: an Android App Bundle for Play (Gradle bundle task, same signing config) is not built; add it as a
  second Gradle task in `release-local.sh` and a second release asset when a Play listing is decided.
- The keystore is the identity of the app: Android refuses an update signed with another key. The owner keeps an
  offline copy of the keystore and its passwords; losing them means a new package id.

## Consequences

- A web app release reaches every phone with no app release; an old shell with a new server is told so.
- A native piece is a new plugin plus one function in `lib/native`; the rest of the web app stays unaware.
- The service worker (offline) needs a secure context, so a plain-http server gets the bundled web app, whose
  version is the APK's: an app update is needed for its web changes, and a server older than the bundle's contract
  falls back to its own web app (no offline start).
- The package id is a placeholder (`apps/android/identity.json`) the owner must confirm before the first release.
- The server needs no change; a Content-Security-Policy added later does not block the bridge (it is injected by
  the WebView, not by the page) but must allow what the web app itself needs.

## Allowed / Not allowed

Allowed:

- `lib/native` reading `window.Capacitor` and calling plugins; a component calling `lib/native`'s functions
  (`canChangeServer`, `changeServer`, `saveFile`, `shareText`, `keepAwake`, ...).
- A new overlay registering with `registerDismissable` when it is not built on `modal`, `Menu`, `Dialog`, `Sheet`
  or `Drawer`.
- Native code in `apps/android` for what a WebView cannot do, as a small own plugin before a community one.
- A new plugin or Gradle dependency only with its licence recorded (FOSS, F-Droid-compatible: no Google Play
  Services, Firebase or proprietary SDK) and its transitive tree checked (`./gradlew :app:dependencies`).

Not allowed:

- Importing `@capacitor/*` anywhere in `apps/web`, or reading `window.Capacitor` outside `lib/native`.
- A screen in native code other than the first-run screen.
- Serving the web app from the APK to an https or loopback server, or giving the bridge to another origin (Capacitor's allowNavigation setting, extra allowed origin rules).
- Behaviour that changes in a browser because of the shell code.

## Enforcement

- `apps/web/src/lib/native/native.dom.test.ts` proves the no-op in a browser, the back order and the bar
  updates in a faked shell; `back.test.ts` and `bars.test.ts` cover the decisions; `apps/web/src/lib/ui/dismissStack.dom.test.ts`
  proves `Dialog`, `Sheet`, `Drawer` and `Menu` register and close innermost first.
- `apps/web/tests/repo/nativeBoundary.test.ts` fails when a file outside `lib/native` mentions `@capacitor/` or the Capacitor global.
- `apps/web/tests/repo/folderRules.test.ts` classifies `lib/native` as a logic folder (no component in it).
- `apps/android/src/firstrun/address.test.ts`, `verify.test.ts` (the bridge rule against
  `docs/contracts/version/bridge-compat.json`), `main.dom.test.ts` and `style.test.ts` (the house-theme colours
  against `apps/web/src/lib/theme/fallback.ts`) cover the first-run screen;
  `apps/android/android/app/src/test/java/qinqin/shell/ServerStoreTest.java` covers the address guard and the cleartext
  rule, `ServerCheckTest.java` the not-qinqin classification, `BundleModeTest.java` the bundled-mode rule and its outbox
  handover, `apps/android/src/bundle.test.ts` the bundled index.html and its CSP, `LoadFailureTest.java` the retry-or-error rule for a
  failed load. The build workflow runs the first-run screen's tests; the
  emulator job runs the Java tests.
- Review: that no allowNavigation or a second server URL is added in MainActivity, and that a new overlay is
  reachable by the back button.

### Testing in the shell (#37)

- **The emulator job is the only place the shell runs** (it needs KVM; there is no Playwright for the shell). The driver
  (`apps/android/e2e/`) uses adb and the WebView's DevTools socket and is split into suites: `shell` (offline and native
  features), `core` (sign in, study with Back, reader lookup, bottom bar, back button), `pages` (every route in Day
  and Night with layout invariants), IME, touch and performance suites, one module each under `e2e/suites/`
  (`drive.mjs` only wires them). The workflow runs them as two matrix jobs, `core` and `extended`, and by hand with a
  `suites` list.
- **Waits, not pauses (#594, as record 0007 for the browser suite):** a step waits for a condition with a deadline
  (`e2e/waits.mjs`): an element, a new document, a DevTools answer, an adb state (a process gone, Google Play
  services restarted), the outbox's IndexedDB records. A pause stays only where nothing can be observed (a negative
  check's observation window, BACK before the page has wired its handler, a composition held open on purpose, Chromium's localStorage commit
  window before a deliberate force-stop, for a write the driver cannot find on disk; a token it wrote is waited for
  in the WebView's LevelDB files instead), with a comment that says why. Before a deliberate force-stop the driver also
  sends the app home and waits for another activity to resume, so that `MainActivity.onPause` has written the session
  cookie.
- **Real input, not synthetic events, where the shell matters:** clicks and keys go through the DevTools `Input`
  domain (trusted events); the system back button is `adb shell input keyevent KEYCODE_BACK`; strokes and taps on the
  pads and the reader are `adb shell input swipe/tap/motionevent`, mapped from CSS pixels to screen pixels by a
  calibration tap. IME composition is simulated with `Input.imeSetComposition`; real keyboards are on the manual
  checklist (`docs/superpowers/checklists/android-ime.md`, `android-pages.md`).
- **Every key handler that acts on Enter ignores IME composition** through one guard, `lib/ui/ime.ts` (`isImeKey`:
  `isComposing`, `keyCode 229`, and the composition window), because Android keyboards report composition differently
  from desktop browsers. A new Enter handler uses it; the jsdom tests of each handler simulate a composition.
- **Performance numbers** are a regression baseline of a software-rendered x86 emulator, not phone numbers; they are
  recorded in `perf.json` of the job summary and in the design doc, and never gate a run.
- **Known gaps, plainly:** the page crawl's "bottom bar covers the end of the page" and "header text
  clipped" heuristics are listed in the summary, not failing. Real keyboards (Gboard Pinyin, Japanese, handwriting)
  and a physical phone stay manual.
- The emulator can lose the app when Google Play services restart on the Google APIs image: the driver waits for it
  to settle and retries idempotent steps after a relaunch.

## Open questions

- Whether plain http for 100.64.0.0/10 (Tailscale and carrier-grade NAT) should count as private. It does not
  today (the secure default); the owner decides.
- Which Android package id the app ships under (`identity.json` is a placeholder) and the app name; the owner also creates the release keystore (kept locally) before the first release (see the plan of #148).
