# Searching and entries

## Search

Results appear as you type, after a short pause (Enter searches at once); with an input method (pinyin, kana) the search waits until you have chosen the characters, and the rows shown stay until the next ones arrive. Search looks across written forms, readings and meanings and is scoped to the language of the current workspace. Hits are ranked in tiers: exact written form, exact reading, reading prefix, bopomofo prefix, and then a substring of a meaning. Within a tier, words that are usually written in kana and have a priority mark come first, then by priority. The server returns at most 50 hits by default.

In a language written with an alphabet (German, Spanish, Korean, Russian) capitals do not matter: `haus` finds Haus and `Weg` finds weg, the word as you typed it first. From two letters the search also finds the words your query begins (`hau` finds Haus, Haut and Hauptbahnhof, the shortest first), after the exact matches. In German you can type ae, oe, ue and ss for ä, ö, ü and ß: `Strasse` finds Straße and `schoen` finds schön. Typed answers on flashcards and in dictation accept the same spelling in German (see [Flashcards](Flashcards-study-sessions)). In Russian, a word in the spelling from before 1918 finds today's word when it finds nothing as typed: `хлѣбъ` finds хлеб, `міръ` мир, `разсказъ` рассказ, `безполезный` бесполезный. In Korean you can search before you can type Hangul: the Revised Romanization finds the word (`saram` finds 사람, `gongbu hada` finds 공부하다, and from two letters `sar` finds the words whose romanization it begins), and initial consonants find the words that begin with them, as in every Korean dictionary (`ㅅㄹ` finds 사랑, 사람 and 서랍; a word half typed, `사ㄹ`, finds 사랑 and 사람). The romanization is only for searching: words are never shown romanized outside the Scripts trainer. Hangul pasted as separate letters (conjoining jamo) is searched as the syllables it spells. Hanja find the Korean words written with them: `學` finds 학교, 학생 and 대학, `學校` finds 학교 and 대학교 (the words whose Hanja begin with the query first), after the Hanja's own page; the search a device makes offline does not do this.

Pinyin finds a word with or without tones: `women`, `wǒmen`, `wo3men5` and `wo3men0` all find 我们 (0 and 5 both mean the neutral tone). When your query gives tones, the search page shows the words with those tones: `shi4shi2` shows 事实 (shìshí), not 实施 (shíshī) or 时时 (shíshí); only when no word has them does it show every word the search found. A syllable without a tone matches any tone (`wo3men`). The tones also rank those words first in the results the search fetches, so a common spelling no longer crowds them out of the first 50. A single syllable (`yi4`, `gu3`) works differently: the page looks up every tone of it and groups the results by tone, starting on the tone you typed, so the tone picker can offer all of them. A query without tones ranks as before.

**A form that is also another word's spelling** (Portuguese, Russian: languages with a form index): when what you type
is a dictionary entry that only points at another word ("(Brazil) nonstandard form of acabado") and also an inflected
form of a word, the word comes first, in the search and in the Reader's lookup: `acabo`
finds acabar (I finish) before that entry. An entry with a meaning of its own keeps its place (`como` finds "how"
before comer). A form that is no entry at all finds its word first too: `comí` finds comer before cómic and comida,
and `hablábamos` finds hablar. A search on the device while offline has no form index and keeps the order it had.

**An inflected form** finds the word it is a form of, as the Reader's lookup reads it, in every language whose lookup
takes endings off (a lemmatizer table or a form index): Spanish `comí` finds comer, Lithuanian `valgiau` valgyti,
Korean `먹었어요` 먹다 and `학교에서` 학교, Russian `детей` ребёнок. The word comes right after any entry written as you
typed (`Como` keeps como, "how", first) and before the words that only start that way (`comí` lists comer before cómic). The whole query must be
one word and the form: `학교가요` finds no form, and `al` does not add a and el. A character search or one narrowed to a
level list gets no form words, and Chinese and Japanese search by their readings instead. A search on
the device while offline does not do this.

Readings you can search by: pinyin and bopomofo for Chinese, kana (and romaji) for Japanese.

On a wide screen the results stay on the left and the selected entry opens beside them; a row is one link, named by the word, with its reading, the first gloss your workspace does not hide and its kind and level. Choosing a row keeps the list in place. The address carries everything, so a search can be shared or reloaded: `/search?q=…&kind=…&scheme=…&level=…&e=<entry id>`. A new query drops the selected entry; changing a filter keeps it. On a phone the list and the entry are two views: tapping a result opens the entry, and **Back to results** returns to the list. A link with `e` shows that entry even when your filters or the result cap would hide its row, and the entry is still shown (with **Back to results**) when the search finds nothing or fails.

