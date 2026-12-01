# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut.

## Upgrading

- Uploads now have deadlines (#324): an upload that sends nothing for 60 s, or runs past 2 to 30 minutes depending on
  its kind, is stopped with 408 `upload_timeout`. Install very large packs over a slow link with `qinqin seed`
  ([Upload limits](../wiki/Admin-upload-limits.md)).
- Migration 065 adds the search index of the learners' own texts (#308). The first start after the upgrade indexes
  every journal entry, library book, note and own sentence in the background; the database grows by about three to
  five times the indexed text.

## New

- **More from OpenJLPT** (#373): Japanese words get up to two example sentences each from OpenJLPT's Tatoeba
  picks (13,714, pack `ja-sentences-openjlpt`), with their Tatoeba id and, where OpenJLPT gives one, a furigana
  reading; they feed the sentence, cloze and Read the sentence cards. Japanese cards and the reader popup show
  Waller's short meaning first (pack `ja-glosses-openjlpt`) with the full JMdict meanings behind "more"; the entry
  page keeps JMdict in full, and hiding the dictionary in a workspace brings the full popup back. The Grammar list
  filters by topic (OpenJLPT's tags, shared with qinqin's own lessons through the same point) and a lesson shows its
  topics (contract 84). Run `qinqin seed` to install the new packs on an existing server.

- **Watch out on grammar lessons** (#375): a grammar lesson lists your own journal corrections on that point — what
  you wrote, the correction and a link to the entry — when a reviewed entry has a grammar mistake that adds the
  lesson's form. Only your own, computed from your current reviews (nothing new is stored); conservative by design.
  New route `GET /api/journal/watch-out/{pack}/{lesson}` (contract 87).

- **Japanese vertical text (縦書き)** (#150): a Japanese book can be read top to bottom, right to left, as one column
  that scrolls sideways; Display → **Writing direction**, remembered per book. An epub that declares vertical opens
  that way. Up to two digits stand upright (縦中横); lookup, ruby, highlights, bookmarks, the reading position and read
  aloud work as before. Chinese books are unchanged (contract 72).

- **Character origins** (#230): the entry page of a hanzi or kanji, and a course lesson's character card, show how
  the character's shape came about — its kind (pictogram, phono-semantic compound, …), its parts with their roles
  (meaning, sound) linked to their own entries, and Wiktionary's explanation, credited and linked (CC BY-SA 4.0); a
  simplified character without its own origin shows its traditional form's. New pack type `origins` (uploadable),
  routes `GET /api/entries/{id}/origin` and `GET /api/origin-packs` (contract 75). The data pack is generated from
  Wiktionary on a maintainer's machine; until it is installed nothing is shown.

- **Vertical Japanese in the journal's photo import** (#152): in a Japanese workspace, tick **Vertical Japanese**
  before **Read offline** to read a page written top to bottom with Tesseract's `jpn_vert` model, which the image now
  ships (3 MB, Apache-2.0, fetched and checksum-checked at build time). `POST /api/journal/transcribe` takes
  `layout: "vertical"`; the capabilities answer gains `ocr.verticalReady`.
- **Wiktionary converter** (#202, maintainers): `server/tools/wiktionary` turns kaikki.org extracts of English
  Wiktionary into packs: the character origins for #230 (`han-origins-wiktionary`, CC BY-SA 4.0, generated once the
  owner pins the Chinese extract) and, for local use, a dictionary from any language. The origin record is contract 71.

  owner pins the Chinese extract) and, for local use, a dictionary from any language. The origin record is contract 74.
- **A toolbar panel for the browser add-on** (#372): click the add-on's button for the lookup workspace, a big
  **Look up words** On/Off switch for every page (remembered after a restart; the button is dimmed while off), the
  trigger key, and Settings, Search (on your server, in a new tab) and Help. It says when the add-on is not set up.
  The add-on's pages now use the browser's language (English, German, Japanese). Contract 77 (`addon/`).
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
  pre-restore copies (each person's newest stays). New admin routes under `/api/admin/storage` (contract 73).
- **Search your own texts** (#308): the search page also finds the query in your journal, books and imported texts,
  notes and own sentences, inside words too, by kana, romaji or pinyin and in every form of a Japanese verb; results
  open at their place (the reader at the paragraph). Contract 70.

## Security

- **The permission table** (#323, contract 77): every API route now declares whose data it reaches (server data,
  your own, one of your objects by id, one of your workspaces, a single-use ticket, shared, admin), next to who may
  call it and the access token rule. `docs/contracts/auth/permissions.json` lists them all and the wiki's API routes
  page has an Owner column. A test signs in as a second user with real objects and checks that every route that
  names an object or a workspace answers 404 to anyone else (sessions, access tokens and administrators alike), that
  no answer carries the other user's data, and that a personal backup holds only its owner's data.
- `POST /api/events/batch` no longer confirms that another account's event id exists (it answered `duplicates: 1`).
- One upload intake for every upload (#324): sizes stopped while the file arrives, the type judged by the content,
  every zip checked for bombs, unsafe names, duplicates and links before a file in it is read, file names kept only
  for display; every parser has a fuzz test.
