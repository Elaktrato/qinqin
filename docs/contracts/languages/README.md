# Language profiles (`profiles.json`)

Issue #199, record 0006. One core definition per language of what the language *has*; availability checks
read it instead of comparing language codes. Reading code (pinyin, kana, deinflection, the lemma tables)
stays language code: a profile says whether a language has tones, not how to parse them.

A code resolves by its primary subtag, case-insensitive (`zh-TW`, `zh_Hant`, `ZH` → `zh`). Every code
without a profile gets the fallback (`code: "*"`).

| Member | Meaning | Decides |
| --- | --- | --- |
| `script` | `han`, `latin` or `other` | web `usesHan`: the parts search and radical filter, the weekly characters learned, the han milestones; server: the character breakdown of a word (`entryCharacters`) and the journal's script check |
| `readings` | the reading systems an entry carries (`pinyin`, `kana`; Russian `stress`, the stressed form written in the word, #709; Lithuanian `stress` too, the accented spelling with its acute, grave or tilde, #206, `accents.json`; Korean `pron`, the standard pronunciation in Hangul, #209: 학교 [학꾜], never a romanisation) | web `hasReadings` (the readings drawn over the text, not `stress`): the reader's ruby size and Han fonts; `hasInWordReadings` (`stress`, #719): the word drawn with its marks on every screen, the Reader's stress marks (readings default `always`), never a reading row or hint; the dictation card's sound readings; server: homophones, the AI examples' reading |
| `segmentation` | `dictionary` (words found by lookup, no spaces) or `spaces` | the reader's word counts and Words tab, the word salad's tokens |
| `tones` | tone practice exists | tone eligibility |
| `strokes` | the stroke player has data | the entry page's stroke player |
| `kana` | the language writes kana | server: the journal's script check (kana counts as the language's script) |
| `variants` | traditional/simplified variants | the variant label, the reader's and grammar's variant choice, the character map's note on variants |
| `cardKinds` | the card kinds a session and the setup may hold | the session's kinds, Study → card types |
| `practiceModes` | `decks`, `levels`, `characterMap` | web `hasCharacterMap`: Stats → Characters and the character-map widget; `decks` and `levels` are every language's and decide nothing today |
| `writingSystems` | the scripts the writing-system trainer teaches: `hiragana`, `katakana`, `hangul`, `cyrillic` (#204); empty for no trainer | web `writingSystemsOf`: the `scripts` feature appears in the bar, the drawer and the widget picker only when this is not empty |
| `romanisations` | the reading types that are romanisation, each with its own Show switch: `pinyin`, `bopomofo` (zh), `romaji` (ja) (#284) | web `romanisationsOf`: Settings > Study > Romanisation shows these switches; `settings/romanisation.json` |
| `folding` | how a typed answer and a search query match besides case (#709): `umlauts` (German ä ö ü ß also as ae oe ue ss), `stress` (stress marks ignored), `yo` (ё and е match each other); `stress.json`. Portuguese (#735, `diacritics.json`): `diacritics` (search ignores accents, tilde and cedilla; a typed slip in them is right with a correction unless the dictionary has another word that differs from the answer only in them), `ao1990` (a spelling from before the 1990 agreement is found and accepted as today's: acção is ação). Lithuanian (#206, `accents.json`): `accents` (the acute, grave and tilde of the accented spelling ignored) and `diacritics`, which in Lithuanian also folds the letters' own ogonek, caron, dot and macron for search (zmogus finds žmogus; a typed answer without them is corrected unless the form index has the form as typed: ranka for ranką is another form). Russian: `pre1918` (a Reader lookup of a word printed before the 1918 reform reads today's spelling: хлѣбъ is хлеб; `lemma/README.md`, "Older Russian spellings") Korean (#209, `hangul.json`): `hangul` (search in NFC; a form's search key is its Revised Romanization, `lang.FormKey` in `forms.fold`, which a query typed in Latin letters finds, `lang.QueryFold`: `saram` finds 사람; an initial-consonant query finds the forms that begin with syllables of those initials, `lang.HangulInitialQuery`: `ㅅㄹ` finds 사랑) | typed answers (`cards/typed-answers.json`, web `typedSpelling.ts`); search spellings (`lang.WrittenSpellings`, `offline/search.json`), the form keys (`lang.FormFold`, `forms.fold`), the older spellings (`lang.CurrentSpellings`; the Reader's `lang.OlderSpellings`, and search's `lang.PreReformSearchSpellings`, the readers of `pre1918`) and the generic pack's plain form (`lang.FoldPlain`) |
| `genderAid` | where a noun's gender comes from: `article` (German's article reading), `grammar` (Russian, #721, and Portuguese, #745: the entry's `grammar` attr, `inflection/grammar.json`), or empty | web: gender colours (`aids/genders.ts`); `article`: the `articles` drill and the article on a reverse card; `grammar`: the gender's name on the word page and cards (`entry/WordFacts.svelte`, `entry/CardGrammar.svelte`); the `genders` drill follows `grammarDrills` |
| `wordCounts` | the Reader reads whole words: dictionary segmentation, or a shipped lemmatizer table (de-lemma) | web: the Reader's word counts, Words tab, Read next, and the upload language of an import |
| `translation` | the translation exercises' AI review is written for the language | web: the `translation` drill applies (`practice/applies.ts`) |
| `compounds` | a word of an alphabet that no entry matches whole is read as a compound of dictionary words (Hundehütte → Hund, Hütte); every language but Portuguese (#735), whose hyphenated words and clitics are read otherwise (Portuguese plan P3), and Korean (#209), whose words are stems with particles and endings, read by its lemmatiser, not cut into dictionary pieces | server: `lookup.Parts` (word mode) |
| `grammarDrills` | the grammar drills that read the language's own drill data (#722): `genders` (a noun's gender, m, f or n), `aspect-pairs` (a verb's aspect partner) and `case-endings` (a noun's case in a sentence frame); Russian has all three; Portuguese (#746) has `genders` (by the article o or a), `plurals` (a noun's plural in -ão, -l or -m) and `verb-forms` (a verb's form for a tense and person); the others none | web: the drills apply (`practice/applies.ts`); their data is `lib/features/practice/grammarData/<language>.json` |
| `ipa` | the dictionaries give IPA transcriptions as readings of type `ipa` that follow the workspace's Show IPA on cards setting (`settings/ipa-cards.json`); Portuguese only (#745), German's IPA stays a plain reading | web: never a hint on a card's front, shown with the answer unless the setting is `never` (`languages/ipaCards.ts`); the first one in the lookup popup; Settings > Reading aids shows the setting |
| `hanja` | the language writes words of Chinese origin in Hangul and keeps their Han characters (Hanja) in the word entry's `origin` attr; Korean only (#209, K9) | server: a search of Han characters only also finds the words whose origin holds them, source `origin` (學 finds 학교, 학생; the origins that begin with the query first, then by rank); web: a character page lists those words ("Words written with 學 in Hanja") instead of the words that start with the character |

The fallback is the plain set: no readings, space segmentation, no tones, strokes, kana or variants, the card
kinds `vocab`, `sentence`, `reverse`, `cloze`, decks and levels. The Spanish demo is exactly that with
`script: "latin"`. Grammar lessons are not in a profile: they come from grammar packs of any language.

## How to add a language

1. Add its profile to `profiles.json` (and a `resolve` case), then the same row to
   `server/internal/lang/profile.go` and `apps/web/src/lib/languages/profiles.ts`; both tests compare the table
   with the fixture.
2. Install its data packs (dictionary, levels, sentences; `packages/`). A language without a code pack is
   data-only (`lang.KindData`), like Spanish.
3. Reading code (a tokenizer, readings, deinflection) is a code pack in `server/internal/lang` (`Register`)
   and only needed when `segmentation` is `dictionary` or the language has readings.

| File | Rule | Decoded by |
| --- | --- | --- |
| `profiles.json` | the profiles and how a code resolves | `server/internal/lang/profile_test.go`, `apps/web/src/lib/languages/profiles.test.ts` |
| `stress.json` | Russian stress marks (#709): `mark` (a source's apostrophe as U+0301, never on ё or a word of one vowel, two marks kept), `strip` (U+0301 and U+0300 on Cyrillic letters), `fold` (no marks, ё as е), `apply` (#719: a stressed spelling's marks written into the text as written, its case kept, ё and е apart; the code points marked) | `server/internal/lang/stress_test.go`, `apps/web/src/lib/languages/stress.test.ts` |
| `diacritics.json` | Portuguese folding (#735): `strip` (acute, grave, circumflex, tilde, diaeresis and cedilla off a Latin letter), `formFold` (a written form's search key, empty outside a language that folds diacritics), `currentSpellings` (the current spellings of a spelling from before 1990: a silent c or p after a vowel and before c, ç or t dropped) | `server/internal/lang/diacritics_test.go`, `apps/web/src/lib/languages/diacritics.test.ts` |
| `hangul.json` | Korean Hangul (#209): `decompose`/`compose` (a syllable block's jamo), `initials` (초성), `batchim`, `normalize` (NFC), `romanize` (the Revised Romanization, every case an example of the 2000 notice; `unsupported` its examples the spelling does not show; `extra` common words), `searchKey` (a form's key), `queryKey` (a Latin query's key), `initialQuery` (initial-consonant queries, also mixed with syllables) | `server/internal/lang/hangul_test.go`, `apps/web/src/lib/languages/hangul.test.ts` |
| `hangul-input.json` | The on-screen Hangul keyboard's 2-set (두벌식) composition (Korean plan K11): the text a sequence of jamo keys writes, with Space ending a block and ⌫ taking back one jamo (ㅎㅏㄴ → 한, ㅎㅏㄴㅏ → 하나, ㄱㅏㅂㅅ → 값, ㄷㅏㄹㄹ → 달ㄹ, ㄱㅗㅏ → 과); every value is how a standard Korean 2-set input method composes, following the orthography's syllable structure, not this code. Web only: the server has no keyboard | `apps/web/src/lib/languages/hangulInput.test.ts` |
| `REVIEW.md` | the teacher review of the Portuguese matching rules (#735): what was applied, and what waits for which item | — |
| `api.json` | `GET /api/languages`: every known language with `installed` and `kind` (#419) | `server/internal/api/contract_dictionary_test.go` (a live server), `apps/web/src/lib/api/languages.contract.test.ts` |
| `admin-api.json` | the administrator's routes: register a data-only language, the usage, remove (#419) | `server/internal/api/contract_dictionary_test.go`, `apps/web/src/lib/api/adminLanguages.contract.test.ts` |
