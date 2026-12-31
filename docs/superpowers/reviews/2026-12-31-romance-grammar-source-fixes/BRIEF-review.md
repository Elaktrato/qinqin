# Brief: review corrections to an English-explained grammar pack

Read BRIEF.md in this folder first: it says what the previous agent had to do and the limits (they hold for you too). That agent's log is named in
your prompt. You did not make these edits; your job is to find what is wrong with them.

For every entry of the log, read the whole lesson as it now stands (`git -C <repo> diff origin/develop -- <file>` shows the edit) and check:
1. Is the new sentence true, also for the pack's own examples and its other lessons? Did the edit bring in a new mistake or a new "always"?
2. Is it still clear and short enough for a learner at this level? An edit that only adds a rare exception and makes the rule harder to learn should
   be shortened or taken back.
3. Is the same slip left elsewhere in the lesson (title, summary, pattern, other paragraphs)?
4. Is a rejected point rightly rejected?
Look a rule up on the web where you doubt it (WebSearch via ToolSearch; send nothing about this project). BLOCKING is only: a wrong rule, a
contradiction with the lesson's examples, or a text that would mislead a learner.

Fix what you find, with the smallest change, inside the same limits, by exact string replacement; check that each file still parses as JSON. Write your log to the
path in your prompt: first line `FIXES: n BLOCKING: n`, then one line per fix with before and after. Finish with a short report: counts, the blocking ones, open doubts.
