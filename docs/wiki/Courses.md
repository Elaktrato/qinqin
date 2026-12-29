# Courses

**Courses** (`/courses`) is a guided path through a language: sections that follow the levels (≈ HSK 1–4 for
Chinese, ≈ JLPT N5–N3 for Japanese, ≈ A1–B1 for Russian, ≈ A1–B2 for German, beginner and intermediate for Korean,
plus a start section), units with a theme, and small lessons of a few minutes
each. A server without a course for your language says so.

## The overview

**Courses** opens an overview of the courses for your workspace's language, a short list that fits one phone screen:

- **Base course** first: the language's course along its levels (the courses below).
- **Specialised courses** after it: shorter courses for one situation or use that mix words, grammar, notes and
  dialogues, such as keigo and business Japanese. They have units and unit tests but no levelled sections, so no
  section exams and no placement. Every unit is open from the start, so you can go straight to the one you need
  (the pharmacy unit of a travel course before a trip); inside a unit the lessons still come in order. Each says on
  its card what it is for and when to start it.
- **Phrasebook** last, when the language has one installed (see [The phrasebook](#the-phrasebook)).

The base course is a boxed card with a square tile, its title, where you are (how many units are done) and its
**Start** or **Continue** button; every other course is a row with a smaller tile, its title, its one line and a
chevron. The tile shows the course's picture, or until it has one a word for it (敬語, or the language's own name) on a
soft square. Pictures are files in the web app, `static/course-art/<course id>.webp` (16:9), listed in `COURSE_PICTURES`
(`lib/features/courses/overview.ts`). Opening a card opens that course's roadmap and makes it your workspace's course on
this device, so **Continue course** on Home follows the course you opened last; before you open one, it is the base
course, never a specialised one. Each course keeps its own progress, and
a word you already have a card for gets no second one.


## The specialised courses

The server installs these beside the base courses (`<language>-<name>` packs, CC BY-SA 4.0), each written for qinqin
and reviewed by agents acting as native teachers, not yet by a person:

- **Travel** (`zh-travel`, `ja-travel`, `de-travel`, `ru-travel`, `pt-travel`, `es-travel`, `ko-travel`, `lt-travel`,
  `ms-travel`, `fr-travel`, `it-travel`, `en-travel`): 12 units from the airport and tickets to the café, shopping, small talk, the pharmacy, lost things and
  complaints, each with local tips, the words of the scene, sentences to build and a short dialogue.
- **Culture** (A2–B1; the same twelve languages): greetings and names, politeness, visiting a home, the table, family,
  school and work, gestures and superstitions, free time, the year, regions and dialects, things everyone knows and
  life today, each with notes, the words of the topic, sentences to build and a short reading text.
- **Business and work** (A2–B1): **Business Chinese** (`zh-business`: meetings, WeChat and email, figures,
  negotiating, business dinners, trade fairs, the job interview), **German for work and daily life** (`de-work`:
  applying, the work contract, emails, being ill, the Bürgeramt, renting, money and family paperwork) and **Portuguese
  forms of address and paperwork** (`pt-paperwork`: tu, você and o senhor, letters, the NIF, the SNS, residence
  papers, renting, the bank and bills).
- **Japanese:** **Keigo and business Japanese** (`ja-keigo`, with internal email and chat, 報連相 and seating order),
  **Role language in Japanese fiction** (`ja-yakuwarigo`, 役割語, N4–N3: how professors, young ladies, samurai and
  tough guys talk in manga, anime and games, beside what a real person says) and **Number wordplay** (`ja-goroawase`,
  語呂合わせ: 4649 よろしく, phone numbers, pager codes and the mnemonics for history dates).

They are explained in English; the Spanish, Korean, Portuguese, Russian, French and Italian ones also in German, the
German ones also in Croatian, the English ones (British English, set in the United Kingdom) also in German and Croatian. A specialised course can name the exact dictionary entry of a word and the meaning its lessons show
(Korean 약 is medicine, not anger; Portuguese *talão* is a receipt, not a heel).

## The phrasebook

The **Phrasebook** card opens useful sentences for travel in your workspace's language, grouped by situation:
essentials, getting around, asking the way, hotel, eating out, allergies and diet, shopping, sightseeing, small talk,
pharmacy, doctor, emergency, phone and internet, and when something goes wrong. The search field above the list finds
a phrase in any situation by its text, its reading or its meaning.

A situation shows a short local tip, the phrases **You say** and the phrases **You may hear** (the waiter's question,
the pharmacist's answer). Each phrase has its reading (as your reading setting shows it), its meaning in your interface
language (English where there is none; none in the English phrasebook unless your interface language is German or Croatian), a play button and a **Show this** button. Show this fills the screen with the
phrase in large type for the person you talk to, keeps the screen awake, and steps through the situation with the
arrows.

The whole phrasebook is one download, which the device keeps: a phrasebook you opened once opens offline. Phrases
play with the read-aloud voices (the natural voice where the server offers it for the language, see
[What each language has](Workspaces-and-languages#what-each-language-has)); offline, a phrase plays with the device's voice. **Keep audio offline** in a situation saves the server voice's
audio of its phrases on the device, so they play in that voice offline too; **Remove audio** deletes it again. The
audio stays on the device when you sign out.

There is one phrasebook for each of Chinese, Japanese, German, Russian, Portuguese, Spanish, Korean, Lithuanian, Malay, French, Italian and English (`<language>-phrasebook`, CC BY-SA 4.0), written for this project from the
travel courses' phrases and reviewed by agents acting as native-speaker teachers. Its format is in
[Data pack format](Data-pack-format) and `docs/contracts/phrasebooks/`.

## The bundled courses

qinqin ships twelve courses, installed with the other bundled packs (`zh-course`, `ja-course`, `ru-course`,
`de-course`, `pt-course`, `es-course`, `ms-course`, `lt-course`, `ko-course`, `en-course`, `it-course`, `fr-course`):

- **Chinese (≈ HSK 1–4):** a start section that begins before the characters: it asks which characters you want to
  learn (simplified or traditional) and how you want to see the sounds (pinyin, bopomofo or both), explains what they
  are, then teaches the sounds and tones, pinyin spelling or the bopomofo symbols (whichever you chose), numbers and
  counting, the first characters and stroke order, dates and time, measure words and first sentences (41 characters);
  then ≈ HSK 1 (15 units),
  ≈ HSK 2 (12), ≈ HSK 3 (16) and ≈ HSK 4 (20). The words come from the HSK 3.0 word list on your server. A German
  interface opens the German grammar lessons (`zh-grammar-de`), a Croatian one the Croatian lessons (`zh-grammar-hr`),
  a Japanese one the Japanese lessons (`zh-grammar-ja`), a Korean one the Korean lessons (`zh-grammar-ko`), a Spanish one the Spanish lessons (`zh-grammar-es`), a Russian one the Russian lessons (`zh-grammar-ru`), when they are installed; so do the travel, culture and business courses.
- **Japanese (≈ JLPT N5–N3):** a start section that begins before the kanji: how Japanese is written (three scripts,
  no spaces), its sounds and rhythm, hiragana with the first phrases, numbers and counting, katakana (then it asks
  whether to keep showing romaji), the first kanji with on and kun readings and stroke order, days, dates and time,
  counters and first sentences (42 kanji); then ≈ N5 (14 units),
  ≈ N4 (20) and ≈ N3 (36). The words come from the estimated JLPT word list. A German interface opens the German
  grammar lessons (`ja-grammar-de`), a Croatian one the Croatian lessons (`ja-grammar-hr`), a Chinese one the
  Chinese lessons (`ja-grammar-zh`), a Korean one the Korean lessons (`ja-grammar-ko`), a Spanish one the Spanish lessons (`ja-grammar-es`), a Russian one the Russian lessons (`ja-grammar-ru`), when they are installed; so
  do the specialised Japanese courses.
- **Russian (≈ A1–B1):** a start section "Before the words": the Cyrillic letters in five groups (familiar letters,
  false friends, new shapes, new sounds, я ё ю and the signs ь ъ), each with practice in the Cyrillic trainer
  (Scripts), then hard and soft consonants, stress and unstressed vowels, reading rules and first phrases; then ≈ A1
  (9 units), ≈ A2 (16) and ≈ B1 (15). The words come from `ru-levels` (OpenRussian's levels, not the official ТРКИ
  levels) once your server has it; the course leaves out about twenty ≈ B1 words of war and literature. Titles,
  explanations and translations are in English and in German (your interface language), and a German interface opens
  the German grammar lessons (`ru-grammar-de`) when they are installed. Examples and texts carry stress marks over the
  stressed vowel; ordinary Russian text does not.
- **German (≈ A1–B2), for Croatian and English speakers:** a start section "Before the words" (Prije riječi): the alphabet and
  spelling, long and short vowels, ä ö ü, ei ie eu au, consonants (the two kinds of ch, r, ng, final devoicing),
  stress, words that differ in Austria, Switzerland and the north, du and Sie with first phrases, numbers and the
  clock, with listening checks such as schon or schön; then ≈ A1 (13 units), ≈ A2 (15), ≈ B1 (13) and ≈ B2 (11),
  with every German grammar lesson, explained in Croatian (`de-grammar-hr`), in English (`de-grammar-en`) or in one of the other explanation
  languages of [Grammar lessons](Grammar-lessons#what-there-is-to-learn), by the workspace's explanation language. The words come from `de-levels` (estimated levels, not the official Goethe
  levels). Titles, explanations and translations are in Croatian for a Croatian interface and in English, written for
  English speakers, otherwise.
- **European Portuguese (≈ A1–B1):** the Portuguese of Portugal. A start section "Sounds and spelling": stress and the
  written accents, the weak vowels, open and closed vowels, nasal vowels and the special consonants (the
  pronunciation lessons of the Portuguese grammar, each sound written in IPA), then first phrases (greetings, *tu*
  and *o senhor / a senhora*, please and thank you) and numbers to 20; then ≈ A1 (11 units), ≈ A2 (16) and ≈ B1 (15).
  The words come from `pt-levels` (estimated levels, not the official Camões levels) once your server has it; the
  course leaves out about 100 words (word forms, names, Brazilian-only and genre words of a frequency band).
  Titles, explanations and translations are in English and in German, and a German interface opens the German grammar
  lessons (`pt-grammar-de`) when they are installed. Every unit of ≈ A1–B1 has a reading text, set in Portugal.
- **Spanish (Spain, ≈ A1–B1):** the Spanish of Spain (*vosotros*, Spain's words, Madrid's /θ/ and jota); Latin
  American forms are mentioned, not taught. A start section "Sounds and spelling": the five vowels, stress and the
  written accent, b, v, d and the two r sounds, c, z, s and the jota, ll, y, ch, ñ, h and x, diphthongs, linking and
  intonation (the pronunciation lessons of the Spanish grammar, each sound written in IPA), then first phrases
  (greetings, *tú*, *vosotros* and *usted*, please and thank you) and numbers to 20; then ≈ A1 (11 units), ≈ A2 (16)
  and ≈ B1 (15). The words come from `es-levels` (estimated levels, not the official Instituto Cervantes levels) once
  your server has it; the course leaves out about 130 words (forms of *un* and the vulgar and genre words of a
  frequency band). Titles, explanations and translations are in English and in German, and a German interface opens
  the German grammar lessons (`es-grammar-de`) when they are installed. Every unit of ≈ A1–B1 has a reading text, set
  in Spain. It was reviewed by agents acting as native-speaker teachers of the Spanish of Spain, not yet by a person.
- **Italian (≈ A1–B1):** standard Italian as taught in Italy (*tu*, *Lei* and *voi*); regional words and forms are
  mentioned, not taught. A start section "Sounds and spelling": a welcome note on standard Italian, stress and the
  written accent, double consonants and the rolled r, c and g, ch and gh, h and qu, gli, gn, sc, s and z, linking and
  melody (the pronunciation lessons of the Italian grammar, each sound written in IPA), then first phrases
  (greetings, *tu*, *Lei* and *voi*, please and thank you) and numbers to 20; then ≈ A1 (11 units), ≈ A2 (16) and
  ≈ B1 (15). The words come from `it-levels` (estimated levels, not the official CILS, CELI or PLIDA levels) once
  your server has it; the course leaves out 27 words (offensive words, names and subtitle noise of a frequency band,
  and forms whose dictionary entry is another word, such as *roma*). Titles, explanations and translations are in
  English and in German, and a German interface opens the German grammar lessons (`it-grammar-de`) when they are
  installed. Every unit of ≈ A1–B1 has a reading text, set in Italy. It was reviewed by agents acting as
  native-speaker teachers of Italian, not yet by a person.
- **French (≈ A1–B1):** the standard French of France (*tu* and *vous*); Belgian, Swiss and Quebec words are
  mentioned, not taught. A start section "Sounds and spelling": a welcome note on the French of France, then the
  vowels, the nasal vowels, silent letters and accents, r, c and g, liaison and elision, rhythm and intonation (the
  pronunciation lessons of the French grammar, each sound in IPA), first phrases (greetings, *tu* and *vous*, please
  and thank you) and numbers to 20; then ≈ A1 (11 units), ≈ A2 (15) and ≈ B1 (14), each with its themes and the
  French grammar lessons (`fr-grammar-de` in a German interface). The words come from `fr-levels` (estimated levels,
  not the official DELF or DALF levels). Every unit of ≈ A1–B1 has a reading text set in France, in English and
  German. It was reviewed by agents acting as native-speaker teachers of French, not yet by a person.
- **Malay (≈ A1–B1):** the Malay of Malaysia (Bahasa Melayu, Rumi spelling), not Indonesian. A start section
  "Sounds and spelling": what Malay is and where it is spoken, the letters, the two e sounds and stress, ng and ny,
  the final k and spelling (the sounds lessons of the Malay grammar, in IPA), then greetings, please and thank you,
  saying "you", and numbers to 20; then ≈ A1 (12 units), ≈ A2 (13) and ≈ B1 (12). The words come from `ms-levels`
  (estimated levels, not an official list) once your server has it; the course leaves out 98 words (film words,
  alcohol, gambling and pork, insults, spelling variants and Indonesian forms). Titles, explanations and translations
  are in English. Every unit of ≈ A1–B1 has a reading text, set in Malaysia.
- **Lithuanian (≈ A1–B1):** Standard Lithuanian, set in Lithuania. A start section "Sounds and spelling": the
  letters and their sounds, stress and the accent marks (the two sounds-and-spelling lessons of the Lithuanian grammar),
  then greetings, please and thank you, and numbers; then ≈ A1 (12 units), ≈ A2 (13) and ≈ B1 (12). The words come
  from `lt-levels` (estimated levels, not an official list) once your server has it; the course leaves out 8 words
  (slang and loan words, a wrong spelling and a word with a misleading dictionary entry). The texts are written
  without accent marks, as Lithuanian is; the reading shows each word's stress from the dictionary. Titles,
  explanations and translations are in English. Every unit of ≈ A1–B1 has a reading text. It was reviewed by agents
  acting as native-speaker teachers of Lithuanian, not yet by a person.
- **British English (≈ A1–B1), for German and Croatian speakers:** the pronunciation and spelling of Britain;
  American forms are shown and labelled. A start section "Sounds and spelling": English and its alphabet, spelling
  that is not phonetic, British and American English, the two th sounds, w, v and r, short and long vowels, word
  endings, stress and weak forms (the sounds lessons of the English grammar, each sound written in IPA), then first
  words (greetings, please and thank you) and numbers and the clock (half past three is 3:30, not halb vier or pola
  četiri); then ≈ A1 (13 units), ≈ A2 (14) and ≈ B1 (12), placing every ≈ A1–B1 lesson of the English grammar. The
  words come from `en-levels` (estimated levels, not an official CEFR list). Titles and explanations are in English,
  German and Croatian; the reading text of every unit is translated into German and Croatian only (an English
  interface shows the English alone), and the grammar lessons open in the workspace's explanation language (`en-grammar-hr` for Croatian, the other
  twin packs of [Grammar lessons](Grammar-lessons#what-there-is-to-learn) for theirs).
  It was reviewed by agents acting as teachers of British English, not yet by a person.
- **Korean (beginner to intermediate):** standard Korean of Seoul, written in Hangul only (no romanization); where a
  word is said differently from how it is spelled, its standard pronunciation shows under it in Hangul (한국어 [한구거]).
  A start section "Before the words": a note on Hangul, then the letters in groups (the basic vowels, the basic
  consonants, the aspirated and tense consonants, the compound vowels), each with a Script lesson (a round of the
  Hangul trainer inside the lesson, whose answers count in [Scripts](Scripts-trainer) too), then syllable blocks, final
  consonants, the main sound changes (linking, nasal sounds, tense sounds, ㅎ) and first phrases (안녕하세요,
  감사합니다, 주세요) with a note on the polite 해요체; then beginner (20 units) and intermediate (30). The texts start in
  해요체, add 합니다체 at work and 반말 among friends. The words come from `ko-levels` (the Basic Korean Dictionary's own
  learner levels, not TOPIK levels) once your server has it; every one of them gets a unit, so an intermediate unit has
  about 270 words. Titles, explanations and translations are in English and in German, and a German interface opens
  the German grammar lessons (`ko-grammar-de`), a Croatian one the Croatian lessons (`ko-grammar-hr`), a Japanese one the
  Japanese lessons (`ko-grammar-ja`), a Chinese one the Chinese lessons (`ko-grammar-zh`), a Spanish one the Spanish lessons (`ko-grammar-es`), a Russian one the Russian lessons (`ko-grammar-ru`), when they are installed. Every unit of both levels has a reading text.
  The German translations render 해요체 with Sie for strangers, shops and the doctor, with du between acquaintances of
  a similar age; a note in the start section explains it. Written by an AI model and reviewed by agents acting as
  native-speaker teachers (a Seoul teacher and a German teacher of Korean), not yet by a person.

Every unit has a theme, the grammar lessons of its level and the characters it introduces. The units of ≈ HSK 1–2,
≈ N5–N4, ≈ A1–A2 (Russian and German), ≈ A1–B1 (Portuguese, Spanish, Italian, Malay and Lithuanian) and beginner to intermediate (Korean) each end with a short reading text written for the course, with a translation; it uses the words you have met
in the course so far and at most a few new ones, which the reading shows with their reading and meaning. A set phrase you
have met as one word (*bom dia*) counts as met where it stands whole in the text. The higher
levels have their units, grammar and characters but no texts yet. The courses are written for qinqin (CC BY-SA 4.0) and
were reviewed by agents acting as native-speaker teachers, not yet by a person. With **Traditional** chosen (Settings →
Reading aids → Chinese characters), the Chinese course shows its characters, words and texts in traditional
characters.

## The roadmap

- **Continue** opens the next thing to do: the next lesson of the current unit, or its unit test once every lesson is
  done.
- Each unit shows whether it is **Done**, **Now** (the current unit), **Open** (a unit added before your position by a
  course update); a locked unit says nothing, its section says **Locked** once. A unit shows its lessons and, when it has any, its words. The lessons of the current and open units are listed with their state.
- **Take the unit test** on a unit you have not passed lets you skip ahead: passing it early unlocks everything before
  it. **Take the section exam** does the same for a whole section.
- Words of units you skip are marked **known** (they do not become a pile of new cards). A skipped unit offers **Add
  these as cards** if you want to study them after all.
- Word marks (50, 100, 250 … words) show where along the path you reach them.

## Lessons

A lesson opens full screen, without the bottom bar: a thin progress line at the top, the step in the middle, the
button at the bottom. The ✕ (or the back button on Android) leaves the lesson; a lesson you leave starts again next
time.

- **New words:** each word with its reading (unless you hide that romanisation, Settings → Reading aids), its meaning and
  the device voice (a single character also shows its [origin and historical forms](Searching-and-entries#entries) where the server has them), then a short check: what each word means, and which word means what. A wrong answer is asked once
  more at the end.
- **Script:** the unit's hanzi or kanji; for a writing system (kana, Cyrillic, zhuyin) one round of the [Scripts trainer](Scripts-trainer) inside the lesson (ten questions, its answers count in the trainer too) before **Continue**, with a link to the trainer for more.
- **Grammar:** a [grammar lesson](Grammar-lessons) and its fill-the-gap exercises; it counts as a grammar run too.
- **Practice:** a mixed round over the unit's words (meaning, word, and listening when your device has a voice).
- **Listening** and **speaking:** hear a word and pick it; hear it and say it. A listening lesson needs a voice for
  the language: the AI voice, or a voice on your device (Settings → Sound and speaking). Without one, listening
  lessons are left out of the path, its counts and the unit's progress (a unit is done without them), and the course
  page says so once; they appear as soon as a voice is there. A lesson or unit with nothing to practise is never on
  the path.
- **Explanation lessons** (the start sections): a few short pages, each with examples in the course's
  language (with their reading and a button to hear them), then quick checks; some end with a set-up choice
  (simplified or traditional; pinyin, bopomofo or both; in Japanese, romaji or kana only), saved at once and changeable in Settings → Reading aids. With
  bopomofo or pinyin only, the start section shows only that notation's unit. A check that plays a sound is left out
  without a voice, and the lesson's last page says how many were left out, with a link to Settings → Sound and speaking.
- **Taiwan's Mandarin:** with traditional characters or bopomofo alone, the course teaches Taiwan's readings (星期 is
  xīngqí, ㄒㄧㄥ ㄑㄧˊ) where they differ from the mainland's, and its voice is a Taiwan one (zh-TW) when your device
  has it. The server's natural voice keeps its own accent but is given the Taiwan reading of a word or line that has one. Bopomofo is always shown in Taiwan's reading. A word in a lesson shows its pinyin and its bopomofo, each as
  your reading setting allows.
- **Build sentences:** put the word tiles in order to make the sentence for a translation; the right sentence and its
  reading show after.
- **Reading:** the unit's text, with the reading over every word you have not met yet and their meanings below; the
  translation is a tap away.

Every lesson ends with a summary: how many you got right the first time and the words you met.

## Course words in your flashcards

A finished word lesson adds a card for each new word to a deck named after the course, and its first review is the
lesson's check (Good when you got the word right every time, Hard otherwise). So course words never wait behind the
daily limit for new cards, and from then on they come up in your normal reviews. A word that already had a card
keeps it; when that card was never reviewed (a word **Listen hands-free** introduced, a Starter word not studied
yet), the lesson's check is its first review too. If a lesson is finished offline, it counts at once; its cards are added when you are back online from the
course page (**Add these as cards** under the word count).

## Unit tests and section exams

A **unit test** closes a unit; a **section exam** closes a section. Both are a mixed test of the course's own
material:

- **Words:** what a word means, which word means something, how it is read (the pinyin with its tones for Chinese, the
  kana for a Japanese word written with kanji; never when you hide that romanisation), and which word you hear (with a
  device voice).
- **Grammar:** fill-the-gap exercises from the unit's grammar lessons.
- **Reading:** a word missing from a sentence of the unit's reading text.

The number of questions and the pass mark come with the course: a unit test passes at **80 %**, a section exam at
**75 %**. The questions spread over the unit's word lessons (or the section's units) like the
[level check](Settings-tour) samples a level, and words you have already shown you know (marked known, or cards you
know well) are asked only when nothing else is left. A wrong answer shows the right one; nothing is asked twice.

- **Passed:** the unit (or section) is done. Taken early, before its lessons, it **skips everything before it**: those
  units are done, and their words are marked known (they do not become new cards; **Add these as cards** on the
  roadmap if you want them).
- **Not passed yet:** the summary shows the pass mark, **what to review** (the words you missed with their reading and
  meaning, the grammar lessons, the units to go back to) and **Try again**. A test never takes anything away: your
  lessons and words stay as they were.

## Find your place

If you already know some of the language, **Already know some? Find your place** on the roadmap (shown until you
have finished a unit of a level) takes the section exams one after another, starting at the first level. Each exam
stops as soon as its result is clear. After a pass you take the next level's exam (**Next: the … exam**), or choose **Start at … instead** to
begin at the next level; the first exam you do not pass is where you start. Not passing the very first one starts you at
the beginning of the course, nothing skipped. Everything you pass is skipped as above.

If you already study with flashcards, **Continue course** on the home page also suggests a start before you begin a
course: when your cards already know at least 80% of the words of the first level (mature cards and words you marked
known count), it says how many of the words before the suggested level you know and offers **Start at …** for the
first level you know less of. That skips the levels before it, as a placement does. **Start at the beginning** is
beside it.

## Home and starting out

- **Continue course** on the home page (first in the default home layout) shows where you are in your course and the
  next lesson one tap away (**Start** at the beginning, **Continue** afterwards, the unit test when its lessons are
  done), with how many units are done and words met. A workspace whose language has no course shows nothing there.
- A new workspace whose language has a course asks **How would you like to start?** on the home page, with one
  choice and one **Start**:
  - **Follow the course**: its first lesson.
  - **Start with the most useful words**: the Starter words (the picture words of [Starter mode](Settings-tour),
    which the course does not include) added to your decks, with Starter mode on (offered where the language has
    them).
  - **Find my level first**: [Find your place](#find-your-place).
  - **I know some already**: mark a level as known, in Settings → What you already know.

  The card replaces the separate Starter and placement offers for such a language and goes away once you have a
  card, a known word or a finished lesson, or when you choose **Not now** (on this device; in the home page's edit
  mode its × does the same, and the list of hidden widgets brings it back). A workspace where
  [Setup](Getting-started) already acted on where you start (new to the language, or a level marked as known) is
  offered only the first two.
- **Course work counts**: a finished lesson (except a grammar lesson, which counts as a grammar lesson), a unit test
  and a section exam are each a point on the [heatmap](Stats-and-heatmap) (once a day each), 20 XP, and a day for your
  streak; "Course lessons" is a [daily goal](Daily-goals) and a row of the [weekly summary](Weekly-summary).
- **Milestones** mark the way ([Milestones](Milestones)): your first lesson, each unit and section, all of a script
  (hiragana, katakana), 100 … 1,000 characters and 50 … 3,000 words of the course, and finishing it.

## After the course

When every unit is done, the roadmap shows **What comes next**: your decks (the course words stay in your daily
reviews), level sessions for the next level's words, the [Reader](Reader), and [grammar](Grammar-lessons)
beyond the course. **Continue course** on the home page links there.

## Offline and Android

The course and your place in it are kept on the device: the roadmap opens offline, and lessons work offline for the
units whose words were loaded while you were online (the current unit and the next one are fetched ahead). The
Android app shows the same pages.

Courses is a feature you can switch off in Settings → Parts of the app; switching it off hides it and deletes nothing. It is
one of the Study place's tiles; you can also pin it to the bottom bar under **Bottom bar** in the home page's edit mode ([Editing the home page](Finding-your-way#editing-the-home-page)).

For developers: [Courses data model](Courses-data-model).
