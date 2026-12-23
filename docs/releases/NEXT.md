# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.14.0's are in
[`v0.14.0.md`](v0.14.0.md).

## Upgrading

(nothing yet)

## New

- **The interface in Korean.** qinqin now speaks 한국어: the web app, the server's mails, the Android widget and
  shortcuts, and the Android first-run screen. A browser or phone set to Korean gets it by default; anyone can choose
  it in Settings → Account (Interface language) or per workspace. Translated and reviewed by AI agents acting as
  native teachers; no person has reviewed it yet (`docs/i18n/ko/`).
- **Korean search** (#209): in a Korean workspace, the Revised Romanization finds a word (`saram` finds 사람) and so do
  its initial consonants (`ㅅㄹ` finds 사랑), as in a Korean dictionary; typed answers on cards do not judge spaces
  (공부 하다 is right for 공부하다), and Hangul pasted as separate letters is read as the syllables it spells. The Korean
  dictionary data follows.
- **Korean word forms** (#209): the Reader and the lookup take Korean particles and endings off a word (학교에서는 →
  학교, 먹었어요 → 먹다, 공부했습니다 → 공부하다), irregular verbs included, and say which endings they took off. A rule
  table of the bundled `ko-lemma` pack, not yet reviewed by native-speaker teachers.
- **Lithuanian, first step** (#206): the language itself. A Lithuanian word's accented spelling (vaĩkas, rankà) is
  drawn in the word, search and typed answers ignore the accents, and search finds a word typed without the Lithuanian
  letters (zmogus finds žmogus). Lithuania's flag marks Lithuanian workspaces. The dictionaries follow.
- **Lithuanian dictionaries** (#206): `server/tools/lithuanianpacks` and the `lithuanian-packs` workflow build the
  Lithuanian words with their accent marks, gender and tables (lt-words, about 7,500 words), their English and German
  meanings from Wiktionary, the form index that leads vaiko to vaikas and ėjo to eiti (lt-forms) and the subtitle
  frequency ranks (lt-frequency), and, kept apart and labelled AI-written, about 1,700 frequent words Wiktionary lacks
  with English and German meanings and German meanings for 5,600 Wiktionary words (lt-words-ai, lt-forms-ai, lt-en-ai,
  lt-de-ai), and Tatoeba's Lithuanian example sentences with English or German translations, filed under the words
  (lt-sentences-tatoeba-en, lt-sentences-tatoeba-de). A word page shows the Lithuanian tables: seven cases (the locative and the vocative
  are new rows), an adjective's genders in the singular and the plural, and the past frequentative (eidavau). The zips
  are uploaded and pinned in a later step. Estimated levels (#203, lt-levels, "not official") give a Lithuanian
  workspace ≈ A1 to ≈ B2 level decks: 4,728 words placed by agents acting as teachers of Lithuanian.
- **Lithuanian in the Reader** (#206): a Lithuanian workspace reads books, pages, Project Gutenberg works and feeds.
  Pointing at a case form or a conjugated verb opens its word (vaikai: vaikas, skaitė: skaityti) through the form index
  (lt-forms), each word is drawn with its accent (vaikaĩ, knygàs), and the Words tab counts words by their dictionary
  form. Two Lithuanian news feeds are suggested: 15min and Bernardinai.lt. The browser add-on looks Lithuanian words up too.
  The lookups, the accent marks and the word counts need the Lithuanian packs, which are pinned in a later step.
- **Lithuanian grammar** (#206): 88 grammar lessons for Standard Lithuanian explained in English, ≈ A1 to ≈ B1, from
  the cases and tenses to participles, the padalyvis and reported speech, with fill-the-gap and word-order exercises.
  Written by an AI model and reviewed by agents acting as native-speaker teachers, not yet by a person.
- **Lithuanian theme decks** (#206): seven ready-made decks under Flashcards → Ready-made decks: survival words and phrases, numbers and time, family and people, food and drink, home and town, everyday verbs, describing words in pairs, 399 words
  with titles and notes in English and German. They need the Lithuanian dictionary packs, including the AI-written words (13 of the words).
- **Spanish groundwork (#207).** Search in a Spanish workspace ignores accents: `arbol` finds árbol and `nino` finds
  niño, after the words written exactly as typed (`ano` shows ano first, then año), on the server and in the offline
  dictionary. Typed answers on cards accept a missing accent with a correction unless it spells another word (ano for
  año is wrong). Spanish text is marked as the Spanish of Spain (`es-ES`), the variety the coming Spanish course
  teaches, so a voice from Spain reads it when the device has one; Settings → Audio says when only a Latin American
  voice is there. Project Gutenberg's Spanish books show up in the Reader's sources.
- **Spanish grammar lessons (#207).** The Grammar page has 102 lessons for the Spanish of Spain, explained in English
  (`es-grammar`) and in German (`es-grammar-de`): 11 on sounds and spelling with IPA, then 33 at ≈ A1, 30 at ≈ A2 and
  28 at ≈ B1, each with example sentences, gap and word-order exercises. Latin American forms are named as such, never
  taught as the norm; the levels are estimates. Written by an AI model and reviewed by AI agents acting as native
  teachers; no person has reviewed them yet.
- **Malay in the Reader.** A Malay workspace reads books, pages and feeds: pointing at a word with an affix opens its
  root (membaca is baca, dimakan is makan, buku-buku is buku) once the `ms-forms` data pack is installed, and the Words
  tab counts words by their root. Two Malaysian news feeds are suggested: Kosmo! (from B1) and Utusan Malaysia.
- **Ready-made Malay decks.** A Malay workspace gets seven theme decks under Flashcards → Ready-made decks: survival
  words and phrases, numbers, days and time, family and forms of address, food and drink at the stall, Malaysian words
  that differ from Indonesian, words from English, and counting words, each with a short note in English or Malay.
  Chosen for qinqin and reviewed by an agent acting as a teacher of Malaysian Malay.
- **Malay grammar lessons.** A Malay workspace gets 82 grammar lessons explained in English: six on sounds and
  spelling (with IPA), then ≈ A1 to B1, from word order, pronouns and the meN- and ber- verbs to the passive, -kan and
  -i, and formal writing, each with fill-the-gap and word-order practice. The Malay of Malaysia is taught; Indonesian
  forms are named as Indonesian. Written for qinqin by an AI model and reviewed by agents acting as Malaysian teachers.
- **The interface in Malay.** qinqin now speaks Bahasa Melayu (Standard Malay of Malaysia): the web app, the server's
  mails, the Android widget and shortcuts, and the Android first-run screen. A browser or phone set to Malay gets it by
  default (Indonesian keeps English); anyone can choose it in Settings → Account (Interface language) or per
  workspace. Malay is also an explanation language for the journal's AI. Translated and reviewed by AI agents acting as
  Malaysian localisers and teachers; no person has reviewed it yet (`docs/i18n/ms/`).
- **Japanese practice exams (#659).** Practice → Practice exams draws a timed N1 exam in the style of the JLPT (full,
  short or one part; no listening) from a new question pack, `ja-exam-n1`. A reading text keeps all its questions on
  one screen. The report estimates the scaled scores and a pass, breaks the results down by question type, explains
  every missed question, offers the tested words as cards and links the grammar lessons to repeat; with an AI key a
  tutor writes what to work on next. Reports can be reopened, compared over time and printed or saved as PDF.
  Administrators can upload exam packs like other packs.
