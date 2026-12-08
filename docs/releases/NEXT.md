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
- **Home and course page polish.** The course widget's first line no longer touches its heading's rule; the activity
  widget's type tabs no longer show a scrollbar on a desktop (a click brings a cut-off tab into view); the course
  page's "Find your place" link lines up with the text around it; a course section named after its level says it
  once ("≈ N5", not "≈ N5 · ≈ N5"); the course page's koi swim in their own band at the end of the page instead of
  behind its text; and a level deck whose words are all in your decks makes Study this level the main button and
  says so.

## Upgrading

(nothing yet)

## Changes

- **Home: edit the home page where it is (#493).** **Edit home page**, at the end of Home, switches it into an edit
  mode in place, like a dashboard editor; **Done** leaves it. Every change saves as you make it, and a removed widget
  comes with a short **Undo**. On a wide screen each widget keeps its content under a bar with a drag handle, Move
  up, Move down and × (remove), and a side panel lists the widgets that are not shown (drag one into the grid at a
  place, or **Add** puts it at the end) with a second tab for the **Bottom bar**. On a phone the widgets become
  compact cards (press and hold, or the handle, to drag), **Add widget** opens a sheet of the hidden ones, and the
  **Bottom bar** section follows. Remove, Move up, Move down and Add are buttons, so nothing needs a drag; focus stays
  on the button used, every change is announced, and nothing animates with reduced motion. The Activity widget's
  heatmap layout is chosen on its card. **Settings → Home and navigation is gone**: `/settings?tab=layout` and
  `?tab=home` open Home in edit mode (`#bottom-bar` at the bottom bar), Appearance has an **Edit home page** row, and
  the bottom bar's **Edit the bar** goes there too. Your stored layout and bar stay as they were (the same
  `home-layout` and `nav-layout` rows; no contract change). Edit mode reads your layout fresh as it opens (and when
  you come back to the tab), so a change made on another device is never overwritten by an old copy; **Done** waits
  for a save that is under way and stays open, with **Retry**, if it failed. See
  [Editing the home page](https://github.com/Elaktrato/qinqin/wiki/Finding-your-way#editing-the-home-page).
- Home: the activity widget's types are one row you swipe sideways instead of four wrapped rows; a soft
  fade at the edge shows there is more, and the arrow keys move between them. Other long tab rows (packs, the mistake
  notebook, the admin filters, the script modes, Community and more) scroll the same way, with the selected tab kept
  in view.
  The Flashcards widget no longer has its own Study button: Study all at the top of Home and on the Study place
  (Study in the bottom bar) opens the same sheet. (#487)
## Fixed
- **Courses: no empty listening lesson** (#488). The first unit of the bundled Chinese and Japanese courses ("Sounds
  and tones", "The sounds of Japanese") had only a listening lesson and no words, so it opened on "There is nothing to
  practise in this unit yet". A part with nothing to practise is no longer served or shown, and without a voice for
  the language listening lessons are left out of the path and its counts, with one line on the course page saying
  they appear once a voice is set up (Settings → Sound and speaking). Units still complete without them. Contract 160.
- Short action labels such as "Change" (変更) no longer break onto two lines beside a long title on a phone; the title
  wraps instead (Progress → Characters, the Graded readers list). A phone-width check now catches a
  wrapped action label in English, German and Japanese (#489).
- The step names on a course path no longer split inside a word ("Gramma / tik"): a name may be wider than its step,
  centred under it, breaks between words and is hyphenated in the interface language when a word still does not fit
  (#489).
- Sources: the pack tables read in the content column. Pack names have the same size as the other cells, a licence
  such as "CC BY-SA 4.0" or "Unicode License v3" keeps to one line, and long attributions (URLs included) wrap
  instead of being cut off, with every credit in full. Your corrections page now has its intro under the title, above
  the list or the empty state, and the grammar page's tab title is in the interface language ("Grammatik · qinqin").
## Changes

- **Grammar list:** each lesson row is stacked — the pattern, its meaning under it, then the quieter "same point as" note —
  so every row starts at the same edge on a phone. A check at the end of the row marks the lessons you have finished
  (a practice run, not just opening the lesson); screen readers hear it as "Done". (#491)
- A workspace's interface language now shows as soon as it is saved, and the account's language on every start:
  since the session moved to a cookie, each start was read as signed out and opened in the browser's language, so
  Settings → Workspaces → Interface language (and the account's) stayed in the phone's language after saving (#484).
