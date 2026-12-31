# Data and licences

qinqin bundles dictionaries and level lists so a fresh install seeds offline: on the first start for the languages `QINQIN_SEED_LANGUAGES` names, else once the first administrator picks them in Setup ([auto-seed](Admin-deploying#the-auto-seed-on-the-first-start)), or with `qinqin seed`. Every sense, frequency rank and level badge keeps its source, licence and attribution. Two places are the licence reference, and this page only summarises them:

- the app's **Sources** page (`/sources`, open to everyone, signed in or not), built from what the server has actually installed;
- [`docs/sources.md`](https://github.com/Elaktrato/qinqin/blob/develop/docs/sources.md) in the repository: attributions, upstream links, pinned versions and the redistribution decision for every source.

Nothing here is legal advice.

## qinqin's own licences

- **The code is AGPL-3.0-or-later**, the GNU Affero General Public License v3.0 or later (`LICENSE` in the repository root). Anyone who runs a changed copy of qinqin as a service for others must offer those users its source. Copies published under MIT before the change keep MIT.
- **Content the project writes is CC BY-SA 4.0**: the grammar packs, the course packs, the graded readers, the Japanese lemmatizer rule table and the qinqin colour themes. Credit it as "qinqin contributors, CC BY-SA 4.0" with a link to <https://github.com/Elaktrato/qinqin>.
- **Third-party data keeps its own licence**, as listed on the Sources page and in each pack's `ATTRIBUTION.md`; the code's licence does not cover it. The HSK lists carry no reuse licence and are included at the owner's decision (see "The HSK lists" below).

The short overview is [`LICENSING.md`](https://github.com/Elaktrato/qinqin/blob/develop/LICENSING.md). Installing and removing packs: [Data packs on the server](Admin-data-packs).

## Bundled packs

The image ships these under `/opt/qinqin/packs` (source: `plugins/data/`; the dictionaries, the frequency list, the
pitch accents, the KanjiVG parts, the short meanings, the historical character forms and the sentence packs are [remote packs](#remote-packs-release-assets),
which the image downloads and checks when it is built):

| Pack | Provides | Licence |
|---|---|---|
| [CC-CEDICT](https://cc-cedict.org) (`cedict`) | Mandarin–English words and meanings | CC BY-SA 4.0 |
| [Unihan](https://www.unicode.org/reports/tr38/) (`unihan`) | Radical-stroke counts, variant mappings, character definitions | Unicode License v3 |
| [JMdict](https://www.edrdg.org/) (`jmdict`) | Japanese–English words and meanings | CC BY-SA 4.0 (EDRDG) |
| [KANJIDIC2](https://www.edrdg.org/wiki/index.php/KANJIDIC_Project) (`kanjidic2`) | Kanji readings, meanings, stroke counts, radicals | CC BY-SA 4.0 (EDRDG) |
| [JMdict, Spanish meanings](https://www.edrdg.org/) (`jmdict-es`) | Japanese–Spanish words and meanings, adapted from the multilingual JMdict (only the Spanish glosses kept), see [Dictionaries in other meaning languages](#dictionaries-in-other-meaning-languages) | CC BY-SA 4.0 (EDRDG) |
| [JMdict, German meanings](https://www.edrdg.org/) (`jmdict-de`) | Japanese–German words and meanings, adapted from the multilingual JMdict (only the German glosses kept) | CC BY-SA 4.0 (EDRDG) |
| [HanDeDict](https://handedict.zydeo.net/) (`handedict`) | Chinese–German words and meanings (CC-CEDICT format) | CC BY-SA 3.0 (read from the file header) |
| [Jiten frequency list](https://jiten.moe/frequency-dictionaries) (`jiten-frequency`) | Japanese word frequency ranks (converted to CSV, ranks unmodified) | CC BY-SA 4.0 (Jitensoft) |
| [KanjiVG](https://kanjivg.tagaini.net) (`kanjivg-components`) | The parts each kanji is drawn from (6,312 kanji), derived from KanjiVG r20260714, for the radical and part lookup | CC BY-SA 3.0 (© Ulrich Apel); the derived index under the same licence |
| [UniDic](https://clrd.ninjal.ac.jp/unidic/) (`unidic-pitch`) | Japanese pitch accents (the downstep of 213,356 written forms and readings), the accent types of UniDic 2.1.2 | BSD 3-clause (© The UniDic Consortium) |
| [Wiktionary](https://en.wiktionary.org) (`wiktionary-pitch`) | Japanese pitch accents (the Tokyo downstep of 47,515 written forms and readings) from the `ja-pron` templates of the Wikimedia dump of 2026-12-01; fills readings UniDic lacks | CC BY-SA 4.0 (Wiktionary contributors); the derived data under the same licence |
| HSK 3.0 characters (`hsk-chars`) | The official characters to recognise (认读字) per level, HSK 1–6 and 7–9 (3,088 characters) | No reuse licence granted; see "The HSK lists" |
| HSK 3.0 words (`hsk-words`) | The official word list, HSK 1–6 and 7–9 (11,000 rows, 10,959 entries; edition 2025-11, effective 2026-07) | No reuse licence granted; see "The HSK lists" |
| Jōyō grades (`joyo-grades`) | The 2,136 jōyō kanji by school grade (Grade 1–6, Secondary), derived from KANJIDIC2 | CC BY-SA 4.0 (EDRDG) |
| Kanji Kentei (`kanken-kanji`) | The 12 Kanji Kentei (漢検) levels, 10級 to 1級 (5,831 kanji; 準1級 and 1級 unverified), from the Rust crate `kanji` 2.0.0, ordered by KANJIDIC2 frequency | CC BY-SA 4.0 (EDRDG); the level lists MIT (© Colin Woodbury) |
| 通用规范汉字表 (`tgh-chars`) | The 2013 standard characters list in three levels (3,500 / 3,000 / 1,605), derived from Unihan's `kTGH` | Unicode License v3 |
| JLPT words (`jlpt-words`) | Approximate JLPT vocabulary levels ≈ N5 to ≈ N1 (9,989 words): Jonathan Waller's levels (tanos.co.uk, via OpenJLPT) for the words on his lists, a reviewed core list of N5/N4 textbook words, and qinqin's estimate for the rest | CC BY-SA 4.0 (Waller's levels CC BY, credit tanos.co.uk; the core list CC BY-SA 4.0) |
| JLPT kanji (`jlpt-kanji`) | Approximate N5–N1 kanji levels: Jonathan Waller's lists (tanos.co.uk, via OpenJLPT), the kanji he omits at the level of his easiest word written with them when that is N3 or harder (頃, 謎 …), the rest placed from KANJIDIC2 (one reviewed correction: 暑 N4) | CC BY-SA 4.0 (OpenJLPT, EDRDG; Waller's levels CC BY, credit tanos.co.uk) |
| Short meanings (JLPT words, Waller via OpenJLPT) (`ja-glosses-openjlpt`) | Jonathan Waller's short English meaning of 7,697 JLPT words (99 corrected after a review, #383), on Japanese cards, in the lookup popup and on the word page where the learner places it in the dictionary order (#373, #503), and the one meaning of lists | CC BY-SA 4.0 (OpenJLPT); Waller's glosses CC BY, credit tanos.co.uk |
| Chinese grammar (HSK-aligned) (`zh-grammar`) | Grammar lessons ≈ HSK 1 to 7–9, written for qinqin; the HSK 3.0 syllabus grammar outline is used as a topic index only, no syllabus text is reproduced | CC BY-SA 4.0 (the lessons) |
| Chinesische Grammatik auf Deutsch (HSK-orientiert) (`zh-grammar-de`) | The same Chinese grammar points explained in German, for German speakers; reviewed by agents acting as German-speaking teachers of Chinese, not by a person | CC BY-SA 4.0 (the lessons) |
| Kineska gramatika na hrvatskom (prema HSK-u) (`zh-grammar-hr`) | The same Chinese grammar points explained in Croatian, for Croatian speakers; reviewed by agents acting as Croatian-speaking teachers of Chinese, not by a person | CC BY-SA 4.0 (the lessons) |
| 中国語文法（日本語解説・HSK準拠） (`zh-grammar-ja`) | The same Chinese grammar points explained in Japanese, for Japanese speakers; reviewed by agents acting as Japanese-speaking teachers of Chinese, not by a person | CC BY-SA 4.0 (the lessons) |
| 중국어 문법(한국어 해설·HSK 기준) (`zh-grammar-ko`) | The same Chinese grammar points explained in Korean, for Korean speakers; reviewed by agents acting as Korean-speaking teachers of Chinese, not by a person | CC BY-SA 4.0 (the lessons) |
| Gramática china explicada en español (HSK 1–9) (`zh-grammar-es`) | The same Chinese grammar points explained in Spanish (Spain), for Spanish speakers; reviewed by agents acting as Spanish-speaking teachers of Chinese, not by a person | CC BY-SA 4.0 (the lessons) |
| Грамматика китайского языка по-русски (HSK 1–9) (`zh-grammar-ru`) | The same Chinese grammar points explained in Russian, for Russian speakers; reviewed by agents acting as Russian-speaking teachers of Chinese, not by a person | CC BY-SA 4.0 (the lessons) |
| Japanese grammar (≈ JLPT levels) (`ja-grammar`) | Grammar lessons ≈ N5 to N1, written for qinqin; the choice and order of points are qinqin's own | CC BY-SA 4.0 |
| Japanische Grammatik auf Deutsch (≈ JLPT-Stufen) (`ja-grammar-de`) | The same Japanese grammar points explained in German, for German speakers; reviewed by agents acting as German-speaking teachers of Japanese, not by a person | CC BY-SA 4.0 (the lessons) |
| Japanska gramatika na hrvatskom (≈ JLPT razine) (`ja-grammar-hr`) | The same Japanese grammar points explained in Croatian, for Croatian speakers; reviewed by agents acting as Croatian-speaking teachers of Japanese, not by a person | CC BY-SA 4.0 (the lessons) |
| 日语语法（中文讲解·N5至N1） (`ja-grammar-zh`) | The same Japanese grammar points explained in Chinese (Simplified), for Chinese speakers; reviewed by agents acting as Chinese-speaking teachers of Japanese, not by a person | CC BY-SA 4.0 (the lessons) |
| 일본어 문법(한국어 해설·N5~N1) (`ja-grammar-ko`) | The same Japanese grammar points explained in Korean, for Korean speakers; reviewed by agents acting as Korean-speaking teachers of Japanese, not by a person | CC BY-SA 4.0 (the lessons) |
| Gramática japonesa explicada en español (JLPT N5–N1) (`ja-grammar-es`) | The same Japanese grammar points explained in Spanish (Spain), for Spanish speakers; reviewed by agents acting as Spanish-speaking teachers of Japanese, not by a person | CC BY-SA 4.0 (the lessons) |
| Грамматика японского языка по-русски (JLPT N5–N1) (`ja-grammar-ru`) | The same Japanese grammar points explained in Russian, for Russian speakers; reviewed by agents acting as Russian-speaking teachers of Japanese, not by a person | CC BY-SA 4.0 (the lessons) |
| Njemačka gramatika na hrvatskom (≈ A1–B2) (`de-grammar-hr`) | German grammar lessons ≈ A1 to B2 explained in Croatian, written for qinqin by an AI model; not reviewed by a native speaker | CC BY-SA 4.0 |
| German grammar (≈ A1–B2) (`de-grammar-en`) | The same German grammar points explained in English, for English speakers; reviewed by agents acting as English-speaking teachers of German, not yet by a person | CC BY-SA 4.0 |
| Russian grammar (≈ A1–B1) (`ru-grammar`) | Russian grammar lessons ≈ A1 to B1 explained in English, with stress marks, written for qinqin by an AI model; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Russische Grammatik auf Deutsch (≈ A1–B1) (`ru-grammar-de`) | The same Russian grammar points explained in German, for German speakers; reviewed by agents acting as native-speaker teachers and native German speakers, not yet by a person | CC BY-SA 4.0 |
| Russian theme decks (`ru-decks`) | Eight ready-made Russian decks (survival words, numbers, family, food and drink, verbs of motion, 100 common aspect pairs, false friends for German and for English speakers), chosen for qinqin from OpenRussian's words; their stress and meanings come from the installed dictionary packs; reviewed by agents acting as native-speaker teachers and native German and English speakers, not yet by a person | CC BY-SA 4.0 |
| European Portuguese grammar (≈ A1–B1) (`pt-grammar`) | Grammar lessons for the Portuguese of Portugal ≈ A1 to B1 explained in English, with IPA where the sound matters, written for qinqin by an AI model; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Portugiesische Grammatik auf Deutsch (Portugal, ≈ A1–B1) (`pt-grammar-de`) | The same European Portuguese grammar points explained in German, for German speakers; reviewed by agents acting as native-speaker teachers and native German speakers, not yet by a person | CC BY-SA 4.0 |
| Korean grammar (beginner–intermediate) (`ko-grammar`) | Korean grammar lessons in four levels explained in English, with the pronunciation in Hangul where it differs from the spelling, written for qinqin by an AI model; reviewed by agents acting as native Korean teachers, not yet by a person | CC BY-SA 4.0 |
| Koreanische Grammatik auf Deutsch (Anfänger bis Mittelstufe) (`ko-grammar-de`) | The same Korean grammar points explained in German, for German speakers; reviewed by agents acting as native Korean teachers, not yet by a person | CC BY-SA 4.0 |
| Korejska gramatika na hrvatskom (početni do srednji stupanj) (`ko-grammar-hr`) | The same Korean grammar points explained in Croatian, for Croatian speakers; reviewed by agents acting as Croatian-speaking teachers of Korean, not by a person | CC BY-SA 4.0 |
| 韓国語文法（日本語解説・初級〜中級） (`ko-grammar-ja`) | The same Korean grammar points explained in Japanese, for Japanese speakers; reviewed by agents acting as Japanese-speaking teachers of Korean, not by a person | CC BY-SA 4.0 |
| 韩语语法（中文讲解·初级至中级） (`ko-grammar-zh`) | The same Korean grammar points explained in Chinese (Simplified characters), for Chinese speakers; reviewed by agents acting as Chinese-speaking teachers of Korean, not by a person | CC BY-SA 4.0 |
| Gramática coreana explicada en español (niveles 1–4) (`ko-grammar-es`) | The same Korean grammar points explained in Spanish (Spain), for Spanish speakers; reviewed by agents acting as Spanish-speaking teachers of Korean, not by a person | CC BY-SA 4.0 |
| Tatabahasa bahasa Korea dalam bahasa Melayu (tahap 1–4) (`ko-grammar-ms`) | The lessons and Korean examples of `ko-grammar` explained in Malay, for Malay speakers; reviewed by agents acting as Malay-speaking teachers of Korean, not yet by a person | CC BY-SA 4.0 |
| Korėjiečių kalbos gramatika lietuviškai (1–4 lygiai) (`ko-grammar-lt`) | The lessons and Korean examples of `ko-grammar` explained in Lithuanian, for Lithuanian speakers; reviewed by agents acting as Lithuanian-speaking teachers of Korean, not yet by a person | CC BY-SA 4.0 |
| Gramática coreana explicada em português (níveis 1–4) (`ko-grammar-pt`) | The lessons and Korean examples of `ko-grammar` explained in European Portuguese, for Portuguese speakers; reviewed by agents acting as European Portuguese-speaking teachers of Korean, not yet by a person | CC BY-SA 4.0 |
| Grammatica coreana spiegata in italiano (livelli 1–4) (`ko-grammar-it`) | The lessons and Korean examples of `ko-grammar` explained in Italian, for Italian speakers; reviewed by agents acting as Italian-speaking teachers of Korean, not yet by a person | CC BY-SA 4.0 |
| Grammaire coréenne expliquée en français (niveaux 1–4) (`ko-grammar-fr`) | The lessons and Korean examples of `ko-grammar` explained in French, for French speakers; reviewed by agents acting as French-speaking teachers of Korean, not yet by a person | CC BY-SA 4.0 |
| Грамматика корейского языка по-русски (уровни 1–4) (`ko-grammar-ru`) | The same Korean grammar points explained in Russian, for Russian speakers; reviewed by agents acting as Russian-speaking teachers of Korean, not by a person | CC BY-SA 4.0 |
| Spanish grammar (Spain, ≈ A1–B1) (`es-grammar`) | Grammar lessons for the Spanish of Spain ≈ A1 to B1 explained in English, with the sounds-and-spelling lessons and IPA where the sound matters, written for qinqin by an AI model; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Spanische Grammatik auf Deutsch (Spanien, ≈ A1–B1) (`es-grammar-de`) | The same Spanish grammar points explained in German, for German speakers; reviewed by agents acting as native-speaker teachers and native German speakers, not yet by a person | CC BY-SA 4.0 |
| Malay grammar (≈ A1–B1) (`ms-grammar`) | Grammar lessons for Standard Malay of Malaysia ≈ A1 to B1 explained in English, with six sounds-and-spelling lessons in IPA, written for qinqin by an AI model; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Spanish course (Spain, ≈ A1–B1) (`es-course`) | The course from the first sounds to ≈ B1, a start section on sounds and spelling and a reading text set in Spain in every unit of ≈ A1–B1, titles, notes and translations in English and German; its words come from the installed `es-levels`; written for qinqin by an AI model, reviewed by agents acting as native-speaker teachers of the Spanish of Spain, not yet by a person | CC BY-SA 4.0 |
| Spanish theme decks (Spain) (`es-decks`) | Eight ready-made decks (survival words and phrases, numbers and time, family, food and drink and the bar, Spain and Latin America, forms of address, false friends for English and for German speakers), chosen for qinqin from the Wiktionary-based `es-words`; their pronunciation and meanings come from the installed packs; drafted by an AI model, reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Malay course (≈ A1–B1) (`ms-course`) | A beginner course for the Malay of Malaysia: a sounds-and-spelling start, then ≈ A1–B1 units with reading texts and English translations; the units' words come from `ms-levels` on your server; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Lithuanian grammar (≈ A1–B1) (`lt-grammar`) | Grammar lessons for Standard Lithuanian explained in English, a sounds-and-spelling level (letters, stress), then ≈ A1 to B1, written for qinqin by an AI model; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Italian grammar (≈ A1–B1) (`it-grammar`) | Grammar lessons for standard Italian ≈ A1 to B1 explained in English, with nine sounds-and-spelling lessons in IPA, written for qinqin by an AI model; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Italienische Grammatik auf Deutsch (≈ A1–B1) (`it-grammar-de`) | The same Italian grammar points explained in German, for German speakers; reviewed by agents acting as native-speaker teachers and native German speakers, not yet by a person | CC BY-SA 4.0 |
| Italian course (standard Italian, ≈ A1–B1) (`it-course`) | The course from the first sounds to ≈ B1, a start section on sounds and spelling and a reading text set in Italy in every unit of ≈ A1–B1, titles, notes and translations in English and German; its words come from the installed `it-levels`; written for qinqin by an AI model, reviewed by agents acting as native-speaker teachers of Italian, not yet by a person | CC BY-SA 4.0 |
| Italian theme decks (`it-decks`) | Eight ready-made decks (survival words and phrases, numbers and time, family, food, drink and the bar, forms of address, getting around, false friends for English and for German speakers), chosen for qinqin from the Wiktionary-based `it-words`; their pronunciation and meanings come from the installed packs; drafted by an AI model, reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| French course (the French of France, ≈ A1–B1) (`fr-course`) | The course from the first sounds to ≈ B1, a start section on sounds and spelling, and a reading text set in France in every unit of ≈ A1–B1, titles, notes and translations in English and German; its words come from the installed `fr-levels`; written for qinqin by an AI model, reviewed by agents acting as native-speaker teachers of French, not yet by a person | CC BY-SA 4.0 |
| French theme decks (`fr-decks`) | Eight ready-made decks (survival words and phrases, numbers and time, family, food, the café and the restaurant, tu, vous and politeness, getting around, false friends for English and for German speakers), chosen for qinqin from the Wiktionary-based `fr-words`; their pronunciation and meanings come from the installed packs; drafted by an AI model, reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| French grammar (≈ A1–B1) (`fr-grammar`) | Grammar lessons for the French of France ≈ A1 to B1 explained in English, with ten sounds-and-spelling lessons in IPA, written for qinqin by an AI model; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Französische Grammatik auf Deutsch (≈ A1–B1) (`fr-grammar-de`) | The same French grammar points explained in German, for German speakers; reviewed by agents acting as native-speaker teachers and native German speakers, not yet by a person | CC BY-SA 4.0 |
| Španjolska gramatika na hrvatskom (Španjolska, ≈ A1–B1) (`es-grammar-hr`) | The same Spanish grammar points explained in Croatian, for Croatian speakers; reviewed by agents acting as Croatian-speaking teachers of Spanish, not yet by a person | CC BY-SA 4.0 |
| Grammaire espagnole en français (Espagne, ≈ A1–B1) (`es-grammar-fr`) | The same Spanish grammar points explained in French, for French speakers; reviewed by agents acting as French-speaking teachers of Spanish, not yet by a person | CC BY-SA 4.0 |
| Grammatica spagnola in italiano (Spagna, ≈ A1–B1) (`es-grammar-it`) | The same Spanish grammar points explained in Italian, for Italian speakers; reviewed by agents acting as Italian-speaking teachers of Spanish, not yet by a person | CC BY-SA 4.0 |
| Gramática espanhola em português (Espanha, ≈ A1–B1) (`es-grammar-pt`) | The same Spanish grammar points explained in European Portuguese, for Portuguese speakers; reviewed by agents acting as Portuguese-speaking teachers of Spanish, not yet by a person | CC BY-SA 4.0 |
| Europska portugalska gramatika na hrvatskom (≈ A1–B1) (`pt-grammar-hr`) | The same European Portuguese grammar points explained in Croatian, for Croatian speakers; reviewed by agents acting as Croatian-speaking teachers of European Portuguese, not yet by a person | CC BY-SA 4.0 |
| Gramática del portugués europeo en español (≈ A1–B1) (`pt-grammar-es`) | The same European Portuguese grammar points explained in Spanish, for Spanish speakers; reviewed by agents acting as Spanish-speaking teachers of European Portuguese, not yet by a person | CC BY-SA 4.0 |
| Grammaire du portugais européen en français (≈ A1–B1) (`pt-grammar-fr`) | The same European Portuguese grammar points explained in French, for French speakers; reviewed by agents acting as French-speaking teachers of European Portuguese, not yet by a person | CC BY-SA 4.0 |
| Grammatica del portoghese europeo in italiano (≈ A1–B1) (`pt-grammar-it`) | The same European Portuguese grammar points explained in Italian, for Italian speakers; reviewed by agents acting as Italian-speaking teachers of European Portuguese, not yet by a person | CC BY-SA 4.0 |
| Francuska gramatika na hrvatskom (≈ A1–B1) (`fr-grammar-hr`) | The same French grammar points explained in Croatian, for Croatian speakers; reviewed by agents acting as Croatian-speaking teachers of French, not yet by a person | CC BY-SA 4.0 |
| Gramática francesa en español (≈ A1–B1) (`fr-grammar-es`) | The same French grammar points explained in Spanish, for Spanish speakers; reviewed by agents acting as Spanish-speaking teachers of French, not yet by a person | CC BY-SA 4.0 |
| Grammatica francese in italiano (≈ A1–B1) (`fr-grammar-it`) | The same French grammar points explained in Italian, for Italian speakers; reviewed by agents acting as Italian-speaking teachers of French, not yet by a person | CC BY-SA 4.0 |
| Gramática francesa em português (≈ A1–B1) (`fr-grammar-pt`) | The same French grammar points explained in European Portuguese, for Portuguese speakers; reviewed by agents acting as Portuguese-speaking teachers of French, not yet by a person | CC BY-SA 4.0 |
| Talijanska gramatika na hrvatskom (≈ A1–B1) (`it-grammar-hr`) | The same Italian grammar points explained in Croatian, for Croatian speakers; reviewed by agents acting as Croatian-speaking teachers of Italian, not yet by a person | CC BY-SA 4.0 |
| Gramática italiana en español (≈ A1–B1) (`it-grammar-es`) | The same Italian grammar points explained in Spanish, for Spanish speakers; reviewed by agents acting as Spanish-speaking teachers of Italian, not yet by a person | CC BY-SA 4.0 |
| Grammaire italienne en français (≈ A1–B1) (`it-grammar-fr`) | The same Italian grammar points explained in French, for French speakers; reviewed by agents acting as French-speaking teachers of Italian, not yet by a person | CC BY-SA 4.0 |
| Gramática italiana em português (≈ A1–B1) (`it-grammar-pt`) | The same Italian grammar points explained in European Portuguese, for Portuguese speakers; reviewed by agents acting as Portuguese-speaking teachers of Italian, not yet by a person | CC BY-SA 4.0 |
| Испанская грамматика на русском (Испания, ≈ A1–B1) (`es-grammar-ru`) | The same Spanish grammar points explained in Russian, for Russian speakers; reviewed by agents acting as Russian-speaking teachers of Spanish, not yet by a person | CC BY-SA 4.0 |
| Грамматика европейского португальского на русском (≈ A1–B1) (`pt-grammar-ru`) | The same European Portuguese grammar points explained in Russian, for Russian speakers; reviewed by agents acting as Russian-speaking teachers of European Portuguese, not yet by a person | CC BY-SA 4.0 |
| Французская грамматика на русском (≈ A1–B1) (`fr-grammar-ru`) | The same French grammar points explained in Russian, for Russian speakers; reviewed by agents acting as Russian-speaking teachers of French, not yet by a person | CC BY-SA 4.0 |
| Итальянская грамматика на русском (≈ A1–B1) (`it-grammar-ru`) | The same Italian grammar points explained in Russian, for Russian speakers; reviewed by agents acting as Russian-speaking teachers of Italian, not yet by a person | CC BY-SA 4.0 |
| 西班牙语语法（中文讲解，西班牙，≈ A1–B1） (`es-grammar-zh`) | The same Spanish grammar points explained in Chinese, for Chinese speakers; reviewed by agents acting as Chinese-speaking teachers of Spanish, not yet by a person | CC BY-SA 4.0 |
| 欧洲葡萄牙语语法（中文讲解，≈ A1–B1） (`pt-grammar-zh`) | The same European Portuguese grammar points explained in Chinese, for Chinese speakers; reviewed by agents acting as Chinese-speaking teachers of European Portuguese, not yet by a person | CC BY-SA 4.0 |
| 法语语法（中文讲解，≈ A1–B1） (`fr-grammar-zh`) | The same French grammar points explained in Chinese, for Chinese speakers; reviewed by agents acting as Chinese-speaking teachers of French, not yet by a person | CC BY-SA 4.0 |
| 意大利语语法（中文讲解，≈ A1–B1） (`it-grammar-zh`) | The same Italian grammar points explained in Chinese, for Chinese speakers; reviewed by agents acting as Chinese-speaking teachers of Italian, not yet by a person | CC BY-SA 4.0 |
| スペイン語文法（日本語で解説・スペイン・≈ A1–B1） (`es-grammar-ja`) | The same Spanish grammar points explained in Japanese, for Japanese speakers; reviewed by agents acting as Japanese-speaking teachers of Spanish, not yet by a person | CC BY-SA 4.0 |
| 스페인어 문법 (한국어 설명, 스페인, ≈ A1–B1) (`es-grammar-ko`) | The same Spanish grammar points explained in Korean, for Korean speakers; reviewed by agents acting as Korean-speaking teachers of Spanish, not yet by a person | CC BY-SA 4.0 |
| ヨーロッパポルトガル語文法（日本語で解説・≈ A1–B1） (`pt-grammar-ja`) | The same European Portuguese grammar points explained in Japanese, for Japanese speakers; reviewed by agents acting as Japanese-speaking teachers of European Portuguese, not yet by a person | CC BY-SA 4.0 |
| 유럽 포르투갈어 문법 (한국어 설명, ≈ A1–B1) (`pt-grammar-ko`) | The same European Portuguese grammar points explained in Korean, for Korean speakers; reviewed by agents acting as Korean-speaking teachers of European Portuguese, not yet by a person | CC BY-SA 4.0 |
| フランス語文法（日本語で解説・≈ A1–B1） (`fr-grammar-ja`) | The same French grammar points explained in Japanese, for Japanese speakers; reviewed by agents acting as Japanese-speaking teachers of French, not yet by a person | CC BY-SA 4.0 |
| 프랑스어 문법 (한국어 설명, ≈ A1–B1) (`fr-grammar-ko`) | The same French grammar points explained in Korean, for Korean speakers; reviewed by agents acting as Korean-speaking teachers of French, not yet by a person | CC BY-SA 4.0 |
| イタリア語文法（日本語で解説・≈ A1–B1） (`it-grammar-ja`) | The same Italian grammar points explained in Japanese, for Japanese speakers; reviewed by agents acting as Japanese-speaking teachers of Italian, not yet by a person | CC BY-SA 4.0 |
| 이탈리아어 문법 (한국어 설명, ≈ A1–B1) (`it-grammar-ko`) | The same Italian grammar points explained in Korean, for Korean speakers; reviewed by agents acting as Korean-speaking teachers of Italian, not yet by a person | CC BY-SA 4.0 |
| Lithuanian theme decks (`lt-decks`) | Seven ready-made decks (survival words and phrases, numbers and time, family and people, food and drink, home and town, everyday verbs, describing words in pairs), chosen for qinqin from the Lithuanian dictionaries; their accents and meanings come from the installed Lithuanian packs; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Lithuanian course (≈ A1–B1) (`lt-course`) | A beginner course for Standard Lithuanian: a sounds-and-spelling start, then ≈ A1–B1 units with reading texts and English translations; the units' words come from `lt-levels` on your server; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Englische Grammatik auf Deutsch (britisch, ≈ A1–B2) (`en-grammar-de`) | Grammar lessons for British English explained in German, for German speakers: seven sounds lessons with British IPA, then ≈ A1 to B2, written for qinqin by an AI model; reviewed by agents acting as British teachers of English and native German speakers, not yet by a person | CC BY-SA 4.0 |
| Engleska gramatika na hrvatskom (britanski, ≈ A1–B2) (`en-grammar-hr`) | The same lessons and English examples explained in Croatian, for Croatian speakers; reviewed by agents acting as Croatian teachers of English and native Croatian speakers, not yet by a person | CC BY-SA 4.0 |
| Ruska gramatika na hrvatskom (≈ A1–B1) (`ru-grammar-hr`) | The lessons and Russian examples of `ru-grammar` explained in Croatian, for Croatian speakers; reviewed by Croatian-speaking teachers of Russian, not yet by a person | CC BY-SA 4.0 |
| Litauische Grammatik auf Deutsch (≈ A1–B1) (`lt-grammar-de`) | The lessons and Lithuanian examples of `lt-grammar` explained in German, for German speakers; reviewed by German-speaking teachers of Lithuanian, not yet by a person | CC BY-SA 4.0 |
| Litavska gramatika na hrvatskom (≈ A1–B1) (`lt-grammar-hr`) | The lessons and Lithuanian examples of `lt-grammar` explained in Croatian, for Croatian speakers; reviewed by Croatian-speaking teachers of Lithuanian, not yet by a person | CC BY-SA 4.0 |
| Gramática lituana en español (≈ A1–B1) (`lt-grammar-es`) | The lessons and Lithuanian examples of `lt-grammar` explained in Spanish, for Spanish speakers; reviewed by Spanish-speaking teachers of Lithuanian, not yet by a person | CC BY-SA 4.0 |
| Grammaire lituanienne expliquée en français (≈ A1–B1) (`lt-grammar-fr`) | The lessons and Lithuanian examples of `lt-grammar` explained in French, for French speakers; reviewed by French-speaking teachers of Lithuanian, not yet by a person | CC BY-SA 4.0 |
| Grammatica lituana spiegata in italiano (≈ A1–B1) (`lt-grammar-it`) | The lessons and Lithuanian examples of `lt-grammar` explained in Italian, for Italian speakers; reviewed by Italian-speaking teachers of Lithuanian, not yet by a person | CC BY-SA 4.0 |
| Gramática lituana explicada em português (≈ A1–B1) (`lt-grammar-pt`) | The lessons and Lithuanian examples of `lt-grammar` explained in European Portuguese, for European Portuguese speakers; reviewed by European Portuguese-speaking teachers of Lithuanian, not yet by a person | CC BY-SA 4.0 |
| Malaiische Grammatik auf Deutsch (≈ A1–B1) (`ms-grammar-de`) | The lessons and Malay examples of `ms-grammar` explained in German, for German speakers; reviewed by German-speaking teachers of Malay, not yet by a person | CC BY-SA 4.0 |
| Malajska gramatika na hrvatskom (≈ A1–B1) (`ms-grammar-hr`) | The lessons and Malay examples of `ms-grammar` explained in Croatian, for Croatian speakers; reviewed by Croatian-speaking teachers of Malay, not yet by a person | CC BY-SA 4.0 |
| Грамматика немецкого языка на русском (≈ A1–B2) (`de-grammar-ru`) | The lessons and German examples of `de-grammar-hr` explained in Russian, for Russian speakers; reviewed by Russian-speaking teachers of German, not yet by a person | CC BY-SA 4.0 |
| Gramática alemana en español (≈ A1–B2) (`de-grammar-es`) | The lessons and German examples of `de-grammar-hr` explained in Spanish, for Spanish speakers; reviewed by Spanish-speaking teachers of German, not yet by a person | CC BY-SA 4.0 |
| Grammatica tedesca in italiano (≈ A1–B2) (`de-grammar-it`) | The lessons and German examples of `de-grammar-hr` explained in Italian, for Italian speakers; reviewed by Italian-speaking teachers of German, not yet by a person | CC BY-SA 4.0 |
| Gramática inglesa en español (británico, ≈ A1–B2) (`en-grammar-es`) | The lessons and English examples of `en-grammar-de` explained in Spanish, for Spanish speakers; reviewed by Spanish-speaking teachers of English, not yet by a person | CC BY-SA 4.0 |
| 英语语法（中文讲解，英式英语，≈ A1–B2） (`en-grammar-zh`) | The lessons and English examples of `en-grammar-de` explained in Chinese (Simplified), for Chinese speakers; reviewed by Chinese-speaking teachers of English, not yet by a person | CC BY-SA 4.0 |
| 英文法（日本語で解説・イギリス英語・≈ A1–B2） (`en-grammar-ja`) | The lessons and English examples of `en-grammar-de` explained in Japanese, for Japanese speakers; reviewed by Japanese-speaking teachers of English, not yet by a person | CC BY-SA 4.0 |
| 俄语语法（中文讲解，≈ A1–B1） (`ru-grammar-zh`) | The lessons and Russian examples of `ru-grammar` explained in Chinese (Simplified), for Chinese speakers; reviewed by Chinese-speaking teachers of Russian, not yet by a person | CC BY-SA 4.0 |
| Rusų kalbos gramatika lietuviškai (≈ A1–B1) (`ru-grammar-lt`) | The lessons and Russian examples of `ru-grammar` explained in Lithuanian, for Lithuanian speakers; reviewed by Lithuanian-speaking teachers of Russian, not yet by a person | CC BY-SA 4.0 |
| Gramática rusa en español (≈ A1–B1) (`ru-grammar-es`) | The lessons and Russian examples of `ru-grammar` explained in Spanish, for Spanish speakers; reviewed by Spanish-speaking teachers of Russian, not yet by a person | CC BY-SA 4.0 |
| Grammaire russe expliquée en français (≈ A1–B1) (`ru-grammar-fr`) | The lessons and Russian examples of `ru-grammar` explained in French, for French speakers; reviewed by French-speaking teachers of Russian, not yet by a person | CC BY-SA 4.0 |
| Grammatica russa spiegata in italiano (≈ A1–B1) (`ru-grammar-it`) | The lessons and Russian examples of `ru-grammar` explained in Italian, for Italian speakers; reviewed by Italian-speaking teachers of Russian, not yet by a person | CC BY-SA 4.0 |
| Gramática russa explicada em português (≈ A1–B1) (`ru-grammar-pt`) | The lessons and Russian examples of `ru-grammar` explained in European Portuguese, for European Portuguese speakers; reviewed by European Portuguese-speaking teachers of Russian, not yet by a person | CC BY-SA 4.0 |
| 马来语语法（中文讲解，≈ A1–B1） (`ms-grammar-zh`) | The lessons and Malay examples of `ms-grammar` explained in Chinese (Simplified), for Chinese speakers; reviewed by Chinese-speaking teachers of Malay, not yet by a person | CC BY-SA 4.0 |
| Gramática malaya en español (≈ A1–B1) (`ms-grammar-es`) | The lessons and Malay examples of `ms-grammar` explained in Spanish, for Spanish speakers; reviewed by Spanish-speaking teachers of Malay, not yet by a person | CC BY-SA 4.0 |
| Grammaire malaise expliquée en français (≈ A1–B1) (`ms-grammar-fr`) | The lessons and Malay examples of `ms-grammar` explained in French, for French speakers; reviewed by French-speaking teachers of Malay, not yet by a person | CC BY-SA 4.0 |
| Grammatica malese spiegata in italiano (≈ A1–B1) (`ms-grammar-it`) | The lessons and Malay examples of `ms-grammar` explained in Italian, for Italian speakers; reviewed by Italian-speaking teachers of Malay, not yet by a person | CC BY-SA 4.0 |
| Gramática malaia explicada em português (≈ A1–B1) (`ms-grammar-pt`) | The lessons and Malay examples of `ms-grammar` explained in European Portuguese, for European Portuguese speakers; reviewed by European Portuguese-speaking teachers of Malay, not yet by a person | CC BY-SA 4.0 |
| 영어 문법 (한국어 설명, 영국 영어, ≈ A1–B2) (`en-grammar-ko`) | The lessons and English examples of `en-grammar-de` explained in Korean, for Korean speakers; reviewed by Korean-speaking teachers of English, not yet by a person | CC BY-SA 4.0 |
| Grammaire allemande expliquée en français (≈ A1–B2) (`de-grammar-fr`) | The lessons and German examples of `de-grammar-hr` explained in French, for French speakers; reviewed by French-speaking teachers of German, not yet by a person | CC BY-SA 4.0 |
| Gramática inglesa em português (inglês britânico, ≈ A1–B2) (`en-grammar-pt`) | The lessons and English examples of `en-grammar-de` explained in European Portuguese, for European Portuguese speakers; reviewed by European Portuguese-speaking teachers of English, not yet by a person | CC BY-SA 4.0 |
| Gramática alemã em português (≈ A1–B2) (`de-grammar-pt`) | The lessons and German examples of `de-grammar-hr` explained in European Portuguese, for European Portuguese speakers; reviewed by European Portuguese-speaking teachers of German, not yet by a person | CC BY-SA 4.0 |
| 德语语法（中文讲解，≈ A1–B2） (`de-grammar-zh`) | The lessons and German examples of `de-grammar-hr` explained in Chinese (Simplified), for Chinese speakers; reviewed by Chinese-speaking teachers of German, not yet by a person | CC BY-SA 4.0 |
| Грамматика английского языка на русском (британский вариант, ≈ A1–B2) (`en-grammar-ru`) | The lessons and English examples of `en-grammar-de` explained in Russian, for Russian speakers; reviewed by Russian-speaking teachers of English, not yet by a person | CC BY-SA 4.0 |
| Grammaire anglaise expliquée en français (anglais britannique, ≈ A1–B2) (`en-grammar-fr`) | The lessons and English examples of `en-grammar-de` explained in French, for French speakers; reviewed by French-speaking teachers of English, not yet by a person | CC BY-SA 4.0 |
| Grammatica inglese spiegata in italiano (inglese britannico, ≈ A1–B2) (`en-grammar-it`) | The lessons and English examples of `en-grammar-de` explained in Italian, for Italian speakers; reviewed by Italian-speaking teachers of English, not yet by a person | CC BY-SA 4.0 |
| ドイツ語文法（日本語で解説・≈ A1–B2） (`de-grammar-ja`) | The lessons and German examples of `de-grammar-hr` explained in Japanese, for Japanese speakers; reviewed by Japanese-speaking teachers of German, not yet by a person | CC BY-SA 4.0 |
| 독일어 문법 (한국어 설명, ≈ A1–B2) (`de-grammar-ko`) | The lessons and German examples of `de-grammar-hr` explained in Korean, for Korean speakers; reviewed by Korean-speaking teachers of German, not yet by a person | CC BY-SA 4.0 |
| European Portuguese theme decks (`pt-decks`) | Eight ready-made decks (survival words and phrases, numbers and time, family, food and drink and the café, Portugal and Brazil, forms of address, false friends for English and for German speakers), chosen for qinqin from the Wiktionary-based `pt-words`; their pronunciation and meanings come from the installed packs; reviewed by agents acting as native-speaker teachers and native German and English speakers, not yet by a person | CC BY-SA 4.0 |
| English course (≈ A1–B1) (`en-course`) | A beginner course for British English, for German and Croatian speakers: a sounds-and-spelling start, then ≈ A1–B1 units with reading texts and German and Croatian translations; the units' words come from `en-levels` on your server; reviewed by agents acting as teachers of British English, not yet by a person | CC BY-SA 4.0 |
| English theme decks (`en-decks`) | Ten ready-made decks (survival words and phrases, numbers and time, family and people, food and drink, home and town, everyday verbs, describing words in pairs, British and American words, false friends for German speakers, false friends for Croatian speakers), chosen for qinqin from the English dictionary; their pronunciation and meanings come from the installed English packs; reviewed by agents acting as teachers of British English, not yet by a person | CC BY-SA 4.0 |
| Malay theme decks (`ms-decks`) | Seven ready-made decks (survival words and phrases, numbers, days and time, family and forms of address, food and drink at the stall, Malaysian words that differ from Indonesian, words from English, counting words), chosen for qinqin from the Malay dictionaries; their meanings come from the installed `enwiktionary-ms-en` and `ms-en-ai` packs; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Korean course (Hangul to intermediate) (`ko-course`) | The course from the first letter of Hangul to the intermediate level: a start section that opens the Hangul trainer, then 20 beginner and 30 intermediate units, each with a reading text, titles, notes and translations in English and German; its words come from the installed `ko-levels`; written by an AI model; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Korean theme decks (`ko-decks`) | Eight ready-made decks (survival words and phrases, numbers and counters, family and forms of address, food and the restaurant, irregular verbs, particles, loanwords and Konglish, false friends for English and German speakers), chosen for qinqin from the Basic Korean Dictionary (`ko-words`) by entry key, so homographs stay apart; their pronunciation and meanings come from the installed krdict packs; drafted by an AI model, then reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Japanese grammar points (OpenJLPT) (`ja-grammar-openjlpt`) | OpenJLPT's grammar points: patterns, meanings, formation, notes and example sentences | CC BY-SA 4.0 (OpenJLPT contributors) |
| Chinese course (≈ HSK 1–4) (`zh-course`), Japanese course (≈ JLPT N5–N3) (`ja-course`) | The [courses](Courses): units, themes and reading texts written for qinqin | CC BY-SA 4.0 |
| Keigo and business Japanese (`ja-keigo`) | A [specialised course](Courses#the-overview) beside the Japanese course: keigo, then the office (phone, email, meetings, internal chat, 報連相 and seating order); notes, chosen words, dialogues and emails written for qinqin, its words looked up in JMdict; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Travel Japanese (`ja-travel`) | A [specialised course](Courses#the-overview) beside the Japanese course: travel (getting there, out and about, when things go wrong); notes, chosen words and dialogues written for qinqin, its words looked up in JMdict; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Travel Chinese (`zh-travel`) | A [specialised course](Courses#the-overview) beside the Chinese course: travel (getting there, out and about, when things go wrong); notes, chosen words and dialogues written for qinqin, its words looked up in CC-CEDICT; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Travel Spanish (Spain) (`es-travel`) | A [specialised course](Courses#the-overview) beside the Spanish course: travel (getting there, out and about, when things go wrong); notes, chosen words and dialogues written for qinqin, its words looked up in the installed Spanish dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| German for travellers (`de-travel`) | A [specialised course](Courses#the-overview) beside the German course: travel (getting there, out and about, when things go wrong); notes, chosen words and dialogues written for qinqin, its words looked up in the installed German dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Travel Korean (`ko-travel`) | A [specialised course](Courses#the-overview) beside the Korean course: travel (getting there, out and about, when things go wrong); notes, chosen words and dialogues written for qinqin, its words looked up in the installed Korean dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Travel Portuguese (Portugal) (`pt-travel`) | A [specialised course](Courses#the-overview) beside the Portuguese course: travel (getting there, out and about, when things go wrong); notes, chosen words and dialogues written for qinqin, its words looked up in the installed Portuguese dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Travel Russian (`ru-travel`) | A [specialised course](Courses#the-overview) beside the Russian course: travel (getting there, out and about, when things go wrong); notes, chosen words and dialogues written for qinqin, its words looked up in the installed Russian dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Travel Lithuanian (`lt-travel`) | A [specialised course](Courses#the-overview) beside the Lithuanian course: travel (getting there, out and about, when things go wrong); notes, chosen words and dialogues written for qinqin, its words looked up in the installed Lithuanian dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Malay for travellers (`ms-travel`) | A [specialised course](Courses#the-overview) beside the Malay course: travel (getting there, out and about, when things go wrong); notes, chosen words and dialogues written for qinqin, its words looked up in the installed Malay dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| French for travellers (France) (`fr-travel`) | A [specialised course](Courses#the-overview) beside the French course: travel (getting there, out and about, when things go wrong); notes, chosen words and dialogues written for qinqin, its words looked up in the installed French dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Italian for travellers (Italy) (`it-travel`) | A [specialised course](Courses#the-overview) beside the Italian course: travel (getting there, out and about, when things go wrong); notes, chosen words and dialogues written for qinqin, its words looked up in the installed Italian dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| English for travellers (`en-travel`) | A [specialised course](Courses#the-overview) beside the English course: travel (getting there, out and about, when things go wrong); notes, chosen words and dialogues written for qinqin, its words looked up in the installed English dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Japanese culture (`ja-culture`) | A [specialised course](Courses#the-overview) beside the Japanese course: culture (people, everyday life, the country); notes, chosen words and reading texts written for qinqin, its words looked up in JMdict; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Role language in Japanese fiction (`ja-yakuwarigo`) | A [specialised course](Courses#the-overview) beside the Japanese course: 役割語, how old professors, young ladies, samurai, tough guys and dialect characters talk in fiction, each beside the everyday form; notes, chosen words and invented reading texts written for qinqin, its words looked up in JMdict; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Kansai-ben (`ja-kansai`) | A [specialised course](Courses#the-overview) beside the Japanese course: 関西弁, the speech of Osaka, Kyoto and Kobe (sounds and pitch accent, や, へん, はる, everyday words, shop talk, boke and tsukkomi, Kyoto speech), every Kansai line with its standard form; notes, chosen words and invented reading texts written for qinqin, reviewed by agents acting as native-speaker teachers | CC BY-SA 4.0 |
| Japanese theme decks (`ja-decks`) | Two ready-made decks (Kansai-ben everyday words, Kyoto speech) of JMdict entries that JMdict tags as Kansai, Osaka or Kyoto dialect; the choice, titles and notes written for qinqin, the meanings from JMdict | CC BY-SA 4.0 |
| Number wordplay (`ja-goroawase`) | A [specialised course](Courses#the-overview) beside the Japanese course: 語呂合わせ, reading numbers as words (4649, days of the year, phone numbers, pager codes, history dates, maths mnemonics); notes, chosen words and reading texts written for qinqin, its words looked up in JMdict; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Chinese culture (`zh-culture`) | A [specialised course](Courses#the-overview) beside the Chinese course: culture (people, everyday life, the country); notes, chosen words and reading texts written for qinqin, its words looked up in CC-CEDICT; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Business Chinese (`zh-business`) | A [specialised course](Courses#the-overview) beside the Chinese course: meetings, emails, dinners and deals (meeting people, doing business, relationships); notes, chosen words and reading texts (emails, dialogues, forms) written for qinqin, its words looked up in CC-CEDICT; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Spanish culture (`es-culture`) | A [specialised course](Courses#the-overview) beside the Spanish course: culture (people, everyday life, the country); notes, chosen words and reading texts written for qinqin, its words looked up in the installed Spanish dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| German culture (`de-culture`) | A [specialised course](Courses#the-overview) beside the German course: culture (people, everyday life, the country); notes, chosen words and reading texts written for qinqin, its words looked up in the installed German dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| German for work and daily life (`de-work`) | A [specialised course](Courses#the-overview) beside the German course: jobs, offices and paperwork for living and working in Germany (finding work, at work, daily life and paperwork); notes, chosen words and reading texts (emails, dialogues, forms) written for qinqin, its words looked up in the installed German dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Korean culture (`ko-culture`) | A [specialised course](Courses#the-overview) beside the Korean course: culture (people, everyday life, the country); notes, chosen words and reading texts written for qinqin, its words looked up in the installed Korean dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Portuguese culture (`pt-culture`) | A [specialised course](Courses#the-overview) beside the Portuguese course: culture (people, everyday life, the country); notes, chosen words and reading texts written for qinqin, its words looked up in the installed Portuguese dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Portuguese forms of address and paperwork (`pt-paperwork`) | A [specialised course](Courses#the-overview) beside the Portuguese course: tu, você, o senhor, letters and the offices of everyday life in Portugal (addressing people, papers, living); notes, chosen words and reading texts (emails, dialogues, forms) written for qinqin, its words looked up in the installed Portuguese dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Russian culture (`ru-culture`) | A [specialised course](Courses#the-overview) beside the Russian course: culture (people, everyday life, the country); notes, chosen words and reading texts written for qinqin, its words looked up in the installed Russian dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Lithuanian culture (`lt-culture`) | A [specialised course](Courses#the-overview) beside the Lithuanian course: culture (people, everyday life, the country); notes, chosen words and reading texts written for qinqin, its words looked up in the installed Lithuanian dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Malaysian culture (`ms-culture`) | A [specialised course](Courses#the-overview) beside the Malay course: culture (people, everyday life, the country); notes, chosen words and reading texts written for qinqin, its words looked up in the installed Malay dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| French culture (`fr-culture`) | A [specialised course](Courses#the-overview) beside the French course: culture (people, everyday life, the country); notes, chosen words and reading texts written for qinqin, its words looked up in the installed French dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Italian culture (`it-culture`) | A [specialised course](Courses#the-overview) beside the Italian course: culture (people, everyday life, the country); notes, chosen words and reading texts written for qinqin, its words looked up in the installed Italian dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| British culture (`en-culture`) | A [specialised course](Courses#the-overview) beside the English course: culture (people, everyday life, the country); notes, chosen words and reading texts written for qinqin, its words looked up in the installed English dictionary; reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 |
| Historical character forms (`glyph-forms`) | Oracle bone, bronze, seal and clerical script drawings from Wikimedia Commons (see "Historical character forms" below) | Each drawing its own: public domain, CC0, CC BY or CC BY-SA 2.0–4.0, credited per drawing |
| Atkinson Hyperlegible (`atkinson-hyperlegible`), OpenDyslexic (`opendyslexic`) | The reading fonts for Latin text ([Appearance and themes](Appearance-and-themes)) | SIL Open Font License 1.1 |

UniDic's licence lets you use the accent data under the BSD 3-clause licence. NINJAL's download page also asks anyone who uses its dictionaries **for profit** to contact its Corpus Development Centre first; this is a request on their page, not a licence term. If you run a qinqin server commercially, read [UniDic's page](https://clrd.ninjal.ac.jp/unidic/) and contact them; if you only run it for yourself, a family, a class or a club, nothing more is needed.

The dictionary files are redistributed **unmodified** (except the gloss packs `jmdict-es`, `jmdict-de` and `handedict`, adapted as described below); the Jiten list is a conversion of the published file with unmodified ranks; the level lists are converted from pinned upstream files by `scripts/prepare-level-packs.mjs`, `scripts/prepare-standard-levels.mjs` and `scripts/prepare-kanken-levels.mjs` and, for HSK, from the official syllabus by `scripts/prepare-hsk-syllabus.mjs`.

**Generated by a tool, then published as remote packs (issue #133):** the example sentences on entry pages and in "Fill the gap" and "Build the sentence" cards. `server/tools/tatoeba` makes them from a pinned [Tatoeba](https://tatoeba.org) export; the packs of the 2026-11-21 export are remote packs (see "Example sentences (Tatoeba)" below) and ship and seed like the packs above.

| Pack | Provides | Licence |
|---|---|---|
| Tatoeba example sentences, Mandarin (`zh-sentences-tatoeba`) | Sentences with an English translation and generated pinyin, filed under CC-CEDICT words | CC BY 2.0 FR; some sentences CC0 1.0; readings CC BY-SA 4.0 (CC-CEDICT) |
| Tatoeba example sentences for single characters, Mandarin (`zh-sentences-tatoeba-chars`) | The pack above's sentences filed under the words written with one character (是, 我), so they get word salad and fill-the-gap cards | Same as above |
| Word example sentences (OpenJLPT, Tatoeba) (`ja-sentences-openjlpt`) | 13,714 Tatoeba sentences, up to two per JLPT word as OpenJLPT picked them (4 left out after review), each credited "Tatoeba #<id>" with a link to its page; OpenJLPT's furigana as the reading where it gives one (#373) | CC BY-SA 4.0 (OpenJLPT); the sentences CC BY 2.0 FR |
| Tatoeba example sentences, Japanese (`ja-sentences-tatoeba`) | Sentences (including the Tanaka corpus) with an English translation and, where certain, generated kana, filed under JMdict words | CC BY 2.0 FR; some sentences CC0 1.0; readings CC BY-SA 4.0 (JMdict, EDRDG) |

**Built into the image, not committed:**

- **Japanese stroke order** (`kanjivg-strokes`): KanjiVG, © Ulrich Apel, **CC BY-SA 3.0** (accepted by the project owner although it is below the usual CC BY-SA 4.0 floor). The pack widens KanjiVG's pen centre lines into outlines, so it is an adaptation and says it was changed; like every share-alike pack it is served as its own data pack and never built into the server program, the web app or the Android app. Built by `scripts/fetch-kanjivg-strokes.sh`.
- **Stroke-order data** (`hanzi-writer-strokes`): `hanzi-writer-data`, derived from the Make Me a Hanzi dataset, **Arphic Public License**; built by `scripts/prepare-strokes-pack.mjs` (into the image, or locally into the gitignored `plugins/data-strokes/`). It is a pack like the others: listed in the Sources page's stroke data section, and an administrator can uninstall it.
- **Kanji alive example-word audio** (`kanjialive-audio`): 10,156 Japanese clips, CC BY 4.0, fetched and checksum-checked at build time ([AI providers and offline OCR](Admin-AI-and-OCR#audio-in-the-image)).

- **Pictures for words** (`images-openmoji`, `images-mulberry`): [OpenMoji](https://openmoji.org) 17.0.0 black-outline emoji ("All emojis designed by OpenMoji – the open-source emoji and icon project. License: CC BY-SA 4.0") and [Mulberry Symbols](https://mulberrysymbols.org) 3.6.1 by Steve Lee (CC BY-SA 4.0), each its own pack with its own licence and credits; the word mappings use the Unicode CLDR emoji annotations (Unicode License v3) and English glosses. Built by `scripts/prepare-images-pack.mjs` from pinned releases; served by the server, never compiled into the binary or bundled in the web build, because share-alike reaches the pictures and their recoloured copies but not qinqin's AGPL code (`docs/sources.md`, "Pictures").
- **Starter words** (`server/internal/starter/sets/`): about 150 common, picturable words per language (146 Chinese, 145 Japanese, #275; 150 Russian, #724, each naming its `ru-words` entry by key, with an English and a German review gloss; 151 European Portuguese, #748, named by `pt-words` key the same way; 151 words of the Spanish of Spain, #207, named by `es-words` key; 158 Malay, #210, named by `enwiktionary-ms-en` key with an English review gloss; 153 Korean, #209, named by `ko-words` key, `krdict:<id>`, with an English and a German review gloss; 148 Lithuanian, #206, named by `lt-words` (or `lt-words-ai`) key with an English and a German review gloss; 161 German, named by their written form with an English and a Croatian review gloss; 163 British English, named by `en-words` key with an English, a German and a Croatian review gloss; 150 Italian,
named by `it-words` key with an English and a German review gloss; 150 French, named by `fr-words` key with an English and a German review gloss), chosen for this project and released under CC BY-SA 4.0 (credit "qinqin contributors, CC BY-SA 4.0"; the dictionary data and pictures they point at keep their own licences). Reviewed by agents acting as native-speaker teachers, not yet by a person (the files say `humanReviewed: false`; notes in `REVIEW.md` beside them); credited on the Sources page.
- **Graded readers** (`server/internal/library/sources/graded/texts/`, #231): 180 short texts (five a level, ≈ HSK 1–4, ≈ N5–N3, A1–B1 in German, Russian and European Portuguese, ≈ A1–B1 in Malay, Spanish, Lithuanian, French, Italian and English, and Beginner and Intermediate in Korean) and 35 longer stories in chapters (three each in Chinese, Japanese, German, Russian, European Portuguese, Spanish, Lithuanian, Malay, French, Italian and English, two in Korean) embedded in the server and offered in the Reader's Sources page; written for this project under CC BY-SA 4.0 (credit "qinqin contributors, CC BY-SA 4.0") and reviewed by agents acting as native-speaker teachers, not yet by a person (`REVIEW.md` beside them). Format and level rule: `docs/contracts/graded/README.md`; sources: `docs/sources.md` "Graded readers".
- **Topic labels** (`server/internal/topics/labels/`, #220): the themes of words (food, family, travel …) that courses fill their units by; written for this project and shared under CC BY-SA 4.0 (adapted in part from OpenMoji's groups, keyed to CC-CEDICT, JMdict, OpenRussian and English Wiktionary words; Chinese, Japanese, Russian, German, European Portuguese, Spanish, Malay, Lithuanian, British English, Italian and French). Suggested by an agent and reviewed by agents acting as native-speaker teachers (not yet by a person), or taken from the group of the word's OpenMoji picture. The **Korean** labels (#209) are the beginner and intermediate words of the Basic Korean Dictionary, topics mostly taken from the dictionary's own semantic categories through the project's table (`scripts/topics/ko-categories.tsv`) and the rest suggested by an agent; they are under the dictionary's licence, CC BY-SA 2.0 KR, and are **suggested labels, checked in samples by agents acting as Korean teachers, not yet by a person** (review state `suggested`; `scripts/topics/ko/REVIEW.md`). Format: `docs/contracts/topics/README.md`; sources: `docs/sources.md` "Topic labels".

**Credited on the Sources page as part of the app:** the stroke player `hanzi-writer`, the FSRS library `ts-fsrs`, the Reader's script converter `opencc-js` (MIT code with Apache-2.0 dictionary data; both licence texts ship as `/OPENCC-JS-LICENSE.TXT` and `/OPENCC-APACHE-2.0.TXT`), the interface font Figtree (SIL Open Font License 1.1, shipped unmodified with its licence text `/FIGTREE-OFL.TXT`, never loaded from another host), and the icon set. The Reader's PDF reading (#469) is **pdf.js** (Apache-2.0, `/PDFJS-LICENSE.TXT`) with the Adobe CMaps for Chinese and Japanese text (BSD-3-Clause, `/PDFJS-CMAPS-LICENSE.TXT`) and the JavaScript builds of its JBIG2 decoder from PDFium (BSD-3-Clause, `/PDFIUM-JBIG2-LICENSE.TXT`) and of OpenJPEG (BSD-2-Clause, `/OPENJPEG-LICENSE.TXT`, `/PDFJS-OPENJPEG-LICENSE.TXT`), all copied verbatim from the `pdfjs-dist` package; its WebAssembly builds, standard fonts (Foxit, Liberation), ICC profile and QuickJS are not shipped. pdf.js is loaded only when a PDF is opened, from its own folder of the build. Every data package a client downloads carries the licence texts of its packs ([Data packs on the server](Admin-data-packs#licence-texts-in-packages)).

## Remote packs (release assets)

The large packs built from upstream data (the dictionaries, the example sentences, the Jiten frequency list, the
pitch accents, the short meanings, the KanjiVG parts and the historical character forms) are not in git (#421): each is a zip on a `data-*` release of qinqin, one zip a
pack, so the repository does not grow with every data refresh or new language. Each zip holds the pack folder with
its `manifest.json`, its `LICENSE` and its `ATTRIBUTION.md`, so the licence travels with the data.
`plugins/data/remote-packs.tsv` pins every zip by its URL, size and SHA-256, and `make data` (that is,
`go run ./tools/datapacks fetch` from `server/`) downloads the missing or outdated ones into `plugins/data`, where
they are gitignored, and refuses any zip that does not match its pin. `make install`, `make test` and `make lint` run
it; a second run finds everything in place and downloads nothing. `qinqin seed` warns when a pinned pack is missing.

**The image** downloads and checks the same zips in its `data` stage, so a server that pulls it holds every pack and
seeds offline, as before.

Each line of the list also names the pack's study language (several comma-separated; `-` for a pack of no language,
such as the historical character forms) and the language of its meanings (`-` for English). `pack` writes both from
the manifest and `check` compares them. `go run ./tools/datapacks fetch --languages zh,ja --meanings de` downloads
only the packs of those study languages (English meanings, the packs of no language, and the dictionaries in the
meaning languages named); without `--languages` it downloads every pack.

### Choosing the languages of an image

`docker build --build-arg DATA_LANGUAGES=zh,ja --build-arg DATA_MEANINGS=de .` downloads only those languages'
remote packs in the `data` stage and sets `QINQIN_DATA_LANGUAGES` and `QINQIN_DATA_MEANINGS` in the image to the same
(they stand in for `QINQIN_SEED_LANGUAGES` and `QINQIN_SEED_MEANINGS` while those are empty),
so its first start installs exactly them without asking ([Deploying](Admin-deploying#the-auto-seed-on-the-first-start)).
The committed packs (level lists, grammar, courses) stay in the image for every language and take little room. Without
the arguments (the published image) the image holds every pack, and the first administrator picks the languages in
Setup.

**Without internet:** download the zips the list names on another machine and run
`go run ./tools/datapacks fetch --from <folder>` from `server/`. A server can also install one zip as it is with
**Upload a pack** in Server admin → Packs (the upload takes a zip with one pack folder inside).

### Refreshing a remote pack

1. Rebuild the pack into `plugins/data/<id>` with its tool (for example `go run ./tools/tatoeba build`).
2. From `server/`, with the Go that `server/go.mod` names (`GOTOOLCHAIN=go1.27.5` if yours is newer: the pins rely on
   that Go's compression), run `go run ./tools/datapacks pack --release data-YYYY-MM-DD <id>`. It writes
   `dist/data/<id>.zip` at the repository root (the same files always give the same bytes) and pins it in
   `remote-packs.tsv` under that release.
3. Upload the zip from the repository root: `gh release create data-YYYY-MM-DD --prerelease --latest=false
   --title "qinqin data data-YYYY-MM-DD" --notes "Data packs for qinqin (#421)" dist/data/<id>.zip` (or `gh release
   upload` to a release that exists), then commit the list. A pinned zip is never replaced: a rebuilt pack goes under
   a new tag (`data-YYYY-MM-DD.2` on the same day). When the list changes on `develop` or `main`, the `data-release`
   workflow checks every published zip against its pin and fails on a pin nobody uploaded. Without upload rights, push
   a throwaway branch that holds both the new list and the pack folder (added with `git add -f`) and start the workflow
   by hand on that branch (GitHub offers that once the workflow is on `main`, the default branch), before the pull request with the new list merges (its CI downloads the pinned zip): it
   rebuilds the missing zips there, checks them against their pins and uploads them. Delete that branch afterwards; it
   never merges.

`make data` replaces only a pack folder it unpacked itself and nobody changed since. A folder it did not unpack, a
local build pinned with `pack`, or a fetched pack changed afterwards is kept or refused with a message; `--force`
replaces it.

## The HSK lists

The official syllabus 《HSK 考试大纲》 (Syllabus for the Chinese Proficiency Test, published 2025-11, effective 2026-07) is issued by 中外语言交流合作中心 (CLEC) and distributed by Chinese Testing International (CTI) at [chinesetest.cn](https://www.chinesetest.cn). **No reuse licence is granted**: the site's [Legal Notice](https://www.chinesetest.cn/legal-notice) says its content is copyrighted by CTI or the content providers, requires the source to be indicated ("Source: www.chinesetest.cn"), and permits reproduction only as reasonable, good-faith quoting for informative public use; the PDF carries a copy-protection flag.

The HSK packs include only the word list and the list of characters to recognise, as plain lists with their levels (and the words' pinyin as lookup readings), and none of the syllabus's descriptions, task and topic lists, lists of characters to write or explanatory text. The Chinese grammar pack (`zh-grammar`), listed separately, uses the syllabus's grammar outline as a topic index only, with attribution; its lessons are qinqin's own and reproduce no syllabus text. The Sources page and the character map show the required source line. The inclusion is a decision of the project owner; **its legal status has not been verified** (no legal opinion). The PDF and any text extracted from it are never committed; `scripts/prepare-hsk-syllabus.mjs` converts its `pdftotext -tsv` output (steps in the script's header). The older community-compiled hsk30 packs that `prepare-level-packs.mjs --hsk` generates locally are superseded by the official lists.

## JLPT levels and vocabulary

The JLPT has published no official kanji or vocabulary list since 2010, so the levels are approximate and labelled that way. Both JLPT packs follow [Jonathan Waller's JLPT Resources](https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/), the community lists most learning tools use, which his site licenses under Creative Commons BY (credit his site; a link would be nice), read from [OpenJLPT](https://github.com/evanclan/OpenJLPT) (CC BY-SA 4.0, a cleaned-up copy linked to JMdict). The packs credit both and are CC BY-SA 4.0.

The bundled **JLPT words (approximate)** are labelled "≈ N5" … "≈ N1". About 7,100 words keep Waller's level; 43 reviewed overrides come first (counters such as 枚 and 回 at ≈ N5, 自信 at ≈ N3). About 630 basic textbook words (days of the week, food, places in town, family, basic verbs and adjectives; written for qinqin under CC BY-SA 4.0 and reviewed by teacher agents) have their ≈ N5 or ≈ N4 level set directly, even where Waller lists them elsewhere. The about 2,300 other words are qinqin's estimate: a level mainly from how often the word is used (the Jiten frequency rank, with the cuts fitted to agree with Waller's levels), one or two levels easier when JMdict marks it as a basic, common word, and at most one level harder for hard kanji; nothing estimated is easier than ≈ N4 except pronouns and conjunctions. Slang, rude and derogatory words, violence and fantasy vocabulary (あいつ, 殺す, 魔法) and about 650 words the reviewing teacher agents found too advanced for beginners are ≈ N3 or harder; grammar pieces, particles, counted amounts (十人), archaic words, noise and about 140 reviewed junk entries are left out. The words and readings are JMdict's. About 10,000 words in all; a word can be a level off. It badges words, offers level sessions and level decks, and groups the character map like any level list. The method and its checks: `docs/sources.md`; the generators read OpenJLPT from a clone kept outside the repository.

## Dictionaries in other meaning languages

Every bundled dictionary gives its meanings in English. A dictionary pack may state another **gloss language** (the manifest's `glossLanguage`, [Data pack format](Data-pack-format)): a Japanese–German or Japanese–Spanish JMdict (the full JMdict file carries German, Spanish and other glosses under the same EDRDG licence) or HanDeDict (Chinese–German, CC-CEDICT format, CC BY-SA 3.0). The app then shows it first to people whose interface language it is.

`server/tools/glosspacks` builds three such packs, each with its `LICENSE`, `ATTRIBUTION.md` and `REPORT.md` (the counts):

- `jmdict-es` and `jmdict-de` from the EDRDG's multilingual `JMdict.gz` (CC BY-SA 4.0): each entry with a Spanish (German) gloss, with only those glosses and the senses that keep one, everything else of the entry unchanged except what the importer would otherwise lose with the removed senses (the entry's parts of speech written out on a kept sense with none stated before it, and the `uk` tag kept on a gloss-less sense), so the pack imports exactly as the full file does; versioned by the JMdict creation date. Being an adaptation, the manifest notice and `ATTRIBUTION.md` say what was changed.
- `handedict` from HanDeDict (CC-CEDICT format): normalised to what the cedict importer reads, the lines it would reject left out and counted. The licence is read from the file's header, and the build fails unless it is a Creative Commons BY-SA licence (CC BY-SA 3.0 in the current export); the version is the header's date, else the download date.

They are pinned to the `data-2026-12-17` release. **Building them** (maintainers): run the `gloss-packs` workflow by hand (Actions → gloss-packs → Run workflow) or label a pull request `gloss-packs`; the EDRDG's server and HanDeDict's site are not reachable from every sandbox. It downloads `JMdict.gz` and the HanDeDict file named on its download page, shows that page's text (the licence) and each pack's `REPORT.md` and `ATTRIBUTION.md` in its summary, uploads the pack folders as the artifact `gloss-packs` and their zips as `gloss-packs-release`, and prints the `remote-packs.tsv` lines that pin the zips to a `data-<run date>` release. When HanDeDict fails (its page changed, or its header names another licence) the JMdict packs are still built and the summary says so. Read the summary, upload the zips and commit the pins as in [Refreshing a remote pack](#refreshing-a-remote-pack). Locally, from `server/`:

```sh
go run ./tools/glosspacks jmdict --src JMdict.gz --lang es --out ../plugins/data/jmdict-es
go run ./tools/glosspacks handedict --src handedict.u8.gz --version YYYY-MM-DD --out ../plugins/data/handedict
```

## German for Croatian speakers

German is a study language with Croatian or English meanings, built from open data plus AI-written Croatian meanings where the open data has none. `server/tools/germanpacks` writes six dictionary-side packs, the bundled level pack `de-levels` and the bundled rule table `de-lemma`:

- `dewiktionary-hr`: every German word German Wiktionary lists a Croatian translation for (kaikki.org's extract of the German edition, CC BY-SA 4.0), one sense per translated meaning (a slang or rude one with a Croatian note: žargon, nepristojno, vulgarno, pogrdno), with the article and plural of nouns as a reading (`das Haus, die Häuser`; a plural-only noun `die Leute`) and the IPA. A word whose noun entries differ in gender or plural gives each meaning its own entry's article line (Gehalt: `der Gehalt, die Gehalte` for the content, `das/der Gehalt, die Gehälter` for the salary; Bank: `die Bänke` for the bench, `die Banken` for the bank), and the plural's own line names the meaning of its entry. For the A1–B1 words, `server/tools/germanpacks/croatian-fixes.tsv` puts the everyday meaning first, adds it where the translations miss it (Fuß: stopalo, Glas: čaša) and writes standard Croatian for a misspelt or non-standard gloss (bioskop → kino); agents acting as teachers reviewed it (`REVIEW-meanings.md` beside it), and the build names any line that no longer matches. Irregular forms (ging, gegangen, Häuser, besser) that the rule table does not lead back to their word get a short Croatian entry of their own ("preterit glagola „gehen“ – ići").
- `enwiktionary-de-en`: German words with English meanings from English Wiktionary (kaikki.org's extract of German entries, CC BY-SA 4.0): Wiktionary's qualifiers kept in front ("(colloquial, mildly vulgar) great"), the article and plural of nouns and the IPA, as in `dewiktionary-hr`, and each verb's conjugation table from English Wiktionary's rows in `dewiktionary-hr`'s cells (present, simple past, perfect, Konjunktiv II, imperative, participle, auxiliary; the conjugation drill reads it, so German with English meanings needs no Croatian dictionary for it) (each meaning with its own entry's article line where the noun entries differ: `der See` the lake, `die See` the sea; the genders of the entry's head template, without the regional ones). A noun Wiktionary files as derived from another word (Lehrer "agent noun of lehren", Freundin "female equivalent of Freund", diminutives) is a word of its own with its article; a meaning that is an inflected form of another word takes none (Bilder "plural of Bild"). A word's parts of speech are ordered by weight (articles first, then an entry with more meanings, or a form of a word with more; participles after the word's own meanings: bekannt "known" before "past participle of bekennen"); obsolete, archaic, dialectal, dated, rare and nonstandard meanings go last. A form's own line names its word and that word's meaning ("first/third-person singular preterite of gehen – to go, to walk"), except for pronouns, whose line says it already ("dative of ich: me, to me"). `server/tools/germanpacks/english-first.tsv` moves a reviewed meaning first for frequent words whose extract order misleads (ja "yes", bitte "please", wie "how"; for the A1–B1 words also Messer "knife", weiß "white", Uhr "clock"); the build fails if a listed word or meaning is gone, so a new extract shows what to review again.
- `de-forms` (type `lemma-forms`, `server/tools/germanpacks forms`, from the same extract): the form index that leads an inflected form to its word, so the Reader and the lookup read *war* as *sein*, *Pläne* as *Plan*, *besser* as *gut* and *mir* as *ich*, and the Reader's known share counts them as the word (an intermediate learner's text was full of "new" words that were forms of words they knew). Its rows are every single-word form of English Wiktionary's conjugation, declension and comparison tables and of its pages of inflected forms, one row per person and case (*muss*: present 1st person singular, present 3rd person singular), with the shared grammemes (`pret`, `subj`, `1per`, `datv`, `plur`...; Konjunktiv II is `pret,subj`). Phrases (*fängt an*, *am besten*), old, dialect and colloquial forms, a form with its article, a personal pronoun table's whole paradigm and a gender alone (the gerund *Essen*) are left out.
- `de-frequency`: Hermit Dave's FrequencyWords list for German (OpenSubtitles 2018, CC BY-SA 4.0), each form's count added to the words it is a form of, so starter decks and lookups have an order. The list writes every word in lower case, so a word that is also a capitalised noun (abendessen, klasse, ansage) shares its count with the noun by how Wiktionary's example sentences write it inside a sentence (Abendessen gets most, das Es nothing).
- `de-sentences-tatoeba-hr` and `de-sentences-tatoeba-en`: Tatoeba's German sentences with a Croatian or an English translation (CC BY 2.0 FR), at most five per word, shortest first, each with its owners. Each states its translation language (`glossLanguage`), so a server gets the one of its meaning language and an English learner never sees Croatian translations.
- `de-hr-ai`: Croatian meanings for the most frequent words that have no Croatian translation on Wiktionary, written by an AI model from Wiktionary's German definitions. Its notice says they are AI-written and not checked one by one (`croatian-fixes.tsv` corrects the first meaning of A1–B1 words here too); it carries Wiktionary's licence. The AI's answers are committed as `server/tools/germanpacks/ai-glosses.jsonl.gz`, and the workflow builds the pack from them.
- `de-levels` (committed): estimated A1–B2 word levels ("not the official Goethe-Institut levels"), 5,017 words placed by agents acting as native-speaker teachers of German, each level in `de-frequency` order; CC BY-SA 4.0. A German workspace gets the level decks ≈ A1 to ≈ B2 under Ready-made decks. Rebuild it after changing `server/tools/germanpacks/levels-placements.tsv` (with the remote packs from `make data`; remove `../plugins/data/de-levels` first): `go run ./tools/germanpacks levels --frequency ../plugins/data/de-frequency --dict ../plugins/data/dewiktionary-hr --dict ../plugins/data/de-hr-ai --version YYYY-MM-DD --out ../plugins/data`.
- `de-lemma` (committed): suffix rules for regular German inflection (Kindern, machte, sammelst), CC BY-SA 4.0.

**Building them** (maintainers): label a pull request `german-packs` (or run the `german-packs` workflow by hand once it is on the default branch). It downloads the extract named on `https://kaikki.org/dewiktionary/Deutsch/`, English Wiktionary's German extract (`https://kaikki.org/dictionary/German/kaikki.org-dictionary-German.jsonl.gz`), the FrequencyWords list and Tatoeba's per-language exports, records each file's URL, size and SHA-256 in its summary with the build report, builds `de-hr-ai` from the committed answers, uploads the packs as `german-packs`, `gaps.tsv` as `german-packs-gaps` and the zips as `german-packs-release`, and prints the `remote-packs.tsv` lines that pin them. To add AI meanings for new gaps (after a new extract), give the AI the lines of `gaps.tsv` that `ai-glosses.jsonl.gz` has no answer for, add its answers to that file (sorted by word), and check the result locally, from `server/`:

```sh
go run ./tools/germanpacks aipack --gaps gaps.tsv --glosses tools/germanpacks/ai-glosses.jsonl.gz --version YYYY-MM-DD --out /tmp/de-hr-ai
```

`ai-glosses.jsonl.gz` holds one `{"word": "machen", "senses": [["raditi", "činiti"], ["praviti"]]}` per line, the senses in the order of the German meanings `gaps.tsv` lists. Its last column, `articles`, gives each meaning's article line where a word's noun entries differ (empty otherwise), so the AI pack's lines keep them. A meaning Wiktionary marks as colloquial, slang, humorous, vulgar or derogatory comes with its Croatian register note in square brackets (`5) [žargon, pogrdno] uncool`); the answer then writes the note after the Croatian word (`bezveze (žargon, pogrdno)`). A word with an answer stays in `gaps.tsv` even when a new frequency list ranks it past the first 20,000 (`build --answered`, which the workflow passes), so a new build never drops an AI meaning it had.

## Malay

Malay (`ms`) is a study language with English meanings: Standard Malay of Malaysia in Latin (Rumi) script, kept apart from Indonesian (Tatoeba's Indonesian sentences are never read, and Wiktionary's Indonesian-only meanings keep their "(Indonesia)" label). Open Malay dictionary data is thinner than for the other languages, so an AI fills the gaps of the most frequent words. `server/tools/malaypacks` writes:

- `enwiktionary-ms-en`: English Wiktionary's Malay words with their English meanings and IPA (kaikki.org's extract, CC BY-SA 4.0); Jawi spellings are left out, and a form or spelling page points to its word ("passive of makan – to eat"). For 372 frequent words whose first Wiktionary meaning is not the everyday one, a reviewed list (`sense-first.tsv`, `REVIEW-senses.md`) puts the everyday meaning first (buku: book before "a lumpy joint"; perlu: "to need to" before "important"). A meaning Wiktionary groups under a heading keeps the heading in front ("What: used as an interrogative pronoun"), obsolete, archaic and dated meanings are left out of a word that has an everyday one, and IPA without a stress mark gets Malay's (the last syllable but one, or the last when that one has a schwa: /səˈlamat ˈpaɡi/).
- `ms-forms`: the form index that leads an affixed or doubled word to its root (mengatakan, dimakan, rumahnya, buku-buku), from Wiktionary's forms and qinqin's affix rules (meN-, di-, ber-, ter-, peN-, ke-...-an, -kan, -i, -an, -nya, -lah, doubling). The server's rule tables only rewrite suffixes, so the rules run at build time over the frequency list's and the sentences' words, each led to the nearest word the dictionaries have (memberikan to memberi). A passive (di-), an active (meN-) and a doubled noun are named as such in a lookup.
- `ms-frequency`: FrequencyWords' Malay list (OpenSubtitles 2018, CC BY-SA 4.0, pinned in `server/tools/malaypacks/pin.json`), each word's count added to the word it is or comes from; Indonesian-only words take none.
- `ms-en-ai`: English meanings for the frequent words no dictionary has, written by an AI model with the root's meaning and Wordnet Bahasa's English words as hints, then reviewed by agents acting as Malay teachers. The answers are committed as `server/tools/malaypacks/ai-glosses.jsonl.gz` (`{"word", "pos", "senses": [...]}`, or `{"word", "skip": true, "why"}` for a name, an English word or a plain clitic form), and the workflow builds the pack from them.
- `ms-sentences-tatoeba-en` (`go run ./tools/tatoeba malay`): Tatoeba's Standard Malay sentences with English translations, filed through `ms-forms`.
- `ms-levels` (`go run ./tools/malaypacks levels`, committed in `plugins/data/ms-levels`, built against the pinned `ms-frequency`): estimated A1–B2 word levels ("not an official list"; no official Malay CEFR word list exists), about 5,800 words placed by agents acting as teachers of Malay (`server/tools/malaypacks/levels-placements.tsv`, method in `REVIEW-levels.md`), each level in `ms-frequency` order; CC BY-SA 4.0. A Malay workspace gets the level decks ≈ A1 to ≈ B2 under Ready-made decks.
- `ms-decks` (project, `decks`, #210; committed in `plugins/data/ms-decks`, CC BY-SA 4.0): seven theme decks under Ready-made decks (survival words and phrases, numbers, days and time, family and forms of address, food and drink at the stall, Malaysian words that differ from Indonesian, words from English, counting words), titled and explained in English and Malay, each word a dictionary key; reviewed by agents acting as native-speaker teachers, not yet by a person (`REVIEW.md`). `go run ./tools/malaypacks decks` fails on a deck word no dictionary pack has, and the workflow runs it on every build.
- `ms-grammar` (project, `grammar`, #210; committed in `plugins/data/ms-grammar`, CC BY-SA 4.0): 82 [grammar lessons](Grammar-lessons) explained in English, six sounds-and-spelling lessons then ≈ A1–B1, built from `authored/` by `node scripts/build-grammar-pack.mjs --pack ms`; reviewed by agents acting as native-speaker teachers in three rounds, not yet by a person (`REVIEW.md`).
- `ms-course` (project, `course`, #210; committed in `plugins/data/ms-course`, CC BY-SA 4.0): the Malay [course](Courses) ≈ A1–B1 with a sounds-and-spelling start and 37 reading texts in English; it names no words (the server fills the units from `ms-levels`) and leaves out 98 (`skip`); reviewed by agents acting as native-speaker teachers in three rounds, not yet by a person (`REVIEW.md`).

**Building them** (maintainers): label a pull request `malay-packs` (or run the `malay-packs` workflow by hand once it is on the default branch). It reads English Wiktionary's licence page, downloads the extract named on `https://kaikki.org/dictionary/Malay/`, the pinned FrequencyWords list, Wordnet Bahasa and WordNet 3.0 (hints only) and Tatoeba's exports, records each file's URL, size and SHA-256 in its summary with the report, uploads the packs as `malay-packs`, `gaps.tsv` and the reports as `malay-packs-report` and the zips as `malay-packs-release`, and prints the `remote-packs.tsv` lines that pin them. Locally, from `server/`, with the inputs downloaded:

```sh
go run ./tools/malaypacks build --extract kaikki.org-dictionary-Malay.jsonl --freq ms_full.txt --version test --out /tmp/ms \
  --wordnet wn-data-zsm.tab --wordnet-en wordnet --answered tools/malaypacks/ai-glosses.jsonl.gz
go run ./tools/malaypacks aipack --gaps /tmp/ms/gaps.tsv --glosses tools/malaypacks/ai-glosses.jsonl.gz --version test --out /tmp/ms/ms-en-ai
go run ./tools/malaypacks levels --frequency /tmp/ms/ms-frequency --dict /tmp/ms/enwiktionary-ms-en --dict /tmp/ms/ms-en-ai --version YYYY-MM-DD --out ../plugins/data
go run ./tools/malaypacks decks --dict /tmp/ms/enwiktionary-ms-en --dict /tmp/ms/ms-en-ai
```

## Russian

Russian is a study language with English or German meanings (#705). Every dictionary pack covers one language pair, and
what every pair shares lives in a language-only pack that no meaning pack repeats. `server/tools/russianpacks` builds,
from OpenRussian's published export (`github.com/Badestrand/russian-dictionary` at the commit `server/tools/russianpacks/pin.json`
names, CC BY-SA 4.0):

- `ru-words` (language-only, no meanings): every word with its stressed form as its reading (`молоко́`, U+0301 after
  the stressed vowel; ё never marked), its part of speech and grammar (gender, animacy, aspect and partner, singular
  or plural only, indeclinable) and its declension, conjugation and comparison tables
  ([inflection contract](https://github.com/Elaktrato/qinqin/blob/develop/docs/contracts/inflection/README.md)).
- `openrussian-en` and `openrussian-de`: the export's English and German meanings, one pack per language pair
  (`glosses-json` with `senses`), keyed to the `ru-words` entries. Install `ru-words` first (`qinqin seed` orders them).
- `ru-frequency` (language-only, #715): Hermit Dave's FrequencyWords list for Russian (OpenSubtitles 2018, CC BY-SA
  4.0, at the commit `server/tools/russianpacks/frequency-pin.json` names), each listed form's count added to the
  `ru-words` and `ru-words-wiktionary` words it is a form of (their headwords and table forms). It gives a Russian workspace the Top
  500/1000/2000 starter decks. A form of several words counts for the established ones (by the counts of the forms
  that are theirs alone), and a form written with е for ё counts for its ё word only when that is its one known ё
  spelling. `frequency-stoplist.tsv` keeps names, мат and words that only borrowed another word's count out, and
  `homograph-order.tsv` says which word of one written form a deck card shows (стать the verb, not the noun); both
  come from the teacher review in `REVIEW.md`.
- `ru-levels` (language-only, `levels`, #718): **OpenRussian levels (not official ТРКИ levels)**, OpenRussian's own
  A1–C2 word levels from its database, exported by the owner and kept as the asset `words-levels.csv` of the
  `data-2026-12-21` pre-release (its URL, size and SHA-256 in `server/tools/russianpacks/levels-pin.json`). Each level
  word is a `ru-words` word, matched by its stressed form. It gives a Russian workspace the A1–C2 level decks under
  Ready-made decks, and a course can fill from it. `levels-overrides.tsv` holds the teacher review's placements (basic
  words such as быть, кни́га, молоко́ moved down, rare ones up), from `REVIEW.md`.
- `ru-decks` (project, `decks`, #726; committed in `plugins/data/ru-decks`, CC BY-SA 4.0): eight theme decks under
  Ready-made decks (survival words, numbers, family, food and drink, verbs of motion, 100 common aspect pairs, false
  friends for German and for English speakers), each word a `ru-words` key. `go run ./tools/russianpacks decks` writes
  its `decks.json` from the reviewed `theme-decks.json`, and the `russian-packs` workflow checks every key against the
  `ru-words` it builds. The meanings these words show were corrected in `gloss-overrides.tsv` (`REVIEW.md` of the pack).
  Unlike `ru-levels`, the decks give words no level badge.
- `ru-forms` (language-only, `lemma-forms`, #716): the form index the Reader, lookups, the add-on and segmentation read
  to lead an inflected word to its lemma (книгами → книга, пошла → пойти, лучше → хороший; стали → сталь and стать):
  every form of the `ru-words` and `ru-words-wiktionary` tables, and OpenCorpora's dictionary (CC BY-SA 3.0, as the PyPI package `pymorphy3-dicts-ru` compiled it, since opencorpora.org no longer serves it: its finite
  verb forms, participles and gerunds filed under the infinitive, its short forms and comparatives under the
  adjective) when the package's README reads CC BY-SA 3.0 for the data. The pack is CC BY-SA 4.0 and carries both legal
  codes (`docs/sources.md`, "Russian", ruling R0.2). Without it Russian is not looked up at all.

The meaning corrections of the teacher review (#778) are in `server/tools/russianpacks/gloss-overrides.tsv`: lines that
remove, replace, add or label a gloss or a sense (a vulgar, slang or derogatory meaning is labelled and never first), or move a sense first, per pack and word. The stress corrections of the teacher review are in `server/tools/russianpacks/stress-overrides.tsv` its part-of-speech corrections in `pos-overrides.tsv` and its aspect partners in `aspect-overrides.tsv` beside it, with the review in
`REVIEW.md` beside it; the export's text is never edited by hand.

Given kaikki.org's extracts of English and German Wiktionary (CC BY-SA 4.0), the same build fills in what the export
lacks (#717):

- the stress of the export's words that have none, where Wiktionary's lemmas of that spelling give one stress (English
  first; left unmarked when the two Wiktionaries disagree); every word filled in is listed in `stress-filled.tsv`, and
  `ru-words` then credits Wiktionary;
- `ru-words-wiktionary` (language-only): the Wiktionary words `ru-words` lacks, homographs included (атла́с next to
  а́тлас), with their stress, grammar and tables (no names, no inflected forms);
- `enwiktionary-ru-en` and `dewiktionary-ru-de`: Wiktionary's meanings for the words with none in that language in the
  export, one pack per language pair, never repeating a meaning the export gives;
- `gaps.tsv`: the frequent words (the first 2,000 of each export file) still without a meaning in a language, and
  the lines the next teacher review reads.

A teacher reads the first build's whole `stress-filled.tsv` before its packs are pinned, and later builds' changed
lines (`server/tools/russianpacks/REVIEW.md`, round 4).

The example sentences come from Tatoeba (#720), one pack per translation language: `ru-sentences-tatoeba-en` (English
translations) and `ru-sentences-tatoeba-de` (German, `"glossLanguage": "de"`, so it comes only with German meanings).
`server/tools/tatoeba russian` keeps Tatoeba's Russian sentences of 4 to 200 characters with a translation in the pack's
language, with the filter of the Chinese and Japanese packs (`server/tools/tatoeba/rules.json`: no orphans, flagged,
negatively reviewed, vulgar or offensive sentences, no near duplicates) and only sentences whose every word the form
index knows. It files each sentence under the `ru-words` entries its words are forms of (through `ru-forms`, by the
entry key), at most five a word, shortest first; a word that could be a form of several words (стали), of homographs
(замок) or a name (Том) is not filed. The sentences the teacher review left out are in
`server/tools/tatoeba/skip-ru.tsv` (`REVIEW-ru.md` beside it). The packs keep Tatoeba's CC BY 2.0 FR and show each
sentence's owner.

**Building them** (maintainers): label a pull request `russian-packs` (or run the `russian-packs` workflow by hand
once it is on the default branch). It clones the export at the pinned commit (the build checks every file's SHA-256
against the pin and the licence text), downloads the two Wiktionary extracts (it reads both Wiktionaries' licence pages
and stops unless they name CC BY-SA) and the FrequencyWords list at its pinned commit (checked against its size and
SHA-256) and OpenRussian's levels export (the pinned release asset; without it `ru-levels` is left out with a
warning), builds the six packs, downloads OpenCorpora's dictionary (the `pymorphy3-dicts-ru` archive pinned in
`server/tools/russianpacks/opencorpora-pin.json`, checked against its size and SHA-256) and the CC BY-SA 3.0 legal code
and builds `ru-forms` (the dictionary's size, SHA-256 and revision and the licence statement go into the summary, the
report and the pack's `ATTRIBUTION.md`), `ru-frequency` and `ru-levels`, then downloads Tatoeba's Russian, English and German
sentences, their links and the export's tags, user languages and reviews with Tatoeba's downloads page and terms of use
(it stops unless the downloads page states CC BY 2.0 FR) and builds the two sentence packs. It writes the build reports,
the extracts' URLs and SHA-256 and the `remote-packs.tsv` lines (language `ru`; gloss `-` for `ru-words`,
`ru-words-wiktionary`, `ru-forms`, `ru-frequency`, `ru-levels`, `openrussian-en`, `enwiktionary-ru-en` and `ru-sentences-tatoeba-en`,
`de` for `openrussian-de`, `dewiktionary-ru-de` and `ru-sentences-tatoeba-de`) into its summary, and uploads the pack
folders as `russian-packs`, the report with `gaps.tsv`, `stress-filled.tsv`, `report-ru.txt`, `review-ru.tsv` and the
licence texts as `russian-packs-report`, and the zips as `russian-packs-release`. Before the sentence packs are pinned,
the teacher review reads `review-ru.tsv` (also in the job log) and its removals go into `skip-ru.tsv`; the next run then
builds the packs to pin (`server/tools/tatoeba/REVIEW-ru.md`). Upload the zips to the
`data-<run date>` pre-release and commit the pins as in [Refreshing a remote pack](#refreshing-a-remote-pack). Locally,
from `server/` (with a clone at the pinned commit):

```sh
go run ./tools/russianpacks build --openrussian <clone> --version openrussian@50e210c --out /tmp/ru-packs \
  --enwiktionary kaikki.org-dictionary-Russian.jsonl --dewiktionary kaikki.org-dictionary-Russisch.jsonl
go run ./tools/russianpacks forms --words /tmp/ru-packs/ru-words --words /tmp/ru-packs/ru-words-wiktionary \
  --version openrussian@50e210c --out /tmp/ru-packs \
  --opencorpora pymorphy3-dicts-ru-2.4.417150.4580142.tar.gz --by-sa-3 by-sa-3.0-legalcode.txt
go run ./tools/russianpacks frequency --words /tmp/ru-packs/ru-words --words /tmp/ru-packs/ru-words-wiktionary \
  --list ru_full.txt --version FrequencyWords@525f9b5 --out /tmp/ru-packs
curl -fLO https://github.com/Elaktrato/qinqin/releases/download/data-2026-12-21/words-levels.csv
go run ./tools/russianpacks levels --words /tmp/ru-packs/ru-words --words /tmp/ru-packs/ru-words-wiktionary \
  --openrussian-words words-levels.csv --version openrussian-levels@2026-12-21 --out /tmp/ru-packs
```

and the sentence packs, from the files the workflow downloads:

```sh
go run ./tools/tatoeba russian --sentences rus_sentences_detailed.tsv.bz2 --sentences eng_sentences_detailed.tsv.bz2 \
  --sentences deu_sentences_detailed.tsv.bz2 --cc0 rus_sentences_CC0.tsv.bz2 --links rus-eng_links.tsv.bz2 \
  --links rus-deu_links.tsv.bz2 --tags tags.csv --user-languages user_languages.csv --reviews users_sentences.csv \
  --forms /tmp/ru-packs/ru-forms --words /tmp/ru-packs/ru-words --words /tmp/ru-packs/ru-words-wiktionary \
  --licence-page downloads.html --export-date <download day> --version tatoeba@<download day> \
  --out /tmp/ru-packs --reports /tmp/ru-report
```

Without `--enwiktionary` and `--dewiktionary` it builds the three OpenRussian packs alone (then `forms` takes
`ru-words` only); without the `--opencorpora` flags `forms` writes the word packs' forms alone. Read
`REPORT-forms.md` before pinning: the OpenCorpora section quotes the licence statement it read and says when
OpenCorpora was left out.

**What comes with the server.** The Russian content written or chosen for qinqin is committed and installed with the
other bundled packs, each reviewed by agents acting as native Russian teachers (not yet by a person, `humanReviewed`
false, notes in the `REVIEW.md` beside it): the course `ru-course` ([Courses](Courses), CC BY-SA 4.0), the grammar
lessons `ru-grammar` and `ru-grammar-de` and the theme decks `ru-decks` (the table above), the 150 Starter words
(`server/internal/starter/sets/starter-ru.json`), the drills' pairs and frames (`docs/sources.md`, "Practice: the
Russian grammar drills") and the Cyrillic trainer's letters, words and reading rules
(`apps/web/src/lib/features/scripts/data/cyrillic.json`, CC BY-SA 4.0, [Scripts](Scripts-trainer#data-and-licence)).
Russian text is set in three committed font packs under the SIL Open Font License 1.1, the authors' files compressed
to WOFF2 with nothing else changed: PT Sans (`pt-sans`, study text), PT Serif (`pt-serif`, the Reader's Serif and the
trainer's italics) and Marck Script (`marck-script`, the trainer's handwritten letters) (`docs/sources.md`, "Cyrillic
fonts"). The words all of these use come from the remote packs above.

**Publishing.** The remote Russian packs (`ru-words`, `ru-words-wiktionary`, `ru-forms`, `ru-frequency`, `ru-levels`,
the four meaning packs and the two sentence packs) reach a server only once their zips are uploaded to a `data-*`
pre-release and their lines are committed to `plugins/data/remote-packs.tsv`; until then `make data` and the image
fetch none of them, and an administrator who wants Russian builds them with the workflow or the commands above and
installs them (an upload in Server admin → Packs, or `qinqin seed --packs <folder>`).

## Portuguese

European Portuguese (Portugal) is a study language with English or German meanings (#732), with the same rules as
Russian: one language pair per dictionary pack, the shared data in a language-only pack. `server/tools/portuguesepacks`
builds, from kaikki.org's extracts of English Wiktionary and German Wiktionary (CC BY-SA 4.0):

- `pt-words` (language-only, no meanings): every word with its European (AO1990) headword, the IPA of Portugal as its
  reading (type `ipa`), its part of speech and grammar (gender, plural and feminine forms) and its conjugation tables
  ([inflection contract](https://github.com/Elaktrato/qinqin/blob/develop/docs/contracts/inflection/README.md)), and
  the attrs `variety` (`PT` Portugal only, `BR` Brazil only, `pre1990` a spelling from before the 1990 agreement) and
  `spelling` (the pt-PT headword of a Brazilian or older spelling: *econômico* and *acção* lead to *económico* and
  *ação*).
- `enwiktionary-pt-en` and `dewiktionary-pt-de`: the English and German meanings, one pack per language pair
  (`glosses-json` with `senses`), keyed to the `pt-words` entries; Portugal's and common senses first, Brazil-only ones
  last with their label. Install `pt-words` first.
- `pt-forms` (language-only, type `lemma-forms`, #741): the form index that leads a conjugated verb, a plural, a
  feminine, a diminutive to its word (*fui*: *ir* and *ser*; *minha*: *meu*) and a contraction to its parts (*do*: *de*,
  *o*), from pt-words' tables and English Wiktionary's pages of inflected forms; a rare verb's forms that are a common
  word of another part of speech (*aquela* of *aquelar*, judged by the FrequencyWords list pt-frequency is built from)
  and the tables of obsolete forms of another word (*far*) are left out
  ([lemma contract](https://github.com/Elaktrato/qinqin/blob/develop/docs/contracts/lemma/README.md), "Portuguese
  grammemes").

With `pt-forms` and the bundled clitic rules (`pt-lemma`, CC BY-SA 4.0, written for qinqin and installed with the server),
the Reader, lookups, the browser add-on and segmentation lead a verb with its pronouns joined by hyphens to the verb
and name the pronoun (*chama-se*: *chamar* and *se*; *dar-lhe-ei*: *dar* and *lhe*).

The teacher review's fixes of variety labels and spelling links are in
`server/tools/portuguesepacks/variety-overrides.tsv`, and of meanings (a label, a meaning added, moved or removed) in
`gloss-overrides.tsv`, of the IPA of Portugal where Wiktionary's is not Portugal's in `ipa-overrides.tsv` (*camião*,
*amanhã*, *equipa*, *dezassete*), and of a noun's gender and plural where Wiktionary's head gives others in
`grammar-overrides.tsv` (*wok*, *cookie*, *cover*), with the review in `REVIEW.md` beside them; the extracts are never edited by hand. A
noun's gender is the one its head gives for Portugal (*mapa* is masculine: Wiktionary's "m or (obsolete) f"). A sense that
English Wiktionary splits into sub-senses keeps its own meaning before them (*médico* "doctor, physician", then
"consulting room").

German Wiktionary has far fewer Portuguese entries than English Wiktionary, so a word with no meaning in a pair takes
the German (English) words whose translation table lists it (#742): *Frühstück* → Portugiesisch: *pequeno-almoço*
gives *pequeno-almoço* "(Portugal) Frühstück". Only a word with no meaning of its own is filled, only the one entry of
the same written form and part of speech; of two homographs, the one whose English meanings name an English word of
the German table's sense (*U-Bahn*: subway gives *metro* "subway", not *metro* "metre"), else none. The same English
words move a German Wiktionary page joined to the wrong homograph (*meia* "die Socke" to *meia* "sock"). Labels in front describe the Portuguese word (the
table's Brazil/Portugal qualifier, and vulgär, abwertend, beleidigend or diskriminierend from the word's meanings in
the other language); brackets behind describe the German word ("Bank (Geldinstitut)", "(österreichisch)"), and a German
word with other senses needs one, unless the line names the first sense of a word with one entry: that one is always
the bare word (*Tisch* for *mesa*, *Zug* for *comboio*). At most five
per word, rude ones last. The rules are the teacher review's (`server/tools/portuguesepacks/REVIEW.md`, "P4"); the
check words of `fill-checks.tsv` (false friends such as *constipação*, *propina*) must get their meaning of Portugal
first. The meaning packs' `ATTRIBUTION.md` count them as "from the German word's translations", and the build's
`filled.tsv` lists every filled word and, by reason, what was held back, dropped or should be read.

**Building them** (maintainers): label a pull request `portuguese-packs` (or run the `portuguese-packs` workflow by
hand once it is on the default branch). It downloads both extracts named on `https://kaikki.org/dictionary/Portuguese/`
and `https://kaikki.org/dewiktionary/Portugiesisch/`, and for the fill-in the extracts of German Wiktionary's German
entries (`https://kaikki.org/dewiktionary/Deutsch/`) and English Wiktionary's English entries
(`https://kaikki.org/dictionary/English/`, gigabytes) and the pinned FrequencyWords list (below; `pt-forms` reads it
to leave out rare verbs' forms that are another word's), records each file's URL, size and SHA-256 and kaikki.org's text
about the data in its summary (and stops when that text names no CC BY-SA licence), builds the four packs (and,
from them, `pt-frequency` and `pt-levels`, below), writes the
build report and the `remote-packs.tsv` lines (language `pt`; gloss `-` for `pt-words`, `enwiktionary-pt-en` and
`pt-forms`, `de` for `dewiktionary-pt-de`; the sentence packs below) into its summary, and uploads the pack folders as `portuguese-packs`, the report and the
teachers' `review-sample.tsv`, `filled.tsv`, `REPORT-coverage.md` (how many of the 5,000 most frequent European Portuguese
words have a meaning in each pair, before and after the fill-in) and `gaps.tsv` (those that have none) as
`portuguese-packs-report` (the review sample, `filled.tsv` and `gaps.tsv` are also printed into the job log, gzipped and
base64-encoded, between marker lines) and the zips as `portuguese-packs-release`. Upload the zips to
the `data-<run date>` pre-release and commit the pins as in [Refreshing a remote pack](#refreshing-a-remote-pack).
Locally, from `server/`:

```sh
go run ./tools/portuguesepacks build --enwikt kaikki.org-dictionary-Portuguese.jsonl.gz --dewikt kaikki.org-dictionary-Portugiesisch.jsonl.gz --version kaikki-YYYY-MM-DD --out /tmp/pt-packs \
  --dewikt-de kaikki.org-dictionary-Deutsch.jsonl.gz --enwikt-en kaikki.org-dictionary-English.jsonl.gz \
  --frequency-list /tmp/pt_full.txt   # the pinned FrequencyWords list (below); optional
# after ptfrequency has written /tmp/pt-packs/pt-frequency:
go run ./tools/portuguesepacks coverage --packs /tmp/pt-packs --filled /tmp/pt-packs/filled.tsv
```

`server/tools/ptfrequency` (#737) builds one more, from FrequencyWords:

- `pt-frequency` (language-only, CC BY-SA 4.0): the frequency ranks of the `pt-words` words, from Hermit Dave's
  FrequencyWords list for Portuguese (OpenSubtitles 2018, European; the commit, size and SHA-256 are in
  `server/tools/ptfrequency/pin.json`). Each listed form's count goes to every word it is a form of; a spelling from
  before 1990 counts for today's word, a verb with clitic pronouns (deixa-me, dar-lhe-ei) for the verb the bundled
  clitic rules (`pt-lemma`) read in it, and with `--forms` every form of the `pt-forms` index counts too (#741). An entry
  that is only a form of another word (#743: *vamos*, *pais*, *é* the letter, a verb form with no table, an inflected
  contraction such as *daquelas*, a verb written with a clitic such as *amo-te*; with `--glosses` the English meanings of
  `enwiktionary-pt-en` say which) takes no count of its own: its form counts for that word. A form written without the
  accents of a more frequent listed form counts for that form's word when its own words have no evidence of their own
  (#812: subtitles write *numero* and *historia* for *número* and *história*, so they count for those, not for the rare
  *numerar*; *pratica* stays *praticar*'s). With this decontaminated count the typed-answer check reads the pack
  (`api.OthersFrequencyPacks`): a form of another word among its 5,000 most frequent marks a typed answer wrong, as
  the teachers' list of the pairs ranked 2,000 to 8,000 (`server/internal/lemmaforms/reviewed-pt.tsv`) allows. It gives a
  Portuguese workspace its Top 500/1000/2000 decks, which never take a word `pt-words` marks as Brazilian (`variety`
  `BR`) or as a pre-1990 spelling (`pre1990`). The stoplist (names, subtitle noise, the strongest obscenities), the
  spellings the automatic rule misses and the Brazilian-only words the dictionary may not mark yet are in
  `server/tools/ptfrequency/` (`stoplist.tsv`, `spellings.tsv`, `brazilian.tsv`), with the teacher review in
  `REVIEW.md` beside them; the list itself is never edited.

**Building it** (maintainers), after `pt-words` is built (the `portuguese-packs` workflow, P2 #736): download the list
at the pinned commit and run, from `server/`:

```sh
curl -sLo /tmp/pt_full.txt https://raw.githubusercontent.com/hermitdave/FrequencyWords/525f9b560de45753a5ea01069454e72e9aa541c6/content/2018/pt/pt_full.txt
go run ./tools/ptfrequency --words <packs>/pt-words --forms <packs>/pt-forms --glosses <packs>/enwiktionary-pt-en --list /tmp/pt_full.txt --version frequencywords@525f9b5 --out /tmp/pt-freq
```

The build refuses a list whose size or SHA-256 differs from the pin. Check `REPORT-frequency.md` (its "Top 500 as the
decks take it", the Brazilian words not marked in `pt-words`, the stoplist lines that matched nothing), copy
`/tmp/pt-freq/pt-frequency` to `plugins/data/pt-frequency` and publish it as in
[Refreshing a remote pack](#refreshing-a-remote-pack) (`datapacks pack` pins it with language `pt` and gloss `-`).

`server/tools/ptfrequency levels` (#743) builds `pt-levels` from `pt-frequency`:

- `pt-levels` (language-only, CC BY-SA 4.0): **estimated** A1–B2 word levels of European Portuguese, "not the official
  Camões / CAPLE levels", as four level decks "≈ A1" to "≈ B2" under Ready-made decks. A1 and A2 are the words agents
  acting as native European Portuguese teachers placed by hand, theme by theme (`server/tools/ptfrequency/
  levels-placements.tsv`, review in `REVIEW.md`); B1 and B2 add the most frequent remaining words of `pt-frequency` up
  to 1,300 and 2,000 words. Brazilian words and spellings from before 1990 never get a level, and with `--glosses` the
  fill passes over rude words (every entry's first meaning vulgar, offensive or a slur): only a placement line gives
  one a level. A written form several `pt-words` entries share names the one the list means by its entry key
  (`level-keys.tsv`, 78 forms chosen by an agent acting as a native teacher: *sumo* the juice, not "highest"); the
  others take the dictionary's first entry.

The `portuguese-packs` workflow builds both after `pt-words` (the list downloaded at the pinned commit, the reports in
`portuguese-packs-report`, the zips in `portuguese-packs-release`). Locally, after the command above:

```sh
go run ./tools/ptfrequency levels --words <packs>/pt-words --glosses <packs>/enwiktionary-pt-en --frequency /tmp/pt-freq/pt-frequency --version <version> --out /tmp/pt-levels
```

Check `REPORT-levels.md` (the placements refused or naming no word, the first B1 and B2 words by frequency) before
pinning.

- `pt-decks` (project, `decks`, #750; committed in `plugins/data/pt-decks`, CC BY-SA 4.0): eight theme decks under
  Ready-made decks (survival words and phrases, numbers and time, family, food and drink and the café, Portugal and
  Brazil, forms of address, false friends for English and for German speakers), each word a `pt-words` key. `go run
  ./tools/portuguesepacks decks` writes its `decks.json` from the reviewed `theme-decks.json` and stops on a missing key
  or on a Brazilian word outside the Portugal and Brazil deck's second slot; the `portuguese-packs` workflow checks every
  key against the `pt-words` it builds. The meanings these words show were corrected in `gloss-overrides.tsv`
  (`REVIEW.md` of the pack). Like `ru-decks`, the decks give words no level badge.

The example sentences come from Tatoeba (#744), one pack per translation language, as the Russian ones:
`pt-sentences-tatoeba-en` and `pt-sentences-tatoeba-de` (`"glossLanguage": "de"`). `server/tools/tatoeba portuguese`
files each sentence under the `pt-words` entries its words are forms of (through `pt-forms`, a headword, or the clitic
rules of `pt-lemma` for *chama-se*), at most five a word: first those without a usage less common in Portugal (*você*,
*em um*), then the shortest. A verb form spelled like another word (*como*,
*gosto*, *casa*) is filed only when the word before it tells which it is (*a casa*, *ele casa*). Tatoeba has one code
for both varieties and is mostly Brazilian, so a **variety filter** drops a sentence tagged Brazilian Portuguese or
showing a marker: a Brazilian word, a spelling from before 1990 or a word without its accent (a name is none), the
progressive with a gerund (*estou falando*), an object pronoun before the verb at the start (*Me diga*, *Eu te amo*,
*As coisas se acalmaram*), or a phrase on the teachers' list. Words with a
Brazilian meaning (*fato*, *propina*) get no example until the teachers have read their sentences. The rules are in
`server/tools/tatoeba/rules.json` ("portuguese"), the teachers' review in `REVIEW-pt.md` beside it, and the sentences
the review left out in `skip-pt.tsv`.

The `portuguese-packs` workflow builds them after `pt-forms`: it downloads Tatoeba's Portuguese, English and German
sentences, their links and the export's tags, user languages and reviews with Tatoeba's downloads page (it stops unless
the page states CC BY 2.0 FR), and puts `report-pt.txt` into its summary and `review-pt.tsv`, `variety-pt.tsv` and
`check-pt.tsv` into the report artifact and, gzipped and base64-encoded, into the job log. Their pins have language
`pt` and gloss `-` (English) or `de`. Before the first pin the teachers read `review-pt.tsv` and `check-pt.tsv`
(`REVIEW-pt.md` says how); the next run then builds the packs to pin. Locally, from `server/`, with the files the
workflow downloads:

```sh
go run ./tools/tatoeba portuguese --sentences por_sentences_detailed.tsv.bz2 --sentences eng_sentences_detailed.tsv.bz2 \
  --sentences deu_sentences_detailed.tsv.bz2 --cc0 por_sentences_CC0.tsv.bz2 --links por-eng_links.tsv.bz2 \
  --links por-deu_links.tsv.bz2 --tags tags.csv --user-languages user_languages.csv --reviews users_sentences.csv \
  --forms /tmp/pt-packs/pt-forms --words /tmp/pt-packs/pt-words \
  --licence-page downloads.html --export-date <download day> --version tatoeba@<download day> \
  --out /tmp/pt-packs --reports /tmp/pt-report
```

**What comes with the server.** The Portuguese content written or chosen for qinqin is committed and installed with
the other bundled packs, each reviewed by agents acting as native European Portuguese teachers (not yet by a person,
`humanReviewed` false, notes in the `REVIEW.md` beside it): the course `pt-course` ([Courses](Courses), CC BY-SA 4.0),
the grammar lessons with the sounds-and-spelling lessons the course's start section opens, `pt-grammar` and
`pt-grammar-de` ([Grammar lessons](Grammar-lessons)), the theme decks `pt-decks` (above), the clitic rules `pt-lemma`
and the drills' articles and person cues (`docs/sources.md`, "Practice: the Portuguese grammar drills"). IPA is set in
the committed IPA face `noto-sans-ipa` (Noto Sans, SIL Open Font License 1.1, `docs/sources.md`, "IPA font"). The
words all of these use come from the remote packs above.

**Publishing.** The remote Portuguese packs (`pt-words`, `enwiktionary-pt-en`, `dewiktionary-pt-de`, `pt-forms`,
`pt-frequency`, `pt-levels` and the two sentence packs) reach a server only once their zips are uploaded to a `data-*`
pre-release and their lines are committed to `plugins/data/remote-packs.tsv`; until then `make data` and the image
fetch none of them, and an administrator who wants Portuguese builds them with the workflow or the commands above and
installs them (an upload in Server admin → Packs, or `qinqin seed --packs <folder>`). The course fills its units' words
from `pt-levels`: before it is installed, its units have their grammar lessons and reading texts but no word lessons.

## Korean

Korean is a study language with English or Spanish meanings (#209; German follows as an AI-written pack). The backbone
is the Basic Korean Dictionary (한국어기초사전, krdict) of the National Institute of Korean Language, whose text is under
CC BY-SA 2.0 KR; its packs stay under that licence and ship its Korean legal code as `LICENSE`. krdict's audio, pictures
and video are not open: the builder never reads them into a pack. `server/tools/koreanpacks` builds, from the full XML
export as mirrored at `github.com/spellcheck-ko/korean-dict-nikl` (the commit and file hashes in
`server/tools/koreanpacks/pin.json`):

- `ko-words` (language-only, no meanings): one entry per krdict entry, keyed `krdict:<id>` so homonyms stay apart (배
  belly, ship, pear, times, glass); idioms and proverbs, which the export lists under their head word's id, are keyed
  `krdict:<id>/<headword>`. Each has its part of speech, its standard pronunciation as readings of type `pron` (vowel
  length marks dropped), and attrs: `unit` (phrase, idiom, proverb or grammar), `homonym`, `level` (krdict's own
  beginner, intermediate or advanced, not TOPIK), `category`, `topic`, `usage` (krdict's note on what the word follows),
  `origin` and `originKind` (Hanja, Hanja with Hangul, or a loanword's source), `forms` (krdict's sample conjugated
  forms with their pronunciation) and `related` (derivatives, synonyms, antonyms, honorific and short forms). Grammar
  expressions such as -게 되다 are entries of part of speech `grammar`.
- `krdict-en` and `krdict-es`: each sense's English or Spanish equivalent, split into short meanings at its commas and
  semicolons (outside brackets and paired double quotes, after the HTML entities the export keeps, such as `&apos;`, are
  decoded), one pack per language pair (`glosses-json` with `senses`), keyed to the `ko-words` entries. Corrections
  go into `server/tools/koreanpacks/overrides.tsv`, numbered by krdict's senses; after them the build leaves out a
  later sense that gives only the headword's romanization ("eun", "beon"; never the first sense, a loanword's English or a
  capitalised name) and any sense of only "(no equivalent expression)", when another sense of the word is a meaning (a
  first sense of only the romanization stays and counts as one: 씨름 "ssireum", -아서 "-aseo"), a sense equal to an
  earlier one of the same word, and a sense whose short meanings an earlier sense of the word all gives (커피's "coffee"
  after "coffee, coffee beans, ground coffee"). `REPORT.md` counts all four; the packs served carry this from their next
  data build.

```sh
git clone https://github.com/spellcheck-ko/korean-dict-nikl && git -C korean-dict-nikl checkout 42c0d01889f3
go run ./tools/koreanpacks build --krdict korean-dict-nikl/krdict --version krdict@42c0d01 --out /tmp/ko-packs
QINQIN_KRDICT=$PWD/korean-dict-nikl/krdict go test ./tools/koreanpacks -run TestRealExport   # builds and imports the whole export
```

From those and two more sources the same tool builds:

- `ko-words-wiktionary` and `enwiktionary-ko-en` (CC BY-SA 4.0, `koreanpacks wiktionary`): the Hangul words of two
  syllables or more that English Wiktionary has and `ko-words` lacks (≈ 11,600, mostly nouns), with their pronunciation
  and Hanja where given, and their English meanings, read from kaikki.org's extract (`kaikki.org/dictionary/Korean/`).
  Entries that only point at another spelling, proper nouns and affixes are left out; vulgar, offensive and derogatory
  senses come last, labelled.
- `ko-frequency` (CC BY-SA 4.0, `koreanpacks frequency`): Hermit Dave's FrequencyWords list for Korean (OpenSubtitles
  2018, the commit and SHA-256 in `server/tools/koreanpacks/frequency-pin.json`). The list counts words as written
  between spaces; each count goes to the dictionary words the `ko-lemma` rules lead the form to and to its particles
  (학교에서는 counts for 학교, 에서 and 는). A form read several ways counts for the word of the most basic krdict level,
  then the reading the fewest rules make, then a noun's before a verb's, shared on a tie.
  `frequency-contractions.tsv` names spoken contractions by hand (건 = 것 + 은), `frequency-stoplist.tsv` the names
  and subtitle junk kept out. With the meaning packs it also writes `gaps.tsv`, the 5,000 most frequent words a pair has
  no meaning for. Its Top 500, 1,000 and 2,000 decks need no other change.
- `ko-levels` (CC BY-SA 2.0 KR, `koreanpacks levels`): krdict's own learner levels, **not TOPIK levels**: Beginner,
  Intermediate, and the advanced level split into Advanced 1, its 2,000 words most frequent in `ko-frequency`, and
  Advanced 2, the rest; each
  level lists its words most frequent first. Words only (no phrases, idioms, affixes, endings or grammar expressions).
  Each homonym is its own entry with its krdict key (약 the medicine and 약 "about" are both beginner words), and an
  advanced homonym of a more basic word is never among the most frequent 2,000.

`ko-de-ai` (CC BY-SA 2.0 KR, `koreanpacks aipack`): German meanings for the beginner and intermediate words (krdict
has no German, German Wiktionary almost no Korean), **written by an AI model** (Claude) for qinqin and labelled so in
the pack's name and notice, like `de-hr-ai`; nobody has checked them one by one. `koreanpacks ai-input --krdict
<export> --order <ko-levels> --out <dir>` writes the writers' input batches (≈ 11,100 words in JSON Lines of 400, the
words `ko-levels` places at Beginner and Intermediate, by key): per sense of the word's `krdict-en` line, in its order,
the English meanings, krdict's English and Korean definitions and usage note, and the Spanish meanings of the same
krdict sense. The answers, one line per word with one German sense per input sense (`{"key", "word", "senses":
[[...], ...]}`, an optional `note` never shipped), are committed as `server/tools/koreanpacks/ai-glosses-de.jsonl.gz`;
`aipack` checks each against the build's `ko-words` (key and headword), leaves out glosses in Hangul, and its report
counts the answers whose sense count differs from `krdict-en`'s. Made from krdict's text, the meanings keep its licence.

```sh
go run ./tools/koreanpacks ai-input --krdict korean-dict-nikl/krdict --order ../plugins/data/ko-levels --out /tmp/ko-de-ai-batches
go run ./tools/koreanpacks aipack --words /tmp/ko-packs/ko-words --meanings /tmp/ko-packs/krdict-en \
  --glosses tools/koreanpacks/ai-glosses-de.jsonl.gz --version v --out /tmp/ko-packs
```

`ko-decks` (project, `decks`, K17; committed in `plugins/data/ko-decks`, CC BY-SA 4.0) holds eight theme decks under
Ready-made decks: survival words and phrases, numbers and counters, family and forms of address, food and the
restaurant, 57 irregular verbs, particles, loanwords and Konglish, false friends for English and German speakers,
titled and explained in English and German. Each word names its `ko-words` entry by key (사과 the apple is
`krdict:66371`, not the apology `krdict:15830`). `go run ./tools/koreanpacks decks --out ../plugins/data/ko-decks/decks.json
--words /tmp/ko-packs/ko-words` writes `decks.json` from `server/tools/koreanpacks/theme-decks.json` and stops on a key
`ko-words` lacks or writes otherwise; the workflow runs it on every build. The deck words whose English equivalent in
krdict is only a romanization (the particles, some counters) or misled get a meaning in `overrides.tsv`; the
romanizations left beside such a meaning are dropped by the build. Drafted by an
AI model, then **reviewed by agents acting as native-speaker teachers, not yet by a person** (`REVIEW.md`).

`ko-course` (project, `course`, K16; committed in `plugins/data/ko-course`, CC BY-SA 4.0) is the Korean
[course](Courses): a start section "Before the words" whose script lessons open the Hangul trainer, then the beginner
and intermediate sections filled from `ko-levels` with the Korean topic labels (every word placed, no `skip` list),
`ko-grammar` levels 1–2 and 3–4 and a reading text in every unit (at most four new words each on the real fill), in
Hangul only. Written by an AI model, then **reviewed by agents acting as native-speaker teachers, not yet by a
person** (`REVIEW.md`).

`server/tools/tatoeba` (`go run ./tools/tatoeba korean`) adds the example sentences:

- `ko-sentences-tatoeba-en` and `ko-sentences-tatoeba-de` (one translation language each): Tatoeba's Korean sentences
  (CC BY 2.0 FR, some CC0 1.0) with an English or German translation, at most five under each `ko-words` entry,
  shortest first. Each word as written between spaces (punctuation stripped) is led to its dictionary word by the
  `ko-lemma` rules (갔어요 under 가다, 학교에서 under 학교), so the filing derives from krdict (CC BY-SA 2.0 KR). A
  sentence with a word the rules lead to no dictionary word is left out. A word read several ways goes to the entry
  of the most basic krdict level (사과 "apple" before 사과 "apology"), then the reading the fewest rules make, then a
  main word before an auxiliary and a noun before a verb; a tie is not filed. `rules.json`'s `korean` section holds
  the rules, `skip-ko.tsv` the teacher review's leave-outs (`REVIEW-ko.md`; not reviewed yet).

Two bundled packs come from the Unicode Unihan database (Unicode License v3) instead, built from the pinned `unihan`
pack by `go run ./tools/koreanpacks hanja --unihan ../plugins/data/unihan/Unihan.zip --version <Unihan version> --out
../plugins/data` (K9):

- `ko-hanja-chars`: a Korean character entry for every Hanja Unihan gives a Hangul reading (`kHangul`, ≈ 8,500): its
  readings (음; the education list's reading first: 樂 락, then 낙 악 요), its English definition, stroke count and,
  on the 1,800 education Hanja, the attr `education`. A Korean character page shows them and lists the words written
  with the Hanja (the words whose `origin` attr holds it: 學 → 학교, 학생). No Korean meaning (훈): Unihan has none.
- `ko-hanja`: the 1,800 basic Hanja for education (교육용 기초 한자, 2007) as a ready-made deck of one level, fewest
  strokes first. Unihan does not say which 900 are taught in middle school and which in high school.

**Building them** (maintainers): label a pull request `korean-packs` (or run the `korean-packs` workflow by hand). It
clones the export at the pin, downloads the Wiktionary extract, the FrequencyWords list and Tatoeba's Korean, English
and German exports (their URL, size and SHA-256 and the licence statements read on the day go into the summary; the
build stops when Tatoeba's downloads page does not state CC BY 2.0 FR), builds every pack above (`ko-de-ai` once its
answers are committed; the teacher review's sample `review-ko.tsv` is also in the log), and uploads the pack folders
as `korean-packs`, the reports, `gaps.tsv` and the licence texts as `korean-packs-report`, and the zips as
`korean-packs-release`, with the lines that pin them in `plugins/data/remote-packs.tsv` in its summary. A maintainer
uploads the zips to the data release and commits the pins.

```sh
go run ./tools/koreanpacks wiktionary --words /tmp/ko-packs/ko-words --extract kaikki.org-dictionary-Korean.jsonl --version v --out /tmp/ko-packs
go run ./tools/koreanpacks frequency --words /tmp/ko-packs/ko-words --words /tmp/ko-packs/ko-words-wiktionary --list ko_full.txt \
  --meanings /tmp/ko-packs/krdict-en --meanings /tmp/ko-packs/enwiktionary-ko-en --meanings /tmp/ko-packs/krdict-es --version v --out /tmp/ko-packs
go run ./tools/koreanpacks levels --words /tmp/ko-packs/ko-words --frequency /tmp/ko-packs/ko-frequency --version v --out /tmp/ko-packs
```

**What comes with the server.** The Korean content written or chosen for qinqin is committed and installed with the
other bundled packs: the course `ko-course` ([Courses](Courses), CC BY-SA 4.0), the grammar lessons `ko-grammar`,
`ko-grammar-de`, `ko-grammar-hr`, `ko-grammar-ja`, `ko-grammar-zh`, `ko-grammar-es` and `ko-grammar-ru` and the theme decks `ko-decks` (the table above), the lemmatizer rules `ko-lemma` (CC BY-SA 4.0, written
for qinqin: the particles and endings the Reader, search and the sentence packs take off; checked against krdict's
sample forms, their labels not yet reviewed by a teacher), the 153 Starter words
(`server/internal/starter/sets/starter-ko.json`), the drills' sentences, verbs and counters
(`apps/web/src/lib/features/practice/grammarData/ko.json`, `docs/sources.md`, "Practice: the Korean drills"), the Hangul
trainer's letters, words, sound-change rules and strokes (`apps/web/src/lib/features/scripts/data/hangul.json` and
`hangul-strokes.json`, CC BY-SA 4.0, [Scripts](Scripts-trainer#data-and-licence)) and the Hanja packs `ko-hanja-chars`
and `ko-hanja` (above, from Unihan). The course, the grammar lessons, the decks, the Starter words, the drills and
the trainer's content were written by an AI model and reviewed by agents acting as native Korean teachers, not yet by
a person (notes in the `REVIEW.md` files beside them). Korean text is set in the device's own Korean
font: no Korean font pack ships. The words all of these use come from the remote packs above.

**Publishing.** The remote Korean packs (`ko-words`, `krdict-en`, `krdict-es`, `ko-words-wiktionary`,
`enwiktionary-ko-en`, `ko-frequency`, `ko-levels` and the two sentence packs) are pinned in
`plugins/data/remote-packs.tsv` (data release `data-2026-12-23`), so `make data` and the image fetch them like the
other remote packs. The course fills its units' words from `ko-levels`: without it, its units have their grammar
lessons and reading texts but no word lessons.

## Spanish

Spanish is a study language with English or German meanings (#207), the Spanish of **Spain** taught (Castilian:
*vosotros*, Spain's words, the IPA of Madrid); Latin American words and senses are shown with a label. The Portuguese
rules apply: one language pair per dictionary pack, the shared data in language-only packs. `server/tools/spanishpacks`
builds, from kaikki.org's extracts of English Wiktionary and German Wiktionary (CC BY-SA 4.0):

- `es-words` (language-only, no meanings): every word with the IPA of Spain as its reading (type `ipa`: English
  Wiktionary lists Spain's distinción first, *hacer* /aˈθeɾ/), its part of speech and grammar (gender, `common` for
  *el/la estudiante*, plural and feminine forms) and its conjugation tables without voseo's forms, forms of the
  Americas only (*escripto*, which the form index keeps) or archaic ones
  ([inflection contract](https://github.com/Elaktrato/qinqin/blob/develop/docs/contracts/inflection/README.md)), and
  the attrs `variety` (`ES` Spain only, `LatAm` Latin America only, `old` a spelling no longer used) and `spelling`
  (the headword of another spelling: *zebra* leads to *cebra*). Misspellings are left out. The object and reflexive
  pronouns (*lo*, *la*, *les*, *me*, *nos*, *os*), which English Wiktionary writes as forms of the subject pronoun, are
  words of their own with those senses as meanings.
- `enwiktionary-es-en` and `dewiktionary-es-de`: the English and German meanings, one pack per language pair, keyed to
  the `es-words` entries; Spain's and common senses first, Latin American ones last with their label ("(Latin America)
  car", "(Peru) bus"). German Wiktionary has few Spanish entries, so a word with no meaning in a pair takes the German
  (English) words whose translation table lists it, by the Portuguese rules above (the shared
  `server/tools/internal/wiktfill`; the check words in `server/tools/spanishpacks/fill-checks.tsv`). The teacher
  review's meaning fixes for the Starter and deck words (a vulgar sense removed or labelled, the sense of Spain first, a
  missing German meaning added) are lines of `server/tools/spanishpacks/gloss-overrides.tsv`, applied by the build as
  Portuguese's are; Wiktionary's text is not edited.
- `es-forms` (language-only, type `lemma-forms`): the form index that leads a conjugated verb (voseo's *hablás* too), a
  verb with pronouns joined (*dámelo*: *dar*; *háblame*: *hablar*), a plural or a feminine to its word (*fui*: *ir* and
  *ser*) and a contraction to its parts (*del*: *de*, *el*)
  ([lemma contract](https://github.com/Elaktrato/qinqin/blob/develop/docs/contracts/lemma/README.md), "Spanish
  grammemes").
- `es-frequency` (#207, plan S3) and `es-levels` (#203): the frequency ranks of the `es-words` words, from Hermit
  Dave's FrequencyWords list for Spanish (OpenSubtitles 2018, CC BY-SA 4.0 content; pinned in
  `server/tools/ptfrequency/es/pin.json`), and estimated A1–B2 levels ("Spanish levels (estimated)", not the official
  Instituto Cervantes levels).
  `go run ./tools/ptfrequency --language es` builds them with the Portuguese rules (forms count for their words, the
  stoplist `es/stoplist.tsv`), plus two Spanish ones: a short form before the noun (*muy*, *gran*, *primer*) keeps its
  own count, and a spelling no longer used counts for today's (*sólo* for *solo*). Latin American words keep a rank but
  never enter the Top decks or a level. A1 and A2 are the teachers' placements (`es/levels-placements.tsv`, reviewed
  by agents acting as native teachers of Spanish from Spain, not yet by a person); B1 and B2 are filled by frequency.
  A shared written form names its entry by key (`es/level-keys.tsv`, 136 forms: *de* the preposition, not the
  letter; *vale* "okay", not "voucher").
- `es-sentences-tatoeba-en` and `es-sentences-tatoeba-de` (plan S4): Tatoeba's Spanish sentences (CC BY 2.0 FR, some
  CC0) with English or German translations, filed under the `es-words` entries through `es-forms`
  (`go run ./tools/tatoeba spanish`). Tatoeba does not tell Spain's Spanish from Latin America's, so a variety filter
  drops the sentences tagged Latin American and those with a Latin American word or phrase (rules.json's `spanish`
  section; `server/tools/tatoeba/REVIEW-es.md`); a sentence with *ustedes* comes after the others of its word.
- `es-grammar` and `es-grammar-de` (plan S5, bundled, CC BY-SA 4.0, written for qinqin): 11 sounds-and-spelling lessons
  and 91 grammar points (≈ A1–B1) of Spain's Spanish, explained in English and in German, lesson for lesson the same
  ([Grammar lessons](Grammar-lessons)); built from `authored/` by `node scripts/build-grammar-pack.mjs --pack es` and
  `--pack es-de`; reviewed by agents acting as native teachers of Spanish from Spain (and native German speakers for
  the German pack), not yet by a person (each pack's `REVIEW.md`).
- `es-course` (project, `course`, #207, plan S7; committed in `plugins/data/es-course`, CC BY-SA 4.0): the Spanish course
  ([Courses](Courses)): a sounds-and-spelling start that opens the `es-grammar` sounds lessons, ≈ A1–B1 units filled
  from `es-levels` with the Spanish topic labels, a reading text set in Spain in every unit of ≈ A1–B1 (at most four
  new words each on the real fill) and a skip list of 128 forms; written by an AI model, reviewed by agents acting as
  native teachers of the Spanish of Spain and an adjudicator, not yet by a person (`REVIEW.md`).
- `es-decks` (project, `decks`, #207; committed in `plugins/data/es-decks`, CC BY-SA 4.0): eight theme decks under
  Ready-made decks (survival words and phrases, numbers and time, family, food and drink and the bar, Spain and Latin
  America, forms of address, false friends for English and for German speakers), each word an `es-words` key, as
  `pt-decks` has them. The Spain and Latin America deck is pairs, the word of Spain first and a Latin American word for
  the same thing second, to recognise (coche/carro, ordenador/computadora, móvil/celular). `go run ./tools/spanishpacks
  decks` writes its `decks.json` from `theme-decks.json` and stops on a missing key, an obsolete word, another spelling
  or a Latin American word anywhere but the second slot of a pair; the `spanish-packs` workflow checks every key against
  the `es-words` it builds. Drafted by an AI model, then reviewed by agents acting as native-speaker teachers of the
  Spanish of Spain and an adjudicator, not yet by a person (`REVIEW.md` of the pack); their meaning fixes are lines of
  `server/tools/spanishpacks/gloss-overrides.tsv`, which the build applies to the meaning packs. Like
  `ru-decks`, the decks give words no level badge.

**Building them** (maintainers): label a pull request `spanish-packs` (or run the `spanish-packs` workflow by hand once
it is on the default branch). It downloads the extracts named on `https://kaikki.org/dictionary/Spanish/` and
`https://kaikki.org/dewiktionary/Spanisch/` and, for the fill-in, German Wiktionary's German entries and English
Wiktionary's English entries, reads each Wiktionary's licence page (and stops when it names no CC BY-SA licence),
records each file's URL, size and SHA-256 in its summary, downloads the pinned FrequencyWords list and Tatoeba's Spanish, English and German sentences, builds the eight packs, writes the build report and the
`remote-packs.tsv` lines (language `es`; gloss `-` except `de` for `dewiktionary-es-de`) and uploads the pack folders as
`spanish-packs`, the report with `review-sample.tsv` and `filled.tsv` as `spanish-packs-report` and the zips as
`spanish-packs-release`. Locally, from `server/`:

```sh
go run ./tools/spanishpacks build --enwikt kaikki.org-dictionary-Spanish.jsonl --dewikt kaikki.org-dictionary-Spanisch.jsonl --version kaikki-YYYY-MM-DD --out /tmp/es-packs \
  --dewikt-de kaikki.org-dictionary-Deutsch.jsonl --enwikt-en kaikki.org-dictionary-English.jsonl   # the fill-in; optional
go run ./tools/spanishpacks decks --words /tmp/es-packs/es-words --out ../plugins/data/es-decks/decks.json   # es-decks
```
## French

French is a study language, the French of France taught (Quebec, Belgian, Swiss and African words and
senses shown and labelled). Its Wiktionary packs (`fr-words`, `fr-forms`, `enwiktionary-fr-en`, `dewiktionary-fr-de`)
are built by `server/tools/romancepacks`, the tool shared by the Romance languages (each language's settings are a
`lang_<code>.go` file); `fr-words` and `fr-forms` are pinned on the `data-2026-12-25` release, the two meaning packs (with the review's
meaning fixes) on `data-2026-12-26`, and `make data` fetches them. A word used
only in some regions is labelled "regional" on its word page, and a regional form names the word it stands for, linked to its entry (Quebec *y*: *il*).
The frequency list `fr-frequency` and the estimated levels `fr-levels` (A1–B2, not official DELF or DALF levels) come
from `server/tools/ptfrequency --language fr` (FrequencyWords; a hyphenated form that is no word, such as *avez-vous*,
counts for the words of its pieces, the verb's first, and the *t* of *mange-t-il* for nothing). Example sentences:
`fr-sentences-tatoeba-en` and `fr-sentences-tatoeba-de` from Tatoeba (CC BY 2.0 FR), filed under the `fr-words`
entries by `server/tools/tatoeba french` (an elided word keeps its apostrophe; *aujourd'hui*, *quelqu'un* and the
forms of hyphenated words such as *grands-mères* stay whole; *dit-il* is filed under *dit* and *il*). These four
are pinned on the `data-2026-12-25.1` release. Grammar: `fr-grammar` and `fr-grammar-de` ([Grammar lessons](Grammar-lessons)). Sources: `docs/sources.md`, "French".

**Building them** (maintainers): label a pull request `romance-packs-fr` (or run the `romance-packs` workflow by hand
with the language `fr` once it is on the default branch). It downloads the extracts named on
`https://kaikki.org/dictionary/French/` and `https://kaikki.org/dewiktionary/Französisch/` and, for the fill-in, German
Wiktionary's German entries and English Wiktionary's English entries, reads each Wiktionary's licence page (and stops
when it names no CC BY-SA licence), records each file's URL, size and SHA-256 in its summary, builds the four packs,
writes the report and the `remote-packs.tsv` lines and uploads the pack folders as `romance-packs-fr`, the report with
`review-sample.tsv` and `filled.tsv` as `romance-packs-fr-report` and the zips as `romance-packs-fr-release`. The same
run then builds `fr-frequency` and `fr-levels` (FrequencyWords at the pin of `server/tools/ptfrequency/fr/pin.json`)
and the two Tatoeba packs. Locally,
from `server/`:

```sh
go run ./tools/romancepacks build --language fr --enwikt kaikki.org-dictionary-French.jsonl --dewikt kaikki.org-dictionary-Französisch.jsonl --version kaikki-YYYY-MM-DD --out /tmp/fr-packs \
  --dewikt-de kaikki.org-dictionary-Deutsch.jsonl --enwikt-en kaikki.org-dictionary-English.jsonl   # the fill-in; optional
go run ./tools/romancepacks decks --language fr --words /tmp/fr-packs/fr-words --out ../plugins/data/fr-decks/decks.json   # fr-decks
```

- `fr-course` (project, `course`; committed in `plugins/data/fr-course`, CC BY-SA 4.0): the French course
  ([Courses](Courses)): a sounds-and-spelling start that opens the ten `fr-grammar` sounds lessons, with first phrases
  and numbers, then ≈ A1–B1 units filled from `fr-levels` with the French topic labels, a reading text set in France
  in every unit of ≈ A1–B1 (at most four new words each on the real fill) and a skip list of 12 forms; written by an
  AI model, reviewed by agents acting as native teachers of French, not yet by a person (`REVIEW.md`).
- `fr-decks` (project, `decks`; committed in `plugins/data/fr-decks`, CC BY-SA 4.0): eight theme decks under
  Ready-made decks (survival words and phrases, numbers and time, family, food, the café and the restaurant, tu, vous
  and politeness, getting around, false friends for English and for German speakers), each word an `fr-words` key, as
  `it-decks` has them. `go run ./tools/romancepacks decks --language fr` writes its `decks.json` from
  `server/tools/romancepacks/theme-decks-fr.json` and stops on a missing key, a regional or obsolete word or another
  spelling; the `romance-packs` workflow checks every key against the `fr-words` it builds. Drafted by an AI model,
  then reviewed by agents acting as native-speaker teachers of French, not yet by a person (`REVIEW.md` of the pack);
  their meaning fixes are lines of `server/tools/romancepacks/gloss-overrides-fr.tsv`, which the next French data
  build applies to the meaning packs (until then the cards show the installed packs' first meanings).

## Italian

Italian is a study language, standard Italian taught (regional words and senses shown and labelled),
with English or German meanings. Its Wiktionary packs (`it-words`, `it-forms`, `enwiktionary-it-en`,
`dewiktionary-it-de`) are built by `server/tools/romancepacks` with `--language it` (settings in `lang_it.go`: table
cells keep a written stress mark only on the last letter, as Italian spelling does, plus è, dà, sé and the other
accented one-syllable words; verb tables name their auxiliary, avere or essere; the articulated prepositions such as
dell' and nella are contractions); six of the eight Italian remote packs are pinned on the `data-2026-12-25.2` release (with every meaning fix of `gloss-overrides-it.tsv`), the two Tatoeba sentence packs on `data-2026-12-25`. The frequency list `it-frequency` and the estimated levels
`it-levels` come from `server/tools/ptfrequency --language it` (FrequencyWords, with the accents subtitles drop put
back: perche is perché). Example sentences: `it-sentences-tatoeba-en` and `it-sentences-tatoeba-de` from Tatoeba (CC BY
2.0 FR), filed under the `it-words` entries by `server/tools/tatoeba italian` (an elided word keeps its apostrophe:
dell'acqua is dell' + acqua, ’ read as '; po' and the other truncated words keep theirs). Grammar: `it-grammar` and `it-grammar-de` ([Grammar lessons](Grammar-lessons)). Sources:
`docs/sources.md`, "Italian".

- `it-course` (project, `course`; committed in `plugins/data/it-course`, CC BY-SA 4.0): the Italian course
  ([Courses](Courses)): a sounds-and-spelling start that opens the `it-grammar` sounds lessons, ≈ A1–B1 units filled
  from `it-levels` with the Italian topic labels, a reading text set in Italy in every unit of ≈ A1–B1 (at most four
  new words each on the real fill) and a skip list of 27 forms; written by an AI model, reviewed by agents acting as
  native teachers of Italian and an adjudicator, not yet by a person (`REVIEW.md`).
- `it-decks` (project, `decks`; committed in `plugins/data/it-decks`, CC BY-SA 4.0): eight theme decks under
  Ready-made decks (survival words and phrases, numbers and time, family, food, drink and the bar, forms of address,
  getting around, false friends for English and for German speakers), each word an `it-words` key, as `es-decks` has
  them. `go run ./tools/romancepacks decks --language it` writes its `decks.json` from
  `server/tools/romancepacks/theme-decks-it.json` and stops on a missing key, a regional or obsolete word or another
  spelling; the `romance-packs` workflow checks every key against the `it-words` it builds. Drafted by an AI model,
  then reviewed by agents acting as native-speaker teachers of Italian, not yet by a person (`REVIEW.md` of the pack);
  their meaning fixes are lines of `server/tools/romancepacks/gloss-overrides-it.tsv`, which the meaning packs of
  release data-2026-12-25.2 apply. Like `es-decks`, the decks give words no level badge.

**Building them** (maintainers): label a pull request `romance-packs-it` (or run the `romance-packs` workflow by hand
with the language `it`). It works as for French (above), with the extracts named on
`https://kaikki.org/dictionary/Italian/` and `https://kaikki.org/dewiktionary/Italienisch/`; the same run then builds
`it-frequency` and `it-levels` (FrequencyWords at the pin of `server/tools/ptfrequency/it/pin.json`) and the two
Tatoeba packs, and its zips and pins cover all eight. Locally, from `server/`:

```sh
go run ./tools/romancepacks build --language it --enwikt kaikki.org-dictionary-Italian.jsonl --dewikt kaikki.org-dictionary-Italienisch.jsonl --version kaikki-YYYY-MM-DD --out /tmp/it-packs
go run ./tools/romancepacks decks --language it --words /tmp/it-packs/it-words --out ../plugins/data/it-decks/decks.json   # it-decks
```

## Lithuanian

Lithuanian is a study language with English or German meanings (#206), with the same rules as Russian: one language
pair per dictionary pack, the shared data in a language-only pack. `server/tools/lithuanianpacks` builds, from
kaikki.org's extracts of English Wiktionary and German Wiktionary (CC BY-SA 4.0):

- `lt-words` (language-only, no meanings): every word with its accent marks as its reading (type `stress`: *vaĩkas*,
  the acute, grave or tilde over the stressed syllable, shown over the word like Russian stress), its part of speech,
  gender, the declension (seven cases, an adjective's genders in both numbers) and the conjugation (present, past,
  past frequentative, future, conditional, imperative;
  [inflection contract](https://github.com/Elaktrato/qinqin/blob/develop/docs/contracts/inflection/README.md)).
- `enwiktionary-lt-en` and `dewiktionary-lt-de`: the English and German meanings, keyed to the `lt-words` entries.
  Install `lt-words` first.
- `lt-forms` (type `lemma-forms`): the form index that leads a case form or a conjugated verb to its word (*vaiko*:
  *vaikas*; *ėjo*: *eiti*), from lt-words' tables and the pages of inflected forms, with each verb's participles
  (declined) and gerunds, and the forms qinqin derives from the tables: the verb forms with ne- (*nežinau*, *nėra*,
  *nesijaučiu*: the reflexive particle moves after the prefix; a reflexive verb's participles get none), the finite
  forms and the infinitive with nebe- too (*nebegaliu*), but not the te- forms, nor a form that is an entry or a row of
  another word (*netekti* "to lose", *nemokamas*), and the conjugation of a prefixed or reflexive
  verb that has no table of its own (*nuėjo*: *nueiti*, from *eiti*; *tikiuosi*: *tikėtis*, from *tikėti*). A derived
  form has no accent marks (the stress can move); a page of a diminutive, a noun's feminine or a verbal noun (*berniukas*,
  *aktorė*, *švietimas*) is an entry of its own with its table, but an adjective's neuter or feminine (*gera*: *geras*)
  stays a form. A verb that only looks prefixed (*pažinoti*, whose present is *pažinti*'s *pažįstu*) is not derived. A few meanings a review found wrong are fixed by
  `server/tools/lithuanianpacks/gloss-overrides.tsv` (`REVIEW-meanings.md` beside it).
- `lt-frequency`: FrequencyWords' Lithuanian subtitle list (CC BY-SA 4.0), each form's count given to its word (a
  function word keeps its headword's count, *kas* not *kasti*; a form of several words is shared by how common each is
  otherwise, a word's own headword spelling counting for it on its other forms, each starting from a little; a negated verb form,
  *nežinau*, counts for *žinoti*).
- The AI-written packs, apart from Wiktionary's and labelled so: `lt-words-ai` and `lt-forms-ai` (frequent words and
  forms Wiktionary lacks: *na*, *pamiršti*; *pamiršau* → *pamiršti*), `lt-en-ai` (their English meanings) and `lt-de-ai`
  (their German meanings, and German meanings for the Wiktionary words German Wiktionary lacks). An AI model (Claude)
  wrote them from the most frequent subtitle forms no Wiktionary word explained; its answers are committed beside the
  tool (`ai-gaps.jsonl.gz`, `ai-de.jsonl.gz`), and `frequency` writes `unmatched.tsv`, the next round's input. Nobody
  has checked them line by line. `lt-frequency` counts their words too.
- `lt-sentences-tatoeba-en` and `lt-sentences-tatoeba-de`: Tatoeba's Lithuanian sentences (CC BY 2.0 FR, some CC0
  1.0) with an English or a German translation, filed under the words their words are forms of through `lt-forms` and
  `lt-forms-ai` (`server/tools/tatoeba lithuanian`, the same filter and licence check as the Russian packs). Without
  the AI packs installed, the groups of their words are usually skipped.
- `lt-levels` (committed): estimated A1–B2 word levels (not official levels), 4,728 words (4,738 entries) placed by entry key
  (with their accent marks where the dictionary gives them) by agents acting as native-speaker teachers of Lithuanian,
  each level in `lt-frequency` order; CC BY-SA 4.0.
  Rebuild it after editing `server/tools/lithuanianpacks/levels-placements.tsv`: remove `../plugins/data/lt-levels`
  first, then run `go run ./tools/lithuanianpacks levels --packs <dir> --version YYYY-MM-DD --out ../plugins/data`,
  where `<dir>` holds `lt-words`, `lt-words-ai` and `lt-frequency`.
- `lt-grammar` (project, `grammar`, #206; committed in `plugins/data/lt-grammar`, CC BY-SA 4.0): 88 [grammar lessons](Grammar-lessons)
  explained in English, two sounds-and-spelling lessons (letters, stress) then ≈ A1–B1, built from `authored/` by `node scripts/build-grammar-pack.mjs --pack lt`; reviewed by agents
  acting as native-speaker teachers until a round found nothing blocking, not yet by a person (`REVIEW.md`).
- `lt-decks` (project, `decks`, #206; committed in `plugins/data/lt-decks`, CC BY-SA 4.0): seven theme decks under Ready-made
  decks (survival words and phrases, numbers and time, family and people, food and drink, home and town, everyday verbs, describing words in pairs), titled and explained in English and German, each word an `lt-words` or `lt-words-ai`
  entry key with its accented spelling as the reading (13 words are AI-written, so the decks need `lt-words-ai` to show all of them); reviewed by agents acting as native-speaker teachers, not yet by a person (`REVIEW.md`). The source is
  `server/tools/lithuanianpacks/theme-decks.json`: `go run ./tools/lithuanianpacks decks --packs <dir>` writes `decks.json`
  from it and a build, and with `--check` (run by the workflow on every build) fails when a deck word is gone or its
  accents changed.
- `lt-course` (project, `course`, #206; committed in `plugins/data/lt-course`, CC BY-SA 4.0): the Lithuanian [course](Courses) ≈ A1–B1 with a sounds-and-spelling start and 37 reading texts set in Lithuania with English translations; it names no words (the server fills the units from `lt-levels` with the Lithuanian topic labels) and leaves out 8 (`skip`); reviewed by agents acting as native-speaker teachers in four rounds, not yet by a person (`REVIEW.md`).

**Building them** (maintainers): label a pull request `lithuanian-packs` (or run the `lithuanian-packs` workflow by
hand). It downloads the two extracts, reads each Wiktionary's licence page (it stops unless it names CC BY-SA), builds
the packs and `lt-frequency`, downloads Tatoeba's files and builds the sentence packs (it stops unless Tatoeba's
downloads page states CC BY 2.0 FR), writes `REPORT.md`, `REPORT-frequency.md`, `report-lt.txt` and the pin lines into
its summary, and uploads the pack folders (`lithuanian-packs`), the reports (`lithuanian-packs-report`) and the zips
(`lithuanian-packs-release`). Locally, from `server/`:

```sh
go run ./tools/lithuanianpacks build --enwikt kaikki.org-dictionary-Lithuanian.jsonl \
  --dewikt kaikki.org-dictionary-Litauisch.jsonl --version <version> --out <dir>
go run ./tools/lithuanianpacks frequency --packs <dir> --list lt_full.txt --version <version> --out <dir>
go run ./tools/tatoeba lithuanian --sentences lit_sentences_detailed.tsv --sentences eng_sentences_detailed.tsv \
  --sentences deu_sentences_detailed.tsv --links lit-eng_links.tsv --links lit-deu_links.tsv --tags tags.csv \
  --user-languages user_languages.csv --reviews users_sentences.csv --forms <dir>/lt-forms --forms <dir>/lt-forms-ai \
  --words <dir>/lt-words --words <dir>/lt-words-ai --licence-page downloads.html --export-date <YYYY-MM-DD> \
  --version <version> --out <dir> --reports <dir>
```

**Publishing.** The eleven built packs are pinned in `plugins/data/remote-packs.tsv` (release `data-2026-12-23`; the
words, forms and meaning packs of the 2026-12-29 rebuild on `data-2026-12-29`): `make
data` downloads them and a new server's first start installs them. A newer build reaches a server once its zips are
uploaded to a new `data-*` pre-release and their lines replace the old ones.

## English

English is a study language with English, German or Croatian meanings, the English of **Britain** taught: British
spelling (*colour*, *centre*, *realise*) and the Received Pronunciation IPA first, American spellings, words and IPA
labelled US: the word page names an American word or spelling ("American spelling · in Britain: colour") and
shows the American IPA after the British one. The Portuguese rules apply:
one language pair per dictionary pack, the shared data in a language-only pack. `server/tools/englishpacks` builds, from kaikki.org's extracts of English Wiktionary and German
Wiktionary (CC BY-SA 4.0), for the words of Hermit Dave's FrequencyWords list for English (its 50,000 most frequent
forms, OpenSubtitles 2018, CC BY-SA 4.0 content; pinned in `server/tools/englishpacks/pin.json`) and the words with a
German or Croatian line:

- `en-words` (language-only, no meanings): every word with its British IPA as its reading (type `ipa`: Received
  Pronunciation, else a UK line, else an untagged one; a phonemic line before a phonetic one,
  a strong form before a weak one (*would* /wʊd/, not /wəd/); regional accents never),
  the American IPA as the attr `ipaUS` when it differs (a word Wiktionary gives only an American IPA has only `ipaUS`; a
  part of speech without sounds takes those of another part of speech of the word), its part of speech (a word's main
  part of speech comes first, by its senses and German and Croatian lines, with a short list in `order.go` for a few
  frequent words such as *well* the adverb: a lookup or starter deck row without a part of speech takes it), and the attrs
  `variety` (`US`: an American spelling or a word used only in North America) and `spelling` (the British headword of an American spelling:
  *color* leads to *colour*). Where Wiktionary keeps a word's meanings on its American spelling (*color*, with
  *colour* "Commonwealth standard spelling of color"), the British spelling takes them and the American one becomes
  its US spelling. A spelling of one sense (*storey*, a floor, for *story*) takes only that sense, and
  Oxford's *-ize* spellings (*realize*) and the words Wiktionary calls an alternative spelling in the UK (*curb*
  beside *kerb*, which takes all of *curb*'s senses) keep their meanings unlabelled. Entries with only dated or
  archaic meanings are left out. A frequent page that only points to another headword (*okay*: "Alternative spelling of
  OK"; *TV*: "Abbreviation of television") is an entry with that headword's meanings. Names
  (part of speech `name`) are entries when they are frequent, have a German or Croatian line and are no person's name:
  *January*, *England*, *London*, *Earth*. An inflected form whose own page has only labelled meanings left (*girls*:
  "(slang) A woman's breasts"; *is*, *been*) is no entry: the form index leads it to its word.
- `enwiktionary-en-en`, `dewiktionary-en-de` and `enwiktionary-en-hr`: the English definitions (a pack without a
  gloss language; a definition over 300 characters is shortened to its first sentences or clauses, at most 32 per
  word) and the German and Croatian meanings, keyed to the `en-words` entries. The German and Croatian
  words come from English Wiktionary's translation tables, by sense ("(to move) gehen, fahren"), in the order of the senses (a table Wiktionary keeps for the whole
  page stands at the sense its label names, its "see also" left out: *man*'s "adult male human" first; when the first,
  everyday sense has no German or Croatian table, the page's German or Croatian table whose label shares the most
  words with it (not counting generic words such as *person*) stands there: *son*'s "a male person in relation to his
  parents" before the adopted son's, *green*'s "having green as its colour" before "unripe"; the first sense is the
  first the words keep, not an obsolete, archaic, rare or other dated one, nor a form or spelling of another word,
  and the tables of the senses before it come right after its own); a word with no German line there takes German Wiktionary's meanings. The Croatian lines are the Serbo-Croatian ones in Latin script,
  without the tone marks (*kȕća*: *kuća*) and without the lines marked Serbian, Bosnian or ekavian (*smjer*, not
  *smer*). The teacher review's meaning fixes go in `server/tools/englishpacks/gloss-overrides.tsv`, applied by the
  build as Portuguese's are.
- `en-forms` (language-only, type `lemma-forms`): the form index that leads a plural, a verb form or a comparison to
  its word (*went*: *go*, *better*: *good*); forms with an apostrophe or a space (*don't*) are not in it.
- `en-frequency` (language-only, type `frequency`): FrequencyWords' list (OpenSubtitles 2018, CC BY-SA 4.0), each
  form's count added to its headword through `en-forms` (*went* to *go*) and an American spelling's to its British
  headword (*color* to *colour*); a form of several words is shared among them by how often each word's own forms
  occur, and a form that is a headword of its own keeps at least half of its count (*people*, *left*). The list is in
  lower case: the lower-case spelling takes a form's count unless another spelling has more than twice its English
  senses and German and Croatian translation lines (*English*, *China*, *August*; but *death*, not the personified
  *Death*), an initialism yields to any other spelling (*to*, not *TO*) and takes no inflected form of another word (*met* is
  *meet*'s, not *MET*'s), and single letters other than *a* and *I* count for nothing (the list's *l* is mostly a
  misread *I*). A first name's spelling (*john*, *harry*) counts for the lower-case word only when that word has at
  least three German and Croatian translation lines (*tom*, *will*, *hope*), and a headword keeps half of an inflected
  form of another word spelled like it only with three such lines (*people*, *left*; not *were* or *came*). The forms of a word whose meanings are
  all slang (*came* of *cum*) and the parts after a contraction's apostrophe (*t* of *don't*) count for nothing. The list splits negative contractions
  (*don't*: *don*, *t*); their first part counts for its verb (*do*; *won*, mostly from *won't*, for *will*). The Top 500/1000/2000
  decks leave out the words labelled `US`, as Portuguese leaves out Brazilian ones.
- `en-hr-ai` (with `--freq`): Croatian meanings an AI model (Claude) wrote for the entries without a Croatian line among
  the 8,000 most frequent words (each word's first entry; for the first 1,500 also its other entries with two English
  meanings or more), checked once by agents acting as teachers and labelled AI-written. The answers are committed as
  `server/tools/englishpacks/ai-glosses.jsonl.gz` (one line per entry key: `{"key", "senses": [{"of", "hr"}]}`, `of`
  naming the English definition it translates); the build writes `gaps.tsv`, the entries still to answer, into the
  report. A word with several meanings shows the English definition in brackets before each.
- `en-levels` (committed): estimated A1–B2 word levels (not an official CEFR list; made without the English Vocabulary
  Profile, the Oxford 3000/5000 or Cambridge's lists), 6,046 words placed by agents acting as teachers of English as a
  foreign language (British English), each level reviewed once and listed in `en-frequency` order; CC BY-SA 4.0. Rebuild
  it after editing `server/tools/englishpacks/levels-placements.tsv`: remove `../plugins/data/en-levels` first, then
  run `go run ./tools/englishpacks levels --frequency <en-frequency dir> --words <en-words dir> --version YYYY-MM-DD
  --out ../plugins/data`.
- `en-course` (project, `course`; committed in `plugins/data/en-course`, CC BY-SA 4.0): the English [course](Courses)
  ≈ A1–B1 with a sounds-and-spelling start and 39 reading texts with German and Croatian translations (an English
  course translates into other languages only, contract 322); it names no words (the server fills the units from
  `en-levels` by the English topic labels, `server/internal/topics/labels/en.json`). Reviewed by agents acting as
  teachers of British English, not yet by a person (`REVIEW.md`).
- `en-decks` (project, `decks`; committed in `plugins/data/en-decks`, CC BY-SA 4.0): ten theme decks under Ready-made
  decks (survival words and phrases, numbers and time, family and people, food and drink, home and town, everyday
  verbs, describing words in pairs, British and American words, false friends for German and for Croatian speakers),
  603 words by `en-words` entry key, titled and explained in English, German and Croatian; reviewed by agents acting as
  teachers of British English to German- and Croatian-speaking adults, not yet by a person (`REVIEW.md`). The meanings
  the review found wrong are fixed in `gloss-overrides.tsv`. `go run ./tools/englishpacks decks --words <en-words dir>`
  checks every entry against an `en-words` build; the english-packs workflow runs it.
- `en-sentences-tatoeba-de` and `en-sentences-tatoeba-hr` (`go run ./tools/tatoeba english`): Tatoeba's English
  sentences with German or Croatian translations, filed under `en-words` through `en-forms`. Most English words have
  entries of several parts of speech (*house*, a noun and a verb): the `english` rules of
  `server/tools/tatoeba/rules.json` name the reading of the most frequent ones and break the other ties by a part-of-speech
  order (function words first, then the verb, the noun and the adjective). A negative contraction is read as its verb (*don't*: *do*, *won't*: *will*), and the other clitics
  after an apostrophe are no word (*I'm*: *I*, *Tom's*: *Tom*); frequent inflected forms go to their verb, not to a
  headword spelled the same (*am*: *be*, *came*: *come*, *used*: *use*; `preferLemmas`).

**Building them** (maintainers): label a pull request `english-packs` (or run the `english-packs` workflow by hand
once it is on the default branch; its `release` input names the release the zips' URLs point at, `data-<today>` by
default, such as `data-2026-12-25.1` for a second build on one day). It downloads the extracts named on `https://kaikki.org/dictionary/English/` and
`https://kaikki.org/dewiktionary/Englisch/`, reads each Wiktionary's licence page (and stops when it names no CC BY-SA
licence), records each file's URL, size and SHA-256 in its summary, downloads the pinned FrequencyWords list, builds
the packs (the five above, `en-frequency`, `en-hr-ai` and the two Tatoeba packs), writes the build report and the `remote-packs.tsv` lines (language `en`; gloss `-` except `de` and
`hr`) and uploads the pack folders as `english-packs`, the report with `review-sample.tsv` and `gaps.tsv` as `english-packs-report`
and the zips as `english-packs-release`. Locally, from `server/`:

```sh
go run ./tools/englishpacks build --enwikt kaikki.org-dictionary-English.jsonl.gz --dewikt kaikki.org-dictionary-Englisch.jsonl \
  --freq en_full.txt --version kaikki-YYYY-MM-DD --out /tmp/en-packs
```

The English grammar packs are committed, not built by the workflow: `en-grammar-de` (project, `grammar`, CC BY-SA 4.0)
holds 113 [grammar lessons](Grammar-lessons) of British English explained in German (seven sounds lessons with British
IPA, then ≈ A1–B2), built from `authored/` by `node scripts/build-grammar-pack.mjs --pack en-de`; `en-grammar-hr`
explains the same lessons with the same English examples in Croatian (`--pack en-hr`, built after it). Both were
reviewed by agents acting as teachers of English and native German or Croatian speakers, not yet by a person
(their `REVIEW.md`).

## Local-only packs

Data with an unclear or restrictive licence is never committed or bundled. Put it in the gitignored `plugins/data-local/` folder; `qinqin seed` imports it after the bundled packs. A pack is a folder with a `manifest.json` (`license` and `attribution` are required) plus its data file ([Data pack format](Data-pack-format)). Details: `plugins/data/README.md` and `docs/sources.md`, "Local-only data".

## Radicals and character components

The radical lookup uses data already bundled: Unihan's radical numbers (Chinese) and KANJIDIC2's classical radicals (Japanese). The parts come from **components packs**. The bundled Japanese one is derived from KanjiVG: for each kanji, the elements of its stroke-order drawing; it carries KanjiVG's licence text. Chinese decompositions (CHISE IDS and cjkvi-ids: GPL; Make Me a Hanzi: LGPL with an unverified chain) are **not bundled**; an operator can prepare a local-only pack with `scripts/prepare-ids-components.mjs` into `plugins/data-local/`. EDRDG's KRADFILE is a later option once its current licence statement has been checked.

## Frequency order and starter decks

"Most frequent first" and the starter decks (Top 500/1000/2000) are computed at request time from the frequency packs installed on the server. Japanese uses the bundled Jiten list (attribution shown on every starter deck). For Chinese no word frequency list with a clearly compatible licence was found (checked 2026-11-16): wordfreq's Chinese data includes word lists of unknown provenance, jieba's counts have no stated source, SUBTLEX-CH has unclear terms and the Leiden Weibo corpus is non-commercial, so these are local-only packs an operator may add. Unihan's and KANJIDIC2's character counts are character data, not word ranks, and are not used for this.

## Hanzi and kanji font packs

Font packs (Sans, Serif and Kai faces: Noto Sans/Serif SC, TC and JP, LXGW WenKai, Klee One, all SIL Open Font License 1.1) are never committed or built into the image. An administrator builds one with `npm --prefix scripts/fonts ci` and then `node scripts/prepare-font-pack.mjs --source <id> --out plugins/data-fonts/<id>`, from a pinned upstream file whose hash and licence text the script checks, and installs it like any pack (upload in Server admin → Packs, or `qinqin seed --packs plugins/data-fonts`). The slices are modified versions under the OFL, so they are renamed `qinqin <Face> <SC|TC|JP>`; each pack carries the original licence text and an attribution, and the Sources page credits it. Details: `docs/sources.md`, "Hanzi and kanji font packs".

The test photos of signs (the photo lookup's end-to-end fixtures, #467, and the journal's vertical test photo) are the project's own text (CC BY-SA 4.0) rendered with Noto Sans SC and JP from those same pinned files; the OFL puts no terms on documents made with a font. No photograph of unclear licence is committed. Details: `docs/sources.md`, beside Tesseract. The PDF fixtures of the Reader's PDF import (#469) are made the same way by `apps/web/e2e/fixtures/pdf/render.py`: the project's own text in Noto Sans SC (a subset embedded, or drawn as a scanned page), and a vertical Japanese page that names the Adobe-Japan1 font HeiseiMin-W3 without embedding any font data. Details: `docs/sources.md`, "PDF reading (pdf.js)". The video page's test video and subtitles (#470) are the project's own as well: a flat colour and a tone made by ffmpeg's test sources, and subtitle text written for the tests; no film or published subtitle is used.

## Example sentences (Tatoeba)

Tatoeba states that sentence text is CC BY 2.0 FR and that some sentences are also CC0 1.0. The tool keeps only sentences the export lists under those licences (and their English translations under the same test), drops orphaned, flagged, negatively reviewed, unsuitable, duplicate, too short or too long sentences, prefers sentences by native speakers and keeps at most a few per word; every threshold is in `server/tools/tatoeba/rules.json`. Readings are generated, never guessed: pinyin from CC-CEDICT, left out of a sentence when one of its words has several readings (a short list of defaults settles particles such as 了 and 的); kana from JMdict only where every word has one certain reading. The Sources page shows each pack's notice ("filtered by a program, readings generated, may contain errors"); each sentence in a pack's `sentences.json` carries its own credit (its Tatoeba id and owner as Tatoeba lists it, and the id and owner of its translation), each pack's `credits.tsv` lists the same for every sentence with its licence, and the manifest attribution links the published copy of that file. The app shows a small "Tatoeba · owner" credit under every Tatoeba sentence, linked to the sentence's page on Tatoeba (`https://tatoeba.org/en/sentences/show/<id>`), with the translation's owner; the credits travel on the sentences, also in the sentences data package (format 2), so they work offline. Tatoeba's audio is not used. [Translation exercises](Practice-and-drills#translation) (#307) show a sentence's English translation as the sentence to translate, with the same credit (the translation's owner, and after the answer the sentence's), and keep the credit with the exercise.

**Producing the packs** (maintainers, from `server/`, with access to downloads.tatoeba.org): re-read Tatoeba's downloads page and terms of use and replace the placeholder `licence.statement` in `server/tools/tatoeba/pin.json` with what they say (confirming that every row of `sentences_detailed` is CC BY 2.0 FR; `pin` and `build` refuse the placeholder), then

```sh
go run ./tools/tatoeba pin --licence-checked <YYYY-MM-DD>   # downloads into plugins/upstream/tatoeba/, records SHA-256 and dates
go run ./tools/tatoeba build                                 # writes plugins/data/{zh,ja}-sentences-tatoeba and a report
```

Review `plugins/upstream/tatoeba/sample-*.tsv` and `report-*.txt` (match rate, readings share, pack sizes), tune `rules.json`, rebuild, run `node scripts/check-sources.mjs`, commit `pin.json` and `rules.json`, and publish both packs as in [Refreshing a remote pack](#refreshing-a-remote-pack). The same pinned export, rules and dictionaries always give the same files; keep the downloaded archives, because Tatoeba replaces its export every week. A build without a pin is refused, and so is a pack file above 24 MiB unless `--allow-size` is given (recorded in `ATTRIBUTION.md`). Once `pin.json` is pinned, `node scripts/check-sources.mjs` requires both packs at the pinned export date. Details: `docs/sources.md`, "Example sentences (Tatoeba)".

## Character origins (Wiktionary)

The character origins (#230: a character's kind — pictogram, phono-semantic compound, … —, its components and a short explanation) come from the "Glyph origin" sections of English Wiktionary's Chinese entries, by way of the [kaikki.org](https://kaikki.org/dictionary/) extracts made with [wiktextract](https://github.com/tatuylonen/wiktextract). Wiktionary's text is CC BY-SA 4.0 (and GFDL); the pack `han-origins-wiktionary` is CC BY-SA 4.0 with the legal code as `LICENSE`, and every origin the app shows links its Wiktionary page, whose history lists the authors. The pack is **generated by `server/tools/wiktionary` and not committed yet**: it needs a machine that can reach kaikki.org. The record and the conversion rules are contract 71, the pack type and the entry route contract 74 (`docs/contracts/origins/`). The entry page of a character (and a course lesson's character card) shows its origin once the pack is installed, and nothing before.

**Producing the pack** (maintainers, from `server/`; #230 has registered the `origins` pack type): read kaikki.org's pages (https://kaikki.org/dictionary/ and https://kaikki.org/dictionary/rawdata.html) and Wiktionary's licensing page (https://en.wiktionary.org/wiki/Wiktionary:Copyrights), replace the placeholder `licence.statement` in `server/tools/wiktionary/pin.json` with what they say (every command refuses the placeholder), check the Chinese extract's URL there against the download link on https://kaikki.org/dictionary/Chinese/, then

```sh
go run ./tools/wiktionary pin --licence-checked <YYYY-MM-DD> --extract Chinese --extract-date <the extraction date kaikki.org states>
go run ./tools/wiktionary origins    # writes plugins/data/han-origins-wiktionary and plugins/upstream/wiktionary/han-origins-wiktionary.report.md
```

Read the report (records by kind, entries without a recognised glyph origin and their templates, repeated characters), check a sample of `origins.jsonl` against the Wiktionary pages, run `node scripts/check-sources.mjs`, commit `pin.json`, and publish the pack as a remote pack ([Refreshing a remote pack](#refreshing-a-remote-pack)). The same pinned extract always gives the same files; keep the downloaded extract, because kaikki.org replaces it regularly. Once `pin.json` pins the Chinese extract, `check-sources` and the Go tests require the pack at the extract date.

**Any language:** `go run ./tools/wiktionary dictionary --extract <name> --id <pack-id> --name <title>` converts another pinned extract (add it to `pin.json` with its kaikki.org name, language code and URL, then `pin --extract <name>`) into a dictionary pack in the `json` format under `plugins/upstream/wiktionary/packs/`, which `qinqin seed --packs` or an upload installs. Nothing of it is bundled in v0.10.0 (#201).

## Word families (Wiktionary)

The word families on the entry page (*Fahrer*, *Fahrt*, *Abfahrt* from *fahren*; `docs/contracts/families/`) come from
the word family packs `de-families`, `ru-families`, `es-families`, `pt-families`, `fr-families` and `it-families` (remote packs, CC BY-SA 4.0). The
`family-packs` workflow builds them with `go run ./tools/familypacks build --language <code>` from kaikki.org's
extract of English Wiktionary's entries of each language (https://kaikki.org/dictionary/German/ and the like): a link
"word from source" is taken from the word's etymology templates that split it into words ({{af}}, {{compound}}, the
base of {{suffix}} and {{prefix}}, {{ety|…|:af|…}}), from its meanings that name a derivation ("agent noun of",
"female equivalent of") and from the source's "Derived terms". Both words must be dictionary words of the extract, the
source no function word, and a particle verb is not linked to its particle. The build of 2026-12-24 kept about 82,000
German links, 34,000 Russian, 34,000 Spanish and 19,000 Portuguese, that of 2026-12-29 about 46,000 Italian and 27,000 French (a single letter is no root); Lithuanian and Malay gave under 2,000 each and get
no pack. Each pack's report (in the workflow's summary) lists the largest families and sample words. The server walks
the links per entry (`GET /api/entries/{id}/families`) and ranks a family's words by the installed frequency pack.

To refresh them: run the workflow (Actions, or label a pull request `family-packs`), read the reports, upload the zips
of `family-packs-release` to the data release it names and commit its pin lines ([Refreshing a remote
pack](#refreshing-a-remote-pack)).


## Sayings and idioms (Wiktionary)

The Sayings page and the sayings on the entry page (*画蛇添足*, *一石二鳥*, *nicht die Bohne*;
`docs/contracts/sayings/`) come from the saying packs `zh-sayings`, `ja-sayings`, `ko-sayings`, `de-sayings`,
`es-sayings`, `pt-sayings`, `ru-sayings`, `lt-sayings`, `ms-sayings`, `en-sayings`, `fr-sayings` and `it-sayings` (remote packs, CC BY-SA 4.0). The
`saying-packs` workflow builds them with `go run ./tools/sayingpacks build --language <code>` from kaikki.org's
extract of English Wiktionary's entries of each language: the entries Wiktionary files as Chinese chengyu (Mandarin
senses) or Japanese yojijukugo, the proverbs, and the phrases of several words with a meaning tagged idiomatic (in
English, no phrasal verbs, and verbs and nouns of three words or more). Each keeps its reading, its literal meaning
(the etymology's "Literally, “…”"), its meanings in English, up to three examples with a translation and, where the
etymology tells it, its origin (a Chinese chengyu adds its story). The build of 2026-12-25 kept about 7,400 English
sayings, 7,000 Chinese, 3,400 Spanish, 1,200 Portuguese, 1,200 Japanese, 1,200 German, 320 Russian, 100 Korean, 80
Malay and 24 Lithuanian; that of 2026-12-29 about 830 Italian and 490 French (English Wiktionary tags few French idioms). Few chengyu have a literal meaning in Wiktionary; the page shows their characters' meanings
instead. Vulgar and offensive sayings are labelled Rude and listed last.

To refresh them: run the workflow (Actions, or label a pull request `saying-packs`), read the reports, upload the zips
of `saying-packs-release` to the data release it names and commit its pin lines ([Refreshing a remote
pack](#refreshing-a-remote-pack)).

## Words that go together (Wiktionary, JMdict)

The phrases under **Words that go together** on the entry page and in the collocation drill (*eine Entscheidung
treffen*, 打电话, 電話を切る; `docs/contracts/collocations/`) come from the collocation packs `zh-collocations`,
`ja-collocations`, `de-collocations`, `es-`, `pt-`, `fr-`, `it-`, `ru-`, `en-`, `lt-` and `ko-collocations` (remote
packs, CC BY-SA 4.0). The `collocation-packs` workflow builds them with
`go run ./tools/collocationpacks build --language <code> --input <file> [--frequency <pack folder>]`:

- **Chinese** from kaikki.org's extract of English Wiktionary's Chinese entries (https://kaikki.org/dictionary/Chinese/):
  a short usage example of a word (at most 8 characters, two pinyin words, the word at its start or end) is a phrase,
  the rest of it the partner (解决问题 under 问题 and under 解决). Sentences, dialect examples, idioms written as one
  word and names (capitalised pinyin) are left out.
- **Japanese** from JMdict: an expression made of a noun, を, が or に and a verb that are both JMdict words (電話を切る,
  気が合う), under the noun and under the verb, with its reading and its first two English meanings. Some of them are idioms.
- **German** from German Wiktionary's "Charakteristische Wortkombinationen" sections, read from the pages-articles dump
  (https://dumps.wikimedia.org/dewiktionary/; kaikki.org's German extract does not carry them): each combination that
  holds the word (*eine Entscheidung treffen*, *Kaffee trinken*), under the word and, when the partner has a German
  entry, under the partner. Names, places and lists of function words are left out.
- **Spanish, Portuguese, French, Italian, Russian, English and Lithuanian** from kaikki.org's extracts of English
  Wiktionary (https://kaikki.org/dictionary/<Language>/): a usage example (not a quotation) of 2 to 4 words without
  punctuation that holds the word (or one of its forms) once and exactly one other word that is no function word
  (*llamar la atención*, *банковский счёт*, *lampe de poche*), under the word and under the partner. The word must be
  in the language's frequency pack (`--frequency`; not for Lithuanian, whose list is short), which leaves out the rare
  and technical entries; senses marked vulgar or offensive and examples with a vulgar English translation are left out.
  Russian and Lithuanian phrases drop the stress marks, which the reading keeps.
- **Korean** from the Basic Korean Dictionary (한국어기초사전, NIKL, CC BY-SA 2.0 KR; the export pinned by
  `server/tools/koreanpacks/pin.json`): its phrase examples (용례 of type 구) of two words that hold the word, a noun
  with its particle (의견을 밝히다, 손을 빌리다), under the word and under the partner. The derived pack is shared under
  CC BY-SA 4.0, a later version with the same licence elements.

The new languages list at most 30 phrases a word: its own first, then the phrases it partners, the most frequent other
word first (by the frequency pack).
The build of 2026-12-25 kept about 9,600 Chinese, 9,000 Japanese and 193,000 German rows (a phrase counts once under
its word and once more under its partner when that is a word of the source); a local build on 2026-12-29 kept about
380,000 Korean, 15,600 Russian, 10,900 English, 4,300 French, 2,000 Italian, 1,700 Spanish, 1,000 Lithuanian and 550
Portuguese rows. English Wiktionary has few short Portuguese and Spanish examples, so those packs are small.
Each pack's report (in the workflow's log) counts what was kept and dropped and why, with a sample.

To refresh them: run the workflow (Actions, or label a pull request `collocation-packs`), read the reports and samples,
upload the zips of `collocation-packs-release` to the data release it names and commit its pin lines ([Refreshing a
remote pack](#refreshing-a-remote-pack)).
## Historical character forms (Wikimedia Commons)

The oracle bone, bronze, seal and clerical script drawings under a character's origin (#312) come from Wikimedia Commons' [Ancient Chinese characters project](https://commons.wikimedia.org/wiki/Commons:Ancient_Chinese_characters_project). The licence of each Commons file is its own, so it is read from the file's own page when a snapshot is taken: only public domain, CC0, CC BY and CC BY-SA 2.0-4.0 files are kept, each with its author, licence and file page in `forms.tsv`, and the app shows that credit with the drawing. The pack `glyph-forms` is a remote pack, versioned by the snapshot date; its `ATTRIBUTION.md` counts the drawings by licence and lists what was left out and why, and `REPORT.md` gives the coverage of HSK 1-4 and JLPT N5-N3. Format and route: `docs/contracts/glyph-forms/`. Details: `docs/sources.md`, "Historical character forms".

**Taking a new snapshot** (maintainers): run the `glyph-forms` workflow by hand (Actions → glyph-forms → Run workflow) or label a pull request `glyph-forms`, or locally from `server/` with the remote packs fetched (`make data`, for Unihan's variants) and Commons reachable:

```sh
go run ./tools/glyphforms                 # writes plugins/data/glyph-forms (about 75 minutes: at most one request per 0.2 s, and Commons answers about one drawing a second)
```

The workflow uploads the pack folder as the artifact `glyph-forms` and its release zip as `glyph-forms-release`, and shows `REPORT.md`, `ATTRIBUTION.md` and the `remote-packs.tsv` line that pins the zip (to a `data-<run date>` release) in its summary. Read both, look at a sample of drawings, replace the `glyph-forms` line of `plugins/data/remote-packs.tsv` with the new one, and upload that run's `glyph-forms.zip` to the release, as in [Refreshing a remote pack](#refreshing-a-remote-pack). Commons changes, so only the zip of the same run matches its pin. The run pins to `data-<run date>`: when that release already serves a `glyph-forms.zip`, run it on another day or pin by hand to a new tag (`datapacks pack --release`).

## Pitch accents from Wiktionary

A second Japanese pitch-accent pack, `wiktionary-pitch` (#451), takes the Tokyo accent that Wiktionary's Japanese entries state (the `acc=` number of the `ja-pron` template) and nothing else of Wiktionary. It reads the templates from [Wikimedia's dump](https://dumps.wikimedia.org/enwiktionary/) of English Wiktionary (the `pages-articles` file). Wiktionary's text is CC BY-SA 4.0 (and GFDL); the pack is CC BY-SA 4.0 with the legal code as `LICENSE`, credits "Wiktionary contributors" with the dump date and URL, and is shared under the same licence (ShareAlike). The pack is **a remote pack** (#421): built from the Wikimedia dump of 2026-12-01 (pinned in `scripts/wiktionary-pitch.pin.json`, SHA-256 `beceef25e518abf8f5df86368da2523cc10d060e545c7fb9efdd7878769b9921`). It holds 47,515 rows from 54,280 Tokyo accents in 65,427 `ja-pron` templates on 178,702 Japanese pages; 723 compound or phrase accents and 132 accents of other places were left out, nothing else.

**Which accent you see.** With both packs installed, each reading takes the accents of the first pack by id that has it, whole: `unidic-pitch` before `wiktionary-pitch`. UniDic's accent is shown wherever UniDic has the reading, also when Wiktionary gives another; Wiktionary fills the readings UniDic lacks (many loanwords and compounds). Under the pitch line the entry page and cards credit each pack a word's readings came from. To prefer Wiktionary, uninstall `unidic-pitch` (Admin → Packs).

**Rebuilding the pack** from a newer dump (maintainers, from the repository root; needs curl, sha1sum, sha256sum, bzip2 and node; the dump is about 10 GB unpacked): read https://dumps.wikimedia.org/legal.html and Wiktionary's licensing page (https://en.wiktionary.org/wiki/Wiktionary:Copyrights) and replace the placeholder `licence.statement` in `scripts/wiktionary-pitch.pin.json` with what they say (the script refuses the placeholder). Pick a finished dump on https://dumps.wikimedia.org/enwiktionary/ (its date is the folder name), then

```
scripts/fetch-wiktionary-pitch.sh --pin <YYYYMMDD> --licence-checked <YYYY-MM-DD> --repin   # downloads the dump, checks Wikimedia's SHA-1, writes the pin
scripts/fetch-wiktionary-pitch.sh    # writes plugins/data/wiktionary-pitch and prints the counts
```

The pin step never replaces a pinned dump without `--repin`. Check the counts (accents taken, dropped by reason) and a few words against Wiktionary, run `node scripts/check-sources.mjs`, commit the pin, and publish the pack as in [Refreshing a remote pack](#refreshing-a-remote-pack); `qinqin seed` then installs it like `unidic-pitch`. Keep the downloaded dump (in `plugins/upstream/wiktionary/`), because Wikimedia keeps only the recent dumps. `check-sources` and the Go tests require the pack at the pinned dump date.

## The natural voice (Kokoro speech packs)

The natural voice speaks with hexgrad's **Kokoro-82M** models: v1.0 for Japanese (`kokoro-ja`, voices `jf_alpha` and
`jm_kumo`) and v1.1-zh for Chinese (`kokoro-zh`, voices `zf_001` and `zm_010`), in onnx-community's ONNX conversions at
fixed commits, under the **Apache License 2.0**. The Japanese pack also holds jpreprocess's build of the naist-jdic
dictionary (Nara Institute of Science and Technology, BSD-3-Clause style), so its licence reads "Apache-2.0 AND
BSD-3-Clause". The packs are never committed, bundled or in the image: the server downloads the pinned files when an
administrator installs them ([Data packs on the server](Admin-data-packs#the-natural-voice-speech-packs)), and each
carries `LICENSE`, `ATTRIBUTION.md` and, for Japanese, the dictionary's notices.

- **Training data credits** (quoted from the model cards in each pack's `ATTRIBUTION.md` and on the Sources page):
  Kokoro v1.0 was trained in part on CC BY audio, Koniwa (`tnc`, CC BY 3.0) and SIWIS (CC BY 4.0); the Chinese data of
  v1.1-zh was granted by LongMaoData.
- **Synthetic training audio:** both model cards say synthetic audio made with other speech models entered the
  training mix. That is a note on provenance, not a licence term on you; it is stated, not hidden.
- **The code that runs them:** the speech front ends in the server are a Go port of misaki (Apache-2.0, its Chinese
  rules from PaddleSpeech, its Japanese path from cutlet, MIT) and keep Apache-2.0, an exception to qinqin's AGPL code;
  the speech engine (AGPL-3.0-or-later) uses jpreprocess (BSD-3-Clause) and `ort` (MIT OR Apache-2.0), and the image's ONNX Runtime
  (MIT) comes with abseil-cpp (Apache-2.0), protobuf (BSD-3-Clause, with utf8_range, MIT) and re2 (BSD-3-Clause).
  The image carries their licence texts in `/usr/share/licenses/qinqin-speech/`.
- **Left out on purpose:** misaki's word list `ja_words.txt` (no stated source), the phrase tables of pypinyin and
  phrase-pinyin-data (scraped and partly from CC-CEDICT) and sherpa-onnx's repack (it carries GPL espeak-ng data).
  Chinese readings come from the card or your installed dictionaries. Supertonic was not taken: its model licence
  (OpenRAIL-M) restricts use.

The voices were graded C (Japanese) and D (Mandarin) when they were first checked; the owner accepted them as a model
to compare your speech with. Details and the pinned files: `docs/sources.md`, "Speech packs (natural voice)", and
`LICENSING.md`.

## The natural voice (Piper voices)

German, English, Spanish, European Portuguese and Russian speak with **Piper** voices from `rhasspy/piper-voices` at
a fixed commit, one pack per voice: `piper-de-kerstin` (female; CC0 recordings, trained from a base model on NVIDIA's
Hi-Fi TTS, CC BY 4.0), `piper-de-thorsten` (male; Thorsten-Voice by Thorsten Müller, CC0), `piper-en-cori` (British,
female; Cori Samuel's LibriVox recordings in Hi-Fi TTS, CC BY 4.0), `piper-es-davefx` (male; CC0), `piper-pt-tugao`
(female; CC0 recordings, Hi-Fi TTS base, CC BY 4.0), `piper-ru-denis` (male; CC0) and `piper-ru-natasha` (female; SOVA
TTS by Virtual Assistant, LLC, and the Hi-Fi TTS base, CC BY 4.0). Each voice was checked against its model card for a permissive licence
over its whole training chain. Like the Kokoro packs they are never committed, bundled, in the image or in a release:
the server downloads them when an administrator installs them, and each carries its licence texts, an
`ATTRIBUTION.md` and the voice's model card. One pack per voice means a single voice can be removed on its own.

- **The code that runs them:** the speech engine reads text into phonemes with Alpine's **espeak-ng**
  1.52 (GPL-3.0-or-later, with pcaudiolib, GPL-3.0-or-later, and alsa-lib, LGPL-2.1-or-later), which qinqin's
  AGPL-3.0-or-later code allows ([record 0012](https://github.com/Elaktrato/qinqin/blob/develop/docs/architecture/0012-server-speech-engine.md)).
  The step from phonemes to a voice's input is qinqin's own Go code.
- **No voice:** Croatian, Lithuanian, Malay and Korean have no Piper voice with a clean licence, so they use the AI
  voice or the device voice. Voices left out for their licence: Russian `irina` (unknown) and `ruslan` (non-commercial).

Details and the pinned files: `docs/sources.md`, "Speech packs (natural voice)", and `LICENSING.md`.

## Credits and the Sources page

The Sources page is public because the CTI Legal Notice asks that the source be shown where the content is, and every credit should be reachable by anyone; its API calls (`GET /api/dictionaries`, `/api/frequency-packs`, `/api/schemes` and the other pack lists) are public too. It is built from data, not hard-coded text:

- **Packs**: each installed pack's manifest `license`, `attribution` and optional `notice`. The notice is plain text: paragraphs separated by a blank line, links only as `[text](https://…)` (https only; anything else stays plain text), at most 4,000 bytes. The server validates it on import (`server/internal/pack/notice.go`) and the page renders it with `apps/web/src/lib/sources/notice.ts` (no HTML).
- **Features**: a core feature lists the third-party material it ships or fetches in the optional `sources` of its definition (`FeatureDef.sources`, `apps/web/src/lib/features/*/manifest.ts`, collected by `apps/web/src/lib/features/defs.ts`), each a `SourceCredit` with `name` and optional `url`, `license`, `attribution`, `notice`, `licenseTexts` and `lang` (`apps/web/src/lib/sources/credits.ts`). The page shows them under the feature's name.
- **Core**: material built into the app itself, shared by several features, is listed once in `apps/web/src/lib/sources/coreCredits.ts`. A licence text that ships with the app goes into `apps/web/static/` and is named in the credit's `licenseTexts`.
- **Natural voice** (`/sources#sources-speech`): the speech packs the server speaks with (from `GET /api/speech`, for a signed-in visitor) and the models, front ends and engine behind them, listed in `speechCredits` in `apps/web/src/lib/sources/coreCredits.ts`. A test keeps that list and the "Speech packs" section of `docs/sources.md` naming the same credits.

**Adding a credit:** for a pack, set `license` and `attribution` (and a `notice` if one line is not enough) in its `manifest.json` and add a row to `docs/sources.md`; for a feature, add an entry to its definition's `sources`; for the app itself, add it to `coreCredits.ts`. `node scripts/check-sources.mjs` keeps packs and docs honest (every pack has a non-empty `license` and `attribution`, every bundled pack is named in `docs/sources.md`, every pack the docs name exists, every `notice` is valid, and each Russian and Portuguese pack keeps one language pair or no meanings at all, as `RUSSIAN_PACKS` and `PORTUGUESE_PACKS` declare it); CI runs it with the scripts' tests (`node --test scripts/*.test.mjs`).

## Related

[Dictionary data model](Dictionary-data-model), [Searching and entries](Searching-and-entries), [Stats and heatmap](Stats-and-heatmap).
