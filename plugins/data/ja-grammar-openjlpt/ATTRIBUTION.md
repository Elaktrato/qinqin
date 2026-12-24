# Japanese grammar points (OpenJLPT), N5 to N1

The 526 grammar points of OpenJLPT (N5 81, N4 98, N3 101, N2 123, N1 123) as a qinqin grammar pack: per point
the pattern, its meaning, how it is formed, a note on use and two or three example sentences with kana readings
and English translations.

## Source and licence

- Source: **OpenJLPT**, https://github.com/evanclan/OpenJLPT, release 0.3.0, commit
  `0d1d3410bec90bd4098a7c72de820543cb4f707c`, files `data/json/grammar/n5.json` … `n1.json` (their SHA-256 are
  pinned in `scripts/openjlpt-grammar/pin.json`).
- Author: the OpenJLPT contributors. OpenJLPT states that its grammar dataset is original writing ("the
  explanations and all example sentences were written for OpenJLPT, not copied from textbooks or sites",
  `sources/grammar/README.md`); the readings are its reviewed `{漢字|かな}` ruby.
- Licence: **CC BY-SA 4.0** (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. `LICENSE` is the legal code (OpenJLPT's own `LICENSE`, identical
  to the copy in the bundled `jiten-frequency` pack). This pack is an adaptation and is shared under the same
  licence: whoever redistributes it keeps this credit and shares changes under CC BY-SA 4.0.
- Credit line: "Grammar points from OpenJLPT (https://github.com/evanclan/OpenJLPT), OpenJLPT contributors,
  CC BY-SA 4.0."
- Not involved: OpenJLPT's other sources. Jonathan Waller's JLPT lists (tanos.co.uk) give OpenJLPT its word and kanji
  levels, not its grammar levels; Tatoeba gives its word examples, not its grammar examples; JMdict and KANJIDIC2
  are not used for grammar. None of their data is in this pack.

## What qinqin changed

`scripts/build-openjlpt-grammar.mjs` converts the files; nothing is rewritten by hand.

- Each point becomes one lesson with OpenJLPT's `id` (stable across OpenJLPT's level moves): the pattern is the
  title, the meaning the summary, the formation the pattern lines (split at ` / ` into one line per form only when
  every piece names the grammar point and never inside brackets; otherwise OpenJLPT's line is kept whole), the notes
  the body (the meaning when a point has no notes). A pattern with kanji gets a first body line "Reading: " and
  OpenJLPT's kana reading. The romaji and the tags are left out (the app shows no romaji unless asked).
- Examples keep their sentence and translation; the reading is the ruby turned into kana (none for a kana-only
  sentence). Where an alternative of the pattern (without 〜 and its （note）) occurs exactly once in a sentence and
  is at least two characters long, the longest such alternative is marked as the example's focus, which the app
  highlights.
- Two translations are corrected by qinqin (`scripts/openjlpt-grammar/corrections.json`, applied only while
  OpenJLPT's text still reads as below; found by qinqin's teacher review, 2026-11-30):
  - `toki-3` (日本へ行ったとき、友達にお土産を買いました。): "When I went to Japan, I bought souvenirs for my friends
    there." → "When I went to Japan, I bought souvenirs there for my friends." (the souvenirs are for friends back
    home);
  - `mono-ka-3` (あの人の気持ちなんて、君に分かるものか。): "As if you could understand how she feels." → "As if you
    could understand how that person feels." (あの人 has no gender). No fill-the-gap answers are
  added, so the practice of a lesson is word order only.
- `sameAs` links 328 points to the lesson of qinqin's own `ja-grammar` pack that teaches the same point
  (`scripts/openjlpt-grammar/overlaps.tsv`, qinqin contributors, CC BY-SA 4.0; curated by agents, not yet reviewed by
  a person). The Grammar page shows such a point with that lesson; `COVERAGE.md` lists them all.
- `ja-grammar` stays qinqin's own CC BY-SA 4.0 writing: no OpenJLPT text is merged into it.

## Levels

The JLPT has published no grammar list since 2010. The levels are OpenJLPT's ("levels follow the consensus of
common JLPT preparation materials; where sources disagree, each point is placed once"), not official levels; the
Grammar page shows them as "≈ N5" to "≈ N1" next to qinqin's own estimates.

## Review state

Converted 2026-11-30. A spot sample as the app shows it
(`docs/superpowers/plans/2026-11-30-openjlpt-grammar-sample.md`) was reviewed by two native-Japanese teacher agents
(2026-11-30, verdict: ship after fixes). Applied: the longest-first highlight (あそこ, させる, くなかった, に至っては,
たとたんに, つつも, わりには), formation lines kept whole unless each piece is a whole form, the two translations
above, the overlap table (〜べくして no longer shown inside the べく lesson; 〜ところに / 〜ところへ / 〜ところを linked
to qinqin's ところを lesson). Left as OpenJLPT wrote them, to be reported upstream: ではあるまいし's formation lacks
わけ, ものか's lacks Noun + な, がほしい's note lacks ほしがる for other people, and a few levels sit one off the usual
placement (ながら N5, について N3, ような / ように N3). Details: the plan's "Teacher review" notes. Not reviewed by a
person for qinqin.
