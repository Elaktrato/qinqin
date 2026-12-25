# Version, native bridge and release check (#154)

Design: `docs/superpowers/specs/2026-11-25-version-check-design.md`.

Fixtures:

- `version.json` — the answers of `GET /api/version` (Go: `api/handlers_version_test.go`).
- `bridge-compat.json` — `bridgeCompatibility(serverBridge, shellBridge)` (web: `lib/api/version.test.ts`).
- `update-check.json` — the release check: how the installed version stands against the latest one, the state
  names, and the shape of `GET /api/admin/update` (Go: `update/check_test.go`, `api/handlers_version_test.go`).

## `GET /api/version`

Public, `Cache-Control: no-store`. Signed out (no session, or a restricted one): `{app, contract, bridge}`. `app`
is always `"qinqin"` (the "this is qinqin" signal for a shell's first-run screen), `contract` and `bridge` below. A
full session adds `version` (the release without its `v`, or `dev`), `commit` and `buildDate` (the commit's date,
RFC 3339 UTC; both may be empty). The release is kept from signed-out visitors so that a stranger cannot look up
which known bugs a server has (contract 210); a client that checks an address reads `app` and `bridge`, never
`version`.
CORS only for the Android app origin (`QINQIN_APP_ORIGINS`, contract 185, `docs/contracts/app-origin/`): the shell checks it natively with the bundled web app's origin (`http://s<hash>.localhost`) as `Origin` and reads `Access-Control-Allow-Origin` to decide whether a plain-http server can serve the bundled web app; no other origin gets CORS.

## Contract version

`contract` is an integer, `api.ContractVersion`. It goes up by one in the same change that adds a
`CHANGELOG.md` entry a client must follow (a route, a changed answer, a retired fixture). The newest entry that
bumps it has `(contract N)` in its heading; `TestContractVersionMatchesTheChangelog` compares it with the
constant. Entries from before #154 count as contract 0. A shell may warn when the server's is lower than the
one it was built against; it does not refuse a server for it.

## Bridge

`bridge = {level, features}` is what this server's web app can use from a native shell. `level` goes up when
the web app starts to rely on a shell behaviour an older shell lacks; `features` names the optional pieces the
web app uses when the shell has them (`secure-storage`, `tts`, `share`, `files`, `status-bar`, `keep-awake`, `haptics`,
`local-notifications`, `print`). A server lists a feature when its web app uses it if the shell has it; a shell lists what
it implements (the Android shell: every feature named above except `secure-storage`, each by a plugin of its own, see the wiki's Android page). Today: `{level: 1, features: ["files", "haptics", "keep-awake", "local-notifications", "print", "share", "status-bar", "tts"]}`. `bridge-compat.json` is the rule: `shellOutdated`
(level below the server's, or features missing, sorted), `serverOutdated` (level above), else `ok`;
`shellOutdated` wins. A missing feature is a warning: the web app also runs in a browser, which has none.

Who uses the rule: the Android shell's first-run screen (`apps/android/src/firstrun/verify.ts`) compares the
server's bridge with `SHELL_BRIDGE` and warns before opening the app. That screen is a separate bundle in the
APK and cannot import the web app, so the rule is written twice; `bridge-compat.json` pins both copies. The web
app's `lib/api/version.ts` (`bridgeCompatibility`) is the reference implementation of the same rule; its
`getVersion` feeds Settings → About and the wait after an in-app update, both signed in.

## Administrator routes

`GET /api/admin/update` (installed build, settings, check; contacts GitHub only when the cache is stale),
`PATCH /api/admin/update/settings {enabled?, prereleases?}`, `POST /api/admin/update/check` ("check now", at most
one request per 30 s). All answer `{installed, settings, check}` (`update-check.json` `answer`), `no-store`.
`check.state` is `disabled`, `unchecked`, `ok` or `error` (`check.error`: `offline`, `rate_limited`,
`bad_response`; `check.stale` is true when `check.latest` is the last good answer). Release notes are plain
text, at most 16 KiB.

## Android release assets (#731)

The Android app updates itself from the project's GitHub releases (`apps/android/android/app/src/updater/`,
`docs/wiki/Android.md` "App updates"), so the release's asset names are a contract between the release flow
(`apps/android/scripts/release-local.sh`, `docs/release-checklist.md`) and every installed app:

- The release the app asks for is `GET https://api.github.com/repos/Elaktrato/qinqin/releases/latest` (GitHub never
  answers a draft or a pre-release there). Its `tag_name` is exactly `v<version>`, `<version>` a semantic version
  without a pre-release part. A hyphenated tag is a pre-release and never reaches phones; so is any release marked as one.
- Two assets, each `state: "uploaded"`, named exactly `qinqin-<version>.apk` (1 byte to 100 MiB) and
  `qinqin-<version>.apk.sha256` (1 byte to 1 KiB, `sha256sum` format: 64 hex digits, optionally two spaces and the
  APK's name), each at `https://github.com/Elaktrato/qinqin/releases/download/v<version>/<name>`. Another asset with
  either name makes the release unreadable to the app; other assets are ignored.
- The APK's package name is the installed app's, its `versionName` is `<version>`, its `versionCode` above the
  installed one, and it is signed with the certificate pinned in `apps/android/release-fingerprint.txt`.
- The release notes (`body`) are shown as plain text, the first 16 KiB at most.

No server answer depends on it: `ContractVersion` does not change for it. The app's tests hold these rules on
fixtures of their own (`apps/android/android/app/src/testUpdater/resources/update/`).
