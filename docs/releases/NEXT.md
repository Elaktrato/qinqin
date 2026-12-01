# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut.

## Upgrading

(nothing yet)

## New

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
- **Storage overview** (#310): Settings → Admin → Storage shows where the disk space goes: the total and free space,
  each category (database, packs, imported dictionaries, download packages, books and texts, journal photos, profile
  pictures, AI audio, backups before a restore, cache, temporary files), the database by table group, each person and
  each pack, the largest items and files of deleted accounts. Sizes and counts only, never a file's content or name.
  Measured on request in the background and kept for 10 minutes. Actions: clear one person's AI audio, remove older
  pre-restore copies (each person's newest stays). New admin routes under `/api/admin/storage` (contract 75).
