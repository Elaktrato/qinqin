# Audiobooks shelf

LibriVox recordings of public-domain books, with the text each was read from and the time of every
word of that text on the recording. A learner adds a book to a workspace's library from the Sources page's Audiobooks
tab; Read aloud then plays the reader's own recording sentence by sentence instead of a machine voice, marking the
sentence as it is read. Go: `server/internal/library/sources/librivox`; web:
`apps/web/src/lib/features/reader/audiobooks/`; data tooling: `scripts/audiobooks/` and the `audiobooks` workflow.

## Rights

- **Recordings**: LibriVox dedicates every recording to the public domain
  ([LibriVox copyright](https://wiki.librivox.org/index.php/Copyright_and_Public_Domain)). They stay on archive.org;
  nothing of them is in the repository or the image.
- **Texts**: a book goes on the shelf only when its author (and any translator or editor whose words are in the
  text) died more than 70 years before the current year, so it is public domain in the EU as well as in the US
  (`authorDied`, checked by `TestShippedBooks`). The text comes from a public-domain library: Project Gutenberg (its
  licence header and footer cut off), Aozora Bunko (青空文庫, works out of copyright only; its ruby readings and
  editorial notes left out) or Lib.ru's classics (az.lib.ru); the book names the library page it is from.

## Book file (`books/<id>.json`)

One JSON object per book, written by `scripts/audiobooks/build.py` from `shelf.json` and never edited by hand:

| Field | |
| --- | --- |
| `id` | `<language>-<slug>`, the file name and the library book's `sourceId` |
| `language` | `de`, `en`, `es`, `fr`, `it`, `ja`, `pt`, `ru` or `zh` (the languages the speech models of `align.py` hear) |
| `level` | A CEFR level, `A1` to `C2`, a teacher's estimate of the text |
| `title`, `author`, `authorDied`, `edition` | The book, its author's year of death and the printed edition the text is from |
| `librivox` | `{id, url, archive}`: the LibriVox project, its page and its archive.org item |
| `text` | `{library, url}`: where the text is from, `Project Gutenberg` (`https://www.gutenberg.org/ebooks/<id>`), `Aozora Bunko` (`https://www.aozora.gr.jp/cards/<person>/files/<work>.html`), `Wikisource` (`https://<lang>.wikisource.org/wiki/<page>`) or `Lib.ru` (`https://az.lib.ru/...shtml`) |
| `chapters` | 1 to 40 recorded sections, below |

A chapter is `{title, textUrl, readers, file, durationMs, matched, paragraphs, words}`: its title, the page of the
book's library its text is from (one Gutenberg book per tale for Beatrix Potter), the LibriVox readers, the MP3 file of the archive.org item (64 kbit/s),
the recording's length (at most two hours), the share of the text's letters the speech model heard as written (at
least 0.85: below it the timings are guesses and the chapter is left off the shelf), the paragraphs (plain text, at
most 400 of at most 4,000 code points) and `words`: one `[paragraph, start, end, startMs, endMs]` per word of the
text, in text order, with `start`/`end` code-point offsets in the paragraph (the Reader's offsets) and the times in
milliseconds on the chapter's recording, never going back and never past its end.

How the times are made (`align.py`): a wav2vec2 model with a CTC head (one per language, Apache-2.0, pinned by
revision) hears the recording in 30-second windows; its best guess (letters, each with its 20 ms frame) is aligned to
the text's letters with an edit-distance alignment that leaves extra speech free at both ends (the LibriVox
announcement before the text and the closing words after it); each word takes the frames of its matched letters, and a
word with none shares the gap between its timed neighbours. Chinese and Japanese are matched as sound, since the
models write characters a reader may voice in more than one way and the texts have no spaces: both sides become
toneless pinyin (pypinyin, MIT) or Hepburn romaji (pykakasi, GPL-3.0, a build tool only), a Chinese word is one Han
character and a Japanese word one of pykakasi's segments, and `matched` counts those letters.

## Routes

- `GET /api/library/audiobooks?language=`: `{books: [...]}`, every book of the shelf or one language's, each
  `{id, language, level, title, author, readers, durationMs, chapters: [{title, readers, durationMs}], librivoxUrl,
  textLibrary, textUrl}`; a language without books is an empty list, a malformed language 400.
- `GET /api/library/audiobooks/{id}/timing`: `{id, chapters: [{durationMs, words}]}`, the `words` of the book file;
  an unknown book 404. Clients keep it for the visit (`Cache-Control: private, max-age=86400`).
- `GET /api/library/audiobooks/{id}/chapters/{n}/audio`: chapter `n`'s recording (`audio/mpeg`, range requests,
  `Cache-Control: private, max-age=31536000, immutable`). The server fetches it from
  `https://archive.org/download/<archive>/<file>` on the first request (https only, archive.org and its servers only,
  under the network guard, at most 64 MiB) into its source cache (`<data>/cache/sources`), one fetch at a time per file
  however many requests wait, and serves it from there for a year. An unknown book or chapter is 404 without a fetch;
  archive.org failing or taking over three minutes is 502 `source_unavailable`.
- The shelf is the library source `librivox` (`GET /api/library/sources`, named "LibriVox audiobooks", languages
  those of its books): search by title or author, and `POST /api/library/sources/librivox/import` adds a book as a
  library book with one chapter per recording, the text only (the timings stay on the shelf), the LibriVox readers and
  the edition and its library page in `attribution` and the public-domain note in `licenseNote`.

All three need a signed-in session; none takes a token.

## Read aloud with the recording

A book of source `librivox` loads its timings when it opens. Read aloud then speaks through the recording first
(`recordingVoice.ts`), with the AI, natural and device voices behind it for a sentence that has no timed word: each
sentence (the read-aloud plan's, `reader/read-aloud.json`) plays from its first timed word's start, less 120 ms but
never into the word before, to its last word's end, plus 200 ms but never into the next word. A next sentence that
starts at most 1.5 s ahead of where the recording is (or 0.2 s behind) plays on without a seek, so the reader's own
pauses are kept; otherwise the recording seeks. Speed is the recording's playback rate (pitch kept); shadowing pauses
it for the learner's turn. The app fetches a chapter's recording whole with the session's token (an audio element
cannot send it) and plays it from an object URL; one chapter is kept at a time.
