# Review record: Lithuanian interface catalogue (lt)

## First catalogue (2026-12-23, v0.15, #206)

**Agent translation and agent reviews only; no person has reviewed these strings.** Lithuanian is a v0.15 study
language, and the owner asked for a Lithuanian interface with it; a native reader's pass is still wanted.

- **Glossary.** `GLOSSARY.md` beside this file: standard Lithuanian (bendrinė kalba) following the VLKK
  recommendations, the learner addressed as "jūs", buttons in the infinitive, instructions in the imperative, the four
  plural categories `one`, `few`, `many` and `other` in every plural, arguments placed where their case does not
  matter, Lithuanian quotes („…“). The sections at its end record the terms settled while drafting and reviewing.
- **Draft.** The 9,489 web strings were drafted in 18 chunks of about 528 keys by translator agents (subagents acting
  as Lithuanian localisers, no person), each with the English, the key notes and the glossary, and each checking
  placeholders, tags and plurals with a script.
- **Review round 1.** Eighteen reviewer agents (acting as Lithuanian localisers and teachers of Lithuanian) read one
  chunk each against the English and the whole draft catalogue, and changed 574 strings: wrong meanings, grammar
  (case after a number outside a plural, "nėra ko", genitive objects), glossary terms, labels of other screens named in
  a string (checked against that screen's own label), and calques. Their catalogue-wide findings (text length in
  simboliai, an exercise gap as "tuščia vieta", "dviejų veiksnių prisijungimas", "naudojant" instead of "su" for a
  means, `{language}` never after a case-bearing noun, the report tabs, the visual aids screen name) were then applied
  everywhere.
- **Code review rounds.** Five further agent reviews of the whole change read the mails, the Android widget strings
  and samples of the catalogue; their fixes: "unsuspend" is "grąžinti į kartojimą" (not "atnaujinti", which means
  update), `{site}` and `{language}` always follow a noun that carries the case ("serveryje {site}", "(kalba:
  {language})"), a signed-in session is "seansas", a browser tab "skirtukas", the app "programėlė"; a plural `one` branch always carries `#` (it also covers 21, 31 …); a means is "naudojant", never "su" or "per".
- **Known limits.** Some English strings name a screen by an older label ("Settings, Data packs"); the Lithuanian
  names the screen's current label. Product names (Anki, Android, qinqin) and the literal tag value "leech" stay as
  they are.
