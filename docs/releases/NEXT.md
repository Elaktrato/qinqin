# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.14.0's are in
[`v0.14.0.md`](v0.14.0.md).

## Upgrading

- Chinese characters take their everyday reading first only once the Chinese dictionary is imported again:
  reinstall CC-CEDICT under Packs (or run `qinqin seed`) after the update.
- The pictures of the Korean Starter words come with the picture packs built into the image (`images-openmoji`,
  `images-mulberry`), which a server installs on its first start and never refreshes by itself: on a server that was
  running before the update, run `qinqin seed` (Docker: `docker compose exec qinqin qinqin seed`) so the Korean words
  get their pictures. The same goes for the pictures of the other changes below: run `qinqin seed` once after the
  update to get them.

## New

- **Top decks leave out regional and old words.** The Top 500/1000/2000 starter decks now skip a word the dictionary
  marks as regional (Tuscan *babbo* beside *papà*; French words of Quebec or Belgium) or as an old spelling (*giuoco*
  for *gioco*, Spanish spellings no longer used), and take the common word written the same way when there is one,
  as they already did for Brazilian Portuguese and American English words.
- **Explain this sentence in the Reader.** The lookup of a word in a book, and the selection bar on a phone, can ask
  your AI key to explain the sentence: a translation, every word with its reading, meaning and role, and the grammar
  points, each linked to the installed grammar lesson that teaches it. The answer is saved, so the same sentence costs
  only once.
