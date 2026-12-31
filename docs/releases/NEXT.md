# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.15.0's are in
[`v0.15.0.md`](v0.15.0.md).

## Fixes

- An entry's example sentences show the translations in your interface language first: a French learner reading
  English saw the German translations of maison's examples, because the German sentence pack was installed first.
  The same held for every language with sentence packs in two languages (German, Russian, Portuguese, Spanish,
  Italian, English and more).
- Setup's "Find my level" now starts the placement test by itself and goes on to Home when it is answered; Home no
  longer asks again whether you want to find your level. With "Nothing" picked, the result says nothing is marked
  instead of "everything is already marked".
- A course's grammar lesson names its grammar point on its start page ("The four nasal vowels: an/en, in/ain/un, on")
  instead of only "The grammar point".
- Setup's "Use AI features" switch shows only when you have an AI key, like every other AI feature.
- A second teacher review of the Spanish and Portuguese grammar lessons, courses and decks and of the French and
  Italian courses and decks fixed what the first review missed: exercises with two right answers (Spanish 16 written
  *diez y seis*, Portuguese *nem*, *falámos*), out-of-date facts (the NIF tax representative, smoking in Portuguese
  cafés), wrong rules (Italian *il loro padre*, Portuguese *lhe* with *ao senhor*), and the Portuguese grammar
  explained in German, whose exercises had drifted from the English pack's and are now the same.
