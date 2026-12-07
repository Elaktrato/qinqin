# JLPT kanji levels (N5–N1), approximate

Kanji grouped by the current JLPT levels N5 (easiest) to N1. This is an
approximation: the Japan Foundation and JEES have published no official
kanji list since the 2010 revision of the test, so every N5–N1 kanji list is
an unofficial reconstruction. This pack follows the one most learning tools
use, Jonathan Waller's, and fills its gaps.

Levels: Jonathan Waller's JLPT Resources (tanos.co.uk),
https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/, licensed CC BY. Waller's site states
(snapshot of 2025-11-14,
https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/):
"Everything on this site (that I'm not selling), is licenced under Creative
Commons "BY". Basically this means... use anything here however you like
(commercial or non-commercial), but credit my site. (A link would be nice.)"
Every kanji on Waller's lists keeps Waller's level here.

Read from OpenJLPT, https://github.com/evanclan/OpenJLPT (commit 0d1d3410bec90bd4098a7c72de820543cb4f707c), licensed CC BY-SA 4.0 (see
LICENSE in this directory, copied verbatim from the OpenJLPT repository):
`data/json/kanji/n5.json` … `n1.json` (Waller's kanji, and the jōyō kanji
Waller's lists omit, marked `supplementary`) and `data/json/vocab/n5.json`
… `n1.json` (Waller's word levels). OpenJLPT's NOTICE.md credits Waller's
lists for the level assignments.

Gap fill: KANJIDIC2 (dated 2026-11-11), © Electronic Dictionary Research
and Development Group (EDRDG), https://www.edrdg.org/wiki/index.php/KANJIDIC_Project,
licensed under CC BY-SA 4.0 (EDRDG licence statement:
https://www.edrdg.org/edrdg/licence.html; see LICENSE-KANJIDIC2 in this
directory, copied from the bundled kanjidic2 pack).

This pack is shared under CC BY-SA 4.0 (ShareAlike from OpenJLPT and
KANJIDIC2). Whoever redistributes it keeps these credits (Waller's site with
a link, OpenJLPT, KANJIDIC2) and shares changes under CC BY-SA 4.0.

Compared with KANJIDIC2, Waller's lists leave 172 of the
2136 jōyō kanji in no level, among them the common 分, 誰 and 頃,
and Waller's N1 holds 247 jinmeiyō (name) kanji such as 伊, 智, 弘 and 彦.
`scripts/prepare-level-packs.mjs` places each kanji Waller's lists omit,
in this order:

w. A kanji OpenJLPT marks `supplementary` (a jōyō kanji missing from
   Waller's lists, by OpenJLPT's count; 凄 is not jōyō) takes the level of
   the easiest word on Waller's lists written with it when that is
   N3 or harder: a word met at N5 or N4 is met in kana, so such a kanji
   goes by the rules below (誰, 丈, 分). Words JMdict marks as usually written
   in kana (貼る, 無くす, 凄い) do not count. 68 kanji
   (頃, 謎, 鍋 N3; 枕, 餅 N2). The other 104 go by the rules below
   (OpenJLPT puts them at N1 or at their kana word's level).
a. A kanji with a pre-2010 four-level JLPT level in KANJIDIC2 (`<jlpt>`):
   4 → N5, 3 → N4, 1 → N1; 2 → N3 when its newspaper frequency rank
   (`<freq>`) is 521 or better, else (or with no rank) N2.
   11 kanji.
b. Else a jōyō kanji (`<grade>` 1–8), by school grade:
   grade ≤ 1 → N5, grade ≤ 2 → N4, grade ≤ 4 → N3, grade ≤ 5 → N2,
   higher grades (6, and 8 for the secondary-school jōyō kanji) → N1;
   with no frequency rank → N1. 97 kanji.
c. Anything else (jinmeiyō name kanji, kanji with no grade) is not listed.

The thresholds of a and b were calibrated against Waller's lists themselves
(their 2211 kanji are the reference; 20% held out by code point); the
evaluation is recorded next to the constants in the script and reproduced by
`node scripts/prepare-level-packs.mjs --calibrate <openjlpt-dir>`. Every
reference kanji also has an old KANJIDIC2 level, so these are measurements
on kanji like the ones rule a places, not like the ones rule b places. On
the held-out kanji the old-level mapping agrees with Waller on about
four in five. The grade rule agrees on about three in five, but that was
measured on kanji that have an old level; rule b places only kanji without
one, 91 of them grade 8 (mostly 2010 jōyō additions such as 闇
and 鍵 that no Waller word is written with), all at N1.
Treat a derived level as a rough guide. Every jōyō kanji now has a level.

Recorded overrides (applied last, 1): 暑 → N4 (grade 3 and on the old 4級 list, and 暑い is an N5 word; Waller/OpenJLPT have N1 (a data gap); teacher review 2026-11-30).

Order: each level lists Waller's kanji in OpenJLPT's file order, then the
added kanji by frequency rank (none last), then code point. 2387 kanji;
levels (Waller + added): N5 79 + 1, N4 166 + 1, N3 367 + 24, N2 367 + 30, N1 1232 + 120.

Input files (SHA-256):

    c81458831e5e2e807ce0bb81a5af971d493ac8a9243701005eb57fe353990fce  data/json/kanji/n5.json
    a034d51bea0ee6c9ee1cc48b1cc83d9602641b9f5d38d99a55f5136f447a58d8  data/json/kanji/n4.json
    c81669777f0ea37f848105babf8177ab36e968900307e5118b57e4156ed05fef  data/json/kanji/n3.json
    2e3bd6f9a26d8794aad2dd770b094836bc6c478950202d631e5fb9233e26cc85  data/json/kanji/n2.json
    1814dd4fd4b363854fb861f091c2ca408bac01c96dddb6e9b3a5e2566069a79e  data/json/kanji/n1.json
    cbb221c9a3a92108fcd02fb088d9afacc70bc8c96570d5730425de0a49dad5f3  data/json/vocab/n5.json
    b38512a6dc1e06a3615f377b3e58184c4a85b6f769c2e3f58f2a4ef0e1810927  data/json/vocab/n4.json
    17ca6bcbba9d212c3c9d38c38cecc2adef0fd8718cb7157bb48dd9d3a1724948  data/json/vocab/n3.json
    4c7053d1b61f71ca4004252cafdf89439c65531900e7bab6c53078802acf3c5b  data/json/vocab/n2.json
    09325eb676ec26044e9019afb5ddd460a394a0d8cb51b0b34d30d03124c131ff  data/json/vocab/n1.json
    28a9529c7d0bb4dc51f4bf5c116a3d16ef247a052f7591466768ddf563fd1cf5  LICENSE
    f3bfc5a832a974e452e186f3f990573dcde61ed63956db71d65fc353e4c4584d  kanjidic2/kanjidic2.xml.gz
    28a9529c7d0bb4dc51f4bf5c116a3d16ef247a052f7591466768ddf563fd1cf5  kanjidic2/LICENSE
    3a77bf9af599c1264deef9780b8b1a9f53ea16e1aab30ebaf3c64a6f816ccc4f  jmdict/jmdict.xml.gz
