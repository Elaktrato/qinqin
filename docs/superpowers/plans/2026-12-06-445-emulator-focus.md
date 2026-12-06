# #445 — Android emulator driver: a field click that waits for the page to hold still (2026-12-06)

Issue #445 (milestone v0.11.0): on #401 (head `8665efba`, job 145947261772) the core emulator suite failed in
"sign in: a wrong password is refused with a sentence, the right one lands on Home" with
`timeout (5000 ms) waiting for the field to be focused`; logcat showed `ImeTracker … onFailed at
PHASE_WM_SHOW_IME_RUNNER`. Branch `fix/v0110-445-emulator-focus` from `origin/feature/v0.11.0` (`8665efba`).
No contract, no migration, no strings.

## What failed (from the job log and the code)

Host and emulator share the runner's clock, so the step's console lines and the logcat lines line up:

| time | source | what |
|---|---|---|
| 31.05 | driver | step starts; `location.assign('/')`, sign out through the account menu |
| 35.036 | IME | `onStartInput WebEditText actionName=NEXT`: **Username** focused by the first click |
| 35.309–35.314 | IME | a new input attached and shown: the **Password** click (the IME process logs its `onStartInput WebPassword` late, at 36.144) |
| 35.464 | WebView | `HIDE_SOFT_INPUT`: focus left the field — the **Sign in** click (`onStartInput inputType=NULL` logged late at 36.236) |
| 36.191 | WM | `onFailed at PHASE_WM_SHOW_IME_RUNNER`: the Password's show request, overtaken by the button taking focus |
| 36.372 | IME | the keyboard (asked for by the Username field) has finished **showing**: the WebView shrinks |
| 36.708–36.709 | IME | the keyboard **hides** again (no editable has focus): the WebView grows back |
| ≈36.8 | driver | the wrong-password alert is read; `focusField(Password)` clicks |
| 41.995 | driver | `FAILED … timeout (5000 ms) waiting for the field to be focused` (5 s after ≈36.9) |

So the failing focus is the **second Password focus, after the wrong-password alert**; no editable got focus after
36.709 (no further `onStartInput`), i.e. the click landed on something that is not a field. It came while the
WebView was being resized twice within 350 ms by a keyboard that showed late and hid at once. The old `click()`
measured the box, slept 120 ms, measured once more and clicked: a resize between the measurement and the moment the
renderer handles the input moves the page under the click. The `ImeTracker` failure itself is a symptom (a show request
overtaken by a focus change), not the cause.

The app does not move focus: a wrong password sets `error`, which renders `<p class="error" role="alert">` under the
password field (announced by screen readers, focus stays where the person left it, on Sign in); nothing re-renders the
form. `document.activeElement` at the timeout is not in the log (the driver did not record it) — the reading above is
from the IME events; the new diagnostic records it next time.

## Rulings

- Ruling: fix it in the driver, not the app — the app keeps focus where the person put it and announces the error with
  `role=alert`, which is right; nothing in the app moved focus — cost if wrong: a later run reports what had focus
  (below) and points at the app.
- Ruling: `click()` waits until the target and the viewport (layout and visual: the keyboard resizes both) are the
  same over three samples 100 ms apart and the target itself is under its centre (the element there is the target, in
  it, or its label), then clicks there; a target that keeps moving in place is clicked after 3 s once it is under the
  point; it never clicks while something else covers it — cost if wrong: about 200 ms more per click; a click whose
  target is covered by design would now time out with the name of what covers it instead of clicking the cover.
- Ruling: no re-click, no retry, no longer timeout — `focusField` keeps its 5 s and one click; when the field does not
  get focus it throws with what has focus, whether the page has focus, whether the field moved since the click (box and
  viewport then and now) and what is under its centre now — cost if wrong: a recurrence still fails, but says why.
- Ruling: the focus check looks the field up afresh each time (`finder`), so a field the page re-rendered still counts;
  it was already so and stays.
- Ruling: the pure parts live in `apps/android/e2e/settle.mjs` with `settle.test.mjs` (vitest, like the driver's other
  tests, run by `apps/android`'s `npm test` in CI) — cost if wrong: none.

## Tasks

1. `settle.mjs`: `SAMPLE(finder)` (page expression), `describeElement` (sent as source), `layoutKey`, `settled`,
   `readyToClick`, `clickFailure`, `focusFailure`; `settle.test.mjs`.
2. `page.mjs`: `click()` samples until `readyToClick`, dispatches at the sampled centre and returns the sample;
   `focusField()` reports on failure; `boxOf` (now unused) removed.

## Local follow-up

- The emulator cannot run in the builder's container: the proof is the Android emulator job on #401 after merge.

## Execution record

- Tests: `settle.test.mjs` 16 tests; mutation check — with `readyToClick` reduced to the old click-at-once, the #401
  keyboard sequence test and the moving-target test fail (2 red), restored green.
- Real Chromium (headless shell 159, a scratch page, not the WebView): a field moving for 700 ms is clicked 225 ms
  after it stopped; under a cover for 800 ms the only mousedown is on the field after the cover went; a field that
  refuses focus fails with `… focus is on body; box …; the field is under its centre`; a covered button fails with
  `div#cover[role=alert] "Wrong username or password." is over its centre`.