- A second teacher review of all Chinese, Japanese and Korean courses, grammar lessons and word sets fixed 123
  errors: gap exercises where a "wrong" answer was also right, explanations with a false "always" or "never", and a
  few translations, readings and facts (for example where China's tax refund is paid at the airport).
- **Accessibility of the v0.15 screens**: a screen reader names each card on the courses overview by everything it
  shows, so a spoken command that names the course's line or "Continue" finds it; the practice exam's question
  screens have a page title for screen readers; on a 320 px wide screen the Sayings page and the exam's Back and Next
  buttons no longer make the page scroll sideways.
- **Saved sentence explanations are in your data download.** "Download my data" now includes the answers of
  "Explain this sentence", for information (a restore keeps the server's). They belong to the account, so deleting a
  workspace keeps them; up to 10,000 are kept.
- **A practice exam you were taking is removed from the device when you sign out**, with its answers.
- Changing the interface language, or switching to a workspace in another interface language, no longer flickers:
  the app reloads once, straight away, and draws its first screen only when the bottom bar and the workspace are
  known (no bar of two items, no "Workspace: none" for a moment). After saving a new language, the page opens again
  where you were on it. A start could also reload a second time into the old language from an outdated saved copy of
  your account; it now waits for the server's answer.
- On a phone the Sources tables show one block per source instead of columns cut off at the screen's edge (the
  Licence column was out of sight); Sayings and the legal pages got the usual page margins.
- The French and Italian grammar lessons explained in English no longer compare sounds and grammar with German; where
  a comparison helps, they use English. The lessons explained in German keep their German comparisons.
- The English word levels have the same short name as the other languages' levels: "English levels (estimated)".
- French words that English Wiktionary pronounces only for Paris (nom) and pronominal verbs without a pronunciation of
  their own (s'appeler, from appeler) now show their IPA.
- Anki text import: a first row naming the columns in German, Croatian, Spanish or another interface language
  ("Wort;Bedeutung") is read as column names, no longer imported as a card.
- Card browser: a bulk change made offline now says it needs a connection to your server, instead of only "Could not
  write the cards."
- Words now count as known once their card is mature (holds three weeks), so the Reader, Stats and read-sentence
  cards show a truer known share.
- Longer intervals show months with one decimal (1.5 mths), so Hard and Good no longer look the same.
- Erhua words show joined pinyin (hǎo wánr) after a Chinese dictionary re-import.
- In German and other alphabetic texts, a capitalised word at the start of a sentence is read as the ordinary word
  (Dort, Ich, In).
- German Practice opens in seconds instead of over a minute.
- Practice exams open on the highest level you have studied.
- The collocations drill shows an example in your study language; deck counts get thousands separators.
- Home shows its course card at once after the server restarts: every course is now filled in the background at
  start, where the first visitor waited up to 8 seconds (Korean) with no course and no start offer on Home.
- Chinese words no longer get a wrong reading from HanDeDict lines its editors marked for deletion (大学 showed
  "tài xué" in word maps, with "*** löschen (X)" as a German meaning). Re-import HanDeDict to drop them.
- Smaller wording fixes: "Words that go together" no longer shows a German example in every language; Study all with
  empty decks points to the ready-made decks; a feature switched off by Setup no longer says you switched it off;
  Setup's reading goal is "Reading and grammar"; the journal hides the review limit when there is no Review.
- Chinese: HSK words decks now include their one-character words (好, 是, 我); the characters decks stay as they were,
  and a word you already study keeps its one card.
- Chinese: everyday readings come first for words like 多少, 告诉 and 了 (after the next CC-CEDICT import), and pinyin
  splits 中的 and 去国外 correctly.
- Reader: pasted texts no longer show "Unknown author".
- Second teacher review of the German, English, Russian, Lithuanian and Malay courses, grammar lessons and decks
  (also the versions explained in Croatian): about 550 fixes to facts, translations, wrong answers that were also
  right, and word-order exercises with a second correct order.
- Chinese, Japanese and Korean lessons got 114 smaller improvements from the second teacher review: over-strict
  rules made accurate ("never" where "usually" is true), exercises whose wrong answer was only ruled out by
  punctuation, clearer notes and more natural examples.
- The Kansai-ben course and the Japanese dialect decks got their second review: clearer notes on 食べてもた, 行かれへん,
  Kyoto はる and えらい ("tiring"), and ゲラ / 一回生 spelled as people write them.
- The second teacher review also went through the French and Italian grammar lessons, the travel and culture courses
  and the phrasebooks: about 25 exercises accepted only one word order where a second one is right, or had a second
  right answer, and a few rules were wrong (Italian *fare* + infinitive, French *supprimé* for trains).
- The Spanish, Portuguese, French and Italian grammar lessons explained in English: about 140 rules that were too
  absolute or left out a common exception made accurate (Spanish *dudar* and *como si*, Portuguese *cento*, French
  agreement with *se*, Italian *anche se*). The versions explained in other languages are not changed yet.
- The Italian article lesson no longer gives "il mio zio" as an example (standard Italian says "mio zio").
- Dictionaries: better first meanings for common English words in German and Croatian (an ambulance is a
  Krankenwagen, soccer is Fußball), good evening and good afternoon no longer marked American, Malay sama-sama means
  "you're welcome" first, Lithuanian tiesiai and gegutė added, Russian сто́ить + infinitive explained.

## Upgrading

- The new packs (grammar explained in more languages, practice exams, sayings, word families, words that go together,
  travel and culture courses, phrasebooks, Kansai-ben) are not installed on their own: add them under Server admin →
  Packs.
- Some fixes need a dictionary imported again (Server admin → Packs): JMdict for the dialect labels (until then
  meanings show no dialect label), HanDeDict to drop the lines marked for deletion, and CC-CEDICT for the everyday
  readings and joined erhua pinyin.

## What's new

### Settings are easier to find your way through

- **Search settings** at the top of Settings finds a screen by its name or by what it holds (`pinyin`, `vacation`,
  `dark mode`, `backup`).
- Every row in the Settings list, and the rows under Study and Reading aids, has a line saying what its screen holds.
- **Language** is its own screen under App: the interface language for all workspaces and, below it, the one for the
  workspace you are in (they were under Account and Workspaces).
- Study starts with its own screens (What you already know, Scheduling, Time off, More study options, Daily goals);
  the daily limits say what they do in one line, and the time zone picker opens only on **Change time zone**.
- Fields, labels and headings look different from each other across the app: a field is a filled box with an edge
  all round, its label is in the text colour above it, and section headings are larger, bolder and in sentence case.
- **Appearance** shows the themes as small colour tiles with the name under each, and only the themes of the mode
  you use (both rows on System).
- **Hints** are set once for all card types (**All cards**); the per-card-type list opens on **Choose per card type**.
- **Keyboard and lookup** folds the shortcut groups you rarely change; a group with a changed key stays open.
- **Visual aids** lists only the aids that apply to the workspace's language.
- The study window's limits are called **Limits per session** and link to the daily limits in Settings.
- Settings is grouped by what you want to do: Learning, Your app, Workspaces and content, Account, Help, and Server
  for administrators. Screens have plainer names (Daily study, Cards and hints, Look and feel, Parts of the app,
  Keyboard shortcuts, Dictionaries, Developer access, Profile and sign-in).
- Server admin is a list in six groups (People, Sign-in and security, Learning content, Server, Community and
  feedback, Maintenance), each page with a line saying what it holds; Settings search finds admin pages too (try
  "smtp" or "invite").
- Daily limits save as you change them; Time off offers 1 week, 2 weeks, no end date or a date.
- Parts of the app can switch Community off.
- Notifications warn when reminders are on but nothing can reach you; quiet hours start at 22:00–07:00.
- Admin: the Email form names the missing field; a new account shows its user name and temporary password to hand
  over, with Copy both.
- Shorter explanations across Settings and admin.

### A new look

- Home is about half as tall: without your own layout it shows Continue course, your study plan and this week;
  today's goal sits on the date line, and the level check and milestone notes are one small line each.
- Entry pages put meanings first, show three example sentences with "Show N more", and group characters, parts and
  strokes on the side.
- Study sessions, course lessons, Practice rounds, practice exams and Setup have the whole window: no top bar and no
  bottom bar while they run.
- Courses are a compact list, with the base course boxed at the top.
- Tags are soft filled labels; one-of choices (Length, Bar/Pie, Light/Dark) are segmented controls.
- The Study all sheet starts with what and how much, then Start, then the card types to mix in.
- Setup has three steps: languages, where you start, and your day (daily goal, what you want to study, light or
  dark). Theme families are in Settings.
- Every place opens with its name as the title; the Dictionary's other pages are a list of rows.
- Progress gathers Your week, Milestones and Your year in one list near the top; Community shows a start screen when
  you are in no group.
- The mistake notebook shows the word on every row, with one short line for the mistake and how often you have got
  it right since.
- The deck list and deck pages no longer repeat counts; an empty deck shows no buttons that do nothing.
- On a word's page, the study status, suspend (now a pause icon) and the other actions fit on one line on a phone.
- Meanings show cross-references as plain words and measure words as "Measure words: 个 · 份".
- Page titles have one size everywhere, and section lines are quieter.
- A switched-off feature's page has a "Turn it on in Settings" button.
- Smaller fixes on Search, Courses, practice exams, the Reader home, Listen hands-free, the weekly card, Your year and
  Community.

### Interface languages

- **The interface in Traditional Chinese** (#143). qinqin now speaks 繁體中文 with Taiwan wording (帳號, 設定, 伺服器,
  「」 quotes): the web app, the server's mails, the Android widget and shortcuts, and the first-run screen. A browser
  or phone set to zh-TW, zh-HK or zh-MO gets it on its own; anyone can pick it in Settings → Account (Interface
  language). Converted from the Simplified Chinese interface and reviewed by AI agents acting as Taiwan localisers;
  no person has read it yet.
- **The interface in French, Italian, European Portuguese and Russian.** qinqin now speaks Français, Italiano,
  Português (European Portuguese) and Русский: the web app, the server's mails, the Android widget and shortcuts,
  and the first-run screen. A browser or phone set to one of these languages gets it on its own (a Brazilian
  Portuguese device gets the European Portuguese interface); anyone can pick it in Settings → Account (Interface
  language). Translated and reviewed by AI agents acting as native-speaker teachers; no person has read it yet.

### Grammar and courses

- Courses can now offer grammar explanations in up to 16 languages (was 8), one for every interface language.
- Chinese and Japanese grammar lessons can now be read explained in German, Croatian, Korean, Spanish, Russian and in
  each other's language (Chinese grammar in Japanese, Japanese grammar in Chinese); Korean grammar in Croatian,
  Japanese, Chinese, Spanish and Russian. Each pack was written for speakers of that language, comparing with their
  own language and warning about look-alike words (for example kanji words that mean something else in Chinese), and
  reviewed by AI agents acting as teachers until a round found no errors, not yet by a person.
- Spanish, European Portuguese, French and Italian grammar lessons can now be read in Croatian, Russian, Chinese,
  Japanese and Korean, and each also in the other three of these languages, comparing with the reader's language.
  Written by AI and reviewed by AI teachers, not yet by a person.
- German grammar is now also explained in Spanish, French, Italian, Portuguese, Russian, Chinese, Japanese and
  Korean; English grammar in Spanish, French, Italian, Japanese, Korean, Portuguese, Russian and Chinese; Russian
  grammar in Croatian, Lithuanian, Chinese, Spanish, French, Italian and Portuguese; Lithuanian grammar in German,
  Croatian, Spanish, French, Italian and Portuguese; Malay grammar in German, Croatian, Chinese, Spanish, French,
  Italian and Portuguese. Each was written for speakers of that language and reviewed by AI teachers, not yet by a
  person. The courses open the lessons in the workspace's explanation language.
- **Kansai-ben** (#1041): a specialised course beside the Japanese course on the speech of Osaka, Kyoto and Kobe
  (sounds and pitch accent, や, へん and ひん, はる, the changed verb forms, everyday words, shop talk, boke and
  tsukkomi, Kyoto speech), every Kansai line with its standard form; two ready-made decks (Kansai-ben everyday words,
  Kyoto speech) under Flashcards → Ready-made decks; and dictionary meanings JMdict marks as a dialect now carry a
  label such as **Kansai dialect** on the word page and in the Reader popup.
- French, Italian and English get a travel course, a culture course and a phrasebook each, like the other study
  languages: France, Italy and the United Kingdom, with English and German explanations (English: German and
  Croatian). Reviewed by agents acting as native-speaker teachers, not yet by a person.
- A course you haven't started suggests where to begin from your cards ("Start at ≈ HSK 3"); you can still start at
  the beginning.

### Practice exams

- **Practice exams in Spanish, French, Italian, English and Russian (A1 to B2).** These workspaces get Practice →
  Practice exams at A1, A2, B1 and B2 (`es-exam-a1` … `ru-exam-b2`; about 16 full exams per level; 65 minutes at B1,
  75 at B2), in the style of the DELE (the Spanish of Spain), the DELF (the French of France), the CELI (standard
  Italian), the Cambridge English exams (British English) and the TORFL (ТРКИ): words and grammar for the gap, a
  short text with numbered gaps, short messages, notices to match to people's situations, a longer text (and at B1
  and B2 an article), three choices marked a, b, c, no listening part. Explanations are in English and German
  (English exams: English, German and Croatian), and the report links the grammar lessons to repeat. Every question
  is written for qinqin (CC BY-SA 4.0), none taken from an exam paper; written and checked by AI agents (blind
  solvers and native-speaker teacher reviews), not yet reviewed by a native speaker; scores are estimates.
- **More TOPIK II practice exams.** The TOPIK II reading pack (`ko-exam-topik2`) grows from 250 to 800 questions
  (version 1.0), about sixteen full exams of 50 questions with no question repeated, up from five. The new questions
  were checked like the first ones, not yet by a native speaker.

### Reader

- **Audiobooks in the Reader**: a new Audiobooks tab on the Sources page lists public-domain books recorded by
  LibriVox volunteers, 24 books in nine languages: German, English, French, Spanish, Italian (Pinocchio, Alice),
  Portuguese (Eça de Queirós, Ana de Castro Osório), Russian (Dostoevsky's White Nights), Japanese (Akutagawa's
  杜子春, Dazai's グッド・バイ) and Chinese (Lu Xun's 阿Q正傳), plus Kafka, O. Henry, The Velveteen Rabbit, Alarcón and
  La Fontaine's fables. Add one to your library and Read aloud plays the real recording, marking each sentence as it
  is read; tap a word to look it up as usual. The recording is fetched from archive.org by your server the first time
  a chapter is played. Texts come from Project Gutenberg, Aozora Bunko and Wikisource, and each chapter links to its
  source.
- **Easy reading for French, Italian and English** (British): fifteen graded texts each (five at ≈ A1, A2 and B1) and
  three longer stories in five chapters (a trip, a festival, a move for a new job), with three questions after each
  text or chapter, as the other study languages have. English texts' questions have no "Show in English".
- German: the Reader reads inflected forms as their word (war → sein, Pläne → Plan, besser → gut), so they no longer
  count as unknown.

### Dictionary and search

- **Words that go together in eight more languages.** The entry page's typical phrases and the collocation drill now
  cover Korean (from the Basic Korean Dictionary's phrase examples: 의견을 밝히다, 손을 빌리다), Russian, English, French,
  Italian, Spanish, Lithuanian and Portuguese (from English Wiktionary's short examples: *llamar la atención*,
  *банковский счёт*), besides Chinese, Japanese and German. The Spanish and Portuguese lists are still small.
- French and Italian now have sayings and idioms (about 490 French and 830 Italian, from English Wiktionary) and
  word families on entry pages (about 27,000 French and 46,000 Italian links).
- French, Italian and Portuguese entry pages also show the sayings that use the word after *l'*, *d'* and other
  elided words (*enclume* finds *entre le marteau et l'enclume*); the saying packs are imported again once after the
  update.
- A server admin can set a default dictionary order per study language (Server admin → Packs → Default dictionary
  order). Everyone who has not put their dictionaries in their own order sees it, and Setup's meaning choice starts on
  it; Settings → Dictionaries has **Use the default order** to go back to it after reordering.
- Search follows your dictionary order: among words a meaning finds equally well, those from your first dictionary
  come first (the server's default order when you have none of your own), and each result's meaning comes from your
  first dictionary. How well the meaning matches still decides first. Offline search does the same.
- The dictionary searches as you type, after a short pause; Enter still searches at once. With an input method
  (pinyin, kana) it waits until you have chosen the characters, and the rows shown stay until the next ones arrive.
- Flashcards show the meanings in your meaning language only (the language of the first dictionary in your order): a
  Chinese card with English meanings no longer also lists HanDeDict's German ones. Other languages show when yours
  has no meaning for the word; the word's page keeps them all.
- The reader's selection popup labels its colour circles "Highlight".
- Starter mode for Chinese shows the word's characters on the answer from the first card, while the front still asks
  with pinyin alone, so you have seen the characters before a card shows them on the front.
- **Faster grammar and Health pages.** The grammar list is now sent compressed and only once while no grammar pack
  changes (a repeat visit gets "not modified"), and the Sources page no longer downloads every lesson of every
  language. Settings → Admin → Health runs the slow database checks in the background about once a day instead of
  reading the whole database at each visit (12 s with every language installed), says how old they are, and "Check
  again" runs them now.
