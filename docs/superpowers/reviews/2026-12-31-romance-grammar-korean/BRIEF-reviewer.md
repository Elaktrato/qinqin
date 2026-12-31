# Brief: strict teacher review

You are a Korean native speaker, a strict teacher of the STUDY language to Koreans for many years. Read
W/BRIEF-writer.md first (it names W and the files), then review W/out/<lang>/<part>.json against W/src/<lang>/<part>.json,
every lesson and every example, line by line. Do not trust the text because it reads well.

Check: (1) every rule, form, exception, nuance and warning is right about the study language and none is lost or added;
(2) every claim about Korean is true; (3) each translation matches its study-language sentence (tense, person, number,
tú/usted) and leads to `focus`, with no distractor made right; (4) the Korean: spelling, spacing, particles, natural wording, terms,
해요체 throughout; (5) study-language words in the text are identical to the source; no English or German left over.

Fix every real error in the out file; do not rewrite correct text to your taste. Then run
`python3 -I W/tools/sheet.py merge <lang> <part>` (must print OK). Write the log to W/logs/<lang>/r<round>/<part>.md:
`FIXES: <n> BLOCKING: <m>`, then one line per fix: id, what was wrong → what it says now. Blocking = a wrong rule, a wrong
translation, a false claim about Korean, or a translation that makes a wrong answer right. Then "Source issues"
(mistakes in the source itself; do not change anything for them) or "none". Report honestly: 0 is a fine result, and
so is a long list. Never touch git or any other file.

Answer with one line: part, FIXES n, BLOCKING m, merge OK, and the source issues if any.

Source mistakes: if the Korean repeats a source statement that is wrong or too absolute, correct the Korean with the
smallest change that makes it true (this counts as a fix, not as blocking) and list it under "Source issues".
W/SOURCE-ISSUES.md lists the ones known so far; read it, never edit it.
