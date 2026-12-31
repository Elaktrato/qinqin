# Brief: check and correct listed slips in an English-explained grammar pack

Repo R = REPO. The packs `R/plugins/data/<lang>-grammar/authored/*.json`
teach Spanish (Spain), European Portuguese, French (France) and Italian to readers of English. Earlier reviewers listed mistakes and
too sweeping statements, from memory. Your list may be wrong in places. For each point on your list:

1. Read the lesson (find it by id in the authored files). Body paragraphs are counted from 1, but some reviewers counted from 0:
   go by the quoted words.
2. Look the rule up on the web in a good reference (es: RAE / Fundéu; pt: Ciberdúvidas, Infopédia, Portal da Língua; fr: Académie française,
   BDL (OQLF), Larousse, TLFi; it: Treccani, Accademia della Crusca, DOP / Zingarelli) unless it is plain arithmetic or a contradiction inside the lesson
   itself. Load WebSearch with ToolSearch if you need it; one search can settle several points. Never copy sentences from a reference, and
   send nothing about this project to outside services.
3. Decide: **fix** (confirmed, and a learner could be misled), **reject** (the source is right, or the objection is true but would only burden a
   learner at this level: say which). When references disagree, choose the wording that is true under both.
4. For a fix, make the smallest change that makes the text true: usually one word ("usually", "in statements") or one short clause. Plain
   English, the lesson's own tone. No new topics. If the same wrong statement stands in the summary, pattern or another paragraph of that lesson,
   or in another lesson of the pack, correct it there too.

Limits: change only explanation text (title, summary, pattern, body) in the authored files. Never change ids, examples, the study-language text, gaps,
wrong answers, translations or readings: the translated packs share them. If a point needs such a change, do not make it; report it.
Text may not contain < > [ ] * or backticks. Title at most 120 characters, summary 300, pattern line 120, body paragraph 2000.
Edit with exact string replacement so that nothing else in the file moves; other agents edit other files of the repo at the same time, so touch only
the lessons on your list (and same-pack repeats). Run no git command that changes anything, and do not build the pack. After editing, check that each file
parses as JSON.

Write a log to the path in your prompt, one entry per point, in the list's order:
`- <lesson id>, <place>: FIX | REJECT. <reason in one sentence>. Source: <name and URL, or "inside the lesson">.` and for a fix `Before: ...` / `After: ...`
(only the changed words). First line of the log: `FIX: n REJECT: n`.
Finish with a short report: the counts, the rejected points with reasons, anything you could not check, anything that needs a change outside your limits.
