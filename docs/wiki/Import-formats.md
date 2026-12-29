# Import formats

Everything you can bring into qinqin, on one page: what each import takes, its limits and where it lives in the app
and the API. The details are on the pages linked from each row. The size, type and zip rules that every upload
shares are on [Upload limits](Admin-upload-limits).

## Books and texts (the Reader)

| What | Formats | Limits | Where | Details |
|---|---|---|---|---|
| Your own text | **Paste**, a **file** or a **web address**: plain text (UTF-8, UTF-16 with a byte order mark, Shift_JIS, EUC-JP, GB18030, Big5), subtitles (`.srt`, `.vtt`, `.ass`), an epub, or a web page (HTML) | 20 MiB per paste, file or page; at most 2,000 chapters and 500,000 paragraphs; a web page at most 200,000 tags, 64 attributes on one element and 4 MiB in one tag or text run; must hold Chinese or Japanese text in the workspace language; one import at a time per person | Reader → **Add your own text** (tabs Paste, File, Web address); `POST /api/library/import` | below |
| A video's subtitles | `.srt`, `.vtt`, `.ass`/`.ssa` with a video or audio file on your device (or written automatically from its sound); **the file is never uploaded**, only its file name and length | as your own text (20 MiB) | Reader → Add text → **Watch a video or listen to audio with subtitles** (`/reader/video`); `POST /api/library/import` with `videoName` and `videoMs` | [Video with subtitles](Video) |
| A video's second subtitle | `.srt`, `.vtt`, `.ass`/`.ssa` in any language (a translation), for a video text | 20 MiB; read by the server and **not stored** there: its lines are kept on your device | the video page's **Study tools → Add a second subtitle**; `POST /api/library/import` with `lines=1` | [Video with subtitles](Video#study-tools) |
| An epub book | `.epub` (a zip) | 20 MiB; the zip at most 2,000 files, 50 MiB per file, 200 MiB unpacked; one tag or text run at most 4 MiB; one import at a time per person | Reader → **Add text** → **Your own text** → File (previewed like any import); `POST /api/library/import` (`POST /api/library/upload` still takes an epub directly) | [Reader](Reader#importing-books) |
| A PDF | `.pdf`, with a text layer or scanned (pictures of text) | 20 MiB, 2,000 pages, read on your device within 2 minutes; scanned pages are read one by one with text recognition, each a read of your hourly limit; only the pages' text goes to the server and counts towards your storage | Reader → **Add text** → **Your own text** → File; `POST /api/library/import` (kind `pdf`) | [Reader](Reader#a-pdf) |
| Aozora Bunko and Project Gutenberg | public-domain works, fetched by the server | one work per request, from an allow-list of hosts; not behind a mandatory outbound proxy | Reader → **Libraries** (`/reader/sources`), or **Add text** → **Free libraries**; `POST /api/library/sources/{source}/import` | [Reader](Reader#importing-books) |
| Graded readers | short texts written for qinqin (≈ HSK 1–4, ≈ N5–N3), built into the server | none | the same page's graded readers, also the Reader's **Graded** tile | [Reader](Reader#importing-books) |

**A PDF** (`docs/contracts/library/pdf.json`): the File tab takes a `.pdf` too, but the PDF never goes to the server.
The device reads it with pdf.js in a worker (no PDF script or form runs, no font is fetched, at most 20 MiB and 2,000
pages and 2 minutes), one chapter per page; pages that are pictures of text (a scan) can be read with the server's
text recognition or your AI, page by page, each beside its picture so you can correct it. Only the pages' text is sent
(as JSON, previewed like any import), and the PDF is kept on that device only, to show a chapter's page. Details:
[Reader](Reader#a-pdf).

**Your own text** (`docs/contracts/library/`, [source](https://github.com/Elaktrato/qinqin/tree/main/docs/contracts/library)):
the import shows a preview first (title, detected language, format, encoding, length and the first chapters) and
stores the book only when you confirm. The format comes from the file name's extension, else from the content
(a zip is an epub, `WEBVTT` is WebVTT, `[Script Info]` is ASS, a numbered timing block is SRT, anything else is
text); a picture or other binary content is refused. A PDF chosen there is read on the device instead (next paragraph). A text is split into chapters at heading lines such as
第一章, 제1장, "Chapter 1", "Kapitel 2", "Глава 3", "Bab 4", "Capítulo V", "6 skyrius", "Poglavlje 7" or "Chapitre 8"; subtitles become chapters of ten minutes, one paragraph per cue, each with its time on the video (formatting
tags, ASS override blocks and ASS drawings are dropped). A subtitle file sent from the video page is a *video text*
(source `video`), linked to the video's file name and length; the video itself never reaches the server. A web page is fetched by the server through its
network guard (no login, at most 20 seconds and 5 redirects; private addresses only when the administrator allows
them with `QINQIN_IMPORT_ALLOW_PRIVATE`, see [Environment variables](Admin-environment-variables)); an article from a
[news feed](Reader#news-and-feeds) is read the same way. Uploading your
own books and texts needs the group permission **Upload books and texts**; the built-in sources stay available
without it ([Accounts and registration](Admin-users-and-registration)).

## Dictionaries

| What | Formats | Limits | Where | Details |
|---|---|---|---|---|
| A dictionary for everyone (administrators) | CC-CEDICT (`cedict`), Unihan (`unihan`), JMdict (`jmdict`), KANJIDIC2 (`kanjidic2`), qinqin's own `json`, short meanings (`glosses-json`), and a Yomitan term and kanji dictionary (`yomitan`: the zip as downloaded, no manifest needed) | upload 128 MiB (a pack zip at most 2,000 files and 512 MiB unpacked; a Yomitan zip at most 50,000 files, 256 MiB per bank, 2 GiB in all); larger ones with `qinqin seed` | Server admin → Packs → **Upload a pack** (**Pack zip**), licence review, **Install**; `POST /api/admin/packs`; `qinqin seed --packs <dir>` | [Data packs on the server](Admin-data-packs#installing-a-pack-from-the-web), [Data pack format](Data-pack-format#types-formats-and-data-files), [A Yomitan dictionary](Data-pack-format#a-yomitan-dictionary-local) |
| A dictionary for yourself or for a group | a Yomitan zip only | upload 128 MiB, at most 256 MiB unpacked, counted towards your storage; needs the group permission **Add own dictionaries** (for a group: its group admins) | Settings → Dictionaries → **Add a dictionary**; a group's **Manage** → **Group dictionaries**; `POST /api/account/dictionaries`, `POST /api/groups/{id}/dictionaries` | [For everyone, for a group or just for yourself](Data-pack-format#for-everyone-for-a-group-or-just-for-yourself-318) |

A Yomitan dictionary that holds only frequency or pitch rows is a frequency pack (below), not a dictionary.

## Other data packs (administrators)

Every other kind of data is a pack (a folder, or a zip of one, with a `manifest.json`), installed like a dictionary
for everyone: frequency lists (a Yomitan frequency dictionary, or `freq.csv` with `term,reading,rank`), level lists,
example sentences, grammar lessons, character components, stroke order, lemmatizer rules, pictures, courses,
character origins, colour themes and hanzi/kanji fonts. Audio packs are too large to upload and are installed with
`qinqin seed` only. The format of each: [Data pack format](Data-pack-format#types-formats-and-data-files); installing:
[Data packs on the server](Admin-data-packs).

## Flashcards

| What | Formats | Limits | Where | Details |
|---|---|---|---|---|
| A shared deck of this server | — (it is already here) | words this server's dictionaries do not have are skipped and listed | Flashcards → **Shared decks** (`/flashcards/shared`) → **Import**; `POST /api/shared-decks/{id}/import` | [Shared decks](Flashcards-decks-limits-vacation#shared-decks) |
| A deck file from another qinqin server | `.qinqin-deck.json` (**Download deck file** on the other server) | 1 MiB, at most 2,000 words; the words are looked up in this server's dictionaries and the file is not stored | Shared decks → **Import a deck file**; `POST /api/shared-decks/file` | [Moving a deck in and out](Flashcards-decks-limits-vacation#moving-a-deck-in-and-out) |
| Cards from Anki | an Anki package (`.apkg`, `.colpkg`) or an Anki text export (`.txt`, `.csv`) | 128 MiB (export without media, or a deck at a time, if it is larger); one import at a time per person; only notes whose word is in this server's dictionaries become cards; the file is not stored | Flashcards → Decks → **Bring cards from Anki** (`/flashcards/anki`); `POST /api/import/anki` (`POST /api/import/anki/preview` shows what it would do) | [Moving a deck in and out](Flashcards-decks-limits-vacation#moving-a-deck-in-and-out) |
| FSRS parameters | the weights as text: 17, 19 or 21 numbers, as Anki shows them | — | Scheduling → **Import / export** (`/study/scheduling`) | [Scheduling page](Scheduling-and-FSRS#scheduling-page) |

Cards also go out to Anki and spreadsheets: **Export…** in the card browser, as `.apkg` or CSV, or as a [printable sheet](Flashcards-decks-limits-vacation#printable-sheets) (on paper or as a PDF).

## Your data and backups

| What | Formats | Limits | Where | Details |
|---|---|---|---|---|
| Your personal backup | the zip of **Download my data** (format 2; one made before the plugins were retired, #199, is refused), from this server or another | 128 MiB (2 GiB unpacked, 64 MiB per book), at most 2,000,000 study events, five restore uploads per hour; replaces **all** your data | Settings → Profile and sign-in → **Your data** → **Restore from a backup**; `POST /api/account/restore` | [Restore from a backup](Your-data#restore-from-a-backup) |
| A whole-server backup (administrators) | the `tar.gz` of **Create server backup** or `qinqin backup` | restored offline: stop, extract into the data volume, start with the same `QINQIN_SECRET` | the server's shell, not the app | [Restoring a server backup](Admin-backup-and-recovery#restoring-a-server-backup-offline) |
| An off-site backup (administrators) | `qinqin-backup-….tar.gz.age` and its key file `qinqin-backup-key-<id>.age` | decrypted with `qinqin backup-decrypt` (or `age`), then restored as a server backup | any machine with the qinqin binary or image | [Restoring an off-site backup](Admin-backup-and-recovery#restoring-an-off-site-backup) |

## Themes

| What | Formats | Limits | Where | Details |
|---|---|---|---|---|
| A theme file | the `.json` of **Download theme file** (colours only, `#rrggbb`) | 256 KiB; opens as a draft, nothing is stored until you save (up to 32 themes) | Settings → Look and feel → **Make your own theme** (`/settings/themes`); `POST /api/themes/own/import` | [Your own themes](Appearance-and-themes#your-own-themes) |
| A theme pack for everyone (administrators) | the zip of **Download as a theme pack** | as any data pack | Server admin → Packs | [Data packs on the server](Admin-data-packs) |

## Pictures

| What | Formats | Limits | Where | Details |
|---|---|---|---|---|
| A photo of a page, read into a journal entry | JPEG, PNG or WebP | 10 MiB, 25 megapixels; stripped of metadata, kept only while the draft is open | Journal → **From a photo of a page**; `POST /api/journal/photos` | [Photo to entry](Journal-and-AI#photo-to-entry) |
| Your profile picture | JPEG, PNG or WebP | 5 MiB, 25 megapixels; stored again as a fresh JPEG | Settings → Profile and sign-in → **Name and profile** → **Profile picture** | [Upload limits](Admin-upload-limits) |
