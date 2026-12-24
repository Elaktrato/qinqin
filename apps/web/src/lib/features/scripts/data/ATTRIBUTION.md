# Script data: attribution and licence

Files: `kana.json` (hiragana and katakana), `hangul.json`, `hangul-strokes.json`, `cyrillic.json`, `bopomofo.json`.

**Licence: CC BY-SA 4.0** (https://creativecommons.org/licenses/by-sa/4.0/), credit "qinqin contributors, CC BY-SA 4.0 —
https://github.com/Elaktrato/qinqin". The full legal code is `plugins/data/ja-lemma/LICENSE`; see `NOTICE` here.
(Issue #204 asked for CC0; the owner decided on 2026-11-26 that these files follow the project's CC BY-SA 4.0, see
`LICENSING.md`.) The Sources page credits them under the feature.

## Where the data comes from

All of it was written by the qinqin project; no third-party data file was downloaded, copied or converted:

- **Charts** (the glyphs, their order, groups and romanisation): the kana of the standard gojūon, dakuten,
  handakuten and yōon tables in modified Hepburn; the 24 basic Hangul jamo plus the five tense consonants and
  eleven compound vowels in the Revised Romanization of Korean; the 33 letters of the Russian alphabet in a
  plain Latin transliteration; the 37 bopomofo (zhuyin) symbols in their standard order with their Hanyu Pinyin
  spelling (the character the voice says for each is its traditional name, 玻 for ㄅ …). These are facts about
  writing systems (the characters themselves are not copyrightable); the selection and the notes are the project's own text.
- **Katakana** is generated from the hiragana table by the Unicode offset (U+0060) and checked by a test.
- **Example words** (20 to 30 per system, about 65 for Russian) are common everyday words chosen by the project, with
  an English gloss (Russian: English and German, and the stress mark). They are not copied from a dictionary or a
  word list.
- **Russian reading content** (#711): the hard and soft syllables, the reading rules, the letter notes and the
  italic-form notes in English and German are the project's own sentences. They were **reviewed by agents acting as
  native Russian teachers, not yet by a person** (`REVIEW.md`; `"humanReviewed": false` in `cyrillic.json`).
- **Keyboard keys**: the QWERTY key of each Hangul jamo on the Korean 2-set layout and of each Cyrillic letter on
  the Russian ЙЦУКЕН layout, and of each bopomofo symbol on the standard (Dai-Chien) bopomofo layout. Layout facts,
  written down by the project.
- **Notes** (look-alike letters, italic and handwriting forms, soft and hard sign) are the project's own sentences.
- **Korean reading content** (Korean plan K10): the eleven double final consonants (겹받침) and their notes, the words
  with English and German glosses and Revised Romanization, the standard pronunciations in Hangul brackets (값 [갑],
  음악 [으막]) and the five sound-change rules in English and German are the project's own text, written from the
  standard pronunciation rules (표준 발음법). **Not yet reviewed by a person** (`REVIEW.md`).
- **Hangul strokes** (`hangul-strokes.json`, K10, owner answer Q7 a): the centre line of every stroke of the 51 jamo,
  drawn for qinqin in a unit square in the stroke order taught in Korean schools; the web app turns them into outlines.
  Not traced from a font or another stroke data set.

## What is not here

- No stroke order data in these files. Kana stroke order comes from the separate `kanjivg-strokes` pack (KanjiVG,
  CC BY-SA 3.0, served by the server; `docs/sources.md`). KanjiVG has no Hangul or Cyrillic, so those systems have
  no write mode.
- No audio. Sounds are spoken by the device voice (the browser's speech synthesis, or Android's text-to-speech in
  the app). Lingua Libre recordings (Wikimedia Commons, licence per file) are a possible later source; each file's
  licence must be checked at download time before anything is bundled.

## Checks

`apps/web/src/lib/features/scripts/packs.test.ts` pins the Russian stress marks (one on a word of more than one
vowel, none on ё or a one-vowel word), the English and German text, the hard/soft pairs and the phonetic keys, and the counts (46, 20, 5 and 33 kana per script, 40 Hangul
jamo, 33 Cyrillic letters), the katakana mirror and that every example word uses letters of its own chart.
