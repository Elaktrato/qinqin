# Visual aids (#212, #276, #281)

Pictures, tone colours, character anatomy, grammar diagrams, word maps and pitch-accent lines: aids that add colour, shape and pictures to
words and sentences, each switched on or off per workspace. Spec: `docs/superpowers/specs/2026-11-26-visual-aids-design.md`. Fixtures
`{"version":1,"rule":"aids/<name>", ...}`, decoded by `apps/web/src/lib/aids/aids.contract.test.ts` (and `diagrams.json` by `aids/diagrams.test.ts` and the Go grammar package). There is no new
row: the data is what a client already has (the images packs of #216, the components packs of #71, the dictionary's
readings, glosses and cross-references, the grammar packs), plus one route for the word map's compounds,
`GET /api/entries/{id}/compounds` (#276).

## The setting (`visual-aids.json`)

The workspace-settings key `visualAids` (`settings/`): `{<aid>: boolean}` with the aids `pictures`, `toneColors`, `toneContour`,
`anatomy`, `grammarDiagrams`, `wordMaps` (#276), `pitchAccent` (#281), `genderColors` and `caseColors` (#429). **Defaults: all on** (a picture shows only where an installed images
pack maps the word, anatomy only where a components pack has the character, tone colours only on pinyin, a grammar
diagram only on an annotated example, a word map only where the word has related words, a pitch line only on a
Japanese word an installed pitch pack has, a gender colour only on a German noun with one article, a case colour only in
a declension table). Each switch is read alone: an absent
member, a non-boolean, an unknown member or a non-object value is the default (never an error); one exception: a
stored `toneColors: false` with no stored `toneContour` reads as `toneContour: false` (before the contour had its
own switch, `toneColors` drew both, so a learner who turned it off keeps seeing no tone marks). A client writes one
switch at a time by merge patch (`{"visualAids": {"anatomy": false}}`) and keeps members it does not know. Because it is
a workspace setting it is synced with the workspace and part of a backup (a restore keeps unknown members). A new aid
adds a key; an older client ignores it.

## Pictures

An entry's picture is `GET /api/images/entries/{id}` (`images/`). With `pictures` on:

- the **entry page** shows it in the header, with its credit line (`credit, license`) and the picture's English name
  as its accessible name;
- the **answer** of the Recognise, Recall and writing cards shows it with the credit, unless the Picture hint already
  shows it;
- the **Picture hint** (`cards/hints.json`, kind `picture`, now ready) is offered on a card only when the entry has a
  picture and `pictures` is on (`hasPicture`); with `pictures` off no request is made.

A word without a picture, a failed request and a signed-out reader show nothing; the layout never waits for a
picture. A client asks once per entry per session and remembers "none".

## Tone colours (`tones.json`)

With `toneColors` on, every syllable of a **pinyin** reading (type `pinyin`, any screen that shows a reading: the
entry page, the hint, the answer of a card) is drawn in the colour of its tone; with `toneContour` on it is drawn
with the tone's contour under it. The two switches are independent. The contour is the cue that is not a colour.

- **Syllables** (`segments`): the value is split at whitespace and apostrophes (kept, uncoloured); a token made of
  Latin letters and combining marks is cut into syllables, a run-together word (`Běijīng`, `tāmen`) between vowel
  groups: the consonants before the next vowel group belong to the next syllable (`zh`, `ch`, `sh` as one initial),
  the rest (`n`, `ng`, `r`) to the last one; the tone is the tone mark found in the syllable, none = the neutral tone
  (5). A token with anything else (a digit, a symbol) is left plain.
- **Contours** (`contours`): a polyline in a 10 x 10 box, high at the top, drawn left to right: 1 flat high, 2 rising,
  3 falling then rising, 4 falling, 5 a short dot. A tooltip names the tone (`study.aids.tone.*`).
- **Colours** (`spectrum`, `colors`): tones 1-4 start from the colour-blind-safe Okabe-Ito hues (blue, orange, bluish
  green, reddish purple); a hue whose contrast with the theme's `panel` is below 4.5:1 is moved toward the theme's
  `text` colour in 5% steps (channels rounded half up) until it reaches 4.5:1 (`text` itself at the last step); tone 5
  is `muted` when it reaches 4.5:1, else `text`. The set comes from the painted theme's colours, so every theme (and a
  dark one) gets readable colours with no new theme token.
- **Forced colours**: the system's text colour applies and the contour (`currentColor`) keeps the tone readable.
  There is no motion.

