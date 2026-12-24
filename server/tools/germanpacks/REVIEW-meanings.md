# Which meaning comes first (english-first.tsv, croatian-fixes.tsv)

The first meaning of a word is what a flashcard and the lookup popup show. Wiktionary lists meanings in its own order,
and for some common German words a form, a rare or a technical meaning comes first. In English: Messer "measurer"
before "knife", weiß "first-person singular present of wissen" before "white", Uhr "o'clock" before "clock". In
Croatian: Fuß "noga" with no stopalo, Glas "staklo" with no čaša, and a few glosses in Serbian or ekavian spelling
(uvek, ko, bioskop) or with Cyrillic letters that look Latin.

**Method (2026-12-24).** The words of `de-levels` placed at A1, A2 or B1 were listed with their meanings in the packs'
order (from the build of `german-packs` run 51566921743):

- English (`enwiktionary-de-en`): the 1,819 words with more than one meaning, in 8 batches.
- Croatian (`dewiktionary-hr` lines, then `de-hr-ai` lines, as the app shows them): the 1,434 words with more than one
  meaning in 6 batches, and the 1,553 words with only one in 4 batches.

An agent acting as a teacher of German to English-speaking (or Croatian-speaking, a native speaker of standard
Croatian) adult beginners reviewed each batch, conservatively: a narrower but correct first meaning stays, a synonym
is never added just because it is preferred. Then an adjudicator agent per language checked every proposal against
the listed meanings: English 123 proposals, 118 accepted, 5 rejected; Croatian 261 proposals, 240 accepted, 19
changed (Kino: the whole line written so that it does not become "kino; kino"; Tor: kapija kept after vrata), 2
rejected. Not reviewed by a person yet.

**What a line can do.**

- `english-first.tsv` (word, the first meaning's text, the reason) only moves an existing English meaning to the front.
  The build fails when a listed word or meaning is gone, so a new extract shows what to review again.
- `croatian-fixes.tsv` (pack, word, action, line, text, article line, reason):
  - `first` moves an existing line to the front (Tasche: torba).
  - `add` puts a new first line, for the everyday meaning that Wiktionary's translations miss (Fuß: stopalo, Glas:
    čaša). Its article line is the word's first one, or the one the line names (Band: `die Band, die Bands` for the
    music group, Schild: `das Schild, die Schilder` for the sign). The plural's own line then names it too (Füße: "–
    stopalo").
  - `replace` writes standard Croatian for a misspelt, non-standard or Cyrillic-lettered gloss (Junge: dječak, immer:
    uvijek), in a whole line or in every line that has the gloss.

  The build applies them in that order (replace, then first, then add) and names the lines that match nothing in its
  report (after a new extract): review those.

**Rejected** (the first meaning is a correct everyday one): English Pass, Praxis, abschließen, Mist (manure is the
literal meaning; the colloquial exclamation must not lead), senden; Croatian Kopie (preslik is standard), Strecke.

**Limits.** A word whose everyday meaning neither Wiktionary nor the AI pack lists in any line can only be fixed by an
`add` line. The `de-hr-ai` lines come after all `dewiktionary-hr` lines in the app, so a word with both has its first
meaning fixed in `dewiktionary-hr` (with an `add` line where needed). B2 words were not reviewed. Inputs, the briefs
and the answers are in the project's working files, `german-first/`.
