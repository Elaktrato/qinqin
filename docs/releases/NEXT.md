# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut.

## Upgrading

- New server setting `QINQIN_EXTENSION_ORIGINS` (#58): which browser add-on addresses may call the token routes (CORS).
  Unset, the qinqin add-on in Chromium browsers is allowed; Firefox users' addresses must be listed. Nothing changes for
  the web app or the Android app. Contract 53.
- Migration 063 adds local dictionaries (#299): two `local` columns, a content hash on dictionaries, the rich gloss of a
  sense and the pictures of a dictionary. An upgrade wipes nothing.
- Migration 062 adds the follow-up questions of the journal (#298). An upgrade wipes nothing.
- Migration 060 adds the AI mark of a sentence's translation (#184). An upgrade wipes nothing.
- Migration 061 rebuilds `study_cards` without its list of card kinds (#184, as 055 did for the feature switches), so the new Read the sentence cards can be stored; every card is kept. Nothing to do beyond the usual backup.
- Word maps show JMdict's opposites (#276) once JMdict is imported again: run `qinqin seed` after upgrading. Nothing is
  wiped; until then the map shows the other branches.
- Migration 059 adds the source of a saved sentence (#280). An upgrade wipes nothing; sentences saved earlier have no
  source until they are saved again from a book.

- Migration 057 adds the picture reports (#274). An upgrade wipes nothing. Images packs now build a data package; the
  server builds it at start. Re-seed (`qinqin seed`) to install the reviewed picture maps of a rebuilt image.
- Run `qinqin seed` once after upgrading (#346): it re-imports CC-CEDICT and JMdict so each meaning knows its reading. Until then a Starter word's card shows the meanings of all its readings. Starter cards added before this release keep doing so (a pin is set when a word is first added); everyday meanings still come first on them. Nothing is wiped.

- The bundled level list `jlpt-words` (#219) takes the id of the former local-only JLPT vocabulary pack
  (`prepare-level-packs.mjs --jlpt-vocab`, removed). If you generated that pack, delete `plugins/data-local/jlpt-words`
  before seeding: both have the id `jlpt-words`, and a seed keeps whichever it imports last (path order). Run `qinqin seed` to install the new list on an
  existing server.

- Migration 055 rebuilds `feature_switches` without its list of feature ids (#294); every switch is kept. Nothing to do beyond the usual backup.
- Migration 056 turns grammar lesson progress into study events (#277): each lesson's best score becomes one finished run at the time of its last run, then the `grammar_progress` table is dropped. What an upgrade loses: the run history before it is one run per lesson (the best one), and a progress row with an unreadable lesson id or time is dropped. The routes `GET/POST /api/grammar/progress` are gone. A backup made before the upgrade still restores; its lesson progress becomes the same runs.

## Changed

- Reader: more Japanese forms reach their dictionary word (#351): たり forms (聞いたり → 聞く), そう (泣きそう → 泣く, 悲しそうな → 悲しい), 〜にくい, 〜やすい, 〜始める, 〜終わる, 〜すぎる (描きにくい → 描く, 切り始めた → 切る), humble お〜します (お持ちします → 持つ), でした (the past of です, now a grammar word), and the conjugation trainer's honorific, kana くる and いい forms. Course and graded-reader texts are read the same way.
- Japanese word levels (≈ JLPT, #350): rough and derogatory words (あいつ, お前, やがる), violence and fantasy (殺す, 魔法, 地獄) and about 650 words too advanced for beginners are ≈ N3 or harder; about 140 wrong or junk entries are gone (寇する, あずさ, 翔る); 日本, ください, 時, 分, 人気, 大好き, そう and about 90 more basic words are ≈ N5. Reviewed by agents acting as Japanese teachers, not yet by a person. ≈ N5 now has 572 words, ≈ N4 855. Run `qinqin seed` to install the new list; the Japanese course places its words again and introduces 24 kanji earlier.
- Dictionary: a Japanese word written with a kanji outside the jōyō table is shown in kana (綺麗 → きれい, 賑やか → にぎやか, 嘘 → うそ), and the prefix 御 in kana where the dictionary lists that spelling (晩御飯 → 晩ご飯) (#350): on cards, in lists, search results and courses. Cards keep the form they were added with.
- Dictionary: a word list's 虹 (にじ) is the rainbow again, not 二次 (#347): an entry where a spelling is only kept for searching no longer wins over the word that is really written that way. Level lists pick it up with `qinqin seed`.
- Dictionary: the everyday meaning comes first (#346). Surname, abbreviation, variant, "see", archaic and classical lines move after it: 书 is "book" before "abbr. for 書經", 水 "water" before "surname Shui", 三, 马, 云 and about 400 more. A Starter word learned in one reading keeps it on its card: 喝 shows "to drink", not "to shout"; 猫 only māo. In the Reader's lookup, 目 and 山 are no longer called "usually kana".
- Dictionary: slang, vulgar and derogatory meanings never come first (#345). 鸡 is "chicken" on a card, not "(slang) prostitute"; 黄色 is "yellow"; 草 is "grass". On cards they are folded behind **Show n more meanings**, in the Reader's lookup they come last, after **Show more senses**, and search results, the Starter words and a word's characters never show them; the word page lists them last, marked "slang", "vulgar" or "derogatory". Nothing to reinstall: the dictionaries stay as they are.
- Starter mode: the Starter words grow from 47 Chinese and 55 Japanese words to 146 and 145 (#275), each with a checked picture: people, numbers, school, the body, food and drink, home, clothes, transport, places, colours, nature, animals and a few actions, now starting with people and numbers. They were reviewed by agents acting as native-speaker teachers, not yet by a person; the Home offer and Settings → Study say how many words there are and who reviewed them, and the Sources page credits them. Learners who already added the Starter words get the new ones with **Add the Starter words to my decks** again (words they have keep their history).
- Flashcards: the level, the deck and the labels on a card (the Word Salad tier, "Again, look 2 of 3", "new") are small outlined tags (#286), the level in the accent colour. They wrap onto a second line on a phone.
- Writing: strokes that flow into each other may be drawn in one motion, as in handwriting: き's third and fourth strokes, さ's last two, こ, い, う, た's last two, the dots of 心 (#292). A join is accepted where a stroke's hook or flick points at the next stroke's start; drawing the strokes separately still works, and the order still counts. In flashcards and the scripts trainer.
- Writing: after 3 misses on a stroke, only that stroke is shown (lit up, then faint until you draw it), no longer the whole character's outline; it happens again for any later stroke you miss 3 times, and each one counts as a hint (#287). The same in the scripts trainer's Write mode.
- Writing: the writing pad grows with the screen (#285). On a phone it takes the full width where the height allows, and stays small enough to keep the feedback line above the buttons; on a computer it is a little larger than 200 px. The same in the scripts trainer's Write mode.
- Grammar lessons count like the rest of study (#277): a finished lesson is a point on the heatmap and in the weekly summary (each lesson once a day), can be a daily goal, earns 20 XP and keeps your streak going, also for the streak and days-active milestones. The best score of each lesson is worked out from your finished runs, and a run made offline is sent when you are back online.

## New

- Browser add-on (#58): the reader's lookup popup on any web page, for Chrome, Edge and Firefox. Hold Shift (or the key
  you choose) and point at a word: the popup shows your server's dictionaries, the word's state, nested lookups, and
  **Add to deck** with the page sentence as the example. It signs in with a personal access token (Read and write,
  All workspaces), never your password, and sends only the sentence you point at to your own server. Not in the
  browser stores: the release carries `qinqin-addon-chromium-<version>.zip` and `qinqin-addon-firefox-<version>.zip`
  with `SHA256SUMS`, loaded unpacked in Chrome or Edge and as a temporary add-on in Firefox
  ([Browser add-on](https://github.com/Elaktrato/qinqin/wiki/Browser-Add-on)). Not verified in a real Firefox or on
  real websites by the automated tests (headless Chromium only).
- Yomitan dictionaries (#299): an administrator uploads a Yomitan term and kanji dictionary zip as it is (Settings →
  Data, choosing the study language when the file names none). Its words join the dictionary lookups, the reader popup,
  search and the entry page as one more dictionary, with its tables, ruby, links and pictures; its kanji add their
  readings and stats; its frequency list orders lookups. It stays the server's own copy: credited on the Sources page,
  never in offline downloads or backups, and not shown to visitors who are not signed in.
- Journal: ask about a correction (#298). Every correction of a review or a conversation has **Ask**: a short thread under it where you ask in any language and the AI answers in your explanation language, on your own key. **Questions about the review** asks about the whole review. When the answer shows that what you wrote was fine, **Not a mistake** stops it counting as a mistake. The questions are stored with the review, sync, are in backups and go with the entry or a new review.

- Flashcards: a new card type, **Read the sentence** (#184): read a sentence you met in a book, then check its meaning. Make one with **Reading card** in the reader's popup of a word you study, or on a word's page for any sentence of your own. The back shows the translation, the readings of the words you do not know yet and a link to where you read it; tap a word to look it up. Type the translation yourself or ask **Translate with AI** (your own key; marked "Translated by AI"). Separate from Build the sentence; untick it in the study setup to leave it out.
- Reader: **Read next** (#183) on the library page and as an optional Home widget: the texts you can read at about
  95 % known words (adjustable from 90 to 98 %): the next chapter of your books, the graded readers and your course's
  open reading texts, each with "96% known · 4 new words". The server counts each text once and keeps the count; your
  reviews and "I know this word" marks update the figures at once. A book's last chapter links to it.
- Visual aids: **grammar diagrams** and **word maps** (#276), each with its own switch in Settings → Study → Visual aids
  (both on). A grammar lesson's diagrammed example is drawn as labelled blocks (subject, predicate, object, particles,
  ...), every HSK 1 and N5 lesson has one (reviewed by agents acting as teachers, not yet by a person). A word's page
  shows a small map of the words around it: words with the same character, related words, opposites and look-alike
  characters. Both have a text version and never rely on colour alone.
- Reader: a sentence saved from a book keeps where you read it (#280). The word's page shows "From *title*, chapter n"
  under it, linked to the book at that place with the word marked; cards show the line as text. A deleted book's
  title stays, without the link. Backups carry it.

- **Study plan** (#226, `/plan`): set an exam target for a workspace, a level of an installed level list and a date ("HSK 4 by 30 June"), and qinqin works out the pace from your own progress: new words a day, grammar points and course units a week (from the workspace's course), about how many reviews a day that means, the study days left without your vacation days, and whether you are on track, ahead or behind, with the date you get there at your recent pace. The plan can set your daily goal or raise the new-card limit, each only after you agree. It shows on Home (the **Study plan** widget, in the default layout, once a target is set), on Stats and in Stats → Week. Only the target is stored (synced, in backups).
- **Mistake notebook** (#227, `/notebook`, linked from Decks, Practice and Grammar): everything you got wrong in one place: cards answered Again, drill items answered wrong, grammar runs and course lessons below 80 %, unit tests and section exams not passed, grouped into words, characters, tones, grammar and course, newest first, each with what went wrong and a link. An item leaves after three right answers in a row, or when you remove it; **Clear the notebook** empties it (your answers and schedules stay). **Practise my mistakes** asks its drill items in one round and starts a session of its cards that are due now. Nothing new is stored but what you removed, as study events (synced, in backups).
- **Graded readers** in the Reader (#231): short stories, dialogues and simple informational texts written for qinqin, five for each level — Chinese ≈ HSK 1–4 and Japanese ≈ N5–N3. The Sources page (Reader → browse graded readers and public-domain texts) opens on them in Chinese and Japanese workspaces, with a level filter; each text shows its level, kind, length and the few words above its level with a reading and meaning; **Read** adds it to your library and opens it. Every text is checked against its level's word list (95 % of the words at or below the level). Written for qinqin (CC BY 4.0) and reviewed by agents acting as native-speaker teachers, not yet by a person. Nothing to install.
- Reader: a word you already study offers **Save this sentence** in its popup (#279): the book sentence becomes another example sentence of the word and a new Build the sentence card in its decks, with no limit per word; a sentence it already has is not saved twice. **Save new sentences of words in study** in the Display tab (off by default) does it whenever you look such a word up. The word's page has **Remove** on each of your own sentences, which also removes the cards made from them. Adding the same sentence text to a word twice through the API now answers the existing sentence.
- **Grammar review** (#181): a grammar point you finish with 80 % or more comes back for spaced review (FSRS). The Grammar page shows how many points are due (**Review now**) and, on each learned lesson, when it is due and when you last reviewed it; a review asks up to three exercises from the lesson's own examples (fill the gap, word order), different sentences each time. At most 5 new points start their reviews a day. The study modal's **Grammar review** chip adds the due points to a study session, after its cards. Reviews count like lesson runs: XP, the streak, the heatmap and daily goals.

- **Tone pairs** (Chinese workspaces), the first drill in Practice: the 20 two-syllable tone patterns, each practised with words from your decks, then the HSK word list. Type the two tones (the phone keeps its number keyboard open between words) or tap them; grading and tone sandhi follow the Tones settings (citation tones by default, spoken tones counted too). A grid shows each pair's recent accuracy, and **Practise my weakest pairs** drills the weak ones. Tone-pair answers count on the heatmap, in the weekly summary and as a daily goal (#180).
- Courses (#222): a guided path through sections, units and small lessons, at **Courses** (`/courses`; a section of the bottom bar under More until you pin it). Lessons of new words, script, grammar, practice, listening, speaking and reading open full screen and end with a short check and a summary; course words get cards in a deck named after the course and join your normal reviews without using the daily new-card limit; a unit test or section exam lets you skip ahead, and the words you skip are marked known. The course works offline once loaded. This release ships no real course yet (a server needs a course pack; the Chinese and Japanese courses come with #223).

- Course unit tests and section exams (#224): a mixed test of the unit's (or section's) words, grammar and reading text, passing at 80 % (unit) and 75 % (section) unless the course sets other marks. Taken early, a pass skips everything before it and marks those words known. A test you do not pass shows what to review, keeps all your progress and can be taken again. **Find your place** on the roadmap takes the section exams one after another to start you at the right level.
- Courses on the home page (#225): **Continue course**, first in the default home layout, shows where you are and the next lesson one tap away. A new workspace whose language has a course asks **How would you like to start?**: start the course (and add the Starter words with Starter mode), or find your place in it. Course lessons, unit tests and section exams now count: a point each on the heatmap (once a day), 20 XP, a day for your streak, a **Course lessons** daily goal and weekly row. New milestones mark the way: your first lesson, each unit and section, all of hiragana or katakana, 100 … 1,000 characters and 50 … 3,000 words of the course, and finishing it, after which the roadmap shows what comes next.
- The Chinese and Japanese courses (#223), installed with the other bundled packs: Chinese from the start to ≈ HSK 4 (a start section with sounds and the first characters, then 63 units) and Japanese from the start to ≈ JLPT N3 (sounds, hiragana and katakana, then 70 units). Each unit has a theme, the grammar lessons of its level and the characters it introduces; the units of ≈ HSK 1–2 and ≈ N5–N4 end with a short reading text written for the course, with a translation, that uses the words met so far and a few new ones. The higher levels have no texts yet. Written for qinqin (CC BY 4.0) and reviewed by agents acting as native-speaker teachers, not yet by a person. An existing server installs them with `qinqin seed`.

- **Practice** (`/practice`), the home of the drills: each drill item has its own spaced schedule (FSRS, apart from your flashcards), a round per drill and **Practise weakest** across them; drill answers count for the heatmap, the weekly summary, daily goals, XP and the streak. It is a feature you can switch off in Settings → Features. The drills themselves (conjugation, counters, tone pairs, look-alike characters) come next; until one applies to your language, Practice is not in the navigation.
- **The conjugation drill** (Practice, Japanese workspaces, #178): the verbs and adjectives of the words you study, each form family on its own schedule. A new item shows a form and asks which one it is; later you type the form (kana or kanji, through your keyboard's Japanese input; Enter while converting does not check), or tap **Show choices**. Irregular verbs (する, 来る, 行く, ある, 問う, the honorific verbs), いい and な-adjectives are covered; ら-less potentials (食べれる) and other common variants are accepted, with the standard form shown. Settings → Study → **Conjugation** chooses the families: polite, polite past, plain negative, plain past and て-form are on at the start; potential, volitional, conditionals, passive and causative are there to switch on. The forms were reviewed by agents acting as Japanese teachers, not yet by a person.
- **Look-alike characters** (Practice, #228): sets of characters that are easy to confuse (未/末, 己/已, 晴/睛/情/清/请, シ/ツ/ソ/ン, ぬ/め), each on its own schedule. A set joins once you study one of its characters; in Japanese the kana sets are there from the start. A question shows a character and asks its meaning, or shows a word with a gap (＿来) and asks the character; the answer shows every character of the set with what to look at and the strokes that make the difference in colour. Word pages say "Easily confused with: 末". The sets are written for qinqin (CC BY 4.0) and reviewed by agents acting as Chinese and Japanese teachers, not yet by a person.
- **Measure words and counters** (Practice, #179): in Chinese workspaces, **Measure words** asks the measure word of the nouns you study (一＿书 → 本), from CC-CEDICT's notes with reviewed corrections; 个 counts as right after a hint where it is understood but not standard. In Japanese workspaces, **Counters** asks a noun's counter (紙 → 枚) and **Counter readings** the readings of number + counter with their sound changes (いっぽん, さんぼん, ひとり, はつか). Type through your keyboard's input (Enter while converting does not check) or tap **Show choices**. The Japanese counters table is written for qinqin (CC BY 4.0) and, like the Chinese corrections, reviewed by agents acting as teachers, not yet by a person.

- Pictures of words work offline (#274): while the Pictures visual aid is on, preparing for offline use keeps the
  installed picture sets of the workspace language on the device (about 2 MB, downloaded once in the background and
  again only when a set changes), in the browser, the installed app and the Android app. **Report picture** under a
  picture (on a card or a word page) tells the server it is wrong; it is then no longer shown to you for that word.
- Fewer wrong pictures (#274): the doubtful automatic pictures of the Starter words, HSK 1-2 and ≈ N5-N4 were reviewed
  word by word (by teacher agents, not yet by a person): 262 removed, 14 replaced by a clearer picture.
- The groundwork for courses (#221): a new pack type **Courses** (a course's sections, units, grammar, hanzi or kanji
  and reading texts, written for qinqin; no word lists), which the server fills with words from its installed level
  lists and serves to the app, and course progress kept as study events, so it syncs and is in backups. Nothing to
  see in the app yet: the course screens and the real courses follow.

- Japanese words now carry an estimated JLPT level, "≈ N5" to "≈ N1", from the new bundled list **JLPT words
  (approximate)** (#219): about 10,000 words, with badges on word pages, level sessions and level decks, and a
  grouping on the character map, like the JLPT kanji. It is qinqin's estimate (the JLPT has published no official
  vocabulary list since 2010): about 540 basic textbook words have their level set directly, the rest go mainly by
  how often they are used, so a word can be a level off. A fresh install gets it automatically; an existing server gets it with
  `qinqin seed`.

- Topic labels for words (#220): 49 themes (food, family, travel, work …) for about 2,000 Chinese words (HSK 1–4)
  and 3,700 Japanese words (≈ N5–N3), plus the words with a picture, so the coming courses can fill their units by
  theme. Reviewed by agents acting as native-speaker teachers, not yet by a person; credited on the Sources page.
- Settings → Workspaces → **Interface language** (#297): each workspace may choose its own interface language, for
  example a Japanese workspace in Japanese for immersion and a Chinese one in English; "Use my account setting" is the
  default. Switching to a workspace with another language reloads the page once into it, an offline start in that
  workspace opens in its language, and reminder mails follow the workspaces they count when those share a language.
  English is the only interface language for now; German and Japanese join as their catalogues land.
- Stats → Characters: choose what the mastery map goes by (#163). **Grading** picks one level list (HSK, JLPT, any
  installed list) or a grouping (Grade, Frequency, Strokes …), saved for the workspace on every device; Chinese
  starts on HSK and Japanese on JLPT. With a list the map shows only its characters, **Study levels** switch single
  levels on or off, **Include characters outside** adds the rest as a last group, and **Level** narrows within the
  study levels. The old Group by choice is not carried over.
- Stats can be switched off (#295): Settings → Features has a **Stats** switch. Off, the Stats pages, the Stats
  section in the bars and the menu, and the Activity, Characters, Summary, Reviews per day and Words widgets are
  hidden; your streak, XP, daily goal, the This week widget and milestone cards stay. Nothing is deleted.
- Word Salad: drag the tiles (#291). Drag a placed tile to a new place, a tile from the pool straight to any place in your sentence, or a placed tile back to the pool, with a mouse, a finger or a pen; the other tiles make room and a marker shows where it lands. Tapping works as before. With the keyboard, Alt+← and Alt+→ move a focused placed tile. The same in grammar lessons' "Put the words in order".
- Study: hide romanisation everywhere (#284). Settings → Study → **Romanisation** has **Show pinyin** and **Show bopomofo**
  (Chinese) and **Show romaji** (Japanese), each Always or Never. A hidden one appears nowhere: word pages, search,
  the reader (popup, phone sheet, ruby), word lists, Stats, every flashcard kind and the kana trainer. On a card it is
  the last hint; Tones cards answer with tone numbers and contours; Starter mode starts at the kana or the
  characters. Searching by romaji or pinyin still works. Tone colours and furigana keep their own switches.
- Home shows what it showed last at once when you come back to it and refreshes quietly behind, with no loading lines (#290). The decks page, the Reader's library and the Stats widgets work the same way. After a reload or in the Android app your widget layout shows at once too. When a refresh fails the page keeps what it shows and says so in one quiet line.

## Fixed

- A page that opened white on a busy phone (its first scripts failed to load while the offline copy answered) now
  reloads itself, at most twice a minute, instead of staying blank (#352).
- Milestones: a streak or days-active milestone reached by a grammar lesson or a drill answer alone now shows on the home page at once, not only after the next review or reading (#225).
- Japanese texts are read a whole sentence at a time (#348): the reader and course reading lessons no longer split
  kana across words (妹がいます is 妹 | が | います, 花がきれい is 花 | が | きれい), and particles such as は, が and の
  are never shown as new or unreached words, nor counted in a text's coverage. Japanese segmentation is also faster.
- Chinese texts are read a whole sentence at a time too (#349): a character shows its common reading (那 nà, 打 dǎ,
  看 kàn, not the first dictionary line), 的, 了, 着, 得, 吗, 呢, 吧 and the other particles are never new or unreached
  words nor counted in coverage, words no longer swallow their neighbour (我有时间 is 我 | 有 | 时间, 在教室 is
  在 | 教室), and a compound outside the HSK word list made of listed words is shown as those words (不是, 一个, 中国人,
  明天见). In the reader, course reading lessons, smart readings and coverage.

- Tones cards accept the tone a syllable is spoken with (#300): 不客气 is right as 4-4-neutral (the dictionary) and as 2-4-neutral (spoken, 不 before a fourth tone is bú); the same for 一 and for third tones in a row (你好). The answer shows both where they differ, bù → bú. Settings → Study → **Tones**: **Show tone sandhi** (on) and **Grade spoken tones** (off), per workspace.
- Study: the study modal's "This session" is now the session's real length. A Word Salad, Cloze, Writing, Tone or
  Reverse card is planned only for words that can make one (the server checks before the session starts), so a
  Japanese deck without example sentences no longer counts down from 20 to "no cards" (#288). The home widget's
  "new left today" counts those cards too.
- Study: the study modal and Advanced settings only offer the card types that have something to study in the chosen
  decks or level, and say in one line why a type is left out (for example no example sentences yet); a hidden
  type keeps its saved choice and comes back when it has cards (#289).

- Switching off the Scripts feature no longer fails with an error (#294).
- Settings → Data no longer scrolls sideways on a phone when a pack has a long id, attribution or package line; the admin tables (users, invites), the sessions and access-token tables and the language table scroll inside their own box instead of widening the page (#296).
- Reader on a phone: the lookup sheet takes at most about half the screen (55 %), so the text stays in view; a long entry scrolls inside the sheet (#282).
- Phone with the bottom bar: the top bar shows the qinqin logo, a link to Home, instead of the section's name, on every page (#293).
- Android: the black "qinqin" bar at the top of the app is gone; the web app fills the screen up to the status bar (#283).
