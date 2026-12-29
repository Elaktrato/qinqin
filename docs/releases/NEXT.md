# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.15.0's are in
[`v0.15.0.md`](v0.15.0.md).

## Fixes

- Home shows its course card at once after the server restarts: every course is now filled in the background at
  start, where the first visitor waited up to 8 seconds (Korean) with no course and no start offer on Home.
- Chinese words no longer get a wrong reading from HanDeDict lines its editors marked for deletion (大学 showed
  "tài xué" in word maps, with "*** löschen (X)" as a German meaning). Re-import HanDeDict to drop them.
- Smaller wording fixes: "Words that go together" no longer shows a German example in every language; Study all with
  empty decks points to the ready-made decks; a feature switched off by Setup no longer says you switched it off;
  Setup's reading goal is "Reading and grammar"; the journal hides the review limit when there is no Review.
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
