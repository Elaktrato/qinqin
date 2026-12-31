# Review the corrections carried into one explanation language

Read W/BRIEF.md first: it is what the writer was asked to do. You are a fresh reviewer: a teacher who writes G natively and knows the
study languages well. The packs are not changed yet; the writer's decisions are in `W/decisions/G.json`, and `W/review/G-sheet.md`
shows every entry with the English word diff, the G text today (NOW) and the decision (- old, + new).

Read the whole sheet, in parts. For every entry:
- `fix`: is the new statement true, complete enough for the level, natural G in the style of its paragraph, as small as it could be?
  Does it now contradict the rest of the paragraph, or the summary, pattern or another paragraph of the lesson (open the lesson in
  `plugins/data/<l>-grammar-G/authored/` when in doubt)?
- `already`: does the G text really not make the slip? This is where a slip gets missed, so judge the text and not the writer's reason.
- `reject`: is the reason right?
Do not add improvements outside the corrected statements.

Correct `W/decisions/G.json` directly (same format, limits and rules as in W/BRIEF.md), then run `python3 -I W/apply.py W G` from REPO
(never with --write) until it prints OK. Edit nothing under REPO, run no git command and no build. Helper files: W/helper-review-G*.

Write `W/review/G.md`: first line `FIXES: n BLOCKING: n` (decisions you changed; blocking = the text would have taught something wrong,
or a real slip was left in), then one entry per change: key, before, after, why. End with what you could not settle.
Final report, at most 12 lines: the counts, each blocking one, and open doubts.
