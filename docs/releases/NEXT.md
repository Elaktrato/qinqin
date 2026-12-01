# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut.

## Upgrading

(nothing yet)

## New

- **Vertical Japanese in the journal's photo import** (#152): in a Japanese workspace, tick **Vertical Japanese**
  before **Read offline** to read a page written top to bottom with Tesseract's `jpn_vert` model, which the image now
  ships (3 MB, Apache-2.0, fetched and checksum-checked at build time). `POST /api/journal/transcribe` takes
  `layout: "vertical"`; the capabilities answer gains `ocr.verticalReady`.
- **Find a character by drawing it** (#70): Search → Draw a character, in any stroke order; results follow every stroke
  and open the entry. Dictation cards can be answered by hand (**Write by hand**). New public route
  `GET /api/stroke-shapes?language=` (contract 69).
