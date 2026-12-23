# Tatoeba example sentences for single characters (Mandarin)

Example sentences with English translations from Tatoeba
(https://tatoeba.org), filed under the Chinese words written with one
character (是, 我, 好), which CC-CEDICT lists as character entries.

- Contents: 3291 sentences under 1390 characters, all of them
  copied from the zh-sentences-tatoeba pack (version 2026-11-21), with their readings and credits.
  Its ATTRIBUTION.md names the Tatoeba export and the selection rules.
- Licence: sentence text CC BY 2.0 FR
  (https://creativecommons.org/licenses/by/2.0/fr/); sentences Tatoeba also
  releases under CC0 1.0 are marked "CC0 1.0" in credits.tsv. See LICENSE.
- Owners: every sentence of sentences.json carries its Tatoeba id and owner
  ("id", "by") and those of its translation ("tid", "tby"); the app shows
  them with the sentence. credits.tsv lists them all.
  Published copy: https://github.com/Elaktrato/qinqin/blob/main/plugins/data/zh-sentences-tatoeba-chars/credits.tsv
- Readings and filing: generated from CC-CEDICT (https://cc-cedict.org), by
  MDBG and the CC-CEDICT community, CC BY-SA 4.0
  (https://creativecommons.org/licenses/by-sa/4.0/).
- Changes: qinqin's tool server/tools/tatoeba (`go run ./tools/tatoeba chars`) kept the
  zh-sentences-tatoeba sentences of 5 to 20 characters written in simplified characters
  only (no Latin letters, digits or spaces), those with pinyin first, ranked them by the highest HSK level of their characters (hsk-chars),
  then by how close they are to 9 characters, and filed up to 5 under each
  character the server's segmenter reads as a word of its own there.
  The selection was made automatically and may contain errors.
