# Language profiles (`profiles.json`)

Issue #199, record 0006. One core definition per language of what the language *has*; availability checks
read it instead of comparing language codes. Reading code (pinyin, kana, deinflection, the lemma tables)
stays language code: a profile says whether a language has tones, not how to parse them.

A code resolves by its primary subtag, case-insensitive (`zh-TW`, `zh_Hant`, `ZH` → `zh`). Every code
without a profile gets the fallback (`code: "*"`).

| Member | Meaning | Decides |
| --- | --- | --- |
| `script` | `han`, `latin` or `other` | web `usesHan`: the parts search and radical filter, the weekly characters learned, the han milestones; server: the character breakdown of a word (`entryCharacters`) and the journal's script check |
| `readings` | the reading systems an entry carries (`pinyin`, `kana`; Russian `stress`, the stressed form written in the word, #709) | web `hasReadings` (the readings drawn over the text, not `stress`): the reader's Display tab (readings, ruby, fonts); the dictation card's sound readings; server: homophones, the AI examples' reading |
| `segmentation` | `dictionary` (words found by lookup, no spaces) or `spaces` | the reader's word counts and Words tab, the word salad's tokens |
| `tones` | tone practice exists | tone eligibility |
| `strokes` | the stroke player has data | the entry page's stroke player |
| `kana` | the language writes kana | server: the journal's script check (kana counts as the language's script) |
| `variants` | traditional/simplified variants | the variant label, the reader's and grammar's variant choice, the character map's note on variants |
| `cardKinds` | the card kinds a session and the setup may hold | the session's kinds, Study → card types |
| `practiceModes` | `decks`, `levels`, `characterMap` | web `hasCharacterMap`: Stats → Characters and the character-map widget; `decks` and `levels` are every language's and decide nothing today |
| `writingSystems` | the scripts the writing-system trainer teaches: `hiragana`, `katakana`, `hangul`, `cyrillic` (#204); empty for no trainer | web `writingSystemsOf`: the `scripts` feature appears in the bar, the drawer and the widget picker only when this is not empty |
| `romanisations` | the reading types that are romanisation, each with its own Show switch: `pinyin`, `bopomofo` (zh), `romaji` (ja) (#284) | web `romanisationsOf`: Settings > Study > Romanisation shows these switches; `settings/romanisation.json` |
| `folding` | how a typed answer and a search query match besides case (#709): `umlauts` (German ä ö ü ß also as ae oe ue ss), `stress` (stress marks ignored), `yo` (ё and е match each other); `stress.json` | typed answers (`cards/typed-answers.json`, web `typedSpelling.ts`); search spellings (`lang.WrittenSpellings`, `offline/search.json`) and the generic pack's plain form (`lang.FoldPlain`) |
| `genderAid` | where a noun's gender comes from: `article` (German's article reading), or empty | web: gender colours (`aids/genders.ts`), the `articles` drill, the article on a reverse card |
| `wordCounts` | the Reader reads whole words: dictionary segmentation, or a shipped lemmatizer table (de-lemma) | web: the Reader's word counts, Words tab, Read next, and the upload language of an import |
| `translation` | the translation exercises' AI review is written for the language | web: the `translation` drill applies (`practice/applies.ts`) |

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
| `stress.json` | Russian stress marks (#709): `mark` (a source's apostrophe as U+0301, never on ё or a word of one vowel, two marks kept), `strip` (U+0301 and U+0300 on Cyrillic letters), `fold` (no marks, ё as е) | `server/internal/lang/stress_test.go`, `apps/web/src/lib/languages/stress.test.ts` |
| `api.json` | `GET /api/languages`: every known language with `installed` and `kind` (#419) | `server/internal/api/contract_dictionary_test.go` (a live server), `apps/web/src/lib/api/languages.contract.test.ts` |
| `admin-api.json` | the administrator's routes: register a data-only language, the usage, remove (#419) | `server/internal/api/contract_dictionary_test.go`, `apps/web/src/lib/api/adminLanguages.contract.test.ts` |
