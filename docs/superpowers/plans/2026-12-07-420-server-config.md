# #420 — one server config struct and a smaller serve() (2026-12-07)

Issue #420 (v0.11.0, after the run, first of #420 → #417 → #419 → #418 → #455). Branch `maint/420-server-config` from
`develop` at `afde4975`. No contract, no migration, no route, response, stored data, variable, default or log message
changes: a refactor. Milestone plan §3 row #420 and §4 step 8.

**Goal:** `serve` reads the environment once, into one checked `config.Config` (`server/internal/config`), and hands
the packages values. `serve()` becomes a short list of wiring steps. No `os.Getenv` or `os.LookupEnv` below
`cmd/qinqin`: not in `doctor` (the health page passed `os.Getenv` at request time), not in `journal/ocr.go`
(`TESSDATA_PREFIX`), and the `FromEnv(getenv)` helpers of `auth`, `maintenance` and `update` take values instead.

## Inputs read

- Issue #420 (no comments); milestone plan §3 row #420, §4 step 8.
- `server/cmd/qinqin/main.go` (`serve`, 270 lines), every `*_env.go` and its test, `seed.go` (`defaultPacks`),
  `autoseed.go`, `doctor.go`, `adduser.go`, `recover.go`, `secret.go`, `maintenance.go`, `backup_decrypt.go`.
- `internal/auth/password_policy.go`, `internal/maintenance/maintenance.go`, `internal/update/provider.go`,
  `internal/doctor/{doctor,settings,postquantum}.go`, `internal/api/handlers_admin_{health,dashboard}.go`,
  `internal/journal/ocr.go`.
- The configuration reference: `docs/wiki/Admin-environment-variables.md` (stack, server, image and command-line
  tables), `deploy_env_test.go` (the server table reaches `docker-compose.yml`).

## Rulings

- Ruling: the package is `server/internal/config`; `config.Load(getenv, readFile)` returns `Config` or the first
  start-up error, checked in today's order (`QINQIN_TRUSTED_PROXIES`, `QINQIN_EXTENSION_ORIGINS`,
  `QINQIN_COMMON_PASSWORDS_FILE`, `QINQIN_PUBLIC_URL`, `QINQIN_MAINTENANCE` and its message, `QINQIN_METRICS_*`) with
  today's messages. Everything else that is wrong today is logged and ignored, and stays so: a lenient section keeps
  its notes (`Warnings`) and the wiring step that logs them today logs them, so the start-up log keeps its lines and
  their order — cost if wrong: none (only the lines' origin moves).
- Ruling: the two informational lines between those checks (`password policy: common-password list with N entries`,
  `maintenance: on (QINQIN_MAINTENANCE) …`) are logged after `Load` succeeds. A start that fails on a later check no
  longer prints them first — cost if wrong: a failing start's log loses an info line, never a warning or an error.
- Ruling: what depends on the database or the data directory stays where it runs today, on config values: the
  bootstrap administrator's checks (only while no user exists), `QINQIN_BACKUP_LOCAL_DIR` (must lie outside the data
  directory), the update provider's resolution (its problems are a status on Server admin → Updates, not a start
  failure; the default agent directory is `<data>/updates`). `Load` never adds a rejection.
