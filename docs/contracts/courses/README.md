# Courses: the pack, the fill rule, progress, tests, counting and Home (#221, #224, #225)

A course (design: `docs/superpowers/specs/2026-11-24-courses-design.md`; plan and rulings:
`docs/superpowers/plans/2026-11-28-221-course-pack.md`) is a hand-written **skeleton** (sections, units, grammar,
hanzi or kanji, reading texts, checkpoint rules) that the server **fills** with words from its installed level packs,
and a learner's **progress** is `course` events in the event log, from which every client **derives** the same path
state. The pack never holds level-list words (the HSK list has no reuse licence), so the filled course exists only on
a server, which serves it.

Owner code: `server/internal/courses` (`course.go` the format, `fill.go` the rule, `gather.go` the inputs and the
cache, `progress.go` the events and the derivation, `store.go` the pack type), `server/internal/api/handlers_courses.go`.
Web: `apps/web/src/lib/api/courses.ts` (the routes and a strict decoder), `apps/web/src/lib/studycore/courseProgress.ts`
(parse and derive), `apps/web/src/lib/events/eventPayloads.ts` (`coursePayload`).

| Fixture | Rule | Decoded by |
| --- | --- | --- |
| `pack.json` | `courses/pack`: which `course.json` files a server accepts | Go: `courses/pack_contract_test.go` |
| `fill.json` | `courses/fill`: course + level pack + frequency + labels + grammar → the filled course | Go: `courses/fill_contract_test.go` (`Fill`); web: `lib/api/courses.test.ts` (every `expect` through `decodeCourse`) |
| `derive.json` | `courses/derive`: the payload builder (`build`), and events → path state | Go: `courses/derive_contract_test.go` (`Derive`, `ParseProgress`); web: `lib/studycore/courseProgress.test.ts` (`coursePayload`, `deriveCourseState`) |
| `changes.json` | `courses/changes`: events recorded against an earlier course, replayed over the course as it is now | as `derive.json` |
| `tests.json` | `courses/tests`: how a unit test or section exam is assembled, scored and judged, a placement exam's early stop, the placement chain (#224) | web: `lib/features/courses/tests.test.ts` (a client rule: the server only stores the events) |
| `home.json` | `courses/home`: the model of Home's "Continue course" widget over a filled course and its state (#225) | web: `lib/features/courses/home.test.ts` |
| `start.json` | `courses/start`: where a learner who already knows words from their cards could start (placement from card history) | web: `lib/features/courses/startFromCards.test.ts` (a client rule) |
| `counting.json` | `courses/counting`: which events are course steps, their activity cells, EXP and the streak (#225) | Go: `stats/contract_courses_test.go` (`activity`); web: `lib/studycore/courseCounting.test.ts` (`steps`, `xp`, `streak`) |

## The pack

Pack type `course`, format `course-json`, one language (`language`), one data file `course.json` (at most 2 MiB),
licence CC BY-SA 4.0 for the project's courses. The server stores the file as imported (`course_packs.course_json`).
Unknown members are refused, and so are `words` in a unit of a levelled section: the pack never lists level-list words.

```
{ "version": 1, "language": "zh", "title": {"en": "…"},
  "levels": {"scheme": "<levels pack id>", "estimate": [<max rank of level 1>, <of level 2>, …]},
  "checkpoints": {"lesson": {"questions": n}, "unit": {"questions": n, "passPercent": 80},
                  "section": {"questions": n, "passPercent": 75}},
  "sections": [ {"id": "…", "level": 1 | null, "title": {"en": "…"}, "units": [
    {"id": "…", "title": {"en": "…"}, "topics": ["food"], "grammar": ["<packId>:<lessonId>"],
     "characters": ["你"], "scripts": ["hiragana"],
     "text": {"title": "…", "titleReading": "…", "body": "…", "reading": "…", "translation": {"en": "…"}},
     "focus": "listening" | "speaking", "test": true, "for": "pinyin" | "bopomofo",
     "notes": [{"id": "…", "title": {"en": "…"}, "after": "script", "choice": "script" | "reading",
                "pages": [{"body": {"en": "…"}, "examples": [{"text": "…", "reading": "…", "taiwan": "…", "translation": {"en": "…"}}],
                           "asWritten": true}],
                "checks": [{"prompt": {"en": "…"}, "say": "…", "answer": {"en": "…"}, "wrong": [{"en": "…"}]}]}],
     "build": [{"tiles": ["今天", "星期一"], "reading": "…", "taiwan": "…", "translation": {"en": "…"}}],
     "words": ["伺う", "方|かた"] } ] } ],
  "taiwan": {"星期": "xīng qí"},
  "skip": ["война"], "grammarLanguages": {"ru-grammar": {"de": "ru-grammar-de"}},
  "kind": "base" | "special", "about": {"en": "…"}, "mark": "敬語" }
```

- **Ids** (sections and units): `^[a-z0-9]+(-[a-z0-9]+)*$`, at most 64 bytes, unique across the course's sections
  and units, **never reused**: progress is kept by unit id. A unit renamed is a new unit.
- **Titles**: `{language code: text}`, `en` required, at most 200 bytes each.
- **`level`**: the 1-based position of a level in the scheme's level order (HSK 1 is 1; ≈ N5 is 1); `null` for a
  start section, which gets no level words (only the words its units list). Levels rise strictly from section to section.
- **`levels.scheme`** names the levels pack the words come from; **`estimate`** the rank cut-offs of the frequency
  fallback (rising). Both optional.
- **`topics`**: ids of `topics/topics.json`, at most 8. **`grammar`**: at most 6 grammar points (`grammar/README.md`),
  not checked against the installed packs (a missing one is `available: false`). **`characters`**: single Han
  characters, each in at most one unit of the course, at most 60. **`scripts`**: writing-system ids of the scripts
  trainer (`hiragana` …), at most 6.
- **`text`**: the unit's reading text in the course's language (body at most 8000 bytes), with optional translations
  (`{language code: text}`, `en` required except in an English course, below, each at most 8000 bytes like the body).
  Words of the text the learner has not reached show a reading and a gloss (plan §4, #224); the client works that out
  from the dictionary and the state's `met` and `known`. A course word of several words (a set phrase: Portuguese *bom
  dia*) that the learner has reached counts as reached where it stands whole in the text (whole words, case aside),
  every word the segmenter finds in it: the segmenter reads such a text a word at a time. In a language that writes its stress in the word (the
  language profile's `stress` reading: Russian, #725), `titleReading` and `reading` are the title and the body with
  stress marks (U+0301 after the stressed vowel), each optional; stripping the marks gives the title and the body back
  exactly. A client draws the marks over the text (`StressedText`); a reading written in the word is never ruby. In
  any other language they are refused.
- **An English course** (`language` `en`, contract 322): its text's, examples' and sentences' translations are into
  other languages only: no `en` (nor `en-…`), at least one other language (an English line needs no English
  translation). A client shows the translation in the interface language, else none (an English interface, or one the
  course is not translated into, sees the English alone); a sentence to build, which needs a prompt, then shows its
  first translation.
- **`test`** (default true): a unit test closes the unit. A start unit may have none.
- **`for`**: `pinyin` or `bopomofo`: the unit is for learners who see that reading notation (a client leaves it out of
  the course it shows while the learner's romanisation setting hides it; `settings/romanisation.json`). Absent: every
  learner.
- **`notes`** (at most 8): explanation lessons. A note has an id (unique in the unit, at most 59 bytes: its lesson is `note-<id>`, and a lesson id is at most 64), a title, 1–8 **pages** and up
  to 8 **checks**. A page's `body` is text in the interface languages (`en` required, each at most 8000 bytes;
  paragraphs split by a blank line) with up to 8 **examples** in the course's language (`text` and `reading` at most
  400 bytes each, a `translation` like a title); `asWritten` keeps its Chinese as written (a page that compares the
  scripts) rather than shown in the learner's script. A check has a `prompt`, an optional `say` (a text the voice
  says, at most 400 bytes; without a voice the check is left out), an `answer` and 1–3 `wrong` answers (titles; none
  equal to the answer or to each other in English). **`choice`** ends the note with a set-up choice: `script` (simplified or traditional, the
  workspace setting `script`) or `reading` (pinyin, bopomofo or both, the workspace's romanisation switches; in a
  Japanese course romaji shown or kana only, the `romaji` switch). `for` and `script` are for a Chinese course only,
  and a choice for a Chinese or Japanese course. **`after:
  "script"`** places the note right after the script lesson. In a Chinese course every example's and every sentence's
  reading is pinyin that converts to bopomofo.
