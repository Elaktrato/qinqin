# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut.

## Upgrading

- Migration 065 adds the search index of the learners' own texts (#308). The first start after the upgrade indexes
  every journal entry, library book, note and own sentence in the background; the database grows by about three to
  five times the indexed text.

## New

- **Japanese vertical text (縦書き)** (#150): a Japanese book can be read top to bottom, right to left, as one column
  that scrolls sideways; Display → **Writing direction**, remembered per book. An epub that declares vertical opens
  that way. Up to two digits stand upright (縦中横); lookup, ruby, highlights, bookmarks, the reading position and read
  aloud work as before. Chinese books are unchanged (contract 72).

- **Wiktionary converter** (#202, maintainers): `server/tools/wiktionary` turns kaikki.org extracts of English
  Wiktionary into packs: the character origins for #230 (`han-origins-wiktionary`, CC BY-SA 4.0, generated once the
  owner pins the Chinese extract) and, for local use, a dictionary from any language. The origin record is contract 74.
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
- **Health checks** (#309): `qinqin doctor` on the server and Settings → Admin → Health check the database (integrity,
  dangling rows, migrations, the write-ahead log), the packs (manifests, licence files, audio and font files, leftover
  rows), the download packages (current and intact), the search index, the settings (`QINQIN_SECRET` able to decrypt
  what is stored, email, web push, the public URL and the reverse proxy headers), the disk, the last server backup and
  the bundled packs (missing ones, with the `qinqin seed` hint, and their pinned checksums). Each finding has a level,
  one line and its fix; `--fix` and the page's buttons apply the safe repairs (checkpoint, rebuild download packages,
  rebuild the search index), never deleting user data. `--json` for scripts; exit code 1 on a problem. New admin
  routes `GET /api/admin/health`, `POST /api/admin/health/repair` (contract 74).
- **Storage overview** (#310): Settings → Admin → Storage shows where the disk space goes: the total and free space,
  each category (database, packs, imported dictionaries, download packages, books and texts, journal photos, profile
  pictures, AI audio, backups before a restore, cache, temporary files), the database by table group, each person and
  each pack, the largest items and files of deleted accounts. Sizes and counts only, never a file's content or name.
  Measured on request in the background and kept for 10 minutes. Actions: clear one person's AI audio, remove older
  pre-restore copies (each person's newest stays). New admin routes under `/api/admin/storage` (contract 75).
- **Search your own texts** (#308): the search page also finds the query in your journal, books and imported texts,
  notes and own sentences, inside words too, by kana, romaji or pinyin and in every form of a Japanese verb; results
  open at their place (the reader at the paragraph). Contract 70.