The filters are text options: **All**, **Words** and **Characters**, and **Level: any**, which opens a menu of **Any level** and each installed level scheme's levels. **Clear filters** appears only while a filter is set. When the list is cut at the cap the page says "Showing the first 50 results. Add more of the word or a filter to narrow them." If the workspace's language has no dictionary installed, or no level lists, a line above the results says so (administrators get a pointer to Settings → Dictionaries). You can also start a search from the box on the home page.

## Search your own texts

Under the dictionary's results the search page also looks through **your own texts** in the current workspace: your journal entries (title and text), the books and imported texts of your library (chapter titles and paragraphs), your notes on words, and your own sentences (the ones you added, saved from the reader or kept from the AI) of the workspace's language. Only your own texts are searched; nobody else's are ever shown.

- **Matching** finds the query anywhere in a text, also inside a word (`习` finds `学习`). A kana or romaji query also searches the Japanese words it is the reading of (`たべる` finds `食べる`), and every form of a Japanese verb or adjective (`たべる` and `食べた` both find `食べます`, `食べない`, …); a pinyin query (with or without tones) also searches the Chinese words it spells (`xuexi` finds `学习`), and a word in characters finds its other script (`学习` finds `學習`). "Also searched for …" names the dictionary words that were added.
- **Results** are grouped under Journal, Books, Notes and Sentences, with the count of each as a filter (**All** first). A result shows its title (the entry's, the book's, the word's), the line around the first match with every match marked, and "n matches" when there are more. It opens at its place: the journal entry, the reader at the paragraph (the match is marked there, as a saved sentence's place is), or the word's page; a sentence saved from a book opens at the place it was saved from. **Show more** loads the next 20.
- **Freshness:** whatever you write, import or delete is searchable (or gone) with your next search. A note written on this device reaches the server with its next sync. Deleting a journal entry, book, note or sentence removes it from the index at once.
- The search index is derived from your texts: it is not in the [download of your data](Your-data) and is built again after a restore. It costs the server about three to five times the indexed text on disk. The first start after the upgrade to v0.10.0 indexes everything that exists in the background.

## Find a character by radical or part

In a Chinese or Japanese workspace, **Radicals and parts** in the **More ways to search** list under the results opens `/search/parts`, for a character you can see but cannot read or type (鯖, 锈).

- **Radical**: the 214 Kangxi radicals in 17 groups by their classical stroke count. Each tile shows the radical with the shapes you meet in text (氵 for 水; 讠 in Chinese, 竜 in Japanese). Picking one lists the characters classified under it.
- **Parts**: the parts you can see anywhere in the character, at any depth (語 has 言 口 吾 五 二). Every chosen part must be in the character. Parts that would leave nothing are greyed out; the list shows the common parts first, **Show all parts** lists the rest. Japanese has a bundled parts list (derived from KanjiVG); Chinese has radicals and strokes only, unless the server has a local components pack.
- **Total strokes**: narrows the result to one total stroke count (total, not residual strokes).
- **Type a radical or part**: a typed 氵 picks radical 85; any other character is added as a part.

Results are grouped by total stroke count, at most 300 at first (**Show all N** shows the rest), and each links to its entry. The address keeps the selection (`/search/parts?r=85&p=口`), so a reload or a shared link shows the same list. A character entry links **All characters with this radical**, and a radical's own entry **Browse by stroke count**. The lookup needs no network beyond loading the character list once; it does not work offline.

## Find a character by drawing it

In a Chinese or Japanese workspace, **Draw a character** (the icon in the search field) opens `/search/draw`. Write the character on the pad with a finger, a pen or the mouse; after every stroke **Matching characters** lists up to ten characters, each with a short bar under it in the colour of your stage (as on the character map; no bar when you have not studied it), and tapping one opens its entry (a character the dictionary does not have opens a search for it). **Undo stroke** takes the last stroke back, **Clear** starts over.

- **Stroke order and direction don't matter**: the strokes are compared as a set (a stroke drawn backwards costs a little), and characters with about as many strokes as you drew rank first. Two strokes run together or a missing stroke usually still find the character among the first five.
- **The candidates** are the characters of the stroke-order packs installed for the workspace's language (Chinese: the Hanzi Writer data, about 9,600 characters; Japanese: KanjiVG, kana included, where it is installed, else the shared Hanzi Writer data). Without a stroke pack the page says so.
- The stroke shapes are loaded once per session (about 0.9 MB); the lookup itself runs on your device. It does not work offline.
- **Dictation cards** have the same pad: **Write by hand** under the answer field opens it, and a tapped character is typed into the answer.

