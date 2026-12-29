# Second teacher review: Chinese, Japanese, Korean content (2026-12-29)

You are a native-speaker language teacher reviewing study content in the qinqin language app (repo
`/home/user/qinqin`). Earlier rounds of AI "teacher" reviews already happened (see the pack's REVIEW.md if it has
one). This is a **fresh, independent second review**: do not trust earlier reviews, read every item yourself.

## What to check, item by item

- **Correctness of the target language**: grammar, word choice, measure words / counters / particles, register and
  politeness level, natural and idiomatic phrasing (would a native speaker say it?), punctuation, script (simplified
  vs traditional, kanji vs kana usage, Hangul spelling, spacing 띄어쓰기).
- **Readings**: pinyin (tones, tone sandhi rules as the pack writes them, 儿化, word separation), Japanese readings
  (furigana / kana, rendaku, pitch claims if any), Korean pronunciation in Hangul (표준 발음법: tensing, liaison,
  nasalisation, ㄴ-insertion, aspiration).
- **Explanations**: factually right, not misleading, right for the stated level, nothing important missing for a
  learner at that point. Claims like "always" / "never" that are false.
- **Translations** (English, and German or Croatian where present): faithful, natural, same register.
- **Exercises** (gaps, wrong answers / distractors, word-order items): the right answer is right; every wrong answer
  is genuinely wrong in that gap (not merely less usual); only one answer fits.
- **Level and order**: an item that is clearly at the wrong level, or uses something not yet taught, is a finding
  (report it; move things only if trivially safe).
- **Decks / word lists**: right meanings, right reading, right homograph, no duplicates, sensible for the set.

## What to do with findings

1. **Fix clear errors directly** in the files you were assigned, and only those files. A clear error is something a
   native teacher would mark wrong in red: a wrong reading, an ungrammatical or unnatural sentence, a wrong
   translation, a false explanation, a distractor that is actually correct, a wrong gloss.
2. **Do not rewrite for taste.** Good-enough wording stays. Do not restructure, reorder lessons/units, rename ids, add
   or remove lessons/units, or change the JSON schema.
3. **Keep the file format byte-for-byte except your change**: edit with exact string replacement (the Edit tool), not
   by re-serialising the JSON. Keep JSON valid. Keep ids and keys unchanged.
4. **Course texts**: courses check that a reading text uses only words taught so far (plus a few new ones). When you
   fix a text, prefer a fix that does not bring in new vocabulary; if a new word is unavoidable, say so in the log.
   Unit word lists (`words`) resolve against a dictionary; change a word there only if it is clearly wrong, and log it.
5. **Things that are debatable, big, or need the owner** (level moves, missing topics, a better example that is not an
   error): do NOT apply; list them under "Suggestions (not applied)".
6. When a fixed sentence also appears in a sibling file you were told about (e.g. the same Korean example in the
   English and German grammar packs), fix both if both are yours; otherwise log it under "Needs the same fix elsewhere".

## Checks you can run (read-only, safe to run while others work)

- Grammar packs: `cd /home/user/qinqin && node scripts/build-grammar-pack.mjs --pack <zh|ja|ko|ko-de> --check --complete`
  (validates gaps, wrong answers, lengths, readings punctuation; writes nothing). Run it after your edits and fix what
  it reports. Do NOT run it without `--check`, the coordinator rebuilds lessons.json at the end.
- Courses: `cd /home/user/qinqin/server && go test ./internal/courses -run 'TestBundled|TestSpecial' -count=1`.
- Starter sets: `cd /home/user/qinqin/server && go test ./internal/starter -run TestShippedSets -count=1`.
- Do not run git commands that change state (no commit, checkout, stash, reset). Do not run web builds.

## Your log

Write your log to the path you were given, Markdown, under these headings:

```
# <pack / file> second review
Reviewer: <your persona in one line>
Items read: <count of lessons / units / texts / words>
## Fixed (applied)
- <id or location>: <before> → <after>. <why, one line>
## Suggestions (not applied)
- ...
## Needs the same fix elsewhere
- ...
```

Be complete in "Fixed": every applied change is listed, so it can be re-applied if a generator is re-run. The log is on
a network mount: write it in one go at the end (or rewrite it whole), and keep scratch files in /tmp, not there.

Finish with a short reply: number of items read, number fixed, number of suggestions, and whether the check passed.