- Ruling: each variable keeps its own reading of booleans: `1`/`true` for the `*_ALLOW_PRIVATE` switches read by
  serve, `1`/`true`/`yes`/`on` for `QINQIN_UPDATE_ALLOW_PRIVATE` (update's own rule), `0`/`false`/`off` turning
  `QINQIN_AUTO_SEED` off. The update provider's variables stay one raw group (`update.ProviderSettings`) that
  `update.NewProviderConfig` resolves, so its rules live in one place.
- Ruling: `doctor` gets `doctor.Settings` (the raw `QINQIN_SECRET`, `QINQIN_SECRET_PREVIOUS`, `QINQIN_PUBLIC_URL` and
  `QINQIN_SMTP_ALLOW_PRIVATE`), read once: by `config.Load` for the health page (`api.WithDoctorSettings`) and by
  `config.LoadDoctor` for `qinqin doctor`, which must keep running on values serve would refuse. Raw, because the
  doctor reports a bad `QINQIN_SECRET_PREVIOUS` even when `QINQIN_SECRET` is missing, which serve's parse skips.
- Ruling: `QINQIN_DATA`, `QINQIN_PACKS` (every command's defaults), `QINQIN_PASSWORD` and `QINQIN_BACKUP_PASSPHRASE`
  (single commands) stay read in `cmd/qinqin`, which is allowed to read the environment; `serve` reads the pack roots
  once at its start instead of at each of its five uses.
- Ruling: `TESSDATA_PREFIX` (third party) is read by `config.Load` and handed to `journal.DetectTesseract`; the child
  still gets it when set, as before. `HTTP(S)_PROXY`/`NO_PROXY` stay with Go's `net/http` (`ProxyFromEnvironment`),
  which is the standard library, not our code.
- Ruling: the reference test lists every `QINQIN_*` name the server's non-test Go code names as a whole string and
  checks it against `config.Reference` and the wiki (name, table, default); the defaults test loads an empty
  environment and compares each server variable's effective value with the default the reference (and the wiki)
  states. Test-only switches (`QINQIN_REAL_DATA_TESTS`, the benchmarks) are read only in `_test.go` files and are out
  of scope.
- Ruling: the guard test parses every non-test Go file under `server/internal` and fails on a call to `os.Getenv`,
  `os.LookupEnv` or `os.Environ`. Allow-list: `_test.go` files only (they read test switches such as
  `UPDATE_ROUTES_FIXTURE`; they never run in a server). `internal/config` itself needs no exception: it takes a getenv
  function.

## Tasks (one area per commit; gate: `go vet` and `go test` of `./cmd/qinqin ./internal/config` and the touched
packages after each)

1. **This plan.**
2. **Start-up checks** into `config.Load`: trusted proxies, extension origins, the common-password list
   (`auth.CommonPasswordsFromEnv` goes; `config.CommonPasswords` serves `adduser` and `recover`), the public URL,
   maintenance (`maintenance.FromEnv` → `maintenance.ParseForced`), metrics (the parser and its test move from
   `metrics_env.go`). `serve` gains its first step, `loadServeConfig`.
3. **Secrets and the services**: secrets (`secretsFromEnv` → `config.LoadSecrets`, also for `qinqin secret`), AI,
   mail, off-site backups, the import and sign-in guards, the token lifetimes; the builders in `cmd/qinqin` take values
   and log what they log today. `serve` gains `startServices`.
4. **First start, OCR and updates**: the bootstrap administrator, `QINQIN_AUTO_SEED`, `QINQIN_TESSERACT` and
   `TESSDATA_PREFIX` (`journal.DetectTesseract` takes it), the update provider (`update.ProviderFromEnv` →
   `update.NewProviderConfig`), `QINQIN_UPDATE_TOKEN`, `QINQIN_IMAGE`, `QINQIN_VAPID_SUBJECT`. `serve` gains
   `firstStart` and `installBundled`.
5. **Doctor**: `doctor.Settings` replaces `Env.Getenv` (and its `os.Getenv` fallback); the health and dashboard
   handlers use the settings serve handed to the API.
6. **The HTTP step**: the `api.With*` options built in `apiOptions` (one per line), listening, metrics and the
   shutdown in their own functions; `serve` reads as its steps.
7. **Tests**: the reference test (every `QINQIN_*` variable against `config.Reference` and the wiki, names and
   defaults) and the guard test (no environment reads under `server/internal`).
8. **Full gates.**

## How each step is verified

- The existing tests of each moved piece keep their cases and assertions; only the call that builds the value changes
  (an env map through `config.Load` instead of a getenv into the helper). The serve tests (`shutdown_test.go`,
  `metrics_env_test.go`, `bootstrap_env_test.go`, `serve_lemma_test.go`) drive `serve` through `t.Setenv` unchanged.
- The contracts, the authz matrix and the route pins (`go test ./internal/api`) are unchanged; no fixture is
  regenerated.
- Playwright, e2e and the screenshot suite are not run locally (owner's rule); CI runs them.

## Execution record

- Built as planned, one area per commit; each step's gate (`go vet`, `go test` of `./cmd/qinqin`,
  `./internal/config` and the touched packages, `-race` for `cmd/qinqin` after the HTTP step) green before the next.
- The reference and guard tests were seen failing on a planted `os.Getenv("QINQIN_FOO")` under `internal/` and on a
  wrong default in `config.Reference`, then passed.
- `internal/atrest`'s no-secrets-in-logs scan reads arguments of calls named `logf`; the lenient sections keep their
  lines through a `logf` closure so the scan still sees them, and its allow-list entry for `auth.MaxTokenDays` moved
  with the line.
- New tests: `TestHealthReadsTheHandedSettings` (api), `TestTesseractGetsTessdataPrefix` (journal),
  `TestCommandVariableDefaults` (cmd), the config package's tests. Moved tests keep their cases: the metrics parser,
  the secrets parse and the common-password list now run in `internal/config`.
- A `go build` in `server/` wrote binaries that slipped into a commit; they were filtered out of the unpushed branch before the push, and `.gitignore` now names both build outputs.
