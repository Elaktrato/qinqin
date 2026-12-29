# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.15.0's are in
[`v0.15.0.md`](v0.15.0.md).

## Fixes

- An entry's example sentences show the translations in your interface language first: a French learner reading
  English saw the German translations of maison's examples, because the German sentence pack was installed first.
  The same held for every language with sentence packs in two languages (German, Russian, Portuguese, Spanish,
  Italian, English and more).
- Setup's "Find my level" now starts the placement test by itself and goes on to Home when it is answered; Home no
  longer asks again whether you want to find your level. With "Nothing" picked, the result says nothing is marked
  instead of "everything is already marked".
- A course's grammar lesson names its grammar point on its start page ("The four nasal vowels: an/en, in/ain/un, on")
  instead of only "The grammar point".
- Setup's "Use AI features" switch shows only when you have an AI key, like every other AI feature.
- **Accessibility of the v0.15 screens**: a screen reader names each card on the courses overview by everything it
  shows, so a spoken command that names the course's line or "Continue" finds it; the practice exam's question
  screens have a page title for screen readers; on a 320 px wide screen the Sayings page and the exam's Back and Next
  buttons no longer make the page scroll sideways.

## Upgrading

(nothing yet)

## What's new

### Settings are easier to find your way through

- **Search settings** at the top of Settings finds a screen by its name or by what it holds (`pinyin`, `vacation`,
  `dark mode`, `backup`).
- Every row in the Settings list, and the rows under Study and Reading aids, has a line saying what its screen holds.
- **Language** is its own screen under App: the interface language for all workspaces and, below it, the one for the
  workspace you are in (they were under Account and Workspaces).
- Study starts with its own screens (What you already know, Scheduling, Time off, More study options, Daily goals);
  the daily limits say what they do in one line, and the time zone picker opens only on **Change time zone**.
- Fields, labels and headings look different from each other across the app: a field is a filled box with an edge
  all round, its label is in the text colour above it, and section headings are larger, bolder and in sentence case.
