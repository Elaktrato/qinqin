# Wiktionary pitch accents

Japanese pitch accents for the entry page and cards, from the Japanese
entries of English Wiktionary (https://en.wiktionary.org), written by
Wiktionary contributors. Each word's Wiktionary page,
https://en.wiktionary.org/wiki/<word>#Japanese, lists its authors in the
page history.

- Source: Wikimedia's dump of English Wiktionary of 2026-12-01
  (https://dumps.wikimedia.org/enwiktionary/), the file https://dumps.wikimedia.org/enwiktionary/20261201/enwiktionary-20261201-pages-articles.xml.bz2,
  SHA-1 51545c48a07908584b91a9fafffacb25355f0440 (as Wikimedia publishes it), SHA-256 beceef25e518abf8f5df86368da2523cc10d060e545c7fb9efdd7878769b9921.
- Licence check: read on 2026-12-13: Wikimedia (https://dumps.wikimedia.org/legal.html, read 2026-12-13): "Except as discussed below, all original textual content is licensed under the GNU Free Documentation License (GFDL) and the Creative Commons Attribution-Share-Alike 4.0 License"; the Terms of Use control where they differ. Wiktionary (https://en.wiktionary.org/wiki/Wiktionary:Copyrights, read 2026-12-13): entries are "dual-licensed to the public under both the Creative Commons Attribution-ShareAlike 4.0 International License (CC-BY-SA) and the GNU Free Documentation License (GFDL)"; re-users must attribute the work as the licence requires, and a conspicuous link back to the article satisfies the authorship and transparent-copy obligations. Nothing on these pages contradicts CC BY-SA 4.0 with attribution. The accent numbers ja-pron states often cite NHK, Daijirin (DJR), Shinmeikai (SMK) or the Nihon Kokugo Daijiten as references; the pack takes only the number, a fact about the word (plan Ruling 1).
- Licence: Wiktionary's text is CC BY-SA 4.0
  (https://creativecommons.org/licenses/by-sa/4.0/) and GFDL; this pack uses
  CC BY-SA 4.0 (its legal code is LICENSE) and is shared under the same
  licence (ShareAlike): anything made from it must be shared under CC BY-SA
  4.0 with this attribution.
- Changes: scripts/prepare-wiktionary-pitch.mjs took, for every page with a
  Japanese section, only the Tokyo accents its ja-pron templates state (the
  acc= values, as the number of the mora before the fall; 0: no fall), and
  left out the accents of other places, compound and phrase accents and
  malformed values. Nothing else of Wiktionary is in this pack. wiktionary-pitch: 47515 rows from 54280 accents (55135 accent values in 65427 ja-pron templates of 178702 Japanese pages, 12495713 pages read; dropped: not-tokyo 132, not-kana 0, complex 723, bad-value 0, past-end 0, term 0, unclosed 0)
