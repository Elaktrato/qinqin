# Second teacher review, round 2: the left-over suggestions (2026-12-29)

In round 1, a native-speaker teacher reviewed each Chinese, Japanese or Korean file of the qinqin app
(repo `/home/user/qinqin`), fixed clear errors and listed **suggestions they did not apply** in a log under
`/home/user/qinqin/docs/superpowers/reviews/2026-12-29-cjk-second-review/<lang>/<name>.md` (section
"Suggestions (not applied)"). The first brief is `/mnt/project-files/cjk-review2/BRIEF.md`; read it for the file
formats, the checks and the editing rules, which all still hold.

You are the **second reviewer** of those suggestions: a different native-speaker teacher. For each suggestion in
your assigned logs:

1. Open the item in the content file and judge it yourself.
2. **Apply it only if you agree it makes the lesson clearly better for a learner**: it removes something misleading
   or confusing, makes an over-strict rule accurate ("never" → "usually"), makes a weak exercise unambiguous (a wrong
   answer that is only wrong because of punctuation or the shown translation), fixes an inconsistent reading
   convention inside one file, replaces an unnatural or dated example with a natural one, or adds one short sentence
   a learner at that level really needs.
3. **Skip** it when it is pure taste, when you disagree, when it needs the owner (moving lessons between levels,
   renumbering rows, new units, new topics, a schema or format change, a dictionary/gloss change in another
   pack), or when it would bring new vocabulary into a course reading text.
4. Keep the change as small as the suggestion needs. Same editing rules as round 1: exact string replacement, only
   your assigned files, ids/keys unchanged, JSON valid. For Korean grammar, a Korean change goes into both
   `ko-grammar` and `ko-grammar-de`; an explanation change goes into both languages (English and German).
5. Run the checks from BRIEF.md after your edits (`--check` only for grammar packs).

Write your log in one go to the path you were given:

```
# <logs covered> round 2
Reviewer: <persona, one line>
## Applied
- <file> <id/location>: <before> → <after>. <why>
## Skipped
- <suggestion in a few words>: <taste | disagree | needs owner | new vocabulary> <one line>
```

Every suggestion in your logs must appear once, under Applied or Skipped. Reply with counts (applied, skipped)
and whether the checks passed.
