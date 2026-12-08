# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.11.0's are in
[`v0.11.0.md`](v0.11.0.md).

## Upgrading

(nothing yet)

## Fixed

- Short action labels such as "Change" (変更) no longer break onto two lines beside a long title on a phone; the title
  wraps instead (Progress → Characters, the Graded readers list). A phone-width check now catches a
  wrapped action label in English, German and Japanese (#489).
- The step names on a course path no longer split inside a word ("Gramma / tik"): a name may be wider than its step,
  centred under it, breaks between words and is hyphenated in the interface language when a word still does not fit
  (#489).