- **French as a study language (first step).** A French workspace reads its texts word by word with the French flag
  and a voice of France, and a lookup of an elided word reads each piece: *l'homme* gives *l'* (the) and *homme* (man),
  *qu'il* gives *qu'* and *il*, while *aujourd'hui* stays one word. The Reader's free libraries list Project Gutenberg's French books. A pronoun joined by a hyphen is looked up
  on its own (*dit-il*: *dit* and *il*; *qu'est-ce*), and *coeur* typed without the ligature finds *cœur*
  (a dictionary kept offline on a device before this update does so once it is downloaded again). The French dictionaries (about 107,000 words with
  France's pronunciation, verb tables, English and German meanings, and a form index that leads *allait* to *aller*)
  install under Server admin → Packs; a word used only in Quebec, Canada, Louisiana, Belgium, Switzerland or Africa is labelled regional. French example sentences from Tatoeba (with English or German
  translations), a frequency list behind the Top decks and estimated A1–B2 levels (not official DELF or DALF levels)
  come with them.
- **Phrasebook.** Courses has a **Phrasebook** for each study language: about 300 travel sentences in 14 situations
  (from the pharmacy and the train station to allergies and emergencies), each with its reading, its meaning, audio
  and a **Show this** button that fills the screen in large type for the person you talk to. It works offline once
  opened, and **Keep audio offline** saves a situation's server-voice audio on the device. Written for qinqin and
  reviewed by agents acting as native-speaker teachers (CC BY-SA 4.0); run `qinqin seed` once after the update
  (Docker: `docker compose exec qinqin qinqin seed`) to install the phrasebooks.
- **Printable study sheets.** Export on a deck page or in the card browser now also offers **Print or save as PDF**:
  a word list (with the meanings or the words left blank to test yourself on paper) or, for Chinese and Japanese, a
  writing sheet with each character's stroke order and practice boxes to trace and fill. The Android app prints
  through Android's print screen (also for the practice exam report), so it needs the new app version; an older app
  warns on its first screen that the server uses a feature it lacks.
- **Your year in review.** Progress → **Your 2026 in review** looks back at a calendar year: days studied, time,
  reviews, new cards, words known and the longest streak, a chart of time, reviews, new cards, reading or points by
  day, week or month (tap a column to read it), your weekly rhythm, every day of the year shaded, when in the day you
  study, how you answered, your hardest words, records and most read books. It fits a few weeks of data too.
- **Listen first in the Reader.** The new eye button beside **Read aloud** reads a chapter to you with the text
  blurred, then you show the text when you are ready, so any book or graded story becomes listening practice. Every
  graded reader (all nine languages that have them) now ends each chapter with three questions about it, in the
  text's language with an English translation on tap, checked on your device without an AI key.
- **Similar words.** Words with a similar meaning that are easy to mix up, side by side: 知道 · 认识, 知る · 分かる,
  wissen · kennen, ser · estar, say · tell and about a hundred more pairs in Chinese, Japanese, German (explained in
  Croatian too), Spanish, Portuguese, Russian, Korean, English, Lithuanian and Malay. A new Practice drill asks which
  word fits a sentence and then shows when to use which; pairs you get wrong come back sooner. A word's page shows its
  comparison under Similar words. It needs no cards.
- **Italian as a study language (first step).** An Italian workspace reads its texts word by word, and a lookup of an
  elided word reads each piece: *l'uomo* gives *l'* (the) and *uomo* (man), *dell'acqua* gives *dell'* and *acqua*,
  with the typographic apostrophe (l’uomo) too, while *po'* stays one word.
- **Italian dictionaries.** Italian words with the IPA of Italy, gender, plurals and full conjugation tables (with
  avere or essere), meanings in English or in German (words of a region labelled, never taught as the norm), example
  sentences from Tatoeba, a frequency list behind the Top decks and estimated A1–B2 levels (not official CILS, CELI or
  PLIDA levels). Conjugated forms, plurals and elided words lead to their word in the Reader and in search.
- **Italian grammar lessons.** An Italian workspace gets 100 grammar lessons explained in English or in German: nine
  on sounds and spelling (with IPA: open and closed e and o, double consonants), then ≈ A1 to B1, from articles and
  the present tense to the passato prossimo, pronouns, the congiuntivo and if clauses, each with fill-the-gap practice
  and, where the word order is fixed, word-order practice. Standard Italian is taught; regional forms are named as
  regional. Written for qinqin by an AI model and reviewed by agents acting as native teachers; no person has reviewed
  them yet.
- **French grammar lessons.** A French workspace gets 101 grammar lessons explained in English or in German: ten on
  sounds and spelling (with IPA: nasal vowels, silent letters, liaison and elision), then ≈ A1 to B1, from articles
  and the present tense to the passé composé and the imparfait, pronouns, the subjonctif and if clauses, each with
  fill-the-gap practice and, where the word order is fixed, word-order practice. The French of France is taught;
  Belgian and Swiss forms are named as regional. Written for qinqin by an AI model and reviewed by agents
  acting as native teachers; no person has reviewed them yet.
- **Italian theme decks and course.** An Italian workspace gets eight decks under Ready-made decks, in standard
  Italian: survival words and phrases (*prego*, *permesso*, *mi scusi*), numbers and time, family, food, drink and the
  bar (*cornetto*, *scontrino*, *coperto*), forms of address (*tu*, *Lei*, *voi*), getting around (*binario*,
  *convalidare*, *coincidenza*), and false friends for English speakers (*camera*, *parente*, *noioso*) and for German
  speakers (*caldo*, *burro*, *cappotto*). The Course page has an Italian course from the first sounds to ≈ B1: a start
  section on sounds and spelling with first phrases and numbers, then ≈ A1 (11 units), ≈ A2 (16) and ≈ B1 (15), each
  level unit with a reading text set in Italy (Bologna, Turin, Naples, the Dolomites …) in English and German, and the
  German grammar lessons in a German interface. Its words come from the Italian level list, grouped by topic with the
  new Italian topic labels. Drafted by an AI model and reviewed by agents acting as native teachers of Italian; no
  person has reviewed them yet. An update of the Italian dictionary puts the meaning a learner needs first on several
  hundred words (*cassa* "till" before "case", *penna* "pen" before "feather").
- **Italian Starter words.** Starter mode now covers Italian: 150 everyday words with pictures, each starting as a
  picture with the word and its article (il gatto, lo zaino, l'acqua), so you learn the gender with the noun. Chosen and
  reviewed by agents acting as teachers of Italian.
- **Italian practice drills.** Practice in an Italian workspace gets Noun gender (il or la, lo or la, un or un' by the
  noun's first sound), Plurals (amici, amiche, camicie, problemi, città, uomini), Verb forms (present, imperfetto and
  futuro semplice) and the conjugation trainer (present, imperfetto and futuro on at the start; passato remoto,
  condizionale and congiuntivo to switch on). The word page names the Italian tenses (passato remoto, futuro semplice)
  and writes the negative imperative with non. The word lists were reviewed by agents acting as native teachers.
- **French Starter words.** Starter mode now covers French: 150 everyday words with pictures, each starting as a
  picture with the word and its article (le chat, la maison), and where l' hides the gender, the gender after it
  (l'eau (f.), l'arbre (m.)), so you learn the gender with the noun. Chosen and reviewed by agents acting as teachers
  of French; no person has reviewed them yet.
- **French practice drills.** Practice in a French workspace gets Noun gender (le or la; un or une before a vowel or
  an h), Plurals (bateaux, bijoux, chevaux, travaux, le bras, les bras, yeux), Verb forms (présent, imparfait and
  futur simple, with j' before a vowel) and the conjugation trainer (présent, imparfait and futur simple on at the
  start; passé simple, conditionnel and subjonctif to switch on). The word page names the French tenses (passé simple,
  futur simple, subjonctif imparfait), the participe passé and the participe présent. The word lists were reviewed by
  agents acting as native teachers; no person has reviewed them yet.
- **French theme decks and course.** A French workspace gets eight decks under Ready-made decks, in the French of
  France: survival words and phrases (*bonjour*, *excusez-moi*, *de rien*), numbers and time (*soixante-dix*,
  *quatre-vingts*), family, food, the café and the restaurant (*un crème*, *l'addition*, *une carafe d'eau*), tu, vous
  and politeness (*tutoyer*, *la bise*), getting around (*composter*, *le quai*, *le péage*), and false friends for
  English speakers (*librairie*, *actuellement*, *location*) and for German speakers (*gymnase*, *blouse*, *recette*).
  The Course page has a French course from the first sounds to ≈ B1: a start section on sounds and spelling with first
  phrases and numbers, then ≈ A1 (11 units), ≈ A2 (15) and ≈ B1 (14), each level unit with a reading text set in
  France (Lyon, Toulouse, Marseille, Strasbourg, Brittany …) in English and German, and the German grammar lessons in
  a German interface. Its words come from the French level list, grouped by topic with the new French topic labels.
  Drafted by an AI model and reviewed by agents acting as native teachers of French; no person has reviewed them yet.
  The French meaning packs are updated with about 340 fixes from these reviews (*argent* now "money" before "silver",
  *assiette* "plate"; German translations in place of definitions): download them again under Server admin → Packs.
- **French news feeds.** The Reader's suggested feeds now include French ones from France: RFI's Journal en
  français facile (the day's news in simpler French), then France 24 and franceinfo.
- **English dictionary packs.** English can be installed as a study language with about 90,000 words: British spelling
  and Received Pronunciation IPA, American words and spellings labelled ("American spelling · in Britain: colour")
  with the American IPA beside the British one, English definitions, German and Croatian meanings, and a form index
  that leads *went* to *go*. Built from English and German Wiktionary (CC BY-SA 4.0); install them under Server admin →
  Packs.
- **Sayings and idioms.** A new page under the dictionary search lists the sayings of the language you study: Chinese
  chengyu, Japanese yojijukugo, proverbs and idioms (about 7,000 Chinese and English ones, 3,400 Spanish, 1,200 German,
  Japanese and Portuguese, fewer for Russian, Korean, Malay and Lithuanian), each with its reading, what it says word
  for word, what it means, examples and where it comes from, searchable and ready to add to a deck. Entry pages show
  the sayings that use the word. From English Wiktionary (CC BY-SA 4.0); run `qinqin seed` once after the update to
  install the saying packs.
- **Words that go together.** Chinese, Japanese and German entries show the word's typical phrases (打电话,
  電話を切る, *eine Entscheidung treffen*) with the partner in bold, and Practice gets a drill that hides one part of
  a phrase and asks for it. The phrases come from Wiktionary and JMdict (CC BY-SA 4.0). Run `qinqin seed` once after
  the update (Docker: `docker compose exec qinqin qinqin seed`) to install the collocation packs.
- **English word frequency and example sentences.** The pack `en-frequency` (from FrequencyWords, CC BY-SA 4.0) ranks
  English words for the new-card order and the Top 500/1000/2000 starter decks, which leave out words of North
  America only; Tatoeba's English sentences with German or Croatian translations (CC BY 2.0 FR) come as
  `en-sentences-tatoeba-de` and `en-sentences-tatoeba-hr`. About 3,400 entries of frequent words (some 3,160 words) that
  Wiktionary gives no Croatian translation for get Croatian meanings written by an AI and checked once by teacher agents (`en-hr-ai`, labelled
  AI-written).
- **English levels.** About 6,000 English words placed at estimated levels ≈ A1 to B2 (not an official CEFR list:
  qinqin's own estimate, made by agents acting as teachers of British English) give an English workspace level decks
  under Ready-made decks and a level check (`en-levels`, bundled). The English packs move to the `data-2026-12-25`
  release, with the everyday meaning first in German and Croatian; the dictionary packs then to `data-2026-12-25.1`,
  with the meaning fixes of the deck, course and topic reviews (British senses first, a word's usual part of speech
  first: *daily*, *fur*, *sum*, *submarine*).
- **English course.** A course of British English for German and Croatian speakers, from the first sounds (th, w and
  v, vowel length, the British r, stress and weak forms) to about B1: 39 units with every A1–B1 grammar lesson and a
  short reading text in each, translated into German and Croatian. Reviewed by agents acting as teachers, not yet by
  a person.
- **English in the Reader.** A contraction is read as its parts: *it's* is *it* and *'s*, *we'll* *we* and *'ll*,
  *didn't* *did*, while one the dictionary has whole stays one (*don't*, *can't*, *o'clock*). The Reader suggests
  English news feeds: BBC Learning English's 6 Minute English (B1–B2), then BBC News.
- **English theme decks.** Ten ready-made English decks under Ready-made decks: survival words and phrases,
  numbers and time, family and people, food and drink, home and town, everyday verbs, describing words in pairs,
  British and American words, and false friends for German and for Croatian speakers (become is not bekommen,
  eventually is not eventualno), each explained in English, German and Croatian. Reviewed by agents acting as teachers,
  not yet by a person.
- **English grammar.** 113 grammar lessons for British English, explained in German or in Croatian (the same lessons
  and examples, so a workspace shows them in its explanation language): seven pronunciation lessons with British IPA,
  then ≈ A1 to B2, with fill-the-gap and word-order exercises. Written by an AI model and reviewed by agents acting as
  teachers of English and native German or Croatian speakers, not yet by a person.
- **Word families on the entry page.** German, Russian, Spanish and Portuguese words show the words made from the
  same root (*Fahrer*: *fahren*, *Fahrt*, *Abfahrt*, *Fahrzeug*...), the most frequent first, each with its meaning
  and a link, so one word helps you learn several. The links come from English Wiktionary (CC BY-SA 4.0). Run
  `qinqin seed` once after the update (Docker: `docker compose exec qinqin qinqin seed`) to install the word family
  packs.
- **Listen hands-free.** Flashcards → **Listen hands-free** reads your words out one after the other, the due
  ones first: the word, a pause to answer in your head, then its meaning, read in the language it is written in,
  optionally the word again and an example sentence with its translation. Play, pause and skip from the page or the
  lock-screen controls; the screen stays on while it plays. Nothing is graded. Each session also introduces 3 new words
  from your course (or the Starter set; set it to 5 or None): each is heard twice, then left as a new card.
- **A natural voice for German, English, Spanish, Portuguese and Russian.** Server admin → Packs → Available to
  install now offers Piper voices: Kerstin (female) and Thorsten (male) for German, Cori (female, British) for English,
  Davefx (male) for Spanish, Tugão (female) for European Portuguese, Natasha (female) and Denis (male) for Russian, one
  pack per voice (about 63 MB each). The server makes the speech itself, so play buttons, Say it and Listen
  hands-free sound the same on every device. Settings → Sound and speaking can play a sample sentence in these
  languages, with the natural voice or the AI voice. Croatian, Lithuanian, Malay and Korean have no such voice yet and
  keep the AI or device voice.
- **More German drills.** Practice gains five German drills: **Cases** (your nouns in short sentences: für den
  Hund, mit dem Hund, wegen des Hundes), **Plurals** (der Hund → die Hunde, against Hünde, Hunden, Hünder),
  **Adjective endings** (mit einem guten Freund, kalter Kaffee), **Separable verbs** (Ich rufe dich morgen an, not
  Ich anrufe dich; with dass and in the perfect, and verbs like verstehen that never split) and **Word order** (tap
  the blocks of a sentence into order: the verb second, at the end after weil and dass, A1 to B1). Meanings and
  translations are in Croatian when the app is in Croatian, else in English.
- **Sound pairs.** A new listening drill in Practice for Korean, German, Russian, Spanish, European Portuguese and
  Japanese: a word plays with no text and you pick it among two or three words that differ in one sound (불 · 뿔 · 풀,
  Miete · Mitte, был · бил, pero · perro, mala · malha, おばさん · おばあさん). Afterwards you can play the words side
  by side. It needs no cards.
- **English as a study language (first step).** An English workspace now has an EN badge and prefers a British voice,
  and is ready to read words whole, show IPA with the answer and find café when you type cafe once English
  dictionaries are installed. British
  English is taught; American spellings and pronunciations will be shown with a US label.
- **Starter words for German.** A German workspace gets the Starter set: 161 everyday words with pictures (die
  Katze, das Brot, der Bahnhof, schlafen...), each shown first with its picture and, for a noun, its article, then with
  the picture as a hint, then as a normal card. It works with English or Croatian meanings. Chosen for qinqin and
  reviewed by agents acting as teachers of German for English and Croatian speakers, not yet by a person.
- **Starter words for English.** An English workspace gets the Starter set: 163 everyday words with pictures (cat,
  bread, trousers, railway station, sleep...), each shown first with its picture and the word as written, then with
  the picture as a hint, then as a normal card. British English is taught (biscuit, autumn, mobile phone). It works
  with English definitions or German or Croatian meanings. Chosen for qinqin and reviewed by agents acting as teachers of British English
  for German and Croatian speakers, not yet by a person.
- **Picture hints for many more beginner words, in every study language.** About 4,700 common words got a picture,
  each chosen by two teacher reviews: German now has pictures, and Korean, Spanish, Portuguese, Russian, Lithuanian
  and Malay have them well beyond their Starter words (Korean beginner words from 6% to 29%, Spanish A1 from 20% to
  41%). In Chinese and Japanese, about 1,050 wrong pictures are gone and about 100 were swapped for a fitting one
  (a "pupil" that showed an eye now shows a student, a baseball "bat" that showed the animal now shows a cricket bat and ball).
- **qinqin's code is now under the GNU AGPL v3.0 or later** instead of MIT. Running qinqin for yourself or
  others is unchanged; whoever passes on qinqin or runs a changed copy as a service for others must share its source
  under the same licence. Releases up to v0.14.0 keep MIT. The content the project writes (courses, grammar
  lessons, decks, graded readers, exams, Starter words, themes, drill data) moves from CC BY 4.0 to CC BY-SA 4.0, so
  adaptations must be shared alike; copies made before keep CC BY 4.0. Third-party data packs keep their own licences
  (`LICENSING.md`).
- **Course words show the meaning the unit means.** A specialised course can now name the exact dictionary entry of a
  word (Korean 약 is medicine, not anger) and the meaning its lessons show (Portuguese talão: receipt, not heel). The
  travel and culture courses use it to bring back words they had to leave out.
- **Base course words with the right meaning.** The Korean level lists now hold each homonym on its own (약 the
  medicine and 약 "about", not only 약 anger), and the Portuguese and Spanish ones name the word they mean where a
  spelling has several (*sumo* juice, not "highest"; *vale* "okay", not "voucher"; *de* the preposition, not the
  letter): 78 Portuguese and 136 Spanish words. Needs the new `ko-levels`, `pt-levels` and `es-levels` data.
- **Business and work courses.** Three new specialised courses (A2–B1): **Business Chinese** (meetings, WeChat and
  email, figures, negotiating, business dinners, trade fairs, the job interview), **German for work and daily life**
  (applying, the work contract, emails, being ill, the Bürgeramt, renting, money and family paperwork; explained in
  English and Croatian) and **Portuguese forms of address and paperwork** (tu, você and o senhor, letters, the NIF,
  the SNS, residence papers, renting, the bank and bills; explained in English and German). The keigo course gains
  two units: internal email and chat, and 報連相 with seating order (上座・下座). Reviewed by agents acting as native
  teachers, not yet by a person.
- **Two Japanese wordplay and fiction courses.** **Role language in Japanese fiction** (役割語, N4–N3): how old
  professors (わしは…じゃ), young ladies (〜ですわ), samurai (拙者…でござる), tough guys and dialect characters talk in
  manga, anime and games, always beside what a real person says. **Number wordplay** (語呂合わせ): reading numbers as
  words, from 4649 (よろしく) and 39 (サンキュー) to the days of the year, phone numbers, old pager codes and the
  mnemonics for history dates and √2. Reviewed by agents acting as native teachers, not yet by a person.
- **Dictionary corrections are shared under CC BY-SA 4.0** when the corrected dictionary is not itself share-alike
  (it was CC BY 4.0). A correction of a share-alike dictionary such as CC-CEDICT keeps that dictionary's licence.
- **Travel courses.** Japanese, Chinese, Spanish, German, Korean, European Portuguese, Russian, Lithuanian and Malay
  each get a specialised travel course beside the base course: 12 units from the airport and tickets to the café,
  shopping, small talk, the pharmacy, lost things and complaints, with local tips, the words of each scene, sentences
  to build and a short dialogue. Explained in English (Spanish, Korean, Portuguese and Russian also in German, German
  also in Croatian). Written for qinqin and reviewed by agents acting as native teachers, not yet by a person.
- **Culture courses.** Every study language also gets a specialised culture course (A2–B1): greetings and names,
  politeness, visiting a home, the table, family, school and work, gestures and superstitions, free time, the shape of
  the year, regions and dialects, things everyone knows and life today, each with notes, the words of the topic,
  sentences to build and a short reading text. Explained in English (Spanish, Korean, Portuguese and Russian also in
  German, German also in Croatian). Reviewed by agents acting as native teachers, not yet by a person.
- **Starter mode for Spanish (#207).** A Spanish workspace now gets Starter mode and its offer on Home: the 151
  everyday words of the Spanish of Spain with pictures (coche, zumo, móvil, patata …). Each card shows the picture and
  the noun with its article, so you learn its gender with it (el gato, la casa, las gafas, and el agua, as Spanish says
  it), then the word with the picture as a hint, then the normal card; the IPA stays on the back. The words come from
  the Spanish dictionary packs (`es-words` with `enwiktionary-es-en` or `dewiktionary-es-de`).
- **Specialised courses and a courses overview.** **Courses** now opens an overview with one card per course of your
  workspace's language: the base course (the course you had) first, then specialised courses for one situation or
  use, which mix words, grammar, notes and dialogues. Your progress in the base course stays as it was. Cards have room
  for a picture; until a course has one, the card shows a word for it. The course you open last is the one **Continue
  course** on Home follows. The roadmap's course picker is gone.
- **Conjugation trainer for German, Spanish, Portuguese, Russian and Lithuanian.** Practice → Conjugation, so far
  Japanese only, now drills the verbs you study in these languages too: it names a tense and a person (hablar,
  pretérito indefinido, tú ___) and you type the form, or, for a new verb, it shows a form and you pick whose it is.
  Russian stress marks, ё and Lithuanian accent marks are optional; Spanish and Portuguese accents count. Choose the
  tenses in Settings → Study → More study options → Conjugation (present and the common past are on at the start, and the future too in Russian and Lithuanian).
  German verbs have tables only in the German Wiktionary dictionary (Croatian meanings) for now.
- **Korean, from Hangul to the intermediate level (#209).** Korean is now a study language from its first letter to
  the intermediate level, and an interface language. A Korean workspace (South Korea's flag) has the Basic Korean
  Dictionary (한국어기초사전) with English or Spanish meanings and English Wiktionary's words beside it, each word's
  standard pronunciation in Hangul where it differs from the spelling (never a romanization), the Hangul trainer, a
  course whose start section teaches Hangul, grammar lessons in English and German, ready-made level, Top 500–2000,
  theme and Hanja decks, Starter mode, three drills and conjugation, and the Reader and browser add-on with whole-word
  lookup (학교에서 opens 학교). The Korean taught is the standard language of Seoul; the levels are the dictionary's
  own, not TOPIK levels. The dictionary, its meanings, the levels, the frequency list and the example sentences are
  remote packs that `make data` and the image fetch; everything else comes with the server. What was written for
  qinqin was written by an AI model and reviewed by agents acting as native Korean teachers, not yet by a person. German
  meanings for the 11,094 beginner and intermediate words were written by an AI model (pack `ko-de-ai`, labelled AI)
  and reviewed word by word by AI agents acting as teachers, not by a person. In detail:
- **The interface in Korean.** qinqin now speaks 한국어: the web app, the server's mails, the Android widget and
  shortcuts, and the Android first-run screen. A browser or phone set to Korean gets it by default; anyone can choose
  it in Settings → Account (Interface language) or per workspace. Translated and reviewed by AI agents acting as
  native teachers; no person has reviewed it yet (`docs/i18n/ko/`).
- **Korean search** (#209): in a Korean workspace, the Revised Romanization finds a word (`saram` finds 사람) and so do
  its initial consonants (`ㅅㄹ` finds 사랑), as in a Korean dictionary; typed answers on cards do not judge spaces
  (공부 하다 is right for 공부하다), and Hangul pasted as separate letters is read as the syllables it spells.
- **The Korean word page** (#209): the standard pronunciation in brackets wherever it differs from the spelling
  (학교 [학꾜], 값 [갑]; not for 나무), on the word page, in the popup, in search and on cards; a Sino-Korean word's Hanja
  (學校) and a loanword's source form under the headword; the Basic Korean Dictionary's own learner level as a tag (not
  TOPIK); the dictionary's sample forms folded under Forms, its related words as links, and grammar expressions
  (-거든요) marked as such.
- **Korean word forms** (#209): the Reader and the lookup take Korean particles and endings off a word (학교에서는 →
  학교, 먹었어요 → 먹다, 공부했습니다 → 공부하다), irregular verbs included, and say which endings they took off. A rule
  table of the bundled `ko-lemma` pack; its labels were reviewed by AI agents acting as Korean teachers.
- **Korean in the Reader** (#209): a Korean workspace now takes books, texts, pages and epubs, counts their words by
  dictionary form in the Words tab (학교에서는 counts for 학교, 먹었어요 for 먹다), and has the translation exercises;
  the browser add-on looks Korean words up the same way. The lookups need the Korean dictionary packs. No Korean news
  feeds yet.
- **Korean levels, frequency and more words** (#209): the Korean data builds now include the Basic Korean Dictionary's
  own learner levels as level decks (Beginner, Intermediate, and Advanced split into its 2,000 most frequent words and
  the rest; not TOPIK levels), a word frequency list from film and TV subtitles that gives Korean workspaces their Top
  500, 1,000 and 2,000 decks, and about 11,600 words from English Wiktionary that the dictionary lacks, with their
  English meanings. They come as remote packs; the frequency ranks are not yet reviewed by teachers.
- **Korean example sentences** (#209): the Korean data builds now include Tatoeba's Korean sentences with English or
  German translations, up to five under each dictionary word, shortest first. Each word of a sentence is led back to
  its dictionary word by the Korean word-form rules (갔어요 under 가다), and a word that could be several dictionary
  words goes to the most basic one or is not filed. They come as remote packs; the sentences are not yet reviewed by
  teachers.
- **Hanja in Korean** (#209): a Korean workspace has a page for each Hanja, with its Hangul reading (음), English
  meaning and stroke count, and the words written with it (學 lists 학교 and 학생); searching 學 or 學校 finds those
  words too. The 1,800 education Hanja (교육용 기초 한자) come as a ready-made deck, fewest strokes first. The data is
  the Unicode Unihan database, bundled as `ko-hanja-chars` and `ko-hanja`. The Korean meaning (훈) and the middle
  school / high school split are not shown yet: Unihan has neither.
- **Learning Hangul, further.** The Scripts trainer adds the eleven double final consonants (값 [갑], 닭 [닥]), shows
  in Build a syllable how a block is said when its final changes ([갑] for 값), practises the sound changes in Read
  (음악 [으막], 한국말 [한궁말], 학교 [학꾜], 좋다 [조타]) with a short note on each rule, gives every word an English
  and a German meaning, and gains a Write mode: draw each jamo stroke by stroke, with stroke data drawn for qinqin.
  Reviewed by AI agents acting as Korean teachers; no person has reviewed it.
- **On-screen Hangul keys.** Without a Korean keyboard, the keyboard button of an answer field or of search opens the
  2-set (두벌식) layout; the jamo join into syllable blocks as a Korean input method does (ㅎ ㅏ ㄴ → 한, then ㅏ → 하나),
  Shift gives the tense consonants and ㅒ ㅖ, and Backspace takes back one jamo.
- **A Korean course (#209).** The Course page of a Korean workspace has a course from the first letter of Hangul to
  the intermediate level: a start section "Before the words" (the letters in groups, each opening the Hangul trainer,
  syllable blocks, final consonants, the main sound changes and first phrases such as 안녕하세요, 감사합니다 and
  주세요), then 20 beginner and 30 intermediate units, each with a theme, the Korean grammar lessons of its level, the
  words your server's Korean levels place there and a short reading text (a café, a market, Chuseok, a trip to Jeju)
  with English and German translations. Korean appears in Hangul only. Reviewed by AI agents acting as native-speaker
  teachers of Korean (a Seoul teacher and a German teacher of Korean); no person has reviewed it.
- **Korean grammar, explained in English and in German** (#209): two new grammar packs, `ko-grammar` (English) and
  `ko-grammar-de` (German), teach the same 100 points of standard Korean in four levels, from the polite 해요체 and the
  first particles through the honorific, the irregular verbs and connectives to reported speech, each with 4–8 examples
  that show the pronunciation in Hangul where it differs from the spelling. Written by an AI model and reviewed in two rounds by AI
  agents acting as Korean teachers; no person has reviewed it.
- **Ready-made Korean decks** (#209): a Korean workspace gets eight theme decks under Flashcards → Ready-made decks:
  survival words and phrases, numbers and counters, family and forms of address, food and the restaurant, 57 irregular
  verbs, particles, loanwords and Konglish, and false friends for English and German speakers, each with a short note
  in English or German. Every card is the exact dictionary word (사과 the apple, not the apology), and particles and
  counters now show an English meaning instead of a romanization. The Korean meanings no longer list a sense that is
  only a romanization, "(no equivalent expression)" or a repeat of an earlier sense, and words with an apostrophe
  read whole again (어머니 "ma'am", not "ma&apos, am"). Drafted by an AI model, then reviewed by agents
  acting as native-speaker teachers, not yet by a person. The words and meanings come from the Korean dictionary packs.
- **Starter mode for Korean (#209).** A Korean workspace now gets Starter mode and its offer on Home: 153 common
  words with pictures, all but one (포크) from the beginner words of the Basic Korean Dictionary (family, numbers 하나 to 열, food, the
  home, the body, clothes, transport, places, colours, nature, animals and a few verbs). Each card shows the picture and
  the word in Hangul, with its standard pronunciation in brackets below where the sound differs from the spelling
  (학교 [학꾜]), then the word with the picture as a hint, then the normal card; never romanisation. Homographs are
  told apart (사과 is the apple, 차 the tea). The words, English and German glosses and pictures were reviewed by
  agents acting as native Korean teachers (and a German reviewer), not yet by a person. The pictures come with the
  images packs, which now also map these Korean words. The words come from the Korean dictionary packs (`ko-words`,
  `krdict-en`).
- **Topics for Korean words (#209).** The 11,613 beginner and intermediate words of the Basic Korean Dictionary now
  have topics (food, family, transport …), so a Korean course can fill its units by theme; homographs are told apart
  (사과 the apple is food, the apology greetings). Most topics come from the dictionary's own semantic categories through
  a table written for qinqin, the rest were suggested by an agent; they are **suggested labels, checked in samples by agents acting as
  Korean teachers, not yet by a person**. They keep the dictionary's licence, CC BY-SA 2.0 KR, and are credited apart on the Sources page.
- **Korean drills (#209).** Practice in a Korean workspace now has three drills that need no cards: **Particles**
  (이/가, 은/는 or 을/를 after a noun in a short sentence), **Polite forms** (the polite present and past of common
  verbs and adjectives, the ㅂ, ㄷ, ㅅ, 르, ㅎ and 으 irregulars included) and **Korean numbers** (native or
  Sino-Korean before a counter: 세 개, 삼 층, 유월). Their sentences, verbs and counters were written for qinqin and
  reviewed by agents acting as native-speaker teachers, not yet by a person.
- **Conjugation trainer for Korean.** Practice → Conjugation in a Korean workspace drills the verbs and adjectives you
  study (the 68 the polite-form drill knows and every word in -하다): type the polite (해요체) or formal (합니다체)
  present or past, or, switched on in Settings, the connecting forms -고 and -아서/-어서 (먹고, 먹어서). Letters typed
  one by one count as the syllables they spell.
- **Longer graded stories in chapters.** Beside the short texts, the graded readers now have stories in five
  chapters: in Chinese a trip to Xi'an (HSK 2), Spring Festival at grandma's (HSK 3) and a teahouse by West Lake
  (HSK 4); in Japanese a first trip to Kyoto (N5), Obon in the hometown (N4) and a spring job at a ryokan in Hokkaido
  (N3); in German a night train to Vienna (A2), the Cologne carnival (B1) and a new start in Leipzig (B1); in Russian
  white nights in St Petersburg, Maslenitsa at grandma's and a summer at a newspaper in Kazan (B1); in Portuguese a week
  in the Azores (A2), a young fado singer in Alfama and a summer job in the Algarve (B1); in Spanish a trip through
  Asturias (A2), the Fallas of Valencia and an Erasmus year in Salamanca (B1); in Lithuanian a day in Trakai (A2),
  Christmas Eve (Kūčios) in a village and coming home to Vilnius (B1); in Malay a holiday in Melaka (A2), a Deepavali
  open house and a new teacher in Sabah (B1); in Korean a trip to Busan (Beginner) and Seollal at grandma's
  (Intermediate). Each chapter
  is checked against the level on its own and explains its few harder words; a story opens in the Reader with one
  chapter after another. Written for qinqin and reviewed by agents acting as native teachers, not yet by a person.
- **Easy reading in German, Russian, Portuguese, Malay, Spanish, Lithuanian and Korean.** The Reader's graded readers now
  have fifteen short texts in each of these languages, five at each of A1, A2 and B1 (Korean: ten, at the Beginner and
  Intermediate levels): stories, dialogues and simple texts about everyday life
  (a bakery, the doctor, sorting rubbish, the Moscow metro, a dacha weekend, a Lisbon café, the Santos Populares, Hari Raya, durian, free tapas in Granada, the Camino de Santiago, Joninės, the Curonian Spit, kimjang, Chuseok),
  each checked against the language's word levels, with the few harder words explained. Open them from the **Graded**
  tile. Written for qinqin and reviewed by agents acting as native teachers, not yet by a person.
- **German grammar explained in English.** The 109 German grammar lessons (≈ A1–B2), until now explained only in
  Croatian, have an English edition (`de-grammar-en`) written for English speakers: it compares German with English
  (cases through he/him, verb-second against do-questions, seit against the English present perfect, false friends)
  instead of Croatian. A workspace shows the lessons in its explanation language (Settings, else the meaning
  language, else the interface language), progress is shared, and the German course's grammar steps follow it. The
  course's start section on German sounds and spelling is now written for English speakers in English. Reviewed by
  AI agents acting as English-speaking teachers of German, not yet by a person; their review also fixed a few German
  exercises in the Croatian lessons. German example sentences now come with English translations for learners with
  English meanings (`de-sentences-tatoeba-en`, from Tatoeba); the Croatian ones come only with Croatian meanings.
- **The interface in Lithuanian.** qinqin now speaks lietuvių kalba: the web app, the server's mails, the Android
  widget and shortcuts, and the Android first-run screen. A browser or phone set to Lithuanian gets it by default;
  anyone can choose it in Settings → Account (Interface language) or per workspace. Lithuanian is also an explanation
  language for the journal's AI. Translated and reviewed by AI agents acting as Lithuanian localisers and teachers; no
  person has reviewed it yet (`docs/i18n/lt/`).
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
  are new rows), an adjective's genders in the singular and the plural, and the past frequentative (eidavau). `make data`
  and a new server's first start install them. Estimated levels (#203, lt-levels, "not official") give a Lithuanian
  workspace ≈ A1 to ≈ B2 level decks: 4,728 words placed by agents acting as teachers of Lithuanian.
- **Lithuanian in the Reader** (#206): a Lithuanian workspace reads books, pages, Project Gutenberg works and feeds.
  Pointing at a case form or a conjugated verb opens its word (vaikai: vaikas, skaitė: skaityti) through the form index
  (lt-forms), each word is drawn with its accent (vaikaĩ, knygàs), and the Words tab counts words by their dictionary
  form. Two Lithuanian news feeds are suggested: 15min and Bernardinai.lt. The browser add-on looks Lithuanian words up too.
- **Lithuanian grammar** (#206): 88 grammar lessons for Standard Lithuanian explained in English, a sounds-and-spelling
  level (letters, stress), then ≈ A1 to ≈ B1, from the cases and tenses to participles, the padalyvis and reported speech, with fill-the-gap and word-order exercises.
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
- **Starter words for Malay.** A Malay workspace gets the Starter set: 158 everyday Malaysian words with pictures
  (kucing, nasi, masjid, kelapa, orang utan...), each shown first with its picture, then with the picture as a hint,
  then as a normal card. Chosen for qinqin and reviewed by an agent acting as a teacher of Malaysian Malay.
- **Spanish word page and drills (#207).** A Spanish word's page names its gender, plural and feminine, labels words
  and spellings of Latin America and old spellings with the word of Spain linked, and shows verb tables with
  vosotros and Spain's names of the tenses; its IPA shows on cards with the answer (Settings → Reading aids → IPA on
  cards). Practice gains three Spanish drills: noun gender (el or la, never la agua), plurals that change a letter or
  an accent (luz, luces; examen, exámenes) and verb forms in the present, preterite and imperfect for all six persons.
  Two AI agents acting as native teachers of the Spanish of Spain reviewed the drills (months, nouns that take both
  articles and Latin American or archaic first meanings are no longer asked or shown); no person has reviewed them yet.
- **Spanish theme decks (#207).** The bundled `es-decks` pack gives a Spanish workspace eight decks under Ready-made
  decks, in the Spanish of Spain: survival words and phrases (*vale*, *perdone*), numbers and time, family, food and
  drink and the bar (*caña*, *cortado*, *tapas*, *raciones*), Spain and Latin America (55 pairs, the word of Spain
  first and the Latin American one to recognise: *coche*/*carro*, *ordenador*/*computadora*, *móvil*/*celular*), forms
  of address (*tú*, *usted*, *vosotros*), and false friends for English speakers (*embarazada*, *constipado*, *éxito*)
  and for German speakers (*regalo*, *mantel*, *gimnasio*). Drafted by an AI model and reviewed by AI agents acting as
  native teachers of the Spanish of Spain and an adjudicator; no person has reviewed them yet.
- **Spanish topic labels and Starter words (#207).** The 2,662 words of ≈ A1–≈ B1 of the Spanish levels now have
  topics (food, family, travel …) for the coming Spanish course, and the server ships 151 Starter words of the Spanish
  of Spain with pictures (coche, zumo, móvil, ordenador, patata; never the Latin American word), for the Starter mode
  Spanish gets later. Chosen by an AI agent acting as a native teacher of the Spanish of Spain and reviewed by AI
  teacher agents and an adjudicator; no person has reviewed them yet. The images packs now also map these Spanish
  words.
- **Better Spanish meanings for the first words (#207).** The teacher review of the Starter words and theme decks
  corrected the English and German meanings their cards show: vulgar or regional slang senses of beginner words removed
  or labelled (*perro*, *pelota*, *leche*), the meaning of Spain first (*carta* is a letter, a menu or a playing card,
  *hombre* „Mann“), dictionary definitions replaced by the word (*silla* „Stuhl“), and German meanings added where the
  dictionary had none (*carro*, *jugo*, *ustedes*). They take effect with the next build of the Spanish meaning packs.
- **A Spanish course (#207).** The Course page of a Spanish workspace has a course in the Spanish of Spain, from the
  first sounds to ≈ B1: a start section on sounds and spelling (the vowels, the stress and the written accent, the
  /θ/ of *cerveza* and the jota of *jamón*, greetings, *tú*, *vosotros* and *usted*, numbers to 20), then 11 units at
  ≈ A1, 16 at ≈ A2 and 15 at ≈ B1, each with a theme, the grammar lessons of its level, the words your server's
  Spanish levels place there and a short reading text set in Spain (a bar in Madrid, the Rastro, Toledo, the Picos de
  Europa, a letter home for Reyes) with English and German translations. Written by an AI model acting as a native
  teacher of the Spanish of Spain and reviewed by AI teacher agents; no person has reviewed it yet.
- **Spanish in the Reader and the browser add-on (#207).** A Spanish workspace reads books, pages and Project
  Gutenberg's Spanish works with word counts, word states and the Words tab: pointing at an inflected word opens its
  dictionary form (hablamos is hablar, fui is ser and ir) once the `es-forms` data pack is installed, and a verb with
  its pronouns written joined to it opens the verb, then each pronoun: *dámelo* is dar, me and lo, *levantarse* is
  levantar and se (its reflexive meaning first), *diciéndole* is decir and le. Words that only look like it stay
  themselves (*pelo*, *hola*). No Spanish news feeds are suggested yet.
- **A Lithuanian course (#206).** A Lithuanian workspace gets a course from the first sounds to ≈ B1: a start section on the
  letters, stress and the accent marks, greetings and numbers, then 37 units, each with its theme, grammar lessons and
  a short reading text set in Lithuania with an English translation. The units fill with words from the estimated
  Lithuanian levels once the Lithuanian data packs are installed. Reviewed by agents acting as Lithuanian teachers.
- **Starter words for Lithuanian.** A Lithuanian workspace gets the Starter set: 148 everyday words with pictures
  (katė, duona, medis, jūra...), each shown first with its picture and its accent marks (vaĩkas), then with the
  picture as a hint, then as a normal card. Chosen for qinqin and reviewed by an agent acting as a teacher of
  Standard Lithuanian.
- **Spanish dictionaries now ship (#207).** The Spanish data packs for the Spanish of Spain arrive with this release's
  data: the words with their IPA of Spain, gender and conjugation tables (`es-words`), their English and German
  meanings from Wiktionary (`enwiktionary-es-en`, `dewiktionary-es-de`), the form index (`es-forms`), subtitle
  frequency ranks and estimated levels ≈ A1 to ≈ B2 (`es-frequency`, `es-levels`, "not official"), and Tatoeba
  sentences with English or German translations, Latin American ones left out (`es-sentences-tatoeba-en`,
  `es-sentences-tatoeba-de`). The Spanish course, theme decks and Starter words fill from them. The hand-written Spanish demo dictionary `es-demo` is gone; a server that installed it can
  uninstall it under Server admin → Packs.
- **Malay in the Reader.** A Malay workspace reads books, pages and feeds: pointing at a word with an affix opens its
  root (membaca is baca, dimakan is makan, buku-buku is buku) once the `ms-forms` data pack is installed, and the Words
  tab counts words by their root. Two Malaysian news feeds are suggested: Kosmo! (from B1) and Utusan Malaysia.
- **Malay practice drills without AI.** A Malay workspace gets two Practice drills built from the words you study:
  **Verb prefixes** (choose membaca, dibaca or berjalan for the gap in a short sentence, with meN-'s sound changes:
  menulis, menyapu, mengambil) and **Counting words** (tiga ___ kucing: orang, ekor, buah, biji, helai …). Written for
  qinqin and reviewed by agents acting as teachers of Malaysian Malay.
- **Better Malay meanings and IPA.** The Malay dictionary shows the everyday meaning first for 85 more frequent words
  (perlu "to need to", kata "to say", jawab "to answer"), keeps the English word of a grouped meaning (apa: "What: used
  as an interrogative pronoun"), leaves out dated meanings of words that have an everyday one, drops Malay phrases
  listed as meanings, and gives IPA with stress marks (/səˈlamat ˈpaɡi/), also for words Wiktionary only writes
  phonetically (maaf [ˈma.ʔaf]). Needs the refreshed Malay data packs.
- **Ready-made Malay decks.** A Malay workspace gets seven theme decks under Flashcards → Ready-made decks: survival
  words and phrases, numbers, days and time, family and forms of address, food and drink at the stall, Malaysian words
  that differ from Indonesian, words from English, and counting words, each with a short note in English or Malay.
  Chosen for qinqin and reviewed by an agent acting as a teacher of Malaysian Malay.
- **Malay grammar lessons.** A Malay workspace gets 82 grammar lessons explained in English: six on sounds and
  spelling (with IPA), then ≈ A1 to B1, from word order, pronouns and the meN- and ber- verbs to the passive, -kan and
  -i, and formal writing, each with fill-the-gap and word-order practice. The Malay of Malaysia is taught; Indonesian
  forms are named as Indonesian. Written for qinqin by an AI model and reviewed by agents acting as Malaysian teachers.
- **A Malay beginner course.** A Malay workspace gets a course from the first sounds to ≈ B1: a start section on
  sounds, spelling, greetings and numbers, then 37 units, each with its theme, grammar lessons and a short reading text
  set in Malaysia with an English translation. The units fill with words from the estimated Malay levels once the
  Malay data packs are installed. Reviewed by agents acting as Malaysian teachers.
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
  Administrators can upload exam packs like other packs. Once Practice exams has been opened online, every level also starts offline.
  The pack holds 1,057 questions of all 13 types, enough for 16 full exams without a repeat, each with an explanation
  in Japanese and English that says why the other choices are wrong. They were written by an AI model and checked by AI
  agents acting as test takers and teachers; no native speaker has reviewed them yet. A report shows the explanations in
  your interface language where the pack has it, otherwise in English.
  **N2 and N3 exams** come from two more packs: `ja-exam-n2`, 1,136 questions of the 14 types of the N2 paper (with
  spelling in kanji and word formation, 105 minutes), and `ja-exam-n3`, 1,168 questions of the 12 types of the N3 paper
  (100 minutes), each about 16 full exams, written and checked the same way. **N4 and N5** follow in `ja-exam-n4`
  (912 questions, 80 minutes) and `ja-exam-n5` (688 questions, 60 minutes), also about 16 full exams each. The report scores
  each level against its own pass mark, and N4 and N5 count language knowledge and reading as one section, as the JLPT
  does.
- **A smoother start for new learners.** Setup asks where you're starting once; Home no longer asks again. The
  languages you didn't pick leave the switcher (only their untouched default workspaces; the server keeps any workspace
  that holds something). Accounts made by an administrator, by invitation or through single sign-on get Setup at
  their first sign-in too. Setup's goal step names the study modes each goal turns on for your languages.
- **Course lessons count toward the daily goal.** The study-time goal (now "Study time (cards and course lessons)")
  adds each finished lesson, up to 30 minutes, on Home, the activity calendar, the weekly summary, Stats and what
  friends and groups see.
- **Traditional characters everywhere you study.** Choosing traditional characters in the course or in Settings now
  also shows cards, the tone-pair and measure-word drills and the Reader in them. Writing, sentence and fill-the-gap
  cards and the dictionary stay simplified.
- **Script lessons have you practise.** A course's script lesson now runs a short round of the script trainer before
  it counts as done; the answers count in the trainer too.
- **Simple German news.** nachrichtenleicht.de (Deutschlandfunk's news in simple German, about A2) is a suggested feed
  in the Reader.
- Study all says so when the selected Chinese words are single characters, which have fewer exercises.
- **Korean practice exams.** Korean workspaces get Practice → Practice exams in the style of the reading part of
  TOPIK I (`ko-exam-topik1`, 640 questions, about sixteen full exams, 60 minutes): what a text is about, words and forms
  for a gap, notices, matching content, the writer's main idea, sentences to put in order, a sentence to place, and
  texts with two questions, choices marked ①–④. TOPIK has levels instead of a pass mark, so the report shows the
  level the reading score reaches (level 1 from 40 of 100, level 2 from 70). Written for qinqin and checked by
  reviewers who solved every question blind; not yet reviewed by a native speaker. TOPIK II (`ko-exam-topik2`, levels
  3–6, 250 questions, about five full exams of 50 questions in 70 minutes) adds grammar gaps, expressions of the same
  meaning, graphs, headlines, longer cloze texts, editorials and fiction; its report shows level 3 to 6.
- **HSK practice exams.** Chinese workspaces get Practice → Practice exams in the style of the new HSK, starting with
  HSK 3 (`zh-exam-hsk3`, 561 questions): matching replies, words for the gaps, short texts with
  three choices, and characters typed from pinyin; and HSK 4 (`zh-exam-hsk4`, 494 questions, reading only), which
  adds a new kind of question: sentences to put into the gaps of a text; and HSK 1 and 2 (`zh-exam-hsk1`, 240
  questions; `zh-exam-hsk2`, 400), with the pinyin over every word as on the papers; and HSK 5 (`zh-exam-hsk5`, 648
  questions, about 18 full exams) and HSK 6 (`zh-exam-hsk6`, 712 questions, about 17; HSK 1 to 4 have about 16 each), reading only, with long texts, sentences
  to put into a text (HSK 6) and two new kinds of question: cloze texts (a word for each numbered gap) and parts of a
  text to put in order (HSK 5). The report scores each section out of 100 with an estimated pass at 60%. Exams are
  written in simplified characters and shown in traditional to learners who read traditional. Written for qinqin and
  checked by a reviewer who solved them blind; not yet reviewed by a native speaker.
- **German practice exams.** German workspaces get Practice → Practice exams, at A1, A2, B1 and B2 (`de-exam-a1` to `de-exam-b2`, about 16 full exams each):
  words and grammar for the gap, a short text with numbered gaps, short messages, notices to match to people's
  situations and longer texts (from B1 also an article), three choices marked a, b, c. The report scores vocabulary, grammar and reading out of 100 each
  with an estimated pass at 60%, and links the grammar lessons to repeat in the German grammar pack you have
  (English or Croatian). Written for qinqin and checked by AI reviewers; not connected with any exam provider and not
  yet reviewed by a native speaker.
- **Word Salad, Cloze and Tones for one-character Chinese words.** 是, 我 and the other words written with one character
  (the course's first units) now get Word Salad, Tone and Cloze cards in Study all, with example sentences from the new
  bundled pack `zh-sentences-tatoeba-chars` (Tatoeba sentences of `zh-sentences-tatoeba` filed under 1,390 characters).
  They still get one Writing card each, and no Reverse, Listening, Dictation or Speaking card.

- **After "I know up to N4", the next step.** Home now offers the next level's words (JLPT N3, HSK 3...) and your
  place in the course to a learner who told Setup which levels they know, instead of the course from its first sounds.
  Practice exams open at the level after the one you know (or your last exam's), not at N1.
- **Specialised courses open every unit.** Travel, culture and business courses no longer lock their units in order:
  a traveller can go straight to "The pharmacy". Base courses keep their order.
- **Pictures on new words in courses**, as on Starter cards, when the Pictures aid is on and a picture pack maps the
  word.
- **Graded stories in the Reader**: a labelled "Next chapter (2 of 5)" button, and each chapter's harder words in a
  fold-out list under its title.
- **der, die, das in the Reader's popup.** A German noun's headword shows its article (das Abteil, der/das Gehalt).
- **Conjugation for every German learner and for known words.** The conjugation drill also asks about the words you
  marked known (up to 500), not only the ones on cards. The English-meaning German dictionary (`enwiktionary-de-en`)
  is built with each verb's conjugation table (10,429 verbs), so German with English meanings gets the drill without
  the Croatian dictionary once that pack is updated.
- **Practice exam report**: "Words to add" leaves out the words you marked known and shows a word already on a card
  as added.

## Fixes

- **AI features show only when you have an AI key.** The AI buttons, panels and drills (journal review, ideas and
  *Talk it through*, follow-up questions, AI examples and sentence translations, the comprehension check, stories from
  your words, the translation drill, the exam tutor, the weekly coach's note, AI photo and PDF reading, automatic
  subtitles, the AI voice and **Check if it was understood**) are left out until you have a key: your own, or one
  your administrator provides. They no longer show with a "set up a key in Settings → AI" hint; Settings → AI, where a
  key is added, is always there, and what the AI made before stays.

- **Copy text in the Reader on a phone.** Selecting text with a finger opened the lookup straight away, which took
  the selection away, so nothing could be copied. A finger selection now stays selected, with a bar at the foot of the
  screen: **Look up**, **Copy**, and in a book **Highlight** and **Listen**. Tapping a word still looks it up at once.
  The same bar comes up wherever words are looked up on a touch screen: grammar lessons, conversations, videos, photos
  and study cards.

- A word you marked known (by hand or by declaring a level in Setup) says **Known** under its ring on the word
  page, not "Not studied". The level check offer on Home waits until you have studied some cards: a Starter set
  added at once no longer brings it up on the first day. The new words of a graded reader read "der Nachtzug —
  night train" instead of "Nachtzugder Nachtzug — night train". The business courses name their level (≈ A2–B1) on
  their course card, and the German travel course teaches Koffer as "suitcase".
- Faster on a server with every study language installed. A dictionary search of one or two characters (好, 中国,
  猫, 사람) answers in a few milliseconds instead of 0.5 to 2.5 seconds, and a one-letter search such as `a` in
  about 0.15 s instead of 2 s. The list of practice exams loads in milliseconds instead of a third of a second at
  every visit, the admin Health page runs its checks in about 13 s instead of 20 s on a 2 GB database, and the admin
  dashboard shows the health counts of a check of the last five minutes instead of running every check again (it
  took 18 to 38 s).
- The admin Health page shows most of its checks at once instead of after 13 s or more on a large server; the three
  checks that read the whole database fill in when they are done. The admin home and dashboard open at once too and
  fill in the health counts afterwards instead of waiting for every check.
- Offline dictionary files build about twice as fast: compressing a file now runs beside reading the dictionary and
  measuring the device size, so CEDICT's file takes about 5.5 s instead of 11 s. The files are the same as before.
- Searching by a meaning ranks a word whose meaning holds what you typed as a whole word before one that only holds
  the letters inside a longer word: `eat` in a Korean workspace finds 먹다 (eat), then 외식하다 (eat out), then 가열하다 (heat);
  the device, which finds no meaning inside a longer word, ranks the rest the same way. The Korean advanced levels are
  now called Advanced 1 (the 2,000 most frequent) and Advanced 2, short enough for the level chip.
- German nouns whose meanings differ in gender or plural show each meaning with its own article and plural: *das
  Gehalt, die Gehälter* is the salary and *der Gehalt, die Gehalte* the content, *die Bank, die Banken* the bank and
  *die Bänke* the bench, *der See* the lake and *die See* the sea. Before, every meaning took the first entry's
  (Gehalt the salary showed as masculine with the plural Gehalte). This affects 541 words in the English dictionary
  and 198 in the Croatian ones; needs the new `dewiktionary-hr`, `de-hr-ai` and `enwiktionary-de-en` data.
- Common German words (A1 to B1) show their everyday meaning first: *Messer* "knife" (not "measurer"), *weiß*
  "white" (not "I know"), *Uhr* "clock"; in Croatian *Fuß* stopalo before noga and *Glas* čaša before staklo, and
  standard Croatian where a meaning was Serbian or misspelt (*Kino* kino, not bioskop). 118 English and 255 Croatian
  corrections, reviewed by agents acting as teachers, not yet by a person; needs the new `dewiktionary-hr`, `de-hr-ai`
  and `enwiktionary-de-en` data.
- German nouns that Wiktionary files as made from another word show their article: *der Lehrer*, *die Freundin*,
  *der Fahrer*, *die Kollegin* (3,200 meanings in the English dictionary, and 420 words such as *Dienerin* that were
  missing), and plural-only nouns show *die* in the Croatian ones (*die Leute*, *die Eltern*, *die Ferien*). A meaning
  that is a plural of another word no longer takes the word's article (*Bilder*, the plural of *Bild*, is no "der
  Bilder"). Needs the new `dewiktionary-hr`, `de-hr-ai` and `enwiktionary-de-en` data.
- Setup removes the workspaces of the languages you did not pick also when the app had opened in one before Setup
  (a server with Chinese and Japanese installed kept an empty Japanese workspace beside the Spanish one picked).
- A Starter card's word shows its grammar mark beside it, as the normal card does, in the languages whose cards mark
  it: a noun's gender (m, f, n) in Lithuanian, Russian, Portuguese and Spanish, a Russian verb's aspect.
- Lithuanian lookups find far more words (#206): the negated verb forms (nežinau, nebuvo, nėra, nesijaučiu, nebegaliu),
  the participles and gerunds in all their cases (žinantis, mirusių, žinodamas), the forms of prefixed and reflexive
  verbs that had none (nuėjo, tikiuosi), and diminutives, feminines and verbal nouns as words of their own (berniukas,
  aktorė, švietimas); šalti is a verb, Velykos is capitalised, and wrong or missing meanings of atsiprašau, berniukas,
  anūkė, manyti, sveiki, aikštė, švarus, miltai, šokti, narys, ryšys, tirpti, kinietis and tik are fixed.
- The Lithuanian word levels' chip on cards, in search and in the popup is short ("Lithuanian A1"), no longer cut off
  as "Lithuanian levels, estimated (not official)", which still names the list in Settings and on the Sources page.
- Search finds a word from its inflected forms, as the Reader does: `comí` finds comer, `valgiau` valgyti, `먹었어요`
  먹다 and `детей` ребёнок, listed before the words that only start the same way. Before, these found nothing or only
  look-alikes such as cómic.
- Testing Korean as a new learner: Setup's "I know some already", Settings → What you already know, the level check
  and a study plan now start on a language's word levels, not on its characters (a Korean learner was offered only
  the education Hanja); Korean has the South Korean flag instead of a globe; and pointing inside a Korean word in the Reader or the browser add-on looks up the whole word (교 of
  학교에서 showed 교, 었 of 먹었습니다 nothing; now 학교 and 먹다). The Korean word levels' chip on cards, in search, in
  the popup and on the word page is short ("Korean Beginner"), no longer the whole "Korean levels (Basic Korean
  Dictionary, not TOPIK)", which still names the list in Settings and on the Sources page. From the next build of the
  Korean meaning packs (`krdict-en`, `krdict-es`), a sense that only repeats meanings an earlier one gives is left out
  (커피 showed "coffee" twice).
- Testing Malay as a new learner: Setup no longer offers Chinese and Japanese "(no dictionary installed)" on a server
  where the administrator installed neither; Malay has the Malaysian flag; a pasted text starts a new chapter at
  "Bab 1", "Kapitel 1", "Глава 1", "Capítulo 1", "1 skyrius", "Poglavlje 1" and "제1장" too (the hint no longer shows
  only 第一章); and Home's level check no longer names only HSK and JLPT.
- Writing characters is more forgiving of short strokes drawn with a finger: the wobble of a hand no longer counts
  against a short stroke more than against a long one, so a stroke like the second of 着 is accepted about 19 times in
  20 instead of 8 in 10. A stroke drawn backwards or out of order is still not accepted, and two dots drawn in one
  motion (兴, 学) are still not taken for one. This holds for Chinese, Japanese and Korean Hanja writing alike.
- **Spanish dictionary (#207).** The object pronouns *lo*, *les* and *os* are words of the dictionary, and *me*, *te*,
  *nos*, *la*, *los* and *las* show their object meanings (*me*: "me (direct/indirect object), myself", „mich, mir“);
  escribir's table no longer offers Argentina's *escripto* (nor the other forms of the Americas only, such as
  *descripto*); every ≈ A1–A2 word has a German meaning (*en* „in, an, auf“, *muy* „sehr“, *olvidar* „vergessen“,
  *quién* „wer?“ and some eighty others); the sentence packs say "an English translation". Words take Madrid's
  pronunciation, not Andalusia's (*el* /el/, *estar* /esˈtaɾ/), and the ≈ A1–A2 words lose about 470 rare meanings
  that crowded their cards (*mayo* "maypole", *abuelo* "loose tufts of hair"). The level list is called "Spanish
  levels (estimated)". The Spanish packs need a rebuild.
- **Search and lookup order.** Searching a meaning lists the words with that meaning on its own first: `hello` finds
  Spanish *hola* before *ese* "(Mexico, informal) hello". A search for an inflected form finds its word first (`comí`:
  *comer*, `hablábamos`: *hablar*), and the Reader shows *hermana* "sister" before *hermano*'s feminine. The course
  widget on Home writes its numbers with thousands separators.
- The Reader's Deck button offers every deck even when the decks arrive a moment after the word's popup opens (a course
  lesson's deck just before you opened the Reader); before, it could add the word straight to General.
- **What a new learner meets first, in every language.** Chinese characters take their everyday reading and meaning
  first (the course taught 上 as shǎng and 中 as "(bound form) China"; now shàng "up" and zhōng "middle"); the
  character origins credit the Ancient Chinese characters project instead of a Wikimedia Commons placeholder sentence;
  the end of a lesson and the roadmap name the unit of the lesson they continue to ("Hello! · Reading") unless the
  lesson has its own title; a grammar lesson's title keeps its case (its IPA no longer turns into capitals); the Read place shows the **Graded** tile only in a language with graded
  readers (Chinese and Japanese); level badges keep a long note in parentheses ("OpenRussian levels (not official ТРКИ
  levels)"); Setup lists the server's languages by name and opens another device on the language picked; and the
  skip link no longer leaves a grey smudge in the top-left corner.
- A German noun whose meanings differ in gender shows them apart: the reader popup names each meaning's article and
  plural (*der Gehalt, die Gehalte* · *das Gehalt, die Gehälter*), a card accepts either article and is not coloured
  by one, and a course word that names its article line (Gehalt the salary) gets a card with only that line, its
  meanings and its article. Before, the first entry's article stood for all of them.
