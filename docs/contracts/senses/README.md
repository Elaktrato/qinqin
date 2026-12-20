# Sense display (#345, #346, #503)

How a client shows the senses of a dictionary entry: which meanings come first, which come last, which are folded
behind "more", and which belong to a pinned reading.
Every client implements it identically; the server applies it where it picks one gloss for a list. Fixture:
`display.json` (rule `senses/display`; Go: `server/internal/lexicon/senses_test.go`, `lexicon.DisplaySenses`; web:
`apps/web/src/lib/entry/senseDisplay.test.ts`, `senseDisplay.ts`).

The rule is a **display rule**. Stored senses keep the order and the count the dictionary import gave them (one per
CC-CEDICT line, one per JMdict `<sense>`): picture mappings (`images/`, the `sense` column) and JMdict
cross-references ("山札・1") count stored senses, and an existing database follows the rule without a re-import.

## Input

An entry's senses in stored order (`(dictionaryId, ord, id)`, as the entry answer's `senseGroups` and the lookup
answer's `senses` list them) or in the person's dictionary order (#503: a client puts the senses of the dictionaries
in Settings → Dictionaries' order first, `settings/dictionary-prefs.json`, before it applies the rule), each with its
`tags`, its `glosses` and its `dictionaryId`, and optionally a **pinned reading** (`pinned`). The rule looks at the
dictionary only to keep a dictionary's units together (absent in a fixture case: one dictionary); a caller keeps each
unit's `sense` index to reach the rest.

Tags are JMdict's `<misc>` entity names, plus **reading tags** `reading:<value>` (#346): the importer tags each
CC-CEDICT sense with its line's reading as stored (`reading:Shū`, `reading:huáng sè`), each json-pack line's sense
with the line's own readings, and each JMdict sense with its `<stagr>` restrictions (`reading:こんにち`). A sense without a reading tag belongs to every reading. A client shows
reading tags nowhere (they are not chips). A database imported before #346 has none: a pin then changes nothing.
**Antonym tags** `ant:<xref>` (#276): the importer tags each JMdict sense with its `<ant>` cross-references
(`ant:暑い`, `ant:上・うえ・1`, the `<xref>` form). They take no part in this rule, a client shows them nowhere as
chips, and the word map (`aids/`, "Word maps") lists them as opposites. A database imported before #276 has none until
JMdict is imported again.

## The pinned reading

With a non-empty `pinned`, only the senses **of that reading** take part: a sense with no reading tag, or with a
reading tag whose value equals the pin when both are compared in lower case without white space and apostrophes
(`shuǐ` matches CC-CEDICT's `Shuǐ`; `huángsè` matches `huáng sè`; tone marks count: `hē` is not `hè`). A pin that
no sense with glosses belongs to is ignored, so a card never goes blank. Dropped senses give no unit.

## Marks

A gloss is **marked** `vulg`, `derog` or `sl` when any of these holds; the strongest mark wins (`vulg`, then `derog`,
then `sl`):

1. its sense has a JMdict tag: `vulg` → `vulg`; `derog` → `derog`; `sl`, `net-sl`, `m-sl` → `sl`;
2. a parenthesised note of the gloss (`(...)` without nested parentheses: CC-CEDICT's markers, "(slang)",
   "(vulgar)", "(derog.)", "(Internet slang)", "(sometimes derog.)") contains, ignoring case, `vulgar` or `expletive`
   (→ `vulg`), else `derog`, `pejorative` or `offensive` (→ `derog`), else `slang` (→ `sl`);
3. the gloss contains one of the `explicitWords` of the fixture as a whole word (ASCII word boundaries, ignoring
   case; "Dickens" is not "dick") → `vulg`. They catch the lines CC-CEDICT leaves unmarked: 黄色 "vulgar; lewd;
   pornographic", 鸟 diǎo "penis", 烟花 "prostitute";
4. the gloss contains one of the `vulgarCharacters` (肏 屄 屌) → `vulg`: CC-CEDICT points at them from unmarked
   lines (草 cào "variant of 肏[cao4]").

Not marks: JMdict `col` and CC-CEDICT "(coll.)" (colloquial: thousands of everyday senses), `sens` (a term some find
impolite: 外人's main sense), `euph` and "(euphemism)" (去世 "to pass away").

## Minor senses (#346)

A sense is **minor** when it has a JMdict tag of `minorTags` (`arch`, `obs`, `rare`, `dated`, `surname`; not `abbr`:
電話's "telephone (device)") or its **first** gloss starts, ignoring case, with one of `minorPrefixes`: a surname,
abbreviation, short name, variant, cross-reference ("see", "used in", "also written") or an archaic, old or
classical line (书 "abbr. for 書經", 水 "surname Shui", 云 "(classical) to say", 猫 máo "used in 猫腰"). The whole
sense is minor, its later glosses too ("Shui ethnic group"); a minor-looking gloss later in an everyday sense leaves
it everyday (喝 "to drink; variant of 嗬"). Capitalised pinyin alone does not make a line minor.

## Short senses (#373, #503)

A sense tagged **`short`** is a short meaning: a `glosses-json` dictionary (`ja-glosses-openjlpt`, Waller's glosses
via OpenJLPT) tags every sense a line's `glosses` add, with the line's reading as a reading tag (a line's `senses`,
#710, add ordinary senses: no `short` tag, the reading tag only). Its unmarked glosses are a unit of
class `short`; its marked glosses form a sensitive unit as usual. A short unit **never outranks the dictionary order**
(#503): it sorts with the everyday units of its dictionary and folds nothing, so a short-meanings pack sits where the
person placed it in Settings → Dictionaries. `short` keeps one other meaning: **the one gloss of a list** prefers it
(rule 4 below), since a list wants a one-line meaning and a server list has no person's order. A client shows the tag
nowhere as a chip.

## Units, order and folding

1. Each sense gives at most two **units**, in this order: its unmarked glosses (class `short` for a short sense,
   `everyday`, or `minor` for a minor sense; `mark` null), then its marked glosses (class `sensitive`, `mark` the
   strongest of theirs). Glosses keep their order inside a unit; a sense without glosses gives none.
2. **Order (#503):** dictionary by dictionary, in the order each dictionary's first sense comes in the input; inside
   one dictionary, its everyday and short units in sense order, then its minor units. Every sensitive unit comes after
   all of them, in the same dictionary order. A minor sense never moves out of its dictionary: a first dictionary
   that only has an archaic sense for a word still comes first.
3. **Folding:** sensitive units are `folded` unless the entry has no short, no everyday and no minor unit (a word
   whose only meaning is vulgar, 鸡巴: it is shown, marked, in the stored order). Nothing else is ever folded.
4. **The one gloss** a list shows (`gloss` in the fixture) is the first gloss of the first short unit; without one, of
   the first everyday unit; without one, of the first minor unit; else of the first unit.

## Where clients apply it

The person's order (`dictionaryOrder`), names (`dictionaryNames`) and the dictionaries left out
(`hiddenDictionaries`, `lookupHiddenDictionaries`) are read from the workspace the view belongs to: the book's for the
popup, the study session's for a card, the current one for the entry page.

- **Cards** (vocab, Starter mode, reverse, listening, dictation and speaking backs), with the card's pinned reading
  (the card row's `extra.reading`, `study/README.md`; the Starter add flow sets it from the set's `reading`): every
  dictionary open, in the person's order, its glosses under its name; the dictionaries the workspace hides and those
  off in lookups are left out (all of them shown when nothing would be left). Only the folded (sensitive) units sit
  behind a "Show n more meanings" button, each marked. A Yomitan gloss shows its structured content (`rich`,
  `yomitan/README.md`). The reverse card's front and the writing card's prompt take their glosses from the first
  unfolded units of the same senses.
- **Lookup popup and sheet** (the browser add-on's too): the units in display order. Before "Show more senses" the
  popup shows the top dictionary's units only, at most three, never a folded one; the lower dictionaries follow in
  order, three at a time. Once the senses shown span more than one dictionary, each dictionary's first sense starts
  with its name. A sensitive unit carries its mark as a chip.
- **Entry page:** every unit in display order, grouped by dictionary in the person's order, sensitive ones unfolded
  and marked (the full entry keeps them for completeness).
- **Server lists:** the `gloss` of `GET /api/starter-sets/{id}` entries (pinned to the word's `reading`), of
  `GET /api/frequency-packs/{id}/top` entries and of the nouns of `POST /api/drills/measure-words/words`, the `m` of
  `GET /api/characters`, the first gloss per dictionary of `GET /api/search` hits and of the words of
  `GET /api/entries/{id}/compounds` and `GET /api/entries/{id}/homophones` (there only folded sensitive units are
  skipped), the `gloss` of an entry's `characters` (`GET` and `PUT /api/entries/{id}`), the `glosses` of
  `POST /api/entries/bases` with `"with": ["glosses"]` (the card browser's search text; up to eight in that order) and
  the meaning of a card export (`export/README.md`; only the dictionaries of the first tier that has a gloss, the
  language read when the download ticket is issued). The server has no
  person's order: it takes the dictionaries in the caller's gloss language first (the
  `X-Qinqin-Interface-Language` header, else the account's interface language, else `Accept-Language`;
  `server/internal/api/gloss_preference.go`), then English, then the rest, each in the stored order. The glosses an
  AI example or sentence translation request is given (folded sensitive units left out) take English first, then
  the rest, whatever the caller's language, as their prompts ask for English translations. A one-gloss list applies the rule within the first of those tiers that has a gloss without a sensitive mark,
  and takes a marked one only when no tier has one; search hits list the first gloss of every dictionary in that
  order.

## Senses without meanings (#710)

A sense with no glosses gives no unit: a language-only dictionary (`ru-words`) holds its words with one such sense
each (its part of speech, its reading tag), so the word is found while the meanings come from other packs. A client
shows no row and no dictionary heading for it; an entry whose senses all lack glosses says "No meaning in
<language> yet" on its page and in the lookup popup (the interface language's name), and an entry with no senses at
all shows nothing, as before.
