# Lemmatizer rule tables (issue #165)

One language-neutral engine turns an inflected surface into its possible dictionary forms by chained
suffix rewrites, driven by a **rule table** per language. Every language fact lives in the table; a client
(the Go server today, Android #36) implements the engine below once and runs any table. Design:
`docs/superpowers/specs/2026-11-22-ja-lemmatizer-design.md`.

Owner code: `server/internal/lemma` (engine, `tables/<lang>.json` embedded in the binary),
`server/internal/lang` (the `Deinflector` seam: `Ja` runs `ja.json`; a language with a table but no code
pack gets a generic pack with its table), `server/internal/lookup` (probes, word-class check, compounds,
ranking keys), `server/internal/segment` (the boundary rule), `server/internal/lemmapack` (rule-table packs, below). The web app does not run the engine: it reads
`/api/segment` and `/api/lookup` (`reader/` contract).

Fixtures:

- `ja.rules.json` — the Japanese table, byte-identical to `server/internal/lemma/tables/ja.json`.
- `deinflect.json` — Japanese table cases: each `expect` candidate (`form`, `class`, `reasons` in
  application order) must be among `Deinflect(surface)`, no candidate may have a form in `reject`, and
  `none: true` means no candidate at all.
- `parse.json` — whole files a decoder must accept or refuse: one JSON object only (no trailing data), no
  duplicate key in any object, no unknown key.
- `budget.json` — the work budget of one Deinflect call, counted unit for unit, and where a smaller budget
  stops it ("Bound").
- `package.json` and `package.qqpkg` — a `lemma-rules` package the server's builder wrote and its one
  `lemma_rules` row (Go: `server/internal/datapkg/lemma_package_fixture_test.go`; web:
  `apps/web/src/lib/packages/lemmaRules.contract.test.ts`, the Reader popup's offline match, #455).
- `segment.json` — a small lexicon and texts with the tokens the server must produce (boundaries, lemma,
  reason chain, first entry).
- `forms.json` — form index packs ("Form index packs" below): the limits, the key a form is stored and looked up by,
  the labels of grammemes, whole `forms-tsv` files a reader accepts or refuses, and lookups through one index.
- `pt-forms.json` — European Portuguese (#741, "Portuguese grammemes" and "Portuguese clitics" below): the labels of
  the Portuguese grammemes, `forms-tsv` files of language `pt`, lookups through a Portuguese index with the clitic rule
  table `plugins/data/pt-lemma/rules.json` in effect, the forms that differ from a word only in their marks
  (`others`), and the work and candidates of that table on clitic words (`budget`, run by the Go and the web engine).
- `ko.json` — Korean (#209, "Jamo tables" and "Korean table" below): decomposition into conjoining jamo and composition
  back, deinflections of the bundled table `plugins/data/ko-lemma/rules.json` derived from the grammar (each `expect`
  candidate with its reasons, `reject` forms), and the table's work and candidates on hard words (`budget`).

Go: `server/internal/lemma/contract_test.go`, `server/internal/lemma/budget_test.go`, `server/internal/segment/contract_lemma_test.go`,
`server/internal/lemmaforms/contract_test.go`, `server/internal/lookup/forms_contract_test.go`; Portuguese:
`server/internal/lemmaforms/pt_contract_test.go`, `server/internal/lookup/pt_contract_test.go`,
`server/internal/lemma/pt_budget_test.go`; Korean: `server/internal/lemma/ko_contract_test.go`; web:
`apps/web/src/lib/offline/lemma.test.ts` (the `budget` cases, the `parse.json` cases and `ko.json`).

## Table format (`format: 3`)

```jsonc
{ "format": 2,                 // engine format; a new field, match mode or predicate bumps it
  "language": "ja",            // language code; the file is tables/<language>.json
  "version": "2026-11-22",     // table version (informational)
  "maxDepth": 5,               // rules chained on one surface, 1..8
  "classes": {                 // word classes, by name
    "v1": {"tags": ["v1", "v1-s"]},   // matches a sense POS tag exactly
    "v5": {"prefixes": ["v5"]},       // or by prefix (v5r, v5k-s, ...)
    "w":  {"any": true},              // every entry (dictionaries without POS); not with tags/prefixes
    "masu": {}                        // intermediate: no POS ever matches
  },
  "compounds": [{"suffix": "する", "class": "vs", "stem": {"anyOf": [{"minRunes": 2}, {"notOnly": "kana"}]}}],
  "hints": {"expressionPos": ["exp"], "particlePos": ["prt"],   // POS tags the ranking/boundary rules read
            "readingScript": "kana", "readingType": "kana",   // text only in this script is also looked up by reading
            "keepWhole": ["に基づいて", "にもとづいて"]},       // format 2: surfaces the boundary rule keeps whole
  "rules": [{"from": "ました", "to": "ます", "reason": "past", "out": "masu"}] }
```

A table file is exactly one JSON object (whitespace around it is fine; anything after it is refused) and no
object in it may name a key twice. Unknown keys, an unknown class in `out`/`in`/`compounds`, an unknown `match` or script, an empty predicate,
an empty `from` or `reason`, an empty `keepWhole` entry, `maxDepth` outside 1..8 or a `format` outside 1..3 reject
the whole table. An engine reads every format from 1 up to its own: format 2 added `hints.keepWhole` and the rule
flag `chainOnly`; format 3 added the table flag `jamo`, the stem predicate `lastIn` and the scripts `jamo-vowel` and
`jamo-final` ("Jamo tables" below). A table of an older format stays valid, and one that uses a later format's
feature is rejected ("jamo, lastIn and the jamo scripts need format 3").

## Rules and chaining

A rule `{from, to, reason, in?, out, match?, stem?, chainOnly?}` rewrites a form ending in `from` to
`stem + to`, where `stem` is the form without `from`; the new form has class `out`.

- `match`: `suffix` (default) needs a non-empty stem; `suffix-or-whole` also matches the whole form;
  `whole` matches only the whole form.
- `stem`: a predicate the stem must satisfy (below).
- `chainOnly` (format 2): the rule never applies at depth 0 (to the surface), only to a form an earlier
  rule produced: ないで → ない applies inside 食べないでください but not to the ないで of 高くないです.
- `in`: at depth > 0 a rule applies to a form only when the form's class is in `in`. At depth 0 (the
  surface) every rule applies; a rule without `in` therefore applies only to the surface.
- **Deinflect(surface)**: breadth-first from the surface. Depth d (0-based, d < `maxDepth`) applies every
  rule, in table order, to every form produced at depth d−1, in production order. A candidate (form,
  class) is kept the first time it is produced and never when its form equals the surface. Output order:
  depth, then the order of the form it came from, then rule order. Each candidate carries `reasons`, the
  reasons of its chain in application order (the rule applied to the surface first); the server's
  single `reason` string joins them innermost first (`polite past` for `[past, polite]`).
- **Bound:** one Deinflect call stops as soon as it has produced **64 candidates** (`MaxCandidates`), or when
  a cost no longer fits its **work budget of 4,096 units** (`MaxWork`), and returns the candidates produced so
  far, in the output order above. Every format; no table field. Costs:
  - a rule is **considered** for a form only when its `from` ends in the form's last code point (other rules
    are free); each considered (form, rule) pair costs **1**, before the class and `chainOnly` gating;
  - a pair that passes the gating costs **ceil(runes(from) / 8)** more for its suffix comparison;
  - a predicate leaf costs **1 + ceil(scanned / 8)**: `minRunes n` scans min(stem runes, n), `notOnly` the stem's
    runes up to and including the first one outside the script (all of them when there is none), `lastIn` one rune
    (none for an empty stem), a `notSuffix` entry its own runes. A predicate is evaluated in this order and stops
    early: `minRunes`, `notOnly`, `lastIn`, each `notSuffix` entry, the `allOf` children until one is false, the
    `anyOf` children until one is true.
  A cost that does not fit stops the call at once (nothing of it is spent); a predicate cut short produces no
  candidate. **Growth cap:** a candidate longer than the surface plus **64** code points (`MaxGrowth`) is dropped
  (free, not expanded). The Japanese table produces at most 15 candidates and spends at most 1,070 units on the
  fixture texts, so neither bound changes its output. `budget.json` pins the counting unit for unit (an engine
  takes the budget as a parameter for it).
- A candidate is a dictionary form only when an entry's sense has a POS tag of its class
  (`classes`); intermediate classes never match.

### Stem predicates

An object; every key present must hold. `minRunes n`: at least n code points. `notOnly <script>`: at
least one code point outside the script (so false for an empty stem). `lastIn <script>` (format 3): the stem's last
code point is in the script (false for an empty stem). `notSuffix [s...]`: ends in none.
`allOf [p...]`, `anyOf [p...]`: nested predicates. Scripts: `kana` (hiragana, katakana, `ー`), `hiragana`,
`katakana` (with `ー`), `han`, `latin`; format 3 adds `jamo-vowel` (medial vowels U+1161–U+1175) and `jamo-final`
(final consonants U+11A8–U+11C2). The script list is fixed by the engine, not by a table: a language needing another
script (Cyrillic) needs an engine change in every client and a format bump.

### Jamo tables (format 3)

Korean endings split syllables: 갔다 is 가 + ㅆ다, 먹어 is 먹 + 어, 가요 the stem 가 with the ending 아 merged in. A table
with `"jamo": true` therefore works on **conjoining jamo**:

- **Decompose**: every precomposed Hangul syllable (U+AC00–U+D7A3) becomes its leading consonant (U+1100–U+1112),
  vowel (U+1161–U+1175) and, when it has one, final consonant (U+11A8–U+11C2); every other code point stays. The
  surface is decomposed before the first rule; the table's rule `from`, `to` and stem `notSuffix` entries are
  decomposed once when the table is read (after the limits are checked as written). `compounds` and
  `hints.keepWhole` are not decomposed.
- **Compose**: every candidate's form is composed back before it is returned: a leading consonant and a vowel, with
  a following final consonant when there is one, become their syllable; anything else stays as it is.
- The rule engine is unchanged and works on the decomposed text: the last code point of a form, the runes of `from`
  and of a `notSuffix` entry, `MaxGrowth` and the check that a candidate differs from the surface all count jamo.

`ko.json` pins decomposition and composition case by case.

## Limits

A table over any limit is rejected as a whole, like an unknown key (every format; the built-in tables obey
them too). Lengths count code points.

| Item | Limit |
| --- | --- |
| `language` | a lowercase language code: `^[a-z]{2,3}(-[a-z0-9]{2,8}){0,2}$` |
| `version`, a rule's `reason` | 64 |
| `rules` | 1,024 |
| `classes` | 64; a class name, a tag or prefix 32; `tags` + `prefixes` of one class 256 |
| `compounds` | 64 |
| a rule's `in` | 64 classes |
| `from`, `to`, a compound `suffix`, a `notSuffix` or `keepWhole` entry | 32 |
| `hints.keepWhole` | 2,048 entries |
| `hints.expressionPos`, `hints.particlePos` | 64 entries each, each 32; `readingType` 32 |
| stem predicate | nesting 4 levels (a predicate alone is level 1); `allOf`, `anyOf` 16 children each; `notSuffix` 256 entries; `minRunes` 0..64 |
| all predicates of a table (rules and compounds) | 4,096 predicates (each nested one counts) and 4,096 `notSuffix` entries in total |

A rule-table pack's `rules.json` is at most 1 MiB ("Rule-table packs" below).

## Compounds

**Lookup bounds.** One lookup window (up to 12 code points, every prefix) is bounded too: the Deinflect calls
of its prefixes share **8,192 units** (each prefix's call gets what is left, at most `MaxWork`; once spent, the
remaining prefixes are looked up exactly only), the compound stem checks of the window share **4,096 units**, a
prefix gets at most one compound probe per (stem, class), and the window keeps at most **128 probes** (later ones
are dropped). The Japanese table needs at most 45 probes and 2,246 units per window on the fixture texts.

**Request budget.** All windows of one segmentation (`/api/segment`, a client segmenting a text) share **16,000,000
units**: a window may start its two budgets with at most what is left, and its Deinflect units, compound units
and **16 units per probe beyond the prefix itself** (a deinflected form or a compound stem: one more dictionary
term) are then taken off. Once nothing is left, every later window of the text is matched **exactly** (no
deinflection, no compounds): the result is deterministic and the request still succeeds. The Japanese table
spends about 1.8 million Deinflect units on 5,000 runes of grammar-pack examples with no dictionary match at all
(a window at every rune, its worst case). A single lookup (`/api/lookup`, `/api/segment/at`) has the window
bounds only.

For a **deinflected** candidate of a compound's `class` whose form ends in its `suffix` with a non-empty stem
that satisfies the compound's optional `stem` predicate, the stem is looked up too, with the same class
requirement: 勉強しています → 勉強する → 勉強 (JMdict tags `vs` on the noun). The dictionary form itself is not
folded: 勉強する as written is 勉強 + する, two tokens (an exact compound would compete at chain length 0 with
real する-verb entries such as 愛する and 察する). The Japanese stem predicate admits a kanji stem of any length (愛する), a katakana stem of two
(メモする) and a hiragana stem of three or more (ちゃんとする), not すし (す + し) or こうしている (稿 + している).
The match's `lemma` stays 勉強する; `/api/segment` reports `stem: "勉強"` (`reader/` contract).

## Reading lookups

When `hints.readingScript` is set, a prefix written only in that script (engine script list above) is also
looked up by `NormalizeReading(readingType, prefix)` against the plain form of the dictionary's readings of
that type (Japanese: kana text by kana readings, katakana folded to hiragana). Without it a language matches
written forms only. Two rules outside the table stay with the language code (they are about selection and
display, not lemmatization): which letters can start a word (Latin letters never in zh/ja) and that a
Japanese form match shows the matched written form as the headword.

## Alphabetic languages (word mode)

Text in an alphabet that writes spaces between inflected words — a letter of the Latin, Greek or Cyrillic script —
is read **a whole word at a time** in every language but Chinese and Japanese (`server/internal/lookup/words.go`;
German is the first, with the `de-lemma` table). Han, kana and Hangul keep the prefix rules above (a Korean
word in a window of 12 code points, every prefix deinflected by the `ko-lemma` table).

- **The word** around an offset: the run of letters and combining marks holding it, a hyphen (`-`, U+2011) between
  two of them included (`E-Mail-Adresse`); at most **48** code points (`MaxWordRunes`, the web's `LOOKUP_WORD`). A
  lookup at any offset of the word answers for the word, so the web sends the word and the offset in it.
- **A whole match**: the prefixes of the word from its start are probed longest first, each as written, then in
  lower case, then capitalised (`Der` → `der`, `ZIMMER` → `Zimmer`), each spelling followed by its deinflections. The
  word matches only by a probe of its full length — never `Kinder` inside `Kindergarten`. A spelling other than the
  written one ranks after the written one right after the matched length (`Essen` the noun before `essen`), except
  at the **start of a sentence**, where the capital says nothing and the lower-case spelling ranks first and the
  written one after it (`Ich esse` → `ich` before the noun `Ich`; `Dort` → `dort`, not `Dorn` read as a present of
  `dornen`). A word starts a sentence when only white space, quotes, brackets or dashes stand between it and the
  start of the text, a line break, `.`, `!`, `?`, `…` or `:` (a compound's parts never do).
- **A compound**: a word of at most **32** code points (`MaxCoverRunes`) that matches nothing whole is read as the
  fewest parts of at least **3** code points (`MinPartRunes`), each a whole match of its text (so a part's
  deinflection drops a linking element: `Hunde|hütte` → `Hund`, `Hütte`; `Arbeits|zimmer` → `Arbeit`), hyphens between
  parts skipped; on a tie the longer first part. A word the parts do not cover (`beinahe`: `Bein` + `ahe`) stays
  unmatched. A lookup answers the part under its offset; segmentation (`/api/segment`) gives each part as a token.
- **Bounds**: as for any window above; the probes of a word are one window. Segmentation prefetches whole words
  only (and the pieces of an elided word, "Elided words"); a compound's parts are read when a word matches nothing
  whole.
- **No compounds** (#735, #741): in a language whose profile reads no compounds (`languages/profiles.json`
  `compounds: false`, Portuguese) only a whole match counts, so only the whole word is probed (as written, in lower
  case, capitalised, each with its deinflections): no work goes to its prefixes.

## Elided words

A language whose profile has **`elision`** (`languages/profiles.json`; Italian and French; English for its contractions, below) writes a word cut short before a
vowel with an apostrophe joined to the next word (*l'uomo*, *dell'acqua*, *c'è*, *un'amica*; French *l'homme*, *qu'il*, *j'ai*) or ends a word with one (*po'*,
*di'*). The dictionaries write such a word with its apostrophe, as its own headword (*l'*, *dell'*, *po'*:
`server/internal/lookup/words.go`, `elidedParts`).

- **The word**: in word mode an apostrophe — `'` (U+0027) or `’` (U+2019) — right after a letter belongs to the
  word (`WordSpan`, the web's `wordSpan` in `lookupWindow.ts`): *l'uomo* and *po'* are one word each,
  *l''uomo* ends after the first apostrophe, and a leading apostrophe (*'ndrangheta*) is not part of it. In every other
  language an apostrophe ends the word, as before. A lookup at such an apostrophe answers the piece it ends (the web
  sends the word with the offset of the letter before it; in English an apostrophe before a letter starts the clitic
  instead, "English contractions" below). The modifier letter apostrophe `ʼ` (U+02BC) is a letter, part of
  a word in every language, and is not read as an apostrophe here.
- **Probes** write a typographic apostrophe as `'`: *l’uomo* finds *l'* (the offline lookup does the same), and so
  do the form index keys (*di’* is keyed *di'*).
- **A whole match first**: the word is looked up whole, as any word (*aujourd'hui*, *po'*).
- **The pieces**: a word no entry matches whole is cut after each apostrophe followed by a letter, the apostrophe
  kept with the piece before it (*l'* | *uomo*, *dell'* | *acqua*, *qu'* | *aujourd'* | *hui*). From the first piece
  on, the longest run of pieces that an entry matches whole is a part (*qu'* + *aujourd'hui*); a piece that starts no
  matching run is skipped (no part: *xyzzy'acqua* gives only *acqua*). Since the French profile the word is also cut
  at each hyphen between two letters, the hyphen in neither piece, so the pronoun a question or an imperative joins
  with a hyphen is read on its own (*dit* + *il*, *qu'* + *est* + *ce*, *donne* + *moi*; *mange-t-il* gives *mange* and
  *il*, the euphonic *t* between two hyphens being no piece, though fr-words has a *t*; *va-t'en* gives *va*, *t'* and *en*), while a word an entry writes with its hyphen stays one (*peut-être*,
  *a-t-il*). A run that ends the word in an apostrophe is
  also tried without it, so a closing quotation mark is dropped (*'parola'* finds *parola*). A word of more than
  **6** pieces is read whole only. A lookup answers the part under its offset; segmentation (`/api/segment`) gives
  each part as a token. Its prefetch reads each single piece (and a last one without its apostrophe) with the word;
  a run of several pieces (*aujourd'hui* of *qu'aujourd'hui*) is read when the lookup asks for it.
- **English contractions** (`elision` on the English profile too): English cuts the other way, and only before its
  clitics. The pieces start at an apostrophe between two letters that is followed by *s*, *ll*, *ve*, *m*, *re* or
  *d*, the apostrophe kept with the piece after it, as en-words writes the clitics (*it* | *'s*, *we* | *'ll*, *they* |
  *'ve*), and *n't* is cut before its *n* when a verb that takes it is left (*did* | *n't*; *ain't* and *shan't* are not
  cut). A clitic no entry is written as reads as its full word, the part still the clitic as written: *n't* as *not*,
  *'re* as *are*, *'d* as *would* and *had* (the clitics en-words lacks; it has *'s*, *'ll*, *'m* and *'ve*: *didn't* gives *did* and *not*, *you're*
  *you* and *are*, *I'd* *I* and *would* and *had*). The prefetch reads those full words with the pieces. Any other apostrophe cuts nothing: *O'Brien*, *ma'am* and *rock'n'roll* are read whole or not at all.
  A contraction en-words has whole is found whole first (*don't*, *can't*, *o'clock*), a closing apostrophe is
  dropped as above (*students'*), and English cuts at no hyphen (a hyphenated word no entry has stays unmatched, as
  before). A lookup at a clitic's apostrophe answers the clitic (*'s*), so the web sends the offset of the apostrophe
  itself; at a closing apostrophe it answers the piece it ends. An apostrophe that opens a word (*'cause*) is never a
  clitic.

## Separable verbs

In a German main clause a separable verb leaves its particle at the end of the clause: "Er **steht** um sieben
**auf**" is `aufstehen`, "Ich **mache** die Tür **zu**" is `zumachen` (`server/internal/lookup/separable.go`).

- **The particles**: a profile's `separableParticles` (`languages/profiles.json`; German only, empty elsewhere).
- **The clause**: in word mode a lookup of such a language sends the clause around the word, not the word alone
  (`lookupWindow.ts`, at most **200** code points, `LOOKUP_CLAUSE`; a longer clause sends the word). The clause ends at
  sentence or clause punctuation, a bracket, a quotation mark, a line break or a joining conjunction (`und`, `oder`,
  `aber`, `dass`, `weil`, `wenn`, ...), and is read at most **16** words (`MaxClauseWords`) on each side of the word.
- **A verb**: when the clause's last word is a particle, a lookup of a lower-case word before it also looks up the
  particle written before the word (`steht` → `aufsteht`, a form of `aufstehen`) and before each verb the word
  deinflects to; a result whose headword starts with the particle counts.
- **The particle**: a lookup of the clause's last word, when it is a particle, tries the clause's first **8** words
  (`maxSeparableVerbs`) in order the same way, and answers with the first that makes a verb.
- **The answer**: those results come first, matched on the word looked up, with the reason `separable verb` after the
  verb's own reasons; the plain results follow. A capitalised word that does not start the clause (a noun) is not read
  as a verb, and a capitalised headword (the noun `Aufstand`) is never the answer.

## Ranking keys and the boundary rule

Lookup ranks entries (`server/internal/lookup/rank.go`, keys in order): matched length; **parts last** (#741: an
entry that is a part of the matched word, not its dictionary form — a contraction's part, a clitic pronoun — ranks after
every same-length entry that is not, and is no result when no such entry matched: "Portuguese clitics"); **expression
yields**; **variant yields** (#835, "Form index packs"); frequency; primary; **kana fit**; chain length; exact matches; dictionary order; entry score;
headword. The two keys from this item, language-neutral and parameterised by `hints`:

- **Expression yields**: an exact match (empty chain) of an entry without written forms whose every sense
  has a tag in `expressionPos` *yields* when a same-length inflected candidate has an entry with a priority
  > 0 and ≥ its own and no sense tagged `expressionPos` (すれば → する; として stays before とする). Particles
  never yield (にて is not 煮る, たって is not 立つ); an entry that is all `expressionPos` is an expression for
  this rule even when its first sense also carries a `particlePos` tag (には). A
  yielding candidate ranks after **every** same-length candidate that does not yield (also after 掏る, a
  priority-0 conditional of すれば), whatever the later keys say.
- **Kana fit**: a match through a reading is **strong** only when the reading's value equals the matched
  text exactly (same script: アメ does not fit あめ, although both share the plain form あめ) and the entry
  has no written form or is **usually-kana**; every other reading match is **weak**; a match by a written form
  is strong. Strong first (kana しよう → する before 使用; あめ → 雨/飴 before the katakana-only アメ).

**Priority** is the entry's score `pri` (0–100), as the lexicon package carries it (`packages/`): the JMdict
importer maps priority tags by max — nf01…nf24 → 101 − NN, news1/ichi1/spec1/gai1 → 60, nf25…nf48 → 78 − NN,
news2/ichi2/spec2/gai2 → 30, anything else 0 — rare/outdated/irregular/search-only forms lose 40, floored at 0
(`server/internal/dict/jmdict.go`, `priorityScore`). **Usually-kana** (kana fit) is the lexicon's entry flag `uk`: **some** sense of the word carries JMdict
`uk`. This is deliberately not the display-form rule of `frequency/display-form.json` (first sense only):
ranking by the first sense let 海松, 佝僂, 野老 and 奴 beat みる, くる, ところ and め without a frequency pack
(#177 review). Consequence: bare して is 仕手 (`uk` on its second sense, priority 92) without a frequency pack.

Segmentation is greedy longest match for a language without segmentation rules; Japanese and Chinese read whole
sentences (`segment/README.md`, #348, #349), where the boundary rule below drops the longest edge it would split. **Boundary rule**: when the match at a position is exact, its first
entry has priority 0 and its senses all carry an `expressionPos` tag, the shortest proper prefix of it that
has a match has a
first entry with a `particlePos` tag, and the match starting right after that prefix either ends strictly after the expression, or ends exactly with
it and has, among its same-length results, an inflected match (non-empty chain) of an entry with priority > 0
that is strong by kana fit (して of する, even where the noun 仕手 ranks first without a frequency pack; not ねない
of 寝る, a word written in kanji, so かねない, さえない, よければ stay) **and the expression's matched surface is not
in `hints.keepWhole`**, the token is the particle
(仕事をしている → 仕事 | を | している; 仕事をして帰った → 仕事 | を | して | 帰った; には and にとって, with priority,
stay; 法律に基づいて判断する keeps に基づいて, but 計画に基づいている is に | 基づいている: a word running past a listed
expression still splits it). `keepWhole` is compared with the surface as written, so a list holds every
spelling that marks the grammar use (に基づいて and にもとづいて) and leaves out literal spellings (と来たら is と +
来たら; ときたら is listed). The rule reads only the lookup's ranked results at that position, which are capped at 30 entries
(`MaxEntries`); a particle ranked below the cap is not seen.

## Japanese table (`ja.rules.json`)

Classes `v1`, `v5`, `vs`, `vk`, `adj-i`, `adj-ix`, `v5aru`, `v5u-s`, `vs-s`, `cop` (dictionary forms), `masu`, `stem`, `ta`, `te` (intermediate). `adj-ix`
(いい, かっこいい) inflects only on its よ form (かっこよくない → かっこよい, which JMdict lists as a reading);
the adverbial く needs a stem of two code points or a non-kana one (いく, なく, しく are not adverbials). Kana te-form
auxiliaries fold into the verb (ている/てる, ておく/とく, てしまう/ちゃう/ちまう, てみる, ていく, てくる,
てください, てあげる, てくれる, てもらう; で- variants): the lemma is the main verb, the auxiliary a reason.
`keepWhole` lists the surfaces of reviewed grammar expressions (に基づいて/にもとづいて, を通して/をとおして, によれば,
に応じて, に沿って, をめぐって/を巡って, にすぎない/に過ぎない, と思ったら, ときたら, であれ, でない, …, しかねない; the
spec's "Refinements (#177)" says how it was derived); quotation と言って / と言い, をして, をおいて, にして,
にあたって and にあたり are not listed (荷物をおいてください, サラダにしてください, 頭に当たって split). ないで (te-form of ない, chainOnly),
てはいけない / てはいけません (`prohibition`) and てもいい (`permission`) fold like てください:
食べないでください → 食べる [request, te-form, negative]; 食べなくてもいい → 食べる [permission, te-form, negative].
Godan imperatives are deliberately not deinflected (届け, 構え are nouns far more often).

Since #351 the table also reaches (contract 48):

- **たり / だり** (`listing`): たり → た, だり → だ into the intermediate class `ta`, which the past rules take
  (`in: ["ta"]`): 聞いたり → 聞く [listing, past], 読んだり → 読む, 高かったり → 高い. ったり needs a stem of two code points
  or a kanji (ゆったり, まったり, ぴったり are adverbs); あったり, いったり, やったり, とったり are listed whole.
- **Auxiliaries after the verb stem**, folded like ながら and たい (the main verb is the lemma, the auxiliary a reason):
  そう (`appearance`), そうになる (`almost`; JMdict's own expression, so 泣きそうになった is one token), にくい
  (`difficulty`), やすい (`ease`), 始める (`beginning`), 終わる (`finishing`), すぎる (`excess`). Each rewrites to
  the bare stem in the intermediate class `stem` (stem of two code points or a kanji); the **stem rows** (`chainOnly`,
  `in: ["stem"]`, reason `stem`) make it a verb: い/き/…/り → う/く/…/る (godan), an い- or え-row kana or 見 出 寝 着 居 似
  煮 得 経 干 plus る (ichidan), し → する, き → くる (whole), 来 → 来る. Being chain-only, they never read a noun such as
  切り or 休み as a verb on its own: 切り始めた → 切る [past, beginning, stem]. そう and すぎる also follow an
  い-adjective stem (悲しそう → 悲しい, 高すぎる → 高い; not かわいそう), and なさそう / よさそう reach ない / よい, いい.
- **Humble お〜する** (`humble`): the する forms する, します, した, して, しない, したい after a stem of two code points, not
  all kanji and not ending in ま, て or で, rewrite to the stem: お持ちします is お + 持ちします → 持つ [humble, stem].
  A causative する (食べさせる → 食べする) is no humble form: the rule lists the forms, not the class.
- **でした** → です (class `cop`, JMdict's copula tag), the whole token only: 雨でした is 雨 + でした, a function word.
- **Conjugation gaps** (`conjugation/` `lemmaGaps`, #178): したら → する, 行ったら / いったら → 行く / いく, かったら →
  い, くる in kana (きたら, くれば, こよう, これる, こられる, こさせる; whole), いい's よ- forms (よかった, よくない, … →
  いい, so かっこよくない → かっこいい), the honorific い-stem (いらっしゃいます, なさいます, くださいます → class `v5aru`;
  ございます → ござる), the 愛する pattern (愛さない, 愛せば, 愛せる, 愛そう → class `vs-s`), 勉強できる → 勉強する (a
  stem of two code points or a kanji: できる alone stays its own verb) and the classical 問うた, 問うて (class `v5u-s`).
  What stays a gap: the です forms of い-adjectives (高いです is 高い + です, the copula its own function word),
  ない as ある's negative and ありません as ない's (ない is its own word), いらした, ゆく's いった, できる as する, and
  持ってこられる.

## Korean table (`plugins/data/ko-lemma/rules.json`, #209)

Format 3, `jamo: true`, generated by `go run ./tools/koreanpacks lemma-rules` from `server/tools/koreanpacks/lemma.go`
(a test keeps the committed file equal), shipped as the bundled pack `ko-lemma`; no built-in table in the binary.
Classes: `v` (krdict's `verb`, `adjective`, `auxiliary verb`, `auxiliary adjective`: every 다 form), `n` (`noun`, `bound
noun`, `pronoun`, `numeral`), and the intermediate `e` (the polite 요 taken off) and `inf` (an -아/-어 form). `maxDepth` 6.

- **Particles** on nouns, by the last sound of the noun (`lastIn jamo-final` after a consonant, `jamo-vowel` after a
  vowel; 으로 / 로 after ㄹ as after a vowel), stacking (학교에서는 → 학교, reasons `topic` and `at, from`); the copula 이다 and its
  forms take the noun back; contracted pronouns (난, 내가, 제가, 그건, 이게) are matched whole.
- **Endings** on the verb stem (formal, polite, informal, past, future 겠, honorific 시, connective and noun-forming
  endings), with the stem variants of the regular and irregular classes after an ending starting 으 or a consonant:
  ㄹ dropped (사세요 → 살다), ㄷ → ㄹ (들으면 → 듣다), ㅂ → 우 (도우면 → 돕다), ㅅ dropped (나으면 → 낫다), ㅎ dropped (그러면
  → 그렇다).
- **The -아/-어 form** (`inf`): the contexts after it (요, 았/었다, 서, 도, 야, 지다 ...) lead to an `inf` form, which rules
  `in: ["inf"]` take back to the stem: regular 아/어, the contractions (와 → 오, 워 → 우, 여 → 이, 왜 → 외), 해 / 하여 →
  하다, ㅡ dropped (써 → 쓰다), 르 (몰라 → 모르다), 러 (이르러), 퍼 → 푸다, ㄷ (들어 → 듣다), ㅂ (도와 → 돕다), ㅅ (나아 → 낫다),
  ㅎ (그래 → 그렇다, 하얘 → 하얗다).

Each rule's `reason` is an English grammar label (`polite`, `past`, `-아/-어 form`, `honorific`, `topic` ...), shown in
application order; the labels are not yet reviewed by native-speaker teachers. A test (opt-in, krdict's sample forms
of `ko-words`) holds the table to reaching the right entry for at least 99.5 % of forms within the bounds; it reached
99.75 % of 39,362 forms. Not read: Hanja compounds, archaic endings (듣자오니), forms of letter names (ㄱ이), spellings
as pronounced.

## Rule-table packs (`lemma-rules`, #176)

A table also ships as a data pack: manifest `type: lemma-rules`, `format: rules-json`, `language` (one), and
`rules.json`, one table of this format whose `language` equals the manifest's, at most 1 MiB. Design:
`docs/superpowers/specs/2026-11-23-lemma-rules-pack-design.md`.

- **Precedence:** for a language, the live installed pack's table, else the built-in table, else none. A pack
  **replaces** the built-in table wholesale (no merging). At most one live pack per language: the server refuses
  a second pack id for a language with a live pack; the same id again replaces it.
- **Validation:** `Parse` as above (strict keys, Limits) at upload review and import; a table for a language whose
  code pack does not run tables (exactly `zh`; `zh-tw` is a separate data-only code) is refused. A stored table that no longer parses (an older engine) is skipped
  and the built-in applies.
- **Effect:** immediate. The server swaps the table set after every install or uninstall (and within 30 s of a
  change another process, `qinqin seed`, made); segmentation and lookups read it per request. `/api/segment`, `/api/segment/at` and `/api/lookup` serve a language with a code pack or
  with a table in effect.
- **Package:** `lemma-rules.<packId>` (`docs/contracts/packages/`), table
  `lemma_rules (language TEXT PRIMARY KEY, rules_json TEXT NOT NULL)`, one row with `rules.json` byte for byte.
  A client parses `rules_json` with its engine (a `format` above its own: keep the bundled copy) and prefers it
  to a bundled copy of the same language.
- **Bundled:** `plugins/data/ja-lemma/rules.json` is byte-identical to `ja.rules.json` and to the embedded table
  (tests check all three); the server installs it when absent and refreshes it from the image when it differs,
  never after an uninstall.
- **Credits:** `GET /api/lemma-packs` (public) lists `{packId, name, version, language, license, attribution,
  notice}` of every live pack by pack id.

## Form index packs (`lemma-forms`, #716)

Suffix rules cannot lemmatise Russian (stress shifts, vowel alternations, suppletion: шёл → идти, лучше → хороший,
детей → ребёнок). A **form index** lists every inflected form with its lemma instead; the server keeps it in SQLite
and reads it per lookup (only the set of languages with an index is held in memory). Owner code:
`server/internal/lemmaforms` (reader, store, labels), `server/internal/lookup/forms.go` (probes).

**Pack.** Manifest `type: lemma-forms`, `format: forms-tsv`, `language` (one), and `forms.tsv.gz` (read first) or
`forms.tsv`. No data package: the web app and the add-on read the server's lookups. Several packs of one language
may be live; their rows are read together, pack by pack id.

**File.** UTF-8, one line per form ending in a newline (no carriage return, no empty line, no header), fields
separated by tabs:

| Field | Rule |
| --- | --- |
| form | the inflected form as written: 1–48 code points, NFC, letters and combining marks, a hyphen only between two of them; in a language whose profile folds stress (Russian), no stress mark |
| lemma | the dictionary form as the language's dictionaries write the word (ё kept; a proper name with its capital): the same rule |
| part of speech | the lemma's, in the vocabulary of the language's dictionaries (`ru-words`: `noun`, `verb`, `adjective`, `other`): 1–32 of `a-z`, `0-9`, `-` |
| grammemes | the **form's** grammemes, comma-separated, possibly none: at most 16, each 1–16 of `A-Z`, `a-z`, `0-9`, `-`, none twice. Russian packs use OpenCorpora's names: the form's own part of speech (`NOUN`, `VERB`, `INFN`, `PRTF`, `ADJS`, `COMP` …) first, then the others in any order; grammemes of the word (a noun's gender, animacy, aspect) are left out |
| stressed form (optional) | the form with its stress marks (U+0301), NFC, at most 96 code points; stripping the marks (`languages/stress.json`) gives exactly the form. Left out when the source gives none |

A repeated line is stored once. **Limits** (a file over any of them is refused as a whole): 512 MiB uncompressed,
1,024 bytes a line, 8,000,000 lines, 1,000,000 distinct (lemma, part of speech) pairs, 4,096 distinct grammeme lists.
A line that breaks a rule refuses the whole pack (the error names the line); nothing of it is stored.

**Key.** A form is stored and looked up by its key: NFC, lower case, then the language's folding
(`languages/profiles.json` `folding`: Russian strips stress marks and writes ё as е). So Стали, СТАЛИ and стали share
a key, еще finds ещё, and кни́гами (a stressed text) finds книгами.

**Lookup.** In a language with a live index, a **word-mode** window (the word from the offset to its end,
"Alphabetic languages" above) is also looked up by its key; only the whole window, never a shorter prefix (a word
the index does not know is not cut into forms of other words). The key's rows give at most **16** (lemma, part of
speech) pairs, in pack id order and then the order the pack's file first names each; each pair becomes one probe of
the window's full length, after the window's own probes, unless the lemma is one of the window's own spellings (the
word as written, in lower case or capitalised: the exact probes find it). Each such probe costs 16 units of the
request budget (`ProbeCost`, like a deinflected form) and counts against the window's 128 probes; once either is
spent the rest are dropped.

- **Part of speech:** a probe matches an entry only when a sense of the entry has the probe's part of speech, or when
  no sense of the entry has any (a dictionary without parts of speech): стали finds the verb стать, not the noun
  стать.
- **Folded:** the probe is folded (it ranks after a same-length match as written, "Ranking keys") unless one of the
  lemma's forms under the key equals the window as written with its stress marks stripped. Only those forms are
  named then: все gives весь (nominative plural) before всё, which е for ё reached.
- **Reasons:** an inflected match has one reason naming its forms: each form's grammemes as words — the kind of form
  (`INFN` infinitive, `PRTF` participle, `PRTS` short participle, `GRND` adverbial participle, `ADJS` short form,
  `COMP` comparative, `Supr` superlative), tense (`pres`, `past`, `futr`), `impr` imperative, voice (`actv`, `pssv`),
  person (`1per` 1st person …), case (`nomn` nominative, `gent` genitive, `gen2` partitive, `datv` dative, `accs`
  accusative, `ablt` instrumental, `loct` prepositional, `loc2` locative, `voct` vocative), gender (`masc`, `femn`,
  `neut`), number (`sing`, `plur`), in that order; "inflected form" when none is named — distinct labels in file order
  joined by " / ", at most 3 and then " / …". A match whose forms include the lemma itself (ещё for еще) has no reason:
  it is the word, spelled another way. The chain length of an inflected match is 1.
- **Ambiguous forms** list every lemma (стали: сталь, стать); the usual ranking orders them (frequency first, then
  the headword).
- **Variant yields** (#835): an exact match (no reason, not a part) of an entry with no meaning of its own, every gloss
  of every sense only pointing at another word as one of its spellings or forms (`lexicon.VariantOnly`), is flagged
  when a same-length match of the index has an entry that is no part and has a meaning of its own. A flagged match
  ranks after **every** same-length candidate without the flag (the index's words and any other match), whatever the
  later keys say: acabo, "(Brazil) nonstandard form of acabado", comes after acabar, whose present 1st person singular
  it is. An entry with a meaning of its own keeps its place (como: how, then comer). The dictionary search does the
  same (`dictionary/README.md`). A pointer gloss (`lexicon.VariantPointer`), once the label notes at its start are
  taken off, is:
  - up to four qualifier words, each from a fixed list: English `alternative`, `alternate`, `variant`, `obsolete`,
    `archaic`, `dated`, `old`, `older`, `former`, `earlier`, `nonstandard`, `non-standard`, `standard`, `superseded`,
    `deprecated`, `pre-reform`, `pre-1990`, `prescribed`, `proscribed`, `rare`, `uncommon`, `informal`,
    `colloquial`, `eye`, `dialect`, `dialectal`, `misspelt`, `misspelled`, `letter-case`, `pronunciation`,
    `spelling`, `euphemistic`, `abbreviated`, `contracted`, `Brazilian`, `Brazil`, `European`, `Portuguese`,
    `Portugal`; German `alte`, `veraltete`, `frühere`, `seltene`, `ältere` (each also ending in `-n`), `nicht`,
    `mehr`, `gültige`, `gültigen`, `falsche`, `umgangssprachliche`, `brasilianische`, `europäische`,
    `portugiesische`; compared without case;
  - a head: `form`, `spelling`, `variant` or `misspelling` with `of`; German `Schreibweise`, `Schreibung`, `Form`,
    `Variante` or `Nebenform` with `von`, `zu` or `für`. Only `misspelling` and `Nebenform` stand without a
    qualifier;
  - then the word, which does not begin with an article (`the`, `a`, `an`, `one`, `der`, `die`, `das`, `den`, `dem`,
    `des`, `ein`, `eine`, `einer`, `eines`, `einem`, `einen`).

  So "alternative form of louro", "(Brazil) nonstandard form of acabado", "European Portuguese standard spelling of
  econômico", "misspelling of companhia", "veraltete Schreibweise von ação" and "Nebenform von louro" point; "form of
  payment", "polite form of address", "musical form of the Baroque", "regional variant of the game" and "in Form von
  Geld" are meanings.
- **Stressed forms** (#719): an inflected match carries `stressed`, the stressed spellings of the forms it named
  (their fifth column, rows without one left out, and only those that spell the window as written, its case aside:
  `languages/stress.json` apply), written in the window's case, one per distinct spelling in file order, each with
  the reason of its forms (ру́ки "nominative plural / accusative plural", руки́ "genitive singular"). Absent when
  none: an exact match's stress is its entry's reading. The segmenter's `reading` reads them (`segment/README.md`,
  "Stress").

`/api/lookup`, `/api/segment/at` and `/api/segment` serve a language with a live form index (as they serve one with a
code pack or a rule table); the add-on's lookups are `/api/lookup`. A segmentation token's `lemma` is its first entry's
lemma and its `reason` the reason above.

### Portuguese grammemes (#741)

`pt-forms` (`server/tools/portuguesepacks`, from pt-words' tables and English Wiktionary's pages of inflected forms)
writes the form's part of speech first (`VERB`, `NOUN`, `ADJ`; none for a determiner's or a pronoun's form), then:
tense `pres`, `pret` (preterite), `imperf` (imperfect), `plupf` (pluperfect), `futr`, `cond` (conditional); mood `subj`,
`impr` and `neg` (the negative imperative: `neg,impr`); person and number as Russian (`1per` … `3per`, `sing`, `plur`);
`masc`, `femn`; the kinds of form `PINF` (personal infinitive), `GER` (gerund), `PCP` (past participle, with its gender
and number: the builder writes falada, falados, faladas from falado), `COMP`, `Supr`, `dimin` (diminutive), `augm`
(augmentative), and `CNTR`, a **part of a contraction** (`do de preposition CNTR`, `do o article CNTR`: the lemma is a
part of the form, not its dictionary form). The builder reads a part as the preposition only if it is one; when the
first part is a pronoun (mo: me + o; lho: lhe + o) every part is its pronoun; a later part is the article (o of do, um
of num) only after a preposition, else its pronoun or determiner (ele of dele); Wiktionary's per and lo of pelo (per +
lo) are read as por and o. Labels: `pres` present, `pret` preterite, `imperf` imperfect, `plupf`
pluperfect, `futr` future, `cond` conditional, `subj` subjunctive, `neg` negative, `impr` imperative, `PINF` personal
infinitive, `GER` gerund, `PCP` past participle, `dimin` diminutive, `augm` augmentative, `CNTR` part of a contraction,
in the groups above (kind, tense, mood, …): "present subjunctive 1st person plural", "negative imperative 2nd person
singular", "past participle feminine plural". A Portuguese form keeps its marks in the key (pôde and pode are two keys;
the profile folds no stress and no ё).

### Spanish grammemes (#207)

`es-forms` (`server/tools/spanishpacks`, from es-words' tables and English Wiktionary's pages of inflected forms)
writes the Portuguese grammemes above: tense `pres`, `pret`, `imperf`, `futr`, `cond`, mood `subj`, `impr`, `neg`, the
persons and numbers (`2per,plur` is vosotros; voseo's forms, hablás, are indexed as `2per,sing`), `masc`, `femn`,
`GER`, `PCP`, `dimin`, `augm`, `CNTR` (del: de + el; al: a + el); and `INFN` (infinitive) for an infinitive with
pronouns joined (hablarle). A form with pronouns joined carries the grammemes of the form it is built on (dámelo:
`VERB,impr,2per,sing` of dar; hablándole: `GER`); the lookup's reason names that form. A Spanish form keeps its marks in
the key (está and esta are two keys).

**Parts.** A lemma all of whose forms under a key carry `CNTR` is a *part* probe: it ranks after the word's own entries
("parts last"), and only with one of them (do: the contraction do, then de and o).

**Others** (typed answers, `cards/typed-answers.json`). In a language whose profile folds diacritics each row also
keeps the form's fold (lower case without accents, tilde or cedilla: `lang.FormFold`, migration 143). `lemmaforms.Others`
lists a word's forms that differ from it only in their marks (prática: pratica of praticar), never the word itself,
each (form, lemma, part of speech) once, in pack and file order, at most 32. `GET /api/lemma-forms/others?lang=&q=`
answers, as other words a typed answer could hit, every other form of q's own word (mantém for mantêm) and the forms
of a word among the **5,000** most frequent of a frequency pack whose lemma counts leave out the forms that are another
word's form without its marks (historia counted for história, not for historiar: a *decontaminated* pack, listed in
`api.OthersFrequencyPacks`: `pt-frequency` since #812; the teachers' verdict on a pair ranked 2,000 to 8,000,
`server/internal/lemmaforms/reviewed-pt.tsv`, stands over the rank), and whether q itself is a form of the index (`known`: pedia, for pedi-a typed
without its hyphen).

### Lithuanian grammemes (#206)

`lt-forms` (`server/tools/lithuanianpacks`, from lt-words' declension and conjugation tables and English and German
Wiktionary's pages of inflected forms) writes no part of speech grammeme, then: tense `pres`, `past`, `freq` (the past
frequentative: ėjo is `past`, eidavo `freq`), `futr`, `cond`; `impr`; person and number as Russian; case `nomn`,
`gent`, `datv`, `accs`, `ablt` (instrumental), `loc2` (the locative, labelled "locative"), `voct`; `masc`, `femn` (an
adjective's forms; a noun's carry none); `COMP`, `Supr`; a verb's participle `PRTF` with its tense (none for the
necessitative -tinas) and voice `actv` or `pssv`, declined (`PRTF,past,actv,gent,masc,sing`: ėjusio), its gerund `GRND`
with its tense (einant: `GRND,pres`) and the special adverbial participle `GRND` with gender and number (eidama:
`GRND,femn,sing`). Labels: `freq` past frequentative, the others as above
("past frequentative 1st person singular", "locative plural"). Each row's fifth field is the form with its accent marks
(acute, grave or tilde: `docs/contracts/languages/accents.json`), which the profile folds out of the key like Russian
stress; an adjective's definite (pronominal) forms are rows of the adjective (geroji: geras), its comparative and
superlative forms too, with `COMP` and `Supr` (geresnis: `COMP,nomn,masc,sing`). A page of several forms at once (lies:
3rd person future singular and plural) is written without a number; English Wiktionary's "subjunctive" is the
conditional (`cond`); a page's past frequentative is `freq` alone, as in the tables; a negated form adds `neg` (labelled
"negative"); a page that names a derivation and no grammeme (a diminutive, a verbal noun) or a noun's page that names
only a gender (a noun's feminine: aktorė) is a word of its own, an entry, and makes no row; an adjective's page that
names only a gender is a row (gera: `neut` of geras), and a page that names nothing at all (pirmasis: "inflection of
pirmas") makes no row. The rows qinqin derives from the tables (the verb forms with ne-, tagged `neg`: nežinau
`neg,pres,1per,sing`, and the finite forms and the infinitive with nebe- too; no te- form, no ne- form of a reflexive
participle, and no form that is an entry or a row of another word; the forms of a prefixed or reflexive verb with no table, from its verb's) carry the grammemes of
the form they come from and no fifth field.

### Portuguese clitics (#741)

The object pronouns of European Portuguese lean on the verb with hyphens: enclisis (chama-se, diz-me, comprei-o), the
-lo/-la forms after a verb form that loses its r, s or z (amá-lo, fê-lo, pu-los; -ns and -ões lose their s: tem-lo,
põe-lo), the -no/-na forms after a nasal (dão-no, fazem-na), the first person plural's s dropped before nos (amamo-nos)
and mesoclisis (dar-lhe-ei, amá-lo-ia, with two pronouns dir-se-lhe-ia, dar-no-lo-á). The **rule table of the
`pt-lemma` pack** (`plugins/data/pt-lemma/rules.json`, written by `go run ./tools/portuguesepacks clitic-rules` from
`server/tools/portuguesepacks/clitics.go`; CC BY-SA 4.0) takes such a word back to the verb form, and leads the pre-1990
hei-de, hás-de, há-de, heis-de, hão-de to the form of haver (reason "haver de (older spelling)"). Classes: `v` (tag
`verb`); `vn`, the same tag, for o, a, os, as written after a nasal, so that dão-nos keeps both readings (nos "us" and
os "them"; the engine keeps one candidate per form and class); `m`, an intermediate future or conditional with one of
two inner pronouns taken off, read only by the mesoclisis rules. `maxDepth` 2. Every rule's `from` holds a hyphen (a word
without one is never rewritten, and a hyphenated entry such as guarda-chuva matches whole first).

**Reasons** name the pronoun first, then how it is written and where: `pronoun se`, `pronoun mo (me + o)`, `pronoun lho
(lhe/lhes + o)`, `pronoun o (written lo)`, `pronoun o (written no)`, `pronoun lhe (inside the verb)`, `pronoun o (written
lo, inside the verb)`.

- **Through the index.** In a language with a rule table and a live form index, a rule's candidate of the whole word
  (chama, darei, fez) is also looked up by its key: each lemma the index gives it whose part of speech the candidate's
  class admits is a probe of the whole word, with the rule chain and then the form's reason (chama-se → chamar [pronoun
  se, present 3rd person singular / imperative 2nd person singular]; fê-lo → fazer [pronoun o (written lo), preterite
  3rd person singular]); a lemma that is the candidate itself adds nothing (fazê-lo: fazer is found as written). Each
  probe costs 16 units and counts against the 128 probes, like any index probe.
- **The pronouns.** The profile's `clitics` (`languages/profiles.json`) list the pronouns a rule can name, with the part
  of speech of their entries (se, lhe, o, nos: `pronoun`; mo, lho: `contraction`). A rule's reason names the first of
  its words that the profile lists (`pronoun o (written lo)` names o). For every candidate of the whole word of a
  dictionary class (not `m`), the longest chains first, each pronoun its rules named becomes a **part** probe of the
  whole word, in the order the pronouns stand in the word (the rule applied first took off the last: dá-no-lo gives nos,
  then o), each once, held to that part of speech, with the reason `attached pronoun`: the popup shows the verb, then
  the pronouns. A pronoun alone is no result (a word whose verb is unknown stays unmatched).
- **Parts in order.** Part entries rank after the word's own and among themselves in the order of their probes (de
  before o for do; nos before o for dá-no-lo).
- **Segmentation** gives the whole word as one token whose lemma is the verb's.
- **Bound.** The table has 672 rules; a word of the fixture costs at most 1,408 units (amamo-nos) and gives at most 3
  candidates (`pt-forms.json` `budget`).
- **Reflexive senses first** (#752). A verb read with the pronoun se joined to it (a reason `pronoun se` or `pronoun se
  (inside the verb)`: chama-se, chamar-se-á) lists, within each dictionary, the senses labelled reflexive or pronominal
  first (a tag, or a first gloss starting with such a label in parentheses: "(pronominal, transitive) to be called";
  German Wiktionary's "reflexiv"), the others after them in their order. Another pronoun (chama-me) changes nothing.

### Spanish enclitic pronouns (#207)

Spanish writes the object pronouns of an infinitive, a gerund or an affirmative imperative joined to the verb, without
a hyphen: dámelo (da + me + lo), levantarse, diciéndole, hazlo, comérselo, vámonos (vamos, its s dropped before nos),
sentaos (sentad, its d dropped before os). No rule table reads them: `es-forms` already lists most such forms under
their verb (dámelo: `VERB,impr,2per,sing` of dar), and `lang.EncliticReadings` (`server/internal/lang/enclitic.go`)
splits a word into a verb form and one or two pronouns of the profile's `clitics` (me, te, se, nos, os, lo, la, los,
las, le, les; a pair is me, te, se, nos or os before another), the most pronouns first. The stem is written without
the accent the pronouns made the word take, or with one the form writes alone (oírlo: oír); a reading whose accent
breaks the spelling rules is left out (each pronoun adds a syllable after the stressed one, and a word stressed on its
third syllable from the end or earlier writes the accent: hablase is no habla + se, which is háblase).

- **Through the index** (`lookup.encliticProbes`). The first reading whose stem the index lists as an infinitive
  (`INFN`), a gerund (`GER`) or an affirmative imperative (`impr` without `neg`) of a verb gives that verb, held to
  verbs, with the chain `pronoun me`, `pronoun lo` and then the form's reason (dámelo → dar [pronoun me, pronoun lo,
  imperative 2nd person singular]); a verb the index already gives the word itself has the chain put before its
  reasons. A word the index gives other verbs only is no clitic form (sale is salir's, not sa + le); a word with no
  such reading stays as it is (pelo, hola, dimes).
- **The pronouns** become **part** probes of the whole word, in the word's order, held to `pronoun`, with the reason
  `attached pronoun`, each followed by the pronoun the index leads it to (os: vosotros; les: ustedes). As for
  Portuguese, a pronoun alone is no result, and parts rank after the verb.
- **Reflexive senses first**, as for Portuguese, for a reason `pronoun se` (levantarse lists "(reflexive) to get up"
  first).
- **Bound.** At most two pronouns; each index probe costs 16 units and counts against the 128 probes.

### Older Portuguese spellings (#752)

Most Portuguese books on Project Gutenberg predate the 1911, 1945 or 1990 reforms. A word no entry matches whole, in a
language whose profile folds `ao1990`, is looked up (server, word mode, before any compound reading) by the spellings
it may stand for (`lang.OlderSpellings`, at most 8): ph and rh written f and r, th written t in a word of at least
five letters, y written i before a consonant, and a doubled b, d, f, g, l, m, n, p or t written once, each letter
keeping its case (pharmacia → farmacia, Estylo → Estilo, elle → ele; rr, ss and cc stay; the English the, them, pay,
boy are left alone); then the current spellings of the word and of that spelling (`CurrentSpellings`: acção → ação).
The first of them an entry matches whole wins (reason `older spelling`); else the headwords and inflected forms (form
index) whose search key (`FormFold`) is the word's (reason `other accents`: êle → ele, lirio → lírio) or one of those
spellings' (reason `older spelling`: farmacia → farmácia, pharmacias → farmácias), at most 4 each. Its results span
the word as written (`matched` is the word) and their reasons start with that reason. It applies to every Portuguese
text, not only old books. A word that matches as written is never rewritten (pacto stays pacto, never pato); one that
matches none stays unmatched, and so does a word capitalised inside a sentence (a letter, digit, comma or semicolon
before it on its line: a name such as Thomas); only a segmentation sees the text before a word, so a lookup the
learner points at (which sends the word alone) reads it. Each lookup or search-key query tried costs `ProbeCost` of the request budget (none
once it is spent), and a request's cache keeps each word's answer, so a word met again costs nothing; a request reads at most 256
distinct words this way (`MaxOlderWords`), the others staying unmatched. Segmentation
reads the same.

### Older Russian spellings

Most Russian books on Project Gutenberg were printed before the 1918 reform. In a language whose profile folds
`pre1918` (Russian), a word no entry matches whole is looked up the same way (`lookup.Parts`, after the word as
written, before any compound reading) by today's spellings it may stand for (`lang.OlderSpellings`, at most 8, each
letter keeping its case): first the word with ѣ, і, ѳ, ѵ written е, и, ф, и (a Latin i in a Cyrillic word, as some
digitised books print it, written и) and a ъ at its end or before a hyphen dropped (хлѣбъ → хлеб, Россія → Россия,
каѳедра → кафедра, какъ-то → как-то); онѣ, однѣ (and their forms) and ея, нея as они, одни, её, неё; then that
spelling with (after at least two letters, and in a capitalised word, even at a sentence's start, only when it had one of those letters: саго and Живаго stay) the ending -аго written -ого then -его (новаго → нового, хорошаго → хорошего), -яго -его, -ыя -ые and,
only when the word had one of those letters, -ия -ие (синія → синие; здания stays), and with the з of a prefix (at the
start or after не) written с: без, обез, чрез, через before any voiceless consonant (безполезный → бесполезный,
обезпеченіе → обеспечение), and every зс anywhere in the word as сс (воз, вз, из, низ, раз, роз kept з only before с: разсказъ → рассказ, предразсудокъ → предрассудок; возка stays), each and
both. The first an entry or the form index (`ru-forms`) matches whole wins, with reason `older spelling`; Russian has
no search keys, so no `other accents` and no key queries. The results span the word as written. A capitalised word
inside a sentence is read only when it has one of those letters (ѣ, і, ѳ, ѵ, a final ъ, a Latin i: Россія, Петръ),
since one without may be a name; the same budget, cache and cap as Portuguese apply. A word with ї, є, ґ or ў (Ukrainian or Belarusian:
Київ) gets none; one with only і may still be read as Russian. Dictionary search reads them too, as a last written
tier when nothing else was found (`lang.PreReformSearchSpellings`, `offline/README.md`, Device search): there the
query is also tried in lower case, so a capitalised query without an older letter (Новаго) is read too.

## Android notes

Bundle `ja.rules.json` as the fallback and prefer a downloaded `lemma-rules` package of the language ("Rule-table
packs" below); implement the engine, its limits, the candidate bound and the two predicates exactly; check against
`deinflect.json` and `segment.json`.
