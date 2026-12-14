# Short meanings (JLPT words, Waller via OpenJLPT)

Short English meanings of the words on Jonathan Waller's JLPT lists, most important first.

- Meanings: Jonathan Waller's JLPT Resources (tanos.co.uk, https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/), CC BY. Waller's site states (snapshot of 2025-11-14,
  https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/): "Everything on this site (that I'm not
  selling), is licenced under Creative Commons "BY". Basically this means... use anything here however you like
  (commercial or non-commercial), but credit my site. (A link would be nice.)"
- Read from OpenJLPT (https://github.com/evanclan/OpenJLPT), OpenJLPT contributors, CC BY-SA 4.0 (`LICENSE`), which cleaned Waller's lists up and repaired truncated glosses from JMdict
  (EDRDG, https://www.edrdg.org/, CC BY-SA 4.0).
- Changes: converted to qinqin's glosses-json format (word, reading, glosses). Each line names the JMdict word
  OpenJLPT means (by its jmdict_id, else its form and reading) (JMdict 2026-11-11, EDRDG, CC BY-SA 4.0, plugins/data/jmdict/jmdict.xml.gz SHA-256 3a77bf9af599c1264deef9780b8b1a9f53ea16e1aab30ebaf3c64a6f816ccc4f); qinqin adds it as one sense to that
  word, one line per word and reading (the easiest level's). Waller's notation is tidied ("(abbreviation)" and the
  idiom mark "id" dropped, "(neg)" spelled out), a meaning given twice is kept once, and at most 5 are kept.
  99 lines a review found wrong or misleading carry qinqin's own meanings instead, and 2 are left out
  (`scripts/openjlpt-words/glosses.tsv`, CC BY-SA 4.0 with this pack).
- Licence of this pack: CC BY-SA 4.0 (ShareAlike from OpenJLPT); credit tanos.co.uk and OpenJLPT.

Source: OpenJLPT 0.3.0, https://github.com/evanclan/OpenJLPT, commit 0d1d3410bec90bd4098a7c72de820543cb4f707c, files and SHA-256:

- `data/json/vocab/n5.json`: cbb221c9a3a92108fcd02fb088d9afacc70bc8c96570d5730425de0a49dad5f3
- `data/json/vocab/n4.json`: b38512a6dc1e06a3615f377b3e58184c4a85b6f769c2e3f58f2a4ef0e1810927
- `data/json/vocab/n3.json`: 17ca6bcbba9d212c3c9d38c38cecc2adef0fd8718cb7157bb48dd9d3a1724948
- `data/json/vocab/n2.json`: 4c7053d1b61f71ca4004252cafdf89439c65531900e7bab6c53078802acf3c5b
- `data/json/vocab/n1.json`: 09325eb676ec26044e9019afb5ddd460a394a0d8cb51b0b34d30d03124c131ff
- `LICENSE`: 28a9529c7d0bb4dc51f4bf5c116a3d16ef247a052f7591466768ddf563fd1cf5

Contents: 7697 words (112 repeats of an easier level's word left out, 99 meanings corrected, 2 left out after review); OpenJLPT lists 7811 words (N5 674, N4 630, N3 1659, N2 1778, N1 3070).

Built by `node scripts/build-openjlpt-words.mjs --openjlpt <dir>` (a re-run on the same input gives the same bytes;
`--check` compares); never edited by hand. See `docs/sources.md` and `LICENSING.md`.