- **Taiwan readings** (a Chinese course only): an example or a sentence to build may carry `taiwan`, its Taiwan reading
  where it differs from `reading` (星期 is xīngqī on the mainland, xīngqí in Taiwan): pinyin that converts, at most 400
  bytes, never without a `reading` nor equal to it. The course's **`taiwan`** (at most 2000) maps a dictionary key
  (no spaces, at most 64 bytes) to its Taiwan reading where the dictionary does not give it (pinyin that converts,
  spelled like the dictionary's readings, one syllable group per space: `"xīng qí"`). A client shows the Taiwan
  reading's pinyin to a learner who reads traditional characters, and the bopomofo is always worked out from it.
- **Stress** (#725): in a language that writes its stress in the word, an example's `reading` (and a sentence to
  build's, against its tiles joined by spaces) is its text with stress marks: stripping them gives the text back
  exactly. A client draws them over the text and shows no reading line.
- **`skip`** (at most 2000): written forms (as a level list names them, no stress marks, at most 64 bytes each, each
  once) of level-list words the fill leaves out (a level that is a frequency band, such as ≈ B1 of `ru-levels`). The
  pack still holds no unit words; it only names the words it does not teach.
- **`grammarLanguages`** (at most 16 packs, 16 languages each): per grammar pack the units' points name, the pack of
  the same lessons explained in another language (`{"ru-grammar": {"de": "ru-grammar-de"}}`).
- **`build`** (at most 12): sentences to build, each 2–12 `tiles` in the right order, an optional `reading` and a
  `translation`.
- **`kind`** (#specialised courses): `base` (the default) is the language's course along its levels; `special` is a
  **specialised course** for one scenario or use (keigo and business Japanese) beside it: it has no `levels` and no
  levelled section, so no section exam and no placement. A client opens every unit of a specialised course (its fill's `source` is `listed`; each
  as the derivation opens a unit before the learner's position: its first unfinished lesson next), so a learner goes
  straight to the unit they need; the derivation itself is the same for both kinds. **`about`**: one line on what the course is for, a title (its
  card shows it). **`mark`**: a short word in the course's language (at most 24 bytes) the course's card shows while it
  has no picture.
- **`words`** (a unit of a section without a level, at most 40): words the course chose itself, in teaching order, each
  a written form or `form|reading` (`方|かた`), at most 100 bytes, each spelling once in the course. The server finds
  each in its dictionary (the best entry with the form and the reading, as a level list's word). A word may instead
  be an object `{"word", "key", "meaning"}` (at least one of `key` and `meaning`, no other member): **`key`** (at
  most 200 bytes) is the dictionary entry key that picks the entry among several with the spelling (Korean 약:
  `krdict:72379` medicine, not anger; Portuguese quarto: `quarto|noun`); the word with that key is taken when it has
  the form (as written or as a reading) and, for a `form|reading` word, that reading; else the spelling resolves as
  without a key (a key from another dictionary's numbering, a deleted entry). **`meaning`** (a title: `en` and other explanation languages) is the meaning a lesson
  shows for the word in place of the entry's first sense (Portuguese talão: receipt, not heel); the filled unit word
  carries it as `meaning`, absent when the course names none. A lesson shows it in the interface language, else
  in English (a course's meaning wins over a dictionary gloss in the interface language: it is there because the
  entry's first sense is not the one the unit means).
  A `form|reading` word's reading is served as the unit word's **`pin`** (contract 297), absent otherwise: the card
  the course adds for the word is pinned to it (only that reading's meanings; for a German noun that article line's
  article and plural, `Gehalt|das Gehalt, die Gehälter`), and a lesson glosses it with that reading's first meaning.
  A German article line also names the entry's one article line with the same plural, as dictionaries differ in the
  genders they list (`das/der Gehalt, die Gehälter`).
- **`checkpoints`**: questions 0–200; `passPercent` 50–100, default 80 (unit) and 75 (section); a lesson check has
  no pass mark.

## The fill rule

`Fill(course, input)` is pure and deterministic. The input (`fill.json` `input`):

- `levels`: the course's level pack, if installed: its levels in order, each with its listed words (derived characters
  left out), each word `{key, form, reading, taiwan, entryId}` — `key` the dictionary entry key (zh: the simplified
  form; ja `j:<ent_seq>`), the word's id in events; `taiwan` (optional, default `""`) the Taiwan reading the dictionary
  gives for the word's pinyin (CC-CEDICT "Taiwan pr. [le4 se4]" on a line of that reading, tone-marked like the
  readings; empty when it gives none or the same).
- `frequency`: the first live frequency pack of the language (priority order): `{pack, rows: [{key, form, reading,
  taiwan, entryId, rank}]}` — the level words' ranks, or, without a level pack, the pack's top words (`taiwan` as a
  level word's).
- `labels`: topic labels by key; a word's topics are every row of its key, the word row first, then the senses
  (`topics.File.TopicsForKey`).
- `grammar`: the installed grammar points.
- `listed`: the course's `words` resolved by the dictionary, by the spelling the course lists, each `{key, form,
  reading, taiwan, entryId}` (`form` as the course writes it when the entry has that form); a spelling missing here is
  in no dictionary of the server.

**Source.** A specialised course: `listed`. With the level pack: `levels`. Without it, with a frequency pack and an `estimate`: `frequency` (a row's
level is the first `i` with `rank <= estimate[i]`; beyond the last, out of scope; a key's best row counts). Else
`none`, and only listed words fill units.

**Candidates.** A section's candidates are the words of its level (out-of-scope levels are not reported), first
occurrence of a key only, never a word whose `form` the course's `skip` names (it is not unplaced and not counted), in **teaching order**: frequency rank (lower first; no rank after every ranked word), then
the source's order, then the key.

**Listed words.** A unit of a section without a level gets the words it lists, in its order: a spelling in no
dictionary is **unplaced** (`{key: "", form, reading, level: 0, reason: "not-in-dictionary"}`, after the level words'
unplaced); a word whose entry an earlier listed word took is taught once, where it comes first; a listed word is no
candidate of any level, and neither `skip` nor characters first holds it back. Its rank and topics are a level word's. `counts.candidates` counts every listed spelling.

**Characters first.** A word may go only to units at or after the last unit that introduces one of its Han
characters (characters no unit introduces do not constrain). A word whose character comes in a later section is
**unplaced** (`reason: "character-later"`).

**Placement.** The placeable words are spread over the section's units by quota (`floor(N/k)`, the first `N mod k`
units one more). Pass 1, in teaching order: a word goes, for its first topic that some allowed unit with room has, to
that topic's allowed unit with the fewest words (ties: the earlier). Pass 2, in teaching order: every word left goes to
the earliest allowed unit with room; if none has room, to the allowed unit with the fewest words (ties: the earlier).
A unit's words are in teaching order. `counts.byTopic` counts pass-1 placements.

**Lessons.** In path order: the notes without `after`, in the unit's order (`note-<id>`: `{title, choice, pages:
[{body, examples: [{text, reading, taiwan, bopomofo, translation}], asWritten}], checks}`, `choice` null when none;
`taiwan` the example's Taiwan reading, `""` when it has none; `bopomofo` is the Taiwan reading, or else the reading,
in bopomofo for a Chinese course, one space between syllables, a neutral-tone syllable with ˙ before it, punctuation
and hyphens dropped, else `""`), `script` (if the unit has characters or scripts: `{characters, scripts}`), the notes with `after: "script"`, the word
lessons `words-1` … (`ceil(n/7)` lessons, sizes differing by at most one, the larger first: 5–7 words from 10 words
on, one lesson of 1–7, two of 4–5 for 8 or 9), each grammar lesson `grammar-<lessonId>` (`{point, available}`, and `in` when `grammarLanguages` names the point's
pack: `{language: {point, available}}`, the same lesson id in that language's pack and whether it is installed; a
client shows the one of its interface language when it is installed, else the point as named; and `explained`, the
language the named lesson is explained in, when the named lesson is installed and its pack is not explained in English, so a client
does not take the named lesson for the English one: de-course names de-grammar-hr, `explained: "hr"`) after
word lesson `ceil(j·W/G)` (`j` its 1-based place, `W` word lessons, `G` grammar lessons; right after the script when
the unit has no words), `build` (if the unit has sentences to build: `{items: [{tiles, reading, taiwan,
bopomofo, translation}]}`, the readings as an example's), `practice` (if the unit has words), `listening`/`speaking` (its focus, if the unit has words),
`reading` (if it has a text). A lesson's JSON carries `id`, `kind` and its kind's members only. A client skips a lesson
kind it does not know. A filled unit carries `for` (its reading notation, or null) after `test`.

**Words.** A unit's word is `{key, form, reading, taiwan, entryId, bopomofo, rank, topics}`. `taiwan` is the course's
`taiwan` reading of the key when the course names one, else the input's; `""` when it equals `reading` and in a course
of another language. `bopomofo` is `taiwan`, or else `reading`, in bopomofo as an example's (`""` outside Chinese or
when the reading does not convert).

**Nothing to practise is not served (#488).** A unit with no lesson and no test (a start unit with only a focus, a unit
whose level has no words) is left out of the filled course, and a section left with no unit with it. A unit with a test
stays (its test is what it has). On the device, a listening lesson needs a voice: a client with no voice for the
language (no device voice, the AI voice off or offline) leaves the listening lessons out of the course it shows and
derives the path from (a unit without a test is then done without them) and says once, on the course page, that
listening lessons appear with a voice.

## Routes

- `GET /api/courses[?language=<code>]` → `200 {"courses": [{id, name, version, language, license, attribution,
  notice, title, kind, about, mark}]}`, by pack id; `kind` `base` or `special`, `about` `{}` and `mark` `""` when
  the course has none. A client shows a kind it does not know as a specialised course.
- `GET /api/courses/{id}` → `200` the filled course: `{id, name, version, license, attribution, notice, fill,
  language, title, source, checkpoints, sections, unplaced, counts}` (`fill.json` `expect` plus the pack's credits
  and `fill`); `ETag: "<fill>"`, `Cache-Control: private, no-cache`; a matching `If-None-Match` → `304`. Unknown or
  uninstalled course → `404 not_found`.
- Both: a signed-in user (`401 unauthorized` otherwise), no personal access token, not cached by the service worker.
  The answer holds no user data: every user of a server gets the same bytes.
- The server fills on first use and keeps the answer in memory while its inputs hold (the course, the scheme's
  version, the frequency pack's content, the installed grammar packs, the lexicon). `fill` changes exactly when the
  answer does. Unplaced words are logged once per fill.

## Progress events

Type `course`, written by the client through the outbox like `grammar` (`events/README.md`); the server stores them
as any event. Member order is part of the shape (`coursePayload`, `derive.json` `build`):

| `kind` | Members after `kind, course` |
| --- | --- |
| `lesson-started` | `unit, lesson` |
| `lesson-finished` | `unit, lesson, score, total, words` (the keys of the words the lesson taught, at most 50) |
| `unit-test` | `unit, score, total, passed, early` (`early`: taken before the unit's lessons were done) |
| `section-exam` | `section, score, total, passed` |
| `placement` | `section` (the learner starts there) |

`passed` is the result as judged when the test was taken (against the pack's pass mark then), so a later change of
the mark rewrites no history.

**Parsing.** An event is a course event when its type is `course`, its `ts` is RFC 3339 with a zone, its payload an
object whose `kind` is one of the five, `course` a pack id, `unit`, `lesson` and `section` ids, `score` and `total`
whole numbers with `0 <= score <= total <= 1000`, `passed`/`early` booleans and `words` an array of non-empty strings
of at most 128 bytes, as the kind needs. Other members are ignored. Anything else counts nowhere.

## Derivation

`Derive(course, courseId, events, known)` replays one workspace's course events of `courseId` in `(instant of ts, id)`
order. `known` is the words the learner has marked known.

- A finished lesson marks `(unit, lesson)` finished and its words **met** (any unit, even one the course no longer
  has). A started lesson marks it started.
- A passed **unit test** of unit U: not early → U is passed, *studied*; early → U and every not-yet-passed unit before
  it in the course are passed, *skipped*. A passed **section exam** skips every not-yet-passed unit of its section and
  before it. A **placement** into section S skips every not-yet-passed unit of the sections before S. A passed unit
  stays passed (studied stays studied). Failed tests and exams, and events naming unknown units or sections, change
  nothing.
- A unit is **done** when passed, or, for a unit without a test, when every lesson of it is finished.
- **Known:** the words of skipped units neither met nor in `known`, in course order: the client marks them known
  (they are not made cards).
- **Catch-up:** for a done, studied unit, its words neither met nor known become lessons `catch-up-1` … (`kind:
  words`, sized as word lessons). Finishing one makes its words met.
- **Position and status:** the learner's position is the last done unit in course order. The **current** unit is the
  first not-done unit after it (the first unit when none is done). Not-done units before the position are
  **unlocked**; units after the current one **locked**. `current` is `{section, unit, next}`, null when no unit is left
  after the position.
- **Inside an open unit** (current or unlocked): the position is the last finished lesson; the first unfinished lesson
  after it is **next**; unfinished lessons before it are **unlocked**; later ones **locked**. With no unfinished lesson
  after it, the unit's `next` is `test`, or, for a unit without a test, its first unfinished lesson. `started` is set
  on a started, unfinished lesson that is not locked. A done unit's lessons are all done; a locked unit's lessons are
  done when finished, else locked.
- **Sections:** done when every unit is; else current when it holds the current unit; else unlocked when it holds an
  unlocked unit; else locked. `examPassed` when its exam was passed.

The state's JSON (`derive.json` `expect`): `{current, sections: [{id, status, examPassed, units: [{id, status,
skipped, testPassed, next, lessons: [{id, status, started}], catchUp: [{id, kind, words}]}]}], met, known}` — the same
bytes from Go and the web.

## Content changes (`changes.json`)

A course pack changes with a new release (#223 writes the skeletons; level packs and labels change too). The rules
above already make progress survive it:

- **Unit ids are stable**; a removed unit's events are ignored, but its words stay met.
- **Lesson ids are derived within a unit** (`words-2` is "the second word lesson"); a lesson's words can change, which
  is why a finished lesson records its words.
- **Words added to a finished unit** become its catch-up lessons; the unit stays done. A word moved to another unit
  stays met.
- **A unit added before the learner's position** is unlocked, not current; **a lesson inserted before the learner's
  position in a unit** is unlocked.
- A word added to a *skipped* unit is output as known.

## Tests and exams (#224, `tests.json`)

A **unit test** closes a unit (`test: true`), a **section exam** a section (`exam`); both can be taken early to skip
ahead, and **placement** chains the section exams. Plan and rulings:
`docs/superpowers/plans/2026-11-28-224-course-tests.md`. Web: `apps/web/src/lib/features/courses/tests.ts`.

- **Questions.** `checkpoints.unit.questions` (`section.questions`) questions: **word** questions (meaning, form, how
  it is read, which word was heard), **grammar** questions (the unit's or section's installed grammar lessons' own
  fill-the-gap exercises, one per point in turn) and **text** questions (a gap in a sentence of a unit's reading text).
  The order is a seeded shuffle with no two questions in a row on the same word where that can be avoided.
- **Budget** (`budget`): grammar gets `min(G, ceil(Q/5))` and the text `min(T, ceil(Q/5))` of `Q`; the words the rest,
  at most two questions per word; what the words cannot use goes to grammar, then text, up to what they have. A test
  can be shorter than `Q`; one with nothing to ask is passed with 0 of 0.
- **The word sample** (`sample`) is the level check's planner (#82, `lib/placement/levelCheck.ts` `planCheck`): one
  stratum per word lesson of the unit (a unit test) or per unit of the section (an exam), an even share each (a small
  stratum gives all it has), seeded with the placement test's generator. Words the shared known predicate
  (`frequency/known.json`) calls known are left out while others remain; known ones fill only what is left. Every
  sampled word is asked once before any word is asked twice. Word question types rotate meaning → form → reading →
  listen, skipping a type that does not apply (listening needs a device voice; reading needs a reading the learner's
  romanisation setting shows, `settings/` `romanisation`).
- **Reading questions** (`tones`): Chinese asks the pinyin among variants with one syllable's tone changed (tones 1–4);
  Japanese asks the kana reading of a word written with kanji among other course words' readings; others none.
- **Text questions** (`sentences`, `gap`): sentences end after `。！？!?` or a line break; a sentence gives one gap, for
  the first unit word (teaching order) that occurs in it literally (`cards/` cloze `blankSpans` without segmenter
  matches), when at least two letters stay outside the gap and three wrong choices exist among the unit's, then the
  section's, then the course's word forms (none that occurs in the sentence). Each word at most once.
- **Judging** (`judge`): score = right first answers; `passed = total = 0 or score · 100 ≥ passPercent · total`, against
  the pack's mark when taken. Recorded as `unit-test {unit, score, total, passed, early}` (`early`: some lesson of the
  unit was not done) or `section-exam {section, score, total, passed}`. A failed test changes nothing (the
  derivation) and can be taken again.
- **Placement** (`decide`, `placement`): starts at the first section with an exam. A placement exam stops as soon as
  its result cannot change (the pass mark reached, or out of reach) and records the questions asked as `total`. Each is
  a `section-exam`; after a pass the learner takes the next section's exam or starts in the next section (`placement`
  of it); a fail records `placement` of the failed section, or of the course's first section when the first exam
  failed (nothing skipped). Passing the last exam ends it. A client offers placement while no unit of a section with
  an exam is done and nothing was skipped.

## Counting (#225, `counting.json`)

Course work counts like grammar lesson runs (#277) and drill answers (`drills/`). Plan and rulings:
`docs/superpowers/plans/2026-11-28-225-course-home.md`. Web: `apps/web/src/lib/studycore/courseCounting.ts`.

- **A step** is a readable course event (Parsing above) that is a `lesson-finished` whose `lesson` does not start
  with `grammar-`, a `unit-test` (passed or not) or a `section-exam` (passed or not, placement exams too). A course
  grammar lesson records a `grammar` run (`grammar/`), which counts on its own; a `lesson-started` and a `placement`
  are no step. Its identity (`steps`): `["lesson", course, unit, lesson]`, `["unit-test", course, unit]`,
  `["section-exam", course, section]`.
- **Activity** (`activity`; `events/activity.json` rule `course`, feature `courses`, `item: "course"`): one point per
  distinct step per learner day and workspace; `raw` the same number, so a daily goal `activity:course` counts steps
  ("course lessons") and the weekly summary shows them as an activity row. The server reads the members by JSON type
  only (text `course`, `unit`, `lesson`, `section`), not the full parse.
- **EXP** (`xp`): `stepXp` 20 per step, whatever its score; no daily bonus (it stays a review bonus).
- **Streak** (`streak`) and the milestones' `streak` and `days-active` families: a learner day with a step counts like a
  day with a review; vacation days are neutral.

## Home: "Continue course" (#225, `home.json`)

The widget `course-continue` (first in Home's default layout, `settings/` `home-layout`) shows the workspace's course
(as the roadmap picks it). Its model over the filled course and the derived state:

- `status`: `start` while no lesson is finished and no unit is done; `continue` while there is a next step; `done` when
  no unit and no catch-up lesson is left.
- `section`, `unit`, `next`: the state's `current` (`next` the lesson id, `test` for the unit test, with the player's
  link); with every unit done, the first catch-up lesson in course order; null when done.
- `units`: done of all; `words`: the state's `met` of all the course's words (the roadmap's "words met").
- A client shows nothing for a workspace whose language has no course.

**Start from cards** (`start.json`): before a levelled course is started (`status` `start`, a section with an exam),
a learner who already studies with cards is offered a later start. The suggestion is the first section with words of
which the learner knows less than 80% (`share`), once at least one section with words before it is known that well;
with every section known that well, the last section with words; none when the first section with words is below
it. A word is known by the shared predicate (`frequency/known.json`: a known mark, or a vocab card at
`KNOWN_THRESHOLD`). The widget names the known words of the sections before (`known` of `total`) and offers "Start at
{section}", which records a `placement` of that section (it skips every section before it, "Derivation"), beside
starting at the beginning.

