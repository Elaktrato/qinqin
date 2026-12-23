# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.14.0's are in
[`v0.14.0.md`](v0.14.0.md).

## Upgrading

(nothing yet)

## New

- **Spanish groundwork (#207).** Search in a Spanish workspace ignores accents: `arbol` finds árbol and `nino` finds
  niño, after the words written exactly as typed (`ano` shows ano first, then año), on the server and in the offline
  dictionary. Typed answers on cards accept a missing accent with a correction unless it spells another word (ano for
  año is wrong). Spanish text is marked as the Spanish of Spain (`es-ES`), the variety the coming Spanish course
  teaches, so a voice from Spain reads it when the device has one; Settings → Audio says when only a Latin American
  voice is there. Project Gutenberg's Spanish books show up in the Reader's sources.

- **Japanese practice exams (#659).** Practice → Practice exams draws a timed N1 exam in the style of the JLPT (full,
  short or one part; no listening) from a new question pack, `ja-exam-n1`. A reading text keeps all its questions on
  one screen. The report estimates the scaled scores and a pass, breaks the results down by question type, explains
  every missed question, offers the tested words as cards and links the grammar lessons to repeat; with an AI key a
  tutor writes what to work on next. Reports can be reopened, compared over time and printed or saved as PDF.
  Administrators can upload exam packs like other packs.
