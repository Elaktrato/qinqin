# Drills (`drill.<id>` events) and the Practice area

The drills framework (v0.9.0 plan §3; plan `docs/superpowers/plans/2026-11-28-drills-framework.md`). A **drill** asks
about **items** outside the flashcard queue: the conjugation trainer (#178), measure words and counters (#179), tone
pairs (#180) and look-alike characters (#228). Each answer is a study event; each item has its own spaced schedule,
replayed from its answers through FSRS exactly as a card's reviews are; nothing is stored. The drills live in one
**Practice** area (the core feature `practice`, `features/`), with a round per drill and a "Practise weakest" round
across them. Drill work counts in the heatmap, the weekly summary, goals, EXP and the streak.

## Drills and items

- A **drill id** matches `^[a-z][a-z0-9]*(-[a-z0-9]+)*$`, at most 32 characters, and is never `weakest` (the name of
  the round across drills, `/practice/weakest`).
- An **item key** names one scheduled item inside a drill: a string of **1 to 200 code points** (not UTF-16 units)
  with no white space (the Unicode property `White_Space`, the ideographic space U+3000 and the no-break space
  included) and no control character (`Cc`, C0, DEL and C1). Its inner structure is the drill's own. The planned
  shapes (each drill's builder pins its own in its contract):

  | Drill | Item | Example |
  | --- | --- | --- |
  | conjugation (#178, `conjugation/`; modes `produce`, `recognise`) | word × form family: `<entryId>:<family>` (a table language's family is a tense, Korean's a speech level or the connecting forms, `conjugation/tables.json`) | `1234:te-form`, `5678:preterite` |
  | measure words and counters (#179, `counters/`; modes `produce`, `choose`): `measure-words`, `counters` | the noun: `<entryId>` | `5678` |
  | counter readings (#179, `counters/`): `counter-readings` | counter × number: `<counterId>:<number>` | `hon:3` |
  | tone pairs (#180) | the pair of citation tones: `<t1>-<t2>` (`5` neutral) | `3-4` |
  | look-alike characters (#228, `lookalikes/`; modes `recognise`, `choose`): `look-alikes` | the set: its characters in the set's order | `未末` |
  | translation (#307, `translation/`; modes `exercise`, `recall`): `translation` | the prompt key | `tatoeba:101` |
  | sentence dictation (`dictation/`; mode `type`): `sentence-dictation` | the saved sentence's id | `4711` |
  | hear the tones (contract 211; mode `hear`): `hear-tones` | the tone pair's item (`tones/pairs.json`), its own schedule | `3-4` |
  | hear the pitch (contract 211; mode `hear`): `hear-pitch` | the pitch kind (`pitch/patterns.json`) | `odaka` |
  | sound pairs (contract 302, web `features/practice/soundPairs/`; mode `hear`): `sound-pairs` | the contrast's id in the language's data | `p-pp-ph` |
  | similar words (contract 309, web `features/practice/similarWords/`; mode `choose`): `similar-words` | the group's id in the language's data | `zhidao-renshi` |
  | der, die or das (German nouns, web `features/practice/articles/`; mode `choose`): `articles` | the noun: `<entryId>` | `5678` |
  | noun gender (Russian nouns, #722, web `features/practice/genders/`; mode `choose`): `genders` | the noun: `<entryId>` | `5678` |
  | aspect pairs (Russian verbs, #722, `features/practice/aspectPairs/`; mode `choose`): `aspect-pairs` | the verb: `<entryId>` | `5678` |
  | case endings (Russian nouns, #722, `features/practice/caseEndings/`; mode `choose`): `case-endings` | noun × case: `<entryId>:<case>` | `5678:genitive` |
  | particles (Korean, #209, `features/practice/particles/`; mode `choose`): `particles` | frame × noun: `<frame id>:<noun>` | `eat:사과` |
  | polite forms (Korean, #209, `features/practice/politeForms/`; mode `choose`): `polite-forms` | verb × tense: `<dictionary form>:<tense>` | `먹다:past` |
  | number readings (Korean, #209, `features/practice/numberReadings/`; mode `choose`): `number-readings` | counter × number: `<counter>:<number>` | `개:3` |
  | cases (German nouns, `features/practice/cases/`; mode `choose`): `cases` | noun × case: `<entryId>:<case>` | `5678:dative-plural` |
  | adjective endings (German, `features/practice/adjectiveEndings/`; mode `choose`): `adjective-endings` | determiner × case × gender: `<determiner>:<case>:<gender>` | `indefinite:dative:m` |
  | separable verbs (German, `features/practice/separableVerbs/`; mode `choose`): `separable-verbs` | verb × sentence kind: `<verb>:<kind>` | `anrufen:perfect` |
  | word order (German, `features/practice/wordOrder/`; mode `order`): `word-order` | the sentence's id in the data | `zu-hause-weil` |

- The **schedule key is the item**, whatever the mode: a drill that wants separate schedules per direction puts the
  direction into its item keys.

## The event

```
{type: "drill.<id>", payload: {item: "<item key>", mode: "<mode>", grade: 1 | 2 | 3 | 4}}
```

- One type per drill: `drill.` and the drill id.
- `mode` is the drill's direction or exercise (`produce`, `recognise`, `choose`, …): the id pattern, at most 32
  characters. Every mode of a drill counts for the same item.
- `grade` is an FSRS grade as for a review: 1 Again, 2 Hard, 3 Good, 4 Easy. A drill that only knows right and wrong
  writes 3 or 1; a right answer after a hint can be 2.
- Member order is part of the shape (`build`). A drill may add members **after** these, in its own order (#228: the
  character asked and the one chosen, `asked`, `given`; the web's `DrillAnswerInput.extra`, Go's `drills.Payload`
  members); they never replace the three, and a client ignores members it does not know.
- Written once per answered question, in the item's workspace, through the normal event path (the web: the session's
  outbox, `ReviewOutbox.recordEvent`, write-ahead, retried, seen by the study history while it waits).

A client reads an event as an **answer** (`parse`) when its type is `drill.` + a valid drill id, the payload is an
object (not an array) with a valid item key, a valid mode and an integer grade 1..4, and `ts` parses as an instant.
A client parses **every** valid drill id, also one it does not offer (a newer client's drill). Anything else is no
answer and counts nowhere.

## The registry

`registry` in `drills.json` lists the drills a **server counts as activity** and a client offers as an activity
source (goals, the weekly summary): `tone-pairs` (#180, items and rules in `tones/pairs.json`), `conjugation`
(#178, `conjugation/`), `measure-words`, `counters`, `counter-readings` (#179, `counters/`), `look-alikes` (#228,
`lookalikes/`), `translation` (#307, `translation/`), `sentence-dictation` (`dictation/`), `hear-tones` and `hear-pitch` (contract 211, below), `sound-pairs` (contract 302, "Sound pairs" below), `similar-words` (contract 309, "Similar words" below), `articles` (German der/die/das), `genders`, `aspect-pairs` and
`case-endings` (Russian, #722, "Grammar drills" below), `plurals` (also German) and `verb-forms` (Portuguese, #746, Spanish,
#207, Italian and French, "Grammar drills"), `affixes` and `classifiers` (Malay, "Grammar drills"), `particles`, `polite-forms` and `number-readings` (Korean, #209, "Grammar drills"), `cases`, `adjective-endings`, `separable-verbs` and `word-order` (German, "Grammar drills"), `collocations` (words that go together, `collocations/README.md`). Go `drills.IDs` and the web's `DRILL_IDS`
(`lib/studycore/drills.ts`) must equal it (both decode the fixture).

### Adding a drill

1. Its id and item key shape in its own plan and contract; the id in `registry` (`drills.json`), Go `drills.IDs`
   (`server/internal/drills/drills.go`) and web `DRILL_IDS`. The activity rule follows (one `count` rule, feature
   `practice`); add it to `events/activity.json` `rules` too.
2. The activity words `activity.source.drill.<id in camel case>.label` / `.count`, as literal keys in
   `DRILL_WORDS` (web `lib/activity/sources.ts`; a test checks one pair per registered id).
3. The web drill definition (`lib/features/practice/drills.ts`, `DrillDef`): title, description, the languages it
   applies to (`DRILL_LANGUAGES` in `lib/features/practice/applies.ts`, which the navigation reads), its candidate
   items and its question component, its `icon` on the Practice list, and optionally an `overview` shown under the
   drills on the Practice list (its items, its own answers, the states; the tone-pair grid) and an `href` its row
   opens instead of its round (the translation page). The framework does the rest: the
   Practice list, the rounds (also the drill's own weakest round, `/practice/<id>/weakest`), the events, the
   schedule, the counting.

### Grammar drills (#722)

Three web drills for a language whose profile names them (`languages/profiles.json`): `genders` where `genderAid` is
`grammar`, `aspect-pairs` and `case-endings` where `grammarDrills` lists them (Russian); Korean's three and German's
five below. They read the learner's
studied cards' entries (`POST /api/entries/bases`: the `stress` reading, the `grammar` and `declension` attrs,
`inflection/`) and the language's drill data (`apps/web/src/lib/features/practice/grammarData/<language>.json`, written
for the project, CC BY-SA 4.0, reviewed by agents acting as native teachers): the aspect pairs and the verbs kept out of
their wrong choices, one sentence frame per case with one gap `___`, the other form of the preposition before the gap
(`о` → `об`, `с` → `со`, by a pattern of the answer form and a word list), the skip lists (words matched by their
letters without stress marks: `all`, per drill, per case) and `askOnly`, the nouns a case is asked of when only some
are (the dative: people, animals, food and drink, weather and seasons, meals and events, messages and gifts). A file
with a problem is not used. Each answer is mode `choose` (German's `word-order`: `order`), grade 3 (right) or 1 (wrong), with `given`.

- **`genders`**: a noun whose `grammar` gives one gender `m`, `f` or `n`; not common gender, plural-only, a noun
  without a gender or a word of the skip lists `all` and `genders`. `given` is the gender picked.
- **`aspect-pairs`**: a verb whose stressed spelling is in a listed pair and whose `aspect` is that of its side (the
  imperfective first); asked for its partner among four verbs of the other aspect from the list: the partner and three
  others, reflexive like the partner where the list has enough, never one the verb's own `aspectPartners` names or the
  data keeps out (always, or for that verb), one of them with the longest common ending with the verb or the partner
  (stress and -ся removed) when it is 4 letters or more or -йти; in an order fixed by the item. `given` is the verb
  picked.
- **`case-endings`**: per noun with all six singular forms (not indeclinable, plural-only, skipped, or with a form of
  two vowels or more that has neither a stress mark nor ё) one item per case after the nominative, unless the skip lists
  leave out that case or the case's `askOnly` list does not name the noun. One form is right: the case's first form,
  where for the genitive and the prepositional a form in -у or -ю (partitive, locative) never counts; a prepositional
  whose remaining forms differ only in stress takes the dative's stress (о две́ри), one whose forms differ in spelling
  is not asked, and a case with no form left is not asked. The choices are the right forms of the six cases (the
  nominative's first), one per spelling (stress ignored), at least three, in an order fixed by the item. The candidate
  items come noun by noun in passes, each noun one case further on in the next pass. `given` is the form picked.

**Portuguese (#746)** lists `genders`, `plurals` and `verb-forms`. Its drill data (`grammarData/pt.json`) holds each
gender's definite articles (`m`: o, os; `f`: a, as), the tenses the verb drill asks (`present`, `preterite`,
`imperfect`) with one frame per tense and person (`eu ___` …, one gap) and skip lists `all`, `genders`, `plurals` and
`verb-forms`, matched by the word's letters lowercased with its accents kept; in `genders` and `plurals` an entry
`word:detail` leaves out only the entries of the word with that gender (`cor:m`) or that plural (`cão:cãos`).

- **`genders`** (Portuguese): a noun whose `grammar` gives `m` or `f`; the choices are the articles o and a. `given`
  is the gender picked.
- **`plurals`**: a noun with gender `m` or `f`, exactly one plural in `grammar`, no space or hyphen, ending in -ão,
  -l after a vowel or -m. The choices are the plural and the forms the ending's other rules make (-ão: -ões, -ães,
  -ãos; -al: -ais, -ales, -als; -el: -éis (none after a written accent), -eis, -eles, -els; -ol likewise with -óis,
  -ois; -ul: -uis, -ules, -uls; -il: -is, -eis, -iles, -ils; -m: -ns, -ms, -mes), never one of the entry's own forms
  (its plural, feminine or feminine plural), at most four and at least three, in an order fixed by the item. `given` is
  the form picked.
- **`verb-forms`**: per verb with a `conjugation` table (no space or hyphen, not skipped) one item per asked tense and
  person `1s`, `2s`, `3s`, `1p`, `3p` (vós is not asked) whose cell has a form. The right form is the cell's first; the
  choices are it and the first forms of the tense's other persons, one per spelling (accents count: falámos is not
  falamos), never one of the cell's own forms, at least three, in an order fixed by the item. The items come verb by
  verb in passes, each verb one slot (tense × person, in that order) further on in the next pass. `given` is the form
  picked.

**Spanish (#207, the Spanish of Spain)** lists the same three, read by the same parser
(`grammarData/romance.ts`, one spec per language). Its drill data (`grammarData/es.json`) holds `m`: el, los; `f`: la,
las, the same three tenses (the preterite being Spain's pretérito indefinido) with a frame for each of six persons
(`1s` … `3p`, `vosotros ___` included: Spain teaches vosotros) and the same skip lists. A file whose `language` is not
the spec's, or whose frames do not name exactly the spec's persons, is not used.

- **`genders`** (Spanish): as Portuguese, with the choices el and la; a feminine noun whose IPA reading begins with a
  stressed a (`ˈa`, the h being silent; without IPA, a written á or há) is never asked, since it takes el (el agua,
  el hacha), and the skip list names the common ones too; nor is a masculine noun whose `feminine` forms name the
  word itself (cliente: cliente, clienta), which takes both articles for a person. The meaning shown in the three
  Spanish drills is the first gloss whose leading labels say neither archaic, obsolete or dated nor a region of Latin
  America (unless they name Spain too), or the first gloss when every one does.
- **`plurals`** (Spanish): a noun with gender `m` or `f`, exactly one plural, no space or hyphen, ending in a
  consonant other than -s and -x, not a feminine noun that takes el. The choices are the plural and the forms made by
  adding -es to the word as written and with its acute accents dropped (-z also as -ces), then, only while there are
  fewer than three, the word plus -s (luz: luces, luzes, luzs; canción: canciones, canciónes, cancións; lápiz: lápices,
  lapices, lápizes), never one of the entry's own forms, at most four and at least three, so a noun whose plural is
  just -es (ciudad, tren) is not asked.
- **`verb-forms`** (Spanish): as Portuguese, with the six persons; the choices are up to six forms.

**Italian (standard Italian)** lists the same three, read by the same parser with its own spec. Its drill data
(`grammarData/it.json`) holds `m`: il, i; `f`: la, le, the present, the imperfect and the future with a frame for each
of six persons (`1s` … `3p`: io, tu, lui/lei, noi, voi, loro) and the same skip lists. The articles the drills show
come from the noun's first sound (`grammarData/italianArticles.ts`), the file's being only the fallback: il, lo (before
s + consonant, z, gn, ps, pn, x, y and i + vowel) or l' (before a vowel or h + vowel), la or l'; i, gli or le. An
elided article is joined to the noun without a space (l'amico).

- **`genders`** (Italian): the choices are the two definite articles the noun would take (il and la, lo and la), or un
  and un' where both would be l' (acqua). A noun beginning with h, w, y, k, j, x, ps, pn or gn, or with a character
  other than letters, spaces and hyphens (S.p.A., po'), or with two capitals (SMS, read by its letter names: l'SMS),
  or a phrase whose first word is an article (la notte dei tempi) is never asked (its article varies). The meaning
  shown in the three Italian drills is the first gloss whose leading labels say neither archaic, obsolete nor dated,
  or the first gloss when every one does.
- **`plurals`** (Italian): a noun with gender `m` or `f`, not `plural-only`, written in letters only, exactly one
  plural (or none, for a noun ending in an accented vowel or a consonant, which is its own plural: città, film), whose
  plural is not just -o or -e to -i nor -a to -e. A noun ending in an accented vowel or a consonant is asked only when
  its plural is the word itself (a loanword's listed plural managers is not asked: standard Italian says i manager).
  The choices are the plural and the learner's other spellings of its ending, keeping the gender: -co/-go: -ci, -chi,
  then the singular; masculine -ca/-ga: -chi, -ci, then the singular; feminine -ca/-ga: -che, -ce, then the singular
  and -chie; -cia/-gia: -cie, -ce, then the singular; -io: -i, -ii, then the singular; another masculine noun in -a:
  -i, -e, then the singular; a noun that does not change: the word, -i and -e with the accent dropped (città, citti,
  citte), then the plain spelling; a consonant ending: the word, -s, -i; any other noun whose plural is none of the
  rule's forms (uomini, uova): the regular plural and the singular. Never the entry's plural, feminine or feminine
  plural as a wrong choice (the singular may be one), at most four and at least three. The plural's article follows
  the plural's first sound, feminine for a masculine noun in -o whose plural ends in -a (l'uovo, le uova; il
  capolinea keeps i capilinea). A noun whose article varies (h, w, y, k, j, x, ps, pn, gn, two capitals) is not asked here either.
  Uncountable nouns, which the dictionary also lists without a plural, are left out only by the skip list, which is
  made by hand and not complete.
- **`verb-forms`** (Italian): as Spanish, with the six persons; a verb whose infinitive does not end in -re (a
  pronominal verb: chiamarsi, andarsene, esservi, fargliela) is never asked, here or in `conjugation`.

**French (the French of France)** lists the same three, read by the same parser with its own spec. Its drill data
(`grammarData/fr.json`) holds `m`: le, les; `f`: la, les, the présent, the imparfait and the futur simple with a frame
for each of six persons (`1s` … `3p`: je, tu, il/elle, nous, vous, ils/elles) and the same skip lists. The dictionary
does not mark the aspirated h, so the articles come from `grammarData/frenchArticles.ts`, with the project's list of
nouns and verbs with an aspirated h (hibou, hache, héros, haricot, huit, haïr...) and of words that never elide (onze,
oui): le or la, l' before a vowel or a mute h; les.

- **`genders`** (French): the choices are le and la, or un and une where the noun would take l' or begins with h
  (arbre, eau; hibou, hôtel, whether its h is aspirated or not). A noun with a character other than letters, spaces,
  hyphens and apostrophes (M.), with two capitals (TGV) or whose first word is an article (le Pen, l'Oréal) is never
  asked. The meaning shown in the three French drills is the first gloss whose leading labels say neither archaic,
  obsolete, dated nor historical nor name a region outside France (Quebec, Belgium, Switzerland, Africa...), or the
  first gloss when every one does.
- **`plurals`** (French): a noun with gender `m` or `f`, not `plural-only`, written in letters only, whose first listed
  plural (or the word itself, for a noun listed without a plural that ends in -s, -x or -z) is the answer; the other
  listed plurals are never wrong choices (yeux, œils). A noun whose plural is just -s is not asked unless its ending
  invites another: -eau, -au, -eu: -x, -s, then the singular; -ou: -s, -x, then the singular; -ail: -aux, -s, then the
  singular and -aus; -al: -aux, -s, then the singular and -aus; a noun in -s, -x or -z, asked only when it is its own
  plural (le bras, les bras; la voix; le nez): -es and -s cut to -x for -s, -s and -es for -x and -z; any other plural
  (yeux, cieux, messieurs): -s, -x, then the singular. At most four and at least three. The plural shows les, or des
  where the singular begins with h (un hibou, des hiboux).
- **`verb-forms`** (French): as Spanish, with the six persons; the frame je ___ becomes j'___ before a form that begins
  with a vowel or with h unless the verb's h is aspirated (j'aime, j'habite; je hais), and a form the cue would not fit is no choice (je ___ of aller offers vais, vas, va and
  vont, not allons or allez). A verb written with its pronoun
  or with a space, hyphen or apostrophe (se laver, s'asseoir), or whose infinitive does not end in -er, -ir or -re, is
  never asked, here or in `conjugation`.

**Malay** lists `affixes` and `classifiers`, two drills of the project's own data (`grammarData/ms.json`: per verb
root its sentences, each with one gap `___`, the form that fills it and exactly three that do not, all four different,
and an English translation; the counting words with what each counts, at least four; the nouns with every counting
word accepted for them, the usual one first). Words are matched by their letters lowercased; a root is also found by
the answer of any of its sentences unless that form is itself a root or the answer of two roots. A file whose
`language` is not `ms` or with a problem is not used.

- **`affixes`**: per studied entry whose written form finds a root (each root once, for its first entry in the order
  of first review), one item per sentence, `<entryId>:<sentence index>`. The choices are the answer and the three
  wrong forms, in an order fixed by the item. `given` is the form picked.
- **`classifiers`**: per studied entry whose written form is a listed noun (each noun once), the item is the entry id.
  The question counts it with a number from dua to sembilan fixed by the item (tiga ___ kucing); the choices are its
  usual counting word and three counting words it does not take, never buah for a noun whose list has neither orang
  nor ekor, in an order fixed by the item. Any counting word of the noun's list is right. `given` is the counting
  word picked.

**Korean (#209)** lists `particles`, `polite-forms` and `number-readings`. Unlike the others they do not read the
learner's cards: every item of the language's drill data (`grammarData/ko.json`, parsed by `grammarData/korean.ts`) is
a candidate from the start. The file holds the particle frames (an id, the function `subject`, `topic` or `object`, a
text with one noun slot `{n}` and the nouns it is asked with: answers to a question asking the subject or the object,
and contrasts after `X는 …. 그런데`, so one function is clearly right; an optional `notOffered`, one other function
the frame allows too, such as a contrastive `topic` in 오늘은 시간___ 없어요), an optional `otherVerbs` (regular
verbs whose real polite forms are never offered as wrong: 나다, 지다), the verbs and adjectives (dictionary form, class
`regular`, `ㄹ`, `하`, `ㅂ`, `ㄷ`, `ㅅ`, `르`, `ㅎ` or `으`, `verb` or `adjective`, and the polite present and past,
which must be the forms the class's rule makes, `politeForms/conjugate.ts`) and the counters (the counter, the system
`native` or `sino`, an optional context word shown before the number, the numbers asked, 1 to 99). A file with a
problem is not used.

- **`particles`**: per frame and noun (in passes: each frame's first noun, then each frame's second …). The right
  particle is the function's form after a final consonant (이, 은, 을) or a vowel (가, 는, 를); the four choices are it,
  the function's other form and the forms of the two other functions that fit the noun (a `notOffered` function
  replaced by 에: 시간에), each shown on the noun, in an order fixed by the item. `given` is the particle picked.
- **`polite-forms`**: per verb, the polite present (the 아/어 form + 요) and the polite past (the 아/어 form with ㅆ +
  어요), in two passes of alternating tenses. The choices are the right form, the first two of the class's mistakes
  that are neither it nor the other tense's form (an irregular verb as a regular one: 덥어요; a regular verb in ㅂ, ㄷ
  or ㅅ as an irregular one: 이워요; ㅎ dropped without the vowel change: 빨가요; ㅅ dropped and contracted; the
  other vowel: 먹아요, 예빠요; the stem with 요: 되요, 마시요; 됬어요; an uncontracted 가아요, 켜어요, 바쁘아요; the past
  without 어: 먹었요) and the other tense's form, in an order fixed by the item; never a standard spelling (보아요,
  되어요), a spelling common in speech (바뻐요, 아퍼요) or a real form of an `otherVerbs` verb (나요, 져요).
  `given` is the form picked.
- **`number-readings`**: per counter and number (in passes). The right reading is the native number in its form
  before a counter (한, 두, 세, 네, 스무; 스물두) or the Sino-Korean one (일, 이, 삼; 십오), a space, the counter; a month
  is one word (삼월; 유월, 시월). The choices are it, the other system's reading, the native number's whole form where it
  differs (셋 개, 스물 살) and the months 6 and 10 as they are not said (육월, 십월), distinct, at least two (개월 below 6 has none and no
  item: 세 개월 is heard in speech), in an order
  fixed by the item. `given` is the reading picked.

**German** lists `cases`, `adjective-endings`, `plurals`, `separable-verbs` and `word-order`. Its drill data
(`grammarData/de.json`, parsed by `grammarData/german.ts`) holds the case frames (a case `accusative`, `dative`,
`genitive` or `dative-plural` and a text with one gap `___` for the article and the noun; every case has one), the
nouns never asked in the plural (`noPlural`), the plural-only nouns (`pluralOnly`), skip lists `cases` and `plurals`
(words matched by their written form), the adjective frames (per case nominative, accusative and dative a singular, a
plural and an optional mass text, one gap each) and phrases (an adjective, an optional stem before the ending, a noun
with its gender `m`, `f` or `n` and its plural, or `mass: true` and no plural, and an optional `possessive: false`
for a noun odd after meine in the plural; every gender has a count and a mass
noun), the verbs (the infinitive, its prefix, `separable`, the subject as inside a sentence, the present form without
a separable prefix or with an inseparable one, the text after the verb, the perfect's auxiliary and the text after it,
the participle, the main clause before dass, an English and a Croatian meaning) and the word-order sentences (an id, a
level A1, A2 or B1, a rule, the blocks in order written as inside a sentence with `,` where a comma goes, an optional
`fixed` 0 or 1 (1 when left out), optional `accept` orders of the same blocks with the same fixed start, the end mark
and an English and a Croatian translation). A file whose `language` is not `de` or with a problem is not used. Meanings
and translations show in Croatian for a Croatian interface, else in English. A German noun is a noun written with a
capital whose entry has exactly one `article` line naming one article and the entry's written form, with at most one
plural (`der Hund, die Hunde`), not an adjectival noun in its strong form (`der Erwachsener, die Erwachsene`) nor a
`die` line whose plural is the word itself; its `declension` attr, where there is one, has cells with their article (`dem Hund`).

- **`cases`**: per noun (not in the case skip list) one item per case it is asked in, in passes as `case-endings`. The
  right article is the case's for the gender (accusative den, die, das; dative dem, der, dem; genitive des, der, des;
  dative plural den); the choices are always der, die, das, den, dem, des. With a table (used only when its nominative
  singular and plural name the line's, so not a homograph's) the noun's form is the case's first cell, or the article
  and the written form where that is listed after a first cell with a dated -e (dem Tagebuche), whose article must be
  the right one; without one the singular is the written form, the dative plural the line's plural with -n when it
  ends in -e, -el or -er, the genitive is not asked, nor a singular case of a masculine or neuter noun whose plural is
  the word plus -n or -en (der Junge, die Jungen) or that ends in -e and names no plural (der Glaube), nor the dative
  of a die noun whose line names no plural (die Milch; die Leute). A `pluralOnly` noun, or one whose table has no singular, is asked only in the
  dative plural; a `noPlural` noun never in it. The frame is the case's frames at the item's answers modulo their
  number. `given` is the article picked.
- **`adjective-endings`**: every slot of the determiners `definite`, `indefinite` and `none`, the three cases and the
  genders `m`, `f`, `n` and `pl` (36), the data's own phrases, every slot a candidate from the start, in the order
  der and ein nominative, der and ein accusative, none nominative and accusative, then the datives. A singular slot
  with no determiner takes a mass phrase, every other slot a count one (the indefinite plural only one not marked
  `possessive: false`); the phrase is the slot's at its answers
  modulo their number (an order fixed by the slot). The determiner is der … (definite), ein … with meine, meinen in the
  plural (indefinite), none; the ending is the weak, mixed or strong one; the dative plural noun takes -n as above. The
  choices are the stem with -e, -en, -er, -es, -em. `given` is the form picked.
- **`plurals`** (German): a German noun with a plural on its line, not `noPlural`, `pluralOnly` or in the plural skip
  list. The choices are the plural and the forms the other patterns make, in this order: a feminine noun -nen (after
  -in), -(e)n, umlaut + -e, -e, -s, the word; a noun in -er, -el, -en, -chen or -lein the word, umlaut, -n (after -er
  or -el; -en after -lein), -s; another noun in -e: -n, -s, the word; another masculine -e, umlaut + -e, -en, umlaut +
  -er, -er, -s; another neuter -e, umlaut + -er, -er, -s, -en, umlaut + -e (the umlaut on the last vowel before a
  consonant once -e, -er, -el or -en is set aside; none where that vowel is no a, o, u, au or aa). Never one of the
  table's nominative plurals, nor without a table -s after a noun in -a, -i, -o or -u, or a form in -e beside an -s
  plural (nouns with other common double plurals, such as Wort, Onkel or Wagen, are in the plural skip list); at most four, at
  least three, in an order fixed by the item.
- **`separable-verbs`**: per verb three items, `present`, `subordinate`, `perfect`, the verbs the learner studies first
  (by written form, in the order of first review), then the file's order, in passes. The choices are the right
  sentence and two wrong ones, in an order fixed by the item: separable present unsplit in second place and split
  before the text after the verb; subordinate split and unsplit in second place; perfect ge- before the prefix and
  with no ge-; inseparable present split at the end and split before the text, subordinate as separable, perfect with
  ge- before and after the prefix. `given` is the sentence picked.
- **`word-order`**: per sentence one item, every sentence a candidate from the start, by level, the rules in turn
  within a level. The question shows the fixed blocks and the others shuffled by the item and its answers so far (never
  in a right order); the answer is right when the placed blocks are the sentence's order or an accepted one (commas
  not counted). Mode `order`, grade 3 or 1, `given` the blocks placed joined with a space.

### Sound pairs

A web listening drill, **`sound-pairs`**, for each language with sound-pair data
(`apps/web/src/lib/features/practice/soundPairs/<language>.json`: `de`, `es`, `ja`, `ko`, `pt`, `ru`; written for the
project, CC BY-SA 4.0, reviewed by agents acting as native teachers, `REVIEW.md` beside it). A file holds `contrasts`,
each an `id` (the item), a `name` in study-language notation (`ㅂ · ㅃ · ㅍ`, `ы · и`; the item's label) and `sets` of
two or three real words that differ only in that sound; a word is a string, or `{text, reading}` where the script
hides the sound (Japanese 病院 びょういん: the reading is spoken and shown first). Within a set no two words are spoken
alike. A contrast may name `regions` (`["ES"]` for Spain's s · z): it is then left out for a workspace language that
names another region (`es-419`); a bare `es` takes it. A file with a problem is not used: the drill has no items.

The items are the file's contrasts, every one a candidate from the start (the learner's cards are not read). A
question takes the contrast's set at its answers so far modulo its sets; the word played and the order of the choices
are fixed by the item and that count. The word is played with no text through the usual voices, in the workspace language, as it is (no recordings: the
words are not entries), and the set's words are the choices; then every word of the set can be played side by side.
Right is grade 3, wrong 1, mode `hear`, with `asked` (the word played) and `given` (the word picked), both as spoken.

### Similar words

A web drill, **`similar-words`**, for each language with similar-word data
(`apps/web/src/lib/features/practice/similarWords/<language>.json`: `de`, `en`, `es`, `ja`, `ko`, `lt`, `ms`, `pt`,
`ru`, `zh`; written for the project, CC BY-SA 4.0, reviewed by agents acting as native teachers, `REVIEW.md` beside
it). A file holds `groups`, each an `id` (the item), two to four `words` (`text` as a dictionary writes it, `hant` for
a traditional Chinese form, `reading` (pinyin, kana), `gloss`), a `note` on when to use which and `examples`: a
sentence with one gap `___` (`hant` for traditional Chinese), the group `word` that fills it, the `fill` where the gap
takes another form of it (German weiß for wissen) and the `meaning`. Glosses and notes are written per interface
language with English required; a `meaning` needs no English (an English sentence is translated into German and
Croatian). The texts follow the interface language, else English. Every word is the answer of some example; a file
with a problem is not used: the drill has no items.

The items are the file's groups, every one a candidate from the start (the learner's cards are not read). A question
takes the group's example at its answers so far modulo its examples and shows it with its gap and its translation; the
order of the choices is fixed by the item and that count. A zh-Hant (zh-TW, zh-HK) workspace reads the traditional
forms. Right is grade 3, wrong 1, mode `choose`, with `asked` (the word that fits) and `given` (the word picked), both
as the data writes them (simplified Chinese). After the answer the group is shown side by side; an entry page shows
the groups that have its word (as written or in its traditional form).

## Schedule (`schedule.json`)

Per drill item of a workspace: its answers in `(instant of ts, id)` order are replayed as a card's reviews
(`scheduler/README.md`, "Replay"): `createEmptyCard(t₀)`, then `next(card, tᵢ, grade)` for each answer, on the
**study clock** (vacation days frozen, `scheduler/README.md`: the instants fed are `max(v(tᵢ), fᵢ₋₁)`, the due is
mapped back with `inverse`), with the **default FSRS weights** `default_w` (never the workspace's flashcard parameter
set). The result: `due`, `stability`, `difficulty`, `state` (0 New, 1 Learning, 2 Review, 3 Relearning) and the
number of `answers`.

**Retrievability** at `now`: `forgettingCurve(w, elapsed, stability)` (ts-fsrs, `ts-fsrs/models/fsrs-6`) with
`elapsed = max(0, v(now) − f_last) / 86 400 000` days, `f_last` the study-clock instant of the last answer as fed.

The fixture is generated from plain ts-fsrs by an oracle that shares no code with the web module
(`scripts/contracts/gen-drills-fixtures.mjs`, `--check` exits 1 when it is stale); `clock` lists frozen runs
`{a, days}` as the study clock's runs. Compare `due` as an instant and the numbers to 8 decimals.

## Rounds (`pick.json`)

- **A drill's round** (`round`): from the drill's candidate items (the items the learner can practise now, in the
  order the drill introduces them; duplicates count once), in this order and at most **20** (`roundSize`):
  1. the **due** items (`due <= now`), earliest due first, then by item key;
  2. **new** items (no answer), in the drill's order, at most **10** (`newPerRound`);
  3. the items **not due yet** (`ahead`), lowest retrievability first, then earliest due, then item key.

  An answered item that is no longer a candidate (the word left the decks) is not picked. A round is never empty
  while the drill has candidates. A wrong item is not asked again inside the round; FSRS makes it due a minute later.
- **Practise weakest** (`weakest`): over the drills that apply to the workspace (`candidates`, each with its candidate
  items), every candidate item with at least one answer, **lowest retrievability at `now` first**, then drill id, then
  item key; at most 20. Unseen items have no measure and are not weak.

String order is plain UTF-16 code unit order.

## What an answer counts for (`counting.json`)

- **Activity** (`events/activity.json`, `stats/`): one `count` rule per **registered** drill: type `drill.<id>`,
  feature `practice`. Every answer is a point (the payload is not read, as for the scripts trainer); `raw` is the
  same number, so a daily goal `activity:drill.<id>` (`goals/`) counts answers, and the weekly summary shows it as an
  activity row. A drill the server has not registered scores nothing.
- **EXP** (`scheduler/xp.json`): `answerXp` 5 plus the review grade bonus (Again 0, Hard 0, Good 5, Easy 10) per
  answer; the daily bonus stays a bonus for a day with a review.
- **Streak** (`scheduler/streak.json`): a learner day with an answer counts like a day with a review, everywhere the
  streak is shown, and for the milestones' `streak` and `days-active` families (`milestones/`). Vacation days are
  neutral.

## The Practice area (web)

`/practice` lists the drills that apply to the workspace language, each with its due, learning and new counts and a
"Practise" button, and "Practise weakest" once an item has an answer; `/practice/<id>` is a drill's round and
`/practice/weakest` the round across drills; `/practice/<id>/weakest` is the `weakest` pick over that drill alone (the
tone-pair grid's "Practise my weakest pairs"). Practice is in the navigation only while a drill applies to the
workspace language. Every screen fits a 360 px phone and shows readings only through the romanisation settings
(`settings/README.md`, `romanisation`).

A workspace may hide drills: the workspace-settings key `practiceDrills` (`settings/README.md`), an object drill id →
boolean (`switches.json`). A drill it names with `false` leaves that workspace's Practice list and the "Practise
weakest" round; any other value, or a drill it does not name, shows, so a drill added later shows until the learner
hides it. A client writes it by merge patch, `false` to hide and `null` to show again. Setup writes it from the study
goals the learner picks (the drills of no picked goal hidden) and Settings → Features switches one drill at a time.
Hiding only hides: the answers given stay, count and keep their schedules, the mistake notebook still names them
and the review forecast still counts their items; the Study hub's Practice count leaves them out. A hidden drill's
own address (`/practice/<id>`, the notebook's link) still opens its round. Setup writes the
key only where a workspace has none yet (or where it wrote it itself in the same run).

| File | Rule | Decoded by |
| --- | --- | --- |
| `drills.json` | `constants`, `registry`, `ids`, `items`, `build`, `parse` | web: `apps/web/src/lib/studycore/drills.contract.test.ts`; Go: `server/internal/drills/drills_contract_test.go` |
| `schedule.json` | the replay and retrievability of each item | web: `apps/web/src/lib/studycore/drills.contract.test.ts` |
| `pick.json` | `round`, `weakest` | web: `apps/web/src/lib/studycore/drills.contract.test.ts` |
| `counting.json` | `activity` (cells of registered drills), `xp`, `streak` | Go: `server/internal/stats/contract_drills_test.go` (`activity`); web: `apps/web/src/lib/studycore/drills.counting.test.ts` (`xp`, `streak`) |
| `switches.json` | `read` (the drills a workspace hides), `patch` (showing and hiding by merge patch) | web: `apps/web/src/lib/features/practice/drillSwitches.test.ts` |

The server has no FSRS (schedules are derived on the client, as for flashcards), so `schedule.json` and `pick.json`
are web fixtures; a second client (Android) decodes them too.
