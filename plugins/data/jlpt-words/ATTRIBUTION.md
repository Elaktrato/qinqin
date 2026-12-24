# JLPT words (approximate), ≈ N5 to ≈ N1

Japanese words grouped by an approximate JLPT level, ≈ N5 (easiest) to ≈ N1.
No official JLPT vocabulary list has been published since 2010 (the Japan
Foundation and JEES stopped publishing the test's lists with the 2010
revision), so every N5–N1 word list is an unofficial approximation. This
pack takes the one most learning tools use, Jonathan Waller's, and
qinqin's estimate fills in the words it does not list.

Base levels: Jonathan Waller's JLPT Resources (tanos.co.uk),
https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/, licensed CC BY. Waller's site states
(snapshot of 2025-11-14,
https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/):
"Everything on this site (that I'm not selling), is licenced under Creative
Commons "BY". Basically this means... use anything here however you like
(commercial or non-commercial), but credit my site. (A link would be nice.)"
Read from OpenJLPT, https://github.com/evanclan/OpenJLPT (commit
0d1d3410bec90bd4098a7c72de820543cb4f707c), licensed CC BY-SA 4.0: `data/json/vocab/n5.json` …
`n1.json` (Waller's words cleaned up and linked to JMdict; SHA-256 below).

The estimate uses four packs qinqin already bundles and five short lists
written for it:

- the Jiten frequency list (`jiten-frequency`, version 2026-11-12),
  © Jitensoft, https://jiten.moe/frequency-dictionaries, CC BY-SA 4.0;
- JMdict (`jmdict`, version 2026-11-11), © Electronic Dictionary Research
  and Development Group (EDRDG),
  https://www.edrdg.org/wiki/index.php/JMdict-EDICT_Dictionary_Project,
  CC BY-SA 4.0 (EDRDG licence statement: https://www.edrdg.org/edrdg/licence.html);
- the approximate JLPT kanji levels (`jlpt-kanji`, version openjlpt@0d1d341+kanjidic2@2026-11-11):
  Jonathan Waller's JLPT Resources (tanos.co.uk, https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/,
  CC BY) via OpenJLPT (https://github.com/evanclan/OpenJLPT, CC BY-SA 4.0),
  with gap fill from KANJIDIC2 (CC BY-SA 4.0, EDRDG);
- the jōyō kanji (`joyo-grades`, version kanjidic2@2026-315, from KANJIDIC2, CC BY-SA 4.0, EDRDG);
- `scripts/jlpt-words/core.tsv` (629 N5/N4 textbook words),
  `grammar.tsv` (grammar pieces left out), `floor.tsv` and `junk.tsv`
  (lower bounds and entries left out), written for qinqin:
  qinqin contributors, CC BY-SA 4.0, https://github.com/Elaktrato/qinqin.

Licence: this pack adapts OpenJLPT, the Jiten ranks and JMdict and is
shared under CC BY-SA 4.0 (LICENSE is the legal code, copied from the
bundled jmdict pack; OpenJLPT's LICENSE is the same text). Whoever
redistributes it keeps these credits (Waller's site with a link, OpenJLPT,
Jiten, JMdict, qinqin) and shares changes under CC BY-SA 4.0.

Method:

1. Waller's words: each OpenJLPT word is matched to the JMdict entry its
   `jmdict_id` names when that entry has the word's reading (as it is,
   without a trailing する, or for an adverb without a trailing と or に),
   else by its written form and reading; two equal candidates are reported,
   never guessed. 7,798 of 7,811 words match; per level: N5 674 of 674, N4 630 of 630, N3 1,658 of 1,659, N2 1,772 of 1,778, N1 3,064 of 3,070. The words
   that match no entry or two are listed in UNMATCHED.tsv (source
   `waller`). A word Waller lists twice (another spelling, a level apart)
   keeps the easier level. 7,066 words keep their Waller level here.
0. `scripts/jlpt-words/overrides.tsv` (43 rows, each with its reason; a
   teacher review of 2026-11-30) sets the level of 43 words before every other source:
   counters and suffixes Waller lists at N3/N1 (枚, 冊, 回, 歳 ≈ N5), family words
   (おばあちゃん ≈ N4), 自信 and 俺 ≈ N3, and register-specific estimates placed
   too easy (名目, 麻薬 ≈ N1).
2. The core list sets the level of its 629 words directly, before
   Waller's level: 597 of them are on Waller's lists, 46 at
   another level (the core's teacher review placed basic words such as 週, 円 and
   ジュース at ≈ N5, where Waller lists them at N3).
3. Every other word gets the estimate (2,251 words), as follows.
4. Words: one Jiten rank is matched to the JMdict entry that has most of
   its rows (every form and reading Jiten lists under the rank) as a written
   form with that reading, a kana row as a reading. Ties go to the
   kana-written entry, then the one with more priority tags, then the lower
   sequence number. 10,944 ranks match no entry; the 5 within the cut
   below are listed in UNMATCHED.tsv (source `jiten`), never guessed. Words
   on JMdict's basic list (ichi1) among its 6,000 most frequent newspaper
   words (nf01–nf12) are in even when Jiten ranks them beyond the cut.
5. Left out (within the cut, unless on Waller's lists): grammar pieces on
   the project's list and grammar expressions (JMdict entries that are only
   expressions, start with a particle or the copula and have no form
   starting with a kanji: のだ, として), set phrases of a word, a particle and
   a verb (言葉を失う), written numbers (５分), noise (repeated letters,
   あああ; clipped sounds, っつ, ゲッ) and one-kana fragments that are not
   particles (archaic 4, expression 114, fragment 11, grammar list 24, grammar 65, junk list 142, noise 28, number 47, particle 49, phrase 3).
6. Frequency first: Jiten rank ≤ 896 → ≈ N5, ≤ 1,073 → ≈ N4, ≤ 2,739 → ≈ N3,
   ≤ 3,881 → ≈ N2, ≤ 6,087 → ≈ N1; beyond that a word is not listed (but see 4).
7. Kanji: when the hardest JLPT kanji level of the word's written form is
   harder, the word goes ONE level harder, never more, and not at all when
   JMdict gives it any priority tag. Kana-only and usually-kana words,
   ateji spellings (綺麗) and spellings with a kanji outside the jōyō set
   count as kana words.
8. JMdict's priority tags lift a word that rank puts at ≈ N2 or harder,
   to ≈ N3 at most: two levels for a word on JMdict's basic list (ichi1)
   among its 3,000 most frequent newspaper words (nf01–nf06), one level for
   one among the 6,000 most frequent (nf07–nf12), or tagged spec1 or gai1.
9. Outside the core list a word goes no easier than ≈ N4, except a kana
   function word (a pronoun, conjunction or auxiliary: これ, でも): ≈ N5 is
   the textbook core, and frequency in media does not make a word N5.
10. Slang, vulgar, derogatory and colloquial words and interjections not on
    JMdict's basic lists go no easier than ≈ N3; words whose main sense is
    archaic or obsolete are left out.
11. `scripts/jlpt-words/floor.tsv` (649 words) sets the easiest level of words
    a beginner course should not teach (rough speech, violence, fantasy, words
    too advanced for N5–N4), and `junk.tsv` (143 entries) leaves out
    entries that are no vocabulary (a kana row matched the wrong word, bound
    readings, fragments, loose phrases); both from a review by agents acting
    as Japanese teachers (#350). Neither overrides a Waller level.
12. Then, on the estimated words (teacher review 2026-11-30): an inflected
    form of a listed word is dropped (8: 疲れた, 頑張って; the past
    and te-form rules of the bundled ja-lemma table, and not for adverbs and
    nouns such as せめて), and a compound of listed words goes to its hardest
    part's level when that is easier (234: お部屋, また今度, 久しぶりに;
    お/ご + a word, a word + さん/ちゃん/に/です/でした/だ, or two words one of
    which has two letters or more; the lower bounds of 10 and 11 still hold).

The rank cuts R5–R2 were fitted on 80 % of Waller's words to agree with
Waller's levels and checked on the other 20 % (held out by JMdict sequence
number); R1 is fitted so the whole list, Waller's words included, has
10,000 words, the commonly cited size of the JLPT vocabulary.
The rules above then move words, so the level sizes differ from the cited
sizes (see the level counts below). The checks of the estimate:

- the 629 core words placed by the rules alone (the core switched off):
  57 at their core level, 327 (52.0%) within one level, 36 not listed;
- 86 of 86 anchor words (scripts/jlpt-words/anchors.tsv) the estimate
  places are at or under their allowed level (20 more keep their Waller level or a reviewed override);
- of the 809 one-kanji words, 262 (32.4%) sit at their kanji's own level;
- of the 1,864 JLPT kanji the words use, 537 (28.8%) first appear in a word
  at the kanji's own level, 1,319 in an easier one, 8 in a harder one;
- no level is empty.

A word can be a level off; treat a level as a rough guide. 7,685 of the
listed words are on Waller's lists.

Each level lists its words by Jiten rank (unranked words last). Entries are
{"form", "reading"} for a word with a kanji form, its kana for a kana-only
word. 9,989 words; levels: ≈ N5 817, ≈ N4 738, ≈ N3 2,331, ≈ N2 2,468, ≈ N1 3,635.

Input files from OpenJLPT (SHA-256):

    cbb221c9a3a92108fcd02fb088d9afacc70bc8c96570d5730425de0a49dad5f3  data/json/vocab/n5.json
    b38512a6dc1e06a3615f377b3e58184c4a85b6f769c2e3f58f2a4ef0e1810927  data/json/vocab/n4.json
    17ca6bcbba9d212c3c9d38c38cecc2adef0fd8718cb7157bb48dd9d3a1724948  data/json/vocab/n3.json
    4c7053d1b61f71ca4004252cafdf89439c65531900e7bab6c53078802acf3c5b  data/json/vocab/n2.json
    09325eb676ec26044e9019afb5ddd460a394a0d8cb51b0b34d30d03124c131ff  data/json/vocab/n1.json
    28a9529c7d0bb4dc51f4bf5c116a3d16ef247a052f7591466768ddf563fd1cf5  LICENSE
