# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut.

## Upgrading

- The two reading fonts (Atkinson Hyperlegible and OpenDyslexic, about 540 KB) ship as font packs in the image;
  `qinqin serve` installs them at start when they are not installed yet (an administrator's uninstall is kept), so no
  re-seed is needed (#234).

## New

- **Reading settings** (Settings → Appearance → Reading, #234): interface text size (up to 150 %) and study text size
  (up to 200 %) set separately, line, letter and word spacing (letter and word spacing for Latin text only), a font for
  Latin text (**Atkinson Hyperlegible** or **OpenDyslexic**, both SIL OFL, bundled unmodified), high-contrast light and
  dark themes at 7:1 that follow the device's contrast setting, and a **reading ruler** in the reader that marks the line
  you are reading (also in vertical text). Per account, with a live preview (contract 76).

- **Find a character by drawing it** (#70): Search → Draw a character, in any stroke order; results follow every stroke
  and open the entry. Dictation cards can be answered by hand (**Write by hand**). New public route
  `GET /api/stroke-shapes?language=` (contract 68).
- **Translation exercises** (Practice → Translation, Chinese and Japanese workspaces, #307): pick a sentence (a Tatoeba
  example sentence of a word in your cards, credited; a line of a course unit you started; or a sentence your own AI
  writes at a level, marked as AI), translate it into the language you study, and your AI (your own key, Settings → AI)
  marks mistakes and suggestions in the journal's style, explains them in your explanation language and gives model
  translations; ask follow-up questions about each correction. Every exercise counts like a drill answer (heatmap,
  goals, XP, streak); a mistake puts the sentence into the mistake notebook and the **Translation** drill brings it
  back, self-graded against the model translations. Only the sentence, its original and your translation are sent.
