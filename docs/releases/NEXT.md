# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.11.0's are in
[`v0.11.0.md`](v0.11.0.md).

## Fixed

- **Android: bottom buttons under the navigation bar (#483).** On a phone that draws the app edge to edge (the
  Android app, and a phone browser or the installed app), the course player's Continue button and the other bars
  pinned to the bottom of a view (the study session's answer buttons, lesson and practice docks, action bars, the
  read-aloud bar) now stay above the phone's own navigation bar, with gesture or 3-button navigation. At the top,
  a scrolled page no longer shows through the status bar under the clock.

## Upgrading

(nothing yet)

## Fixed

- **Courses: no empty listening lesson** (#488). The first unit of the bundled Chinese and Japanese courses ("Sounds
  and tones", "The sounds of Japanese") had only a listening lesson and no words, so it opened on "There is nothing to
  practise in this unit yet". A part with nothing to practise is no longer served or shown, and without a voice for
  the language listening lessons are left out of the path and its counts, with one line on the course page saying
  they appear once a voice is set up (Settings → Sound and speaking). Units still complete without them. Contract 160.
- Home no longer waits for the server every time the app opens: the app and Home show at once from what the device
  saved last time for your sign-in (account, workspaces, features, study data and history) and refresh behind it;
  the installed app also opens its pages without asking the network first. On a slow phone connection Home appears
  in a fraction of the time it took before (#485).
