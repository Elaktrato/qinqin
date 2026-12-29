# Contract changelog

Changes to the shared rules in `docs/contracts/`, newest first. One entry per change that a client must
follow (a removed route form, a new or retired fixture, a changed answer); typo fixes and rewording are not
logged. Earlier changes: the error catalogue's own changelog in [`auth/README.md`](auth/README.md#changelog)
(#168).

## French and Italian sayings after an elided word (contract 344)

- **`sayings/search.json`**, **`sayings/README.md`** ("An entry's sayings"): in French, Italian and Portuguese a word
  of a saying with an apostrophe is also its part after each apostrophe that has two letters or more, so *enclume*
  finds *être entre le marteau et l'enclume* and *occhio* finds *tenere d'occhio*; other languages are left alone. New
  French and Italian packs and cases in the fixture. Installed saying packs are imported again once.

## Home without a stored layout shows three widgets (contract 343)

- **`settings/core-rows.json`**: `defaultLayout` is Continue course, the study plan and this week (was also the
  activity heatmap, the flashcards summary and the daily goal; Home's head already shows the streak, today's goal and
  the last 28 days). A stored `home-layout` row is read as before and never rewritten by the new default.

## Grammar lessons in many more explanation languages, up to 16 per course (contract 342)

- **`courses/README.md`**: `grammarLanguages` holds at most 16 packs with 16 languages each (was 8), so a course can
  name a grammar pack for every interface language. A course with more is refused as before.
- **Bundled grammar twins** (`grammar/README.md`): packs that explain the lessons of an existing pack in another
  language (`glossLanguage` the explanation language, `translationOf` the source pack, the same lesson ids and
  study-language examples), each described by an `authored/twin.json`: Chinese and Japanese in German, Croatian, Korean and
  each other's language; Korean in Croatian, Japanese and Chinese; Spanish, Portuguese, French and Italian in
  Croatian and in each other; German, English, Russian, Lithuanian and Malay in more interface languages. The
  courses name them in `grammarLanguages`. No change to the routes or the lesson format.

## Audiobooks in nine languages, texts from more libraries (contract 341)

- **[`audiobooks/`](audiobooks/README.md)**: a book's text may come from Project Gutenberg, Aozora Bunko or Wikisource.
  The book file's `gutenberg` number is now `text` (`{library, url}`) and each chapter has its own `textUrl`; the
  languages are de, en, es, fr, it, ja, pt, ru and zh (Chinese and Japanese are matched by sound, see the README).
- **`GET /api/library/audiobooks`**: each book's `gutenbergUrl` is replaced by `textLibrary` and `textUrl`.

## Settings and admin rework: a Community switch (contract 340)

- **`features/switches.json`**: a new switch-only feature **`community`** (last in `features`, also in `switchOnly`).
  `GET /api/features` lists it; `PUT /api/features/community` switches it. Off, the client leaves the Community
  place (friends, groups, challenges, the activity feed) out of the navigation and the community pages say it is
  switched off; the server keeps every community route and its data as they are, like every other switch.

## French, Italian, Portuguese and Russian interface (contract 339)

- **`i18n/README.md`**: the interface catalogues are now `en`, `de`, `es`, `fr`, `hr`, `it`, `ja`, `ko`, `lt`, `ms`,
  `pt`, `ru`, `zh-Hans` and `zh-Hant`; `pt` holds European Portuguese.
- **`i18n/plural-categories.json`**: a bare `pt` locale takes the pt-PT plural rules (0 is `other`), because the `pt`
  catalogue is European Portuguese; `pt-BR` keeps CLDR's rule (0 is `one`). New cases for `pt`, `pt-PT` and `pt-BR`.
- **`journal/entries.json`**: `interfaceLanguages` gains `fr`, `it`, `pt` and `ru`; the "language the interface lacks"
  case now uses `nl`.

## English clitics read as their full words (contract 338)

- **Lookup and segmentation of English contractions** (`lemma/README.md`, English contractions): a clitic piece no
  dictionary entry is written as reads as its full word, the part's offsets and `matched` still the clitic as written:
  *n't* as *not*, *'re* as *are*, *'d* as *would* and *had* (the clitics en-words lacks). *didn't* is now *did* + *not*, *you're* *you* + *are*, *I'd* *I* + *would*; before,
  the clitic had no part. A lookup at the clitic's offset (the web sends the apostrophe's) answers the full word. No
  route or answer shape changes.

## Search follows the person's dictionary order (contract 337)

- **`GET /api/search`** takes `dicts`: the caller's dictionary order (dictionary ids, comma separated: their own, else
  the server's default). Among the words a meaning finds equally well (the same gloss fit), those found in an earlier
  dictionary come first, the dictionaries it leaves out after; a better fit still comes first, and the other tiers
  (written forms, readings) are unchanged. Each hit's `glosses` follow the order. A malformed list (not positive
  integers, more than 100) is 400 `bad_request`.
- **`offline/search.json`**: a case may carry `dicts`; the device's search (`OfflineSearchQuery.dicts`) ranks its
  gloss tier the same way. Three new `cash` cases over two Russian dictionaries.

## Intermediate learner follow-ups: course start from cards, one-character words in words decks, Chinese word splits (contract 336)

- **`courses/start.json`** (new, rule `courses/start`): a levelled course the learner has not started suggests a later
  start from their cards. It is the first section with words whose share of known words is below **0.8**, once an
  earlier section with words reaches 0.8; when every section reaches it, the last section. Sections without words are
  skipped. No suggestion when the first section with words is below 0.8. Taking it records the existing `placement`
  course event; the learner can still start at the beginning.
- **Words decks** (`levels/README.md`, `levels/character-level-queue.json`, `dictionary/README.md`): a word scheme's
  level studies the entries its pack lists, read with the new `GET /api/schemes/{id}/entries?level=…&direct=1`
  (no derived characters), so HSK 1's one-character words (好, 是, 我) are in the HSK 1 words deck; the word-unit
  fixture case now queues its character entry. A one-character word's vocab card is the one a characters deck
  studies, so it never gets a second card. Characters decks are unchanged.
- **Segment rules** (`segment/zh.json`): `splitWords` gains `中的` and `去国`, so `生活中的问题` reads `中 的` and
  `去国外` reads `去 国 外` instead of the rare dictionary words.

## Intermediate learner fixes: known words, month intervals, erhua pinyin, sentence starts (contract 335)

- **Known words** (`frequency/known.json`, `reader/word-states.json`, `reader/display-settings.json`,
  `stats/summary-numbers.json`): a word is known from a card score of **52** (`KNOWN_THRESHOLD`, the score of a
  Mature word, 21 days of stability), not 80 (about 108 days). The reader's `smartThreshold` defaults to 52; a stored
  value is kept. Character mastery and the deck "mastered" figure stay at 80.
- **Interval text** (`scheduler/interval-text.json`): months carry one decimal like years (`1.6 mths` for 48 days,
  `2 mths` for 59), so Hard, Good and Easy no longer share one label.
- **Erhua pinyin** (`tones/pairs.json`): the server joins CC-CEDICT's `r5` to the syllable before it (`hao3 wan2 r5`
  is `hǎo wánr`, bopomofo `ㄏㄠˇ ㄨㄢˊㄦ`) instead of keeping the numbered pinyin; it takes effect when CC-CEDICT is
  imported again.
- **Sentence starts** (`lemma/README.md`, word mode): at the start of a sentence the lower-case spelling ranks before
  the written one (`Ich` → `ich` before the noun `Ich`, `Dort` → `dort` before `Dorn`).

## Anki text import: column names in more languages (contract 334)

- **`anki-import/`** (`csv.json`, `fields.json`, `README.md`): `writtenNames` and `readingNames` gain the word and
  pronunciation names of German, Croatian, Spanish, French, Italian, Portuguese, Russian, Korean, Lithuanian and Malay (`wort`, `palabra`, `слово`, `aussprache`, `ipa`...). In a text
  export without `#columns`, a first row of such names, or of meaning words and language names (`Wort;Bedeutung`,
  `Deutsch\tKroatisch`), is the header when it has two non-empty cells or more, each a name of one same language;
  `слово;Wort` or `Deutsch;njemački` stays a note. English, Chinese and Japanese names make a header from one cell as
  before. The answers' shape is unchanged.

## LibriVox audiobooks shelf (contract 333)

- **A new contract, [`audiobooks/`](audiobooks/README.md)**: the shelf's book files (LibriVox recording, Project
  Gutenberg text, one `[paragraph, start, end, startMs, endMs]` per word), the rights rule (authors dead over 70 years)
  and the alignment method.
- **New routes**: `GET /api/library/audiobooks?language=`, `GET /api/library/audiobooks/{id}/timing` and
  `GET /api/library/audiobooks/{id}/chapters/{n}/audio` (the MP3, fetched from archive.org into the server's cache on
  first use). The library source list gains `librivox`, importable like the other sources.
- **Read aloud**: a book of source `librivox` plays its recording sentence by sentence, with the other voices behind
  it for a sentence without timed words.

## The server's default dictionary order (contract 332)

- **`GET /api/dictionaries`**: a server dictionary the administrator placed in its language's default order carries
  `defaultRank` (1 first), and those come first in the list (by rank), then the rest in install order.
- **`PUT /api/admin/dictionaries/default-order`** (admin): `{language, order}` sets one study language's default order
  (its installed server dictionaries' ids; empty clears it) and answers the dictionary list; another language's, a group
  or personal dictionary, an unknown id or one twice is 400 `bad_request`. Audited `settings_changed` (field
  `dictionaryDefaultOrder`).
- **`settings/dictionary-prefs.json`** (the web rule): without a `dictionaryOrder` of its own, a workspace's order is
  the placed dictionaries by `defaultRank`, then the rest with the interface language's first, then English, then the
  others. Setup's meaning choice starts on the meaning language of the first dictionary of that order.

## Kansai-ben: dialect tags, course and decks (contract 331)

- **`senses/`** (`README.md`, "Dialect tags"): the JMdict import tags each sense with its `<dial>` entities as
  `dial:<code>` (`dial:ksb` Kansai, `dial:kyb` Kyoto, `dial:osb` Osaka…), after the misc, reading and antonym tags; a
  client shows each as a dialect label in the interface language ("Kansai dialect") on the word page and in the
  lookup popup, never as a raw chip. A database imported before has none until JMdict is imported again.
- **A bundled `ja-kansai` course** (`kind: "special"`, #1041): ten units on Kansai-ben, its words named by JMdict
  entry key with course meanings. The course format is unchanged.
- **A bundled deck pack, `ja-decks`**: two theme decks (Kansai-ben everyday words, Kyoto speech) in the `decks-json`
  format of `deck-packs/`, each word a JMdict entry key (`j:<ent_seq>`) whose first sense JMdict tags as Kansai,
  Osaka or Kyoto dialect. No change to the routes or the format.

## Faster grammar list and Health page (contract 330)

- **`GET /api/grammar`**: `lessons=0` leaves the lesson summaries out (the credits, levels and explanation language
  stay), for a page that lists only who made the packs. The answer is gzip-compressed when the request allows it and
  carries a weak `ETag` with `Cache-Control: private, max-age=0, must-revalidate`, like `GET /api/characters`: a
  revalidation over unchanged packs gets a bodyless 304.
- **`GET /api/admin/health`** (`health/README.md`): a full answer shows the slow checks' findings of a full run of the
  last 24 hours again instead of reading the whole database at every visit (not after a repair or a pack change; the
  server refreshes them in the background about once a day);
  `?fresh=1` runs them now. The answer has a new key, `slowCheckedAt` (RFC 3339, UTC; `""` in a fast answer): when
  the slow checks ran.
## Collocation, word family and saved explanation limits (contract 329)

- **`collocations/`**: a pack with more than 1,000 phrases of one word is refused, and a lookup by key reads at most
  1,000 phrases. `POST /api/drills/collocations/words` tries an entry's first 12 phrases for its 3 and spends a token
  of the caller's `lookup` bucket, like `GET /api/lookup`: `429 rate_limited` without one.
- **`families/`**: a lookup starts from at most 64 spellings of the word's key and weighs its first 24 roots by code
  point.
- **`explain/`**: a user keeps at most 10,000 saved answers (the oldest go first). **`backup/`**: a personal export
  carries them as the `explanations` family (manifest count `explanations`), for information only; a restore keeps
  this server's.
- **Pack uploads**: word family, saying and collocation packs are parsed at the upload's review, as exam and
  phrasebook packs are, so a broken one is refused before the licence review.

## French theme decks, course and topic labels (contract 328)

- **A bundled deck pack, `fr-decks`**: eight theme decks of the French of France in the `decks-json` format of
  `deck-packs/` (survival words and phrases, numbers and time, family, food, the café and the restaurant, tu, vous and
  politeness, getting around, false friends for English and for German speakers), each word an `fr-words` entry key
  (`<word>|<part of speech>[|n]`) with its `form` and no `reading`, as `it-decks` has them. No change to the routes or
  the format.
- **A bundled `fr-course`**: the course list (`GET /api/courses`) can now hold a French course, with a start section
  whose units open `fr-grammar`'s sounds lessons and level sections ≈ A1–B1 filled from `fr-levels`, `grammarLanguages`
  naming `fr-grammar-de` and a `skip` list of 12 forms. The course format and the answers are unchanged.
- **Suggested feeds** (`GET /api/library/feeds/suggested`): French ones (RFI's Journal en français facile, France 24,
  franceinfo); `language` may be `fr`.
- **`topics/`** (`README.md`): French labels (`labels/fr.json`) are
  keyed to `fr-words` entries like the Italian ones and carry no reading; the course fill reads them for a French
  course.

## French grammar drills and Starter words (contract 327)

- **`languages/profiles.json`**: `fr` lists `grammarDrills` `genders`, `plurals` and `verb-forms`.
- **`conjugation/tables.json`**: the `fr` families (présent, imparfait, futur simple on at the start; passé simple,
  conditionnel, present and imperfect subjunctive), so a French workspace gets the conjugation drill.
- **`drills/README.md`** "Grammar drills": the French rules (le or la, un or une before a vowel or h, the project's
  list of aspirated h, the plural candidates, invariable nouns, pronominal and phrasal verbs left out, j' in the
  frame before a vowel).
- **`starter/stages.json`**: `thresholds`, `finalStage` and `stages` gain `fr` (French) with Russian's three stages;
  the reading is a noun with its definite article, with the gender after an elided one (`frArticles`: le chat, la
  maison, l'eau (f.), l'arbre (m.), le hibou), never IPA. A new history covers it.
- The server's Starter sets gain `starter-fr` (150 words of the French of France, each naming its `fr-words` key, with
  an English and a German review gloss).

## Italian theme decks, course and topic labels (contract 326)

- **A bundled deck pack, `it-decks`**: eight theme decks of standard Italian in the `decks-json` format of
  `deck-packs/` (survival words and phrases, numbers and time, family, food, drink and the bar, forms of address,
  getting around, false friends for English and for German speakers), each word an `it-words` entry key
  (`<word>|<part of speech>[|n]`) with its `form` and no `reading`, as `es-decks` has them. No change to the routes or
  the format.
- **A bundled `it-course`**: the course list (`GET /api/courses`) can now hold an Italian course, with a start section
  whose units open `it-grammar`'s sounds lessons and level sections ≈ A1–B1 filled from `it-levels`, a reading text
  with English and German translations in every level unit, `grammarLanguages` naming `it-grammar-de` and a `skip`
  list of 27 forms. The course format and the answers are unchanged; a client shows it as any other course.
- **`topics/`** (`README.md`): Italian labels (`labels/it.json`) are keyed to `it-words` entries like the Spanish ones
  and carry no reading; the course fill reads them for an Italian course.

## English contractions in the Reader and English news feeds (contract 325)

- **`languages/profiles.json`**: `en` has `elision` `true`. An English word-mode lookup keeps an apostrophe after a
  letter in the word (a closing one too, *students'*) and reads a contraction no entry matches whole as its parts, cut
  only before its clitics (*it* + *'s*, *we* + *'ll*: `s`, `ll`, `ve`, `m`, `re`, `d`; *n't* before the *n* of a verb
  that takes it, *did* + *n't*), never at a hyphen; a lookup at that apostrophe answers the part it starts, so a
  client sends the apostrophe's own offset there (`lemma/README.md`, "Elided words").
- **Suggested feeds** (`GET /api/library/feeds/suggested`): English ones (BBC Learning English's 6 Minute English, BBC
  News).

## Italian grammar drills and Starter words (contract 324)

- **`languages/profiles.json`**: `it` lists `grammarDrills` `genders`, `plurals` and `verb-forms`.
- **`conjugation/tables.json`**: the `it` families (present, imperfect, future on at the start; preterite,
  conditional, present and imperfect subjunctive), so an Italian workspace gets the conjugation drill.
- **`drills/README.md`** "Grammar drills": the Italian rules (articles by the noun's first sound, the plural
  candidates, invariable nouns, pronominal verbs left out).
- **`starter/stages.json`**: `thresholds`, `finalStage` and `stages` gain `it` (Italian) with Russian's three stages;
  the reading is a noun with its definite article by its first sound (`itArticles`: il gatto, lo zaino, l'acqua, gli
  occhiali), never IPA. A new history covers it.
- The server's Starter sets gain `starter-it` (150 words of standard Italian, each naming its `it-words` key, with an
  English and a German review gloss).

## French hyphenated words and the œ ligature (contract 323)

- **`lemma/README.md`** "Elided words": in a language with `elision` a word no entry matches whole is also cut at each
  hyphen between two letters, the hyphen in neither piece (*dit-il*: *dit* + *il*; *qu'est-ce*: *qu'* + *est* + *ce*;
  *peut-être*, an entry, stays whole). Italian words with a hyphen are read the same way.
- **`languages/diacritics.json`**: `strip` writes the ligatures œ, Œ, æ, Æ as oe, Oe, ae, Ae, so *coeur* finds *cœur*
  and a typed *soeur* is *sœur* with a slip. New `strip` and `formFold` cases (fr).

## English Starter words and an English course (contract 322)

- **`starter/stages.json`**: `thresholds`, `finalStage` and `stages` gain `en` (English) with Russian's three stages;
  the reading is the word as it is written, as Malay's (an English front never shows IPA). Two new histories cover
  it.
- The server's Starter sets gain `starter-en` (163 words of British English, each naming its `en-words` key, with a
  German and a Croatian review gloss).
- **`courses/pack.json`**: an English course (`language` `en`) translates its texts, examples and sentences to build
  into other languages only: such a translation has no `en` and at least one other language (no `en-…` either; five
  new cases). A client shows the translation in the interface language, else none (an English interface, or one the
  course is not translated into, sees the English alone); a sentence to build takes its first translation as the
  prompt.

## Words that go together (contract 321)

- **`collocations/`** (new): the `collocations` pack type (format `collocations-tsv`: word, phrase, partner, reading,
  meaning per line), how a word's phrases are found, `GET /api/entries/{id}/collocations` (up to 40 phrases, total,
  credit), `POST /api/drills/collocations/words` (up to 3 phrases per word, each with its partner and 3 wrong choices)
  and `GET /api/collocation-packs`; the drill `collocations` (mode `choose`). **`packages/pack-types.json`**: the
  type `collocations` (registry `collocation_packs`, no package). Fixtures: `pack.json`, `choices.json`,
  `answer.json`.

## Sayings and idioms (contract 320)

- **New `docs/contracts/sayings/`**: the `sayings` pack type (format `sayings-jsonl`: `sayings.jsonl` or
  `sayings.jsonl.gz`, one saying per line with `text`, `variants`, `reading`, `kind` chengyu/yojijukugo/proverb/idiom,
  `literal`, `meanings`, `examples`, `origin`, `rude`; `pack.json`), which sayings a list and an entry page get
  (`search.json`: kind, a search folded for case, accents and tone marks, a reading also matched without its spaces,
  the rude last; a whole word, in Korean a word's start, or in Chinese and Japanese any run of characters with a
  kanji) and `GET /api/sayings` / `GET /api/entries/{id}/sayings` (`answer.json`: the saying's entry, a chengyu's
  characters with their first meaning, the source; 400 on a bad kind, limit or offset, or a `q` over 100 characters).
  `GET /api/saying-packs` lists the packs' credits (public).
- **`packages/pack-types.json`**: the `sayings` row (registry `saying_packs`, one language, uploadable, no package).
## Starter decks skip regional words and old spellings (contract 319)

- **`frequency/starter-variety.json`** (`frequency/README.md`, "Variety"): the attr `variety` values `regional` (a word
  of a region only, in the Romance packs: Italian teaches the Italian of Italy, French the French of France) and `old`
  (a spelling or form no longer used; also the Spanish packs' value) join `BR`, `pre1990` and `US` as varieties not
  taught: their rows take no place in a Top 500/1000/2000 deck. The fixture's lexicon entries and packs may name their
  own `language` (`packLanguages`); new case: the Italian pack `italian` (Tuscan *babbo*, the old spelling *giuoco*).

## Explain this sentence (contract 318)

- **`explain/README.md`** (new): `POST /api/reader/explain {language, sentence, explanationLanguage?, again?}` answers
  a sentence's translation, its words (reading, meaning, role) and grammar points linked to installed lessons, written
  by the learner's AI key and saved per user, language, explanation language and sentence; a saved answer comes back
  with `saved: true` and no provider call, `again: true` asks anew.

## French (contract 317)

- **`languages/profiles.json`**: an **`fr`** profile (the French of France: Latin script, read word by word, folding
  `diacritics`, gender from the grammar attr, IPA, no compounds, translation exercises) with **`elision`** true:
  *l'homme* is read as *l'* and *homme*, *qu'il* as *qu'* and *il*, while *aujourd'hui* stays whole. Resolve cases
  `fr`, `fr-CA`, `FR_fr`.
- **`offline/search.json`**: the `fr` case (*maison*) now has the capitalised spelling and prefixes of a profiled Latin
  language (*Maison*), as Go's `lang.WrittenSpellings` and `lang.WrittenPrefixes` give them.
- **`library/import.json`**: a text's chapter heading may be French *Chapitre* with a number (*Chapitre 1*, *CHAPITRE
  IV*, *Chapitre 5 : La fin*, the colon after a space, a no-break space or a narrow no-break space as French writes
  it; the other languages' headings keep their rule). New case.
- `GET /api/sources`: Project Gutenberg lists `fr` among its languages (the French books of its catalogue).

## Phrasebooks (contract 316)

- **New `docs/contracts/phrasebooks/`**: the `phrasebook` pack type (format `phrasebook-json`, registry
  `phrasebook_packs`, migration 151; `pack.json`): phrases of one language by situation, each with its reading, its
  translations, an optional note and `hear`, and an optional tip per situation; the situation ids of
  `situations.json`; `GET /api/phrasebooks?language=` (public, credits, hash, phrase count) and
  `GET /api/phrasebooks/{id}` (signed in, every phrase), both kept by the service worker for offline use.
  **`packages/pack-types.json`** gains `phrasebook`.

## German drills: cases, adjective endings, separable verbs, word order (contract 315)

- **`drills/drills.json`**: the registry gains `cases`, `adjective-endings`, `separable-verbs` and `word-order`
  (German, `drills/README.md`, "Grammar drills"); **`events/activity.json`** a count rule for each, and
  **`notebook/notebook.json`** puts them in the `grammar` group. **`languages/profiles.json`**: German's
  `grammarDrills` are `cases`, `adjective-endings`, `plurals`, `separable-verbs` and `word-order` (German joins the
  plural drill, by its article line). `word-order` answers are mode `order`.

## TOPIK-style practice exams (contract 314)

- **`exam-packs/README.md`**: a fourth scoring, `topik`: a paper of reading types only, scored right ÷ questions × 100
  and read as the TOPIK level the score reaches (TOPIK I: level 1 from 40, level 2 from 70; TOPIK II: level 3 from 40,
  4 from 50, 5 from 64, 6 from 77; the real marks scaled to the reading points). Eight new reading types for the
  Korean papers: `topic`, `blank` (one gap), `similar-meaning` (one underline), `main-idea`, `sentence-sequence`,
  `insert-sentence`, `headline` (texts with questions) and `cloze-long` (numbered blanks). The pack list and the `exam`
  event carry `"scoring": "topik"`; a TOPIK paper marks its choices ①–④. **`exam-packs/items.json`**: cases for the
  new types. First pack: `ko-exam-topik1`.

## German practice exams: CEFR scoring and notices to match (contract 313)

- **`exam-packs/README.md`**: a paper's `scoring` may be **`cefr`** (vocabulary, grammar and reading, each section
  out of 100, a pass at 60% of the sections taken; no writing section; choices marked a, b, c), and an exam event
  writes it like `hsk`. The new bank type **`match-texts`** (reading: short notices or ads, and situations that each
  fit one of them). A gap `（　　）` is drawn as a blank line outside Japanese, Chinese and Korean stems.
  **`exam-packs/items.json`**: a valid `match-texts` case and two refused ones. The first such pack is `de-exam-a1`.

## The `print` bridge feature (contract 312)

- **`version/version.json`**: the server's `bridge.features` gains **`print`**: the web app prints a page (the
  printable sheets, the practice exam report) through the shell's `QinqinPrint` plugin, since the Android WebView
  ignores `window.print()`. The level stays 1; a shell without it warns `shellOutdated` (missing `print`) on its
  first-run screen, and the web app's Print says the app cannot print.

## Your year (contract 311)

- **`stats/year.json`** (new): Progress → Your year counts one calendar year of a workspace from the local history,
  the reader's `read` events and the activity cells: the active days, the totals, reviews by grade and card kind,
  study moments by hour, the longest streak inside the year, the hardest words, the most read books, points by
  activity type, the records, and the chart series (a measure by day, week or month, its weekday average, the default
  grain). `stats/README.md` "Your year" has the rule. In-app only; no route changes.

## Graded readers: questions about each chapter (contract 310)

- **`graded/README.md`**: a short text or a story chapter may carry `questions`: none or 2–5 multiple-choice
  questions `{question, meaning, options: [{text, meaning}], answer}` in the text's language and script with short
  English meanings, graded on the device. **`graded/format.json`**: cases for valid questions and every refusal.
  **`graded/catalogue.json`**: each entry gains **`questions`**, a list per chapter (empty where a chapter has none).
  The Reader shows them under the chapter and offers **Listen first** (the chapter read aloud with its text hidden).

## Similar-words drill (contract 309)

- **`drills/drills.json`** `registry` gains **`similar-words`** (Go `drills.IDs`, web `DRILL_IDS`): a sentence with a
  gap and two to four words of a similar meaning (知道 · 认识, wissen · kennen); only one fits. Its item is a group id
  of the language's similar-word data (`zhidao-renshi`), its mode `choose`, with `asked` and `given` (`drills/README.md`,
  "Similar words"). **`events/activity.json`** gains the rule `drill.similar-words` (feature `practice`);
  **`notebook/notebook.json`** puts it in the `words` group.

## Italian, and elided words in a lookup (contract 308)

- **`languages/profiles.json`**: an **`it`** profile (Standard Italian: Latin script, read word by word, folding
  `diacritics`, gender from the grammar attr, IPA, no compounds) and a new member **`elision`** on every profile, true
  for Italian: the language writes a word cut short before a vowel with an apostrophe joined to the next word (l'uomo,
  dell'acqua, c'è) or ends a word with one (po'). Resolve cases `it`, `it-CH`, `IT_it`.
- **`lemma/README.md`** "Elided words": in such a language an apostrophe (`'` or `’`) after a letter belongs to the
  word a lookup sends (the web's `lookupWindow`, the server's `WordSpan`), and a word no entry matches whole is read as
  its pieces up to each apostrophe, the apostrophe kept with the piece before it as the dictionary writes it (`l'` +
  `uomo`); segmentation gives each piece as a token. Elsewhere an apostrophe still ends a word.

## Starter decks skip English words of North America (contract 307)

- **`frequency/starter-variety.json`** (`frequency/README.md`, "Variety"): the attr `variety` value `US` (an English word
  or spelling of North America only) joins `BR` and `pre1990` as a variety not taught: its row takes no place in a
  Top 500/1000/2000 deck. New case: the pack `us`.
- A row whose best entry is of a variety not taught now takes the first other word entry written so (and read so)
  whose variety is taught, by priority, then id, before it is skipped (in the fixture, *money*: the noun, not a US slang
  adjective that sorts first). New case: the pack `mixed`.

## English entries: the US variety and the American IPA (contract 306)

- **`inflection/README.md`**: the entry attr `variety` gains `US` (en-words: a word or spelling of North America only;
  the app teaches British English), `spelling` names an American spelling's British headword (*color*: *colour*), and
  the new attr **`ipaUS`** holds the American IPA where it differs from the British reading. The word page labels such
  an entry ("American spelling · in Britain: colour") and shows the American IPA last in the line under the headword.

## Piper voices for Spanish, Portuguese and Russian (contract 305)

- **`speech/fetch.json`**: four more Piper recipes, one pack per voice: `piper-es-davefx` (male, CC0-1.0),
  `piper-pt-tugao` (female, CC0-1.0 AND CC-BY-4.0; the voice `pt_PT-tugão-medium`, stored under an ASCII name),
  `piper-ru-denis` (male, CC0-1.0) and `piper-ru-natasha` (female, CC-BY-4.0). Available to install lists them, and
  Server admin → Speech lists `es`, `pt` and `ru` as languages. **`speech/piper.json`**: cases for an `es`, a `pt`
  and an `ru` voice (derived with piper-tts 1.9.2), with their maps.

## Piper voices for German and English (contract 304)

- **`speech/manifest.json`**: a speech pack may be format **`piper-onnx-1`**, one Piper voice per pack (language
  `de`, `en`, `es`, `pt` or `ru`): one `model` stating its `voice`, the new role **`config`** (the voice's
  `.onnx.json`) and `licence` files. **`speech/fetch.json`**: recipes gain **`format`**; the three Piper recipes
  `piper-de-kerstin`, `piper-de-thorsten`, `piper-en-cori` (Hugging Face `rhasspy/piper-voices` at a pinned commit);
  the Speech admin's `engine` gains **`espeak`** (the espeak-ng version, empty when the engine cannot load it), and
  `de` and `en` join its languages. **`speech/engine.json`**: protocol **2** (hello's `espeak`, `phonemize`, the Piper
  `load` with `vits` and `synth` with `scales`). New fixture **`speech/piper.json`** (espeak-ng clauses → Piper ids).
- **`speech/api.json`** status: a Piper language lists the voices of its installed packs (one or both); a client
  asks for the learner's voice and the server speaks with the language's first pack when that voice is not installed.
## Word families (contract 303)

- **New `docs/contracts/families/`**: the `families` pack type (format `families-tsv`: `families.tsv` or
  `families.tsv.gz`, one link "word, a word it is made from" per line; `pack.json`), how a word's families are found
  (`lookup.json`: up the links to the roots, down to every member, each once at its least depth, at most 3 families,
  the largest first) and `GET /api/entries/{id}/families` (`answer.json`: per family its root, up to 24 words a
  dictionary has, ranked by the installed frequency packs, the entry itself and rude-only words left out, the total
  and the source; a client's lenient decode). `GET /api/family-packs` lists the packs' credits (public).
- **`packages/pack-types.json`**: the `families` row (registry `family_packs`, one language, uploadable, no package).

## Sound-pair drill (contract 302)

- **`drills/drills.json`** `registry` gains **`sound-pairs`** (Go `drills.IDs`, web `DRILL_IDS`): a word is played
  with no text and the learner picks it among two or three words that differ in one sound. Its item is a contrast id
  of the language's sound-pair data (`p-pp-ph`), its mode `hear`, with `asked` and `given` (`drills/README.md`, "Sound
  pairs"). **`events/activity.json`** gains the rule `drill.sound-pairs` (feature `practice`);
  **`notebook/notebook.json`** puts it in the `words` group.

## An English language profile (contract 301)

- **`languages/profiles.json` gains `en`**: English as a study language, in Latin script, read word by word
  (`wordCounts`), with IPA readings (`ipa`: the Show IPA on cards setting applies), accents folded (`diacritics`:
  cafe finds café), no compounds and no gender. No translation exercises yet (their prompts would be English). `en`, `en-GB` and `EN_us` resolve to it; until
  now English had the fallback profile. English stays the default meaning language of the other study languages.
  Clients that copy the table add the profile; nothing else changes.

## Health checks show at once, the dashboard no longer runs them (contract 300)

- **`health/`** `GET /api/admin/health?fast=1` runs every check but the slow ones (new `report.json` `slowChecks`:
  `database.integrity`, `database.foreignKeys`, `packs.orphans`) and names them in the new answer key `pending`
  (always present, `[]` after a full run). The Health page shows the fast answer at once and asks again without
  `fast` for the rest.
- **`dashboard/`** new `healthRecent`: the dashboard answers in `health` the counts of a full health run of the last
  five minutes (`healthRecent` true), else zeros (`healthRecent` false), and no longer runs the checks itself (on a
  server with every language installed they took 13 s or more). The admin home and dashboard then ask
  `GET /api/admin/health` and show its summary; an older client, such as an app's built-in web app, shows the zeros.

## Corrections of a non-share-alike dictionary are CC BY-SA 4.0 (contract 299)

- **`docs/contracts/corrections/rules.json`** `license`: a correction of a dictionary that is not share-alike (CC BY,
  public domain, CC0) now takes **CC BY-SA 4.0** instead of CC BY 4.0, the licence of the content qinqin writes since
  2026-12-24 (`LICENSING.md`). A correction of a share-alike dictionary keeps that dictionary's licence, as before.
  The server stores the licence when the correction is suggested, so corrections suggested before keep CC BY 4.0. The
  suggest form and the review dialog name the new licence.

## German Starter words (contract 298)

- **`starter/stages.json`**: `thresholds`, `finalStage` and `stages` gain `de` (German) with Russian's three stages;
  the reading is a noun with the first article of its first `article` reading (new `deArticles` cases: die Katze, der
  Teller from der/das Teller, essen bare). Two new histories cover it.
- **`starter/set.json`**: a word may carry a Croatian review gloss, `glossHr` (at most 100 bytes, not shown), beside
  the English one. New valid and refused cases. The server's Starter sets gain `starter-de` (158 words, each keyed by
  its written form).

## A course word pins its reading; a German noun's article per meaning (contract 297)

- **`courses/fill.json`, `GET /api/courses/{id}`**: a unit word gains an optional `pin`, the reading a `form|reading`
  word names (as the entry writes it). A client pins the word's card to it and glosses the word in lessons with that
  reading's first meaning. A German article line (`Gehalt|das Gehalt, die Gehälter`) also matches the entry's one
  article line with that plural. New fill case.
- **`aids/README.md`, "Gender colours"**: a German noun with several article lines (one per noun entry, each sense
  tagged with its line) has the genders of all of them, or of the card's pinned line alone; a reverse card accepts
  the articles the same way; the popup names each meaning's line.

## A whole word before a substring in a meaning search (contract 296)

- **`offline/search.json`**, `GET /api/search`: among the words a meaning search finds by plain meanings, one whose
  gloss holds the query as whole words (no letter or digit right before or after it: "eat out", "eat-in") now ranks
  after a whole or labelled meaning and before one that holds it only inside a longer word ("heat"); the device ranks
  the same way (it finds no meaning inside a longer word). New Korean case `eat` (먹다, 외식하다, then 가열하다 on the
  server).

## A course word names its entry and meaning (contract 295)

- **`courses/pack.json`**: a unit's listed word may be `{"word", "key", "meaning"}` as well as a string: `key` picks
  the dictionary entry among several with the spelling, `meaning` (a title) is the meaning shown in place of the
  entry's first sense. New valid and refused cases (no key and no meaning, an unknown member, a meaning without
  English, a padded key).
- **`courses/fill.json`, `GET /api/courses/{id}`**: a unit word gains an optional `meaning` (a title), the meaning the
  course names for it; a client shows it, in the interface language or English, instead of the entry's first sense.

## A session event keeps no workspace from Setup's delete (contract 294)

- **`DELETE /api/workspaces/{id}?ifEmpty=1`** (contract 275; `auth/errors.json` `not_empty`): a `session` study event,
  which the web app records on the active workspace when it opens, no longer counts as something the workspace holds.
  A workspace whose only rows are session events is deleted (204, its events with it) instead of answering 409
  `not_empty`, so Setup removes the default workspace the app opened in before the learner picked another language.

## Graded stories in chapters (contract 293)

- **`graded/format.json`**: a graded text may be a story in chapters: `chapters` (2–12 `{title, paragraphs,
  glosses}`) instead of the text's own `paragraphs` and `glosses`, at most 20 names; each chapter is held to the story's
  level on its own (`graded/README.md`, Level rule). New valid and refused cases.
- **`graded/catalogue.json`, `GET /api/library/graded`**: every entry gains `chapters` (1 for a short text); a story's
  `length` and `glosses` are all its chapters'. A story is imported as a book with one chapter per story chapter.
- **`readnext/suggest.json`, `POST /api/library/read-next`**: a graded candidate gains `graded.chapter`, the chapter
  its book is at (0 without one); it is counted from that chapter on and opens there.

## HSK 5 and 6: cloze and paragraph order (contract 292)

- **Exam packs** (`exam-packs/README.md`, Question types and Items): two HSK reading types. `cloze` is a text item
  like `text-grammar` (blanks `[1]` … `[n]`, each question with its own choices, stems may be empty).
  `paragraph-order` is a bank item whose bank holds the parts of a text out of order and whose questions, one per
  part, take the places 1, 2, … in turn; every part is used once, the bank is not already in the right order, and
  stems may be empty. `items.json` gains their valid and refused cases.

## Conjugation in Korean (contract 291)

- **`conjugation/tables.json` `korean`**: the conjugation drill applies to a Korean workspace. Its families
  (`conjugation.families`) are `polite` (해요체) and `formal` (합니다체), on at the start, and `connective` (-고,
  -아서/-어서), off; their slots (`present`, `past`; `and`, `so`) take turns as a table language's persons. The forms
  are built by rule from a verb's class (the Korean drill data's list, else 하 for a word in -하다); a typed answer is
  compared as jamo (compound vowels and final clusters as their two keys) without spaces, and an uncontracted
  standard spelling (보아요, 되었습니다, 하였습니다) is accepted. Item keys `<entryId>:<family>` (`1234:formal`); the answers are `drill.conjugation`
  events as before (`drills/drills.json` unchanged).
## Search finds the word of an inflected form (contract 290)

- **`dictionary/search.json`, `GET /api/search`**: a query the lookup reads whole as an inflected form (its lemma rules
  or form index: `comí` → comer, `먹었어요` → 먹다, `valgiau` → valgyti) also finds the words it is a form of, with
  `source: "form"`, in the lookup's order, after the hits written exactly as typed (capitals, stress and accent marks
  the query adds aside: `Como` keeps como first; and #835's form words) and before every other hit, a word found as a
  prefix moving up (`habla` finds hablar first), within the limit. Only an inflection counts (a verb with an attached
  pronoun too: `comerlo` finds comer), not another spelling or other accents alone, a clitic's pronoun or a
  contraction's part (`al` does not find a, el), nor a variant-only entry; not for `kind=character`, a `scheme` filter,
  a query with a space, or Chinese and Japanese (their readings rank in the search). The step spends a token of the
  `lookup` rate limit; with none left, or when the lookup fails, the search answers its hits without the lookup's form
  words (#835's stay). The answer's shape is unchanged. The device's search does not do this.

## Spanish Starter mode (contract 289)

- **Meaning search order** (`offline/search.json`, #207): among the words found by a plain meaning, one whose meaning
  is a whole part of a gloss (between commas or semicolons) ranks before one whose meaning follows a leading label in
  brackets, and both before a gloss that only holds the text, rank order within each (server `lexicon.glossFit`,
  device `glossFit`). The fixture's "money" case now lists деньги ("money") before бабки ("(slang) money, dough").
- **Search by an inflected form**: a query that is no entry's written form but an inflected form in the form index
  finds that word first (comí: comer), also with no other hit (hablábamos: hablar). The device has no form index.
- **Lookup order**: a noun's own headword ranks before a noun the form index makes it a form of (hermana "sister"
  before hermano's feminine), whatever their frequency.

- **Starter stages for Spanish** (`starter/stages.json`, #207): the profile `es` with Portuguese's thresholds
  `[0, 2, 4]` and stages (the picture and the noun with its article, then the same with the picture as a hint, then the
  normal card). The reading is the noun with its definite article from the entry's `grammar` attr (`esArticles`: el,
  la, los, las for a plural-only noun); a feminine noun that begins with a stressed a takes el in the singular (el
  agua, el hacha; its IPA begins with ˈa or, without IPA, its letters with á or há), la abuela keeps la; a noun of
  common gender or with no gender and every other word stay bare; IPA is never on a front. `starterProfile` gives `es`
  for a Spanish workspace, so the Starter offer, the Settings section and the Starter deck `d-starter-es` appear there.
  Three Spanish histories. `GET /api/starter-sets` already listed `starter-es`; its answers are unchanged.

## Pinyin over every word on HSK 1 and 2 papers (contract 288)

- **Exam packs** (`exam-packs/README.md`, Pinyin): a paper may set `pinyin` (hsk papers only); then every Han
  character of a stem, choice, bank option, text or label stands in a `{word|reading}` group, which a client draws
  as the word with its pinyin over it and reads as the plain word elsewhere; a paper without `pinyin` holds no group.
  `items.json` cases may set `pinyin` and gain the valid and refused cases.
## The Korean course; Korean particle, polite-form and number drills (contract 287)

- **A bundled `ko-course`** (#209, Korean plan K16): the course list (`GET /api/courses`) can now hold a Korean course,
  with a start section whose script lessons open the Hangul trainer (`scripts: ["hangul"]`) and two level sections
  filled from `ko-levels`. The course format and the answers are unchanged; a client shows it as any other course.
- **`drills/drills.json`** (#209, Korean plan K19): `registry` adds `particles`, `polite-forms` and `number-readings`,
  so a server counts their answers as activity (`events/activity.json`: one `count` rule each, feature `practice`) and
  `notebook/notebook.json` groups them (`particles` and `polite-forms` grammar, `number-readings` words). Item keys:
  `<frame id>:<noun>` (`eat:사과`), `<dictionary form>:<tense>` (`먹다:past`), `<counter>:<number>` (`개:3`). Each
  answer is mode `choose`, grade 3 or 1, with `given`.
- **`languages/profiles.json`, `ko`**: `grammarDrills` lists the three, so the Practice page shows them for a Korean
  workspace. Their items come from the project's drill data (`grammarData/ko.json`), not from the learner's cards.

## Lithuanian Starter words, interface and explanation language (contract 286)

- **`starter/stages.json`**: `thresholds`, `finalStage` and `stages` gain `lt` (Lithuanian, #206) with Russian's three
  stages (the word with the picture, the word with the picture as a hint, then the normal card); the reading is the
  word with its accent marks (the entry's `stress` reading), or the written word where the dictionary has none. Two new
  histories cover it. The server's Starter sets gain `starter-lt` (148 words, each naming its `lt-words` or
  `lt-words-ai` entry by key).
- **`journal/entries.json`**: `explanationLanguages` gains `lt` (Lithuanian, #206), so the journal's AI can explain in
  Lithuanian; `interfaceLanguages` gains `lt`, the new interface catalogue (`i18n/README.md`: the supported list is now
  `["en", "de", "es", "hr", "ja", "ko", "lt", "ms", "zh-Hans"]`). A browser asking for `lt-LT` gets Lithuanian.

## Malay grammar drills (contract 285)

- **Drills** (`drills/README.md`, "Grammar drills"): two new drill ids, `affixes` (a Malay verb's prefixed form in a
  sentence) and `classifiers` (a Malay noun's counting word), in `registry` (`drills.json`), Go `drills.IDs` and the
  web's `DRILL_IDS`; their `drill.<id>` activity rules (`events/activity.json`) and notebook groups (`affixes`
  grammar, `classifiers` words, `notebook/notebook.json`).
- **Profiles** (`languages/profiles.json`): `ms` lists `grammarDrills` `affixes` and `classifiers`.

## Specialised courses (contract 284)

- **Course packs** (`courses/README.md`, The pack; `courses/pack.json`): `course.json` may carry `kind` (`base`, the
  default, or `special`: a specialised course with only sections without a level, so no levels, placement or section
  exams), `about` (its one line, a title in the interface languages) and `mark` (a short word of at most 24 bytes, no
  control characters, shown on its card while it has no picture). A unit of a section without a level may list its own
  `words` (a written form or `form|reading`, at most 40, each spelling once in the course); listed words in a levelled
  section are refused. New valid and refused cases.
- **The fill** (`courses/README.md`, Listed words; `courses/fill.json`): listed words fill their unit in the listed
  order with `source.kind: "listed"`, are never candidates of a level, and a spelling in no dictionary (or with a
  reading its entry does not have) is unplaced with the reason `not-in-dictionary`. The input gains `listed`. Two new
  cases.
- **Course list** (`GET /api/courses`): each course gains `kind`, `about` and `mark`; a client reads a missing `kind`
  as `base`.

## JLPT N2–N5 exam types and scores (contract 283)

- **Exam packs** (`exam-packs/README.md`, Question types): new `vocab` types `orthography` (a word underlined in kana,
  `__…__`; the choices are kanji spellings) and `word-formation` (one gap `（　　）` for a prefix, suffix or compound part),
  in exam order after `kanji-reading`. `items.json` gains their valid and refused cases.
- **JLPT scores per level** (`exam-packs/README.md`, Scores): the pass mark follows the pack's level (the real one of
  180 scaled to 120 and rounded up: N1 67, N2 60, N3 64, N4 60, N5 54). N1–N3: one part at half, rounded up; at N4 and N5
  language knowledge and reading are one section out of 120, and a one-part exam is on that scale at the full mark. An
  exam with no questions in one part counts as one part at every level (`partOnly`).

## Single characters and Malay learner test (contract 282)

- **Character companions** (`cards/README.md`, `deck-session.json`): a character vocab card (`entryKind: "character"`,
  a Chinese word written with one character such as 是) gets sentence, tone and the opt-in cloze companions as a word
  does; writing still only from the learner day after its first review; never reverse, listening, dictation or
  speaking. The server's eligibility rules are unchanged (they already allowed these).
- **Sentence packs** (Data pack format): a group may carry `"kind": "character"` and is then filed under the character
  entry of its word; another kind is refused. The bundled `zh-sentences-tatoeba-chars` uses it.
- **Text import headings** (`library/import.json`): besides 第…章, "Chapter n" and Markdown headings, a line that is
  only "Kapitel", "Capítulo", "Глава", "Bab", "Skyrius" or "Poglavlje" with a number (Roman numerals in capitals),
  optionally followed by a colon and a title ("Kapitel 7: Der Anfang"), "n skyrius", or 제n장, starts a chapter;
  the whole line is its title. New fixture cases.

## Conjugation in the table languages (contract 281)

- **Conjugation drill** (`conjugation/README.md` "Table languages", new fixture `conjugation/tables.json`): the drill
  `conjugation` also applies to German, Spanish, Portuguese, Russian and Lithuanian, from the studied verbs'
  `conjugation` tables; its item key `<entryId>:<family>` takes a tense as the family there (`5678:preterite`), and
  the workspace-settings key `conjugation.families` names that language's tenses, with their own defaults.

## Graded readers in word languages: German, Russian, Portuguese and Malay (contract 280)

- **`graded/format.json`**: a file of a word language (a language whose profile has `segmentation: spaces`) writes its
  paragraphs in the language's own script: digits and letters outside its script are refused (Chinese and Japanese
  keep refusing Latin letters and digits); a gloss `reading` may be empty; new cases: a valid German file with an
  empty reading, a valid Russian file, German digits, Russian Latin letters, German Han characters.
- **`graded/catalogue.json`**: the catalogue lists `de`, `ms`, `pt` and `ru` texts beside `ja` and `zh`; a word
  language's `length` counts words (letters for Chinese and Japanese). New entries: `de-a1-new-flat`, `ru-a1-hello`.

## HSK 4 sentences into a passage (contract 279)

- **Exam packs** (`exam-packs/README.md`): new reading type `passage-sentences`, a bank item with a `passage` whose
  texts number their blanks `[1]` … `[n]`, one question per blank in order, each answering with a different bank
  option; its questions' stems may be empty. `items.json` gains its valid and refused cases. The `exam` event keeps
  such an item's texts and bank as it keeps the others'.

## German grammar explained in English: a course lesson's own explanation language (contract 278)

- **`courses/fill.json`**: a grammar lesson of the filled course carries `explained`, the language the named lesson is
  explained in, when the lesson is installed and its pack is not explained in English (de-course names de-grammar-hr, explained in
  Croatian, and lists the English de-grammar-en in `in`); absent means English. A client reads it as the named
  lesson's language when it picks the lesson of the workspace's explanation language. New case: "grammar explained in
  another language than English"; the fill input gains `explained` (pack id → language).

## Korean topic labels: the `suggested` review state and the CC BY-SA 2.0 KR licence (contract 277)

- **`topics/labels.json`** (#209, Korean plan K13): a labels file may have `license` `CC-BY-SA-2.0-KR` (labels adapted
  from the Basic Korean Dictionary keep its licence), and an agent label may have `review` `suggested` (confidence
  0.40): the labelling agent's suggestion, which no teacher agent has reviewed yet; `by` names the labeller. A new
  `files` case pins both. The server embeds `labels/ko.json`: the 11,613 beginner and intermediate entries of
  `ko-words`, keyed `krdict:<id>` (homographs apart), all `suggested` until their teacher review, so a Korean course
  fills its units by theme. No route's answer changes shape.

## Lithuanian in the Reader (contract 276)

- **Sources** (#206): `GET /api/library/sources` lists `lt` among Project Gutenberg's languages, and Gutenberg's
  browse and import serve Lithuanian works to a Lithuanian workspace.
- The suggested feeds may be Lithuanian (15min, Bernardinai.lt); the AI prompts name `lt` Lithuanian.

## Learner-test choices (contract 275)

- **Goal amounts** (`goals/README.md`, `goal-amounts.json`): `flashcards:studyTime` adds the time of each finished
  course lesson: from the latest `lesson-started` of the same lesson (course, unit, lesson) after its previous finish
  to the `lesson-finished`, at most 30 minutes, on the learner day of the finish; a finish without a start counts
  nothing. New fixture case. Friends' goal amounts, shared week minutes, the shared goal's days (`friends/`), the
  group board's minutes (`group-board/`), the weekly summary's study time (`weekly/`) and Stats' "studied this month"
  (`stats/`) follow it.
- **`DELETE /api/workspaces/{id}?ifEmpty=1`**: deletes only a workspace with no name, no settings and no row in any
  table of its delete rules but the derived ones (search index, reminder snapshot); otherwise 409 with the new error
  `not_empty` (`auth/errors.json`), and nothing is deleted.
- **Workspace settings** (`settings/`): new key `setupStart` (boolean): Setup acted on where the learner starts; Home's
  start offer then leaves out "Find my level first" and "I know some already".

## HSK practice exams (contract 274)

- **Exam packs** (`exam-packs/README.md`): a paper may set `scoring` (`jlpt`, the default, or `hsk`) and `choices`
  (3 or 4, the default; `sentence-order` keeps 4) and lists its types in its own order (each section's types
  together, sections in their usual order; an `hsk` paper holds only reading and writing, a `jlpt` paper no writing).
  exam.json is read to its exact shape: no null member, member names spelled exactly. New section `writing` and
  question types `match-reply` and `word-bank` (bank items: a `bank` of 3 to 7 options, questions answering with a
  bank index, each option at most once) and `write-character` (a pinyin gap `（yě）` and `accept`, no choices or
  answer). `items.json` gains their valid and refused cases. `GET /api/exam-packs` adds `scoring`.
- **`exam` event** (`events/README.md`): `scoring` after `level` when `hsk`; a bank item's copy keeps `bank` and its
  questions drop `choices`; a typed question keeps `accept`, drops `choices` and `answer`, and its answer is a string.
- **HSK scores** (`exam-packs/README.md`, Scores): each section taken out of 100, passing at 60% of their total.

## Korean in the Reader, Korean Starter words (contract 273)

- **`languages/profiles.json`, `ko`**: `wordCounts` and `translation` are true (#209, Korean plan K18): the Reader takes
  Korean books and counts their words, each word led to its dictionary form by the `ko-lemma` rules (particles and
  endings taken off), and the translation exercises' AI review is written for Korean.
- **Starter stages for Korean** (`starter/stages.json`, #209, Korean plan K15): the profile `ko` with Russian's
  thresholds `[0, 2, 4]` (the picture and the word, then the word with the picture as a hint, then the normal card).
  The front's main text is the written word; its annotation is the entry's standard pronunciation (`pron`) in brackets
  below the word where it differs from the spelling (`koFronts`: 학교 [학꾜]; a word that sounds as written or has no
  pronunciation stands alone); no romanisation. `starterProfile` gives `ko` for a Korean workspace, so the Starter
  offer, the Settings section and the Starter deck `d-starter-ko` appear there. Three Korean histories.
- `GET /api/starter-sets` lists the new set `starter-ko` (153 words named by `ko-words` key, `krdict:<id>`); its
  answers are unchanged.

## Spanish: the word page, IPA on cards, the gender, plural and verb-form drills, Starter words, topic labels, theme decks, the course and the Reader (contract 272)

- **The Reader and the add-on read Spanish** (#207, Spanish plan S8): `languages/profiles.json`, `es`: `wordCounts`
  true (word counts, word states, the Words tab and the Reader's upload language, through `es-forms`) and `clitics`
  the object pronouns Spanish joins to a verb (me, te, se, nos, os, lo, la, los, las, le, les: `pronoun`). A lookup of
  a verb with pronouns joined (dámelo, levantarse, diciéndole) gives the verb with the chain `pronoun me`, `pronoun
  lo` before the form's reason, then each pronoun as a part with the reason `attached pronoun`
  (`lemma/README.md`, "Spanish enclitic pronouns"). The lookup answer's shape is unchanged.

- **A bundled `es-course`** (#207, Spanish plan S7): the course list (`GET /api/courses`) can now hold a Spanish course,
  with a start section whose units open `es-grammar`'s sounds lessons and level sections filled from `es-levels`. The
  course format and the answers are unchanged; a client shows it as any other course.
- **`languages/profiles.json`, `es`**: `genderAid` `grammar` (a noun's gender from es-words' `grammar` attr), `ipa`
  true (its IPA readings follow Show IPA on cards, `settings/ipa-cards.json` gains Spanish cases) and `grammarDrills`
  `["genders", "plurals", "verb-forms"]` (#207, Spanish plan S6).
- **`drills/README.md`, "Grammar drills"**: Spanish's drill data (`grammarData/es.json`: el, los; la, las; the
  present, preterite and imperfect with a frame for each of the six persons, vosotros included) read by the parser it
  shares with Portuguese; `genders` asks el or la and never a feminine noun whose IPA begins with a stressed a (el
  agua); `plurals` asks a noun ending in a consonant whose plural changes a letter or an accent, with the -es and -s
  forms of the word with and without its accents (and -ces for -z) as the other choices; `verb-forms` asks six persons.
  The drill ids and events are unchanged.
- `GET /api/starter-sets` lists the new set `starter-es` (151 words of the Spanish of Spain named by `es-words` key,
  #207); its answers are unchanged. Spanish has no Starter profile yet (`starter/README.md`), so no Starter deck or
  Starter mode appears for it.
- **`topics/`** (`README.md`): Spanish labels (`labels/es.json`) are keyed to `es-words` entries like the Portuguese
  ones; review `disputed` (0.50) also marks a word no teacher has read yet, with `by` naming only the labeller.
- **A bundled deck pack, `es-decks`** (#207): eight theme decks of the Spanish of Spain in the `decks-json` format of
  `deck-packs/`, each word an `es-words` entry key with its `form` and no `reading`, as `pt-decks` has them; the Spain
  and Latin America deck in pairs. No change to the routes or the format.

## Lithuanian tables and forms (contract 271)

- **`inflection/tables.json`** (version 4, #206): declension rows `locative` and `vocative` (after `prepositional`,
  before `short`), columns `masculine-plural` and `feminine-plural` (a Lithuanian adjective, after `plural`) and the
  tense `past-frequentative` (after `past`); three Lithuanian cases. The two cases that showed an unknown case with
  `vocative` now use `ablative`.
- **`lemma/forms.json`** labels: `freq` is "past frequentative"; `loc2` "locative" as before (a Lithuanian locative).
- **Levels packs** (`levels.json`, #203): an entry `{"form", "reading", "key"}` may name its word by dictionary entry
  key, tried first, as a deck pack's entry does (`deck-packs/README.md`); without a live word of that key the form and
  reading resolve as before. `lt-levels` gives keys: Lithuanian words spelt alike fold to one plain reading.

## Malay Starter words (contract 270)

- **`starter/stages.json`**: `thresholds`, `finalStage` and `stages` gain `ms` (Malay, #210) with Russian's three
  stages (the word with the picture, the word with the picture as a hint, then the normal card); the reading is the
  written word. Two new histories cover it. The server's Starter sets gain `starter-ms` (158 words, each naming its
  `enwiktionary-ms-en` or `ms-en-ai` entry by key).

## Korean Hanja, the Hangul keyboard: the profile's `hanja`, search by a word's Hanja, clusters in initial queries (contract 269)

- **`languages/profiles.json`**: every profile gains `hanja` (true for `ko` only, #209, Korean plan K9): the language
  keeps the Han characters of its words of Chinese origin in the word entry's `origin` attr.
- **`GET /api/search`**: in a language whose profile has `hanja`, a query of Han characters only also finds the words
  whose `origin` holds it, with the new source `origin` (學 finds 학교 and 학생, 學校 finds 학교 and 대학교), after the
  written forms: the origins that begin with the query first, then by rank, then the shortest. The answer's shape is
  unchanged. The device's offline search does not search origins.
- A Korean character page (a Hanja of the bundled `ko-hanja-chars`) lists the words found that way instead of the
  words that start with the character.
- **`languages/hangul.json` `initialQuery`**: a final cluster in an initial-consonant query stands for its two
  consonants (ㅄ finds 버스, as a desktop input method joins two lone consonants), at most 32 initials once split. New
  **`languages/hangul-input.json`**: the on-screen 2-set keyboard (web only).

## Practice exams (contract 268)

- **Exam routes** (`exam-packs/README.md`, Routes): `GET /api/exam-packs` (public) lists the installed exam packs with
  their paper, `GET /api/exam-packs/{id}` serves a pack's items with their answers, `POST /api/exam-packs/words`
  resolves a report's words against the dictionaries, and `POST /api/exams/tutor` writes the AI tutor's note.
- **Two new study events** (`events/README.md`): `exam`, a handed-in practice exam with a copy of its questions and
  the answers (`exam-packs/README.md`, Exams), which counts one point under `practice` in activity
  (`events/activity.json`); and `exam.note`, the tutor's note on one exam, which counts nothing.

## Lithuanian: profile and accent marks (contract 267)

- **`languages/profiles.json`** gains the `lt` profile (#206): Latin script, `readings: ["stress"]` (the accented
  spelling written in the word), `folding: ["accents", "diacritics"]`, gender from the `grammar` attr, word counts.
- **New fixture `languages/accents.json`**: the Lithuanian acute, grave and tilde (and the dot an accented i keeps)
  are stripped for search and typed answers (`accents` folding); an accented spelling's marks are written into the
  word as `stress.json`'s apply does, now with the mark the spelling writes (acute, grave or tilde), not only U+0301.
- **`languages/diacritics.json`**: `strip` also removes the ogonek, caron, dot above and macron (ą č ė ū), so a
  Lithuanian form's search key folds them (zmogus finds žmogus); Portuguese keys are unchanged.

## Korean: Hangul search keys, word forms (lemma format 3), the Korean interface (contract 266)

- **`lemma/` engine format 3** (`lemma/README.md`, "Jamo tables"): a table may set `jamo: true` (the surface and every
  rule's `from`, `to` and stem `notSuffix` entries are read as conjoining jamo, each candidate is composed back into
  syllables), the stem predicate `lastIn` (the stem's last code point is in a script) and the scripts `jamo-vowel` and
  `jamo-final`. A format-2 table that uses any of them is refused; an engine of format 2 keeps its bundled copy of a
  format-3 table (`parse.json` and `budget.json` gain cases).
- **New `lemma/ko.json`**: decomposition and composition cases and Korean deinflections derived from the grammar
  (particles, the polite, past and formal endings, honorific 시, the -아/-어 form of irregular verbs), with the work and
  candidates of the table on hard words. The table is the bundled `ko-lemma` pack (`plugins/data/ko-lemma/rules.json`,
  #209, Korean plan K3); Go and the web engine run it unit for unit.
- **Korean interface** (`journal/entries.json` `interfaceLanguages`, `i18n/README.md`): `ko` is an interface
  language (web catalogue, mails, Android widget and first-run screen).
- **`languages/profiles.json`, `ko`**: `readings` `["pron"]` (the standard pronunciation in Hangul, not a
  romanisation), `folding` `["hangul"]`, `compounds` false (#209, Korean plan K1).
- **New `languages/hangul.json`**: syllable blocks and their jamo, initial consonants, batchim, NFC, the Revised
  Romanization (only search reads it: owner answer Q3 b), a form's and a query's search key, initial-consonant queries.
- **`GET /api/search` and the device search** (`offline/search.json`): in Korean the query is read in NFC; a query in
  Latin letters finds the forms whose Revised Romanization it is or begins (`saram` and `sar` find 사람; the server
  keeps the key in `forms.fold`, the device in its form index), and an initial-consonant query, also mixed with
  syllables, finds the forms that begin with syllables of those initials (`ㅅㄹ` and `사ㄹ` find 사랑), after the
  spellings. The answer's shape is unchanged. A Korean dictionary kept on a device needs installing again to be found
  these ways (no Korean dictionary has shipped yet).
- **`cards/typed-answers.json`**: Korean cases (conjoining jamo are the syllable, spaces are not judged, a
  romanization is never an answer). The journal's and the AI's script check takes Hanja in Korean text as Korean.

## Malay interface and explanation language (contract 265)

- **`journal/entries.json`**: `explanationLanguages` gains `ms` (Malay, #210), so the journal's AI can explain in
  Malay; `interfaceLanguages` gains `ms`, the new interface catalogue (`i18n/README.md`: the supported list is now
  `["en", "de", "es", "hr", "ja", "ms", "zh-Hans"]`). A browser asking for `ms-MY` gets Malay; Indonesian (`id`) still
  gets English.

## Exam packs (contract 264)

- **A new pack type `exam`** (format `exam-json`, registry `exam_packs`; `exam-packs/README.md`, fixture
  `exam-packs/items.json`; `packages/pack-types.json` gains the row): practice-exam questions for one level of one
  language (#659, bundled `ja-exam-n1`), single questions and texts with their questions, each tagged with its question
  type and optionally the word or grammar lesson it tests, and the paper the level's exam follows. An administrator
  may upload one; the pack lists and the licence pages show it like any other. No route reads it yet.

## Spanish search ignores accents (contract 263)

- **Spanish's profile** (`languages/profiles.json`, #207): `folding` is `["diacritics"]`, `translation` true and
  `compounds` false. Search ignores accents, the diaeresis and the tilde of ñ (`languages/diacritics.json`: árbol is
  `arbol`, niño `nino`), after the forms as typed (`offline/search.json`: `ano` lists *ano* before *año*); migration
  147 gives the Spanish forms already stored their key. Typed answers take a slip of marks as right with a correction
  unless the typed form is another word (`cards/typed-answers.json`: *nino* for *niño* is right, *ano* for *año*
  wrong). The answers' shapes are unchanged.

## A Malay language profile (contract 264)

- **`languages/profiles.json` gains `ms`** (#210): Standard Malay of Malaysia in Latin script, read word by word
  (`wordCounts`), with translation exercises and no compounds. `ms`, `ms-MY` and `ms_BN` resolve to it; Indonesian
  (`id`) keeps the fallback profile. Clients that copy the table add the profile; nothing else changes.

## A word before an entry that only points at another (contract 261)

- **`GET /api/search` and the lookup** (`lemma/README.md`, "Variant yields"; `lemma/pt-forms.json` gains *acabo*):
  in a language with a live form index, a written form whose own entries are only variant pointers ("(Brazil)
  nonstandard form of acabado") lists the word the index makes it a form of (*acabar*) first. Search adds such
  words to the answer with the new `source` value `"form"` (`dictionary/README.md`); the answer's shape is otherwise
  unchanged, and a device search keeps its order (it has no form index).

## Reader keys re-authenticate; import limits (contract 260)

- **`POST /api/admin/problem-reports/keys` re-authenticates the administrator** (`auth/admin-reauth.json`): the body
  carries the proof beside `{name}`, as every re-authenticated route. **Sign everyone else out now** deletes every reader
  key, and a key is deleted once its maker is no longer an active administrator (`problem-reports/README.md`).
- **Every import takes the per-user import slot**: `POST /api/library/upload` and `POST /api/library/import` of any
  kind (not only `url`) answer 429 `import_busy` while another import of the user runs (`auth/errors.json`). A book, web page,
  feed or text over the parser limits (`library/README.md`) is refused as too large or invalid; the answers' shapes are unchanged.

## Set phrases count as reached in a course text (contract 259)

- **The reading lesson** (`courses/README.md`, `text`): a course word of several words (a set phrase, Portuguese *bom
  dia*, *faz favor*) that the learner has reached counts as reached where it stands whole in the unit's text: every
  word the segmenter finds in it gets no reading. `pt-course`'s greeting and café texts now use *Bom dia*, *por
  favor* and *tosta mista*. The answers are unchanged.
## Russian search reads the spelling from before 1918 (contract 259)

- **`GET /api/search` in Russian** (`offline/search.json`, new member `preReform`): when no tier before it found a
  word, a last written tier finds the forms written as a spelling of today of the query read as one printed before
  the 1918 reform (`lang.PreReformSearchSpellings`: `хлѣбъ` finds хлеб, `разсказъ` рассказ, `онѣ` они), before the
  reading and gloss tiers. The answer's shape is unchanged; a device search ports the tier (`offline/pre1918.ts`).
## Feed articles carried whole in words (contract 259)

- **`library/feeds.json` gains `fullTextWordsMin` (80)**: an item's own text is whole, and `full` true, from
  `fullTextMin` Han and kana or from `fullTextWordsMin` words of other letters (German, Russian, Portuguese). Words
  count only in `content:encoded` or Atom `content`, not in a description standing in for it, and a text that ends
  cut off (an ellipsis, a "Read more" link) is never whole, in any language; a new case pins these. `POST /api/library/feeds/import` reads such an item from the feed instead of its
  page. The answer's shape is unchanged; a client keeps showing **Full text** from `full`.
## European Portuguese course (contract 258)

- **A bundled `pt-course`** (#749): the course list (`GET /api/courses`) can now hold a Portuguese course, with a start
  section whose units open `pt-grammar`'s sounds lessons and level sections filled from `pt-levels`. The course format
  and the answers are unchanged; a client shows it as any other course.
## Typed answers read pt-frequency (contract 257)

- **`GET /api/lemma-forms/others` reads `pt-frequency`** (#812, `cards/typed-answers.json`): the pack now counts a form
  written without the accents of a more frequent form for that form's word (numero for número, not numerar), so it is
  a decontaminated pack (`api.OthersFrequencyPacks`). A form of another word among its 5,000 most frequent is now in
  `others`, unless the teachers' verdict on the pair (`server/internal/lemmaforms/reviewed-pt.tsv`, pairs ranked 2,000
  to 8,000) makes it a slip; a verdict can also make a pair ranked beyond 5,000 block. The answer's shape is unchanged;
  a client keeps reading `others` as before.
## Portuguese Starter mode: the noun with its article (contract 257)

- **Starter stages for Portuguese** (`starter/stages.json`, #748): the profile `pt` with Russian's thresholds `[0, 2, 4]`
  and stages (the picture and the word, then the word with the picture as a hint, then the normal card). Its reading
  is the word with its definite article from the entry's `grammar` attr (`ptArticles`: o and a by gender, os and as for
  a plural-only noun; a noun of common gender or with no gender, and every other word, stay bare); IPA is never on a
  front. `starterProfile` gives `pt` for a Portuguese workspace, so the Starter offer, the Settings section and the
  Starter deck `d-starter-pt` appear there. Three Portuguese histories.
- `GET /api/starter-sets` lists the new set `starter-pt` (151 words named by `pt-words` key); its answers are unchanged.
## German separable verbs: the clause in a lookup (contract 257)

- **`separableParticles`** (`languages/profiles.json`): the particles a separable verb of the language leaves at the
  end of a main clause; German's list, empty for every other language.
- **`GET /api/lookup`** in word mode for such a language: the client sends the clause around the word (at most 200 code
  points, `LOOKUP_CLAUSE`; a longer clause sends the word), and the server's text limit is 200 code points (was 64).
  When the clause ends in a particle, the answer starts with the verb written with it, reason `separable verb`
  (`lemma/README.md`, "Separable verbs").
## Older Russian spellings in the Reader (contract 257)

- **`languages/profiles.json`: `ru` `folding` gains `pre1918`**: a Russian word no entry matches whole is looked up by
  today's spellings of a word printed before the 1918 reform (`lemma/README.md`, "Older Russian spellings": хлѣбъ is
  хлеб, новаго нового, разсказъ рассказ); its results span the word as written and their `reasons` start with `older
  spelling`.

## Portuguese in the Reader, translation exercises and stories (contract 256)

- **`languages/profiles.json`: `pt` `wordCounts` and `translation` are true** (#752): the Reader reads Portuguese whole
  words through the form index (`pt-forms`) and the clitic rules (`pt-lemma`): word counts, word states, the Words tab,
  the Library and the upload language; the translation exercises are offered.
- **Lookups of older Portuguese spellings** (`lemma/README.md`, "Older Portuguese spellings"): a word no entry matches
  whole is looked up by the spellings it stands for in a text from before the reforms (ph, th, rh, y, doubled
  consonants, the silent c and p of 1990, accents by the search key); its results span the word as written and their
  `reasons` start with `older spelling` (or `other accents` when only the word's own accents differ).
- **Reflexive senses first**: a verb read with the pronoun se joined to it (chama-se) lists, per dictionary, the senses
  labelled reflexive or pronominal first.
- The AI prompts name Portuguese "European Portuguese"; the suggested feeds may be Portuguese (RTP Notícias).

## Portuguese grammar drills: noun gender, plurals and verb forms (contract 255)

- **Two drills** (`drills/drills.json` registry, `events/activity.json` rules, Go `drills.IDs`, web `DRILL_IDS`;
  `notebook/notebook.json` group `grammar`; #746): `plurals` (a Portuguese noun's plural, item `<entryId>`) and
  `verb-forms` (a Portuguese verb's form for a tense and person, item `<entryId>:<tense>:<person>`, tense `present`,
  `preterite` or `imperfect`, person `1s`, `2s`, `3s`, `1p` or `3p`); mode `choose`, grade 3 or 1 with the extra member
  `given` (the form picked).
- **`grammarDrills` of Portuguese** (`languages/profiles.json`): `genders`, `plurals` and `verb-forms`. The `genders`
  drill asks a Portuguese noun by its article; `given` is the gender picked, `m` or `f`.

## One language at a time on the Packs page (contract 254)

- **`GET /api/admin/language-packs`, `POST` and `DELETE /api/admin/language-packs/{code}`** (admin;
  `auth/permissions.json`): each study language the bundled packs offer with its packs with English meanings
  (`packs`, `installed`, `bytes`), its dictionaries in other meaning languages (`meanings`), and every user's
  `workspaces` and live `cards` in it (numbers only); `running` is the job under way (`{language, kind, done, total}`,
  kind `install` or `remove`, or `setup` with no language while the first-start seed runs; progress in packs; null:
  none), `failed` the language whose last install failed. The POST `{meanings}` installs, in the background, the
  language's bundled packs that are not installed in their bundled version (202; `404 not_found` for a language not
  offered, `400` for a meaning language it does not offer, `409 seed_running` while a job, the first-start seed or the
  update's reseed runs; audited `packs_seeded` with the `language`). The DELETE re-authenticates
  (`auth/admin-reauth.json`) and uninstalls the installed bundled packs of that language alone (`404` when none is,
  `409 seed_running` as above; each audited `pack_uninstalled`); learners' workspaces, cards and progress stay. Both
  record the server's language choice from what is installed (an install leaves a stored or default "every pack" as
  it is), which a plain `qinqin seed` follows unless `QINQIN_SEED_LANGUAGES` is set.

## Portuguese theme decks (contract 253)

- **A second bundled deck pack, `pt-decks`** (#750): eight European Portuguese theme decks in the `decks-json` format
  of `deck-packs/`, each word a `pt-words` entry key (`<word>|<part of speech>[|n]`) with its `form` and no `reading`
  (the IPA comes from the dictionary). No change to the routes or the format; a client shows them as it shows
  `ru-decks`.

## Russian in the Reader, translation exercises and stories (contract 252)

- **`languages/profiles.json`: `ru` `wordCounts` and `translation` are true** (#728): the Reader reads Russian whole
  words through the form index (`ru-forms`): word counts, word states, the Words tab, the Library and the upload
  language; the translation exercises are offered. A client loads word states and coverage in every language whose
  profile has `wordCounts` (German's Words tab too), not only Chinese and Japanese.
- **`reader/coverage.json`** gains a Russian case: a combining mark after a word character continues its unmatched
  run (кни́ги is one), and the Words list shows no reading written in the word (it spells the form, not the lemma).
- **`translation/translation.json`** gains a Russian `translations` case: in a language whose reading is written in
  the word the server drops the model's stress marks from translations and corrections (`journal/README.md`,
  "Annotation"; a correction that only adds them is `noChange`), and the client draws stress from the dictionaries.
- **`story/story.json`**: a `uses` case may name its `language`; Russian compares text, words and forms without stress
  marks and with ё as е, and a story's paragraphs and title lose the model's stress marks.
- The script checks of AI output know Cyrillic (ru, uk, be, bg, mk): a correction, model translation, conversation
  partner reply or AI example sentence without a Cyrillic letter (a translation or reply: with fewer than half its
  letters Cyrillic) is refused as in the wrong script.

## Grammar explanation language per workspace (contract 251)

- **Grammar packs name their explanation language and the pack they translate** (`packages/` manifest, #766):
  `glossLanguage` (now also for `grammar` packs; `en` when absent) and `translationOf` (grammar only: the pack whose
  lessons this one explains under the same ids). `GET /api/grammar` and a lesson's `pack` carry `glossLanguage` always
  and `translationOf` when set (migration 145 adds both columns to `grammar_packs`).
- **One pack per group, one point per lesson** (`grammar/explanation.json`, new): a workspace sees, of a pack and its
  translations, the one in its explanation language, and a run of a translation's lesson is recorded under the
  source's point (`ru-grammar:<lessonId>`), so switching keeps the progress and the reviews.
- **A new workspace-settings key `grammarLanguage`** (`settings/workspace-settings.json`): the chosen explanation
  language; without it the meaning language, else the interface language.
- **The entry answer's `grammar` links carry `glossLanguage`, and `point` is the source's** (`dictionary/entry.json`,
  `grammar/README.md` "Key words"); a client links one lesson per point.

## Explicit words per gloss language and per dictionary (contract 250)

- **`senses/display.json` version 3** (#799): `explicitWords` is an object by gloss language (`en`, `de`), each with
  `always` and `topic` lists; a gloss is read by its sense's `glossLanguage` list (absent: `en`; another language has
  none), and the `topic` words only for a sense without the tag `labelled`. Cases and `glossMarks` may name a sense's
  `glossLanguage`.
- **The sense tag `labelled`**: a dictionary pack's manifest may say `rudeLabels: true`; the importer tags its senses
  `labelled`. A client shows the tag nowhere as a chip.
- **`labelWords.vulg`** starts with `vulg` (vulgar, vulgär and HanDeDict's "(vulg)"); `vulgaris` and `vulgare` stay no
  labels.

## The Portuguese word page and cards: gender, IPA on cards (contract 249)

- **Portuguese nouns take their gender from `grammar`** (`languages/profiles.json`: `pt` `genderAid` `grammar`, #745):
  gender colours and the gender's name on the word page and cards, as Russian's (`inflection/grammar.json`).
- **The `genders` drill follows `grammarDrills`, no longer `genderAid`** (`languages/profiles.json`): Russian's list
  becomes `genders`, `aspect-pairs`, `case-endings`; Portuguese has a gender aid but no gender drill yet (its o/a drill
  is P9's), so the Russian three-gender drill is not offered for it.
- **A new profile member `ipa`** (`languages/profiles.json`, true for Portuguese only): the language's IPA readings
  follow the workspace's Show IPA on cards setting; German's IPA stays a plain reading.
- **A new workspace-settings key `ipaCards`** (`settings/ipa-cards.json`, `settings/workspace-settings.json`): `back`
  (the default: IPA with a card's answer only) or `never`. On a card's front an IPA reading of such a language is never
  shown and never a hint (`cards/hints.json` gains two `entries` cases, which may name their `language`).

## Russian grammar drills: noun gender, aspect pairs and case endings (contract 248)

- **Three drills** (`drills/drills.json` registry, `events/activity.json` rules, Go `drills.IDs`, web `DRILL_IDS`;
  `notebook/notebook.json` group `grammar`; #722): `genders` (a Russian noun's gender, item `<entryId>`), `aspect-pairs`
  (a listed verb's aspect partner, item `<entryId>`) and `case-endings` (a noun's singular form in a sentence frame,
  item `<entryId>:<case>`, the five cases after the nominative); mode `choose`, grade 3 or 1 with the extra member
  `given` (the gender `m`, `f` or `n`, or the form picked).
- **The profile member `grammarDrills`** (`languages/profiles.json`): the grammar drills that read a language's own
  drill data, `aspect-pairs` and `case-endings`; Russian has both, every other profile none. The `genders` drill
  follows `genderAid` `grammar`.

## The Russian course: stressed texts, words left out, grammar in German (contract 247)

- **Stressed texts and examples** (`courses/pack.json`, `courses/fill.json`, `courses/README.md` "The pack", #725): a
  unit text may carry `titleReading` and `reading`, its title and body with stress marks (U+0301), in a language that
  writes its stress in the word (Russian) only; stripping the marks gives the title and body back exactly. There, an
  example's `reading` (and a sentence to build's) is its text with stress marks. The fill serves them with the text; a
  client draws the marks over the text and shows no reading line or ruby for them.
- **Words left out of the fill** (`skip`): written forms of level-list words that are no candidates (≈ B1 of
  `ru-levels` is a frequency band); not unplaced, not counted.
- **Grammar in another explanation language** (`grammarLanguages`: pack id → language → pack id): a grammar lesson of
  such a pack carries `in` (`{language: {point, available}}`), the same lesson in each language's pack; a client shows
  the one of its interface language when it is installed, else the lesson as named.

## Theme decks: deck packs under Ready-made decks (contract 246)

- **A new pack type `decks`** (format `decks-json`; `packages/pack-types.json` gains the row, after `lemma-forms`;
  new `deck-packs/README.md` with `pack.json` and `resolution.json`; #726): ready-made decks of one language, each with
  an id, titles and an optional note per interface language and its words by entry key, written form and reading.
  Not a levels pack: its words get no level badge, join no character map and may be in several decks.
- **Routes**: `GET /api/deck-packs[?language=]` (public: the packs with their credits and their decks' ids, titles,
  notes and sizes) and `GET /api/deck-packs/{id}` (signed in: every deck's words, resolved by key, then by form and
  reading, unknown and repeated words left out; each word the entry base fields plus `gloss`).
- **A learner's copy** (`decks/system-deck-ids.json` gains cases of `kind` `theme`): `d-thm-<slug(packId)>-<fnv1a32(packId
  NUL deckId)>`, named "<title> · <pack name>", with the level source variant `{type: "level", packId, level: <the deck's
  English title>}`; the sync rows are unchanged.

## Russian word page and cards: gender from the grammar attr, six case colours (contract 245)

- **Gender aid from the grammar attr** (`languages/profiles.json`, `languages/README.md`, #721): `genderAid` gains
  `grammar`, Russian's: a noun's gender is the `gender` of its entry's `grammar` attr (`inflection/grammar.json`), not
  an article reading; a common-gender or plural-only noun, or another part of speech, has none. Before, Russian had no
  gender aid. The `articles` drill and the reverse card's article stay German's (`article`).
- **Gender colours for Russian** (`aids/README.md`, "Gender colours"): a Russian noun's masculine, feminine and neuter
  take der's, die's and das's colour and underline, named "masculine", "feminine", "neuter" (no article), on the
  word page's headword and the line under it, and on a card's word and its short mark.
- **Case colours for six cases** (`aids/README.md`, "Case colours"): the instrumental (from Dark2 blue-violet
  `#7570b3`) and the prepositional (from tab10 brown `#8c564b`) have colours, so a Russian table's six case rows are coloured;
  the short-form row has none.

## Russian Starter mode: stages, keyed set words and German review glosses (contract 244)

- **Starter stages for Russian** (`starter/stages.json`, #724): the profile `ru` with thresholds `[0, 2, 4]` and final
  stage 3: the stressed word (the entry's `stress` reading) with the picture on the front, then with the picture as a
  hint, then the normal card; no romanisation stage. `starterProfile` gives `ru` for a Russian workspace, so the
  Starter offer, the Settings section and the Starter deck `d-starter-ru` appear there. Five Russian histories.
- **Set words name their entry key** (`starter/set.json`): a word may carry `key` (the dictionary's entry key, a
  ru-words key such as `ко́шка|noun`), resolved first, then the form and reading; and `glossDe`, a German review gloss
  beside the English `gloss` (neither is shown or stored). A key or gloss over 100 bytes, or one key twice, is refused.
  The answers of `GET /api/starter-sets` and `GET /api/starter-sets/{id}` are unchanged; `starter-ru` is a new set.

## Portuguese word forms and clitics (contract 243)

- **Portuguese form index** (`lemma/README.md`, "Portuguese grammemes", #741): the pack `pt-forms` (type `lemma-forms`)
  with the project's grammemes (`pret`, `imperf`, `plupf`, `cond`, `subj`, `neg`, `PINF`, `GER`, `PCP`, `dimin`, `augm`,
  `CNTR`) and their labels; `CNTR` marks a contraction's part (do: de, o), which a lookup lists after the word's own
  entries. New fixture `lemma/pt-forms.json`.
- **Portuguese clitics** (`lemma/README.md`, "Portuguese clitics"): the bundled rule table `pt-lemma`
  (`plugins/data/pt-lemma/rules.json`); a rule's candidate of the whole word is also looked up through the form index
  (chama-se → chama → chamar), and the pronouns the rules' reasons name become part entries after the verb, in the
  order they stand in the word. Ranking key **parts last** after matched length, parts in their probes' order; a part
  alone is no result.
- **Profiles** (`languages/profiles.json`): a new member `clitics` (pronoun → part of speech of its entry; Portuguese
  only, `{}` elsewhere). A language whose profile reads no compounds probes only the whole word ("Alphabetic
  languages").
- **Typed answers** (`cards/typed-answers.json`): the form index joins `others` through the new route
  `GET /api/lemma-forms/others` (`{others, known}`: every other form of the answer's own word; forms of words among the
  5,000 most frequent of a decontaminated frequency pack, none yet; whether the answer written as one word is a form);
  the optional accents fôrma and dêmos work as -ámos, also before a hyphen (sentámo-nos); a new slip `hyphen` (the
  answer with hyphens and spaces ignored: cor de rosa for cor-de-rosa); spellings with the hyphens the 1990 agreement
  dropped are older spellings (`languages/diacritics.json` `currentSpellings`: fim-de-semana, hei-de, auto-estrada,
  contra-regra, pára-quedas).

## The IPA face (contract 242)

- **Font packs** (`fonts/README.md`, "The IPA face"; fixtures `faces-valid.json`, `faces-invalid.json`): a new face `ipa`
  that takes only the script `Latn` (`bad-script` with any other); `GET /api/fonts` lists it after `hand`. A server
  installs its bundled IPA pack (`noto-sans-ipa`) on its own, like the reading faces.
- **IPA readings** (readings of type `ipa`, any language) are set in the installed `ipa`/`Latn` face, whatever the
  Latin reading font; the web tags them `<language>-fonipa` (`pt-PT-fonipa`, `de-fonipa`), and so does an example's
  IPA reading line in a grammar lesson (a transcription between slashes or brackets).

## Learning Cyrillic: the Italic mode (contract 241)

- **`script` events** (`events/payloads.json`, #711): the mode `forms` (a Cyrillic letter in italics, answered with
  its upright form), item `cyrillic:italic:<letter>`; Read also answers hard/soft syllables, item
  `cyrillic:syllable:<syllable>`. A client that does not know a mode ignores the event, as before.

## Rude meanings: German labels, slurs, slang in place, search ranks them last (contract 240)

- **Sense display rule** (`senses/display.json` version 2, `senses/README.md` "Marks", #789): a new mark `slur`,
  the strongest (`slur`, `vulg`, `derog`). Labels are read from the notes at a gloss's start or end only, by word, in
  English and German (new member `labelWords`: slur, vulg and derog words, words that are no labels, qualifiers,
  negations, diminutives, euphemisms): "(vulgär)", "(obscene)", "(ethnic slur)", "(abwertend)" now fold; "(sometimes
  derog.)", "(non-derogatory)", "(pejorative, diminutive)" and a note in the middle of a gloss do not. A label decides
  over the explicit words ("obscene" left them); a euphemism keeps them off. New member `glossMarks`: the label audit,
  one gloss and the mark it gives per line.
- **Slang is a normal meaning** (owner, 2026-12-21): a gloss noted "(slang)" stays in its unit, in place, unfolded;
  a JMdict `sl`, `net-sl` or `m-sl` sense stays in place too, its unit marked `sl` (a chip), never folded, and it may
  be a list's one gloss. Before, both were sensitive, folded and last. `sl` is no longer a sensitive mark. German
  "derb" and "salopp" are register labels like it.
- **The fold names what it hides**: a card's "Show n more meanings" and the popup's "Show more senses" add the
  strongest mark of the folded units ("· vulgar").
- **Search from a meaning** (`dictionary/search.json` version 2, new member `searchMeaning`; `offline/search.json`
  version 2): `GET /api/search` and the device's search rank the gloss hits found only by rude meanings after the
  others, with a new hit member `mark` (`slur`, `vulg` or `derog`) and, as `glosses`, the rude glosses that matched. A
  case hit in `offline/search.json` may be `[entryId, source, mark]`.

## Russian stress as the reading: in the Reader, the popup, the word page and cards (contract 239)

- **Stress of running text** (new `segment/stress.json`, `segment/README.md` "Stress", #719): `POST /api/segment` and
  `GET /api/segment/at` with readings give a Russian match the reading `{type: "stress", value}`, the match's own
  surface with its stress marks, when every entry of the match that gives a stressed spelling agrees (an inflected
  form's from the form index's fifth column, the word itself from its stress reading); none when they differ (ру́ки /
  руки́, за́мок / замо́к), when none does, or when the one spelling has no mark. Before, a Russian match read its
  lemma's stress.
- **Stressed forms in a lookup** (`lemma/forms.json` lookups gain `stressed`): `GET /api/lookup` gives an inflected
  match `stressed: [{text, reason}]`, its stressed spellings in the case of the matched text, each with the reason of
  its forms; absent when the index gives none.
- **Writing marks into a text** (`languages/stress.json` gains `apply`): a stressed spelling's marks written into the
  text as written (case kept, ё and е apart).
- **Reader readings default** (`reader/display-settings.json`, cases with `language`): a workspace whose language
  writes its reading in the word (Russian) defaults to `always`; any other still `never`.
- **Hints** (`cards/hints.json` entries): a reading written in the word (stress) is never a reading or romanisation
  hint.
- **Sentence dictation** (`dictation/check.json`, Russian cases): the stress marks a learner types are ignored, and е
  is heard for ё.

## Portuguese Top decks: words of a variety not taught stay out (contract 238)

- **Starter decks** (`frequency/starter-variety.json`, new; `frequency/README.md`, "Variety"; #737): the Top 500/1000/2000
  decks skip a word whose entry attr `variety` is `BR` (Brazilian only) or `pre1990` (a spelling from before the 1990
  agreement), as an unresolved row; frequency ranks and the new-card order are unchanged.

## Portuguese words: tables, grammar and variety attrs (contract 237)

- **Inflection tables for Portuguese** (`inflection/tables.json` version 3, #736): the tenses `preterite`,
  `imperfect`, `pluperfect`, `conditional`, `present-subjunctive`, `imperfect-subjunctive`, `future-subjunctive` and
  `personal-infinitive` beside `present` and `future`; the imperative's persons `3s` and `1p` and `3p`; the members
  `negative-imperative` (persons, forms as the source writes them: `não fales`) and `gerund` (a list); a Portuguese tense
  may have fewer than six persons (chover: `3s`, `3p`). The web reader
  gives every conjugation the members `negativeImperative` and `gerund` (empty for German and Russian).
- **Grammar for Portuguese** (`inflection/grammar.json` version 2): the members `uniform` (an adjective with one form
  for both genders), `plural`, `feminine`, `femininePlural` and `parts` (a contraction's: do is de + o); gender
  `common` is also a Portuguese noun of both genders (o/a estudante). The reader gives every grammar the new members
  (false or empty for Russian).
- **Entry attrs `variety` and `spelling`** (`inflection/README.md`): `PT`, `BR` or `pre1990`, and the pt-PT headword of
  another spelling (`econômico` → `económico`); the typed-answer check (contract 233) reads `variety`.
- **New packs** `pt-words` (language-only), `enwiktionary-pt-en`, `dewiktionary-pt-de` (`glosses-json`, one pair each),
  keyed `<word>|<part of speech>` (`|2` for a second homograph); `docs/sources.md`, "Portuguese (European)".

## Cyrillic faces (contract 235)

- **Font packs** (`fonts/README.md`, fixtures `faces-valid.json`, `faces-invalid.json`): the script `Cyrl` for the faces
  `sans` and `serif`, and a new face `hand` (Cyrillic handwriting) that takes only `Cyrl`; `kai` and the Latin reading
  faces refuse it (`bad-script`). `GET /api/fonts` lists `hand` after `dyslexic` and `Cyrl` after `Latn`. A server
  installs its bundled Cyrillic packs on its own, like the Latin reading faces.
- **Russian study text** (`fonts/README.md`, "Cyrillic faces"): set in the Cyrillic sans, whatever the hanzi and Latin
  font choices; the reader's `serif` and `kai` take the Cyrillic serif (`reader/display-settings.json`
  `fontStacks.langs` adds `ru`).

## Russian word forms: form index packs and lemmas of inflected words (contract 234)

- **Form index packs** (`lemma/README.md`, "Form index packs", #716): a new pack type `lemma-forms` (format `forms-tsv`:
  `forms.tsv` or `forms.tsv.gz`, one line per form with its lemma, part of speech, grammemes and an optional stressed
  form), its limits, and how a lookup reads it. New fixture `lemma/forms.json` (limits, keys, form labels, files a
  reader accepts or refuses, and lookups through an index). `packages/pack-types.json` gains the type (no data package).
- **Russian lookups and segmentation**: `GET /api/lookup`, `GET /api/segment/at` and `POST /api/segment` serve a
  language with a live form index pack (before: only one with a code pack or a rule table). An inflected word's result
  is its lemma's entry, with one reason naming the matched forms ("instrumental plural", "past feminine singular");
  an ambiguous form gives one result per lemma.

## Portuguese: the profile, folding in search and typed answers (contract 233)

- **The `pt` profile** (`languages/profiles.json`, #735): Latin script, no readings, spaces, the plain card kinds,
  `folding: ["diacritics", "ao1990"]`; `pt-PT` and `pt-BR` resolve to it (a `pt-br` code got the fallback before).
- **New profile member** `compounds` in every profile: whether an unmatched word of an alphabet is read as a compound
  of dictionary words (`lookup.Parts`); true everywhere but Portuguese, so every other language behaves as before.
- **Portuguese folding** (new `languages/diacritics.json`): `strip`, `formFold` (a form's search key), `currentSpellings`
  (the current spellings of a spelling from before the 1990 agreement).
- **Portuguese search** (`offline/search.json`, new `pt` cases): `GET /api/search` and the device's search find a form
  by its key (`cafe` finds café, `acao` ação, `caf` begins café) and, only when the query finds no word, a spelling from
  before 1990 as today's (`acção` finds ação; `pacto` stays pacto). The server stores each form's key (`forms.fold`,
  migration 141); the device indexes it with the form's text.
- **Typed answers** (`cards/typed-answers.json`, new `pt` cases, members `others` and `slip`): a slip of the marks or an
  older spelling is right with a correction unless it makes another word of the dictionary (`avo` is wrong for avó).
- **Study text** `lang` of Portuguese is `pt-PT`; the device voice prefers a voice of Portugal.
- **Project Gutenberg** lists Portuguese works for a Portuguese workspace (`GET /api/library/sources` languages).

## Russian words and one-pair meaning packs (contract 230)

- **Inflection tables for Russian** (`inflection/tables.json`, #710): declension columns `masculine`, `feminine`,
  `neuter` beside `singular` and `plural`; the cases `instrumental` and `prepositional` and an adjective's `short` row;
  the tense `future`; the past's rows `masculine`, `feminine`, `neuter`, `plural`. New fixture `inflection/grammar.json`:
  the entry attr `grammar` (part of speech, gender, animacy, indeclinable, singular or plural only, aspect, partners).
- **Senses without meanings** (`senses/README.md`): a language-only dictionary (`ru-words`) gives its words a sense
  with no glosses; a client shows no row for it, and "No meaning in <language> yet" when no sense of the entry has
  glosses.
- **Pack formats** (`docs/wiki/Data-pack-format.md`): a `json` dictionary line may give `key` and `pos`; a
  `glosses-json` line may give `key` and `senses` (several ordinary senses), and such a pack may state a
  `glossLanguage`.
## Russian: stress as a reading, folding in search and typed answers (contract 229)

- **The `ru` profile** (`languages/profiles.json`, #709): `readings: ["stress"]`, the stressed form written in the word
  with U+0301 (not over it: `hasReadings` and the Reader's Display tab stay with the readings drawn over the text).
- **New profile members** in every profile: `folding` (`umlauts`, `stress`, `yo`), `genderAid` (`article` or empty),
  `wordCounts` and `translation`. The German checks of the web app (typed answers, search spellings, gender colours,
  the articles drill, the article on a reverse card, word counts, the Reader's upload language, translation
  exercises) read them; German behaves as before.
- **Stress marks** (new `languages/stress.json`): `mark` (a source's apostrophe as U+0301; no mark on ё or a word of
  one vowel; two marks kept), `strip`, `fold` (no marks, ё as е).
- **Russian search** (`offline/search.json`, new `ru` cases): `GET /api/search` and the device's search ignore stress
  marks and take е and ё as each other (`еще` finds ещё, `молоко́` finds молоко); a reading's plain form and the plain
  query are folded the same way.
- **Typed answers** (new `cards/typed-answers.json`): in Russian a typed answer needs no stress marks, е is right for
  ё and ё for е, and no Latin transliteration is an answer; the card shows the answer as written.
- **Project Gutenberg** lists Russian works for a Russian workspace (`GET /api/library/sources` languages).

## German inflection tables and case colours (contract 228)

- **Inflection tables** (new `inflection/`, fixture `tables.json`): a dictionary entry's attrs `declension`,
  `conjugation` and `comparison`, each a JSON object; a `json` pack's `dictionary.json` entry may carry `attrs`
  (string values, at most 16 KiB).
- **The visual aid `caseColors`** (`aids/visual-aids.json`, #429): on by default, off in "no aids"; each row of a
  declension table in its case's colour.

## der, die or das and gender colours (contract 227)

- **The drill `articles`** (`drills/drills.json` registry, `events/activity.json` rule, `notebook/notebook.json`
  group `grammar`): German der/die/das, one item per noun (`<entryId>`), mode `choose`, grade 3 or 1 with the extra
  member `given`.
- **The visual aid `genderColors`** (`aids/visual-aids.json`, #429): on by default, off in "no aids"; a German noun
  with one article in its `article` reading is drawn in its gender's colour.

## German search, typed answers and Practice (contract 226)

- **A `de` profile** (`languages/profiles.json`): German (any region) is a Latin-script language with spaces between
  words and the plain card kinds; with a profile of its own it gets sentence dictation (`drills/`), and translation
  exercises (`translation/`) are offered for it as for Chinese and Japanese.
- **Written spellings in search** (`offline/search.json` `spellings`, new German cases): in a language with a profile
  of its own that is not Han (de, es, ko, ru), `GET /api/search` and the device's search also find the query's other written spellings (lower case,
  capitalised; in German ae oe ue ss for ä ö ü ß and ß for ss) after the form as typed, and the written forms the
  query begins (from 2 code points, by rank then the shortest form) after the exact readings.
- **German typed answers** (`cards/README.md`, "Typed answers in German"; new cases in `cards/dictation.json` and
  `dictation/check.json`): ae oe ue ss match ä ö ü ß on reverse, cloze and dictation cards and in sentence
  dictation, and a reverse card of a noun takes it with its right article.

## German in the reader and the add-on (contract 225)

- **Alphabetic words are looked up whole** (`lemma/README.md`, "Alphabetic languages"): in any language but `zh` and
  `ja`, `/api/lookup`, `/api/segment/at` and `/api/segment` read a Latin, Greek or Cyrillic word whole (as written,
  lower case or capitalised, deinflected) or as a compound's parts, never by a prefix. `/api/lookup` and
  `/api/segment/at` answer for the word around `offset`, so a client sends the whole word (`LOOKUP_WORD` = 48 code
  points) with the offset in it.
- **Word characters** (`reader/coverage.json`): in any language but `zh` and `ja` every letter is a word character,
  for tokens, unmatched runs and highlighting; a new German case.
- **Imports** (`library/import.json` `language`): a text with letters and no Han or kana is the workspace's when the
  workspace's language is neither Chinese nor Japanese (cases with `workspace`). `POST /api/library/upload` takes an
  epub in any language that is the workspace's. Project Gutenberg lists German works (`gutenberg` languages
  `zh, ja, de`).

## The server's languages at the first start (contract 224)

- **`GET` and `POST /api/admin/setup/languages`** (admin; `auth/permissions.json`): the state of the first-start seed
  (`waiting` for the first administrator's languages, also after a failed seed; `running` with `progress` in packs while an install from Setup runs; `done`; `off`, also when `QINQIN_SEED_LANGUAGES` decides), the study
  languages and the meaning languages besides English the bundled packs offer with their size, and the pick
  `{languages, meanings}` (202; `409 seed_running`, `409 nothing_to_seed` when the server does not wait). Audited
  `packs_seeded`. A fresh server without `QINQIN_SEED_LANGUAGES` installs nothing until then.
- **Health check `seed.missing`** has the code `waiting` (warning; `health/report.json`).

## Croatian (contract 223)

- **`hr` is an explanation language** (`journal/entries.json` `explanationLanguages`, server
  `journal.ExplanationLanguages`): the journal, translation practice and the comprehension check accept
  `explanationLanguage: "hr"`, and with nothing stored a Croatian interface defaults to it. The interface catalogues
  now include `hr` (`interfaceLanguages`, `i18n/README.md`).

## The dictionary needs a session (contract 222)

- **Thirteen dictionary reads are no longer public** (`auth/permissions.json`, `access: user`): `GET /api/entries/{id}`,
  `/api/entries/{id}/chars`, `/api/search`, `/api/segment/at`, `/api/lookup`, `/api/languages`, `/api/characters`,
  `/api/components`, `/api/grammar/{pack}/{lesson}`, `/api/schemes/{id}/entries`, `/api/schemes/{id}/characters`,
  `/api/starter-sets` and `/api/stroke-shapes` answer 401 signed out and the restriction's 403 to a restricted session.
  Access tokens keep the scopes they had. The pack and credit lists, `/api/grammar`, `/api/schemes`, `/api/themes`,
  `/hanzi/{file}` and `/fonts/{file}` stay public for the sign-in, legal and Sources pages.
- **`GET /api/entries/{id}?view=shared`**: the entry without the caller's own patch (it was the signed-out answer), the
  baseline the entry editor builds its patch against.
- **`addon/cors.json`**: the three cases that showed a token route answering 200 without credentials use
  `GET /api/dictionaries` (still public) instead of `GET /api/languages`.

## Community achievements (contract 221)

- **Five new milestone families** `friends-made`, `claps-received`, `deck-importers`, `challenges-joined`,
  `challenges-completed` (`milestones/catalogue.json`, `source: social`, `requires: social`), in a new full-list area
  `community` (`milestones/README.md` "Community"). Ids are appended; nothing is renamed.
- **New route** `GET /api/milestones/community` (`{days}`: learner days per family, never instants), gated by `social` (`group-permissions/keys.json`).
- **New fixture `milestones/community.json`**: the families' caps, the answer and the reached cases.

## Leech rescue (contract 220)

- **`study/bury.json`, "Buried cards"**: `extra.buried` may carry `until`, the last learner day of the bury
  (inclusive, later than `day`): a leech rescue's rest buries a card from `day` through `until`. An `until` that is no
  day or not later than `day` is ignored; merged duplicates keep the bury that ends latest; the forecast puts a rested
  card's due on the day after `until` at the earliest and leaves it out of `overdue` (`stats/forecast.json`, new
  case). A writer keeps the stored bury's other members; an older client drops `until` when it rewrites the card.
- **`study/README.md`, "Leech rescue"**: what a leech can get instead of more reviews (a memory hook, its characters
  as cards, a rest, a fresh start) and what each writes. Web `lib/features/flashcards/rescue/`.
- **New route `POST /api/entries/{id}/mnemonic {explanationLanguage?}`**: the caller's AI provider writes a memory
  hook for the entry (its word, reading and meanings, read by the server), `{provider, model, text}` (AI task
  `mnemonic`); nothing stored but the usage row.
## Weekly group board (contract 219)

- **New routes** `GET /api/groups/{id}/board?week=current|last` (`{on, week, others, people}`) and
  `PUT /api/groups/{id}/board/me` `{on}` (`group-board/README.md`): members of a group who opt in see each other's
  week (days active, reviews, study minutes) ranked per measure; only someone on the board sees the people on it.
  Both are gated by `social` (`group-permissions/keys.json`).
- **New fixture `group-board/api.json`**: the answers, the week ranges and the ranking cases.

## The activity heatmap has no type filter (contract 218)

- **Changed: the `activity-view` row** (`settings/README.md`, `settings/core-rows.json`) is `{version: 1, scope}`.
  The `hidden` list of activity types is gone: a client counts every type on the heatmap, ignores a `hidden`
  member an older client wrote, and no longer writes one. Web `lib/activity/viewPrefs.ts`.
- The catalogue keys `stats.activity.types`, `stats.activity.chip`, `stats.activity.allHidden` and
  `stats.activity.dayHidden` are retired (`i18n/retired-keys.json`).

## Search ranks the tones a pinyin query gives (contract 217)

- **Changed: `GET /api/search`** for Chinese. A pinyin query that gives tones (digits `hao4`, `wo3men5`, `wo3men0`
  with 0 as the neutral tone like 5, or marks `hào`) ranks the readings that have them first within the exact and
  within the prefix readings: exact with the tones, the other exact readings, prefixes with the tones, the other
  prefixes, then bopomofo and glosses as before (every exact reading stays before the prefixes, so a toned syllable's
  other tones stay in the first hits). A syllable the query gives no tone takes any (`wo3men`); a toned syllable is
  whole in a prefix match (`ma3` finds mǎ shàng, not mǎi). A query without tones ranks as before.
- **Changed: `offline/search.json`.** New zh cases (`hao4`, `hào`, `zhong1guo`, `zhong4`, `nv3er`, `wo3men5`,
  `wo3men0`, `na3`, `na`, `nǎr`, `nu:3`) over four new fixture entries (我们, 拿, 哪 and 哪儿 with CC-CEDICT's
  `na3 r5`), appended after the ja entries so their ids stay; `device-size.json` and `longest-match.json` follow the
  larger lexicon. The device's search (`offline/search.ts`) ranks the same with the web port in
  `search/pinyinQuery.ts` (`readQueryTones`, `readingTones`, `matchTones` for the server's `pinyin.ReadQueryTones`,
  `ReadingTones`, `MatchTones`). The query is never split into syllables: its letters are laid over the reading's
  syllables, so `sāngè` matches sān gè on both sides. A reading is read piece by piece (between spaces and
  apostrophes), each piece one syllable, optionally with an erhua r; a reading with syllables written together
  (`kěnéng`) is not tone-ranked on either side and stays in the plain tiers.

## The full achievement list (contract 216)

- **`milestones/README.md`, "The full list"**: Progress → Milestones lists every milestone of the enabled families,
  reached or not, with progress toward the next tier, grouped by area; a row opens a sheet with every tier. Derived,
  nothing stored. New `milestones/board.json`.
- **15 new milestone families** appended to the catalogue (`milestones/catalogue.json`), all from the event log:
  `grammar-lessons`, `drill-answers`, `card-kinds`, `listening-reviews`, `speaking-reviews`, `dictation-reviews`,
  `writing-reviews`, `texts-read`, `reading-days`, `perfect-weeks`, `weekend-warrior`, `day-reviews`, `early-bird`,
  `night-owl`, `comeback`. New `milestones/achievements.json`; `reached.json` keeps the families before them. The
  `grammar` and `practice` switches now gate milestone families. An existing learner gets one catch-up card on
  Home for the new families' backfill (the summary card rule).

## A word's sentences rotate on one word salad card; grammar key words (contract 215)

- **Changed: sentence order.** `GET /api/entries/{id}` lists the caller's own sentences first, newest first, then pack
  sentences (before: pack sentences first). The cards that take a sentence from the front of the list (word salad, cloze) and
  the study eligibility read the same order.
- **New fixture `cards/word-salad.json`.** A word salad card shows `candidates[n mod len]` of the word's first 8
  non-blank sentences (n its recorded reviews); a re-show keeps its sentence; only the word's first sentence card
  rotates, a later one keeps its own sentence (`cards/README.md`, "Word salad"). Before, a card kept the sentence it
  was made with.
- **Changed: `reader/saved-sentences.json` `plan`.** Saving a sentence for Build the sentence makes no card
  (`card: null`, an existing sentence is `already`); the sentence joins the word's rotation. Reading cards
  (`read`) are unchanged.
- **New lesson member `words`** (grammar packs, optional): a lesson's key words. **Changed:** the entry answer carries
  `grammar` (`dictionary/entry.json`, `edit.json`), the lesson answer `wordEntries`, and
  `POST /api/study/eligibility` answers no `sentence` or `cloze` for a key word of a grammar point the caller has
  learned (`grammar/README.md`, "Key words").

## Problem reports (contract 214)

- **New fixture `problem-reports/reports.json`** and README: a person's report (kind, summary, details and, with
  their consent, scrubbed diagnostics), its statuses, the administrators' inbox and the reader keys.
- **New routes** `POST /api/problem-reports`, `GET /api/problem-reports` (a full session);
  `GET /api/admin/problem-reports`, `GET /api/admin/problem-reports/export` (Markdown),
  `PATCH|DELETE /api/admin/problem-reports/{id}`, `GET|POST /api/admin/problem-reports/keys`,
  `DELETE /api/admin/problem-reports/keys/{id}` (admin); `GET /api/problem-reports/reader`,
  `PATCH /api/problem-reports/reader/{id}` (a reader key, `Authorization: Bearer qq_prk_…`).
- **New error codes** `problem_report_limit` (409) and `reader_key_invalid` (401).
- **Dashboard**: `queues.newProblemReports`, the count of reports with status `new`.
- **Audit**: new actions `problem_report_updated`, `problem_report_deleted`, `problem_report_key_created`,
  `problem_report_key_revoked`; new detail keys `problemReportId`, `keyId`.

## Hidden Practice drills and the AI switch (contract 213)

- **New workspace-settings key `practiceDrills`** (`settings/README.md`; `drills/README.md`, "The Practice area";
  fixture `drills/switches.json`): drill id → boolean; `false` hides the drill in that workspace's Practice list and
  weakest round, anything else or a drill not named shows. Written by merge patch (`false` hides, `null` shows).
  Setup's new study-goals step writes it (with the account's feature switches and the General deck's card types), and
  Settings → Features → Practice drills switches one drill at a time. Web `lib/features/practice/drillSwitches.ts`.
- **New feature switch `ai`** (`features/README.md`, fixture `features/switches.json` `switchOnly`): `GET
  /api/features` lists it after `stats` and `PUT /api/features/ai` stores it (a workspace may override it under
  `features` like any other). It is no page: off, the client hides every AI-powered control and the translation
  drill. Setup step 4 shows it under the goals; Settings → Features and group defaults list it last.

## Automatic subtitles for audio and video files (contract 217)

- **New route `POST /api/hearing/subtitles`** (multipart `file`, a 16 kHz mono WAV of 0.3 to 30 s, at most 961,024
  bytes; `workspace`): one piece of an audio or video file on the learner's device, written down by the provider
  `GET /api/hearing` names, `{text, provider, providerName, model, source}` (`no-store`, nothing kept). Gated by
  `uploadTexts` (`group-permissions/keys.json`), since the lines become a video text through the import. AI calls of
  kind `subtitles`, on their own lane: 450 an hour, one in flight.
- **`hearing/hearing.json` `subtitles`**: the piece limits and the hourly number; `hearing/README.md` "Automatic
  subtitles" has the rules (how the web app cuts the sound and times the lines). New intake rule `subtitlePiece`
  (`uploads/intake.json`).
- **Changed: `auth/errors.json`.** `no_hearing`, `no_hearing_server`, `unsupported_audio`, `recording_too_long` and
  `recording_too_short` name the new route too (`recording_too_long` at 30 s or 961,024 bytes there).

## Hear-the-tone drills (contract 211)

- **New drills `hear-tones` and `hear-pitch`** (`drills/drills.json` `registry`, `events/activity.json` `rules`, Go
  `drills.IDs`, web `DRILL_IDS`): a word is played with no text and the learner marks what they heard. `hear-tones`
  (Chinese) has the tone-pair drill's items, the pair of citation tones (`3-4`, `tones/pairs.json`), and its mode
  `hear`; `hear-pitch` (Japanese) has the pitch kind as its item (`heiban`, `atamadaka`, `nakadaka`, `odaka`,
  `pitch/patterns.json`), and its mode `hear`. Every answer counts as activity of the feature `practice`, as every
  drill's. In the mistake notebook (`notebook/notebook.json` `drillGroups`) `hear-tones` is in `tones`, `hear-pitch` in
  `words`.
- **Changed: `POST /api/entries/bases`** takes `"pitch"` in `with`: every row then carries `pitch`, the pitch of the
  kana readings the row shows (the dictionary corrections and the caller's own edit applied) in the shape of `GET /api/entries/{id}/pitch`'s `pitch` (`[]` for none;
  `dictionary/entry-bases.json` `withPitch`).
## The version only for signed-in users (contract 210)

- **`GET /api/version` without a full session drops `version`**: a signed-out answer is `{app, contract, bridge}`; a
  full session still gets `version`, `commit` and `buildDate` (`version/version.json`). A client that checks a server
  address reads `app` and `bridge` only (the Android first-run screen now says "Found a qinqin server" without a
  version).

## A story from the due words (contract 209)

- **New route `POST /api/reader/story {workspaceId, level, words, topic?, explanationLanguage?}`**: the caller's AI
  provider (AI task `story`) writes a short graded story around the words in the workspace's language; it is kept
  as a book of source `story` and answered as `201 {book, used, missed, provider, model}`. Gated by `uploadTexts`
  (`group-permissions/keys.json`).
- **New fixture `story/story.json`**: the limits, the words a client picks (reviewed cards, soonest due first, one
  entry a written form, at most 12) and which words a story uses.

## Talk out loud with the AI partner (contract 208)

- **New route `POST /api/hearing/transcribe`** (`hearing/README.md`): multipart `file` (a 16 kHz mono WAV of 0.3 to
  60 s) and `workspace`; answers `{text, provider, providerName, model, source}`. The same provider, lane and refusals
  as `POST /api/hearing`, with nothing compared.
- **Changed: `hearing/hearing.json` limits** gain `maxSpokenMillis` (60000), `maxSpokenBytes` (1921024) and
  `maxSpokenRunes` (1000).
- **Changed: `uploads/intake.json`** gains the rule `transcribe`.
- **Changed: `auth/errors.json`.** `no_hearing`, `no_hearing_server`, `unsupported_audio`, `recording_too_long` and
  `recording_too_short` name the new route too (`recording_too_long` at 60 s or 1,921,024 bytes there).

## Sentence dictation (contract 197)

- **New route `GET /api/dictation/sentences?workspace=`**: the caller's saved sentences of the workspace's language,
  one per text, newest first (`dictation/README.md`).
- **New drill `sentence-dictation`** in the registry (`drills/drills.json`, `events/activity.json`): item the
  sentence's id, mode `type`; the check in `dictation/check.json`.
- **New card member `extra.sooner = {at}`** (`study/sooner.json`): a card brought forward by a missed word is due at
  `at` until its next review. Every client that plans sessions or counts due cards reads it.

## Writing cards answered by typing (contract 195)

- **New fixture `cards/writing-typed.json`** (`cards/README.md` "Typed writing"): a writing card may be answered by
  typing the word with a keyboard or an input method instead of drawing it; how the typed text is checked and marked,
  the suggested grade and `meta`.
- **New workspace-settings key `writing`** `{answer: "draw" | "type"}` (`settings/README.md`,
  `settings/workspace-settings.json`): how writing cards are answered; anything but `"type"` is draw. No server change.

## News and feeds in the reader (contract 194)

- **New routes** `GET /api/library/feeds/suggested?language=` (the suggested feeds, easiest first),
  `POST /api/library/feeds/read` `{url, refresh}` (an RSS or Atom feed, or the one a page announces, read through the
  network guard and kept in memory per user for 30 minutes) and `POST /api/library/feeds/import`
  `{workspaceId, url, key}` (one item as a book of source `feed`, source id the item's key). Both POST routes are
  gated by `uploadTexts` (`group-permissions/keys.json`).
- **New fixture `library/feeds.json`**: the parse rule (RSS 0.9x, 1.0, 2.0 and Atom; links, dates, summaries, item
  keys, the full-text threshold), the limits, the levels and the workspace-settings key `readerFeeds`
  (`settings/workspace-settings.json`).
- **New error code `feed_unreadable`** (422); `url_blocked` and `fetch_failed` also answer the feed routes.

## The weekly coach (contract 193)

- **`weekly/README.md`, "The coach"**: the current week ends with next week's points, derived and never stored: the
  study plan's new words a day (or study days to aim for), the leeches, the mistake notebook and the week's journal
  mistakes by category. Web `lib/weekly/coach.ts`.
- **New route `POST /api/weekly/coach {language, facts, explanationLanguage?}`**: the caller's AI provider writes the
  points up as a short note, `{provider, model, text}` (AI task `coach`); nothing stored but the usage row.

## Progress: recall by card type and known words over time (contract 192)

- **`stats/README.md`, "The overview"**: two new parts, both derived and never stored. Recall by card type is the
  overall 30-day recall split by the card's kind (same scope, window, eligible reviews and floor of 10). Known words
  over time is the known predicate's count at the end of each of the last 12 weeks (schedules replayed from the
  reviews before each point, a mark from its row's `createdAt`), its last point now. Web `recallByKind`
  (`decks/deckStats.ts`) and `lib/stats/knownOverTime.ts`. Nothing stored changes.

## Dictionaries in the learner's own language (contract 191)

- **New manifest field `glossLanguage`** (dictionary packs only, optional, a language code like `language`; `en`
  when absent): the language a dictionary's meanings are written in. A `jmdict` pack keeps the glosses of that
  language (`de`, `en`, `es`, `fr`, `hu`, `nl`, `ru`, `sl`, `sv`; another is refused) and skips the entries without
  one; it adds its senses to the entries the English JMdict makes and leaves their forms, readings and ranking alone
  (alone, without another dictionary's senses on an entry, it owns the entry like the English pack).
- **Changed: `GET /api/dictionaries`** and the install answer carry `glossLanguage` on every dictionary.
- **Changed: `offline/catalogue.json`.** Every dictionary row carries `glossLanguage` (in `dictionaryKeys`).
- **Changed: `packages/schemas.json`.** The lexicon package's `dictionaries` table has a `gloss_language` column
  (format 2, below).
- A client shows the dictionaries whose gloss language is the interface language first when the person has not
  ordered them, and names each dictionary's meaning language.
- **Changed: the one gloss a server answer picks** (the `gloss` of `GET /api/frequency-packs/{id}/top`,
  `GET /api/starter-sets/{id}` and the measure-word drill's nouns, a character's `gloss` on `GET /api/entries/{id}`,
  a character's `m` on `GET /api/characters`) comes from the dictionaries glossed in the caller's interface language
  first (the account's setting, else `Accept-Language`, negotiated as a mail's language), then English, then the
  rest (the one-gloss rule, a short sense first, runs within the first of those tiers that has an unmarked gloss,
  so an English short sense does not beat a Spanish reader's Spanish sense and a tier of only vulgar or slang
  glosses does not beat a clean English one; a marked gloss only when no tier has a clean one); before, from the
  lowest dictionary id. For the answers kept for every caller (characters, frequency top) a language no live server
  dictionary is glossed in counts as English (a personal or group dictionary does not count; a local server
  dictionary counts for the frequency top, which only signed-in callers get, not for characters), so such a
  reader gets the English answer and ETag. `GET /api/characters`' ETag names that normalised language. The
  frequency top of a server pack is built from the server dictionaries alone (local ones included), never from the
  caller's personal or group dictionaries; that of a personal or group pack from its own scope's dictionaries (the
  owner's, the group's) and the server's, with the caller's interface language as is; a starter set, built per
  request, takes the caller's interface language as is.
- **Changed: `glosses` of `GET /api/search`** (and of the compounds and homophones answers): one per dictionary in
  that order, no longer at most three.
- **Changed: `glosses` of `POST /api/entries/bases`** (`"with": ["glosses"]`, the card browser) follow the same
  order (the caller's gloss language, then English, then the rest) and the answer varies on it; before, the senses in
  dictionary id order. **Changed: a card export's meaning** (`export/README.md`) takes its glosses from the
  dictionaries of the first of those tiers that has one (the language read when `POST /api/export/cards` issues the
  ticket); before, from every dictionary in dictionary id order.
- **New request header `X-Qinqin-Interface-Language`** (`i18n/README.md`): the web app sends its resolved interface
  language (a workspace's own included) on its own-origin API requests, never cross-origin (the Android app, the
  add-on). The server's gloss preference above takes it first (negotiated against the interface languages; an
  unknown value is ignored), then the account's setting, then `Accept-Language`. Those answers (search, the
  compounds, homophones and measure-word words answers included) vary on it (`Vary:
  X-Qinqin-Interface-Language, Accept-Language`); the service worker keeps a saved `GET /api/entries/{id}` under
  its language, one copy per entry: while the language's own is missing, a copy saved before under the plain key or
  under another language answers, and saving the language's own deletes them (`pwa/README.md`).
- A client without the installed dictionaries' list (still loading, or the browser add-on, which does not read
  `GET /api/dictionaries`) ranks the senses of an entry or a lookup by each sense's own `glossLanguage` when the
  person has not ordered their dictionaries. An offline dictionary kept before this version gets the catalogue row's
  `glossLanguage` at the next check, without a download.
- **Changed: every sense names its gloss language.** `glossLanguage` on each row of `senses` and `senseGroups` of
  `GET`/`PUT /api/entries/{id}`, on each sense of `GET /api/lookup`, and on each of the `glosses` of
  `GET /api/search` and the homophones and compounds answers (`dictionary/*.json`); a client sets a gloss's `lang`
  from it.
- **Changed: which formats take `glossLanguage`.** Only `jmdict`, `cedict` and `json` take one other than `en`;
  `kanjidic2` and `unihan` refuse it. A Yomitan dictionary's gloss language is its `index.json` `targetLanguage`
  (normalised; `en` when absent or not a language code). A non-English `jmdict` pack whose file has no gloss in
  that language at all (`JMdict_e`) is refused (`ErrInvalidPack`: use the full multilingual `JMdict.gz`). In such a
  pack a sense without `<pos>` takes the part of speech of the kept sense before it, else the union of the entry's,
  and the first kept sense takes the `uk` tag of the entry's first sense (display form, "usually kana").
- **Changed: `packages/schemas.json`.** The `lexicon` package is format 2 (its `dictionaries` table has
  `gloss_language`); a format 1 lexicon package is rebuilt at the next reconcile.

## #312 — historical character forms (contract 190)

- **New folder `glyph-forms/`** (`README.md`, `forms.json`, `answer.json`): the pack type `glyph-forms` (format
  `glyph-forms-svg`, registry `glyph_form_packs`, no language, uploadable, no data package;
  `packages/pack-types.json`): drawings of a character in oracle bone, bronze, seal and clerical script, each with its
  author, licence (public domain, CC0, CC BY or CC BY-SA 2.0-4.0) and Wikimedia Commons file page.
- **New routes:** `GET /api/entries/{id}/glyph-forms` (signed in, no tokens): `{"forms": [...]}`, oldest script
  first, `[]` when there are none; `GET /api/glyph-form-packs` (public): the installed packs' credits. A client shows
  each drawing's author, licence and file page with it.

## #430 — was a recording understood (contract 189)

- **New folder `hearing/`** (`README.md`, `hearing.json`): `GET`/`POST /api/hearing`, the provider that transcribes a
  take, the 16 kHz WAV it takes and its limits, the hearing lane (120 an hour, kind `hear`) and the comparison with
  the target, unit by unit, with sound-level hints. The target's reading may be up to 800 code points and is used only
  when it fits the text.
- **Changed: `uploads/intake.json`.** A new rule `hearing` (WAV only); WAV is now a sniffed type of its own (`wav`,
  was `binary`).
- **Changed: AI providers.** A provider spec may carry `hearing` (its transcription models); a custom endpoint takes
  `hearingModel` on create and PATCH. New error codes `no_hearing`, `no_hearing_server`, `recording_too_long`, `recording_too_short`,
  `unsupported_audio`. The journal's hourly count leaves out `hear` calls as it leaves out `speak` calls.

## The journal explains in the interface language by default (contract 188)

- **`GET /api/journal/settings`** (`journal/`): with no settings stored for the workspace, `explanationLanguage` is now
  the interface language (the workspace's `interfaceLanguage` setting, else the account's, else `Accept-Language`,
  negotiated against the new fixture list `interfaceLanguages`) when the journal lists it, else `en` (fixture
  `settings.defaultLanguages`). The AI calls that use the journal settings (reviews, ideas, conversations, follow-ups,
  translation practice) follow it. Stored settings are unchanged. A client needs no change: it shows what it reads.

## #343 — sign in with GitHub, Discord and X (contract 187)

- **`auth/oidc.json`: providers have a `kind`.** `oidc` (OpenID Connect, as before) or a built-in OAuth 2.0 adapter:
  `github`, `discord` or `x`. The admin routes answer `kind` on every provider; `POST /api/admin/oidc/providers` takes
  it (default `oidc`) and a PUT cannot change it (422 `invalid_provider`, field `kind`). GitHub needs a client secret
  (field `clientSecret`). An adapter has a fixed issuer (send it or leave `issuer` out), needs no discovery and has
  no groups claim or group rules (422 `invalid_provider`, field `kind`). New case `admin_create_github`. The sign-in
  flow and its answers are unchanged: a client needs no change to sign in with an adapter.

## Comprehension in the explanation language (contract 186)

- **`POST /api/reader/comprehension`** and **`/judge`** (`comprehension/`): an optional `explanationLanguage` (one of
  the journal's `explanationLanguages`, `journal/entries.json`; missing or `""` is `en`, an unlisted one 400) names the
  language of the questions' `translation` and of the verdict's `explanation`. The web sends the workspace's journal
  explanation language, so a German or Japanese learner who chose it there no longer reads English. A server before
  186 rejects the unknown member (400 `bad_request`), so the web leaves it out for English.

## #456 — the Android app's bundled web app (contract 185)

- **New: `app-origin/`.** On a plain-http server the Android app runs the web app built into the APK at
  `http://s<hash>.localhost` (one name per server) and calls the server cross-origin. `QINQIN_APP_ORIGINS` (default `http://*.localhost`, `none`
  turns it off) gets CORS answers on every `/api/`, `/fonts/` and `/hanzi/` route, without credentials
  (`origins.json`, `cors.json`). Such a client signs in with a bearer session token (it sends no `X-Qinqin-Csrf`, so
  the sign-in answers `token`, `auth/session-cookie.json`) and never moves it to the cookie. A browser and the
  server's own web app are unchanged.

## #342 — admin-provided AI with monthly budgets (contract 184)

- **New folder `ai-server/`** (`README.md`, `budget.json`, `api.json`): the server's own AI key, whose key a request
  uses, and monthly budgets per person (server default, groups, an override) and for the server in total.
- **New permission key `aiServerKey`** (`group-permissions/keys.json`, `api.json`), the first one **off** by default.
  The AI call routes are no longer gated as whole routes by `aiOwnKey`: every AI call checks `aiOwnKey` for the
  person's own key and `aiServerKey` for the server's (`keys.json` parts). A person with neither still gets 403
  `permission_denied` with `permission: "aiOwnKey"`. Saving, testing and choosing one's own key stay gated by
  `aiOwnKey` as before.
- **`GET /api/ai/status`** (and the journal and photo-reading capabilities) gain `source` (`own`, `server` or `""`),
  and, whenever the person may use the server's key and it can be used (also beside `source: "own"`, for AI
  voices), `server` and `budget`; while the source is the server `active` describes the server's provider and model,
  and `reason` can be `budget_exhausted`. A client reads a missing `source` as own-key behaviour (a server before 184).
- **New error `budget_exhausted`** (429, `auth/errors.json`) with `scope`, `key` and `resetsAt`, plus `used` and
  `limit` for scope `person` (scope `total` leaves out the administrator's numbers).
- **New routes** `GET|PUT|DELETE /api/admin/ai/server` (PUT and DELETE re-authenticate: `auth/admin-reauth.json`),
  `GET /api/admin/ai/budgets`, `PUT /api/admin/ai/budgets/{server,total}`, `/groups/{id}` and `/users/{id}`.
- **Activity log:** `settings_changed` with `field: "aiServerKey"` (`to` saved or removed, `provider`) and the new
  action `ai_budget_changed` (`scope`, `groupId` or the target, `calls`, `tokens`); the detail vocabulary gains
  `calls`.

## #339 — branding and legal pages (contract 183)

- **New folder `branding/`** (`branding.json`): `GET /api/branding`, `GET /api/branding/logo`,
  `GET /api/legal/{kind}` (public); `GET/PATCH /api/admin/branding`, `POST/DELETE /api/admin/branding/logo`,
  `PUT /api/admin/legal/{kind}` (admin); `POST /api/account/terms`. Clients draw a legal page with the Markdown subset
  of `branding.json` "markdown", never as HTML.
- **New restriction `terms_acceptance`** (403 `terms_acceptance_required`, home `/account/terms`), after
  `password_change` and `mfa_enrollment`; the session may only sign out, read `/api/auth/me`, move to the cookie
  (`POST /api/auth/session/cookie`), accept the terms, export its data
  (`POST /api/account/export`) and delete the account (`GET /api/account/deletion-preview`, `DELETE /api/account`,
  `POST /api/account/passkeys/confirm/{begin,finish}`, `POST /api/account/confirm/code`).
- **`POST /api/auth/register`** takes `acceptTerms` (the current terms version); 422 `terms_not_accepted` when the
  server requires its terms and it is missing or old. New error codes `invalid_branding`, `terms_missing`,
  `terms_changed`, `terms_not_required`.
- **Activity log:** `branding_changed` (`field`, `enabled`) and `legal_page_changed` (`kind`, `count`,
  `termsVersion`); the detail vocabulary gains `termsVersion`.
- **Backup:** `account.json` gains `termsAccepted` (`[{version, acceptedAt}]`, left out when empty).

## #379 — provider sign-ups in the approval queue, group claims (contract 182)

- **`POST /api/auth/oidc/complete`** (`auth/oidc.json`): in the approval registration mode, a sign-up through a
  provider that allows sign-ups waits for an administrator like a password one: 403 `account_pending` (then and at
  every later sign-in while it waits), behind the sign-up throttles and the queue cap. A server admin's invite makes
  the account at once, a group admin's queues it. `provider_account_exists` is told in the approval mode as in the
  open mode. A client shows `account_pending` as it does for a password sign-in.
- **`GET /api/admin/registrations`** (`auth/registrations.json`): each request gains `provider` (`{id, name}` or
  null), `providerGroups` (`[{id, name}]`, pre-selected on approval) and `providerAdmin`. Approving a provider sign-up
  makes an account without a password linked to the provider account (409 `oidc_subject_taken` when another account
  linked it meanwhile, 409 `oidc_provider_disabled` while the provider is turned off); it never gives the admin
  role. A client reads missing members as null, `[]` and false.
- **`/api/admin/oidc/providers`** (`auth/oidc.json`): a provider gains `groupsClaim` and `groupRules`
  (`[{value, group: {id, name} | null, admin}]`); POST and PUT take `groupsClaim` and `groupRules`
  (`[{value, groupId} | {value, admin: true}]`, a PUT replaces them all). Only an exact value a rule names grants
  anything, applied when an account is made through the provider. 422 `invalid_provider` with field `groupsClaim` or
  `groupRules`. A changed claim or rules need re-authentication (`auth/admin-reauth.json` oidcProvider).
- **Activity log:** a sign-up through a provider that maps to groups or the admin role logs `group_member_added`
  (`groupId`, `provider`) and `admin_granted` (`provider`), with the new account as actor and target.

## #583 — audit gaps (contract 181)

- **Activity log:** new actions `pack_installed` (`kind`, `packId`: an uploaded, staged or fetched pack, for the
  administrator who confirmed it), `language_added` (`language`), `ai_endpoint_created` and `ai_endpoint_changed`
  (`provider`: the endpoint's server-made id; a change also `field`, the members it changed, comma-separated),
  `group_book_removed` (the book's owner as the target, `groupId`, `bookId`), `group_dictionary_added` and
  `group_dictionary_removed` (`groupId`, `packId`); switching natural voices is `settings_changed` with
  `field: "speech"` and `enabled`. The detail vocabulary gains `bookId`. A client shows an action it does not know by
  its name, as before.
## #579 — off-site backups paused by a restore (contract 180)

- **`GET /api/admin/offsite-backup`** (`offsite-backup/`): `status.pausedByRestore` is true on a server restored from
  a server backup that had off-site settings: the backup's copy of the database turns the schedule off, and a manual
  run prunes nothing while it is true, so the copy does not prune the old server's target. Saving the settings clears it. A client reads a missing
  member as `false` (a server before 180).

## #578 — the public URL check reads `QINQIN_PUBLIC_URL` (contract 180)

- **`GET /api/admin/health`** (`health/`): `settings.publicUrl` checks `QINQIN_PUBLIC_URL`, else the public URL of the
  email settings. Its `missing` finding, and a `mismatch` with the variable, answer `fix.docs`
  `Admin-environment-variables` instead of `fix.settings` `email`.

## Japanese beginner course — a romaji set-up choice (contract 179)

- **`courses/pack.json`**: a Japanese course may ask the set-up `choice: "reading"` (romaji shown or kana only: the
  workspace's `romanisation.romaji` switch); `script` and `for` stay Chinese only. The refusal for another choice now
  reads `choice "<choice>" is not for a <language> course`.

## Chinese course — Taiwan readings, a word's bopomofo (contract 178)

- **`courses/pack.json`, `courses/fill.json`** (#567): an example or a sentence to build may carry `taiwan`, its Taiwan
  reading where it differs, and a Chinese course may carry `taiwan`, a table of dictionary key → Taiwan reading. The
  fill serves `taiwan` on every example and sentence (`""` when none) and takes `bopomofo` from it when present. A
  unit's word gains `taiwan` (the course's table, else the dictionary's "Taiwan pr." note, `""` when none or the same)
  and `bopomofo` (of the Taiwan reading, else of the reading; `""` outside Chinese). A client shows the Taiwan reading's
  pinyin to a learner of traditional characters and reads a missing member as `""` (a server before 178).

## #235 — comprehension questions (contract 177)

- **`POST /api/reader/comprehension`** and **`POST /api/reader/comprehension/judge`** (new, signed in, no token):
  questions about a passage written by the learner's own AI provider, and the verdict on a short answer
  (`comprehension/`).

## #382 — a group's dashboard (contract 176)

- **`GET /api/groups/{id}/dashboard?days=30|90`** (new, group admins, no token): one group's totals
  (`dashboard/group.json`): members, daily active members and reviews, open reports and waiting corrections, the
  size of the group's dictionaries. Never a member's own number or name: the daily chart covers closed days only, counts a member from
  when they joined, keeps each closed day once worked out, and shows a day only once four members had joined by its end and four studied on it, with none or at least four reviewing (`hidden` otherwise).

## #381 — dictionary scope and correction labels in the lookup popup (contract 175)

- **`GET /api/lookup`** (`dictionary/lookup.json`): a sense may carry `scope` (`group` or `personal`, absent for a
  server dictionary) and `corrected` (`server` or `group`, when an approved correction changed or added it), as the
  entry answer's sense groups already do. The popup labels both.
- **`POST /api/segment`** with `readings: true`: a match's reading follows an approved reading correction the caller
  sees, under the caller's own overlay (`corrections/README.md`).

## #380 — maintenance mode around an update (contract 174)

- **An update attempt** (`updates/apply.json`, `GET` and `POST /api/admin/update/apply`) gains `maintenance`: `""` (the
  update left maintenance alone: it was already on), `on` (the update switched it on and has not settled), `ended`
  (switched off again: the new version runs, or the provider refused) or `held` (the update failed and maintenance
  stays on until an administrator ends it). The fixture lists them as `maintenance`.
- While an update switched it on, `GET /api/maintenance` answers `active: true` with the update's message, and writes
  answer 503 `maintenance` as for any maintenance.

## #424 — confirming changes with an emailed code (contract 173)

- **`POST /api/account/confirm/code`** (new, user session, no token): for an account whose sign-in asks for an emailed
  code (no authenticator, no passkey; the email method on, or two-step sign-in enforced, with an address mail can
  reach) it mails a code and answers 202 `{confirm, resendAfter}`; 409 `no_email_step` for any other account. A
  repeat resends within the send limits.
- **The own-account changes that ask for the second step** (`ownProof` with a code: an access token, adding a passkey
  or an authenticator, removing a passkey, recovery codes, linking a provider, changing the email address, deleting
  the account, applying a personal restore) ask such an account for that code as `code` (a recovery code of an account that still holds one works too): without it 403
  `code_required` (new in `auth/errors.json`), a wrong one 403 `code_invalid`. **`POST /api/account/mfa/email`**
  takes `code` too and asks for the account's second step, whatever it is, to turn emailed codes off or on (or a
  `passkeyConfirmation` instead, as every own-account change). While mail does not work, an account whose second step
  would be email cannot sign in (503 `mail_outage`), and these changes answer 503 `mail_outage` too.
- **`GET /api/auth/me`** gains `emailStep` (`auth/me.json`, `auth/avatar.json`): whether the forms ask for a mailed code.
- **`POST /api/account/email/verify`** spends the per-user code budget: 429 after too many wrong codes.
- **`POST /api/account/restore/{token}`** asks for the account's own second step like the changes above (before, only an
  authenticator code), or takes a `passkeyConfirmation` instead of the password and the code. Safety exports: the
  newest three and the oldest of the last 7 days.
- **Journal shares** (`journal-sharing/`): a chosen person reaches a share only while still the author's friend, and a
  chosen group only while the author is still an active member of it; otherwise 404, like an unknown id.

## Chinese beginner course — notes, set-up choices, sentences to build (contract 172)

- **`courses/pack.json`, `courses/fill.json`**: a unit may hold `notes` (explanation lessons: pages with examples,
  quick checks, an optional set-up `choice` of `script` or `reading`, placed first or `after: "script"`), `build`
  (sentences to put together from tiles) and `for` (`pinyin` or `bopomofo`: shown only to learners who see that
  notation; `for` and `choice` are for a Chinese course only, a note id is at most 59 bytes). The fill serves them as lessons `note-<id>` (kind `note`) and `build` (kind `build`), each example and
  sentence with its `bopomofo` worked out from its pinyin (a neutral-tone syllable with ˙ before it), and every filled unit gains `for` (null when absent). A
  client skips the kinds it does not know, as before.
- **`settings/workspace-settings.json`**: a new key `script`, `"simplified"` (the default) or `"traditional"`: the
  Chinese characters the course shows.
- **`languages/profiles.json`**: Chinese gains the writing system `bopomofo` (the Scripts trainer).

## Feature switches per workspace (contract 171)

- **New workspace-settings key `features`** (`settings/README.md`, `settings/workspace-settings.json`): core feature id
  → boolean. In that workspace it replaces the account's switch of each feature it names with a boolean; every other
  feature follows the account (`GET /api/features`, unchanged). A client applies the current workspace's switches
  wherever it applies the account's (navigation, pages, widgets) and writes one at a time by merge patch, the account's
  own value as `null`. New section **`workspace`** in `features/switches.json` (`apply`, `patch`) and a merge case in
  `settings/workspace-settings.json`. No server change.

## #554 — links to the video (contract 170)

- **`reader/sentence-sources.json` `link`**: a source with a `time` (a line saved on the video page) links to the video
  page at that line, `/reader/video/{bookId}?at={chapter}:{paragraph}`, instead of the reader; without a book, no
  link, as before. A source of a video text without a time keeps the reader link. New section **`videoAt`**: the
  video page's `at` parameter, `^\d+:\d+$` with `paragraph ≤ 100000`, else ignored. No server change.

## #554 — video study tools (contract 169)

- **`POST /api/library/import` takes `lines=1`** with a subtitle file of kind `file` (`library/README.md` "A second
  subtitle", `library/import.json` `subtitleLines`): the file is read by the same subtitle reader into
  `{format, encoding, lines: [{start, end, text}]}` and nothing is stored; no language is required. `uploads/intake.json`
  lists the field.
- **`shortcuts/shortcuts.json`**: a new scope `video` (with `global`) and its shortcuts `video.play` (Space, K),
  `video.previous` (`,`, ←), `video.next` (`.`, →), `video.replay` (R), `video.pauseAfter` (P), `video.second` (T),
  `video.loop` (L), `video.speed` (S) and `video.fullScreen` (F). A learner's row may name them.

## #470 — video with subtitles (contract 168)

- **`library/import.json`**: subtitle chapters keep their cues' times, `cues: [{start, end}]` in milliseconds, one per
  paragraph (a repeated cue extends the one before it; `cueMaxMs`; ASS drawings left out). New fixture cases.
- **`POST /api/library/import`** takes `videoName` and `videoMs` with a subtitle file (`uploads/intake.json` lists the
  two fields): the book is a video text, `source` `video`, and the book rows gain `video` (`{name, durationMs}` or
  `null`; `library/rows.json`, `sync/pull-page.json` `shapes.books`). The video itself is never sent.
- **`reader/sentence-sources.json`**: a source may carry `time` (milliseconds, only in a video text, at most
  `limits.maxTime`); the label names the time instead of the chapter. The pull and backups ship it.

## #469 — PDFs in the Reader (contract 167)

- **`POST /api/library/import` takes kind `pdf`** (`library/pdf.json`, `library/README.md` "A PDF"): the device reads
  the PDF with pdf.js in a worker and sends `file` as JSON `{title, author, vertical, pages: [{page, label, text}]}`
  (at most 2,000 pages, numbered from 1 in order); the PDF itself never reaches the server. One chapter per page with
  text, titled `p. <label>`; `format` and `source` are `pdf`; `vertical` marks every chapter of a Japanese book
  vertical. `import.json` lists the kind and its source.
- **A chapter carries `page`** (`GET /api/library/books/{id}/chapters/{n}`): the PDF page it was read from, present
  only for a PDF's chapters; a client treats a missing key as no page.

## #467 — reading the text of a photo for a lookup (contract 166)

- **New folder `recognize/`**: `GET /api/recognize?workspace=` (what a read can use: the AI and the offline models,
  the shape of `GET /api/journal/capabilities`) and `POST /api/recognize` (multipart `file`, `workspace`, `engine`
  `offline`|`ai`, `layout` `horizontal`|`vertical`) → `{text, engine, model, unreadable, truncated}`. The photo is
  read in memory and never stored; an offline read counts toward the 60 offline reads an hour the journal's
  **Read offline** uses; the text is cleaned (`recognize.json` `clean`, at most 5,000 code points). Both routes join
  `auth/permissions.json` and the service worker's route fixture (`bypass`).
- **`uploads/intake.json`**: the rule `recognize` (10 MiB, JPEG/PNG/WebP, memory, no quota), appended last.

## #504 — the browser add-on reads an entry's pitch (contract 165)

- `GET /api/entries/{id}/pitch` takes a read access token (scope `read`, workspace `any`), as `GET /api/entries/{id}`
  does (`auth/tokens-routes.json`, `auth/permissions.json`): the answer is the session's, the same for every user.
  The entry's other session-only reads (`/origin`, `/compounds`, `/homophones`) still refuse tokens.
- `addon/routes.json` lists it, so the add-on's transport sends it and CORS opens it (`addon/cors.json`: two
  preflight cases); the lookup popup draws the pitch-accent lines as the reader does (`pitch/README.md`).

## Natural voice: speech packs synthesized on the server (contract 164)

- **New folder `speech/`** (plan `docs/superpowers/plans/2026-12-09-kokoro-speech-pack.md`): the server makes Kokoro
  speech in a sidecar and serves WAV clips; no engine runs in a client and the CSP is unchanged.
  - `api.json`: `GET /api/speech` (`{enabled, languages: [{lang, voices, pack}], maxTextRunes}`), `POST /api/speech`
    (a full session, no access token; `{lang, text | entryId, reading?, voice: female|male}` → `{clip, seconds}`; 200
    code points, 400 tokens), `GET /api/speech/clips/{key}.wav` (64 lowercase hex, immutable, ETag, Range), and the
    `limits` (one request in flight per user, a queue of 16 with a 15 s wait, a 30 s synthesis timeout, 120 new
    clips and 1,200 requests per user and hour, a 500 MB cache).
  - `order.json`: Say it's model sources clip → AI voice → natural → device audio → none, on every platform; Play
    the model plays the wave's own clip.
  - `ja-g2p.json`, `zh-g2p.json`, `kokoro.json`: the front ends (jpreprocess NJD → phonemes without misaki's
    `ja_words.txt` grouping; pinyin → spoken tones by `tones/sandhi.json` → misaki's `ZH_MAP` tokens), token ids and
    the style row, the quality guard and its retry, the silence trim, the WAV bytes.
  - `cache.json`: the shared clip key (HMAC under a key derived from `QINQIN_SECRET`), rows with no text and no user,
    least-recently-used eviction.
  - `fetch.json`: pinned recipes and the admin routes `GET /api/admin/packs/available`,
    `POST|GET|DELETE /api/admin/packs/available/{id}`, `GET|PUT /api/admin/speech`, `DELETE /api/admin/speech/cache`.
  - `engine.json`: the sidecar's stdin/stdout protocol (server-internal). `manifest.json`: the `speech` pack manifest
    (`kokoro-onnx-1`; roles `model`, `voice`, `tokenizer`, `g2p-dict`, `licence`).
- **`audio/ai-voice.json`** `order.natural`: the natural voice is a play step after the AI voice and before the device
  voice (cases for the web's player, task E3). **`settings/workspace-settings.json`**: the key `naturalVoice`
  (`female` default, `male`, `off`). **`auth/errors.json`**: `speech_unavailable` 404, `speech_no_reading` 422,
  `speech_too_long` 413, `speech_busy` 503, `speech_failed` 502, `speech_clip_gone` 404, `fetch_busy` 409,
  `pack_fetch_disabled` 403, `pack_fetch_failed` 502.
- The pack type `speech` joins `packages/pack-types.json` together with the server's pack-type table (task C1; appended
  last: registry `speech_packs`, `languages: one`, `uploadable: false`); no catalogue or package schema change
  (`package: null`). An upload of a speech pack is 422 `pack_type_unsupported`. Later tasks on the branch add to this
  entry without a second bump. Migration: `122_speech` (`speech_packs`, `speech_clips`).
- Task B1 (the sidecar `speech-engine/`): `engine.json` states that a `load` with only `dict` loads the dictionary
  alone, that a failed load leaves nothing loaded, that a stated request payload is skipped before `bad_frame`, and
  the exit statuses; three more refused requests. `ja-g2p.json` gains the cases ん before m, 「」, （）, half-width
  ASCII (a dictionary word and a spelled-out one), ファイル, ヴァイオリン and 今日 read こんにち, their NJD lines
  recorded with the sidecar's `njd`.
- Task C5 (the Go front ends, `server/internal/speech/frontend` and `server/internal/speech/kokoro`): `zh-g2p.json`
  `source.commit` is the misaki commit the map was ported from (`d67010ea…2425`); no case changed.
- Task C7 (the routes): `GET /api/speech`, `POST /api/speech` and `GET /api/speech/clips/{file}` join
  `auth/permissions.json`, `maintenance/routes.json` (`read`, `write`, `read`) and the service worker's route fixture
  (all `bypass`); the two GETs join `auth/tokens-routes.json` (`read`, any workspace). With `entryId` the server reads
  the entry as the caller sees it on `GET /api/entries/{id}`, with their own edit of the written form and readings.
- Task E1 (Say it's model wave from the natural voice): `speech/order.json`'s first case is corrected to what #519's
  `lib/speaking/modelSource.ts` does: a recording is the model alone (`candidates: ["clip"]`), so a recording that cannot
  be read shows no other voice's wave; the rest is unchanged (the server's voice before Android device audio). Web:
  `lib/speaking/modelSource.contract.test.ts`. `cards/speaking.json`'s note names the natural voice among the voices
  whose audio can be had (no case changed).
- Task E3 (every play button): `audio/ai-voice.json`'s `order.natural` is folded into `order.cases`: every case says
  `natural` and `naturalCooling` (`false` for the cases from before), the nine natural cases join them (the second
  "nothing to say" renamed to keep names unique) and one more, the natural voice with the device fallback off. `_doc`
  gives the natural step, the 4 s wait and the order on Android. Web: `lib/audio/aiVoice.test.ts` (`voiceOrder`) and
  `lib/audio/player.order.test.ts` (every case through the shared player and read aloud's sources).
  No fixture value changed (the test sidecar's sine is now 0.5 s, as `api.json` says).

## Home prompts stay dismissed (contract 163)

- **New `settings/home-prompts.json`** and the user-global keyed family `home-prompts` (`keyed/families.json`):
  `{version: 1, levelCheck: {<language>: RFC 3339}, milestonesHiddenAt: RFC 3339}`. The level-check offer's "Not now"
  snoozes it for 30 days in every workspace of the language; the milestones card's "Hide" keeps Home's card to
  milestones reached after it, in every workspace (`milestones/README.md`, "What is shown"). Stamps never move back;
  unknown keys kept; re-read before write. No server route, no migration. Contracts 161 and 162 are #490's and
  #503's.

## #503 — the dictionary order wins over short senses; cards show every dictionary (contract 162)

- **`senses/display.json`**, the display rule: a `short` unit (#373) no longer comes first and no longer folds the
  other units; it sorts with the everyday units of its dictionary. Units now go dictionary by dictionary, in the order
  each dictionary's first sense comes in the input (a sense's `dictionaryId`; a client passes the senses in the
  person's `dictionaryOrder`), minor units after the everyday ones of their own dictionary, sensitive units last.
  Only sensitive units are ever folded. The one gloss of a list (`gloss`) is unchanged: the first short gloss, else
  the first everyday, else the first minor, else the first unit. The two #373 cases change; five new cases with
  `dictionaryId`.
- **Server:** `GET /api/search` hits list the first gloss per dictionary in the stored dictionary order (a short
  dictionary no longer first); an AI example request gets the glosses in the new order. Starter sets, frequency lists
  and an entry's `characters` keep their gloss.
- **Clients:** the popup shows the top dictionary's senses (at most three) before "more"; cards show every dictionary
  open, in the order, without the dictionaries the card's workspace hides or keeps out of lookups, and render a
  Yomitan gloss's structured content (`senses/README.md` "Where clients apply it").

## #490 — client error reports (contract 161)

- **New folder `client-errors/`**: `POST /api/client-errors` (a full session, no access token; at most 20 an account
  and hour, 429 `rate_limited`; a body of at most 2 KiB, 413 `too_large`; decoded strictly, 400 `bad_request` for an
  unknown member or a field out of its form) takes `{route, name, message, version, client}`: the SvelteKit route id
  (never the address), the error's name, its message scrubbed to at most 300 characters, the web app's build id and
  `web` or `android`. 204; the server writes one log line and scrubs the message again. Maintenance class `allow`.
  Fixtures `scrub.json` (the scrub rule, both sides) and `reports.json` (accepted and refused bodies).

## #488 — no empty course parts (contract 160)

- **`courses/fill.json`**, `GET /api/courses/{id}`: a unit's `listening`/`speaking` lesson is served only when the
  unit has words; a unit left with no lesson and no test is not served, nor a section left with no unit (README "The
  fill rule", "Nothing to practise is not served"). The bundled courses' start units "The sounds of Japanese"
  (`ja-start-sounds`) and "Sounds and tones" (`zh-start-sounds`) had only a listening lesson and, in a start section,
  no words: they are no longer served. Their events are ignored like a removed unit's. Case 1's `expect` loses its
  start section.
- **Clients**: with no voice for the language, the listening lessons are left out of the course a client shows and
  derives the path from, and the course page says once that they appear with a voice. A link to a lesson the client
  does not show moves on to the next step.

## #455 — the version-checked push (contract 159)

- **`sync/push-versions.json`** (new): `POST /api/sync/push` takes `baseVersions: [{collection, workspaceId, id,
  version}]`, one condition per typed row (`version` the server version the client read, `null` for no row). A row
  with a condition applies only while the stored row is still that version, else it is skipped and named in
  `skipped`. Additive: a row without a condition keeps last write wins, and an older server ignores the envelope
  member. A malformed condition is 400 `bad_request`. No migration (the typed tables already carry `version`).
- **`pwa/outbox-v4.json`** `loop`: the card flush sends the condition with every row push, so a write that lands
  between its pull and its push in the same second is merged after a read again instead of overwritten.

## #455 — offline dictionaries, and the skipped rows of a push (contract 158)

- **New folder `offline/`**: `GET /api/offline/dictionaries` (the dictionaries the caller may see, each a file in
  chunks of gzip-compressed NDJSON with a SHA-256 per chunk, and the stroke file of each language),
  `GET /api/offline/dictionaries/{id}/{revision}/{chunk}`, `GET /api/offline/strokes/{lang}/{revision}/{chunk}` and
  `GET /api/offline/corrections?language=` (the approved corrections that apply now for the caller). A full session
  only. Fixtures `catalogue.json`, `chunks.json`, `corrections.json`, `versioning.json` (the client rule
  `offlineAction`). Group and personal dictionaries only for the people who may see them; another user's answers 404.
  A ready catalogue row may carry `deviceBytes` (optional, `deviceKeys`): the server's estimate of the space the file
  takes on the device once kept, shown with the download size before keeping; without it a client shows the download
  size alone. Fixture `device-size.json` pins the estimate to the web's measure of the device database.
- **Device fixtures** (no answer changes): `offline/search.json` (the device's search against `GET /api/search`:
  `SearchPlain` normalisation and the tiers, with the whole-word prefix gloss tier of owner ruling 4) and
  `offline/longest-match.json` (the Reader popup's offline match against `GET /api/lookup`), both generated by Go
  over one small lexicon; `lemma/package.json` and `lemma/package.qqpkg` (a `lemma-rules` package, which the web now
  keeps for the offline match).
- **`sync/push-result.json`**: a push answer gains `skipped: [{collection, id}]`, one item per row counted in
  `dataSkipped` (a typed row by its collection and id, a keyed row as collection `rows` and its key). Additive: the
  counts are unchanged and an older client ignores it.
- **`pwa/outbox-v4.json`** (new; `outbox-v3.json` stays for the migration test): the review outbox also queues typed
  card writes made offline, keyed `row:<workspaceId>:<collection>:<id>`, flushed before the events and merged with
  the server's row on the one id (canonical survivor rules); a skipped push is merged again at most three times, an
  edit on a tombstone is dropped with a note, an add brings a tombstone back, a 4xx drops the row with a note. The
  IndexedDB store moves to out-of-line keys (database version 2).
- **`auth/errors.json`**: `package_revision_gone` and `download_busy` are also answered by the offline chunk routes
  (shared with the package downloads: at most two at once per user).

## #419 — contract data for the web API modules that had none (contract 157)

New fixtures for answers the server already gives; no answer changes. Each is compared with a live answer by a Go
test (members and value types) and decoded by the web module that reads it.

- **New folder `dictionary/`**: `search.json` (`GET /api/search`), `lookup.json` (`GET /api/lookup`), `entry.json` (`GET /api/entries/{id}`, its characters
  under a radical, the own-sentence routes), `edit.json` (`PUT /api/entries/{id}`), `characters.json` (`GET /api/characters`), `entry-bases.json`
  (`POST /api/entries/bases`), `homophones.json` (`GET /api/entries/{id}/homophones`), `schemes.json` (`GET
  /api/schemes`, its characters and entries).
- **`segment/api.json`**: the answers of `POST /api/segment` and `GET /api/segment/at`.
- **`stats/activity-api.json`**: the answer of `GET /api/stats/activity`.
- **`languages/api.json`** (`GET /api/languages`) and **`languages/admin-api.json`** (register a data-only language,
  the usage).
- **`uploads/answers.json`**: the intake's refusals as an upload route answers them (`{error, message}`).
- **`auth/admin-settings-api.json`**: the answers of the security and mail settings, invites and the audit log.
- **`yomitan/scopes-api.json`** (group and personal dictionaries, the dry run, the admin's list), **`frequency/api.json`**
  (the packs, ranks, a starter deck), **`starter/api.json`** (the sets, one set; the set answer has no `wordCount`, as
  `starter/README.md` says), **`audio/api.json`** (an entry's recordings, the batch), **`cards/eligibility-api.json`**
  (`POST /api/study/eligibility`).

## #377 follow-up — the move to the cookie survives a lost answer (contract 156)

- **`auth/session-cookie.json`** (`move`): the old bearer token is retired on first use instead of at once. Until the
  first request with the new cookie it still authenticates as a bearer, and `POST /api/auth/session/cookie` with it
  succeeds again (a fresh cookie and key; the pair issued before dies) instead of `401`. After the cookie's first
  request it is `401` as before. Ending the session, any credential revocation and a password change end it too. A
  client whose move answer was lost keeps its bearer and moves again at its next start.

## #449 — health: the proxy's post-quantum key exchange (contract 155)

- **`health/`**: a new check `settings.postQuantum` after `settings.proxy`: a TLS handshake with the public https
  address reads the key exchange the reverse proxy chose. Codes `ok`, `noPublicUrl`, `plainHttp` and `privateAddress` (ok: not
  checked; for `privateAddress` nothing is dialled: the host is or resolves only to a loopback, private or link-local
  address), `classical`, `oldTls` and `unreachable` (warning; `unreachable` with `params.reason`). Every `fix` gains `docs`: a page of the
  project wiki with its anchor (`Admin-hardening#post-quantum-key-exchange-at-the-proxy`), or `""`. `report.json`'s
  `checks` and `answer` show both.

## #447 and #448 — the removal notice, and a removal the email policy no longer allows (contract 154)

- **`auth/email-change.json`**: new case `confirm_required`. A removal of a confirmed address completes when the old
  address agrees, up to 24 hours later; when an administrator set the email policy to "required" in between,
  `POST /api/auth/email-change/confirm` does not remove it: the pending removal is cancelled (audit
  `email_change_cancelled`, reason `policy`) and the link answers `422 email_required`. A client shows that the
  removal was cancelled because the server now requires an address.
- **Mail**: a new kind `email_removed` (`mail.emailRemoved.*`): the old address is told that it was removed (no link,
  no code), instead of the "address changed" notice, when a removal completes and when an unconfirmed address is
  removed directly.

## v0.11.0 follow-up — the Solarized themes removed (contract 153)

- **`themes/`**: the built-in pack `solarized` (`solarized-light`, `solarized-dark`) is gone: the initial on a face
  stayed below the 4.5:1 every built-in theme must reach (owner: a built-in theme that fails contrast is removed).
  `themes-api.json` `builtinPacks` lists ten packs. A stored `appearance` row that names one is kept as it is and
  resolves like any theme that is not installed (the slot's default theme: qinqin Day or Night); the ids are not
  reserved, so a theme pack may use them again (an upload with them is no longer refused).

## #364 and #365, part 2 — the rest of Community: the profile's Shared part, mnemonics for your words, a push for challenge phases (contract 152)

- **`profiles/`**: a sixth part `shared` (the decks and named mnemonics a person shared), default `me`; `PUT
  /api/profile/privacy` takes `shared` as an optional member (absent: the stored audience stays, for an older client);
  the profile answer gains `sharedItems` (`{decks, notes, noteCount}`, or null while the audience keeps it from the
  viewer): only what the viewer already sees in the shared lists, never an anonymous or hidden mnemonic, the preview only
  the server-wide items. Migration 118 (`friend_sharing.shared`). `backup/`: the profile's `privacy` gains the optional
  `shared`, for information only.
- **`shared-notes/`**: `GET /api/shared-notes?workspace=<id>` — the notes other people shared on the entries of the
  caller's cards in one of their workspaces (at most 20, most votes first, each with the card's `headword`); gated by
  `shareNotes`, declared social (each author's reach).
- **`reminders/settings.json`**: `people` gains `challenges` (a boolean, else `true`).
- **`notifications/`**: the `challenge` kind is pushed under the `challenges` switch: the server's pass (every 5
  minutes) sweeps in a new phase for people with push on and `social` allowed and tells about it by the push rule (the
  first unread item, held by the quiet hours).

## #366 part 2 — dictionaries: the read-back before adding one (contract 151)

- **New routes `POST /api/account/dictionaries/check` and `POST /api/groups/{id}/dictionaries/check`**
  (`yomitan/README.md`, Scopes): a dry run of the personal and group Yomitan import. The same upload, gate
  (`importDictionaries`; the group's group admins) and checks, every row parsed; it answers the format, name, version,
  language and the file's own language, licence, attribution, the term and kanji counts, the bytes it would count and
  whether they fit the quota. It stores nothing. `auth/permissions.json`, `maintenance/routes.json` (class `read`),
  `group-permissions/keys.json` and the service worker's route fixture list them.

## #363 — milestones: next up, the Milestones page (contract 150)

- **New `milestones/next-up.json`**: the Milestones page's "Next up": of the log families (reviews, words studied, the
  current streak, days active, reading hours, journal entries), at most three with a total above 0 closest to their
  next threshold by share, ties in catalogue order. The current streak is the run of the last study date while that
  date is today or the nearest non-vacation date before today. Web `lib/milestones/nextUp.ts`, `reached.ts`
  (`logTotals`).
- **`milestones/README.md`**: the history lives on Progress → Milestones (`/stats/milestones`); `/stats/week#milestones`
  leads there. Nothing stored changes.

## #367 part 2 — admin: every destructive admin action re-authenticates (contract 149)

- **`auth/admin-reauth.json`** gains `routes` (every route that always re-authenticates, the report action with
  `when: {action: "suspend"}`) and the new routes join it: `DELETE /api/admin/packs/{type}/{packId}`,
  `/api/admin/dictionaries/{id}`, `/api/admin/schemes/{id}`, `/api/admin/sentences/{pack}`,
  `/api/admin/languages/{code}`, `/api/admin/storage/users/{id}/ai-audio`, `/api/admin/shared-decks/{id}`,
  `/api/ai/custom-providers/{id}`, `POST /api/admin/storage/backups/prune`, `/api/admin/storage/orphans/remove`, and
  `POST /api/admin/reports/{id}/actions` with `action: "suspend"`. Their body carries the administrator's proof
  (`currentPassword` + `code`, `passkeyConfirmation` or `providerConfirmation` + `code`), checked before the action:
  `422 password_required`, `403 wrong_password` / `code_invalid` / `confirmation_invalid` as on every other
  re-authenticated admin route.
- **Activity log:** new actions `pack_uninstalled` (`kind`: the pack type, `packId`), `language_removed`
  (`language`), `ai_endpoint_removed` (`provider`: the endpoint's server-made id); a takedown through the admin route
  is logged `shared_deck_removed` also for one's own deck. The detail vocabulary gains `packId` and `language`.
- **Web:** the shared-deck approval and takedown move from Flashcards → Shared decks to Server admin → Moderation.

## #363 — stats: Progress, the overview and the forecast view (contract 148)

- **New `stats/what-if.json`**: the forecast's "new cards a day" what-if: reviews settle at the recent reviews a study
  day plus 5 for each new card a day above the recent pace (the study plan's rule), the waiting new cards' study days,
  and the study plan target's line (on track with days to spare, or the pace that would make it). Web
  `lib/stats/forecastView.ts`.
- **`stats/README.md`**: Progress → Overview replaces the widget grid; its default arrangement (`statsOrder`) is
  retired. The donut counts the character map's set at Mature or better (the map's head says the same); the reviews
  line's average is over all 30 days; time this week is flashcards and reading time from Monday; the month draws a
  day by its share of the goal (or its activity level without one). The forecast view's numbers (today, average,
  busiest), minutes from the mean answer time (10 timed reviews at least), and by area (flashcards, grammar, drills).
  Nothing stored changes.

## #365 — notifications: the inbox behind the bell (contract 147)

- **New `notifications/`** (`items.json`): the notification items (ten kinds: friend requests, cheers, upvotes, deck
  comments and replies, journal comments and corrections, challenge phases, announcements, accepted corrections), what
  each fills, the routes `GET /api/notifications`, `GET /api/notifications/unread`, `POST /api/notifications/read`, the
  sweep (announcements and challenge phases), the challenge phase rule and the push rule (first unread item, held by
  the quiet hours). Migration 117.
- **`reminders/settings.json`**: the row gains `people` (`friendRequests`, `cheers`, `social`, `journal`; a boolean,
  else `true`): which items are pushed; `journal` also governs #59's journal push and email. The push payload gains
  the kind `inbox` (`count` = unread, `route` `/notifications`).
- **`backup/`**: `account.json` gains the optional `notifications` (each item without ids, the other person by user
  name), for information only. Deleting an account removes the items it is the other person of; deleting a group
  removes the items about its challenges, announcements, shared decks and notes.

## #364 — profiles: your page, another person's page, an audience per part (contract 147)

- **New `profiles/`** (`audience.json`, `api.json`): the four audiences `me`, `friends`, `groups`, `everyone`, the
  relation of a viewer (`self`, `friend`, `group`, `requester`, `none`: only people already linked can open a
  profile), the parts (`about`, `streak`, `goal`, `week`, `course`) and their defaults (every part `me`,
  `groupRequests` true). Routes `GET /api/profile`, `PUT /api/profile`, `PUT /api/profile/privacy`,
  `GET /api/profile/preview?as=`, `GET /api/people/{id}` (gated by `social`, declared social). Migration 116.
- **`friends/`**: the four switches are now the audiences of their parts (a stored 0 or 1 keeps its meaning);
  `PUT /api/friends/sharing` on keeps a wider audience; candidates leave out people with `groupRequests` off.
- **`group-permissions/keys.json`**: `GET /api/people/{id}` under `social`.
- **`backup/`**: `account.json` gains the optional `profile` (the fields and the audience of each part), for
  information only: a restore never writes it. A profile shows only languages of the person's current workspaces (a
  deleted workspace's language leaves it). `sample-v2/account.json` carries one.

## #367 — admin: every account action re-authenticates; a linked account confirms too (contract 146)

- **`auth/admin-reauth.json`** `userPatch`: disabling any account and requiring a password change (which signs the
  account out) now need the acting administrator's re-authentication, also for a plain user (design §12: every
  destructive admin action). **`auth/admin-users.json`**, **`auth/avatar.json`**: `POST
  /api/admin/users/{id}/sessions/revoke` and `DELETE /api/admin/users/{id}/avatar` always re-authenticate (their
  requests carry the proof; an empty body is `422 password_required`); so does `DELETE
  /api/admin/groups/{id}/members/{userId}`. Every re-authenticated admin route also takes a `providerConfirmation`
  (a fresh sign-in at the administrator's linked account, #337) with `code` unless the provider is trusted for
  two-step sign-in. Every such action is in the activity log, as before. No migration.

## #397 — settings: the person's names and order of their dictionaries (contract 145)

- **New `settings/dictionary-prefs.json`**: the workspace-settings keys `dictionaryOrder` (ids: which dictionary
  answers first; the entry and the popup follow it), `dictionaryNames` (`{"<id>": name}`: a name for oneself, shown
  on the entry, the popup and in Settings) and `lookupHiddenDictionaries` (ids left out of the reader popup and hover
  lookup; the full entry keeps them). Per workspace, by merge patch; nothing changes a dictionary for anyone else.
- **`settings/workspace-settings.json`** lists the three keys. **`backup/remap.json`**: a restore remaps the
  dictionary ids of all three (and of `hiddenDictionaries`, as before) by pack id, unknown ones dropped; the export's
  `refs/dictionaries.json` names every dictionary they refer to. Members of another shape are kept as stored. No
  route, no migration.

## #136 — study: speaking cards (contract 144)

- **New card kind `speaking`** (#136, `cards/README.md` "Speaking"): last in kind order, opt-in per deck, ids
  `c-speaking-<entryId>`, `speaking:<entryId>`, `companion:speaking:<entryId>`; buries and is buried as every opt-in
  kind; eligible for a `word` entry with a gloss (`POST /api/study/eligibility` answers `speaking` after `dictation`);
  EXP 10, never mastery. Fixtures: `cards/card-ids.json`, `burying.json`, `deck-session.json`, `eligibility.json`,
  `hints.json` (reading `always`, picture `never`, written not applicable on a speaking card), `study/rows.json`,
  `study/setup.json`, `scheduler/xp.json`, `decks/char-mastery.json`, `languages/profiles.json` (every language),
  `backup/study-rows.json`, `shared-decks/deck-file.json` (a deck may carry it), and the new **`cards/speaking.json`**
  (`feedback`: what a take is compared with and judged on; `advice`: the line the card shows). Recordings stay on the
  device: no route, no stored member, nothing in a backup. Clients from contracts 61–143 protect a speaking card as a
  foreign kind.

## #281 — visual aids: Japanese pitch-accent lines (contract 143)

- **`aids/visual-aids.json`**: a seventh aid, `pitchAccent`, default on; parse cases "the pitch-accent lines off
  alone" and the all-off case include it, and the unknown-member case now uses `genderColors`. A client that does not
  know the key keeps it on a merge patch (unchanged rule).
- **`aids/README.md`** "Pitch-accent lines": how a line is drawn from contract 128's `pattern` (a line over the high
  morae, the drop as a hook, the particle slot), its text name, the credit per source pack, and where it shows (entry
  page, the answer of the word cards, the reader popup). No route, no migration, no new data.

## #361 — shared notes: share a mnemonic with all my groups (contract 142)

- **`shared-notes/api.json`** version 2: `POST /api/entries/{id}/shared-notes` and `PUT /api/shared-notes/{id}`
  take `allGroups` (with `groupId`: 400); every note answer carries `allGroups`. A note for all groups is seen by
  whoever is an active member of a group its author is also an active member of, decided when it is read; its
  `group` is null and its reports go to the server administrators. New case `publishAllGroups`. Migration 111
  (`shared_notes.all_groups`).

## #360 — stages: grammar points and script letters (contract 141)

- **`stages/stages.json`** (version 2) gains `grammar` and `scripts` cases. A grammar point's stage is its learned
  review schedule through the word rule; practised but not learned is `new`; never practised is `none`. A script
  letter's stage comes from the scripts trainer's box: unseen `none`, box 0 `new`, 1–2 `learning`, 3 `young`
  (known, `knownBox`), 4 `mature`, 5 `mastered`. Web `grammarStage`, `scriptStage`; Go `stages.Grammar`,
  `stages.Script`. Nothing stored changes.

## #359 — study: "Not today" buries a card until tomorrow (contract 140)

- **New `study/bury.json`**: the client member `extra.buried = {"day": "YYYY-MM-DD"}` of a card row, written by the
  card menu's "Not today" (#359): the card is out of every session, count and forecast for that learner day only,
  its schedule untouched. Read (`parse`: a day that exists, other members ignored), write (a card without a bury
  drops a readable member, keeps one this version cannot read) and `buried` (the learner day of `now` decides; the
  word's other cards are not buried). The server stores it verbatim; no route, no migration.
- **`cards/burying.json`** is unchanged: `buriedNow` adds the learner's own buries to the sibling rule's.

## #428 — scheduler: ts-fsrs 6.0.1, still FSRS-6 (contract 139)

- **`scheduler/fsrs.json`, `next-intervals.json`, `optimizer-steps.json`, `vacation-schedule.json`,
  `drills/schedule.json`, `drills/pick.json`, `grammar/review.json`** are regenerated from ts-fsrs 6.0.1 (`tsFsrs`),
  used as before (`fsrs({w})`, the FSRS-6 model, fuzz off). Two answers change, stability and difficulty do not:
  - **Hard on a new card** is due after 5 min 30 s (330 000 ms), the mean of the 1 m and 10 m learning steps to the
    second; ts-fsrs 5.4.2 rounded it to 6 min. Its short label stays `6m` (half up).
  - **The maximum interval** is enforced exactly: a card at the cap gets `scheduled_days` 36500 and every grade
    gives 36 500 days; 5.4.2 reported 36502 (and 36501/36502 for Good/Easy in `next-intervals.json`).
- Weight migration is ts-fsrs 6's `clipFSRS6Parameters` then `migrateFSRS6Parameters` (ts-fsrs 5's
  `migrateParameters` split in two; same results), retrievability its FSRS-6 `forgettingCurve`.

## #356 — settings, keyed: the five places and the workspace order (contract 138)

- **`settings/nav-layout.json`**: the new default bar is the five places `study`, `reader`, `search`, `stats`,
  `community` (Study, Read, Dictionary, Progress, Community); `oldDefault` (`home`, `flashcards`, `reader`,
  `search`) reads as the new default, every other stored bar is kept; `parents` (the Study members) and new `items`
  cases: the bar lists the pins, then the unpinned top-level sections but Home; members only when pinned or under
  More; a member's page marks its place.
- **New `settings/workspace-order.json`** and the user-global keyed family `workspace-order` (#398,
  `keyed/families.json`): the person's workspace order — read, write, apply, move and move-to. No server route, no
  migration.

## #378 — auth: a confirmed address changes only with the old address's consent (contract 137)

- **`PUT /api/account/email`** for an account with a confirmed address starts a pending change instead of
  replacing the address: the old address gets a confirm-or-cancel link, the new one its code; the answer keeps
  the old `email` and adds `emailChange`. Without mail: `409 mail_unavailable`. Three requests an hour per
  account. Accepts `providerConfirmation` as re-authentication. The direct answer adds `emailChange: null`.
- **New routes** `GET` and `DELETE /api/account/email/change` (session), `POST /api/auth/email-change/confirm`
  and `/cancel {token}` (public, per-client throttle). `POST /api/account/email/verify` answers
  `{emailVerified, emailChange}`; `/resend` serves the pending new address.
- **New fixture** `auth/email-change.json`; `auth/errors.json` meanings of `email_taken`, `mail_unavailable`,
  `nothing_to_verify`, `token_invalid`. New mails `email_change_confirm`, `email_remove_confirm`. Audit
  actions `email_change_requested`, `email_change_new_confirmed`, `email_change_old_confirmed`,
  `email_changed`, `email_change_cancelled`, `email_change_expired`. Migration 107 `email_changes`.

## #377 — auth: the web app's session moves to an HttpOnly cookie (contract 136)

- **Session cookie** (new `auth/session-cookie.json`, README "Session cookie"): a sign-in that sends `X-Qinqin-Csrf`
  (or that a browser marks `Sec-Fetch-Site: same-origin`) splits the token: its first half is the cookie
  `qinqin_session` (`__Host-qinqin_session` with `Secure` when the request came over https), `HttpOnly`,
  `SameSite=Strict`; the answer carries the second half as `session` (the session key) instead of `token`. Cookie +
  key in `X-Qinqin-Csrf` is the session, never from another site; otherwise the request is anonymous. Requests that
  end their own session clear the cookie; cookie answers are `Cache-Control: private`.
- **New route** `POST /api/auth/session/cookie` (maintenance: write): a bearer session moves to the cookie (its token
  replaced in place).
- **Unchanged:** a sign-in without the header still answers the bearer token (`login-responses.json`); access tokens
  and the add-on (which never sends the header).
- **Service worker:** a cookie session's partition is the digest of `Session <key>`.

## #357 — themes: the water parts and the water switches (contract 135)

- **The `appearance` row** (`themes/README.md`, `themes/appearance.json`): two new members, `koi` (the koi pond behind
  Study and the course) and `waterMotion` (whether the water moves), each a boolean, default `true`; anything else
  parses to the default. Fixture: the defaults, the example row, three parse cases and a write case.
- **Design rules and base components** (`themes/README.md`): the water parts `RippleMark`, `LotusMark`, `KoiField`,
  `DoneCheck`, `ServerRings` and `CourseStream` join the component table; every water part is still under
  `prefers-reduced-motion` and with `waterMotion` off.

## #355 — themes, auth: the component library's rules, the tag order and the confirm sheet (contract 134)

- **Design rules and base components** (`themes/README.md`): the v0.11.0 rules (design §5) replace the 2026-11-16
  ones — the 52px filled primary and the 48px outlined secondary button, destructive actions as text, upper-case
  section headings, 2.5px underline tabs and inline choices, 1.5px outline tags, underline fields with a 2.5px focus
  line, 44px round icon buttons, the bottom sheet's 28px corners, the one States pattern, four face tints per theme.
  The component table lists the library (`apps/web/src/lib/ui`).
- **Tag order** (new `themes/tags.json`): level, frequency, word kind, own; at most three pills, the last place "+n".
- **Re-authentication offer** (new `auth/reauth-offer.json`): which ways the confirm sheet offers — password (+ code
  or recovery code), passkey, linked-account confirmation — from the route and the person; no server change.

## #60 — Anki import (contract 133)

- **New folder `anki-import/`**: `POST /api/import/anki/preview` and `POST /api/import/anki` read an Anki package or
  a text export, match notes to dictionary entries and write cards, decks, deck settings and review events (fixtures
  `fields.json`, `csv.json`, `reviews.json`, `event-ids.json`, `preview.json`, `result.json`).
- **Uploads** (`uploads/intake.json`): the rule `anki` and the archive kind `anki`.
- **Errors** (`auth/errors.json`): `anki_import_running`, `anki_import_unsupported`, `anki_import_unreadable`,
  `anki_import_empty`, `anki_import_too_large`.
- **Export** (`export/README.md`): the Anki package's `col.conf` names `schedVer: 2` (its learning rows use four
  buttons; without it a reader takes the v1 scheduler).

## #182 — pitch: Japanese pitch accent (contract 132)

- **New `pitch/`** (`pitch/README.md`): mora segmentation and the reading key (`morae.json`), the downstep → H/L
  pattern and kind (`patterns.json`), the accents column with several accents and tags (`accents.json`), the
  `pitch-tsv` pack file (`pack.json`), which rows belong to an entry and the answer of
  **`GET /api/entries/{id}/pitch`** (`answer.json`); **`GET /api/pitch-packs`** lists the packs' credits.
- **Packages** (`packages/pack-types.json`, `catalogue.json`, `schemas.json`): the pack type `pitch` (registry
  `pitch_packs`, one language, uploadable, format `pitch-tsv`) and its data package `pitch.<packId>` with the table
  `pitch (term, reading, key, accents)`.

## #354 — themes, stages: v0.11.0 tokens, house themes and the study stages (contract 131)

- **Stages** (new `stages/README.md`, `stages/stages.json`): one scale for words and characters — not studied, New,
  Learning, Young, Mature, Mastered. Words: Mastered = Review with stability ≥ 180 days. Characters: 1–24 New,
  25–49 Learning, 50–64 Young (new), 65–79 Mature, 80+ Mastered (was 50–79 mature, 80+ learned). Stage ids
  `unknown`, `fresh`, `learned` become `none`, `new`, `mastered` (`decks/char-mastery.json`; its `stages` cases moved
  to `stages/stages.json`). Deck numbers' `states` gain `mastered` (`decks/deck-stats.json`); the deck `mastered`
  count (score ≥ 80) is unchanged; the forecast, the weekly summary and milestones count Mastered as mature.
- **Derived tokens** (`themes/README.md`, `themes/derive.json`): `mastery` is replaced by `stages` (`none` … `mastered`,
  `--stage-*`), with Mastered = the accent mixed toward text (`mix`); new `charts` (`--chart-1` … `--chart-4`, fixed per
  scheme); `hair` follows the scheme (`alpha(line, 41)` light, `alpha(muted, 16)` dark, `alpha(line, 55)` when `line`
  reaches 7:1). `--mastery-0` … `--mastery-4` are gone.
- **Built-in themes**: qinqin Day (chrome `#ffffff`, softened grades) and Night (panel `#201533`, raised `#252446`,
  softened grades) take the v0.11.0 canvas values.
- **Fixed scale tokens**: `--weight-bold`, `--weight-heavy`, `--font-size-section`, `--tracking-section`,
  `--control-primary`, `--control-secondary`, `--row-min`, `--outline-width`, `--radius-button`, `--radius-sheet`.

## #213 — headers: the microphone for speaking practice (contract 130)

- **`Permissions-Policy`** (`headers/README.md`, `headers/policy.json`): `microphone=(self)` instead of
  `microphone=()`, so the app's own pages may ask for the microphone (speaking practice; the pitch is analysed on the
  device and nothing is uploaded). Other origins and frames still may not; the browser still asks the person.

## #330 review — backup, storage: a restore's books keep the books quota (contract 126)

- **Personal restore** (`backup/README.md`, `storage/README.md`, `auth/errors.json`): a book file must be a list of
  chapters within an EPUB import's limits, else the stage is invalid; applying a restore checks the archive's books
  against the `books` quota (the current books not counted) and ends with the stage error `quota_exceeded` when they
  do not fit.

## #330 review — backup, group permissions: a restore applies the permissions (contract 125)

- **Personal restore** (`backup/README.md`, `group-permissions/keys.json` parts): without `changeLanguage`,
  `changeTheme` or `uploadTexts` the restore keeps the current interface language, own themes and theme choice and
  leaves the archive's books out. The finished restore's `result` gains `skipped` (a list of `interfaceLanguage`,
  `ownThemes`, `themeChoice`, `books`; empty when nothing was skipped).

## #330 review — challenges: participants follow the contact rule (contract 124)

- **`GET /api/challenges/{id}`** (`challenges/README.md`): the people list, the ranking and the total leave out the
  participants the contact rule keeps from the viewer (`directContact`), as they leave out people across a block.

## #330 review — yomitan, storage: dictionaries and epubs count what they store (contract 123)

- **Quota** (`yomitan/README.md`): a personal or group dictionary counts (and is checked as) the sum of its zip
  entries' sizes, not the file's size, and may unpack to at most 256 MiB (413 `too_large`).
- **Quotas** (`storage/README.md`): an epub upload counts the larger of the file and the chapters it stores.

## #330 review — storage: catalogue imports count towards the books quota (contract 122)

- **Quotas** (`storage/README.md`): `POST /api/library/sources/{source}/import` answers 413 `quota_exceeded` like a
  text import when the book does not fit the books quota or the total (before: never checked).

## #330 review — safety: a hide belongs to its scope (contract 121)

- **Moderation** (`safety/README.md`): a report answers `hiddenHere` next to `hidden`: whether this queue may lift the
  hide. A group admin's `unhide` lifts only the hide made from that group's queue and answers 403 `forbidden` when the
  item is hidden by the server's administration or another group only; a server admin's lifts every hide. Clients
  offer unhide on `hiddenHere`.

## #330 review — accounts: one re-authentication rule for administrators (contract 120)

- **Administrator re-authentication** (`auth/README.md`, `admin-reauth.json`): every re-authenticated admin route now
  takes `passkeyConfirmation` instead of `currentPassword`/`code`, and an administrator whose second step is a passkey
  gives a recovery code as `code` with the password (before: the password alone; 403 `code_invalid` now). The bulk
  actions and the inactive account policy already did; it is one rule now.
- `PUT /api/account/email` asks a passkey-only account for a recovery code (or a passkey confirmation) too.
- A provider sign-in answers 409 `provider_account_exists` only where it could otherwise make a new account; with
  sign-up closed to it the answer is 403 `oidc_not_linked`.

## Fix wave — safety report kinds (contract 119)

- `safety/rules.json` `kinds` now lists every kind a report may name on this server: `deck` (#142) and `deckComment`
  (#336) were registered but missing. No behaviour changed; a client that offers a report for a kind should read the
  list again.

## Review fixes — shared decks: merge (contract 118)

- **`shared-decks/merge.json`:** the deck row's `shared` member gains `flagged` (the entries whose card this copy
  tagged `removed-by-author`; absent when empty). Only the copy that flagged a card clears the tag, and only when no
  other live shared-deck copy still flags it (new case input `flaggedElsewhere`); importing or updating another deck
  never clears it (review web-3). Three new cases; three cases gain `flagged`.
- **`shared-decks/merge.json`:** the `shared` member also gains `keptOut` (the entries the importer took out that the
  version no longer has; absent when empty), so a word the importer took out stays out when the author drops it in
  one version and brings it back in a later one (review web-4). Three new cases; one case gains `keptOut`.
- **Import and update:** the deck row is now the plan's last write, and a push the server applied only in part is
  planned once more from the link the first plan started from (README "Import and update").

## review server-2 — friends: accepting a shared goal across a week boundary (contract 117)

- **`friends/` "The shared goal"**: `PUT /api/friends/{userId}/goal` with the same minutes accepts the waiting
  proposal the caller's list shows (the earlier of the two people's current weeks), and the goal keeps the proposal's
  week. Before, the proposal had to be of the caller's own ISO week, so friends in different weeks (time zones) made
  counter-proposals instead. No answer shape changes.

## #335 — community: group activity feed (contract 116)

- **New contract `activity-feed/`** with the fixture `api.json` (kinds, limits, answers, the preview rule; Go and web).
  Items come from the seen milestone rows of shared families (streaks from 7 days, course units and sections, levels)
  and published shared decks; everything off until switched on per kind and per group. **New routes**
  `GET|PUT /api/activity/sharing`, `GET /api/groups/{id}/activity`, `GET /api/groups/{id}/activity/preview`,
  `PUT /api/groups/{id}/activity/reaction`.
- **New permission key** `shareActivity` (`group-permissions/keys.json`, `api.json`).
- Migration 102: `activity_sharing`, `activity_groups`, `activity_reactions`.

## #334 — group challenges (contract 115)

- **New contract `challenges/`** with the fixtures `api.json` (Go and web) and `kinds.json` (the target kinds, the
  longest run and the ranking; Go and web). **New routes** `GET /api/challenges`, `POST /api/groups/{id}/challenges`,
  `PUT /api/groups/{id}/challenge-settings`, `GET|DELETE /api/challenges/{id}`, `PUT|DELETE /api/challenges/{id}/me`,
  `POST /api/challenges/{id}/seen`.
- **Permission key `social`** now also gates the seven challenge routes (not the group admins' switch).
- **New error** `challenge_limit` (409). **Deletion preview:** new count `challenges`. One route joins
  `socialRoutes`, six `notSocial`. **New throttle** `social-challenge` (20 a day).

## #187 — classes: teacher and class mode (contract 114)

- **New contract `classes/`** with the fixture `rules.json` (assignment shape, links, the Assigned to me order, answer
  keys; Go and web). A class is a group; its group admins assign decks, texts, grammar lessons and course units with
  an optional note and due date. **New routes** `GET|POST /api/groups/{id}/assignments`,
  `PATCH|DELETE /api/groups/{id}/assignments/{assignmentId}`, `PUT /api/groups/{id}/assignments/{assignmentId}/done`,
  `GET /api/groups/{id}/assignments/progress`, `GET /api/assignments`.
- **New errors** `assignment_exists` (409), `too_many_assignments` and `assignment_target_unknown` (422). **Deletion
  preview:** new count `assignmentMarks`.

## #336 — ratings and comments on shared decks (contract 113)

- **New fixture `shared-decks/ratings.json`** (Go and web): the stars, the comment limit, the listing's sorts and
  their order. **New routes** `PUT|DELETE /api/shared-decks/{id}/rating`, `GET|POST /api/shared-decks/{id}/comments`,
  `PUT|DELETE /api/shared-decks/{id}/comments/{commentId}`; `GET /api/shared-decks` takes `sort=newest|rating|imports`.
- **Changed answers:** a server deck carries `rating: {average, count}` and `imports`; the preview and the import of a
  server deck add `myRating` (1–5 or null) and `imported`. The import route records the caller's import.
- **New error** `shared_deck_not_imported` (403). **Deletion preview:** new count `deckComments`. The #329 content
  kind `deckComment` is registered; four routes join `socialRoutes`, one `notSocial`. **New throttle** `social-rate`
  (100 a day).

## #142 — shared decks (contract 112)

- **New contract `shared-decks/`** with the fixtures `deck-file.json` (the deck file, Go and web) and `merge.json` (import
  and update by card, web). **New routes** `GET|POST /api/shared-decks`, `GET /api/shared-decks/{id}`,
  `POST /api/shared-decks/{id}/import`, `GET /api/shared-decks/{id}/file`, `DELETE /api/shared-decks/{id}`,
  `POST /api/shared-decks/file`, `GET /api/admin/shared-decks`, `PUT /api/admin/shared-decks/settings`,
  `POST /api/admin/shared-decks/{id}/approve`, `DELETE /api/admin/shared-decks/{id}`.
- **Permission key `publishDecks`** shipped (was reserved): gates `POST /api/shared-decks`.
- **New errors** `shared_deck_empty`, `shared_deck_too_large` (422) and `shared_deck_pending` (409). **Deletion
  preview:** new count `sharedDecks`. The #329 content kind `deck` is registered; four routes join `socialRoutes`.
- A deck row may carry the member `shared` (kept in `extra`): the copy of a shared deck.

## #333 — dictionary corrections, suggested by anyone, reviewed by an admin (contract 111)

- **New folder `corrections/`** with `api.json` (answers, kinds, limits, patch shapes) and `rules.json` (the layer,
  the licence): a correction of one field of an entry (reading, meaning, part of speech, measure word, example) for
  the server or a group, reviewed by server admins or the group's group admins, applied on top of the packs (server,
  then group, then the personal overlay) and flagged when a pack update changes the corrected field.
- **New routes:** `POST /api/entries/{id}/corrections`, `GET /api/corrections/mine`, `DELETE /api/corrections/{id}`,
  `GET /api/admin/corrections`, `POST /api/admin/corrections/{id}/decision`, `GET /api/admin/corrections/export`,
  `GET /api/groups/{id}/corrections`, `POST /api/groups/{id}/corrections/{correctionId}/decision`,
  `GET /api/groups/{id}/corrections/export`.
- **Entry answers** (`GET|PUT /api/entries/{id}`): new optional `corrections` and, on a sense group, `corrected` and
  `correctionId`; `POST /api/entries/bases` and `GET /api/lookup` show corrected readings and senses.
- **Safety:** the content kind `correction` is registered; new social budget `suggest` (30 a day). **Audit:**
  `correction_approved`, `correction_rejected`, `correction_reverted`. **Deletion preview:** new count `corrections`.

## #332 — shared mnemonics and notes on entries, for a group or the whole server (contract 110)

- **New folder `shared-notes/`** with `api.json` (answers, limits) and `rules.json` (text, language, the interface
  language first, copy into my note): a note published on an entry to the whole server or one of the author's
  groups, named or anonymous (`author: null` for everyone else), upvotes with visible counts.
- **New routes:** `GET|POST /api/entries/{id}/shared-notes`, `PUT|DELETE /api/shared-notes/{id}`,
  `PUT /api/shared-notes/{id}/vote`.
- **Permission key `shareNotes`** (new): it gates every shared notes route; a denied person's notes are out of reach.
- **Personal notes:** a copied note keeps the shared note's id in the row member `copiedFrom` (`notes/` keeps
  unknown members verbatim).
- **Safety:** the content kind `note` is registered (`safety/rules.json` `kinds`); an anonymous note reports to the
  server administrators only. **Deletion preview:** new count `sharedNotes`. **Offline:** the list joins the service
  worker's API allowlist.

## #322 — the shared reading library: books shared with groups, linked copies, group highlights (contract 109)

- **New folder `library-sharing/`** with `api.json` (answers, limits, the linked source): a library book shared with
  groups; members read it through a linked copy of their own (`source: "shared"`, `sourceId` the original's id),
  whose chapters are the original's; group highlights off by default (the sharer per group, each reader for their
  own).
- **New routes:** `GET|PUT|DELETE /api/library/books/{id}/share`, `GET /api/library/shared`,
  `POST /api/library/shared/{id}/open`, `GET|PUT /api/library/books/{id}/shared-highlights`,
  `DELETE /api/groups/{id}/shared-books/{bookId}`.
- **Permission key `shareTexts`** shipped (was reserved): it gates every route but the group admin's removal, and
  a denied person's copies do not read.
- **Library answers:** a book may now have `source: "shared"`; the list and get leave out a copy that lost its book.
- **Safety:** the content kind `book` is registered (`safety/rules.json` `kinds`). **Deletion preview:** new count
  `libraryShares`.

## #59 — journal sharing: shared entries, comments and peer corrections (contract 108)

- **New folder `journal-sharing/`** with `api.json` (answers, limits, statuses, notice kinds, the push payload): a
  share of one entry with friends and groups, read live; comments with one level of replies; peer corrections in
  the review's annotation shape that the author accepts or dismisses; notices.
- **New routes:** `GET|PUT|DELETE /api/journal/entries/{id}/share`, `GET /api/journal/shared`,
  `GET /api/journal/shared/{id}`, `POST /api/journal/shared/{id}/comments`, `POST /api/journal/shared/{id}/corrections`,
  `PUT /api/journal/shared/{id}/corrections/{commentId}`, `DELETE /api/journal/shared/{id}/comments/{commentId}`,
  `GET /api/journal/shared/notices`, `POST /api/journal/shared/notices/seen`.
- **Permission key `shareJournal`** shipped (was reserved): it gates every route.
- **Safety:** the content kinds `journalShare` and `journalComment` are registered (`safety/rules.json` `kinds`).
- **Push:** a new payload kind `journal` (route `/shared-journal`); **mail:** a new kind `journal_activity`.
- **New error** `entry_changed` (409). **Deletion preview:** new count `journalShares`.

## #236 — friends: studying together on one server (contract 106)

- **New folder `friends/`** with `api.json` (answers, limits, streak cases): friend requests (202 whatever happened),
  friendships, four sharing switches (all off), the shared numbers computed on request (streak, today's goal, this
  week, course), nudges (muted per friend, one unseen per pair) and one shared goal per pair.
- **New routes:** `GET /api/friends`, `PUT /api/friends/sharing`, `GET /api/friends/candidates`,
  `POST /api/friend-requests`, `POST /api/friend-requests/{id}/accept`, `DELETE /api/friend-requests/{id}`,
  `DELETE /api/friends/{userId}`, `PUT /api/friends/{userId}/mute`, `POST /api/friends/{userId}/nudges`,
  `GET /api/friends/nudges`, `POST /api/friends/nudges/{id}/seen`, `PUT|DELETE /api/friends/{userId}/goal`.
- **Permission keys `social` and `directContact`** shipped (were reserved): `social` gates every friends route (its
  server default is the administrator's switch); `directContact` turns on #329's contact rule.
- **New error** `friend_limit` (409). **Deletion preview:** new count `friends`.

## #338 — the server dashboard (contract 105)

- **New route** `GET /api/admin/dashboard?days=30|90` (admin, anonymous 401, others 403, no tokens, `no-store`,
  maintenance `read`): totals only. **New fixture `dashboard/dashboard.json`** with the field list of every part.

## #318 — dictionaries for everyone, a group or one user (contract 104)

- **Scopes** (`yomitan/README.md` "Scopes"): a dictionary is `server`, `group` or `personal`; group and personal
  ones are local packs seen only by their scope (admins included). `GET /api/dictionaries` answers each with `scope`
  (and `groupId`, `groupName`); the entry page's sense groups carry `scope` for a group or personal dictionary.
- **New routes:** `GET|POST /api/account/dictionaries`, `DELETE /api/account/dictionaries/{id}`,
  `GET|POST /api/groups/{id}/dictionaries`, `DELETE /api/groups/{id}/dictionaries/{dictId}`,
  `GET /api/admin/dictionaries/scoped` (metadata only).
- **Permission key `importDictionaries`** shipped (was reserved): gates `POST /api/account/dictionaries`.
- **Quota:** a group or personal dictionary counts towards its installer's total; `GET /api/account/storage` gains
  the category `dictionaries`. **Deletion preview:** new count `dictionaries`.

## #317 — storage quotas, the file browser and orphaned files (contract 103)

- **New fixture `storage/quotas.json`** and README section "Quotas": server, group and user quotas (off by default),
  `GET /api/account/storage`, `GET /api/admin/storage/files`, `GET|POST /api/admin/storage/orphans[/remove]`.
- **New error `quota_exceeded`** (413, with `category`, `usedBytes`, `limitBytes`) on the epub, text import, journal
  photo and profile picture uploads; `uploads/intake.json` gains `shared.quotaExceeded` and each rule's `quota`.
- `health/report.json`: `storage.orphans` gains the code `strays`.
- The storage page no longer shows the scan's `orphans` list (the answer still carries it); the live orphan list
  replaces it.

## #337 — sign-in providers (OpenID Connect) and linked sign-in accounts (contract 102)

- **New fixture `auth/oidc.json`** and README section "Sign-in providers": the three-step flow (start → the
  provider → `GET /api/auth/oidc/callback`'s 303 with `#oidc=<handoff>` or `#oidc-error=<code>` → `POST
  /api/auth/oidc/complete {handoff, binding}`), linked accounts, provider confirmations and the admin routes.
- **New routes:** `POST /api/auth/oidc/{slug}/start`, `GET /api/auth/oidc/callback`, `POST /api/auth/oidc/complete`,
  `GET /api/account/oidc`, `POST /api/account/oidc/{slug}/link`, `POST /api/account/oidc/{slug}/confirm`, `DELETE
  /api/account/oidc/links/{id}`, `GET|POST /api/admin/oidc/providers`, `PUT|DELETE /api/admin/oidc/providers/{id}`.
  None takes an access token or is cached by the service worker.
- **`GET /api/auth/options`** gains `providers: [{slug, name}]`. **`GET /api/auth/me`** gains `hasPassword` (false for
  an account made through a provider; `needsCurrentPassword` is then false too).
- **Re-authentication:** `providerConfirmation` is accepted wherever `passkeyConfirmation` is (it replaces the code
  only for a provider trusted for two-step sign-in); `POST /api/account/password` takes `providerConfirmation`,
  `passkeyConfirmation` and `code` to set an account's first password. `admin-reauth.json` gains `oidcProvider`.
- **Errors:** new `oidc_unavailable`, `oidc_already_linked`, `oidc_subject_taken`, `provider_account_exists`,
  `last_sign_in_method`, `provider_slug_taken`, `provider_has_links`, `oidc_handoff_invalid` (409),
  `oidc_not_linked`, `oidc_wrong_account`, `password_not_set` (403), `invalid_provider`,
  `provider_discovery_failed` (422), `provider_unavailable` (502).
- **Deletion preview:** new count `linkedAccounts`. **Audit:** `oidc_provider_created`, `oidc_provider_updated`,
  `oidc_provider_deleted`, `oidc_linked`, `oidc_unlinked`, `oidc_user_created`, `oidc_sign_in` (detail `provider`).
- **Throttling:** a new named bucket `oidc-start` (20, then one per 3 s per client; per user for confirm).

## #341 — the inactive account policy (contract 101)

- **New contract `inactivity/`**: what counts as activity, the policy and its rules (`policy.json`, replayed by Go and
  the web form), exemptions, the warn / disable / delete timeline with the dates a warning names and accounts that
  cannot be warned (`timeline.json`, replayed by Go), the answers (`inactivity.json`).
- **New routes:** `GET|PUT /api/admin/inactivity`, `POST /api/admin/inactivity/preview`,
  `PUT /api/admin/users/{id}/inactivity-exempt` (administrators; never an access token; never cached).
- **Re-authentication:** saving the policy switched on needs the strong re-authentication of the bulk actions
  (`auth/admin-reauth.json`).
- **Errors:** new `invalid_inactivity_policy` (422, with `rule`).
- **Audit:** new actions `inactive_warned`, `inactive_notified`, `inactive_cleared`, `inactive_disabled`,
  `inactive_deleted` (actor "inactivity policy"), `inactivity_policy_changed`, `inactivity_exempt_set`.
- **Mail:** new kinds `inactive_warning` and `inactive_disabled` (subjects name only the site).
## #315 — user overview (contract 100)

- **New contract `user-overview/`**: numbers only per user (`overview.json`: what each viewer gets per row, the query
  bounds and sort keys, the answers). A server admin sees account, groups, activity, storage and security state; a
  group admin sees only the activity numbers (days since active, reviews in 7 and 30 days) with the username, role
  and join date of the group's active members.
- **New routes:** `GET /api/admin/user-overview`, `GET /api/admin/user-overview/{id}` (server admin, anonymous 401),
  `GET /api/groups/{id}/overview` (group admins; not in the group 404, a member 403). No access tokens, no
  service-worker caching.

## #326 — content security policy and browser headers (contract 99)

- **New folder `headers/`** (README, fixture `policy.json`): the enforced content security policy of the web app
  (scripts and styles only from the server's files; SvelteKit's bootstrap by the hashes of the inline scripts of the
  built `index.html`; the route announcer's style attribute by its hash; `img-src`/`media-src` `'self' blob:`;
  `connect-src 'self'`; no frames; Trusted Types with the policies `svelte-trusted-html`, `default` and `qinqin-inert-parse`), the API's
  policy, and the headers on every response (`nosniff`, `no-referrer`, `DENY`, COOP and CORP `same-origin`,
  `Permissions-Policy`, HSTS when `QINQIN_PUBLIC_URL` is https).
- **Web clients:** no inline script, inline style attribute, `<style>` element, `{@html}` or `innerHTML`; the
  first-paint scripts are `static/boot/*.js`.
- **New route** `POST /api/csp-report` (public, never a token, server-owned; 204; 413 `too_large` over 16 KiB).
## #314 — defaults for new users and groups (contract 98)

- **New contract `defaults/`**: the default profile (`profile.json`), the precedence (`precedence.json`: the user,
  the groups in join order, the server, the app) and what applying writes (`apply.json`: only values with no value,
  or still the value a default wrote; a tombstone is a choice; decks are granted once).
- **New routes:** `GET|PUT /api/admin/defaults`, `POST /api/admin/defaults/apply`, `GET|PUT
  /api/admin/groups/{id}/defaults`, `POST /api/admin/groups/{id}/defaults/apply`, `GET|PUT
  /api/groups/{id}/defaults` and `POST /api/groups/{id}/defaults/apply` (group admins), `GET
  /api/account/default-decks`, `POST /api/account/default-decks/done`. No access tokens, no service-worker caching.
- **Rows a default writes** (`appearance`, `study-setup`, `goals:workspace`) carry the edit time
  1970-01-01T00:00:00Z, so any pushed edit beats them. A client applies the granted decks with the add-to-deck plan
  and marks them done.

## #321 — registration approval queue (contract 97)

- **New registration mode `approval`** (`auth/options.json`, `PATCH /api/admin/settings/auth`): anyone may ask
  for an account; it exists only once an administrator approves it. Re-authentication rank closed < invite <
  approval < open (`auth/admin-reauth.json`).
- **New fixture `auth/registrations.json`:** `POST /api/auth/register` answers `202 {"status":"pending"}` in the
  approval mode (no account, no token; a honeypot field `website`); `POST /api/auth/login` answers `403
  account_pending` to the right password of a waiting sign-up; `GET /api/admin/registrations`, `POST
  /api/admin/registrations/{id}/approve {groupIds?, message?}` (201 `{user, notified}`), `POST
  .../{id}/deny {message?}` (200 `{notified}`). None takes an access token or is cached by the service worker.
- **Errors:** new `account_pending` (403), `queue_full` (503), `invalid_message` (422).
- **Invites (`auth/invites.json`):** every invite expires within 90 days; `expiresInDays: null` is refused (422
  `invalid_invite`). Existing invites without an expiry expire 30 days after the upgrade (migration 082).
- **Throttles:** new `signup`, `signup-all` (metrics label values of `qinqin_auth_throttled_total`).
- **Audit:** new actions `registration_approved`, `registration_denied`, `registration_expired`; new detail key
  `notified`.
- **Mail:** new kinds `registration_waiting` (administrators, at most once an hour, naming nobody),
  `registration_approved`, `registration_denied` (with the administrator's message when given).

## #340 — maintenance mode (contract 96)

- **New contract `maintenance/`**: what every route does while the server is read-only (`routes.json`, generated;
  classes `read`, `write`, `allow`, `sign-in`; a route without a class fails the server's tests), the public status,
  the refusal, the admin answers, the limits and the environment values (`maintenance.json`).
- **New routes:** `GET /api/maintenance` (public), `GET|PUT /api/admin/maintenance` (admin). None takes an access
  token or is cached by the service worker.
- **Every write route** may now answer **503 `maintenance`** (`Retry-After` when an end is set; body member
  `maintenance {active, message, until}`). Clients treat it as transient: keep the queued reviews and lookups and
  send them afterwards. A sign-in that is not an administrator's answers it too, once the password is right.
- **Errors:** new `maintenance` (503), `maintenance_forced` (409).
- **Audit:** new actions `maintenance_started`, `maintenance_updated`, `maintenance_ended` (actor `cli` from the
  command line).
- **Server:** migration 084 (`maintenance_state`, storage group server); `qinqin maintenance on|off|status`;
  `QINQIN_MAINTENANCE`, `QINQIN_MAINTENANCE_MESSAGE`.

## #329 — safety for the social features: block, report, rate limits, moderation (contract 95)

- **New contract `safety/`**: blocking, the interaction rule every social feature applies (`interact.json`, replayed
  by Go), reports and the moderation queues, warnings, hidden content, the social throttles and the steps a later
  social route follows (`README.md`); the fixed lists (`rules.json`) and the answers (`safety.json`).
- **New routes:** `GET|POST /api/safety/blocks`, `DELETE /api/safety/blocks/{userId}`, `POST /api/safety/reports`
  (always 202 `{}`), `GET /api/safety/warnings`, `POST /api/safety/warnings/{id}/seen`, `GET /api/admin/reports`,
  `POST /api/admin/reports/{id}/actions`, `GET /api/groups/{id}/reports`,
  `POST /api/groups/{id}/reports/{reportId}/actions`. None takes an access token or is cached by the service worker.
- **Permission table:** the warning route is `object`; the group routes `group` / `group-admin`.
- **Group permissions:** new reserved key `directContact` (#236 ships it).
- **Changed answers:** the deletion preview gains `blocks` and `warnings`; the personal export's `account.json` gains
  `blocks` and `warnings` (for information, never restored).
- **Audit:** new actions `report_created`, `report_action`; new detail keys `reportId`, `kind`.
- **Throttles:** `social-friend-request`, `social-nudge`, `social-comment`, `social-share`, `social-publish`,
  `social-report` (per user and day; 429 `rate_limited`).

## #320 — announcements to everyone or a group (contract 94)

- **New contract `announcements/`**: the model, who writes and who sees what (`README.md`), the answers
  (`announcements.json`), the audience, time and dismissal rules (`visibility.json`, replayed by Go and the web's
  banner rule) and the body's plain-text format with links (`body.json`).
- **New routes:** `GET /api/announcements`, `POST /api/announcements/{id}/dismiss`, `GET /api/announcements/public`,
  `GET|POST /api/groups/{id}/announcements`, `PATCH|DELETE /api/groups/{id}/announcements/{announcementId}`,
  `GET|POST /api/admin/announcements`, `PATCH|DELETE /api/admin/announcements/{id}`. None takes an access token or is
  cached by the service worker.
- **Permission table:** the dismiss route is `object` (not visible: 404); the group routes are `group` /
  `group-admin`.
- **Errors:** new `announcement_limit` (409); `mail_unavailable` also answers an emailed announcement without a mail
  server.
- **Audit:** new actions `announcement_created`, `announcement_updated`, `announcement_deleted`; new detail key
  `announcementId`.
- **Mail:** new kind `announcement` (subject names only the site).
## #316 — a password policy, bulk password resets and sign everyone out (contract 93)

- **New fixture `auth/password-policy.json`** (README "Password and username policy"): new passwords need at least
  `minLength` characters (12 by default, the administrator may raise it up to 128), a digit, an uppercase and a
  lowercase letter and a special character, not the username and, when the administrator installed a list
  (`QINQIN_COMMON_PASSWORDS_FILE`; none is bundled), not a common password. Go and web decode it; the web shows each
  rule as met before submit (`notCommon` is server-only, and `passwordPolicy.notCommon` is false without a list).
- **Changed answers:** `GET /api/auth/options` gains `passwordPolicy` and `passwordMinLength` is 12;
  `422 weak_password` gains `rules` (every failed rule id); `GET|PATCH /api/admin/settings/auth` gain
  `passwordMinLength`, `passwordMaxAgeDays` and the read-only `commonPasswords {installed, entries}` (lowering them needs re-authentication, `admin-reauth.json`); a sign-in
  past the maximum age answers `password_change_required`.
- **New routes** `POST /api/admin/users/bulk/preview` and `POST /api/admin/users/bulk` (administrators, never an
  access token, never cached offline), fixture `auth/admin-bulk.json`: require a password change at the next
  sign-in and/or sign out every account, a selection or a group's active members (#313), with or without access tokens, with notification mails;
  re-authentication with a passkey confirmation or the password plus the second step. New error code
  `invalid_selection`.
- **Sign everyone else out** with two-step enforcement (`signOutOthers`) now also ends pending sign-ins and reset
  links.

## #319 — permissions per group (contract 92)

- **New contract `group-permissions/`**: the keys and every route each gates (`keys.json`), the rule for several
  groups (`resolve.json`: any deny wins, else any allow, else the server default; server administrators always
  granted; group admins only narrow), the answers (`api.json`).
- **New routes:** `GET /api/account/permissions`, `GET|PUT /api/admin/permissions`, `GET|PUT
  /api/admin/groups/{id}/permissions`, `GET|PUT /api/groups/{id}/permissions` (group admins). No access tokens, no
  service-worker caching.
- **Gated:** `POST /api/library/upload|import` (`uploadTexts`); the AI routes and every AI provider call
  (`aiOwnKey`); `PUT /api/me/interface-language` and a workspace's `interfaceLanguage` (`changeLanguage`); the
  theme choice of the `appearance` row (`changeTheme`: mode, a slot's theme or accent; 403 on the rows API, refused
  alone in a sync push and counted in `dataRefused`; the reading and accessibility settings stay free), and making
  or importing your own themes (`PUT /api/themes/own/{id}`, `POST /api/themes/own/import`).
- **AI status:** new `reason` `permission_denied` (`available: false`) when the caller's groups do not allow AI.
- **Errors:** new `permission_denied` (403, with `permission`).
- **Audit:** new actions `permission_default_changed`, `group_permission_changed`, `group_permission_narrowed`.

## #313 — user groups with group admins (contract 91)

- **New contract `groups/`**: the group and role model (`README.md`), what each role may do (`roles.json`, replayed
  per role against the server), the answers (`groups.json`) and when the server administrator re-authenticates
  (`reauth.json`: granting group admin, allowing new accounts, deleting a group).
- **New routes:** `GET /api/groups`, `POST /api/groups/join/check`, `POST /api/groups/join`, `GET|PATCH
  /api/groups/{id}`, `POST /api/groups/{id}/accept|leave`, `GET|POST /api/groups/{id}/members`, `DELETE
  /api/groups/{id}/members/{userId}`, `GET|POST /api/groups/{id}/invites`, `DELETE
  /api/groups/{id}/invites/{inviteId}`, `GET|POST /api/admin/groups`, `GET|PATCH|DELETE /api/admin/groups/{id}`,
  `PUT|DELETE /api/admin/groups/{id}/members/{userId}`, `GET /api/admin/users/{id}/groups`. None takes an access
  token or is cached by the service worker.
- **Permission table (`auth/permissions.json`):** the reserved owner `group` and access class `group-admin` are now
  used: not in the group answers 404 `not_found`, a plain member on a group-admin route 403 `forbidden`.
- **Invites (`auth/invites.json`):** every invite carries `group` (null, or `{id, name}`); `state` `inactive` also
  marks a group invite whose creator no longer stands; `POST /api/admin/invites` takes `groupId`. Registering with a
  group invite joins the group.
- **Errors:** new `group_name_taken`, `group_locked`, `last_group_admin` (409); `forbidden`'s meaning covers the
  group-admin routes.
- **Deletion preview:** new count `groups`. **Personal backup:** `account.json` `groups` (optional, information
  only, never restored).
- **Audit:** new actions `group_created`, `group_updated`, `group_deleted`, `group_member_added`,
  `group_role_changed`, `group_member_requested`, `group_member_accepted`, `group_member_declined`,
  `group_member_joined`, `group_member_left`, `group_member_removed`, `group_invite_created`,
  `group_invite_revoked`; new detail key `groupId`.
## #311 — your themes: the theme editor (contract 90)

- **`themes/README.md`** "Your themes": up to 32 personal themes per account, each a theme of the theme file whose id
  starts with `own-`; a failing text check (4.5:1) blocks a save, 3:1 checks warn. New fixture **`themes/own-themes.json`**
  (rule `themes/own-themes`): limits, validation, blocking and warnings, import and export ids, CSS-injection cases.
- **New routes** (signed in, own rows only, no access tokens): `GET /api/themes/own`, `PUT` and `DELETE
  /api/themes/own/{id}`, `POST /api/themes/own/import` (nothing stored), `GET /api/themes/own/{id}/export?as=file|pack`.
  New error codes `theme_invalid` (400), `theme_contrast` (422), `theme_limit` (409) (`auth/errors.json`).
- **Theme packs:** an uploaded pack may not use a theme id starting with `own-` (400 `pack_invalid`).
- **`uploads/intake.json`**: the rule `theme` (field `file`, 256 KiB, text, memory, 2 min; `too_large`, `theme_invalid`).
- **Deletion preview**: the field `ownThemes` (`auth/admin-users.json`). **Backup**: `account.json` `ownThemes`
  (optional; a restore replaces your themes, each validated again).
- **Service worker** (`pwa/`): `GET /api/themes/own` is kept per credential.
- Stored data: migration 074 `user_themes` (user data).

## #328 — secrets at rest: token lifetime from the server (contract 89)

- **Personal access tokens (`auth/tokens.json`)**: `expiresInDays` may be absent or `null` on
  `POST /api/account/tokens`; the token then lives the server's default, 90 days unless the operator set
  `QINQIN_TOKEN_DAYS` (owner decision). The longest lifetime is 365 days unless the operator lowered it
  (`QINQIN_TOKEN_MAX_DAYS`); a longer request is `422 invalid_token_request` naming the limit. `GET
  /api/account/tokens` adds `defaultDays` and `maxDays`: offer lifetimes up to `maxDays`, preselect `defaultDays`,
  and flag a live token that expires within 7 days. New case `create_default`.
## #309 — health checks, `qinqin doctor` (contract 87)

- **New folder `health/`** (README, fixture `report.json`): the 21 checks in report order with every code and its level,
  the finding (`check`, `code`, `level`, `params`, `message`, `fix` with `command`, `settings`, `repair`), the modes
  (`full` for the command line, `quick` for the web) and the three safe repairs.
- **New routes** (administrators; anonymous 401, non-admin 403; never a token; never cached offline):
  `GET /api/admin/health` (the quick checks with the request's view, and the repairs running) and `POST
  /api/admin/health/repair` (`checkpoint`, `rebuildPackages`, `reindexSearch`; audited `health_repair`).
- **New error code** `repair_running` (409).
- **New command** `qinqin doctor` (`--json` prints a report of this contract).
- Nothing stored: a report is computed on request.

## #375 — a watch-out line on a grammar point from your own journal corrections (contract 86)

- **New route** `GET /api/journal/watch-out/{pack}/{lesson}?workspace=` (signed in, no access token, owner
  workspace, never cached offline): `{point, items: [{entryId, date, title, annotationId, quote, correction}], more}`,
  the caller's grammar mistakes of the workspace's current entry reviews that introduce one of the point's forms, at
  most 3. Computed on read, nothing stored.
- **New fixture** `journal/watch-out.json`: the forms of a point's title (`minFormRunes` ja 3, zh 2), the match rule
  (introduced, starting where the correction differs, a form two unlinked points claim is nobody's, the longer form
  wins), which annotations take part, and the lenient reads of the answer. Go and web decode it.

## #156 — passkeys (contract 85)

- **New fixture `auth/passkeys.json`** (README "Passkeys"): WebAuthn sign-in, the second step with a passkey,
  register, list, rename, remove, confirmation of sensitive actions and every refusal. One relying party: the host of
  `QINQIN_PUBLIC_URL` (new variable) or of the email settings' public address; user verification always required.
- **New routes:** `POST /api/auth/passkey/{begin,finish}`, `POST /api/auth/login/mfa/passkey/{begin,finish}`
  (public, sign-in throttling); `GET /api/account/passkeys`, `POST /api/account/passkeys/register/{begin,finish}`,
  `PATCH|DELETE /api/account/passkeys/{id}`, `POST /api/account/passkeys/confirm/{begin,finish}` (full session, never
  a token, own rows only). None is cached offline.
- **Changed answers:** `GET /api/auth/options` gains `passkeys`; `me.mfa` and `AdminUser.mfa` gain `passkeys`; the
  deletion preview gains `passkeys`; `mfa_required.methods` may contain `passkey`; `recoveryCodesLeft` also counts
  for an account with only passkeys. `POST /api/account/tokens`, `DELETE /api/account/mfa/totp`,
  `POST /api/account/mfa/recovery-codes`, `POST /api/account/mfa/totp/setup` and `DELETE /api/account` accept
  `passkeyConfirmation` (on token creation it stands for the password and #325's second-factor code). An account whose
  second step is a passkey must give a recovery code (or a confirmation) where an authenticator code was asked.
- **New error codes:** `passkeys_unavailable`, `passkey_origin_mismatch`, `passkey_expired` (409), `passkey_invalid`
  (401), `passkey_rejected`, `confirmation_invalid` (403), `passkey_exists`, `passkey_limit` (409),
  `invalid_passkey_name` (422). Audit actions `passkey_added`, `passkey_renamed`, `passkey_removed`,
  `passkey_clone_warning`; detail keys `passkeyId`, `passkeys`.
- **Stored:** migration 073 (`passkeys`, `passkey_handles`): deleted with the account, never exported.

## #325 — accounts and sessions review (contract 82)

- **Email addresses belong to whoever proves them** (`auth/README.md`, migration 076): only verified addresses are
  unique. `POST /api/auth/register` and `PUT /api/account/email` no longer answer `409 email_taken`; an address
  another account uses is stored unverified, like a free one. `POST /api/account/email/verify` answers `409
  email_taken` when another account verified the address first. Reset links and sign-in codes go to the verified
  holder only. Administrators still get `email_taken` (`errors.json` meaning updated).
- **`POST /api/account/tokens` takes `code`**: a user with an authenticator also sends a current or recovery code
  (`403 code_invalid`); `tokens.json` gains the case `code_invalid`.
- **Sessions end 365 days after sign-in** however often they are used (a 401 `unauthorized` like an idle session).
- **Containment also ends sign-ins under way**: a password change or reset, an MFA reset, disabling and every sign-out
  of all sessions delete the user's pending second-step and emailed sign-in challenges (`401 challenge_expired`).
- **Audit**: new action `recovery_codes_regenerated` (no detail).

## #373 — more from OpenJLPT: word sentences, grammar tags, short meanings (contract 81)

- **Sense display (`senses/`)**: a new class **`short`**. A sense tagged `short` (a `glosses-json` dictionary's line)
  gives a short unit, shown before every other unit; when an entry has one, every other unit is `folded` (cards and
  the lookup popup show the short meaning with the rest behind "more"; the entry page shows all). The one gloss of
  server lists is the short one; `GET /api/search` hits and AI example requests skip only folded sensitive units. The
  `short` tag is never a chip; the popup ignores it on a dictionary the workspace hides. New cases in
  `senses/display.json`.
- **New dictionary format `glosses-json`** (`glosses.json` `{"entries": [{"word", "reading", "glosses"}]}`): each line
  is one sense tagged `short` and `reading:<reading>` on the word entry with that form and reading; it never makes an
  entry (unknown words are skipped and counted); seeding imports it after the other dictionaries. Pack
  `ja-glosses-openjlpt` (Waller's glosses via OpenJLPT, CC BY-SA 4.0).
- **Sentences packs**: a word group may carry `reading` (resolved by form and reading); a sentence's credit may be
  its `id` alone (`tid` optional; a `tby` still needs its `tid`), shown "Tatoeba #<id>". A Tatoeba sentence two packs
  give one entry is listed once by `GET /api/entries/{id}` and the eligibility rule (the copy with an owner, else the
  first, in the first copy's place). Pack `ja-sentences-openjlpt` (13,714 Tatoeba sentences via OpenJLPT).
- **Grammar**: a lesson may carry `tags` (0–10 ids `^[a-z]+(-[a-z]+)*$`, at most 40 characters). `GET /api/grammar`
  summaries carry `tags` when the point has any: the lesson's own, then those of the installed lessons of other packs
  teaching the same point (`sameAs`, either direction); `GET /api/grammar/{pack}/{lesson}` adds `tags` (always an
  array, the same rule; the lesson's own stay in `lesson.tags`). Go: `grammar.PointTags` (for #375).
- **Translation prompts (`translation/`)**: of the rows of one Tatoeba id, the prompt takes one row whole, the one
  naming its owner and its translation's id first (it took the smallest value of each column, which could pair one
  copy's English text with the other copy's credit).
- No new route, no stored-data change, no migration.

## #233 — off-site backups (contract 80)

- **New folder `offsite-backup/`** (README, fixture `offsite-backup.json`): scheduled whole-server backups encrypted with
  age to a key only the administrator's passphrase opens, stored on S3-compatible storage, a WebDAV folder or
  `QINQIN_BACKUP_LOCAL_DIR`; object names and retention (the newest `keep`, default 7); the schedule; the run log and its
  error codes; the restore test; `qinqin backup-decrypt`.
- **New routes** (administrators; anonymous 401, non-admin 403; never a token; never cached offline):
  `GET`/`PUT /api/admin/offsite-backup` (PUT re-authenticates), `POST /api/admin/offsite-backup/key` (re-authenticates),
  `POST /api/admin/offsite-backup/run`, `POST /api/admin/offsite-backup/restore-test` (202 each, one a minute).
- **New error codes**: `invalid_offsite_setting` (with `field`), `secret_required`, `secret_reentry_required`,
  `local_dir_unavailable`, `key_required`, `passphrase_invalid`, `offsite_not_ready` (with `reason`); `backup_running` and
  `secret_unavailable` cover off-site backups too. `auth/admin-reauth.json` lists the two re-authenticated actions.
- **Audit actions** `offsite_backup_configured`, `offsite_backup_key_created`, `offsite_backup_started`,
  `offsite_backup_restore_tested`. **Mail kind** `offsite_failed`.
- Stored data: migration 071 (`offsite_backup_settings`, `offsite_backup_runs`); server tables, in the server backup,
  never in a personal export.

## #153 + #155 — apply an update from Settings (contract 79)

- **New folder `updates/`** (README, fixture `apply.json`): the deployment providers (`manual` by default,
  `portainer`, `watchtower`, `agent`), configured only through the environment or files, never shown (an
  administrator sees `{kind, configured, problem?, allowPrivate}`); the outbound rules; the image tag
  (`QINQIN_IMAGE`) and its pinning; the apply sequence; the attempt log (migration 072, newest 50 kept); the host
  agent's `request.json` and `status.json`; the reseed after an update.
- **New routes** (administrators; anonymous 401, non-admin 403; never a token; never cached offline):
  `GET /api/admin/update/apply`, `POST /api/admin/update/apply` (re-authentication; 202), `POST
  /api/admin/update/provider/test` (asks the provider for nothing), `POST /api/admin/update/seed` (202).
- **New error codes**: `confirm_required` (422), `update_unavailable` (409, `reason`), `update_running` (409),
  `backup_required` (409, `backup`), `provider_failed` (502, `reason`, `attemptId`), `nothing_to_seed` (409),
  `seed_running` (409).
- **Audit**: new actions `update_requested`, `update_failed`, `update_completed`, `packs_reseeded`; the detail
  vocabulary gains `provider`, `backupSkipped`, `reason` and `db`; `server_backup_created` now carries `db`.
- **The release check is off** on a fresh instance and after the upgrade, unless an administrator had switched it
  on themselves (`GET /api/admin/update` answers `check.state: "disabled"` until then).

## #234 — reading settings (contract 78)

- **`themes/appearance.json`**: the `appearance` row gains the reading settings `latinFont` (`default`, `legible`,
  `dyslexic`), `uiSize` (100, 115, 130, 150) and `studySize` (100–200), snapped to the nearest; `lineSpacing`,
  `letterSpacing`, `wordSpacing`, `contrast` (`system`, `standard`, `high`) and `readingRuler`, each parsed on its own
  (defaults, adjustments, parse, write cases). **Resolve** takes the device's contrast preference (`prefersMore`):
  `high`, or `system` on a device that prefers more contrast, paints the high-contrast theme of the slot's scheme.
- **`themes/themes-api.json`**: the built-in `qinqin` pack gains `qinqin-contrast-light` and `qinqin-contrast-dark`
  (every text colour and accent at 7:1).
- **`fonts/`**: `faces.json` takes the faces `legible` and `dyslexic` with the new script `Latn` (only together;
  otherwise `bad-script`; `faces-valid.json`, `faces-invalid.json`); `GET /api/fonts` orders them after `kai` and `Latn`
  after `Jpan`. Whole-file packs: each slice one upstream WOFF2 unchanged. The packs `atkinson-hyperlegible` and
  `opendyslexic` are committed and installed by `qinqin serve` when absent.

## #323 — the permission table and the authorization matrix (contract 77)

- **New fixture `auth/permissions.json`** (rule `auth/permissions`, `auth/README.md` "The permission table"):
  GENERATED from the route table; every route with `access`, `allow`, `token` and the new `owner` (server, self,
  object, workspace, ticket, shared, admin). Decoded by Go (`permissions_test.go`, `authz_matrix_test.go`) and by
  `scripts/gen-api-docs.mjs` (the Owner column of `docs/wiki/API-Routes.md`).
- **Rule written down:** another user's object or workspace answers 404, never 403.
- **Changed answer:** `POST /api/events/batch` counts an event whose id belongs to another user's event as
  `accepted`, not as a duplicate (the answer no longer confirms the id); the other user's event is untouched.
- Reserved values for groups (#313): `owner` `group`, `access` `group-admin`.

## #372 — the browser add-on's toolbar panel (contract 76)

- **`addon/README.md`**: a section "The stored state and the toolbar panel": the `enabled` item in the add-on's
  `storage.local` (only `false` is off), the panel's reads and writes, the dimmed toolbar icon, and the content
  script's rule (it looks up only while set up **and** switched on; switching off closes an open popup).
- **`addon/messages.json`** `pageSettings`: the background's message gains `enabled` (boolean). A message without it
  reads as on (an older background); a non-boolean `enabled` is invalid. New valid and invalid cases.
- No route, no stored server data, no migration.

## #230 — character origins on entries (contract 75)

- **New pack type `origins`** (format `origins-jsonl`, registry `origin_packs`, one language, uploadable, no data
  package): `packages/pack-types.json` gains its row (last, so no type moved). Migration 069.
- **New route** `GET /api/entries/{id}/origin` (signed in, no tokens): `{"origin": null}` or the origin of a
  one-character entry — the headword's record, else a variant's (`char` names it), the entry language's packs first;
  components with the `entryId` of their character entry; `source {packId, name, language, license, section}`.
  New fixture `origins/answer.json` (rule `origins/answer`): answers, the lenient decode, and the Wiktionary section of
  a pack language (`zh` Chinese, `ja` Japanese, `ko` Korean, `vi` Vietnamese, else Translingual).
- **New route** `GET /api/origin-packs` (public, no tokens): the installed packs with their notice (Sources page).
- Not kept by the service worker (offline: no origin shown). No user data.

## #324 — the shared upload intake (contract 74)

- **New contract folder `uploads/`** with the fixture `uploads/intake.json` (rule `uploads/intake`): one intake for
  every upload route (`POST /api/admin/packs`, `/api/admin/dictionaries`, `/api/library/upload`,
  `/api/library/import`, `/api/account/avatar`, `/api/journal/photos`, `/api/account/restore`): the caps enforced
  while reading, the content types sniffed from the first 512 bytes (never the name or the client's `Content-Type`),
  the form fields (at most 16 parts, 8 KiB each), the deadlines (60 s without a byte; 2, 5 or 30 minutes in total),
  and the archive rules every zip passes (entries, sizes, a 200:1 ratio, overlapping members, unsafe names,
  duplicates ignoring case and file/folder clashes, links and special files, encryption, methods).
- **New error code** `upload_timeout` (408, `auth/errors.json`).
- **Changed answers**: a file whose first bytes are not a type the route accepts is refused before the rest is read,
  so it gets the route's type code instead of its size code (a 21 MiB text sent as an epub is 422
  `epub_unreadable`, not 413); `POST /api/account/restore` answers a body that is not a zip at once with 422
  `backup_invalid` (it was a token whose stage then turned invalid); the text import refuses a name and a content
  that disagree (a `.epub` that is not a zip, a zip named `.txt`, a PDF, a pasted zip) with 415
  `import_unsupported`; zips that break an archive rule are `pack_invalid`, `epub_unreadable`, `backup_invalid` or
  `backup_too_large` with `archive refused (<reason>)` in the message.
- Book titles and authors never keep bidi marks, overrides or isolates, and a file name is display metadata only.
## #310 — storage overview (contract 73)

- **New folder `storage/`** (README, fixture `storage.json`): the twelve categories of the data directory, the
  database's table groups (`userData`, `packContent`, `searchIndex`, `server`, `free`, `other`), what a user's and a
  pack's numbers hold (database shares are estimates by row share), the largest items (category, owner and size only),
  orphans, the scan's phases and the 10-minute freshness.
- **New routes** (administrators; anonymous 401, non-admin 403; never a token; never cached offline):
  `GET /api/admin/storage`, `POST /api/admin/storage/refresh`, `GET /api/admin/storage/users?offset=&limit=`,
  `DELETE /api/admin/storage/users/{id}/ai-audio` (audited `ai_audio_cleared`), `POST
  /api/admin/storage/backups/prune` (audited `safety_exports_pruned`: every safety export but each user's newest).
- The audit detail vocabulary gains `bytes`.
- Nothing stored: the report is kept in the server's memory.

## #150 — vertical text (contract 72)

- **New fixture `reader/vertical.json`** (rule `reader/vertical`): when an epub declares Japanese vertical text (spine
  `page-progression-direction="rtl"`, or `writing-mode: vertical-rl` on a chapter's root), which direction a book is
  shown in, the upright (縦中横) digit runs, and the parse of the per-book choice.
- **Chapters** (`GET /api/library/books/{id}/chapters/{n}`) may carry `vertical: true` (every chapter of a declaring
  epub); a missing key is false.
- **Workspace settings**: the `reader` object gains `writingModes` (`{ "<bookId>": "horizontal" | "vertical" }`,
  at most 500, written one key at a time by merge patch).

## #202 — Wiktionary converter and the character-origin record (contract 71)

- **New contract folder `origins/`** with the fixtures `origins.json` (rule `origins/record`: one line of an origins
  pack's `origins.jsonl` — `char`, `kind` of eight, optional `components [{char, role, gloss?}]`, `text`; limits;
  the Wiktionary page link a client shows with every origin) and `convert.json` (rule `origins/convert`: how
  `server/tools/wiktionary` turns a kaikki.org extract line into a record).
- **Pack type `origins`, format `origins-jsonl`** are named by the contract; #230 registers them. The generated pack
  `han-origins-wiktionary` is absent until the owner pins the kaikki.org Chinese extract and runs the tool.
- The tool also converts any pinned extract to a dictionary pack in the existing `json` format (not bundled).
- No route, no stored data, no client behaviour yet: Go `internal/origins` reads and writes the record, web
  `lib/origins/origin.ts` decodes it.

## #308 — search own content (contract 70)

- Renumbered on merge: built as 68; #70 took 68 and #307 69.
- **New contract folder `search/`** with the fixtures `search/passages.json` (rule `search/passages`: the query rule,
  the term rule, the snippet, highlights, hits and place of a piece, the limits) and `search/results.json` (rule
  `search/results`: answers, the links a client makes of them, a snippet cut at its highlights).
- **New route** `GET /api/search/own?workspace=&q=&source=&limit=&offset=`: the caller's own journal entries, books,
  notes and own sentences matching the query and its dictionary expansion (kana, pinyin, inflected Japanese);
  signed-in users, never a token; 404 `workspace_not_found`, 400 `bad_request`. Never cached.
- **Deletion preview**: the field `searchIndex` (the indexed pieces of the account).
- Stored data: migration 065 (`search_docs`, the FTS5 table `search_fts`, the queue `search_dirty`, triggers on
  `journal_entries`, `library_books`, `keyed_rows` and `sentences`); derived, never in a personal export, deleted with
  the account and the workspace.

## #307 — translation exercises (contract 69)

- **New folder `translation/`** (README, fixture `translation.json`, rule `translation/translation`): prompt keys
  (`tatoeba:<id>`, `course:<pack>:<unit>:<line>`, `ai:d<16 hex>`), what an answer accepts (one line, 1 to 500 code
  points), how the server stores the model's translations (one line, at most 400 code points, mostly in the studied
  language's script, at most 3) and AI prompts (at most 5 of 200), the grade of an exercise (1 with a mistake, else
  3), its drill event, the translation drill's candidates and a client's lenient read of an exercise.
- **New routes** under `/api/translation/` (signed-in users, `?workspace=`, never a token, never cached offline):
  `GET prompts?source=tatoeba|course`, `GET`/`POST prompts/ai`, `GET`/`POST exercises`, `GET`/`DELETE
  exercises/{id}`, and the follow-up routes of #298 on `exercises/{id}` (`GET followups`, `POST followups/ask`, `PUT
  followups/marks`).
- **`drills/drills.json`**: `translation` joins the `registry` (Go `drills.IDs`, web `DRILL_IDS`);
  **`events/activity.json`**: the `drill.translation` count rule (feature `practice`).
- **`journal/followups.json`**: the source `exercise` (a whole-review thread is allowed), an `ask` and a `reads` case.
- `FollowUpRequest` sends an exercise's prompt; nothing else of the learner leaves the server.
- **Deletion preview**: the field `translationExercises` (`auth/admin-users.json`).
- Stored data: migration 067 `translation_exercises`, `translation_prompt_drafts`, and `journal_followups` accepts
  the source `exercise`. A personal backup carries `journal:exercise:<id>` and `journal:followups:exercise:<id>`;
  drafts are never backed up. Deleted with the workspace and the account.

## #70 — handwriting lookup (contract 68)

- **New contract folder `handwriting/`** with the fixtures `shapes.json` (rule `handwriting/shapes`: a character's
  medians as a shape string, 6 points per stroke, 64 steps, base64url), `route.json` (rule `handwriting/route`: which
  characters and shapes a language gets) and `match.json` (rule `handwriting/match`: the order-free matcher's
  constants and drawn cases).
- **New route** `GET /api/stroke-shapes?language=` (public, no tokens): the shapes of every character of the
  installed strokes packs that list the language, the shape `GET /hanzi/` would serve for it; gzip, weak ETag,
  revalidated each visit; not cached by the service worker.
- Web: `/search/draw` (draw a character to find it) and the dictation card's **Write** button.

## #301 — AI voices (contract 67)

- **New contract folder `audio/`** with the fixture `audio/ai-voice.json` (rule `audio/ai-voice`): the voice order of a
  play (a recording, then an AI voice when switched on, online and not cooling down, then the device voice), the cache
  key of a generated clip (sha256 over a prefix, language, provider, model, voice, speed and the NFC-trimmed text), the
  limits (200 MB per user, 300 code points, 8 MiB per clip, 200 speech calls an hour, 60 s cool-down), the
  least-recently-used eviction and the workspace setting `aiVoice {enabled, provider, model, voice, speed}`.
- **New routes** `POST /api/ai/speech` (the audio of a text: cached or made with the caller's key), `GET
  /api/ai/speech` (`{bytes, clips, capBytes}`), `DELETE /api/ai/speech` (204); signed-in users, never a token.
- **`GET /api/ai/providers`**: a provider may carry `speech {defaultModel, models, defaultVoice, voices}` (OpenAI and
  Google Gemini).
- **New error code** `no_speech` (409, `auth/errors.json`).
- **Deletion preview**: the field `aiAudio` (the clips of the account).
- **`settings/workspace-settings.json`**: the key `aiVoice` and a merge case (one member at a time).
- Stored data: migration 064 `ai_speech_clips` (no text), files under `<data>/ai-speech/<user>/`; never in a personal
  export or a server backup, deleted with the account.

## #141 — card export as CSV and Anki (contract 66)

- **New folder `export/`** (README, fixture `cards.json`, rule `export/cards`): `POST /api/export/cards` (a session;
  the caller's own live cards of one of the caller's workspaces, 1 to 50,000, body at most 8 MiB, 10 at once then 30
  per hour) issues a 60 s single-use ticket; `GET /api/export/cards/{ticket}` streams a CSV (one row per card of every
  kind, the 21 `columns`) or an Anki `.apkg` (collection schema 11: vocab and reverse of one entry as one note with
  two templates, cloze cards as cloze notes, the other kinds CSV only, counted as `csvOnly`). With `scheduling` the
  client sends each reviewed card's schedule (the server has no FSRS) and the package carries the revlog of the
  counted reviews.
- **Licensing rule**: meanings only from dictionaries that are not local (never a Yomitan file's senses or the
  readings of a headword it made); every row and note names its sources; no media.
- **New error codes** (`auth/errors.json`): `export_no_cards`, `export_no_anki_cards`, `export_too_large` (422);
  `export_running` also covers a running card export.

## #69 — import your own text (contract 65)

- **New route `POST /api/library/import`** (`library/README.md` "Importing your own text"; never with an access token):
  paste, a text, epub or subtitle file (SRT, VTT, ASS/SSA) or a web page fetched through the network guard, previewed
  (`preview=1`: title, languages, format, encoding, chapters) or stored as a library book (`source` `paste`, `file`,
  `subtitles`, `upload`, `web`; `sourceUrl` for a page).
- **New fixture `library/import.json`** (rule `library-import`): limits, extensions, sources, chapter headings and
  cuts, subtitles, the language rule, encoding detection, titles, the route's error codes.
- **New error codes** (`auth/errors.json`): `import_unsupported` (415), `import_encoding` (422), `import_empty` (422),
  `url_blocked` (422), `fetch_failed` (502); `import_busy` also covers a page fetch.
- **New setting** `QINQIN_IMPORT_ALLOW_PRIVATE` (server environment): page fetches from private addresses.

## #232 — read aloud in the reader (contract 64)

- **New fixture `reader/read-aloud.json`** (rule `reader/read-aloud`; reader README "Read aloud"): the utterances of a
  paragraph (the saved-sentence rule, trimmed, unspeakable pieces dropped, 300 code points at most, cut at a pause
  mark), the range read (the paragraph in view to the chapter's end, or a selection clipped), the shadowing turn
  (`clamp(round(1.5 × spoken ms), 1000, 60000)`) and the workspace setting `readAloud {rate, shadowing}`.
- **`settings/workspace-settings.json`**: the key `readAloud` and a merge case (one member at a time).
- **`shortcuts/shortcuts.json`**: four reader shortcuts `reader.aloud` (P), `reader.aloud.stop` (S),
  `reader.aloud.previous` (`,`), `reader.aloud.next` (`.`), and two remap cases.
- No route, no stored row: the setting travels in the workspace settings.

## #229 — dictation cards (contract 63)

- **New card kind `dictation`** (`cards/README.md` "Dictation"; last in kind order, opt-in per deck after `reverse`,
  `cloze` and `listening`): the front plays the word and shows its meaning, the learner types it; EXP 10, never
  mastery; buries and is buried as an opt-in kind. `study/rows.json`, `card-ids.json`, `burying.json`,
  `deck-session.json`, `languages/profiles.json` (every language's `cardKinds`), `study/setup.json` (`unchecked`),
  `scheduler/xp.json`, `decks/char-mastery.json`, `backup/study-rows.json`.
- **`POST /api/study/eligibility`** answers `dictation` for a `word` entry with a gloss (`eligibility.json`).
- **New fixture `cards/dictation.json`** (rule `cards/dictation`): normalising a typed answer, the verdict (right,
  reading, wrong, empty) and its grade, the character marks, replays as hints (3 free by default), the card result,
  the `dictation` setting, the hint entry of a kana word, the slow rates (0.75).
- **`hints.json`**: `dictation` defaults (reading `hint`, picture `never`, romanisation `hint`); `written` is not
  applicable on dictation (it is the answer).
- **Workspace setting `dictation`** `{slow, freeReplays}` (`settings/README.md`, `workspace-settings.json` `keys`).
- **`shortcuts/`**: `study.play` is a `field: "alt"` shortcut (Alt+P replays from a text field).

## #76 — focus sessions from weak characters and leeches (contract 62)

- **New fixture `study/focus.json`** (rule `study/focus`; study README "Focus sessions"): the weak characters (the
  map's strength below 80, weakest first, tie by code point) and what a focus session plans: reviewed, not suspended,
  not buried cards of the chosen card types from every deck; for `weak` the weakest card of each word that contains a
  weak character (one card per word), for `leeches` the leeches (#66), weakest first; the first `size` (10, 20, 50,
  100; leeches also all), shuffled with the session seed. The answers are ordinary `review` events. No route, row or
  event change: the server stores nothing new.

## #135 — listening cards; unknown card kinds are skipped, never refused (contract 61)

- **New card kind `listening`** (`cards/README.md` "Listening"; last in kind order, opt-in per deck after `reverse` and
  `cloze`): the front plays the word, the learner recalls its meaning, self-graded; EXP 10, never mastery; buries and
  is buried as an opt-in kind. `study/rows.json`, `card-ids.json`, `burying.json`, `deck-session.json`,
  `languages/profiles.json` (every language's `cardKinds`), `study/setup.json` (`unchecked`), `scheduler/xp.json`,
  `decks/char-mastery.json`, `backup/study-rows.json`.
- **`POST /api/study/eligibility`** answers `listening` for a `word` entry with a gloss (`eligibility.json`).
- **New hint kind `written`** (`hints.json`): the written form, a hint only on listening cards (default `hint`; reading
  `hint`, picture `never` there); stored in the workspace setting `hints` like reading and picture.
- **New route `GET /api/entries/{id}/homophones`** and fixture `cards/listening.json` (rule `cards/listening`): the
  words that sound the same (sound keys), what the device voice says and what the front can play.
- **Foreign kinds** (`cards/README.md` "Unknown card kinds"): a kind token (`^[a-z][a-z0-9-]{0,31}$`) that is not a
  known kind. The server stores, pulls, backs up and restores such a card verbatim instead of refusing the push (400)
  or failing the export; `skipKinds` and `cardTypes` may hold foreign kinds after the known ones.
- **`study/rows.json`**: the "unknown kind" case is now valid (`foreign: true`); new cases for kind tokens, foreign
  kinds in `skipKinds` and `cardTypes`, and known kinds outside a list's kinds.
- **`sync/unreadable-rows.json`**: a card of a foreign kind is protected but not counted (`expect.foreign`); a vocab
  card and deck settings naming a foreign kind are readable and write it back unchanged (`expect.kept`).
- **`backup/study-rows.json`**: the codec carries foreign kinds (the `bogus` skip kind is now kept; a kind that is
  not a kind token stays `unreadable`).

## #66 — leeches: the per-user policy, the leech mark, the Leeches filter (contract 60)

- **New fixture `study/leeches.json`** (rule `study/leeches`; study README "Leeches"): the learner's policy in the
  user-global keyed row `leech-policy` `{"version": 1, "threshold": 2-99, "action": "tag" | "suspend" | "off"}` (no row
  or a bad one: 8 and `tag`; an unknown action reads as `tag`; unknown members kept on write); the client member
  `extra.leech = {at, lapses}` of a card row (the rule acted at that many lapses; never shown); when the rule acts (at
  the threshold without a mark or with a mark older than the card's reset, then every `ceil(threshold / 2)` further
  lapses); what acting writes (the tag `leech`, the mark, with `suspend` a suspension of reason `leech` unless already
  suspended); what counts as a leech (tagged `leech` or suspended for `leech`). Lapses are `card-browser.json`'s:
  practice answers (#303) never count. The server stores the member and the row verbatim (no route change).
- **`study/card-browser.json`**: the filter query gains `leech=1` (the Leeches filter), written after `lapses`; every
  parsed query has `leech` (false without it).
- **`study/canonical.json`**: merged duplicates take the leech mark with more lapses (equal: the later one).
- **`keyed/families.json`**: new user-global family `leech-policy`.

## #162 — multiple daily goals per workspace (contract 59)

- **`goals:workspace` gains the member `others`** (`goals/README.md` "Other goals"): up to 5 goals per workspace on
  a day, the primary goal (`history`, unchanged) plus goal slots `{id, history}` with the same history rules. The
  row stays `version: 1`: a client that knows only the primary keeps showing it, its streak and flowers, and
  writes `others` back verbatim (unknown top-level keys were always kept). Nothing is migrated.
- **New fixture `goals/goal-others.json`** (rule `goals/goal-others`): reading the slots (unreadable ones kept in
  place), the goals of a day, and the edits `add`, `set`, `remove` (removing the primary promotes the first other
  goal) and `makePrimary` (a swap from today), with the refusals `full`, `duplicate` and `unknown`; 100 entries
  per slot, 20 slots.
- The primary goal alone drives the ring, the goal streak, the heatmap flower and the weekly summary's goal line
  (owner, option C); other goals have no streak. Stats → Week adds one line per other goal.
- No route, no server code: the row is a keyed row and travels through sync, backup, restore and account delete
  verbatim (pinned by `server/internal/backup/goals_test.go`).

## #305 — card browser: tags, reset, the filter query, saved filters (contract 58)

- **New fixture `study/card-browser.json`** (rule `study/card-browser`; study README "Card browser"): card tags as the
  client member `extra.tags` (one word each, 1–40 characters, case-insensitive, at most 20); the reset mark
  `extra.reset = {at}` (the card's reviews up to `at` stop counting for it: new again; EXP, streaks and the heatmap
  keep them); lapses (Again after a card's first review; #66 counts the same); the filter query of the browser's
  address and of saved filters (parameters, canonical form, matching, sorting); the saved filters row. The server
  stores both members verbatim (no typed member, no route change for them).
- **`study/canonical.json`**: merged duplicates take the union of the tags and the latest reset.
- **`keyed/families.json`**: new workspace family `card-filters` (saved card filters).
- **`POST /api/entries/bases`** (`decks/README.md`): optional `"with": ["glosses", "levels"]` adds `glosses` and
  `levels` to every row; without it nothing changes, unknown names are ignored.

## #303 — review ahead and cram: practice events (contract 57)

- **New event type `practice`** (`events/README.md`, Event types and Payloads): an answer in a review-ahead or cram
  session, `{cardId, mode, grade, session: "ahead" | "cram", meta?, replaces?}`. No scheduler reads it; a client
  that knows only `review` ignores it (its parser reads `type: "review"` only). "Count these as real reviews" (off by
  default) writes ordinary `review` events instead.
- **New fixture `study/practice.json`** (rule `study/practice`; `study/README.md` "Practice sessions"): parsing and
  writing a practice answer, reviews and practice answers read apart, what review ahead and cram plan (suspended
  cards never), EXP (5 + the grade bonus per answer, no daily bonus of its own) and the streak.
- **`events/activity.json`**: a new core rule `practice` (count, feature `flashcards`): `GET /api/stats/activity`
  lists one more source and scores practice answers in cells of their own; replaced practice answers count nothing.
- **`events/review-replace.json`**: a link needs both events to be of the same type (two new cases); `practice`
  answers follow the rule among themselves.
- **`backup/remap.json`**: a `practice` event's `cardId` follows its card on restore like a review's.

## #304 — review forecast (contract 56)

- **New fixture `stats/forecast.json`** (rule `stats/forecast`; `stats/README.md` "The review forecast"): the reviews
  due on each learner day of the next 7, 30 or 90 days by word state (learning, young, mature), plus the new cards
  the daily limits admit day by day. A card counts on the learner day of its due instant (before today: today, and
  overdue; buried today: tomorrow), vacation dates hold nothing (their cards move to the next date), suspended cards
  are left out, new cards follow `admit()` of `scheduler/daily-limits` from what earlier days left. Derived, never
  stored; in-app only (no route, no server code).
- **Widget id `review-forecast`** (Stats, requires flashcards) joins the web registry list in
  `settings/core-rows.json`; it is not in the default Home layout.

## #306 — Keyboard shortcuts: the registry, the keyed row `shortcuts` (contract 55)

- **New folder `shortcuts/`** (`shortcuts.json`; web `lib/shortcuts/*.contract.test.ts`): the registry of every
  keyboard shortcut (id, scope, default keys, fixed widget conventions, the hint's Alt-in-a-text-field rule), the
  scopes active together, the written form of a key and how a key press becomes it (Shift exact for letters only,
  Alt by the physical key, no Ctrl or Meta, IME compositions never), the reserved keys, matching, and the learner's
  own keys: the user-global keyed row `shortcuts` `{"version": 1, "keys": {"<id>": "<key>"}}`, how it resolves (the
  learner's key wins over another shortcut's default) and when a remap is refused (`unknown`, `fixed`, `invalid`,
  `reserved`, `clash` naming the other shortcut).
- **Suspend (#302, contract 54) is a shortcut:** `study.suspend`, scope `study`, default `S`, remappable.
- **`keyed/families.json`:** the family `shortcuts` (user-global). No new route: the row syncs, backs up, restores
  and goes with the account like every keyed row.

## #302 — suspended cards (contract 54)

- **New fixture `study/suspend.json`** (rule `study/suspend`; README "Suspended cards"): a card is suspended by the
  client member `extra.suspended = {at, reason}` of its typed row (`reason` `manual` or `leech`, #66; other strings
  kept). How it is read, how a card write keeps or drops it, what every planner leaves out (never due, never new,
  never a companion source, no level item), and resuming from the kept review history. The server stores it
  verbatim (no typed member, no route change); an older client keeps it on its card writes.
- **`study/rows.json`** and **`backup/study-rows.json`**: a card with `extra.suspended` (decoded strictly, carried
  through push, pull, backup and restore).
- **`study/canonical.json`**: a merged card is suspended when the survivor or a duplicate is.
- **`decks/deck-stats.json`**: deck numbers gain `suspended` (the scope's suspended cards); due, new and retention
  leave suspended cards out.

## #58 — Browser add-on: token scope, CORS for the add-on's origins, routes and frame messages (contract 53)

- **New folder `addon/`**: the add-on signs in with a `write` personal access token without a workspace limit and
  calls only the routes in `routes.json` (each already takes a token; no token rule changed). `origins.json`: the
  syntax of `QINQIN_EXTENSION_ORIGINS` (unset: the add-on's Chromium origin; `none`; a list of exact
  `chrome-extension://` and `moz-extension://` origins; anything else refuses to start). `cors.json`: CORS headers only
  for an allowed origin on a token route (preflight 204, `Vary: Origin`, never credentials). `messages.json`: the
  `postMessage` shapes between the content script and the add-on's frame; only the hovered sentence crosses.
- **`GET /api/lookup` and every other token route** now answer an allowed add-on origin with
  `Access-Control-Allow-Origin`; nothing changes for requests without an `Origin` or from web pages.
- **Review fixes** (`addon/README.md` "The frame key", "What leaves the page"): the frame starts only for a key the
  add-on's content script registered with its background (`registerFrame`/`claimFrame`, once, 30 s, same tab), so a
  page that embeds `frame.html` itself gets nothing; Chromium loads `frame.html` only by its dynamic URL; the content
  script gets `pageSettings` (set up or not, the trigger) instead of the stored settings, so the token never enters a
  web page; the reader's automatic sentence saving never runs in the add-on; the transport refuses percent-encoded
  dot segments.
- **Grammar packs (OpenJLPT plan, Task B, same contract):** a lesson in `lessons.json` may carry `sameAs` (at most 5
  points `<packId>:<lessonId>` of other packs teaching the same grammar point; a pack naming itself is refused) and a
  pack may hold up to 1,000 lessons (was 500). `GET /api/grammar` lesson summaries carry `sameAs` when the lesson has
  one; `GET /api/grammar/{pack}/{lesson}` adds `related` (always an array): the installed lessons of the other packs
  of the language that the lesson names or that name it, `{pack, packName, lesson, level, title}`.

## #299 — line breaks of plain-text Yomitan glosses (contract 52)

- **`yomitan/mapping`:** a string or `text` glossary item with more than one non-empty line keeps its lines in `rich`
  (text nodes with a `br` between them); the stored gloss stays one line. Found with a real monolingual dictionary,
  whose glosses put the headword line and the numbered senses on separate lines. New case in `mapping.json`.
- **`GET /api/entries/{id}`:** an anonymous caller gets 404 for a headword a local dictionary made (`y:` key); it got
  the headword's forms and readings without senses, so walking the ids gave the dictionary's headword list away.
- **Level and sentence packs** never resolve a word to a `y:` headword (a word only a local dictionary has is skipped):
  a signed-out `GET /api/schemes/{id}/entries` answered such members, and the levels package named entries the
  lexicon package leaves out.
- **`yomitan/structured-content`:** an element outside the whitelist and a list directly in a list count as a level
  of the 24-level limit, and what lies beyond it becomes its text in one pass, so a deeply nested item is sanitised in
  linear time inside the import. Two new cases in `structured-content.json`.
- **Limits:** the content hash of an upload reads within the 2 GiB total and a picture candidate at most 4 MiB, so
  members nothing else opens no longer get past the read budget.
- **Kanji rows:** a character no other pack has gets a local entry keyed `y:<packId>:<character>` (it was keyed by the
  character), so the lexicon package and the anonymous filters leave the file's character set out like its words.

## #299 — Yomitan dictionaries as local packs (contract 51)

- **New `yomitan/`** (rules `yomitan/mapping` and `yomitan/structured-content`; Go `yomitan/contract_test.go`, web
  `lib/entry/richGloss.contract.test.ts`): a plain Yomitan zip is staged with a manifest written from `index.json`; how
  term, kanji and meta rows become senses and headwords (new word entries `y:<packId>:<expression>|<reading>`); the
  structured-content whitelist, its plain text and what a client renders; the fixture dictionary (CC0).
- **Pack formats:** `yomitan` (a dictionary format) joins the pack manifest's formats (the validation message's list
  gains it).
- **`POST /api/admin/packs`:** a zip with `index.json` and no `manifest.json` is a plain Yomitan dictionary; the
  multipart field `language`, sent before `pack`, chooses its study language. New error `pack_language_required` (422)
  when neither names one (`auth/errors.json`). A Yomitan file without term or kanji banks is `pack_invalid`.
- **`GET /api/admin/packs/staged/{token}`:** `progress: {done, total}` while an import that reports it runs.
- **Sense answers** (`GET /api/entries/{id}` `senseGroups`, `GET /api/lookup` `senses`): `rich` (a Yomitan sense's
  structured content per gloss, its tag notes, a kanji sense's info), absent for every other sense.
- **`GET /api/dictionaries`** and **`GET /api/frequency-packs`:** `local` (boolean).
- **New route `GET /api/dictionaries/{id}/media?path=`** (signed-in users, no access tokens, not cached by the service
  worker): a picture of a dictionary's structured content.
- **Local packs:** their senses, rich glosses and frequencies are left out of every answer to a caller without a full
  session, of the characters list, of the lexicon package and of the data package plan (no `frequency.<id>` package);
  `packages/README.md` is unchanged otherwise.
## #298 — Journal: follow-up questions about a correction (contract 50)

- **New fixture `journal/followups.json`** (Go `followups_contract_test.go`; web `followups.contract.test.ts`): the
  limits (`questionRunes` 500, `answerRunes` 1500, `questionsPerThread` 5, `questionsPerDocument` 30), what an ask
  accepts, the stored answer, the "not a mistake" marks, older versions, mistake counts and lenient reads.
  `journal/README.md` "Follow-up questions".
- **New routes** (signed in, `?workspace=`, no access tokens, not cached offline), for `entries/{id}` and
  `conversations/{id}`: `GET /api/journal/{source}/followups`, `POST /api/journal/{source}/followups/ask`
  `{annotationId, text, turnId, hideRomanisation?}` (one AI call with the learner's own key; a stored `turnId`
  answers without a call; 409 `in_flight`, `thread_full`, `followups_full`, `no_review`, `review_changed`; 404
  `annotation_not_found`; 413 `too_long`; 422 `empty`), `PUT /api/journal/{source}/followups/marks`
  `{annotationId, notMistake}`.
- **Deleted** with the entry, by a new review, when a conversation is discarded or saved, with the workspace and the
  account. **Backup:** keyed rows `journal:followups:entry:<entryId>` and `journal:followups:conversation:<id>`
  (`backup/README.md`).

## #351 — Lemmatizer: たり forms, stem auxiliaries, humble お〜する and でした (contract 49)

- **Japanese rule table** (`lemma/ja.rules.json`, byte-identical to `server/internal/lemma/tables/ja.json` and
  `plugins/data/ja-lemma/rules.json`; table version `2026-11-28`): new classes `v5aru`, `v5u-s`, `vs-s`, `cop`
  (dictionary forms) and `stem`, `ta` (intermediate). たり / だり (`listing`) chain into the past rules, which now take
  `in: ["ta"]`; そう, そうになる, にくい, やすい, 始める, 終わる, すぎる fold into the verb through the chain-only stem
  rows (reason `stem`); humble お〜する (`humble`); でした → です (whole token); conjugation gaps closed (したら, kana
  くる, いい's よ- forms, the honorific い-stem, the 愛する pattern, 勉強できる, 問うた). `lemma/README.md` "Japanese
  table" lists them and what stays a gap. A client running the engine needs no engine change (format 2): only the
  table.
- **`lemma/deinflect.json`**: 56 new cases (each family, and rejections: ゆったり, まったり, かわいそう, みにくい, きそう,
  切り alone, 勉強します, できる alone, かさない).
- **`segment/cases.json`**: five cases (でした as one function word, たり forms, 切り始めた, 悲しそうな, お持ちします)
  and eight lexicon entries.
- **`conjugation/forms.json` `lemmaGaps`**: 182 → 73 entries. The test's class mapping (`conjugation/README.md`, "The
  lemmatizer") accepts a word's own table class or the general one (`v5aru`/`v5`, `v5u-s`/`v5`, `vs-s`/`vs`,
  `adj-ix`/`adj-i`).
- **Bounds**: the Japanese table spends about 1.8 million Deinflect units on the 5,000-rune worst case (was 1.4); the
  server test now allows an eighth of the request budget (was a tenth). Per call at most 1,070 units and 15 candidates,
  per window 45 probes and 2,246 units.

## #276 — visual aids: grammar diagrams and word maps (contract 48)

- **`aids/visual-aids.json`:** two new switches, `grammarDiagrams` and `wordMaps`, both on by default; read and written
  like the others (`settings/README.md`).
- **New `aids/diagrams.json`** (rule `aids/diagrams`; Go `grammar/diagram_contract_test.go`, web `aids/diagrams.test.ts`):
  the roles of a grammar diagram, their hues and lines, the limits, which diagrams are valid, the script conversion,
  the text alternative and the block colours.
- **Grammar packs:** an example may carry `diagram: [{text, role}]` (`aids/README.md`, "Grammar diagrams"); the server
  validates it on import (an invalid one rejects the pack) and `GET /api/grammar/{pack}/{lesson}` serves it unchanged
  (absent when the example has none).
- **`senses/README.md`:** JMdict `<ant>` is imported as sense tags `ant:<xref>`; they are not chips and do not change
  the display rule. Existing databases get them at the next JMdict import.
- **New route `GET /api/entries/{id}/compounds`** (signed-in users, no access tokens; `aids/README.md`, "Word maps"): the
  words that contain each Han character of the entry, ranked (level lists first). New fixture `aids/word-map.json`
  (rule `aids/word-map`; Go `lexicon/compounds_contract_test.go` for `compounds`, web `aids/wordMap.test.ts` for
  `map`): which characters, how many words, their order, and how a client builds the map's branches (compounds,
  related, opposites, look-alikes) and its text alternative.
- **Compounds** (review fix): a word without a live sense of an installed dictionary (an uninstalled dictionary's,
  or a headword a local file dropped on re-import) is no compound, as lookup already hides it.

## #183 — read next: the count, the figures, the route and the suggestion rule (contract 47)

- **New `readnext/`:** the candidates of a workspace (a library book's next chapter, every graded reader, every course
  unit text of the language), the count of a text (the reader's coverage token rule, names of a graded reader left
  out) and its figures against the known entries (`figures.json`, Go; the Go count also holds to
  `reader/coverage.json`), the answer and the suggestion rule (`suggest.json`: right when `T ≤ percent ≤ min(T + 3,
  100)` with a new word; web) and the workspace-settings key `readNext: {target}` (90–98, default 95; `target.json`,
  web).
- **New route `POST /api/library/read-next`** `{workspace, known}` (signed in, no personal access token, not cached
  offline): the counted candidates with their figures, `pending` and `retryAfter`. The server counts for about two
  seconds a request and keeps each tally (a book chapter's beside the book, removed with it).
- **`settings/workspace-settings.json`:** the key `readNext`.

## #184 — Read the sentence: a card kind from the learner's own sentences, and their translations (contract 46)

- **New card kind `read`** (last in kind order: `vocab, sentence, writing, tone, reverse, cloze, read`): one card per
  own sentence, made only by the learner (reader popup, entry page). `c-read-<entryId>`, dedupe key
  `read:<entryId>:<sentenceId>`, no virtual id. A `read` row without `sentenceId` is invalid (`study/rows.json`, two
  cases); `cards/card-ids.json` one case; every profile of `languages/profiles.json` offers it.
- **Study setup** (`study/setup.json`): `unchecked` takes `read` (an own kind: studied unless unchecked, deck sessions
  only); `cardTypes` never holds it. One parse case.
- **Burying** (`cards/burying.json`): a reverse or cloze answer buries `read:<entryId>` too (it is not opt-in). Two
  cases gain the key. **Hints** (`cards/hints.json`): no hint kind applies to `read` (`notApplicable`, `defaults`).
  **XP** (`scheduler/xp.json`): `read` 15; `byKind` has `read`.
- **New fixture `cards/read-sentence.json`** (rule `cards/read-sentence`; Go `translation`; web `translation`, `plan`,
  `show`, `words`): the translation rule (clean, at most 400 code points), making a read card, the sentence it shows
  (exactly its own) and the words its back lists. `cards/README.md` "Read the sentence".
- **New routes** `PUT /api/entries/{id}/sentences/{sentenceId}/translation` and
  `POST /api/entries/{id}/sentences/{sentenceId}/translation/ai` (signed in, no access tokens, not cached offline):
  the learner's own sentences only (404 otherwise); the AI route uses the learner's own key through the journal's
  limiter and errors.
- **Sentence answers** carry `translationAi: {provider, model}` when an AI wrote the translation (absent otherwise);
  **`sync/pull-page.json`** `sentences` rows gain the member `translationAi` (always present, null without one).
- **Backup:** `sentences.jsonl` lines take `translationAi`; the sample archive's sentence has one; `reject.json` two
  cases (no model; a mark without a translation). `backup/remap.json`: a read card follows its entry and sentence
  (the derived card ids learn `c-read-<n>`).

## #350 — display form: kana for kanji outside the jōyō table, お/ご for the prefix 御 (contract 45)

- **`frequency/display-form.json`** (rule `frequency/display-form`, fixture version 2): two new steps after the
  usually-kana step. An entry with a kana reading whose best written form has a kanji outside the jōyō table is shown
  as its best kana reading (綺麗 → きれい, 賑やか → にぎやか, 嘘 → うそ, 咖哩 → カレー); otherwise, with a kana reading, the
  first later form without a rare flag that writes the best form's 御 as お or ご is shown (晩御飯 → 晩ご飯, 御方 → お方).
  The fixture carries the jōyō list as `joyo` (the 2,136 kanji and the allowed forms 叱 填 剥 頬; Go
  `lexicon.JoyoKanji`, web `lib/entry/joyo.ts`) and 13 new cases. Chinese and character entries are unchanged (no kana
  reading). Cards added before keep their snapshot; surfaces that load the entry show the new form.

## #226 — the exam target and study plan (contract 44)

- **New `studyplan/`:** a workspace's exam target (a level of an installed level list and a date) and the plan derived
  from it: what counts as progress (the list's items up to the target level, covered by a valid review of a live vocab
  card or a known mark; the course units up to the target's level position and their grammar points), the pace (words a
  day, grammar points and units a week over the study days left, vacation days left out), the recent pace over 14 days,
  the projected date, the status (`reached`, `passed`, `unknown`, `ahead`, `on-track`, `behind`), the expected reviews
  a day and the week line. Fixtures `row.json`, `progress.json`, `pace.json` (web).
- **`keyed/families.json`:** a new workspace family `study-plan` (the target row; the server, the web and the fixture
  list it). Backed up, restored, deleted and counted in the deletion preview as a keyed row; nothing to remap.
- **`settings/core-rows.json`:** the widget id `study-plan` (core, Home and Stats), in the default Home layout after
  `daily-goal`. A stored layout is unchanged.

## #280 — sentence sources: a saved book sentence keeps its book and place (contract 43)

- **New fixture `reader/sentence-sources.json`** (rule `reader/sentence-sources`; Go `check`, `merge`, `detach`; web
  `link`, `at`, `label`): an own sentence saved from the reader carries `source`
  `{kind: "book", bookId, title, chapter, paragraph, start, end}` (the word's code-point range in the paragraph, as
  highlights address it). `reader/README.md` "Sentence sources".
- **`POST /api/entries/{id}/sentences`** takes an optional `source: {bookId, chapter, paragraph, start, end}`: one of
  the caller's books of the entry's language, a chapter it has, a paragraph 0 … 100000, `0 ≤ start < end ≤ 100000`;
  anything else (another user's book included) is **422 `invalid_request`**. The title is the server's. On the same
  text (200), an own sentence without a source takes it; a sourced one keeps its own.
- **Sentence answers** (`GET /api/entries/{id}`, the POST) carry `source` on own sentences that have one (absent
  otherwise). Deleting a book or its workspace sets `bookId` to null and keeps the title and place.
- **`sync/pull-page.json`:** `sentences` rows gain the member `source` (always present, null without one).
- **Backup:** `sentences.jsonl` lines take `source` (`bookId` a book of `books.json` or null; a restore maps it to the
  new book). The sample archive's sentence has one; `reject.json` adds two cases (an unlisted book, a malformed
  place).
- **The reader** opens at `/reader/book/{bookId}/{chapter}?at={paragraph}:{start}-{end}`.
- **A book deleted during a save** (review fix): the write itself stores the book only while it is still the
  caller's, so a delete that commits between the check and the write leaves the source detached (title and place,
  `bookId` null) instead of naming a gone book; the backup export writes `bookId` only for a book in the same archive.

## #231 — graded readers: the text format, the level rule and the catalogue (contract 42)

- **New `graded/`:** the graded reader text file (format 1: a language's levels of a word level list, texts with id,
  level, kind `story`/`dialogue`/`info`, title, paragraphs without ASCII letters or digits, names and glosses;
  `format.json`), the level rule (function words and names not counted, uncovered letters as unknown words, a text
  fits a level at 95 % within and at most 6 distinct words above; the computed level is the lowest that fits; a gloss
  word containing an above-level word glosses it; `level-rule.json`, Go and web) and the catalogue answer
  (`catalogue.json`).
- **New route `GET /api/library/graded?language=`** (signed in, no personal access token, not cached offline): the
  texts with level, kind, length, names and glosses. **`GET /api/library/sources`** lists the source `graded`
  ("Graded readers", ja and zh) first; `POST /api/library/sources/graded/import` adds a text as a one-chapter book.

## #227 — the mistake notebook (contract 41)

- **New `notebook/`:** the mistake notebook is derived from the study events: which `review`, `drill.<id>`, `grammar`
  and `course` events are a wrong or right answer about which item (`card:<cardId>`, `drill.<id>:<item>`,
  `grammar:<point>`, `course:<course>:lesson:<unit>:<lesson>`, `course:<course>:unit:<unit>`,
  `course:<course>:section:<section>`), the replay (an item enters on a wrong answer and leaves after **3** right
  answers in a row), the groups and the order. Fixture `notebook.json` (web).
- **New event type `notebook`:** `{action: "remove", item}` (an item removed by hand) and `{action: "clear"}`, written
  through the outbox; no activity rule (`events/README.md`, `payloads.json` `build`).
- **Backup:** a restore remaps the card id in a `notebook` mark's `card:` item as it remaps a review's `cardId`, and the
  export names its entry in `refs/entries.json` (`backup/remap.json`, two cases).

## #225 — courses count; course milestones; the Home widget (contract 40)

- **New fixture `courses/counting.json`** (rule `courses/counting`; Go `activity`, web `steps`, `xp`, `streak`): a course
  **step** is a finished lesson that is not a grammar lesson, a unit test or a section exam. Activity: one point per
  step per learner day; EXP 20 per step; a step day keeps the streak and counts as active. `courses/README.md`
  "Counting".
- **`events/activity.json`:** a new core rule `course` (`{"feature": "courses", "item": "course"}`, after `grammar`):
  a distinct rule whose value is the step's identity (`item`, a new rule member). `GET /api/stats/activity` lists the
  source `course` (feature `courses`, unit `count`).
- **`milestones/reached.json`:** one case: a course step day keeps the streak (a course grammar lesson and a placement
  do not).
- **`milestones/catalogue.json`:** seven families appended after `level-complete`, following the `courses` switch,
  source `course`: `course-started:<course>`, `course-unit:<course>:<unit>`, `course-section:<course>:<section>`,
  `course-script:<course>:<script>`, `course-characters:<course>:<n>` (100 … 1000), `course-words:<course>:<n>` (50 …
  3000) and `course-graduated:<course>`; id, parse, enabled, order and title cases (titles name the course's words).
- **New fixture `milestones/course.json`** (rule `milestones/course`, web): when each course milestone is reached over
  a filled course and the workspace's course events. `milestones/README.md` "Course milestones".
- **New fixture `courses/home.json`** (rule `courses/home`, web): the model of Home's "Continue course" widget.
- **`settings/core-rows.json`:** the widget id `course-continue` (Courses) and the default Home layout starts with it
  (`course-continue`, `activity-heatmap`, `flashcards-summary`, `daily-goal`, `weekly-summary`). A stored layout is
  unchanged.

## #228 — look-alike characters: the `look-alikes` drill, its sets and rules (contract 39)

- **New `lookalikes/`:** the item of the drill `look-alikes` is a set, keyed by its members in order (`未末`, `ソン`; 2–5
  distinct Han characters or kana letters); the set file format (`look-alikes-zh.json`, `look-alikes-ja.json`, bundled
  in the web app, CC BY 4.0) and its first problem; which sets a learner practises (a member in a reviewed card's
  written form; Japanese kana sets always; a Chinese set in the workspace's script); the mode (`recognise`, then
  `choose`, by the set's number of answers), the word with a gap, and an answer's grade (right 3, wrong 1)
  (`sets.json`, `check.json`).
- **`drills/drills.json`:** `registry` adds `look-alikes`; a `build` case pins a drill's own payload members after the
  grade, in order (`{item, mode, grade, asked, given}`), which Go's `drills.Payload` and the web's `drillPayload` now
  build. **`events/activity.json`:** the `drill.look-alikes` count rule, feature `practice`; `GET /api/stats/activity`
  lists eleven sources.
- No route: the sets are web data; the server stores the answers like any drill's.

## #349 — Chinese reads whole sentences (contract 38)

- **New `segment/zh.json`:** Chinese is read on the #348 lattice. The rules format gains optional keys:
  `costs.levelStep` and `costs.unlisted` (a token priced by the installed word level lists of the language),
  `compounds: "parts"` (an unlisted compound that listed words and function words read is no edge: 不是 is 不 | 是),
  `partFunctionWords`, `functionReadings` (a function word by its reading: 着 zhe) and `readings` (长 cháng);
  `functionPos` may be empty when every function word has a reading. `ja.json` is unchanged.
- **New fixture `segment/zh-cases.json`** (CC-CEDICT lines, a word level list, texts with tokens, readings and function
  flags, with and without the list; Go and web).
- **`POST /api/segment` (zh):** matches can differ from before (我 | 有 | 时间, not 有时 | 间; 中国 | 人, not 中国人),
  的, 了, 着, 得, 地, 吗, 呢, 吧, 啊, 呀 and 嘛 carry `function: true`, and with `readings` a match shows the common
  reading (那 nà, 打 dǎ, 看 kàn), not CC-CEDICT's first line. `/api/segment/at` and `/api/lookup` are unchanged.

## #179 — measure words and counters: three drills, their rules and two routes (contract 37)

- **New `counters/`:** item keys of the drills `measure-words` (Chinese, item `<entryId>`), `counters` (Japanese, item
  `<entryId>`) and `counter-readings` (Japanese, item `<counterId>:<number>`) (`items.json`); Chinese measure words from
  CC-CEDICT's CL notes with the project's corrections, the 个 fallback, the pool and the choice rules (`measures.json`);
  every counter × number of the Japanese counters table with its readings and common mistakes (`readings.json`); the
  route's answer (`words.json`); how a typed answer is checked (`check.json`).
- **New routes** (signed in, no access token, not cached): `POST /api/drills/measure-words/words` `{"ids": [...]}`
  (1 to 500) and `GET /api/drills/counters`.
- **`drills/drills.json` `registry`:** `["tone-pairs", "conjugation", "measure-words", "counters",
  "counter-readings"]`; **`events/activity.json`:** their count rules, feature `practice`; `GET /api/stats/activity`
  lists ten sources.

## #348 — Japanese reads whole sentences; function words (contract 36)

- **New `segment/`:** a language's segmentation rules (`ja.json`, embedded by the server) and the lattice: every match
  at every position is an edge, costs per token (weak kana fit, priority-0 kana, a start between two kanji, an
  unmatched rune), the cheapest path wins, ties to the longer edge first; the lemma boundary rule drops the longest
  edge it would split; `splitWords` (今日は is 今日 | は). Fixture `cases.json` (Go and web). Chinese and data-only
  languages stay greedy.
- **`POST /api/segment`:** Japanese matches can differ from before (妹 | が | います, not 妹 | がい | ます), a function
  word's first entry is its function entry (の the particle, not 野), and a match may carry **`function: true`** (sent
  only when true). `/api/segment/at` and `/api/lookup` are unchanged.
- **Clients (`reader/`):** a function word has no word state (never new or learning), is never unreached in a course
  reading lesson (no reading, no gloss), and is not a coverage token.
- **`lemma/README.md`:** "Segmentation is greedy longest match" now holds for languages without segmentation rules.

## #279 — saved sentences: each new book sentence of a studied word becomes another sentence card (contract 35)

- **New fixture `reader/saved-sentences.json`** (rule `reader/saved-sentences`; Go and web): the whitespace set and
  `normalize` (whitespace runs to one space, trimmed), `same` (the first sentence with equal normalised text), `plan`
  (web: `none`, `already`, `card`, `save` from the entry's sentences and the workspace's cards; the card takes the
  decks and written snapshot of the word's canonical vocab card; `card: null` when the word skips `sentence`), `auto`
  (web: when the automatic mode runs) and `remove` (Go: who may delete what). `reader/README.md` "Saved sentences".
- **`reader/display-settings.json`:** the `reader` object gains `saveSentences` (boolean, default `false`); two cases.
- **`POST /api/entries/{id}/sentences`** answers **200 with the existing sentence** when the caller already sees one
  with the same normalised text on the entry (pack or own); a new text is 201 as before. A duplicate's `pinyin` and
  `translation` are dropped.
- **`DELETE /api/entries/{id}/sentences/{sentenceId}`** deletes any of the caller's own sentences, not only kept AI
  examples; `?reason=` on an own sentence the AI did not write is 400 `bad_request` (`examples/README.md`).

## #223 — courses: a text's translation may be as long as its text (contract 34)

- **`courses/pack.json`:** a unit text's `translation` is checked like a title (`en` required, known language codes)
  but each value may be up to 8000 bytes, the limit of the text's body, instead of a title's 200 bytes (two new
  cases). A server refused every real reading text's translation before. No other format change.
- **Clients:** none; the web decoder never checked the length.

## #224 — courses: unit tests, section exams and placement (contract 33)

- **New fixture `courses/tests.json`** (rule `courses/tests`, web): how a unit test or section exam is assembled (the
  budget of word, grammar and text questions, the word sample by the level check's planner, the reading and text
  question rules), judged (`score · 100 ≥ passPercent · total`), and how placement chains the section exams (the early
  stop, where a pass or a fail leads). `courses/README.md` "Tests and exams".
- **Clients:** no route, event or stored-data change: the `unit-test`, `section-exam` and `placement` events of #221
  now come from these tests. A placement exam's `total` is the questions asked before it stopped.

## #178 — the conjugation trainer: a Japanese drill, its engine and its route (contract 32)

- **New `conjugation/`:** the engine's classes (JMdict parts of speech), the ten form families (`families.json`:
  forms, defaults, the families of each class, per-word exclusions), every form with its canonical answer and the
  accepted alternatives (`forms.json`, checked against the lemmatizer's rule table; `lemmaGaps` lists what it cannot
  reach yet), the workspace-settings key `conjugation` (`settings.json`) and the route's answer (`words.json`).
- **New route `POST /api/drills/conjugation/words`** `{"ids": [...]}` (1 to 500; signed in, no access token): the
  drilled words among the entries with their families and forms (written, kana, romaji).
- **`drills/drills.json` `registry`:** `["tone-pairs", "conjugation"]` (`conjugation`: event type `drill.conjugation`, item `<entryId>:<family>`,
  modes `produce` and `recognise`); **`events/activity.json`:** its count rule, feature `practice`, after the tone-pair rule;
  `GET /api/stats/activity` lists seven sources.
- **`settings/README.md`:** the key `conjugation: {families: {<family>: boolean}}`.

## #181 — spaced review of grammar points (contract 31)

- **New fixture `grammar/review.json`** (rule `grammar/review`, web; generated by
  `scripts/contracts/gen-grammar-review-fixtures.mjs` from plain ts-fsrs): a point is learned by its first lesson run
  at 80 % or more; each run becomes a grade (Good at 80 %, Hard at half, else Again); the learned run and every later
  run replay as one card's reviews with the default weights on the study clock (the drills' schedule rule); the
  review round (due reviewed points, then at most 5 new points a learner day, at most 20); the three exercises a
  review asks (a cloze or word order per example, rotating through the lesson's examples).
- **`grammar/runs.json`:** `mode` is `lesson` or `review`; a review run is read as a run (`parse`: a new case; the
  unknown-mode case now uses `quiz`) and counts for EXP, the streak and activity like a lesson run; a lesson's
  progress replays lesson runs only (`progress`: a new case).
- **`events/activity.json`:** a new case: a review run is a `grammar` run under the `distinct` rule on `point` (a
  lesson and a review of one point on one day are one point). The server is unchanged.
- **`study/setup.json`:** the `study-setup` row gains `grammar` (boolean, default `false`; every `expect` carries it,
  two new `parse` cases): a session started from the setup runs the grammar review round after its cards while the
  grammar feature is on.
- **Clients:** a client that does not know `review` ignores those runs (as before, an unknown mode); no route
  change.

## #222 — courses: the roadmap, the lesson player and progress (contract 30)

- **New core feature `courses`** (`features/switches.json`, `features/README.md`): eight ids, `courses` after `practice` and before
  `stats`; a client lists it in that place, and `PUT /api/features/courses` switches it.
- **New catalogue key area `courses`** (`i18n/README.md`).

## #180 — the tone-pair drill (contract 29)

- **Registry:** `drills/drills.json` `registry` is `["tone-pairs"]` (Go `drills.IDs`, web `DRILL_IDS`): the drill's
  answers (`drill.tone-pairs`) are an activity rule, a `count` of feature `practice`, after the core rules
  (`events/activity.json` `rules` gains it). `GET /api/stats/activity` lists six sources.
- **New fixture `tones/pairs.json`** (rule `tones/pairs`, Go and web): the drill's 20 item keys `<t1>-<t2>` (citation
  tones, 5 neutral) in grid order, which dictionary word practises which pair (two Han characters, the clean
  two-syllable readings agree, first tone not neutral), how a typed answer reads, and a pair's accuracy over its last
  10 answers with its band. Grading is `tones/sandhi.json` `grading`; a right pair is grade 3, a wrong one 1; mode
  `mark`.
- **Clients:** no route or stored-data change. A client that does not offer the drill still counts its answers (EXP,
  streak) as before.

## #347 — a search-only form never outranks a real written form in word resolution (contract 28)

- **`frequency/starter-resolution.json`:** toy entries may carry `formFlags` (form -> JMdict info flags); two cases:
  虹 with and without the reading にじ resolves to the rainbow, not to 二次, which has 虹 only as a search-only (`sK`)
  form and the higher priority. The rule (`BestWord`, `BestWordReading`, and so level packs, sentence packs,
  frequency starter decks and the Starter sets): an entry where the form is not search-only first, then the priority
  order as before.

## #346 — everyday meanings before surname, abbreviation and variant lines; pinned readings (contract 27)

- **`senses/display.json`:** a third class `minor` between everyday and sensitive: a sense with a JMdict tag of
  `minorTags` (`arch`, `obs`, `rare`, `dated`, `surname`) or whose first gloss starts with one of `minorPrefixes`
  (surname, abbr. for, variant of, see, used in, (archaic), (classical) …), shown after the everyday units, never
  folded. New input `pinned`: only the senses of the pinned reading (sense tag `reading:<value>`, compared in lower
  case without spaces and apostrophes) and those without a reading tag take part; an unmatched pin is ignored.
- **Sense tags:** the CC-CEDICT importer tags each sense with its line's reading (`reading:<marked pinyin>`), the
  json-pack importer each line's sense with the line's readings, the JMdict importer each sense with its `<stagr>`
  readings. Clients show no chip for them. Existing databases get them
  with `qinqin seed`; without them a pin changes nothing.
- **Cards:** a card row's `extra` may carry `reading` (a string): the reading the card is pinned to. The Starter add
  flow writes it from the set entry's new member `reading`.
- **`GET /api/starter-sets/{id}`:** each entry carries `reading` (the set's pinned reading, `""` without one), and its
  `gloss` is the first gloss of that reading.
- **`GET /api/lookup`:** the entry tag `"usually kana"` follows the first sense (as the display form does), not any
  sense: 目 and 山 no longer carry it.

## #345 — slang, vulgar and derogatory senses last and folded (contract 26)

- **New folder `senses/`:** the sense display rule (`display.json`, rule `senses/display`), decoded by Go and web: a
  gloss is marked `vulg`, `derog` or `sl` by its sense's JMdict tag (`vulg`, `derog`, `sl`, `net-sl`, `m-sl`), a
  CC-CEDICT parenthesised note ("(slang)", "(vulgar)", "(derog.)"), an explicit word or a vulgar character; each sense
  splits into an everyday and a sensitive unit; everyday units first, sensitive ones folded unless nothing else is
  left. Stored senses are not reordered.
- **Answers:** the one gloss of `GET /api/starter-sets/{id}` and `GET /api/frequency-packs/{id}/top` entries, the first
  gloss per dictionary of `GET /api/search` hits and the `gloss` of an entry's `characters` follow the rule (鸡 shows
  "fowl"; a list never shows a folded gloss). The lookup and entry answers are unchanged: clients apply the rule.

## Drills framework — drill answers as events, the Practice area (contract 25)

- **New folder `drills/`** (README, `drills.json`, `schedule.json`, `pick.json`, `counting.json`): a drill answer is a
  study event of type `drill.<id>` (one type per drill) with the payload `{item, mode, grade}` (`grade` 1..4 as a
  review; more members may follow). Drill ids (`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`, at most 32, never `weakest`) and item
  keys (1–200 code points, no white space, no control character); which events are answers (`parse`, Go and web);
  each item's FSRS schedule replayed from its answers with the default weights on the study clock, and its
  retrievability (`schedule.json`, web); a drill's round and the practise-weakest round (`pick.json`, web); counting
  (`counting.json`: activity of registered drills, Go; EXP and streak, web). `schedule.json` and `pick.json` are
  generated by `scripts/contracts/gen-drills-fixtures.mjs` from plain ts-fsrs.
- **Registry:** `drills.json` `registry` lists the drills a server counts as activity; it is **empty** in this
  version. Each registered drill adds one `count` activity rule (type `drill.<id>`, feature `practice`) after the core
  rules of `events/activity.json`.
- **EXP and streak:** a drill answer earns 5 XP plus the review grade bonus and counts as a study day for the streak
  and the milestones' `streak` and `days-active` families (`scheduler/`, `milestones/reached.json` gains a case).
- **New core feature `practice`** (`features/switches.json`: seven ids, `practice` before `stats`); `PUT
  /api/features/practice` is accepted.
- **Events:** `events/payloads.json` gains the `drill.<id>` builder. **i18n:** a new key area `practice`.
- **Clients:** no route or stored-data changes. A client that does not know drills ignores `drill.<id>` events.

## #221 — courses: the pack, the fill rule and progress (contract 24)

- **New pack type `course`** (format `course-json`, registry `course_packs`, no data package): one course's skeleton
  in `course.json` (sections with a target level, units with stable ids, topics, grammar points, hanzi/kanji, scripts,
  a reading text, a focus, a unit test; checkpoint rules). No level-list words. `packages/pack-types.json` has the row;
  the manifest messages list the type and the format.
- **New folder `courses/`:** `pack.json` (which files a server accepts, Go), `fill.json` (the unit fill rule, Go and
  web), `derive.json` (the `course` payload builder and the path-state derivation, Go and web), `changes.json`
  (content changes, Go and web).
- **New routes** `GET /api/courses[?language=]` and `GET /api/courses/{id}` (signed-in users, no tokens, ETag and
  304, not cached by the service worker).
- **New event type `course`** (`events/README.md`, `events/payloads.json`: builder `coursePayload`): lesson started
  or finished (with the words it taught), unit test (`passed`, `early`), section exam, placement. No activity rule yet.
  Backups carry them like every event; nothing is remapped.
- **Clients:** derive the path state as `courses/README.md` says; skip a lesson kind you do not know; mark the state's
  `known` words known; write a finished lesson's words.

## #274 — pictures offline, and picture reports (contract 23)

- **New package type `images`** (`packages/`): every live images pack builds `images.<packId>` (format 1, the pack's
  `languages`, no `requires`, not optional); its `data.sqlite` holds `map` (the pack's map rows as stored) and
  `pictures` (only the pictures a map row uses, in canonical form). `pack-types.json` row `images` now has
  `"package": "images"`; `catalogue.json` `types` and `idPattern`, `schemas.json` and `manifest.json` gain it. New
  fixture `images/package.qqpkg` with `images/package.json` (rule `images/package`): a package the builder wrote and
  its rows, read by Go and the web.
- **The web installs images packages:** offline preparation downloads them (Pictures aid on, the workspace language),
  checks them by the package rules and answers a picture from them when the server cannot be reached
  (`images/README.md`, "Offline").
- **Entry answer:** `GET /api/entries/{id}` gains `pictureTargets` (the strings the picture route looks the entry up
  by).
- **Picture reports:** new routes `POST /api/images/reports {entryId, packId, concept, reason}` (204; reasons
  `wrong`, `unclear`, `offensive`, `other`; 400 `bad_request`, 404 `not_found`) and `GET /api/images/reports`
  (`{"reports": [{entryId, packId, concept}]}`; kept offline by the worker), signed-in users, no access tokens. A
  reported picture of an entry is no longer answered to its reporter: `resolve.json` cases gain `skip`. The deletion
  preview gains `pictureReports` (`auth/admin-users.json`).

## #220 — topic labels of words (contract 22)

- **New folder `topics/`:** the fixed topic list shared by every language (`topics.json`, rule `topics/list`: 49 ids
  with an English scope; names are the messages `topics.name.<id>`), decoded by Go and web; the labels file a server
  embeds and the lookup of a listed word's topics (`labels.json`, rule `topics/labels`), decoded by Go.
- **i18n:** a new key area `topics`.
- **Licence:** a labels file's `license` is `CC-BY-SA-4.0` (the labels draw on OpenMoji's groups and are keyed to
  CC-CEDICT and JMdict); a server refuses any other value (`labels.json` case "another licence is refused").
- **Clients:** no route changes. The labels are read by the server (the course fill rule, #221); a client shows a
  topic by its id's name and ignores an id it does not know.

## #300 — tone sandhi: spoken tones on tone cards (contract 21)

- **New contract `tones/`** (shared with the tone-pair drill #180): citation tones (the dictionary's) and spoken
  tones (tone sandhi: 不 before a 4th tone is 2; 一 is 2 before a 4th tone and 4 before tones 1–3, and stays 1 alone,
  at the end, before a neutral tone, after 第/初 and next to a numeral; a 3rd tone before a 3rd tone is 2, right to
  left, by word boundaries). New fixture `tones/sandhi.json` (rule `tones/sandhi`: the spoken tones of each case and
  the tone card's verdict), decoded by web and Go.
- **Grading of a tone answer:** each syllable is right with its citation **or** its spoken tone (before: citation
  only); with the setting `tones.gradeSpoken` the spoken tone only. The verdict also reports the reading's spoken
  tones.
- **New workspace-settings key** `tones` (`settings/README.md`): `{"showSandhi": boolean, "gradeSpoken": boolean}`,
  defaults `true` and `false`, read member by member, written one member at a time by merge patch. New fixture
  `settings/tones.json` (rule `settings/tones`). `showSandhi: false` never shows a spoken tone.
- **Clients:** no route or stored data changes. A client that does not know the key grades citation tones only.

## #163 — the mastery map's grading (contract 20)

- **New workspace-settings key** `masteryMap` (`settings/README.md`): `{grading, includeOutside, levels}`: one
  grading per workspace (a built-in grouping or `pack:<packId>`), whether characters outside it are shown, and the
  study set of each pack's levels by `ord`. New fixture `settings/mastery-map.json` (rule `settings/mastery-map`:
  parse, the grading a language resolves to with its default and fallback, the study set, the patches), decoded by web
  and Go; a new merge case in `settings/workspace-settings.json`.
- **Clients:** no route changes. A client that does not know the key shows the map as before.

## #295 — Stats is a core feature (contract 19)

- **Features:** a sixth core feature id `stats` (`features/switches.json`: `features` and the GET order end in
  `stats`; a new PUT case). `PUT /api/features/stats` stores the switch; no migration (since 055 the table has no list
  of ids). The README lists what a client hides while Stats is off and what stays.
- **Widgets:** `activity-heatmap`, `character-map-summary`, `summary-numbers` and `reviews-per-day` are Stats'
  widgets now (owner `stats`), and `word-states` (flashcards') needs Stats on too. The widget catalogue of
  `settings/core-rows.json` is in the new registry order (core, then the features'); the ids are unchanged, so a
  stored `home-layout` keeps working.
- **Clients:** a client that does not know `stats` ignores its row (the list is read leniently) and keeps showing
  Stats.

## #297 — the interface language per workspace (contract 18)

- **New workspace-settings key** `interfaceLanguage` (`settings/README.md`): a language tag, absent = "use my account
  setting" (`null` clears it). New fixture `settings/interface-language.json` (rule `settings/interface-language`),
  decoded by web and Go: reading the key, the setting that applies (workspace, else account, else the browser's
  languages) and the setting of a reminder mail about several workspaces (theirs when they agree, else the account's).
- **Reminder mails** follow that rule; every other mail keeps the account's setting.
- **Clients:** no route changes. A client that does not know the key uses the account setting everywhere, as before.

## #287 — the writing card's automatic stroke hints are counted (contract 17)

- **Writing, `meta.hints`:** after 3 misses on one stroke the client shows that stroke only (a glow, then the stroke
  dimmed with its start until it is drawn), no longer the whole character's outline, and again for any later stroke
  that reaches 3 misses. Each such automatic hint counts as one stroke hint in the review's `meta.hints`, beside the
  presses of the stroke-hint button and the shown characters (`cards/README.md`, "Recording"). The suggested grade is
  unchanged (the card's own help does not lower it). Before: at most one automatic hint per character, and it left
  the outline on screen. No fixture changes.

## #284 — hidden romanisation (contract 16)

- **New workspace-settings key** `romanisation` (`settings/README.md`): `{"pinyin" | "bopomofo" | "romaji": "always" |
  "never"}`, default `always`, read member by member; written one type at a time by merge patch. New fixture
  `settings/romanisation.json` (rule `settings/romanisation`), decoded by web and Go: the rule `isReadingShown`, a plain
  reading string typed by its script, and the switches of each language.
- **Language profiles:** a new member `romanisations` (`zh`: `pinyin`, `bopomofo`; `ja`: `romaji`; others none).
- **Hints:** a new last hint kind `romanisation` (`cards/hints.json`): the hidden readings of the entry, offered only
  when the entry has one, never stored (its mode follows the `reading` kind: `never` stays `never`, else `hint`); the
  `reading` kind offers only the readings that are shown. An entry is now `{hasReading, hasPicture, hasRomanisation}`.
- **Clients:** no route or stored data changes. A client that does not know the key shows every reading, as before.
## #290 — Serving held rows while a round runs (no contract number)
- **Sync notes:** "Serving held rows" in [`sync/README.md`](sync/README.md#serving-held-rows-290): a client answers
  display reads at once from the rows it holds and refreshes them with a background delta round; a first load, an
  explicit refresh, a full round, rows marked stale and a write's planning read wait. A failed background round
  keeps the held rows with a quiet notice. A client rule only: no route, payload or fixture changes, so the
  ContractVersion stays.

## #277 — Grammar lesson runs are study events (contract 15)

- **New event type:** `grammar`, one per finished lesson run, `{point: "<packId>:<lessonId>", mode: "lesson",
  score, total}` (member order pinned), written through `POST /api/events/batch` like a review. New fixture
  `grammar/runs.json` (rule `grammar/runs`: the payload, which events are runs, the progress replay, the conversion of
  old progress rows); `events/payloads.json` gains its `build` case. `mode` leaves room for grammar review (#181); a
  client ignores a mode it does not know.
- **Removed routes and table:** `GET /api/grammar/progress` and `POST /api/grammar/progress` are gone (404), and so
  is the table `grammar_progress`; no compatibility layer. A client replays the progress (best score, last run, runs)
  from the workspace's `grammar` events. Retired fixture: `grammar/progress.json`.
- **Migration 056:** each `grammar_progress` row becomes one `grammar` event (its best score at its `completedAt`, or
  its write time; device `migration`); a row the rules refuse is dropped. Then the table is dropped.
- **Backups:** an export carries the runs as events and writes no `grammar:progress:` rows; a restore of an older
  archive turns each such row into the same event (device `restore`), counted under `restored.rows` (the dry run
  agrees, and now also drops a row that does not convert).
- **Activity:** a new core rule `grammar` (feature `grammar`, `distinctBy: "point"`): 1 point per lesson finished, once
  per lesson per learner day; the activity route lists it as a source (`events/activity.json`), so a daily goal can be
  `activity:grammar` and the weekly summary shows it.
- **EXP and streak:** 20 EXP per lesson run (`scheduler/xp.json` `lessonRunXp`; the daily bonus stays a review bonus);
  a learner day with a run counts for the streak (`scheduler/streak.json` `lessons`), in Stats, the weekly summary and
  the milestones' `streak` and `days-active` families (`milestones/reached.json`).

## #288 — companion eligibility decided when a session is planned (contract 14)

- **New route:** `POST /api/study/eligibility {"ids": [...]}` (1 to 500 entry ids) answers, per entry, the companion
  kinds a study session can make of it for the caller: `sentence`, `writing`, `tone`, `reverse`, `cloze`, in kind order
  (`{"entries": {"<id>": [...]}}`, an unknown entry `[]`). Signed-in users only, no access tokens, not cached offline.
- **New fixture** `cards/eligibility.json` (rule `cards/eligibility`), decoded by Go and web: the show-time rules of
  the cards (a non-blank sentence; a Han character with stroke data in an installed pack; a cloze blank among the
  first 8 sentences, inflected forms counted through the segmenter; clean toned pinyin in a tonal language; a word
  with a gloss) moved to planning.
- **Planning:** a companion is planned only when the index allows it (an unknown entry as before). The web client's per-tab memory of ineligible words (`qinqin.study.ineligible` in sessionStorage) is gone.

## #62 — Japanese stroke order: the language of a stroke request (contract 13)

- **New query parameter:** `GET /hanzi/U<HEX>.json?lang=<code>` (two or three lower-case letters) asks for the shapes
  of one language where the installed strokes packs differ: a pack that lists the language comes first, then the pack
  with the fewest languages (a pack made for Japanese alone beats the shared Chinese-and-Japanese one), then the order of
  registration. A character only one pack has is served whatever the language; a malformed `lang` is `400 bad_request`;
  without it nothing changes. New fixture `strokes/lookup.json` (rule `strokes/lookup`) and `strokes/README.md`.
- **Clients:** the web app passes the language of the entry or workspace and keys its stroke cache by language and
  character; the service worker's `/hanzi/` cache keeps a well-formed `lang` in its key (the one query parameter it keeps).
- **New pack, no new type or route:** `kanjivg-strokes` (KanjiVG, CC BY-SA 3.0, languages `["ja"]`, built by
  `scripts/fetch-kanjivg-strokes.sh`, shipped beside the binary and never in it or in the web build). It carries kana,
  Japanese kanji forms and the iteration marks in the stroke-data format the app already reads; kana have stroke data
  for the first time, so the writing pad works on them. `GET /api/stroke-packs` lists it with the others.

## Tatoeba credits on every sentence (contract 12)

- **Sentence pack file (`sentences.json`):** each sentence carries its own credit: `id` (its Tatoeba id), `by` (its
  owner as Tatoeba lists it, left out when none), `tid` (the id of the translation shown with it, required with an `id`)
  and `tby` (the translation's owner, left out when none). The separate top-level `credits` map is gone: a pack that
  still has it is refused at import, and so is a sentence with a credit but no `id`. A sentence listed under several
  words repeats its credit. The link of a credit is not stored: it is `https://tatoeba.org/en/sentences/show/<id>`.
- **Sentences data package (`sentences.<packId>`): format 2.** The `sentences` table gains `credit_id`, `credit_owner`,
  `credit_tr_id` and `credit_tr_owner` (all `NOT NULL`; `0` and `""` for a sentence without a credit). Format 1 is not
  read: a server rebuilds its sentences packages at the next reconcile, a client that knows only format 1 gets
  `unsupported` from `packageAction` for them and keeps what it has. The other package types stay format 1;
  `schemas.json` states a type's own `formatVersion` when it differs. No client installs data packages yet.
- **Unchanged:** the entry answer's `credit` object, the stored columns (migration 054) and the pack licence notices.

## Owner rulings on hints and tone aids (contract 11)

- **Changed rule:** the hint grade rule of `cards/hints.json` (`grades`): a hint asked for with the Hint control
  lowers the suggested grade **one step** (Easy to Good, Good to Hard; Hard and Again stay; a self-graded card counts
  as Good and becomes Hard), once however many hints were used. It used to cap at Hard. Clients implement the new
  table; stored reviews are not rewritten (`cards/README.md` "Hints").
- **Changed setting:** the `visualAids` member `toneContour` (boolean, default `true`), new beside `toneColors`:
  colours and contour are separate switches. A stored `toneColors: false` without a stored `toneContour` reads as
  contour off too (they used to be one switch). Older clients ignore the new member and keep it on write
  (`aids/visual-aids.json`, `aids/README.md`, `settings/`).

## #214 — Starter mode: per-word stages and Starter sets (contract 10)

- **New fixtures:** `starter/stages.json` (rule `starter/stages`): the stage of a word derived from its vocab card's
  own reviews (a success counts one point at least twelve hours after the last counted review, Hard pauses, Again drops
  one stage, per-profile thresholds `ja` 0,1,2,3,5,7 and `zh` 0,1,2,4,6, words usually written in kana stop at stage 4),
  what the front shows at each stage and the hint modes it forces; and `starter/set.json` (rule `starter/set`): the
  Starter set file format. Chinese stage 4 forces the reading hint to `hint` (it announced "no pinyin" while a
  `reading: always` setting still showed it). Clients that show Starter mode implement the rule the same way (`starter/README.md`).
- **New routes:** `GET /api/starter-sets` (public, not access tokens) and `GET /api/starter-sets/{id}` (signed-in users,
  not access tokens): the shipped sets, and one set's words resolved to dictionary entries in the set's order. Neither
  is cached offline by the service worker beyond the default (`routes.fixture.json`).
- **Workspace setting:** the key `starter`, `{enabled, scope}`, read member by member with the defaults off and `base`
  (`settings/workspace-settings.json` key table). Older clients ignore it and keep it on write.
- **Deck id:** the Starter set is copied into the plain deck `d-starter-<ja|zh>` (no `source`, so no deck row shape
  changes); `decks/README.md` lists the id.
- **Catalogue keys:** `flashcards.starter.new.*`, `flashcards.starterSet.*`, `app.home.starter*`, `settings.starter.*`;
  the picture is #212's Picture hint (gated by the `visualAids.pictures` switch); Starter mode only forces its mode.

## #212 — visual aids: pictures, tone colours, character anatomy (contract 9)

- **Workspace setting:** the key `visualAids`, `{pictures, toneColors, anatomy}` booleans, all on by default, read
  switch by switch (`settings/workspace-settings.json` key table). Older clients ignore it and keep it on write.
- **New fixtures:** `aids/visual-aids.json` (rule `aids/visual-aids`: the key, the defaults, how it is read and
  written), `aids/tones.json` (rule `aids/tones`: the syllable split of a pinyin reading, the five tone contours,
  the Okabe-Ito based colour set and how it is made readable on a theme) and `aids/anatomy.json` (rule
  `aids/anatomy`: parts of a character from the components index with meanings from the character universe). The
  rules are in `aids/README.md`.
- **Hints:** the `picture` kind of `cards/hints.json` is ready: an entry offers it when `hasPicture` (an images pack
  maps it and `pictures` is on). Defaults and plans are unchanged.
- **No new route, row or pack type.** A client that draws none of these changes nothing; a client that does reads
  `GET /api/images/entries/{id}`, `GET /api/components` and `GET /api/characters` as before.
- **Catalogue keys:** `settings` gains `settings.aids.*`, `study` gains `study.aids.*`; `settings.hints.kind.pictureNote`
  now describes the ready picture hint.

## #216 — images packs: bundled pictures for words (contract 8)

- **New pack type:** `images` (format `images-svg`, `languages` like a strokes pack, uploadable, no data package),
  last in `packages/pack-types.json` (`type`, `registry` `image_packs`, `languages: "many"`, `package: null`). A
  client that lists packs meets the type in the admin list and the Sources page only.
- **New routes:** `GET /api/images/entries/{id}[?sense=N]` (signed-in users, not access tokens): the best bundled
  picture of an entry as `{"picture": {packId, concept, label, credit, license, attribution, basis, sense, score,
  svg}}` or `{"picture": null}`; and `GET /api/image-packs` (public, not access tokens): the installed packs for the
  Sources page. Neither is cached offline by the service worker (`routes.fixture.json`).
- **New fixtures:** `images/resolve.json` (rule `images/resolve`: which mapping wins for an entry, sense and
  targets) and `images/svg.json` (rule `images/svg`: the picture vocabulary, what a client must refuse, and
  `themeSvg`). The pack format and the licence position (BY-SA data in its own packs, never compiled in or bundled
  in the web build) are in `images/README.md`.
- **Clients** that do not draw pictures change nothing. A client that does calls `GET /api/images/entries/{id}`
  (web: `entryPicture`), refuses active content in the svg (`safeSvg`), draws black outlines in the text colour
  (`themeSvg`) and shows the credit (`pictureCreditLine`).
- **Amendment (v0.8.0 review, stored XSS; no contract renumbering, nothing of it was released):** the server stores
  and serves the picture's *canonical form* (`images/README.md`, "Pictures are drawings"), no longer the pack's bytes:
  a comment, `style` element, unknown element or attribute, a non-`#id` reference, an escaped `url(` and nested
  `<use>` are refused. `images/svg.json` is version 2: each valid case carries its `canonical` form (Go and web must
  produce it byte for byte) and the payloads of the review are invalid cases. A client draws created DOM nodes
  (`svgElement`), never `{@html}`.

## #215 — hints on every flashcard (contract 7)

- **New fixture:** `cards/hints.json` (rule `cards/hints`): the hint kinds (`reading`, then `picture`, a registry in
  a fixed order), the three modes (`always`, `hint`, `never`), the defaults per card kind, how the setting is read,
  the plan of one card, and the grade rule: a hint asked for with the Hint control lowers the suggested grade to
  Hard (Again stays Again; a self-graded card is suggested Hard), once, however many hints were used. Clients
  implement the plan, the rule and the recording the same way (`cards/README.md` "Hints").
- **Workspace setting:** the key `hints`, `{<kind>: {<card kind>: <mode>}}`, read cell by cell with defaults
  (`settings/workspace-settings.json` key table). Older clients ignore it and keep it on write.
- **Review event:** `meta.hints` now also counts the hints asked for with the Hint control (`events/README.md`);
  the shape is unchanged.
- **Behaviour change:** the Recall card's "Show reading" is the reading hint; its suggestion (Hard after a right
  answer with the reading shown) is now the general rule. The message `flashcards.card.showReading` is retired
  (`i18n/retired-keys.json`); the writing card's stroke button reads "Next stroke hint" (key
  `flashcards.writing.strokeHint`, replacing `flashcards.writing.hint`).
- **Catalogue keys:** the area `flashcards` gains `flashcards.hint.*`; `settings` gains `settings.hints.*`.

## #204, #63 — writing-system trainer (scripts) (contract 6)

- **Feature switch:** a fifth core feature id `scripts`, last in the order (`features/switches.json`:
  `features`, the fresh list). `GET /api/features` answers five rows; clients keep reading a missing row as on.
- **Event type:** `script`, written by the web app, one per practice answer: `{system, item, mode, ok}`
  (`events/payloads.json`, builder `scriptPayload`). The server stores it like any event; payload ids need no
  remapping on restore.
- **Activity rule:** `script` is a count rule of the feature `scripts` (`events/activity.json`: `rules`, a case), so
  every answer is a heatmap, goal and weekly-summary activity. `GET /api/stats/activity` lists it among the sources.
- **Language profiles:** the new member `writingSystems` (a list of ids, empty for no trainer) on every profile, and
  new profiles `ko` (`hangul`) and `ru` (`cyrillic`) (`languages/profiles.json`; `ko` resolved to the fallback
  before). Readers that ignore unknown members are unaffected.
- **Catalogue keys:** the key area `scripts` (`i18n/README.md`).

## #74 — "I already know this": declaration batches on known marks (contract 5)

No route, key family or fixture file changes. The reader's manual mark `known:<entryId>` (`reader/`) may now
carry three optional fields: `batch` (a ULID), `source` (`range` | `placement`) and `scope` (a label, at most
120 code points). A declaration ("everything up to HSK 3", a placement result) writes one such mark per entry
that has no live mark, all with the same `batch`; undoing it tombstones exactly the live marks still carrying
that batch. Clients that do not know the fields ignore them, keep them on rewrite and restore (the backup remap
keeps the other bytes), and treat the mark as any other. `reader/word-states.json` gains `rowCases` for the
fields. The placement test itself is client-side (pure, seeded) and has no contract.

## #36 — native device features advertised on the bridge (contract 4)

- **Bridge:** `GET /api/version` now answers `bridge: {level: 1, features: ["files", "haptics", "keep-awake",
  "local-notifications", "share", "status-bar", "tts"]}`. The level stays 1: every new piece is optional (the web
  app also runs in a browser). A shell without one of them gets the "missing in this app" warning only. The
  Android shell advertises all of them (`SHELL_BRIDGE`, `apps/android/src/firstrun/verify.ts`).
  `bridge-compat.json` is unchanged; `version.json` follows. `local-notifications` is groundwork: the reminders
  (#137-#139) use it through the device port.
- **Settings:** the workspace-settings key `gradeHaptics` (boolean, default on): the buzz when a card is graded
  (`settings/workspace-settings.json`: `keys` and `parse`). Readers ignore unknown keys, so older clients are
  unaffected.

## #137, #138, #139 — study reminders, email nudges and web push (contract 3)

- **Settings row:** new user-global keyed row `reminders` (`keyed/families.json`; parse rules and fixture
  `reminders/settings.json`): master switch (off by default), kinds, up to three local times, quiet hours (wrap
  midnight), and the channels `email`, `push`, `device`. Clients keep unknown keys.
- **Routes:** `PUT /api/reminders/facts` (the client's derived due/goal/streak/vacation snapshot per workspace; the
  server has no scheduler), `GET /api/reminders/plan?days=N` (the planned reminder slots: kind, instant, local time,
  count; the shell schedules local notifications from it; fixture `reminders/plan.json`), `POST /api/reminders/test`,
  `GET /api/push/vapid-key`, `GET|POST /api/push/subscriptions`, `DELETE /api/push/subscriptions/{id}`, and the public
  `GET|POST /api/reminders/unsubscribe?t=` (signed token, fixture `reminders/unsubscribe.json`). No access tokens.
- **Error codes:** `push_unavailable`, `no_subscription`, `too_many_subscriptions`, `delivery_failed`
  (`auth/errors.json`).
- **Email:** reminder mails carry `List-Unsubscribe` and `List-Unsubscribe-Post: List-Unsubscribe=One-Click`.
- **Version:** `version/version.json` answers `contract: 3` (then 4 with #36).

## Study modal — the saved study setup (contract 2)

- **Keyed rows:** new workspace family `study-setup` (exact key; `keyed/families.json`, three new cases). A
  user-global row of it is 400 `bad_request` on the key routes and refused alone in a push.
- **Study setup:** the row is the setup the study modal starts, saved per workspace and synced
  (`study/setup.json`, new fixture, rule `study/setup`): `{version: 1, decks: "all" | [deck id], mode, schemeId,
  levelName, cardTypes, unchecked, newLimit, reviewLimit, newOrder, typeOrder}`, read member by member, repaired
  member by member, unknown members kept on write. It replaces the web's per-tab setup and the browser keys
  `qinqin.study.cardTypes` and `qinqin.study.extraTypes`, which are no longer read or written.

## Stage 1 review — the bridge names `status-bar` (contract 2)

- **Bridge:** `GET /api/version` now answers `bridge: {level: 1, features: ["status-bar"]}` (was `[]`): the web
  app sends the theme's chrome colour to the shell's `setBars` when the shell has it (`lib/native/bars.ts`). A
  shell without `status-bar` now gets the "missing in this app" warning. `version/version.json` follows;
  `bridge-compat.json` is unchanged.

## #35 — review outbox v3 (no contract bump)

- **Outbox:** the web client's review queue moves from `localStorage` (`qinqin.study.pending.v2`) to an IndexedDB
  store with one record per review, written before the POST and committed before a review counts as saved
  (`pwa/README.md` "Outbox v3"). The item, the event, the ownership and the flush rules are unchanged, and no route
  or answer changes, so the contract version stays 1: storage is the web client's own, and a second client only has to
  keep the binding semantics, which did not change. The fixture `pwa/outbox-v2.json` is renamed `outbox-v3.json` and
  gains `migration` and `order` cases. Event writes time out after 20 s on the web.

## #154 — version, bridge and release check (contract 1)

- **Contract version:** the answer of `GET /api/version` carries `contract`, an integer that starts at 1 with this
  entry and goes up by one in each change that adds an entry a client must follow (`version/README.md`). Entries
  before this one count as contract 0.
- **Routes:** new `GET /api/version` (public: `{app: "qinqin", version, contract, bridge: {level, features}}`;
  with a full session also `commit` and `buildDate`; `Cache-Control: no-store`), and the administrator routes `GET
  /api/admin/update`, `PATCH /api/admin/update/settings`, `POST /api/admin/update/check`, no access token
  (`version/version.json`, `version/update-check.json`, new fixtures).
- **Native shell:** the compatibility rule between the server's `bridge` and the shell's own is the fixture
  `version/bridge-compat.json` (web: `bridgeCompatibility`).

## #211 — bootstrap administrator by default

- **Registration:** `POST /api/auth/register` no longer makes the first user on an empty instance the
  administrator; an instance with no users answers 403 `registration_closed` whatever its mode (an invite
  included). The server creates the first administrator before it listens.
- **Options:** `GET /api/auth/options` no longer has `bootstrap` (`auth/options.json`: the `bootstrap` case is
  gone).

## #189 — profile pictures

- **Profile pictures:** new routes `POST /api/account/avatar` (multipart field `file`; JPEG, PNG or WebP, 5 MB,
  25 megapixels and 8192 px a side, not animated; 200 `{avatarUrl}`), `DELETE /api/account/avatar`, `GET
  /api/avatars/{user}/{hash}[?size=64]` (any signed-in user; `private, no-cache`) and `DELETE
  /api/admin/users/{id}/avatar` (audited `avatar_removed`), no access token (`auth/avatar.json`, new fixture). `GET
  /api/auth/me` and the administrator user object carry `avatarUrl` (string or null; `auth/me.json`,
  `auth/admin-users.json`); the deletion previews count `avatar`. New error code `animated_image` (415);
  `photo_too_large`, `unsupported_image` and `image_too_large` now also answer the picture upload.
- **Backups:** a personal archive may hold `account/avatar.jpg` with the manifest count `avatar`; the server backup
  holds `avatars/` (`backup/README.md`).
- **auth/README.md** no longer names a Kotlin client: the Android app is the web app in a Capacitor shell.
- **Fix wave:** the picture upload also caps the decoded bytes (100 MiB, so 12.5 megapixels for a 16-bit picture;
  `image_too_large`), and an upload whose account was deleted or disabled meanwhile is 401 with nothing stored.

## #186 — AI example sentences on demand

- **AI examples:** new routes `GET/POST /api/entries/{id}/examples` (the caller's drafts; one AI call with the
  learner's own key, `{level, requestId}`, idempotent by `requestId`), `POST
  /api/entries/{id}/examples/{draftId}/keep`, `DELETE /api/entries/{id}/examples/{draftId}[?reason=]` and `DELETE
  /api/entries/{id}/sentences/{sentenceId}[?reason=]` (a kept AI example only), no access token
  (`examples/README.md`). New fixture `examples/examples.json`, new error code `examples_full` (409).
- **Sentences:** every sentence (the entry answer's `sentences`, the pull's `sentences` rows, the keep answer) has
  `ai`: `{provider, model}` for a kept AI example, else `null` (`sync/pull-page.json` shapes and rows). A backup
  line of `sentences/` carries `ai` for an AI example (optional member). The deletion previews count
  `exampleReports` (`auth/admin-users.json`).
- **Fix wave:** `GET …/examples` adds `lastRequest` and a generation's answer `requestId`; a generation that kept
  nothing is stored as a marker (answered on a retry) and leaves the earlier drafts. Readings must be in the reading
  system's letters. A kana-only segmenter match of a word written with Han counts only when the entry is its first
  candidate, for the AI examples and the cloze card alike (`cards/cloze.json`, two new cases). The backup's `ai` has
  `level` and a restore applies the live rules (`examples/README.md`).

## #185 — the conversation partner

- **Journal conversations:** new routes `GET/POST /api/journal/conversations`, `GET/DELETE
  /api/journal/conversations/{id}`, `POST /api/journal/conversations/{id}/turn` (one AI call with the learner's own
  key) and `POST /api/journal/conversations/{id}/save` (the conversation becomes an entry), all `?workspace=`,
  no access token (`journal/README.md#conversations`). New fixture: `journal/conversations.json`. New error codes
  `conversation_full` and `conversation_limit` (409). A backup carries each conversation as
  `journal:conversation:<id>`; the deletion previews count `journalConversations` (`auth/admin-users.json`).
- **Fix wave:** a turn takes `{text, turnId}` (required) and a message carries `turnId`; a retry with a stored id
  answers the stored turn. New error code `wrong_language` (422) for a reply not mostly in the workspace language.
  The transcript quotes every partner line and escapes a learner line starting with `>`
  (`journal/conversations.json` `transcripts`, replacing `transcript`).

## #199 — core features instead of code plugins

- **Journal:** entries, reviews, topic ideas and settings are typed storage with their own routes
  (`GET /api/journal/entries`, `GET/PUT/DELETE /api/journal/entries/{id}`, `GET
  /api/journal/entries/{id}/review`, `GET /api/journal/suggestions`, `GET/PUT /api/journal/settings`;
  `journal/README.md`). New fixture: `journal/entries.json`. The `qinqin-journal` plugin rows (`entry:`,
  `review:`, `suggestions`, `settings`) are gone; a backup carries the documents as `journal:entry:<id>`,
  `journal:review:<entryId>`, `journal:suggestions`, `journal:settings`. The deletion previews count
  `journalEntries`.
- **Grammar:** lesson progress is typed storage: `GET /api/grammar/progress?workspace=` lists it, `POST
  /api/grammar/progress?workspace= {packId, lessonId, score, total}` records a run; the server keeps the best
  score (`grammar/README.md`). New fixture: `grammar/progress.json`. The `qinqin-grammar` plugin rows
  (`lesson:<packId>:<lessonId>`) are gone; a backup carries the rows as `grammar:progress:<packId>:<lessonId>`.
- **Keyed rows replace plugin data:** the core's remaining rows (notes, lookups, known marks, milestones, goals,
  vacations, the home layout, the activity view, the widget options, the navigation layout, the appearance)
  live in one store without a namespace (`keyed/README.md`, new fixture `keyed/families.json`) that accepts
  only the listed key families, each in its scope. Routes: `GET /api/rows`, `GET/PUT/DELETE /api/rows/{key}`
  replace `/api/plugins/{id}/data[/{key}]` (removed). Pull collection `rows` replaces `pluginData`; the push
  member `rows` replaces `pluginData`; the row shape drops `pluginId`. A pushed row of an unknown family or in
  the wrong scope is refused alone (`dataRefused`); on the key routes an unknown key is 404 `not_found`, the
  wrong scope 400. Fixtures changed: `sync/pull-page.json`, `sync/pull-rounds.json`, `sync/push-result.json`,
  `sync/unreadable-rows.json`, `backup/remap.json` (op `row`), `settings/*.json` and `themes/appearance.json`
  (no `pluginId`), `auth/admin-users.json` (deletion preview `keyedRows`).
- **Language profiles:** new fixture `languages/profiles.json` (zh, ja, es and the fallback): what a language
  has (script, readings, segmentation, tones, strokes, kana, variants, card kinds, practice modes), resolved by
  the primary subtag. Availability checks follow it; a regional tag such as `zh-TW` now gets everything `zh`
  has (word counts, the variant label, the journal's Han check), and a language without writing or tone cards
  no longer lists them in the study setup.
- **Feature switches replace plugin states; the code plugins are retired:** `GET /api/features` lists the
  caller's switch of the four core features (`flashcards`, `reader`, `journal`, `grammar`; no row is on), `PUT
  /api/features/{id} {enabled}` stores one (`features/README.md`, new fixture `features/switches.json`). Removed:
  `GET /api/plugins`, `PUT /api/plugins/{id}/state`, the admin registry route `POST /api/admin/plugins`,
  every plugin id (`qinqin-core`, `qinqin-flashcards`, `qinqin-reader`,
  `qinqin-journal`, `qinqin-grammar`) and the plugin manifest format. The pull collection `features` (`{id,
  enabled, updatedAt}`) replaces `pluginStates`; a backup's `account.json` carries `features: [{id,
  enabled}]`. The web's study pull no longer asks for the switches.
- **Activity sources:** `GET /api/stats/activity` `sources` are `{type, feature, unit}` (no `plugin`, `label`
  or `describe`: a client words a source from its catalogue, `activity.source.<type>.*`); `events/activity.json`
  `rules` name the `feature`. The `plugin.*` catalogue keys are retired (`i18n/retired-keys.json`).
- **Deck sources:** the variant `{type:"plugin", pluginId, key}` is gone (`study/rows.json` now refuses it,
  `decks/system-deck-ids.json` drops the `d-plg-` case); migration 047 turns such a deck into a plain deck. The
  legacy codec keeps an old plugin source in `extra` (`backup/study-rows.json`). The flashcards route
  `system/plugin/...` is gone.
- **Error catalogue:** `plugin_no_data` leaves `auth/errors.json` (nothing sends it).
- **Backup format 2:** the family `plugin-data` becomes `rows` (no `pluginId`); typed study rows, journal
  documents and grammar progress travel there in their keyed form. A format 1 archive is refused
  (`backup_version_unsupported`; `backup/reject.json`). The dry-run report drops `pluginsNotInstalled`; its
  counts say `rows` for `pluginData`. The sample archive is `backup/sample-v2/`.

## #192 — one pack system on the server

No fixture changes; `packages/pack-types.json` is unchanged and still decoded by the Go and web tests. Two
answers can differ:

- **`GET /api/admin/packs`:** re-importing an unchanged components, audio or font pack (a re-seed, the same
  upload again) no longer changes its `updatedAt`, as for the other types already; nothing is rewritten.
- **`pack_invalid` detail:** a manifest that breaks two own-format rules at once (for example a lemma-rules
  pack with the format `themes-json`) now names the rule of its own type. Every other validation message is
  unchanged.

## #198 — the v0.3 compatibility layer is removed

v0.3.x clients are no longer supported.

- **Sync:** a pull without `v=2` (the legacy streaming form, `cursor=`) answers 404 `not_found`. The paged
  pull never ships a `qinqin-flashcards` row of a typed family in `pluginData`. A push item of `pluginData`
  with such a key is refused alone (`dataRefused`). Retired: `sync/legacy-pull.json`;
  `sync/push-result.json` replaces its two legacy cases with the refusal.
- **Typed study rows:** the legacy view is gone. `GET`, `PUT` and `DELETE
  /api/plugins/qinqin-flashcards/data/{key}` of a typed-family key (`card:`, `deck:`, `deckcfg:`,
  `limits:workspace`, `limits:deck:`, `fsrs:set:`, `fsrs:active`) answer 404 `not_found`, and a prefix list
  leaves such keys out. Retired: `study/legacy-view.json`. The error code `study_row_invalid` leaves
  `auth/errors.json` (nothing sends it).
- **Backups:** the keyed form of the typed rows is now only the backup format's; old-format archives (a
  v0.3.0 server's) still restore. A leftover `plugin_data` row of a typed family is never exported (a
  readable unshadowed one was), and the server no longer takes such rows over at start. `study/legacy-codec.json` moved to `backup/study-rows.json` (rule
  `backup/study-rows`, same cases).
- **Plugins and packs:** `GET /api/plugins` lists registry plugins only (no synthesized row per data pack,
  #169); a data pack's id is an unknown plugin for `PUT /api/plugins/{id}/state`, the data routes and a push.
  `packages/pack-types.json` drops its `legacyPluginRow` column. `GET /api/admin/packs` no longer lists
  sentences without a registry row (a pre-v0.2.0 import); `language_in_use` still counts them as
  `legacySentences` (own sentences, `source_pack = ''`, no longer count) and its message names each such
  pack with its removal route `DELETE /api/admin/sentences/{pack}`.
- **Web storage:** the v0.3.x review queue `qinqin.study.pending` is neither read nor removed;
  `pwa/outbox-v2.json` drops its `legacy` member and the adoption case. A pull without `v=2` is never cached
  by the service worker.
- **Scheduler:** `scheduler/limits-rows.json` drops its keyed-row `rows` cases and `scheduler/fsrs.json` its
  `paramSet` cases (the keyed `limits:*` and `fsrs:set:*` parsers went with the layer); the typed rows are
  pinned by `study/rows.json`.
