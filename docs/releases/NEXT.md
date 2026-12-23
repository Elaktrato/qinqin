# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.14.0's are in
[`v0.14.0.md`](v0.14.0.md).

## Upgrading

(nothing yet)

## New

- **German grammar explained in English.** The 109 German grammar lessons (≈ A1–B2), until now explained only in
  Croatian, have an English edition (`de-grammar-en`) written for English speakers: it compares German with English
  (cases through he/him, verb-second against do-questions, seit against the English present perfect, false friends)
  instead of Croatian. A workspace shows the lessons in its explanation language (Settings, else the meaning
  language, else the interface language), progress is shared, and the German course's grammar steps follow it. The
  course's start section on German sounds and spelling is now written for English speakers in English. Reviewed by
  AI agents acting as English-speaking teachers of German, not yet by a person; their review also fixed a few German
  exercises in the Croatian lessons. German example sentences now come with English translations for learners with
  English meanings (`de-sentences-tatoeba-en`, from Tatoeba); the Croatian ones come only with Croatian meanings.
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
- **The lotus opens with your day** (#107): the owner's drawings replace the stand-in lotus. Today's lotus on the home
  page and in This week goes from a lone pad through a small closed flower, a bud and an opening flower to full bloom as
  you reach your daily goal (without a goal, as you study), and rests as a moon on a vacation day. The month calendar
  shows the lotus on every day that had a goal. Petals follow your accent colour, everything else the theme.
- **Japanese practice exams (#659).** Practice → Practice exams draws a timed N1 exam in the style of the JLPT (full,
  short or one part; no listening) from a new question pack, `ja-exam-n1`. A reading text keeps all its questions on
  one screen. The report estimates the scaled scores and a pass, breaks the results down by question type, explains
  every missed question, offers the tested words as cards and links the grammar lessons to repeat; with an AI key a
  tutor writes what to work on next. Reports can be reopened, compared over time and printed or saved as PDF.
  Administrators can upload exam packs like other packs.
