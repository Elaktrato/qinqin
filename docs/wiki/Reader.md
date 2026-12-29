# Reader

The Reader (`/reader`, the **Read** place in the navigation) is part of the app; you can switch it off for yourself in [Settings → Parts of the app](Settings-tour#parts-of-the-app). It is a library of books you import, with a lookup popup in the style of Yomitan, bookmarks, highlights and notes. The library belongs to a workspace: the library page lists the current workspace's books only, and reading time counts for the book's workspace. If the current library is empty but other workspaces hold books, the page lists them with a button to switch. The Read place starts with four tiles: **Libraries** (the free libraries below), **Graded** (the graded readers; only in a language that has them: Chinese, Japanese, Korean, German, Russian, Portuguese, Spanish, Lithuanian, Malay, French, Italian and English so far), **Journal** (while the journal is on) and **Add text**. Under them, **Continue** lists the books of this workspace with the chapter you reached; each book's menu has **Share** (with your groups) and **Delete**. Then come [Read next](#read-next) and **Shared with you**, what others share with you ([Shared library](Shared-library)).

## Importing books

The Reader takes Chinese, Japanese, Korean, German, Russian, Portuguese, Spanish, Lithuanian, Malay, English, Italian and French books; in a workspace of another language the library says so. A Korean, German, Russian, Portuguese, Spanish, Lithuanian, Malay, English, Italian or French workspace imports texts, pages and epubs in its language, and a German, Russian, Portuguese, Spanish, Lithuanian or French one also Project Gutenberg's works in it (Portuguese books there carry an **Older spelling** note: most were written before the 1911, 1945 or 1990 reforms, and some are Brazilian); Russian, Portuguese, Spanish, Malay and Lithuanian read their words through the form index (`ru-forms`, `pt-forms`, `es-forms`, `ms-forms`, `lt-forms`, data packs an administrator installs). A Lithuanian verb is found in its forms: conjugated, its participles and gerunds (žinantis, žinodamas: žinoti), negated (nežinau: žinoti; nesijaučiu: jaustis; nėra: būti), and a prefixed or reflexive verb with no table of its own in its verb's forms (nuėjo: nueiti; tikiuosi: tikėtis). Without `ru-forms` Russian words are not looked up at all, neither in the Reader nor in the browser add-on; without `pt-forms` or `es-forms` the Words tab counts every inflected Portuguese or Spanish word as unknown to the dictionary and lookups find only the dictionary forms. Lithuanian's lookups need its packs (`lt-words`, `lt-forms`, `lt-forms-ai` and the meanings, #206), which `make data` and the first start install. Many of Gutenberg's Lithuanian works were printed before the standard spelling of the early 1900s (sz, cz, w), which lookups do not read; unlike Portuguese ones, their list carries no note about it.

- **Add text** (`/reader/import`) has three parts. **Your own text** takes a text by **Paste**, **File** (plain text, an epub, a [PDF](#a-pdf) or subtitles, up to 20 MB) or **Web address** (the server fetches the page and keeps only the article's text); **Next** shows a check step (title, language, format, length, chapters) and **Import** adds it. A chapter heading on a line of its own starts a new chapter: 第一章, 제1장, "Chapter 1", or "Kapitel", "Capítulo", "Глава", "Bab", "Skyrius", "Poglavlje" or "Chapitre" with a number (also "1 skyrius"). Texts go to the current workspace's library and must be in its language: a Chinese text cannot go into a Japanese workspace, and the page asks you to switch. The same epub may live in several workspaces as separate copies. **Video** has **Watch a video or listen to audio with subtitles** (see below), **Free libraries** lists each source with texts in the workspace language, and **Follow news sites** opens [News and feeds](#news-and-feeds). The formats and limits are in [Import formats](Import-formats#books-and-texts-the-reader).
- **The free libraries** (`/reader/sources`, the **Libraries** tile or a row under **Free libraries**): one tab per source, **Graded readers**, **Audiobooks**, Aozora Bunko (public domain works only) and Project Gutenberg (public domain in the USA). The first source serving the workspace language is selected, so Chinese and Japanese workspaces open on the graded readers; the **Graded** tile opens that tab directly.
  - **Graded readers** (#231): short stories, everyday dialogues and simple informational texts written for qinqin, five for each level: ≈ HSK 1–4 (Chinese, the HSK 3.0 word list), ≈ N5–N3 (Japanese, the estimated JLPT list) A1–B1 for German, Russian and European Portuguese, ≈ A1–B1 for Malay, Spanish, Lithuanian, French, Italian and English (British), and the Basic Korean Dictionary's Beginner and Intermediate levels for Korean (their word level lists). The tab lists every text of the workspace language with a **Level** filter; each shows its level, kind (story, dialogue, information), length (in characters for Chinese and Japanese, in words for the others) and "Reviewed by agents" (teacher agents reviewed them, the owner has not yet), and **N words above the level**: the few words above it, with their reading (hidden when the workspace hides that romanisation) and an English meaning. A level also has **longer stories in chapters** (in every study language: a trip, a festival or custom and a new start, five chapters each; two in Korean), shown with their number of chapters; each chapter is checked against the level on its own and has its own new words. **Read** adds the text to the library as a book (a story with one chapter per story chapter) and opens it; a text already in the library shows **Open it**. Every text is checked against its level by the server's segmenter: at least 95 % of its words (not counting particles and names) are at or below the level, at most 6 distinct words are above it, all of them glossed, and the text does not already fit the level below. The texts are CC BY-SA 4.0 and credited on the Sources page; format and rule: `docs/contracts/graded/`.
  - **Audiobooks**: short public-domain books in German, English, French, Spanish, Italian, Portuguese, Russian, Japanese and Chinese, read by LibriVox volunteers, with the text each was read from (from Project Gutenberg, Aozora Bunko or Wikisource). Each book shows its level, author, length, chapters and readers (**Chapters** lists them); **Listen** adds it to the library with one chapter per recording and opens it, and a book already there shows **In library** and **Open**. In such a book **Read aloud** plays the volunteer's own recording instead of a machine voice, marking each sentence as it is read (speed, shadowing and **Listen first** work as with the other voices; a sentence the recording could not be matched to falls back to them). Your server fetches a chapter's recording from archive.org the first time it is played and keeps it; the app downloads it whole before playing (about 30 MB an hour). Only books whose authors and translators died more than 70 years ago are on the shelf, so they are public domain in the EU too; the word times are made by a speech model when the shelf is built, so a word can be marked a moment early or late. Format and rule: `docs/contracts/audiobooks/`.
  - **Suggestions for today** (Aozora and Gutenberg): 12 works, the same all day (they are chosen by your date); **Shuffle** draws another set. The first visit downloads the catalogue, which can take a moment.
  - **Search** ("Title, author, or romaji / pinyin") matches title and author as written, and also by reading: romaji for Aozora (`tokyo`, `Tōkyō` and `toukyou` find 東京) and pinyin for Gutenberg's Chinese works (`hong lou meng`, `hóng-lóu-mèng`). The matching reading is shown under the hit ("Matched reading: …"); written-form matches come first. A reading query needs at least 3 letters after long vowels are folded (`tou` is too short).
  - Romaji is forgiving: kunrei-shiki and Nihon-shiki spellings fold to Hepburn (`si`, `tu`, `syu`, `tyuu`, `hu` find the same titles as `shi`, `tsu`, `shu`, `chuu`, `fu`), `wo` folds to `o`, and a standalone `wa` or `e` is read as the particle は or へ, as in `konnichiwa`: `wagahai wa neko de aru` finds 吾輩は猫である. Particles are not recognised inside hyphenated pieces (`watashi-wa`) or inside a longer word (`wagahaiwa`).
  - Known limits: Gutenberg's Japanese titles are not searchable by reading, and neither are Gutenberg Chinese works whose pinyin could not be indexed yet (the index is rebuilt when the catalogue is refreshed, every 7 days).
  - **Show all languages** also lists results in other languages; such a result shows "Needs a <language> workspace" instead of **Import**. A book already in the library says **In library**.

Imports run on the server, one work per request, from an allow-list of hosts. Each imported book keeps its source credit (Aozora's 底本 edition; Gutenberg's public-domain note). A server behind a mandatory outbound proxy cannot import from sources (pastes and files still work). A group whose permissions do not allow uploading texts sees a line saying so in place of **Your own text**; the free libraries stay.

A video or audio file with its subtitle file opens on the [video page](Video) (**Add text → Watch a video or listen to audio with subtitles**), which can also write the subtitles automatically: the file stays on your device, the subtitles become a video text in the library, and its words are looked up as here.

A text sent from Search's [photo lookup](Searching-and-entries#look-up-from-a-photo) (**Send to Reader**) is an imported text like a pasted one, titled by its first line; the photo it was read from is kept **on that device only** and shown on its first page behind **Show the photo** (not on other devices, not in backups; deleted with the text from that device's library and on sign-out).

Deleting a book asks first; it removes your place in it, its bookmarks and its highlights. If the current library is empty but other workspaces hold books, the page lists them under **Your books in other workspaces** with **Switch to this workspace**.

### A PDF

**Add text** → **Your own text** → **File** takes a PDF (`.pdf`, up to 20 MB and 2,000 pages): a textbook, a graded reader, a
worksheet, or a scan of one (#469). The PDF is **read on your device** and **stays there**; only the text of its pages
goes to your server, which stores it like any imported text (and counts it towards your storage).

- **Reading it**: pdf.js reads the PDF in a worker of the page, with a progress line (Page 3 of 40) and **Cancel**. It
  runs no script or form of the PDF, fetches no font, and stops after two minutes ("Reading this PDF took too long").
  A PDF with a password is refused ("Save a copy without the password"). Chinese and Japanese PDFs that use Adobe's
  predefined CMaps are read with the CMap files the app ships, fetched only when a PDF needs one.
- **Pages become chapters**: one chapter per page with text, titled by its page label (**p. 12**, **p. iv**); a page
  without text is left out, the others keep their numbers. The lines of a page are joined into paragraphs (a short line
  or an indented one starts a new paragraph); spaces between Chinese or Japanese characters are dropped and the
  vertical forms of punctuation (︒ ︑) become the usual ones. A Japanese PDF set mostly in vertical fonts opens as
  [vertical text](#vertical-text-縦書き); a Chinese one stays horizontal. The check step then shows the title (the
  PDF's own, else its file name), the language, **PDF** and the pages, as for any import.
- **Scanned pages** (pictures of text, no text layer): the page says how many there are and offers to read them with
  text recognition, **This server** (Tesseract; the default) or **Your AI** (your own key), as the
  [photo lookup](Searching-and-entries#look-up-from-a-photo) does, with **Vertical Japanese** in a Japanese workspace.
  **Read N pages** reads them one by one with a progress line and **Stop**; each page's picture is shown beside its
  text, which you can correct. Each page is one read of your hourly limit (60 offline reads an hour, or 30 AI requests);
  when a read is refused the reading stops there and **Read** continues from that page later. Each page is drawn on
  the device and sent as a picture (at most 3,000 pixels on its long side) only to be read: the server keeps no page,
  as for a photo lookup. **Add without the pages not read** goes on with what has text so far.
- **The page beside the text**: on the device that added it, each chapter of a PDF has **Show the page**, which draws
  the PDF page it was read from (its layout, its figures, or the scan its text came from). The PDF is kept in that
  browser only (at most 20 PDFs per person; the oldest go first), not on the server, not synced and not in backups; it
  goes with the book from that device's library and on sign-out. On another device the book reads as text only.
- **Not built**: a page view with the PDF's own text layer selectable for lookups. Lookups, furigana or pinyin,
  bookmarks and highlights work on the reflowed text, with the page shown above it.

## News and feeds

**News** (a tile on the library page, and **Add text → News and feeds**, `/reader/feeds`) follows news sites and blogs
through their RSS or Atom feeds, in a workspace of any language the Reader takes (Korean, Spanish and Italian have no
suggested feeds yet).

- **Suggested** lists feeds chosen for learners, easiest first, each with a rough level (**Beginner** ≈ HSK 1–3, N5–N4
  or CEFR A1–A2, **Intermediate** ≈ HSK 4–5, N3 or B1–B2, **Advanced** ≈ HSK 6 and up, N2–N1 or C1 and up) and the
  site's own range ("HSK 2–4", "N3", "B1"); the **Level** choice filters them. German starts at A2 with nachrichtenleicht (Deutschlandfunk's news in plain language), then DW's learner
  news at B1, Russian and Portuguese (RTP Notícias, from Portugal) have only full-level news so far (their easy reading is the graded readers), and Malay (from Malaysia) starts at B1 with Kosmo!, then Utusan Malaysia; Lithuanian has full-level news (15min, then Bernardinai.lt), and English (British) starts at B1 with BBC Learning English's 6 Minute English, then BBC News; French (from France) starts at A2–B1 with RFI's Journal en français facile (the day's news
  in simpler French), then France 24 and franceinfo. A beginner is pointed to the [graded readers](#importing-books) too. The
  sites are not part of qinqin; their articles stay with their publishers, and the list may go out of date (the
  administrator can check it, [Development](Development#gates)). **Add** puts a feed under **Your feeds**.
- **Your feeds** (per workspace, up to 20, kept in the workspace's settings so other devices follow): open one, or
  remove it with the bin. A feed or site address below adds any other feed: the server reads it first (a site's page
  is read for the feed it links to) and keeps the feed's own address, so "This address is not a news feed, and the
  page does not link to one." means neither worked.
- **A feed's page** lists its articles (at most 100) with their date and summary, **Full text** when the feed carries
  the whole article (at least 400 Chinese or Japanese characters, or 80 words in a language written with words such as
  German, Russian or Portuguese, and not cut off with "…" or a "Read more" link), **Visit the site**, **Refresh** and
  **Add to your feeds**. The server fetches a feed only when you open it and keeps it for half an hour for you alone;
  **Refresh** fetches it again once it is a minute old. Nothing is fetched in the background and there are no unread
  counts.
- **Read** adds the article to the library as a one-chapter text (source "feed", the feed's name as its author, a link
  to the article) and opens it, with lookups, highlights, Read next and the rest. A **Full text** article is read from
  the feed, without the lists of links to other articles some feeds put in it; another is read from its page as a [web
  page import](#importing-books) is, and from the feed's short text when the page cannot be read (a paywall, a page that
  is gone). An article already read shows **Open it**; one that has left the feed since says so.
- Every fetch goes through the server's network guard like the web page import (no private addresses unless the
  administrator allows them with `QINQIN_IMPORT_ALLOW_PRIVATE`, at most 4 MB a feed, one fetch at a time per person).
  Reading feeds needs the group permission **Upload books and texts**.

## A story from your words

**Story** (a tile on the library page, `/reader/story`, shown only when you have an AI key) has your AI provider write a short story around the words you
review next, so you meet them in context before their cards come up.

- The page lists up to 12 words: those of your reviewed cards, soonest due first (due now, then the next ones), one
  entry a word, with the reading a card is pinned to. New cards, suspended cards and cards of deleted decks are left
  out. Untick the words you do not want; a story needs at least two.
- Pick a **Level** (Beginner to Advanced: the story's length and grammar follow it) and, if you like, a **Topic**.
  **Write the story** sends only the words, their readings, the level, the topic, the workspace's language and your
  journal's explanation language (for the title's translation).
- The story is saved in your library as a text of the workspace and opens in the reader, with lookups, read-aloud,
  highlights and **Check my understanding**. Its credits list the words it was written around; its author line is the
  title in your journal's explanation language. Delete it as any other text.
- A Portuguese story is written in European Portuguese, as spoken and spelt in Portugal (also translations, corrections and the other AI features of a Portuguese workspace).
- A Russian story is shown with stress marks like any Russian text: the marks come from the dictionaries and the form index, never from the AI (the server drops any it writes; a word is sent with its stressed reading so the AI knows which word is meant, за́мок or замо́к).
- It needs a usable AI key (your own, or the server's when your administrator allows it) and the group permission
  **Upload books and texts**; it counts against your storage quota like any other text.

## Looking words up

Hover a word in the text to see a ranked stack of dictionary entries just below the word (above it only when there is no room below): the word, its reading, chips for its levels (such as "HSK 3", from installed level lists) and frequency, the numbered meanings and the dictionary it comes from (your first dictionary's meanings, at most three, then the other dictionaries in your order after **Show n more senses**, each starting with its name; slang, vulgar and derogatory meanings last, marked, and only after **Show n more senses**; the order is yours, from Settings → Dictionaries, #503). Shift+hover inside a popup opens a popup from inside it. On a touch screen (a phone, a tablet, the Android app) or with a pen, **tap a word** to look it up: the popup stays open until you close it, as for a selection. A drag, a scroll, a long press or a touch that stops the page gliding after a swipe is not a tap; a tap just between two lines finds the nearer one; a long press still selects text, which you need to copy it, for a highlight or to look up several words at once. A selection made with a finger or a pen stays selected (so the handles and your phone's own Copy menu keep working) and brings up a bar at the foot of the screen instead of the lookup: **Look up** opens the lookup of the selection, **Copy** copies it (without furigana or pinyin, paragraphs a blank line apart), and in a book **Highlight** highlights it in the last colour used and **Listen** reads it aloud. Tapping elsewhere or Escape closes the bar. Tapping punctuation or a gap closes the open lookup. On a phone the lookup opens as a sheet at the bottom of the screen instead, and the text scrolls so the word stays visible just above the sheet, still marked; close it with its close button, Escape, a drag down or a tap outside. Tapping another word above the sheet closes it and looks that word up in one go; a tap on a gap or a link only closes it. Near the end of a chapter the page gets extra room below, so even the last line can scroll above the sheet. Every entry has an **Add to deck** button that adds the word to the General deck of the book's workspace in one click (a **Choose a deck** menu beside it appears only if the workspace has custom decks). The sentence around the word (up to 200 characters, cut at 。！？ and similar sentence ends) is saved as your own example sentence and linked to the card; an identical sentence is reused. If it cannot be saved the card is added without it and the popup says so. Sentences you save are private to you: other users see only the packs' sentences. Selecting text looks up what starts at the selection ("Showing matches at the start of your selection").

**German words** are looked up whole, from wherever you point in them: a capital at the start of a sentence still finds the word (Der is der, ZIMMER is Zimmer; the spelling as written comes first, so Essen the noun before essen the verb), an inflected form finds its dictionary form with the German lemmatizer (Kindern is Kind, machte is machen), and a word is never cut into a shorter one (Kindergarten is never Kinder). A compound the dictionary does not have is read as its parts, each at least three letters (Hundehütte is Hund + Hütte, Arbeitszimmer is Arbeit + Zimmer): the popup shows the part you point at, and the parts are underlined and counted on their own. A word its parts do not cover stays unmatched. A separable verb split in a sentence is found from either part: in "Er steht um sieben auf" both steht and auf find aufstehen first (labelled separable verb), the reader and the browser add-on sending the clause around the word. Spanish, Russian and other languages written in an alphabet are looked up the same way. **Russian words** find their dictionary form through the form index (книгами is книга, пошла is пойти; стали lists both сталь and стать), with or without stress marks in the text (кни́гами) and with е written for ё (еще is ещё). A word printed in the spelling from before 1918, as in most older books, is read as today's spelling, marked "older spelling": хлѣбъ is хлеб, Россія Россия, міръ мир, новаго нового, новыя новые, разсказъ рассказ, онѣ они. **Portuguese words** find their dictionary form through the form index (falámos is falar) and a verb with its pronouns joined by hyphens is the verb, then each pronoun (chama-se is chamar and se, with the senses a dictionary marks reflexive or pronominal first; dar-lhe-ei is dar and lhe, the verb's tag naming the form and the pronoun inside it: "pronoun lhe (inside the verb) → future 1st person singular"); a whole hyphenated word comes first (guarda-chuva). The pronoun rules (`pt-lemma`) come with the server; the form index (`pt-forms`) is a data pack. A word that matches nothing as written (common in older books) is read as today's spelling, marked "older spelling": pharmacia is farmácia, theatro teatro, estylo estilo, elle ele, acção ação; one with other accents is marked "other accents" (êle is ele). A capitalised word inside a sentence that matches nothing as written is taken for a name and not read as an older spelling: it stays unmatched (not underlined or counted), but pointing at it still looks it up. A Russian one with ѣ, і, ѳ, ѵ or a final ъ is read all the same (Петръ, Россія). **Spanish words** find their dictionary form through the form index (hablamos is hablar, fui is ser and ir), and a verb with its object pronouns written joined to it is the verb, then each pronoun: dámelo is dar, me and lo; levantarse is levantar and se (with the senses a dictionary marks reflexive first); diciéndole is decir and le; sentaos is sentar and os (vosotros); the verb's tag names the pronouns and the form ("pronoun me → pronoun lo → imperative 2nd person singular"). Pronouns are read off only an infinitive, a gerund or an affirmative imperative the form index knows, written with the accent the pronouns call for, so pelo, hola and hablase stay what they are; so do a participle or a noun (estados, medios, dios), and os is read off a vosotros imperative only (dénoslo is dé, nos and lo). The dictionary has no entry of its own for the pronoun lo yet, so dámelo shows dar and me. **Malay words** find their dictionary form through the form index, which knows the prefixes and suffixes: membaca is baca (active), dimakan is makan (passive), buku-buku is buku (plural), rumahnya is rumah; a word the dictionary has whole is found first (makanan finds the noun first). Without `ms-forms` only dictionary forms are found. **Lithuanian words** find their dictionary form through the form index (`lt-forms`): a case form is its noun (vaikai is vaikas, namuose namas), a conjugated verb its infinitive (skaitė is skaityti, eina eiti). Without `lt-forms` only dictionary forms are found. 
**English contractions** are read as their parts: *it's* is *it* and *'s* (pointing at its *s* shows *'s*), *we'll* *we* and *'ll*, *didn't* *did* and *not* (the dictionary has no *n't*, so it reads as *not*; *you're* is *you* and *are*, *I'd* *I* and *would* or *had*), while one the dictionary has whole stays one (*don't*, *can't*, *o'clock*); a closing apostrophe is dropped (*the students'* finds *student*).

**Korean words** are read a word at a time: the particles and endings come off through the bundled `ko-lemma` rules, so 학교에서는 is 학교, 먹었어요 is 먹다 and 공부했습니다 is 공부하다, and the popup names what came off (for example "polite past"). Pointing anywhere inside a word looks up the word from its first syllable, as in German: 교 of 학교에서 shows 학교 and 었 of 먹었습니다 shows 먹다, in the Reader, offline and in the browser add-on. The Words tab counts each word by its dictionary form. A word written together with another one (한국어사전) is read as its parts.

**Inflected Japanese words** are recognised as their dictionary form, and the popup names the inflection (for example `past → completion → te-form`). A verb with a kana helper verb after its te-form is one word: 食べてしまった, 食べちゃった, 勉強しています, 書いておきます, 読んでる, 見てみる, 帰っていく, 教えてくれた, 待ってください are all looked up, coloured, counted and added to decks as the main verb (食べる, 勉強する, 書く, 読む, 見る, 帰る, 教える, 待つ). Requests not to do something, prohibitions and permissions fold the same way: 食べないでください, 行かないでほしい, 泳いではいけない, 食べちゃだめ and 帰ってもいい are 食べる, 行く, 泳ぐ, 食べる and 帰る, and 誤解されかねない is 誤解する. Grammar expressions taught as one unit stay one word: に基づいて, を通して, によれば, に応じて, に沿って, をめぐって, にすぎない, と思ったら (but 計画に基づいている is に + 基づいている, the verb 基づく); a quotation is split (行くと言っていました is と + 言う). A helper written in kanji (走って行く, 持って来る) stays a word of its own, and so does ください on its own (水をください). Common verbs win over rare words written in kanji that share their kana (しました is する, not a rare noun read しま); without a frequency pack some homographs still decide differently (されている is される and して on its own is the noun 仕手, not する), so keep the bundled Jiten list installed. And a particle is not glued to the verb after it (仕事をしている is 仕事 + を + している). A する verb built on a noun shows the noun's reading over the noun only (べんきょう over 勉強 in 勉強しています). When a dictionary lists the whole phrase as its own word (帰ってくる, 書いとく), that entry can come first; a frequency pack (the bundled Jiten list) usually puts the plain verb first.

Words you look up are kept in the workspace's [lookup history](Searching-and-entries#lookup-history) (a popup that stays open a second, one you move into, a tap or a selection); a word you looked up three times or more without a card says so in its popup. Turn recording off on the history page.

## Saving more sentences of a word

A word you already study shows **In study** in its popup, and next to it **Save this sentence**: the sentence around the word becomes another of your example sentences. It makes no new card: the word's one **Build the sentence** (Word Salad) card shows its sentences in turn, your own first (newest first), so the saved sentence comes up in your reviews without adding to the daily load ([card types](Flashcards-study-sessions#card-types)). There is no limit per word. A sentence the word already has (the same text, ignoring extra spaces) is not saved twice: the popup says "This sentence is already saved". If you switched Build the sentence cards off for that word, the popup says so. Words that had a Build the sentence card per saved sentence before keep those cards, each on its own sentence.

Beside it, **Reading card** saves the same sentence as a **Read the sentence** card instead (#184): you read the whole sentence and check its meaning ([card types](Flashcards-study-sessions#card-types)). It keeps the book and place, so the card's back links here. A sentence that already has one says "This sentence already has a Read the sentence card."

To do this without pressing anything, turn on **Save new sentences of words in study** in the Display tab (off by default; saved per workspace). Then looking up a word you study (a popup, a tap or a selection, the first entry of it) saves its sentence, once per sentence, and the popup says "New sentence saved to the word". Saving works the same in grammar lessons and conversations, which use the same lookup.

Remove a saved sentence on the word's page: each of your own sentences has **Remove**. Its Build the sentence cards go too, in every workspace of that language; their review history stays in your log. If you meet the word in that sentence again with the automatic setting on, it is saved again.

A sentence saved from a book remembers where you read it. The word's page shows **From** *the book's title*,
**chapter** *n* under the sentence (in place of your user number), and the line opens the book at that place with the
word marked; the back button brings you back to the word's page. Cards with the sentence (Build the sentence, and the
word card's answer) show the same line as text, so a review is not left halfway. If you delete the book, the title
stays as text, marked "the book was removed". Sentences saved in grammar lessons and conversations have no book. A
sentence you saved before it had a book gets one the next time you save it from a book.

## I know this word

Next to **Add to deck** every popup entry has an **I know this** toggle (a check mark shows when it is on). It marks the word as known without making a flashcard: the mark counts like a mastered card everywhere a word is called known (word highlighting, Smart readings, the Words tab, starter decks skip it). Press it again to take the mark back. Marks also come from Settings → Daily study → **What you already know** (a whole level range or a placement test result), where a declaration can be undone as a whole ([Settings tour](Settings-tour#daily-study)). The mark belongs to the book's workspace and is synced and included in your backup. With word highlighting on, the popup also says how well you know the word ("New word", "Learning", "Known — memory score 85" or "Known — marked by you").

## Display settings

The **Display** tab of the side rail holds the reading display (for Chinese, Japanese, Russian and Lithuanian books, and books with ruby). The settings are saved per workspace, so they follow you across devices. For Chinese books it also holds the **Script** choice (original, simplified or traditional), kept in this browser.

- **Book ruby** (only for books that have ruby): the reading marks printed in the book.
- **Readings over words**: Never (default), Always or Smart. Chinese words get pinyin; Japanese words with kanji get furigana over the kanji only. A reading is left out when the app cannot align it with certainty; it never guesses. Your own edited readings are used. With pinyin (or bopomofo, or romaji) hidden in Settings → Reading aids → **Romanisation**, no reading of that kind is drawn, the book's own ruby included, and the lookup popup and phone sheet leave it out too; furigana keeps this setting.
- **Smart** hides the reading of a word you know: its flashcard has a memory score at or above a threshold (10 to 100, default 52: a Mature word, one that holds about three weeks). A hidden reading is only transparent, so screen readers still read it and the text does not move. Hover a word, tap it (4 seconds), press **R** outside text fields, or use **Show all readings** to reveal them.
- **Stress marks** (Russian and Lithuanian books, in place of Readings over words): Never, Always (the default of a Russian or Lithuanian workspace) or Smart (no marks on words you know, as above). A mark is drawn over the stressed vowel of each word whose stress the dictionaries and the form index agree on (кни́гами, пошла́, ста́ли); a word that can be stressed two ways (ру́ки or руки́, за́мок or замо́к) gets none, and its lookup lists each stressed form with the forms it is. ё is a letter and always shows. A Lithuanian word gets the acute, grave or tilde its dictionary writes (vaikaĩ, knygàs, skaitýti). The marks are drawn, not part of the text: selecting or copying gives the text as written, and no mark is drawn inside your own highlights. Ruby size does not apply to Russian or Lithuanian; **Font** offers the app setting, Sans and Serif (PT Sans and PT Serif for Russian), as neither has a Kai face.
- **Ruby size** (Small, Medium, Large, Extra large) and **Font**: **App setting** follows the hanzi and kanji font of Settings → Look and feel (its current name in brackets); Sans, Serif or Kai override it for the reader. A face comes from an installed font pack (only the pieces the page's characters need are downloaded) or else your device's fonts.
- **Mark words by how well I know them** (word highlighting, off by default): a **new** word (no flashcard) gets a thin solid underline in the theme's accent, a word you are **learning** (it has a flashcard below the threshold) a thin dotted underline; words you know stay plain. The underline style, not only the colour, tells the two apart (also in Windows high-contrast mode), and the text colour never changes. Nothing is drawn inside your own highlights. The threshold slider shows with Smart or with highlighting on: a word counts as known from that memory score, or when you marked it with **I know this**. Only the first dictionary entry of a word counts, the one whose reading is shown.

- **Save new sentences of words in study** (off by default): see [Saving more sentences of a word](#saving-more-sentences-of-a-word).
- **Writing direction** (Japanese books only): **Horizontal** or **Vertical (top to bottom)**, remembered per book. See [Vertical text](#vertical-text-縦書き).

These apply in the Reader only; entry pages and flashcards always show readings. A Russian word is shown with its stress on its page, in the lookup popup, in search results, on cards and in example sentences (the marks of a sentence come from the server, so a card studied offline shows its sentence without them).

## Words tab and coverage

The **Words** tab of the side rail shows how much of the chapter you can read: "You know 87% of the words in this chapter" with the number large and a thin bar under it, with the counts ("1,234 of 1,420 words · 46 different new words · 12 learning") and how many passages the dictionary does not know (names, rare words). Coverage counts running words: every word with a Chinese character (and, for Japanese, kana; in Korean, German, Russian, Portuguese, Spanish, Lithuanian, Malay, English, Italian and French every word with letters (chama-se counting once, as chamar; dámelo once, as dar; l'uomo twice, as l' and uomo; a Korean word with its particles, 학교에서는, once, as 학교), a stress or accent mark inside a word being part of it), so a word that appears ten times counts ten times; punctuation, digits and (in Chinese and Japanese) Latin letters never count, and passages the dictionary lacks are left out of the percentage. It is rounded down, so 100% means every counted word is known. **Count the whole book** fetches and counts every chapter on demand (with progress and Cancel); the book figure adds up the words of all chapters.

Below is the list of words you do not know yet, most frequent first (50 at a time), each with its reading, how often it appears and whether it is new or learning. Pick a deck and use **Add selected** or **Add all new words** to add them in one go (adding again adds nothing new; a word that already has a card joins the deck), or **I know these** to mark them known (with **Undo**). Word counts are available for Chinese, Japanese, Korean, German, Russian, Portuguese, Spanish, Lithuanian, Malay, English, Italian and French books; a Russian or Lithuanian word is listed by its dictionary form, without the stress or accent of the form in the text.

## Listen first and questions about a chapter

**Listen first** (the eye button in the reader's top row, beside **Read aloud**; a phone narrower than 400 px has no room for it, and **Read aloud** with **Hide the text** in the read-aloud bar does the same) reads the chapter to you from its
start with the text blurred, so you train your ear before you read: the sentence being read still shows where it is,
but the text cannot be read or looked up. It uses the same voice, speed and shadowing as read aloud (your AI voice,
the server's natural voice or the device's) and stops at the end of the chapter instead of going on to the next one.
**Show the text** above the blurred column, or **Hide the text** in the read-aloud bar (also while reading aloud the
usual way), brings it back or hides it again; another chapter or book shows its text.

Every graded reader has **Questions about this chapter** at the end of each chapter: three multiple-choice questions
in the text's language, written at the text's level, with **Show in English** for the question and its answers (not in an English text, whose questions are already in English). They
are checked on your device as you pick, show the right answer when you miss it and your score when all are answered;
**Try again** clears them. When a listen-first reading reaches the end, the page moves to the questions. Nothing is
sent or saved, and no AI key is needed. Your own books keep [Check my understanding](#check-my-understanding) with
your AI key.

## Check my understanding

With your own AI key ([Journal and AI](Journal-and-AI#setting-up-a-provider)), the end of each chapter offers
**Check my understanding**: pick your level and your AI provider writes up to five questions about the chapter in
its language, with a translation on tap. Multiple choice is graded on your device; a short answer is judged by the AI
with a short, kind explanation, and both quote the passage that answers the question. The translations and the
explanation are in the explanation language of the [journal settings](Journal-and-AI) (your interface language until
you choose another). Only the chapter's text (its first 6,000 characters), your level and that language are sent, the provider and model are named, and the usual AI limits apply.
Nothing is saved. Not in vertical text yet.

## Explain this sentence

With your own AI key ([Journal and AI](Journal-and-AI#setting-up-a-provider)) or the server's, the lookup of a word
in a book ends with **Explain this sentence**, and the selection bar on a touch screen has **Explain**. Your AI
provider explains the sentence the word or the selection is in (up to 200 characters around it, as for a saved
example sentence): a translation, the sentence word by word (each word
with its reading where the script does not show it, its meaning here and its job in the sentence) and up to six
grammar points. A grammar point that an installed lesson teaches links to that lesson (in the explanation language
when a translated pack is installed). Everything is written in the explanation language of the
[journal settings](Journal-and-AI). Only the sentence, its language, that language and the titles of the installed
grammar lessons are sent. The answer is saved on the server, so opening the same sentence again shows it at once and
costs nothing; **Ask again** writes a new one. Saved explanations belong to your account, not a workspace: deleting a
workspace keeps them, deleting your account deletes them, and up to 10,000 are kept (a new one past that replaces the
oldest). They are in the [personal export](Your-data) for information; a restore keeps the server's. It is hidden
when the AI features are off.

## Read next

The library page starts with **Read next** (#183, Chinese and Japanese workspaces): texts where you already know most of the words, the comfortable zone for learning from reading. The candidates are the next chapter of each book in the library (the chapter you are in, or the following one once you have read to its last paragraph; a finished book drops out), every graded reader of the language (in the library or not: **Read** adds it and opens it) and the reading texts of your course's open units (when Courses is on). Each row shows where the text is from, "96% known · 4 new words" and opens it.

- **Aim for** sets the target, 90 % to 98 % known (95 % by default), per workspace; the line under it says what that means ("about one new word in 20"). A text is suggested when it is at the target to three points above with at least one new word, nearest the target first, then fewer new words, then shorter. When nothing is at the target yet, the three nearest show, marked **A stretch** or **Easy**. Three show at first, **Show more** up to ten.
- **Known** is what the Words tab calls known: a word you marked "I know this word", or whose card scores at least the reader's threshold (Display settings). A review or a mark updates the figures; nothing is counted again.
- **Counting:** the server counts each text once with its dictionaries and keeps the count (a book chapter's beside the book, on your own server), until a dictionary, frequency or level pack changes. A long chapter is counted on its first 20,000 characters ("Counted on the start of the chapter"). The first visit to a large library fills in over a minute or two ("Counting 12 more texts…"); later visits answer at once.
- **Home:** the optional **Read next** widget (add it with **Edit home page** at the end of the home page) shows the two nearest texts. The end of a book's last chapter links to **What to read next**.

The rule and the route: `docs/contracts/readnext/`.

## Bookmarks, highlights and notes

At the right edge of the page is a side rail of five icons: **Contents** (the chapters, the one you are reading marked), **Bookmarks**, **Highlights**, **Words** and **Display**. Each icon names itself in a tooltip; the arrow keys, Home and End move between them. Wide screens (1000 px and up) show the open tab's panel between the text and the icons; activating the open tab again collapses the panel. Narrower screens have one button for all five (in the top bar on a phone, above the text on a tablet) that opens them as a sheet at the bottom of the screen; jumping to a chapter, bookmark or highlight, or editing a highlight, closes the sheet first. Above the text a small line names the book and its author and shows a bookmark icon when the paragraph in view is bookmarked; previous and next chapter buttons sit at the end of each chapter. The keys `b`, `h` and `R` work with the panel collapsed or the sheet closed. Whether the panel is open, and which tab, is remembered in this browser.

- **Bookmarks**: **Add bookmark here** or the `b` key bookmarks the paragraph at the top of the screen (again to remove). Its name is the paragraph's beginning (at most 120 characters), and a bookmarked paragraph has a marker in the margin. The tab lists them in book order; you can jump, rename and delete. Up to 200 per book.
- **Highlights**: select text and pick a colour (yellow, green, blue, pink) or **Note** (highlight and add a note) in the popup. The `h` key highlights the current selection in the last colour used. Click a highlight to edit its colour or note, or delete it. On a touch screen a tap on a highlighted word looks the word up instead, and the popup's colours and **Note** act on that highlight (a colour recolours it, **Note** opens its editor, where you can also delete it); a tap on a highlighted character that is no word (punctuation, Latin letters, digits) opens the editor directly; the Highlights tab lists them with **Go to**. A highlight stays inside one paragraph, cannot overlap another, covers at most 500 characters; notes hold up to 2000 characters; a book holds up to 2000 highlights. If the text under a highlight changes (for example after switching between simplified and traditional) it shows a **text changed** badge instead of being drawn in the wrong place.
- Bookmarks, highlights and notes are private and go with their book.

## Reading time

The Reader records active reading time in bursts (a burst under 30 seconds is not recorded, idle gaps count at most 2 minutes, a hidden tab does not count). It feeds the heatmap and the Reading time widget ([Stats and heatmap](Stats-and-heatmap)).

## Vertical text (縦書き)

A Japanese book can be read in vertical text: characters run top to bottom and lines right to left, as in a printed
Japanese book. The text is one column as tall as the window; you scroll it sideways (swipe, a mouse wheel, the arrow
keys, or Page Down and Space once the column has focus), and the page itself never scrolls sideways. The chapter title
is the first line.

- **Switching**: Display → **Writing direction**. Your choice is remembered for that book (in the workspace's
  settings, so other devices follow it). Without a choice, a book is shown vertically only when the book file says
  so (an epub set right to left, or styled vertically); the Display tab then says "This book is set vertically".
  Chinese books are always horizontal.
- **Numbers and Latin text**: one or two digits stand upright across the line (縦中横, as in 12月25日); longer
  numbers (2026), decimals, times and Latin words run sideways. Full-width digits are upright anyway.
- **Everything else works as before**: looking words up (the popup opens next to the word; on a phone the sheet
  keeps the word above it), ruby on the right of the characters with the same hiding and reveal, highlights,
  bookmarks, the reading position (the first paragraph in view, now the right-most), a saved sentence's link, read
  aloud (the column follows the sentence), and hidden romanisation.
- **Fonts**: only the writing direction changes. The bundled Japanese fonts (Noto Sans JP, Noto Serif JP, Klee One)
  carry vertical forms (`vert`, `vrt2`) for the punctuation, brackets, small kana and the long vowel mark, and the
  font packs keep them. LXGW WenKai (the Chinese Kai pack) has `vert` but no `vrt2`; it is not used for Japanese.

## Not covered by real-device checks

The Reader was verified by unit and component tests; the developers did not test it in real browsers on all devices.
