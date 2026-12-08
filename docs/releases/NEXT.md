# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.11.0's are in
[`v0.11.0.md`](v0.11.0.md).

## Fixed

- **Android: bottom buttons under the navigation bar (#483).** On a phone that draws the app edge to edge (the
  Android app, and a phone browser or the installed app), the course player's Continue button and the other bars
  pinned to the bottom of a view (the study session's answer buttons, lesson and practice docks, action bars, the
  read-aloud bar) now stay above the phone's own navigation bar, with gesture or 3-button navigation. At the top,
  a scrolled page no longer shows through the status bar under the clock.
- **Grammar practice ended on a bare "500 Internal Error" (#490).** A grammar lesson practice (and a grammar review)
  that ended on word-order exercises could break as it moved on, and the page showed SvelteKit's "500 / Internal
  Error" instead of the result. It now reaches the result. When a page does break, the app shows its own page,
  "Something went wrong on this page", with Reload and a link Home, and the server log gets one line naming the
  page's route and the error (no address, no account, nothing you were studying); see
  [Troubleshooting](https://github.com/Elaktrato/qinqin/wiki/Troubleshooting).

## Upgrading

(nothing yet)
