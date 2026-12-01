# Word example sentences (OpenJLPT, Tatoeba)

Example sentences for the words on the JLPT lists, as OpenJLPT gives them (up to two per word).

- Sentences and translations: Tatoeba (https://tatoeba.org), the Tanaka Corpus, by Tatoeba's contributors, CC BY 2.0 FR
  (https://creativecommons.org/licenses/by/2.0/fr/; `LICENSE-TATOEBA`). Each sentence keeps its Tatoeba id (`id`),
  and qinqin shows it as "Tatoeba #<id>" linked to https://tatoeba.org/sentences/show/<id>, the page that names its
  contributor. OpenJLPT gives no owner and no translation id, so none is shown.
- Choice of sentences and furigana readings: OpenJLPT (https://github.com/evanclan/OpenJLPT), OpenJLPT contributors, CC BY-SA 4.0 (`LICENSE`). The reading (`pinyin`) is OpenJLPT's
  furigana with the ruby notation removed, kept only where OpenJLPT gives furigana and its base text is the sentence;
  romaji is not used.
- Changes: converted to qinqin's sentences pack format; each group names the JMdict word OpenJLPT means (by its
  jmdict_id, else its form and reading) by the form and reading qinqin's import resolves to it (JMdict 2026-11-11, EDRDG, CC BY-SA 4.0, plugins/data/jmdict/jmdict.xml.gz SHA-256 3a77bf9af599c1264deef9780b8b1a9f53ea16e1aab30ebaf3c64a6f816ccc4f), and qinqin
  files its sentences under that word. Nothing of the text is changed; 4 sentences a
  teacher review found wrong or unsuitable for learners are left out (`scripts/openjlpt-words/skip.tsv`).
- Licence of this pack: CC BY-SA 4.0 (ShareAlike from OpenJLPT); the sentences themselves stay CC BY 2.0 FR.

Source: OpenJLPT 0.3.0, https://github.com/evanclan/OpenJLPT, commit 0d1d3410bec90bd4098a7c72de820543cb4f707c, files and SHA-256:

- `data/json/vocab/n5.json`: cbb221c9a3a92108fcd02fb088d9afacc70bc8c96570d5730425de0a49dad5f3
- `data/json/vocab/n4.json`: b38512a6dc1e06a3615f377b3e58184c4a85b6f769c2e3f58f2a4ef0e1810927
- `data/json/vocab/n3.json`: 17ca6bcbba9d212c3c9d38c38cecc2adef0fd8718cb7157bb48dd9d3a1724948
- `data/json/vocab/n2.json`: 4c7053d1b61f71ca4004252cafdf89439c65531900e7bab6c53078802acf3c5b
- `data/json/vocab/n1.json`: 09325eb676ec26044e9019afb5ddd460a394a0d8cb51b0b34d30d03124c131ff
- `LICENSE`: 28a9529c7d0bb4dc51f4bf5c116a3d16ef247a052f7591466768ddf563fd1cf5

Contents: 13714 sentences (10514 with a reading) under 7244 words, 4 left out; OpenJLPT lists 7811 words (N5 674, N4 630, N3 1659, N2 1778, N1 3070), 7245 with examples.

Built by `node scripts/build-openjlpt-words.mjs --openjlpt <dir>` (a re-run on the same input gives the same bytes;
`--check` compares); never edited by hand. See `docs/sources.md` and `LICENSING.md`.
