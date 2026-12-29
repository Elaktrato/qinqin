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
**Dialect tags** `dial:<code>` (#1041): the importer tags each JMdict sense with its `<dial>` entity names (`dial:ksb`
for Kansai-ben, `dial:kyb` Kyoto, `dial:osb` Osaka, `dial:thb` Tōhoku…). They take no part in this rule; a client shows
each as a dialect label in the interface language ("Kansai dialect") on the word page and in the lookup popup, an
unknown code as itself. A database imported before #1041 has none until JMdict is imported again.

## The pinned reading

With a non-empty `pinned`, only the senses **of that reading** take part: a sense with no reading tag, or with a
reading tag whose value equals the pin when both are compared in lower case without white space and apostrophes
(`shuǐ` matches CC-CEDICT's `Shuǐ`; `huángsè` matches `huáng sè`; tone marks count: `hē` is not `hè`). A pin that
no sense with glosses belongs to is ignored, so a card never goes blank. Dropped senses give no unit.

## Marks

A gloss is **rude** (marked `slur`, `vulg` or `derog`) when its sense's tags or its labels say so; the strongest
mark wins (`slur`, then `vulg`, then `derog`). The owner's decisions of 2026-12-21 (#783, #789): vulgar words, slurs
and vulgar meanings stay in the dictionaries, labelled, and are never a word's first meaning; common slang is a normal
meaning. The label rules were settled by a review of two Russian teachers, two European Portuguese teachers, two
German lexicographers and an adjudicator (`REVIEW.md`).

1. **Tags:** its sense has a JMdict tag `vulg` (→ `vulg`) or `derog` (→ `derog`).
2. **Labels:** the **label notes** of the gloss are its parenthesised notes (`(...)` without nested parentheses) at
   its start ("(vulgar, slang) to come", "(Tw) (vulgar) what the hell?") and at its end ("to fuck (vulgar)",
   "Japanese (derog.) (old)"). A note in the middle ("Hintern, (derb) Arsch"; CC-CEDICT's "…; (derog.) confederate")
   describes the word after it, not the headword, and is no label. A label note is read in items (split at commas and
   semicolons) and words (runs of letters and marks, lower case). A word that starts with one of the fixture's
   `labelWords.slur` (slur, ethnophaulism, homophob-, racist, diskriminierend, rassistisch) names `slur`; of
   `labelWords.vulg` (vulg-: vulgar, vulgär and HanDeDict's "(vulg)", #799; expletive, obscen-, obszön, ordinär) `vulg`; of `labelWords.derog` (derog-,
   pejorativ-, offensive, disparag-, contemptu-, insult-, abwertend, beleidigend, abschätzig, verächtlich,
   Schimpfwort) `derog`; `labelWords.notLabels` (vulgaris, vulgare: "chard (Beta vulgaris)") name nothing. A named
   label **does not count** when, in its item, a word before it is one of `labelWords.negations` (not, non, nicht,
   kein, keine: "(non-derogatory)"), or, for `vulg` and `derog` only, one of `labelWords.qualifiers` (sometimes,
   often, can, originally, formerly, occasionally, manchmal, oft, teilweise, ursprünglich, mitunter: "(sometimes
   derog.)", "(often used disparagingly)"; "(sometimes a slur)" still counts, "(usually derogatory)", "(now
   offensive)" and "(mildly vulgar)" count), or, for `derog` only, when the note has a word of
   `labelWords.diminutives` or the gloss's text starts with one ("(pejorative, diminutive) little house",
   "diminutive of дом"): a diminutive "pejorative" is a form, not an insult.
3. **Explicit words**, only when no tag mark, no named label (counted or not) and no euphemism (a JMdict `euph` tag, a
   label note with a word of `labelWords.euphemisms`: euphemis-, verhüllend) is there: the gloss contains one of its
   language's `explicitWords` as a whole word (ASCII word boundaries, ignoring case; "Dickens" is not "dick") or one of
   the `vulgarCharacters` (肏 屄 屌) → `vulg`. They catch the lines CC-CEDICT and HanDeDict leave unmarked: 黄色
   "vulgar; lewd; pornographic", 鸟 diǎo "penis", 烟花 "prostitute", 草 cào "variant of 肏[cao4]". A label decides over
   them: "(Brazil, derogatory) prostitute" is `derog`. Since #799 the lists go **by the gloss language** (a sense's
   `glossLanguage`, absent reading as `en`; `en` and `de`, a gloss in another language has none: German "dick" is
   "thick", HanDeDict 萃 and JMdict-de 太い) and come in two parts: `always` (fuck, cunt, Fotze, Nutte …: a gloss with
   one names a vulgar word in any dictionary) and `topic` (penis, prostitute, Prostituierte, Porno …: words naming the
   topic in a neutral register), which read only a sense **without** the tag `labelled`. The importer tags every sense
   of a dictionary whose manifest says `rudeLabels` (the Wiktionary meaning packs, which label their rude senses
   themselves) `labelled`: pénis "penis", prostituta "prostitute" and prepúcio are neutral there. A client shows the
   tag nowhere as a chip. The German lists were settled by two native-German lexicographer agents and an adjudicator
   (`REVIEW.md`, #799); Penis, Vagina, Hoden and the masturbation words are no German explicit words, since HanDeDict
   glosses its neutral anatomical words with them (陰莖, 陰道, 睾丸, 手淫).

The fixture's `glossMarks` is the **label audit**: every kind of label note in the shipped CC-CEDICT and in the
Wiktionary meaning packs (#783, #779), and the reviewers' cases, each with the mark it gives (null for none).

**Register labels are not rude** (#789). Slang: a sense with a JMdict tag `sl`, `net-sl` or `m-sl` keeps its place,
its unit (short, everyday or minor) carries the mark `sl`, is never folded, and a client shows its chip ("slang"); a
gloss noted "(slang)", "(Internet slang)", "(Slang)" in its text is an ordinary gloss, its label in its text. The same
for "colloquial", "umgangssprachlich", "salopp", "derb", "coarse", "crude", "rude", "Jargon", "scherzhaft": German
"derb" (Duden: between salopp and vulgär) is coarse, not vulgar, and English Wiktionary labels the same Russian
senses "colloquial" (жрать, сдохнуть). Beside a rude label in the same note, the rude label decides ("(salopp,
abwertend)" is `derog`).

Not marks either: JMdict `col` and CC-CEDICT "(coll.)", `sens` (a term some find impolite: 外人's main sense), `euph`
and "(euphemism)" (去世 "to pass away").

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

1. Each sense gives at most two **units**, in this order: its glosses that are not rude (class `short` for a short
   sense, `everyday`, or `minor` for a minor sense; `mark` `sl` for a sense with a JMdict slang tag, else null), then
   its rude glosses (class `sensitive`, `mark` the strongest of theirs: `slur`, `vulg` or `derog`). Glosses keep their order inside a unit; a sense without glosses gives none.
2. **Order (#503):** dictionary by dictionary, in the order each dictionary's first sense comes in the input; inside
   one dictionary, its everyday and short units in sense order, then its minor units. Every sensitive unit comes after
   all of them, in the same dictionary order. A minor sense never moves out of its dictionary: a first dictionary
   that only has an archaic sense for a word still comes first.
3. **Folding:** sensitive units are `folded` unless the entry has no short, no everyday and no minor unit (a word
   whose only meaning is vulgar, 鸡巴, or a slur, москаль: it is shown, marked, in the stored order). Nothing else is
   ever folded: a slang unit is not.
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
  behind a "Show n more meanings" button, each marked; the button names the strongest mark it hides ("Show 1 more
  meaning · vulgar", #789). A Yomitan gloss shows its structured content (`rich`,
  `yomitan/README.md`). The reverse card's front and the writing card's prompt take their glosses from the first
  unfolded units of the same senses.
- **Lookup popup and sheet** (the browser add-on's too): the units in display order. Before "Show more senses" the
  popup shows the top dictionary's units only, at most three, never a folded one; the lower dictionaries follow in
  order, three at a time; when folded units are behind it, "Show more senses" names the strongest of their marks
  (#789). Once the senses shown span more than one dictionary, each dictionary's first sense starts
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

## Search from a meaning (#789)

`GET /api/search` and the device's search (`offline/`) find a word by a meaning in their gloss tier. A word found
there only by rude glosses (the marks above, of the glosses that hold the query: the server's substring, the device's
whole-word prefix) ranks after every other word of the gloss tier, whatever its rank, and the hit carries `mark`
(`slur`, `vulg` or `derog`, the strongest of those glosses) and, as its glosses, the rude gloss that matched (the first of
each dictionary) instead of the first gloss: the row shows the meaning it was found by, with a "slur", "vulgar" or
"derogatory" tag before it. A word found by a plain meaning too is ranked and shown as before. Slang is a normal
meaning. The server reads at most 2,000 matching senses for the tier (`glossScan`, best ranked first) to tell the two
apart. Fixtures: `dictionary/search.json` (`searchMeaning`), `offline/search.json` (the `#789` cases).

## Senses without meanings (#710)

A sense with no glosses gives no unit: a language-only dictionary (`ru-words`) holds its words with one such sense
each (its part of speech, its reading tag), so the word is found while the meanings come from other packs. A client
shows no row and no dictionary heading for it; an entry whose senses all lack glosses says "No meaning in
<language> yet" on its page and in the lookup popup (the interface language's name), and an entry with no senses at
all shows nothing, as before.

Such a word carries no label: nothing in a language-only pack says that a word is vulgar or a slur, so a word shown
without any meaning (no meaning pack of the server has it) is shown unlabelled (#789). The Wiktionary word pack
`ru-words-wiktionary` takes its words from the same extract as `enwiktionary-ru-en`, which always holds their
labelled meanings; the Top decks keep мат and slurs out (`ru-frequency`'s stoplist). A register flag on the
language-only sense is a follow-up.
