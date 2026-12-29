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

## Upgrading

(nothing yet)

## What's new

- **Faster grammar and Health pages.** The grammar list is now sent compressed and only once while no grammar pack
  changes (a repeat visit gets "not modified"), and the Sources page no longer downloads every lesson of every
  language. Settings → Admin → Health runs the slow database checks in the background about once a day instead of
  reading the whole database at each visit (12 s with every language installed), says how old they are, and "Check
  again" runs them now.

## Fixes

- **Accessibility of the v0.15 screens**: a screen reader names each card on the courses overview by everything it
  shows, so a spoken command that names the course's line or "Continue" finds it; the practice exam's question
  screens have a page title for screen readers; on a 320 px wide screen the Sayings page and the exam's Back and Next
  buttons no longer make the page scroll sideways.
