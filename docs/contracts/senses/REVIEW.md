# Review record: rude and slang meanings (#789)

**Agent reviews only; no person has reviewed this rule.** `humanReviewed` stays false wherever packs record it.

## The review (2026-12-21)

The rule as first built (German labels read, slang in place, search ranking rude meanings last) was read by two
native Russian teacher agents (A1–B2, English and German speakers), two native European Portuguese teacher agents
(Portugal), two native German lexicographer agents (the German labels) and an adjudicator (`claude -p --effort high`,
no tools), with the owner's decisions of 2026-12-21 as fixed.

**Applied (the adjudicator's "now"):**
- **Qualified and negated labels** (P1): "sometimes", "often", "can", "originally", "formerly"… before a vulgar or
  derogatory label in its item make it none; "not", "non", "nicht", "kein" make any label none; a slur stays one
  ("sometimes a slur"). "usually", "now", "mildly" are no qualifiers. CC-CEDICT's "(sometimes derog.)" moves into
  place (前台).
- **Diminutive "pejorative"** (P2): a derogatory label beside "diminutive"/"augmentative" (or a gloss that starts
  "diminutive of …") is a form, not an insult (домишко, городишко, livreco); a vulgar or slur label still counts.
- **A slur mark** (P3), the strongest: "… slur", ethnophaulism, homophobic, racist, diskriminierend, rassistisch.
  Chip "slur" / „diskriminierend“ / 「差別語」 (`docs/i18n/{de,ja}/REVIEW.md`). beleidigend, Schimpfwort and offensive
  stay derogatory.
- **"derb" is a register label** (P4): the adjudicator overruled the lexicographers (who put derb with vulgär): on
  Duden's scale derb is not vulgär, the owner folds vulgar meanings, not coarse ones, and English Wiktionary labels
  the same Russian senses "colloquial" (жрать, сдохнуть), so folding derb would split English and German learners.
  coarse, crude and rude likewise; beside a rude label the rude label decides. salopp: both lexicographers, a slang
  label.
- **Only notes at the start or end of a gloss are labels** (P5): "Hintern, (derb) Arsch" describes Arsch, not задница.
- **More label words** (P6): disparaging, contemptuous, insult(ing), ordinär. "taboo" was proposed and left out after
  the label audit: CC-CEDICT's "to avoid sth (as taboo)" names the meaning, not its register.
- **The fold names what it hides** (P7, both Russian teachers' first point): "Show 1 more meaning · vulgar" on cards,
  "Show 2 more senses · slur" in the lookup popup.
- **A label decides over the explicit words** (missing point 1): "(Brazil, derogatory) prostitute" is derogatory in
  English as in German; a euphemism label or tag keeps the explicit words off (lixar, caraças). "obscene" left the
  explicit words: непристойный "obscene, indecent" names the meaning.
- **Search ranks the rude-only matches after all plain matches** and shows the meaning they were found by with its
  chip (missing point 2; built so from the start).
- **The label audit** (missing point 3): `display.json` `glossMarks`, every kind of label note of the shipped
  CC-CEDICT (102 distinct notes read) and of the Russian and Portuguese Wiktionary packs' goldens, plus the
  reviewers' cases.
- Not done: the source dictionary in the contract (missing point 4): the input already carries `dictionaryId`.

**Follow-ups** (the adjudicator's list; not this change): a per-dictionary explicit-word list (topic words such as
penis or prostitute only for CC-CEDICT; pénis, prostituta, prepúcio are neutral in the Wiktionary packs; a German
list); labels for words shown without a meaning, with мат word families in `ru-frequency`'s stoplist (whole lemmas,
ё folded; рубля, корабля, оскорблять, страхуй, команда, Херсон, хлеб, ребёнок, мудрый stay; хрен not stopped); a
curated slur list by meaning (хохол, москаль, кацап, жид, чурка, хач, пидор…, paneleiro, bicha, preto, Kanake); region
warnings ("offensive in Brazil", broche, paneleiro) and Portugal register overrides (cu, merda, porra, gajo/gaja);
hand notes for offensive glosses (негр, цыган, инвалид; Neger, Zigeuner); separate мат and coarse chips and visible
chips for in-text register labels; prison slang (петух, опустить, мусор, обиженный); neutral equivalents for slang
(бабки → деньги); coarse words out of production drills and Top 500; slang ranking and a rude-matches divider in
search; labels copied across aspect pairs (кончать/кончить); an import check for unknown labels; a "most common use is
vulgar" hint where only rare meanings show; `dewiktionary-ru-de` wrote an English "slur" tag as „beleidigend“ (#783),
which this rule reads as derogatory (done in #799: it writes „diskriminierend“, so German learners get the slur chip too).
