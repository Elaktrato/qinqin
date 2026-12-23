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
list; done in #799, below); labels for words shown without a meaning, with мат word families in `ru-frequency`'s stoplist (the families done in #799) (whole lemmas,
ё folded; рубля, корабля, оскорблять, страхуй, команда, Херсон, хлеб, ребёнок, мудрый stay; хрен not stopped); a
curated slur list by meaning (хохол, москаль, кацап, жид, чурка, хач, пидор…, paneleiro, bicha, preto, Kanake); region
warnings ("offensive in Brazil", broche, paneleiro) and Portugal register overrides (cu, merda, porra, gajo/gaja);
hand notes for offensive glosses (негр, цыган, инвалид; Neger, Zigeuner); separate мат and coarse chips and visible
chips for in-text register labels; prison slang (петух, опустить, мусор, обиженный); neutral equivalents for slang
(бабки → деньги); coarse words out of production drills and Top 500; slang ranking and a rude-matches divider in
search; labels copied across aspect pairs (кончать/кончить); an import check for unknown labels; a "most common use is
vulgar" hint where only rare meanings show; `dewiktionary-ru-de` wrote an English "slur" tag as „beleidigend“ (#783),
which this rule reads as derogatory (done in #799: it writes „diskriminierend“, so German learners get the slur chip too).

## Explicit words per dictionary and per gloss language (#799, 2026-12-22)

**Agent reviews only; no person has reviewed this change.** Found while building it: the English list read German
glosses too, so German "dick" ("thick": HanDeDict 萃, 50 lines; JMdict-de 太い, 43 glosses) was folded as vulgar, and
HanDeDict's own label "(vulg)" (201 lines) was read by nothing. Now: `vulg-` is the label word (vulgar, vulgär, vulg);
the lists go by gloss language; topic words (penis, prostitute) read only dictionaries that do not label their rude
senses (no `labelled` tag, the manifest's `rudeLabels`).

- **German lists:** two native-German lexicographer agents (Duden registers; one also a teacher of German as a foreign
  language) read the draft against the real HanDeDict lines and JMdict-de glosses; an adjudicator decided the points
  they disputed. `always`: ficken, fickt, fickte, gefickt, Fotze(n), Möse, Wichser, Nutte(n) (salopp abwertend, as
  English "whore"), Schlampe(n) (abwertend in both senses, as "slut"), Hurensohn, Schwuchtel. `topic`: Prostituierte(r),
  Hure(n) (literary glosses use it plainly: 娼, 娼女), the Porno/Pornografie words. Left out: Penis, Vagina, Hoden,
  Masturbation, masturbieren, onanieren (HanDeDict's neutral anatomical and medical words 陰莖, 陰道, 睾丸, 手淫, 自慰
  would show as vulgar, often as their only meaning), Prostitution (賣淫 is the legal term), Arschloch (derb, a register,
  not rude; English has no "asshole" either), Pimmel (salopp, children's word), Muschi (also "cat"), Schwanz ("tail").
- **HanDeDict lines no list word can catch** (the adjudicator: 雞巴 "Pimmel/Schwanz", 屌, 㞗, 屪, 五打一) get a "(vulg)"
  label in the pack build (`server/tools/glosspacks/handedict-labels.tsv`). Wrong upstream glosses the reviewers found
  (箭桿, 矛柄 "Penis, Schacht"; 果餡餅, 女流氓 "Nutte"; 髮廊) are HanDeDict's to fix.

