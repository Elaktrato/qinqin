# Carry the corrected rules into one explanation language

qinqin has Spanish (es), European Portuguese (pt), French (fr) and Italian (it) grammar lessons. The English-explained packs were
corrected: statements that were wrong or too absolute ("always", "never", a missing common exception). The packs explained in your
language G were written from the same lessons and may repeat the slip. You carry the corrections over, as a teacher who
writes G natively and knows the four languages well.

Work from the repository root REPO; W is the work folder. Your worklist is `W/lists/G.md`, one entry per corrected English text:
`EN:` the English text as a word diff ([-removed-], {+added+}), `NOW:` the text in G today. Read all of it (in parts).

For each entry decide:
- `fix`: the G text makes the same wrong or too absolute statement (or lacks the exception, where the English now has it). Change only
  that statement, as small as it can be, in natural G in the style of the surrounding text (same form of address, terms and quotation
  marks). Do not translate the English literally; do not polish anything else. Skip nothing silently.
- `already`: the G text does not have the slip (it was worded differently, or adapted for speakers of G). Say why in a few words.
- `reject`: the correction does not make sense for speakers of G, or you are sure the corrected English is itself wrong. Say why precisely.

A comparison with English in the English text often is a comparison with G in the G text: judge the statement that is there.
MISALIGNED entries: the G pack has another number of paragraphs or lines; find the one that makes the statement and use its real index
in `key`, with `"for"` set to the key of the worklist entry. The same if the slip stands in another field of the same lesson, or if
one entry needs a second place changed (a second object with the same `for`).
When you are unsure of a fact, `docs/superpowers/reviews/2026-12-31-romance-grammar-source-fixes/checks/*.md` gives the reason and source for each
correction (search by lesson id).

Write `W/decisions/G.json`: a JSON list with one object per entry, in the worklist's order:
{"key": "es/sounds/sounds-vowels/body/2", "action": "fix", "edits": [{"find": "exact text in NOW, once", "replace": "..."}]}
{"key": "...", "action": "already", "why": "..."}
Limits after the change: title 120, summary 300, pattern line 120, body 2000 characters; none of < > [ ] * ` added.
Study-language words, examples, answers and readings are not yours to change. Do NOT edit any file under REPO, run no git command and
no build. Write the JSON with a script (python3 -I) in batches if you like; keep helper files in W/helper-G*.

Check with `python3 -I W/apply.py W G` from REPO (without --write) until it prints OK. Then reread every replacement in its
sentence once: grammar, agreement, and no contradiction with the summary, the pattern or a neighbouring paragraph.
Final report, at most 15 lines: counts of fix/already/reject, each reject with its reason, anything you doubt.