## Character anatomy (`anatomy.json`)

With `anatomy` on, the **entry page** (the character, or the character picked in a word's stroke order) and the
**answer of the writing card** (each character of the word) list the parts of one character:

- parts: `GET /api/components` `chars[glyph]` in pack order, each once, without the character itself, at most
  8 (`maxParts`); a character with no parts or none in a pack shows nothing;
- meaning of a part: the first gloss (`m`) of the same glyph in `GET /api/characters`, none when the dictionary does
  not have the part as a character (a radical form such as 氵);
- the character's radical, when the client knows it, is marked `radical`; the meaning is text beside the part, never
  only a colour.

Data in the repository is what the components pack of the language is: Japanese kanji have the bundled
`kanjivg-components` pack (CC BY-SA 3.0, `docs/sources.md`); Chinese has a pack only if the administrator prepared a
local one. Nothing new is bundled for this aid.

## Where the switches are

Settings > Study > Visual aids: one switch per aid, a note, and a preview of the tone colours, of the contour, of an anatomy
example and of two pitch-accent lines that is drawn whatever the switch says.

## Grammar diagrams (`diagrams.json`, #276)

With `grammarDiagrams` on, an example of a grammar lesson that carries a **`diagram`** is drawn under its sentence as a
row of blocks, one per part, on the lesson page and on a course's grammar step.

- **The data** is part of the grammar pack (`packages/`, `grammar/`): an example's optional
  `diagram: [{text, role}, ...]`, 1 to 24 parts (`maxParts`), each a `text` of 1 to 40 code points (`maxPartLength`)
  without punctuation or white space and a `role` of `roles`. Joined in order, the parts equal the example's `text`
  with its punctuation (Unicode category P) and white space removed. The server rejects a pack whose diagram breaks a
  rule (`validate`, the error names `….diagram`); a client that meets an invalid one shows none. The bundled packs keep
  them in `authored/diagrams.json` (`{"version": 1, "diagrams": {exampleId: [[text, role], ...]}}`), merged by
  `scripts/build-grammar-pack.mjs`.
- **Roles** (`roles`, in order; the definitions as the teacher reviews sharpened them, `DIAGRAMS-REVIEW.md` in each
  bundled pack):
  - `topic`: what the sentence is about (a Japanese は- or も-phrase; a fronted topic in Chinese);
  - `subject`: the doer or the thing described (Chinese 主语, a time or place word too when nothing precedes it; in
    Japanese usually the が-phrase, but see `object`);
  - `predicate`: the predicate's head: a verb, a predicate adjective, a copula (是, です after a noun or な-adjective), a
    noun as predicate (三岁, 星期三);
  - `auxiliary`: a modal verb (会 能 想 要 可以) or a helping element after the verb (たい, ください, いる of ている, the
    polite です after an い-adjective or たい);
  - `object`: what the action reaches (Chinese 宾语, the noun after 是 included; Japanese を, the に-partner of verbs
    such as 会う, and the が-phrase of 好き, 分かる, できる, 上手: what one likes, understands or can do);
  - `complement`: the Chinese 补语 after the verb (result, degree, direction, potential, quantity: 一下); in Japanese
    the noun or な-adjective before a copula (学生です) and the result of ～になる (医者になりました);
  - `adverbial`: time, place, manner, degree, frequency, a prepositional phrase (状语: 在家, 对我; a time word after the
    subject); Japanese phrases of place, time or means (に, で, へ, から, まで);
  - `modifier`: a noun's modifier (定语), drawn as its own block before its head;
  - `particle`: a function word that marks grammar (は が を に で の か も と; 的 了 吗 呢 吧 过 着);
  - `connector`: a conjunction or clause link (和, から "because", てから, けど);
  - `other`: an interjection, a vocative, a set phrase (喂, 请问, 请).
  Lexicalised forms stay whole (ではありません, 一緒に, 書いて, 吸わないで, 読んだり; 上班 when it is not separated).
- **Drawing**: each block shows its text and, under it, the role's name (`study.aids.diagram.role.*`); the role's
  `line` is the block's border (`solid`, `double`, `dashed`, `dotted`, `none`), so neither colour nor line is the only
  cue. Colours (`tint`, `colors`): the block's background is the role's `hue` mixed into the theme's `panel` by 18 %
  (`start`), less in 2 % steps (`step`) until the theme's `text` reaches 4.5:1 on it (the panel itself at the end); its
  edge is the hue moved toward `text` in 5 % steps until it reaches 3:1 on `panel` (the tones' rule). Channels round half
  up. There is no motion; a focus outline appears without a transition under `prefers-reduced-motion`.
- **Script**: a client showing the lesson in another script (traditional characters) converts the joined parts in one
  go and cuts the result at the same code-point offsets (`convert`); a conversion that changes the length gives no
  diagram.
- **Text alternative** (`text`): "Show as text" prints the blocks as `<text> — <role name>` joined by ` · `.
- **Readings**: none per block; the example's own reading line follows the romanisation settings.

## Word maps (`word-map.json`, #276)

With `wordMaps` on, the **entry page** shows the words around the word as a small graph: the word in the middle and one
branch per kind, each branch named and drawn with its own line, its words as links.

### Compounds (`compounds`; the server)

`GET /api/entries/{id}/compounds` (signed-in users, not access tokens; 401 signed out, 404 for an unknown entry) answers
`{"compounds": [{"char": "好", "words": [<entry base> + "glosses": [{dictionaryId, gloss}]]}]}`: one group per **Han
character** of the entry's display form (`chars`: each once, in order, at most `maxChars` 4; kana and letters are not
characters, so a kana word answers no groups), each with the live **words** of the entry's language (kind `word`, not
the entry itself, no form equal to the entry's display form) that have a live form of `minLength` 2 to `maxLength` 6
characters, Han characters and kana only (no Latin letter or digit: CC-CEDICT's `K歌`), containing the character, and a
live sense of an installed dictionary (lookup hides the rest: an uninstalled dictionary's words). Of the shortest 3000 such words per character, they are ranked (`rank`): words in an installed level list first, the lowest
level order first (over all schemes), then the entry's priority (higher first), then the shorter matching form, then
the form's text (code-point order) and the id; a word an earlier character already shows is skipped; each character
keeps `perChar` words: 8 for one character, else `maxTotal` 12 shared out, at most 4 each. The glosses are a search
hit's (the first unfolded gloss of each dictionary, at most three). Nothing of the caller is read; no service-worker
caching (the page works offline without its map).

### The map (`map`; a client)

A client builds the branches, in this order, leaving out an empty one (`cases`):

1. **`compounds`**: the answer's groups, each word with its entry id, its first reading (`readings[0]`) and its first
   gloss.
2. **`related`**: the dictionaries' cross-references in sense order: each JMdict `xrefs` member's headword (before the
   first `・`), and each CC-CEDICT gloss's `see also X[...]` (`trad|simp[...]`: the simplified form, the traditional one
   in a traditional-script workspace); each once, never the word itself, never a word that is an opposite, at most
   `maxRelated` 8.
3. **`opposites`**: the `ant:` sense tags' headwords (`senses/README.md`) and each CC-CEDICT gloss's `opposite: ...
   X[...]` (the form as for related); each once, never the word itself, at most `maxOpposites` 8.
4. **`lookalikes`**: the look-alike sets of #228 (`lookalikes/`, as the entry page's "Easily confused with"): one group
   per character with look-alikes; a character entry's own group has no character.

Every branch holds groups `{char, words}` (`char` null outside compounds and a word's look-alikes). A word with an entry
id links to its page, any other to the search for its text. A reading shows only when the romanisation settings show
its type (`romanisation/`, `useRomanisation()`); kana always.

- **Drawing**: each branch's line is its own pattern (compounds solid, related dashed, opposites dotted, look-alikes
  double) beside its name, so the kind is never told by colour alone; there is no motion, and the focus outline of a
  link appears without a transition.
- **Text alternative** (`text`): "Show as text" prints one line per group: `Words with 主: 主要 zhǔyào (main)`,
  `Related: 自动`, `Opposites: 被动`, `未 looks like 末` (`Looks like 末` for a character's own), readings as shown.


## Pitch-accent lines (#281)

With `pitchAccent` on, a Japanese word's pitch accent (`pitch/`, contract 128: `GET /api/entries/{id}/pitch`) is drawn
as a line over the kana of each of its readings: on the **entry page** under the readings, on the **answer** of the
cards that show the word's reading (Recognise, Recall, Listening, Dictation; a card pinned to one reading draws only
that reading) and in the **reader's popup** (the word's entry). Nothing is drawn with the switch off, for a word that
is not Japanese (no request is made), for a reading no pack has, on a failed request or offline (the line never holds
up the layout).

- **The line** (from the served `pattern`): one slot per mora and one more, smaller, for a particle after the word.
  A slot whose letter is `H` carries a line over it; a mora that is `H` with an `L` after it (the particle's letter
  included) carries the **drop**: a short downward hook at its end. Heiban draws the line on to the particle with no
  hook; odaka ends the line with the hook on the last mora and leaves the particle low, so the two differ as the
  contract requires. The kana and the line are the reading colour (`--reading-accent`); there is no motion, and forced colours keep it (`currentColor`).
- **Several accents** of a reading are drawn one after the other, the more usual first, each with the source's tag
  (`tag`, served as given) as small text.
- **Text name**: each accent is one image whose name says the reading in kana, the kind and the drop:
  `study.aids.pitch.name` ("Pitch of はし: odaka, drops after mora 2"; "… heiban, no drop"); with a tag
  `study.aids.pitch.nameTag`. The kana of the drawing is not read out a second time.
- **Readings**: only the served kana is drawn and named; the answer carries no romanisation, so hidden romaji stays
  hidden. The kind is named as an interface term (`study.aids.pitch.kind.*`).
- **Credit**: each source pack once, as `study.aids.pitch.credit` ("Pitch accent from UniDic accent types (BSD-3-Clause)",
  worded as a credit so it does not read as the accent's value, #504), wherever lines are drawn.
- A client asks once per entry per session and remembers "none"; the service worker keeps no copy (contract 128).

## Gender colours (#429)

The switch `genderColors` (default on). A German noun (`de`, any region) whose entry has an `article` reading (the
article line of dewiktionary-hr, `das Haus, die Häuser`) with one article is drawn in its gender's colour: der from
Okabe-Ito blue `#0072b2`, die from vermillion `#d55e00`, das from bluish green `#009e73`, each moved toward the theme's
text until it reads on the panel (`readableOn`, 4.5:1, as the tone colours). Colour is never the only cue: der has a
solid underline, die a dashed one, das a dotted one, kept in forced colours, and the gender's name ("masculine (der)")
is in the text for screen readers and in the tooltip. A noun of two genders (`der/die See`) or none is plain. A noun
whose meanings differ in gender or plural has an article line per noun entry (contract 297: `der Gehalt, die Gehalte`
the content, `das Gehalt, die Gehälter` the salary, each sense tagged with its line): its genders are those of every
line, so it is plain unless they agree (Bank: die); a card pinned to one of the lines (a course word that names it)
takes that line alone, for its colour, the article line it shows and the article its typed answer accepts. The reader
popup names each meaning's line where it changes. Where:
the headword of a word's page, the front of a vocab card, the reader popup's term, and the singular of an article line
wherever readings are shown (`ToneText` with type `article`). The der/die/das drill colours its question's noun only after the answer. Web:
`apps/web/src/lib/aids/genders.ts`, `GenderWord.svelte`.

Russian (`ru`, #721; the profile's `genderAid` `grammar`): a noun whose entry's `grammar` attr (`inflection/grammar.json`)
names `m`, `f` or `n` takes der's, die's or das's colour and underline; its name is "masculine", "feminine" or "neuter"
(no article). A common-gender noun (`common`, named "masculine or feminine", marked m/f on a card), a plural-only noun
(it has no gender: named and marked "plural only", pl) and any other part of speech are plain. Where: the headword of a word's page and the gender's name in the line under it (`entry/WordFacts.svelte`,
where the name is always written), and on a card the word and its short mark (m, f, n; `CardGrammar.svelte`) on the front
of a vocab card and with the answer of the reverse, listening, dictation and speaking cards.

## Case colours (#429)

The switch `caseColors` (default on). Each row of a German noun's or a Russian noun's or adjective's (#721) declension
table on the word page (`inflection/`) is drawn in its case's colour: nominative from Okabe-Ito sky blue `#56b4e9`,
genitive from reddish purple `#cc79a7`, dative from orange `#e69f00`, accusative from yellow `#f0e442`, and Russian's
instrumental from Dark2 blue-violet `#7570b3` and prepositional from tab10 brown `#8c564b` (Okabe-Ito has no hue left:
of the candidates that are no gender's hue, these two are furthest, in CIELAB, from the other cases, the gender hues
and the text on qinqin's five themes), each made readable on the panel (`readableOn`, as above; six different colours on a light and a dark theme). A
Russian adjective's short-form row has no colour. The gender hues are not used. Colour is
never the only cue: every row starts with the case's name (a row header); in forced colours the system's text colour
is used. Web: `apps/web/src/lib/aids/cases.ts`, `lib/entry/EntryInflection.svelte`.