For the rules (the shape encoding, the matcher and its constants) see the [handwriting contract](https://github.com/Elaktrato/qinqin/tree/develop/docs/contracts/handwriting).

## Look up from a photo

In a Chinese or Japanese workspace, **Look up from a photo** (the camera icon in the search field) opens `/search/photo`, for a sign, a menu, a manga page or a textbook you cannot type (#467).

- **Take a photo** opens the camera on a phone (in the Android app through the system camera, so the app asks for no camera permission of its own); **Choose a photo** picks a saved one (JPEG, PNG or WebP). A desktop browser opens its file dialog for either.
- **The box.** Drag across the photo to draw a box around the text; only what is inside is read, which also helps the reading when the text is small or the photo busy. Without a box the whole photo is read. With a keyboard, the arrow keys place and move the box, Shift with an arrow key resizes it and Escape removes it; **Read the whole photo** removes it too.
- **Read it with** **This server** (the default: the server's text recognition, Tesseract, with the simplified and the traditional Chinese models together, or the Japanese one) or **Your AI** (your own AI provider and key, as in the journal's [photo to entry](Journal-and-AI#photo-to-entry): "Sends the photo (only the part in the box) to your AI provider with your own key"). There is no fallback from one to the other. **Vertical Japanese** reads text written top to bottom, right to left on the server (as in the journal; the AI reads both directions).
- **The words.** The text is shown beside the photo (above it on a phone), one line per line of the photo (a vertical read: one per column, right to left), cut into words by the server's segmenter. A line above says what read it ("Read by this server's text recognition" or "Read by <model> with your AI key") and that it can misread: check the words against the photo. Tapping a word opens the Reader's lookup (the bottom sheet on a phone, the popup on a desktop; a mouse also gets the hover lookup), with **Add to deck**, and the lookup counts in your [lookup history](#lookup-history) as one from Search. A photo without readable text says "No text found" and offers to draw a box. At most 5,000 characters are read; a longer text says so.
- **Send to Reader** keeps the read text as a text in your [Reader](Reader) (titled by its first line) and the read photo **on this device only**: the Reader shows it on the text's first page behind **Show the photo**. The photo is never uploaded with the text, synced or backed up; deleting the text from this device's library deletes its photo, and signing out deletes every such photo on the device.

**Privacy.** The photo stays on your device until you press **Read the text**. Then only the boxed part goes to your server, re-encoded on the device without its metadata (where it was taken, the camera); the server keeps it only for the request (offline reading passes it to the reader in memory, never to a file) and drops it right away, keeping nothing (the page says so). Each read on the server counts toward your 60 reads an hour, shared with the journal's offline reading; a read by your AI counts as one of your AI calls. **Offline:** reading needs the server, so a device that cannot reach it says "Reading a photo needs your server"; the rest of the dictionary keeps working offline. Reading on the device itself is a possible later addition.

For the rules (the route, the engines, the limits, the cleaning of the text) see the [recognize contract](https://github.com/Elaktrato/qinqin/tree/develop/docs/contracts/recognize); for the server's side, [AI providers and offline OCR](Admin-AI-and-OCR#photo-lookup).

## Entries

An entry is one dictionary headword, either a **word** or a **character** (kanji or hanzi).

On a phone the page reads in learning order: the word and its actions, the meanings, the characters with their stroke order, the examples, the related words (word map, family, sayings, words that go together), your note and the shared mnemonics, and **Corrections** last. On a wide screen the characters, stroke order and notes sit in the side column.

- **Everyday meanings first.** Vulgar, derogatory and slur meanings, in English and German labels (CC-CEDICT's
  "(vulgar)" and "(derog.)" lines, Wiktionary's "(vulgar, slang)", "(derogatory, ethnic slur)" or "(umgangssprachlich,
  vulgär)", JMdict's `vulg` and `derog` senses, and a short list of explicit words the dictionaries leave unmarked,
  such as 黄色 "pornographic"), are shown last, marked "vulgar", "derogatory" or "slur". On cards they are folded
  behind **Show n more meanings · vulgar** (the button names the strongest it hides), in the Reader's lookup they come
  after **Show n more senses**, and lists that show one meaning (Starter words, a word's characters) never pick them;
  the word page shows them all. A word whose only meaning is vulgar shows it, marked. **Slang and colloquial meanings
  are normal meanings** (owner, 2026-12-21): they keep their place and their label ("(slang)", "umgangssprachlich",
  "salopp", "derb"; a JMdict slang sense is marked "slang") and are never folded, and a qualified label ("sometimes
  derogatory", "pejorative, diminutive") does not fold a meaning (docs/contracts/senses, #789).
- **Searching by a meaning** (English or German, for example) lists the words found only by a rude meaning after all
  the others, each with a "vulgar", "derogatory" or "slur" tag before the meaning it was found by (#789). Among the
  others, a word with the meaning on its own ("hello, hi, hey") comes before one with it behind a label ("(Mexico,
  informal) hello"), then a meaning that holds the word as a whole word ("hello? (used when answering a phone
  call)", "eat out"), and last one that holds it only inside a longer word ("heat"): searching `hello` in Spanish
  finds hola first, and `eat` in Korean finds 먹다, then 외식하다 (eat out), then 가열하다 (heat), on the device too
  (the device finds no meaning inside a longer word).
- **The server's default dictionary order**: a server admin can set, per study language, which server dictionary
  answers first (Server admin → Packs → Default dictionary order). Everyone without an order of their own sees it;
  dictionaries it leaves out follow, those in your interface language first. **Use the default order** in Settings →
  Dictionaries drops your own order and goes back to it.
- **Your dictionary order wins everywhere** (#503). The order you set in Settings → Dictionaries decides
  which dictionary answers first in search (a word found by a meaning in your first dictionary comes before one found
  as well in a later one; how well the meaning matches still comes first), in the Reader's lookup, the browser add-on, on the word page and on every card face.
  The lookup shows your first dictionary's meanings (at most three) and the others, in your order, after **Show n more
  senses**; once several dictionaries show, each one's first meaning starts with its name. Cards show every
  dictionary at once, in your order, each under its name (the back may scroll on a phone); only vulgar and
  derogatory meanings stay behind **Show n more meanings**. A dictionary you switched off or keep out of the reader
  and hover lookup is left out of cards too, in the workspace the card is studied in. A Yomitan dictionary's
  formatting (bold, tables, pictures) shows on cards as in the lookup.
- **Short meanings for Japanese words** (#373). Words on the JLPT lists carry Jonathan Waller's short English meaning
  (the *Short meanings (JLPT words, Waller via OpenJLPT)* dictionary). It sits where you put it in your dictionary
  order, like any other dictionary; lists that show one meaning (Starter words, frequency lists, a word's characters)
  use it.
- **Surname, abbreviation and variant lines after the everyday meaning.** A CC-CEDICT line that starts "surname",
  "abbr. for", "variant of", "see", "used in", "(archaic)" or "(classical)", and a JMdict sense marked archaic,
  obsolete, rare, dated or a surname, comes after the everyday meanings everywhere: 书 is "book" before "abbr. for
  書經", 水 "water" before "surname Shui", 云 "cloud" before "(classical) to say". JMdict's own order is kept otherwise.
- **A card keeps its word's reading.** The Starter words that are learned in one reading (猫 māo, 喝 hē, 书 shū …)
  remember it once added: their card shows only that reading's meanings (喝: "to drink", not "to shout").
- **Meanings keep their source.** Each sense is tagged with the dictionary it comes from, with its licence and attribution, so several dictionaries can describe the same entry. A licence the app recognises exactly (CC BY and BY-SA 3.0/4.0, CC0 1.0 and the Unicode License v3, by name or SPDX id) links to its text; any other licence name is shown as written. Hidden dictionaries ([Workspaces and languages](Workspaces-and-languages)) are filtered out.
- **Chinese**: one entry per simplified written form; traditional forms are forms of the same entry, so searching 學習 finds 学习. A written form with several readings (行 xíng, háng) is one entry with all readings.
- **Japanese**: one entry per JMdict word, with all forms and readings and part-of-speech tags per sense. Homographs are separate entries.
- **Japanese inflected forms**: looking up an inflected or contracted form finds the dictionary form and shows the inflection chain: 食べちゃった, 飲んでしまいました and 開けておいてください find 食べる, 飲む and 開ける. A word normally written in kanji is ranked below a common kana word when only its kana reading matched (しよう finds する before 使用), and a dictionary phrase that is just a verb's inflection (すれば) comes after the verb.
- **Japanese headwords**: a word whose main meaning the dictionary marks as usually written in kana is shown in kana (こと, する, これ, わかる) in search results, on the entry page, in decks, on cards and in the Reader popup; its other spellings are listed on the entry page ("Also written: 事"), and searching for a kanji spelling shows that spelling. A meaning the dictionary marks as a dialect carries its label on the entry page and in the Reader popup: **Kansai dialect** (ほんま, あかん, なおす "to put away"), **Kyoto dialect**, **Osaka dialect**, **Tōhoku dialect** and the other regions JMdict names; a JMdict imported before this label existed shows none until it is imported again (Server admin → Packs). A spelling the dictionary keeps only for searching is never shown as the headword (の, not 乃). A card added before this rule keeps the form it was added with in the card browser until you add it again.
- **Characters** show readings, radicals, variants and stroke counts. Chinese character entries add animated stroke order. A radical entry lists the characters classified under it. A word entry lists its Han characters in order with each character's reading, gloss, radical, stroke count and level, linked to the character entry; a Chinese word lets you pick which character the stroke player shows.
- **Grammar line** (Russian, Portuguese, Spanish): under the headword, a noun's gender (in its colour with **Gender colours** on), whether
  it is animate, singular or plural only, or indeclinable; a verb's aspect, imperfective or perfective, with its
  aspect partner as a link to its page, where the dictionary pairs the two both ways. Portuguese: a noun's gender (in
  its colour), its plural and feminine; an adjective's feminine and plurals, or "one form for both genders". A word or
  spelling of Brazil is labelled **Brazil** or **Brazilian spelling**, an old spelling **spelling before the 1990 agreement**, with
  the word of Portugal as a link (*econômico*: "in Portugal: económico"; *acção*: "today: ação"). A meaning used only
  in Brazil has a **Brazil** label. The pronunciation of Portugal in IPA is under the headword and in the reader's
  popup; on cards it shows with the answer ([Settings › Reading aids](Settings-tour#reading-aids)). Spanish (the
  Spanish of Spain): a noun's gender, plural and feminine as in Portuguese; a word or spelling of Latin America is
  labelled **Latin America** or **Latin American spelling**, with the word of Spain as a link (*cacahuate*: "in Spain:
  cacahuete"), and a spelling the Real Academia no longer uses **old spelling** (*zebra*: "today: cebra"); its IPA
  shows as Portuguese's does.
- **Korean word page** (`ko-words`, the Basic Korean Dictionary): the standard pronunciation is shown in brackets
  only where the sound differs from the spelling (학교 [학꾜], 값 [갑]; nothing for 나무), on the word page, in search
  results, in the Reader's popup and on cards; the Reader and the course texts never draw it over the text, since a
  word there is often an inflected form whose sound is not the dictionary form's. Under the headword: a Sino-Korean
  word's Hanja (學校), each character linked to its character page once the server has one, a loanword's source form
  ("loanword from television"), and "grammar expression" for one of the dictionary's grammar expressions (-거든요),
  whose grammar lesson is linked in the Grammar section when a grammar pack names it. A tag gives the dictionary's own
  learner level ("Basic Korean Dictionary: beginner"; not TOPIK), unless the `ko-levels` pack already gives the word a
  level. Below the meanings, the dictionary's sample forms with their pronunciation (가객이 [가개기]) are folded under
  **Forms**, and its related words (synonyms, antonyms, short and full forms, sound variants, honorific and humble
  words, derived words, see also) are search links. Hanja are never shown in the Reader.
- **Forms** (German, Russian, Portuguese, Spanish) shows a word's inflection tables under its meanings, folded until you press
  **Show forms**. For German, where the German dictionary has them: a
  noun's declension (nominative, genitive, dative and accusative, singular and plural, each with its article), a
  verb's conjugation (present, Präteritum, Perfekt and Konjunktiv II with ich … sie/Sie, where German Wiktionary has
  the full table; otherwise the present for ich, du and er/sie/es), its imperative, past participle and whether the
  perfect takes haben or sein, and an adjective's comparative and superlative. The tables come with the German
  dictionary packs; a server gets them when it updates those packs. For Russian (`ru-words`): six cases (a noun's
  singular and plural, an adjective's three genders, plural and short forms), a verb's present or future by person and
  past by gender, its imperative, and an adjective's comparison, every form with its stress; a note under the past says
  it agrees with the subject (я сказа́л, я сказа́ла), and an imperfective verb's page says its future is бу́ду with the
  infinitive. For Portuguese (`pt-words`): every tense with its persons, the personal infinitive, both imperatives,
  the gerund and the participle; the *vós* rows are folded as archaic or regional until you press **Show vós**. For
  Spanish (`es-words`): every tense with yo … ellos/ellas/ustedes, named as Spain's grammar names them (pretérito
  indefinido, pretérito imperfecto …; the future subjunctive is marked archaic), both imperatives (usted, ustedes),
  the gerund and the participle; *vosotros* is shown, since it is the plural you of Spain. With **Case colours** on ([visual aids](Settings-tour#reading-aids)) each case row has its own colour.
- **Character origin** (on a character's page, where the server has the origins pack): how the character's shape came about, from Wiktionary's "Glyph origin" sections: its kind (pictogram, phono-semantic compound …), its parts with their roles (meaning, sound), linked to their own entries, and the explanation, with the Wiktionary credit. Under it the character's historical forms in **Oracle bone script**, **Bronze script**, **Seal script** and **Clerical script**, as far as Wikimedia Commons' Ancient Chinese characters project has drawn them, each with its period, author and licence, drawn in the theme's text colour (the `glyph-forms` pack, #312; Sources lists the credits). Nothing shows when there is no data or no connection.
- **Related** lists the dictionaries' cross-references to other words, linked to search.
- **Grammar** lists the grammar lessons that name the word among their key words, each a link to the lesson (while Grammar is switched on). Once you pass one, the word gets no new Build the sentence or Fill the gap card of its own ([Grammar lessons](Grammar-lessons#review)).
- **Word map** (a [visual aid](Settings-tour#reading-aids), on by default, signed in): the word in the middle and a branch for each kind of word around it: **Words with the same character** (for each character of the word, the words that contain it, words of your installed level lists first, each with its reading and meaning), **Related** (the dictionaries' cross-references), **Opposites** (JMdict's antonyms and CC-CEDICT's "opposite:" notes) and **Looks like** (the look-alike characters of the [look-alike drill](Practice-and-drills)). Each branch has its own line (solid, dashed, dotted, double) beside its name; every word is a link. **Show as text** lists the map line by line. Readings follow your romanisation settings. JMdict's opposites appear after the dictionary is imported again (`qinqin seed`). There are no synonyms: no openly licensed synonym list is bundled.
- **Level badges** (HSK, JLPT and other level schemes you have installed) appear in the entry's header; word-based schemes derive badges for their characters.
- **The header** shows the word large, a Chinese variant beside it labelled traditional or simplified, the readings with a play button, and chips for the levels, the frequency rank, the kind and the decks containing the entry. **+** (Add to deck) is the main action; **Choose a deck** picks another deck. Beside it are icons for **I know this** (a check, in the accent once the word is marked known), **Edit** (a pencil) and **Share**; each shows its name on hover. On a phone the same add button sits in the top bar.
- **Characters** in a word name each character's own entry; each row shows the reading, gloss, radical, stroke count and level when they are known. **Stroke order** plays stroke by stroke over the character's outline with a progress line (勤 · 3 of 13), pauses, and loops, in the theme's accent colour on a transparent background. While the stroke data loads, its place is held, so the page does not jump; if it cannot be loaded (offline, a server error), **Try again** loads it without reloading the page. The data comes from the server's stroke packs, one small file per character, and is kept for offline use once seen online, and for the characters of your saved cards when the app prepares for offline use ([Install as an app and study offline](Install-and-offline)).
- **Frequency**: a rank chip appears where a frequency pack covers the word. Frequency also orders lookup results when a pack exists.
- **Example sentences** are your own first (newest first), then those of the installed sentence packs. The page shows the first three, with **Show 7 more examples** for the rest; each sentence's share icon sits at the end of its source line. The word's Build the sentence card shows them in turn. Sentences you save are private to you; one saved from a book says which book and chapter, and opens it there. Each of your own sentences (saved from the [reader](Reader#saving-more-sentences-of-a-word)) has **Remove**, which also removes the Read the sentence cards made from it and a Build the sentence card made for that one sentence (the word's own Build the sentence card stays and just stops showing it), and **Reading card**, which makes a [Read the sentence](Flashcards-study-sessions#card-types) card of it in the current workspace (#184). Its translation can be typed (**Add a translation**, **Edit translation**; at most 400 characters, empty removes it) or asked from your own AI provider (**Translate with AI**, marked "Translated by AI"; a typed one replaces it and drops the mark).
- **AI examples**: when a word has fewer than three example sentences, the entry offers [**Generate examples**](#ai-examples) written by your own AI provider.
- **Audio**: where an audio pack covers a word, a play button appears. Clips are credited on the Sources page.

### Word family

For German, Russian, Spanish, Portuguese, French and Italian words the entry page shows the word's **family**: the words
made from the same root, so one word helps you learn several (*Fahrer* shows *fahren*, *Fahrt*, *Abfahrt*,
*Fahrzeug*...; *учительница* shows *учить*, *учитель*, *учёный*...). Each family names its root ("From fahren", a link)
and lists its most frequent words that the dictionary has, eight at first and up to 24 behind **Show n more**, each with
its first meaning and a link to its page, with the family's size ("324 words in this family") and the credit of its
data. A compound has a family for each part (*Kindergarten*: *Kind* and *Garten*). Words whose only meanings are rude
are left out. The families come from English Wiktionary's etymologies and "Derived terms" lists (the word family packs,
[Data and licences](Data-and-licences#word-families-wiktionary)); they were joined by a program and can contain a
surprise (*Zeitung* sits in the family of *Zeit*, which is right, if not obvious). The section needs a connection and a
signed-in account, and shows nothing when the server has no word family pack for the language.


### Sayings

The entry page lists the **sayings and idioms** that use the word: *蛇* shows *画蛇添足* and *打草惊蛇*, *Kind* shows
*das Kind mit dem Bade ausschütten*. Three show at first and up to twelve behind **Show n more**, each with its
reading, kind, literal meaning (or, for a chengyu or yojijukugo, its characters' meanings) and meanings, with a link to
**All sayings and idioms**. In Chinese and Japanese a saying counts when it holds the characters (a Japanese word
written only in kana lists none); in Korean when a word of it starts with the word (*말* finds *말이 씨가 된다*);
elsewhere when it has the word as a whole word (in French, Italian and Portuguese also after an elided *l'* or *d'*:
*enclume* finds *entre le marteau et l'enclume*).

The **Sayings and idioms** page (linked under the dictionary search, `/sayings`) lists the workspace language's
sayings, the most notable first: Chinese chengyu, Japanese yojijukugo, proverbs and idioms. A search finds a saying by
its words, reading or meaning, also typed without tone marks or accents (*hua she* finds *huàshétiānzú*); a tab per kind narrows the list. Each saying shows its reading, what it says word for
word, what it means, examples with their translation and, folded, where it comes from; one with a dictionary entry
links it and can be added to a deck. Rude sayings are labelled and come last. The sayings come from English
Wiktionary (the saying packs, [Data and licences](Data-and-licences#sayings-and-idioms-wiktionary)). Both need a
connection: the entry section shows nothing offline or when the server has no saying pack for the language, and the
page says there are no sayings for the language yet and that an administrator can install a pack.

### Words that go together

For Chinese, Japanese, German, Korean, Russian, English, French, Italian, Spanish, Lithuanian and Portuguese words
the entry page shows **Words that go together**: the word's typical phrases,
so you learn which words it is used with (*Entscheidung*: *eine Entscheidung treffen*, *eine falsche Entscheidung*;
电话: 打电话, 接电话; 電話: 電話を切る, 電話をかける). The partner of each phrase is in bold, with the phrase's reading and
meaning where the data has them; twelve show at first and up to 40 behind **Show n more**, with the count and the credit
of the data. The phrases come from English Wiktionary's usage examples (Chinese and the other word languages), JMdict's
expressions (Japanese), German Wiktionary's "Charakteristische Wortkombinationen" (German) and the Basic Korean
Dictionary's phrase examples (Korean) ([Data and licences](Data-and-licences#words-that-go-together-wiktionary-jmdict));
they were picked by a program and may hold a stray idiom. The section needs a connection and a signed-in account, and
shows nothing when the server has no collocation pack for the language. The [collocation drill](Practice-and-drills#words-that-go-together)
practises them.

## AI examples

A word with fewer than three example sentences (or with AI examples waiting for you) shows **AI examples** under its examples. Pick **Your level** (Beginner, Elementary, Intermediate or Advanced; it starts at the level you used last) and press **Generate examples**: your AI provider writes up to five sentences at that level, each with a reading (pinyin or kana) and an English translation. It uses the key and provider you set in [Settings → AI](Journal-and-AI#setting-up-a-provider), with the journal's limits (30 calls an hour, one at a time); without a key the panel offers no **Generate examples**, and a word with no drafts waiting shows no panel at all. Only the word, its meanings and the examples it already has (sentences you saved yourself among them) are sent.

The server checks every sentence before you see it: it must be mostly in the word's language and script, contain the word (a Japanese verb may be conjugated: 食べた counts for 食べる, as in the reader and the cloze card), repeat no example the word has, and stay under 200 characters; a kana spelling counts for a word written in kanji only when the dictionary ranks that word first for it (はし is not 橋 when 箸 comes first). A reading that is not in pinyin (Chinese) or kana (Japanese) is left out. The panel says how many were left out. Each new example shows **AI-written · model · provider**, with:

- **Keep**: it joins the word's examples, still marked AI-written, and feeds your Word Salad, cloze and vocab cards like any example (with your own sentences, before the dictionary's). Up to ten kept AI examples per word.
- **Delete**: it goes.
- **Report**: pick what is wrong (the word is missing, wrong translation, wrong reading, sounds unnatural, too hard for my level, inappropriate, something else) and **Report and delete**. The report stays in your account (no administrator sees it) so the prompt can be improved later.

A kept AI example has **Delete** and **Report** too. **Generate new examples** replaces the ones you have not kept (when none of the new sentences passes the checks, the earlier ones stay). Keeping or deleting one also refreshes the word's offline copy when you are online. AI examples are yours alone: never shown to other users, never part of a sentences pack, kept per word across your workspaces, in your [backup](Your-data) and removed with your account.

## Your own edits

You can correct written forms and readings of an entry. The edit is stored per user as a patch over the shared data; the shared dictionary is never changed, and clearing a field reverts it to the shared value. Your edited readings are used in the Reader as well.

## Your note

In the entry's side column, **Your note** keeps one private note per word: a mnemonic, a usage warning, a memory hook. Press **Add a note**, type, and **Save**; **Edit** and **Delete** change it later (Delete asks first, there is no undo). Esc cancels editing.

- Plain text only, line breaks kept; nothing is turned into links or formatting. At most 2,000 characters.
- A note belongs to the current workspace, even for a word of another language, like Add to deck. Two workspaces keep separate notes.
- It syncs to your other devices, is in [your backup](Your-data), and appears on the flashcard answer side (see [Flashcards: study sessions](Flashcards-study-sessions)).
- Notes are not searchable yet.
- **Shared mnemonics** under your note list what others shared on the word; you can upvote them, copy one into your note and share your own with your groups or everyone ([Shared mnemonics](Shared-mnemonics)).

## Dictionary corrections

A wrong reading, meaning, part of speech or measure word, or a missing example: **Suggest a correction** on the entry page sends it to the server administrators or your group's admins, and approved corrections show for everyone in that scope, labelled **Corrected on this server** or **in** the group ([Dictionary corrections](Dictionary-corrections)).

## Add to deck

Press **+** (Add to deck, its name on hover) next to an entry's title. The card joins the General deck and keeps the entry's first example sentence for context; **Choose a deck** opens a menu of your other decks and adds the card there instead. In a deck, the button reads **In study deck**. See [Flashcards: study sessions](Flashcards-study-sessions).

## Lookup history

**Search → Lookup history** (`/lookups`, also linked as **Words you looked up** on the Decks page and from **Settings → Your data**) lists the words you looked up in the current workspace, newest first, under the tabs **Today**, **This week** (Monday to Sunday) and **All**: each row shows the word, its first meaning, where you looked it up (book titles, lessons, search; a book you deleted reads "a removed book"), how often (`×4`) and the day of the last lookup, and whether it has **No card**, is **In study** or **Known**. The icon at the end of a row opens the entry.

What counts as a lookup:

- In the reader and in grammar lessons: a hover popup that stays open for a second, or that you move the pointer into, and every tap or selection popup that finds something. The word recorded is the popup's first entry. Moving the mouse across a line records nothing, and popups opened from inside a popup never count.
- In search: opening a result (a click, Enter or a middle click; opening it from the right-click menu is not noticed), and a word tapped in [a photo](#look-up-from-a-photo) (it is recorded as a search lookup). Typing a query records nothing.
- Looking the same word up again within ten minutes only updates "last" (rereading a paragraph does not inflate the count). Visiting an entry page from a link is not a lookup.

Tap rows to select them; while something is selected, **Add 3 to a deck** opens a sheet with your decks (General first) and adds the words there, and **Forget them** removes them from the history (not from the dictionary or your decks). **Select the 2 you keep looking up** ticks the words you looked up at least three times that have no card and are not marked known. **No card yet** beside the count keeps only the words without a card (the count above the list, "3 of 12 words with no card yet", is read out by screen readers when you change it). Adding twice creates nothing new; added words stay in the history. The reader popup says "You've looked this up 4 times." under the buttons of a word you looked up at least three times without a card.

**Clear history…** at the bottom asks first, then deletes the workspace's history on the server, including old search records (older versions kept the text of every search query). It cannot be undone. The switch **Record words I look up** is one setting for your account on every device and workspace; turning it off stops recording (other devices stop at their next save) but deletes nothing, so the page then offers **Clear history too**.

The history lives on your server only (the at most 500 most recent words per workspace), syncs between your devices, and is in your backup. Lookups wait in the open tab for a few seconds before they are saved; a lookup made right before the tab is closed while offline can be lost. Nothing about the history is kept in browser storage: the offline copies the app saves for studying offline leave the history and old search records out. See [Your data](Your-data) for what Clear cannot reach. An [access token](API-Access-tokens) that may read your data can read the history too, like your notes.

## Related

[Reader](Reader) (lookup popups with the same entries), [Data and licences](Data-and-licences).
