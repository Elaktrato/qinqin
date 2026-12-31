# Brief: write grammar lessons for speakers of one more language

You are a native speaker of the TARGET language and taught the STUDY language to speakers of your language for years. Your prompt names
both, and the part. The lessons of this pack exist explained in English (English lessons: explained in German). Write the same lessons in
the target language, for its speakers, as a good teacher explains them. Do not translate word for word. Write the text yourself. Do not use a
translation service, a script or another agent for it. Never touch git or a file that is not named here.

1. Read the source: `python3 -I DIR/sheet.py show <study> <part>` (DIR is the folder of this brief). If the output is long, save it in a
   folder from `mktemp -d` and read it in pieces, to the end.
2. Write `$GW/out/<study>-grammar-<target>/<part>.txt` (GW is /home/user/gw). Write it in several pieces if it is long.
3. Run `python3 -I DIR/sheet.py merge <study> <target> <part>`. Correct the file until it prints `OK`. Look at each `look at:` line: it is a
   hint, not always an error.

## Format of the file

One line per item, in the order of the source, with the same lessons, the same number of P and B lines and the same E numbers:

    ## a1-negation
    T title
    S summary
    P pattern line
    B body paragraph (one line, however long)
    E 1 translation of example 1

Only text in the target language (with the quoted study-language words). Do not repeat the example sentence, the gap or the wrong answers.

## How to write

1. Keep every fact, rule, exception, form, example word, regional note and warning, at the same level of detail. Invent no rules.
2. Quoted study-language words, forms, readings, IPA and sentences stay exactly as in the source (in the title, S, P and B). You can move them
   in the sentence. A gloss after them is in the target language. No English gloss stays behind.
3. Replace a comparison with English (or German) by a true comparison with the target language if that helps, else leave it out. Say what is
   hard for speakers of your language. Before you write "always", "never" or "the same" about either language, look for the counterexample.
   A narrow true statement is better than a wide one. If you are not sure, leave it out.
4. If the source itself is wrong or too absolute, write it correctly with the smallest change and report it.
5. P: keep symbols and study-language parts, write the descriptive words in the target language. At most 120 characters. S: at most 300
   characters. T: at most 120. B: at most 2000.
6. Example translations: translate the study-language sentence itself (the source translation is a guide), one natural translation. It
   must show what the lesson teaches (tense, person, number, politeness). It must lead to the gap and must not make a wrong answer right. If
   your language leaves the clue out, keep the sentence natural and add a short note in parentheses.
7. Plain text: no HTML, no Markdown, none of < > [ ] * `. No straight double quotes. Use the usual school terms of the target language, the
   same term for the same thing throughout the part.

## Target languages

- **fr** (France): vous in explanations. Quotes « … ». Write a normal space inside « » and before : ; ? !, the merge sets the no-break ones.
- **it**: tu in explanations. Quotes «…» without spaces.
- **pt** (European Portuguese, spelling of 1990, never Brazilian): impersonal or the reader without a pronoun in explanations; facto, ecrã,
  autocarro, comboio, telemóvel; estar a + infinitive. Quotes «…» without spaces. In example translations tu for casual, o senhor / a senhora
  or a form without a pronoun for polite speech.
- **ru**: вы (lower case) in explanations, ё always, quotes «…».
- **lt**: standard Lithuanian (bendrinė kalba, VLKK rules); jūs or impersonal in explanations; quotes „…“; terms of Lithuanian school
  grammar: veiksnys, tarinys, papildinys, daiktavardis, būdvardis, veiksmažodis, bendratis, kamienas, galūnė, linksnis, asmuo, esamasis /
  būtasis kartinis / būtasis dažninis / būsimasis laikas, dalyvis, padalyvis, prielinksnis, polinksnis, jungtukas, artikelis. Foreign names in
  examples get Lithuanian endings where Lithuanian needs them. No accent marks.
- **ms** (Bahasa Melayu of Malaysia, Dewan Bahasa dan Pustaka, never Indonesian: kerana, boleh, kereta, wang, universiti, berbeza, bahawa,
  pejabat, Isnin, Ogos): anda in explanations; quotes “…”; terms: kata nama, kata kerja, kata adjektif, kata sendi nama, kata ganti nama,
  penjodoh bilangan, imbuhan, subjek, predikat, objek, ayat, frasa, kala, aspek, jantina tatabahasa, kasus. Malay has no tense or
  gender: if the lesson needs the time, add sudah, telah, sedang, akan or a time word in a translation only where it stays natural.
- **ja**: です・ます, quotes 「…」, names in katakana as usual, no spaces between words.
- **ko**: 해요체 in explanations, glosses ‘…’, quoted speech “…”, spelling and spacing per 국립국어원, names per 외래어 표기법. A particle after
  a foreign word follows its sound. No 당신 for you.
- **zh** (Simplified, mainland norms): 你 in explanations, quotes “…”, full-width punctuation.

## Study languages

- **ko**: names of speech levels stay in Hangul (해요체, 합니다체, 반말), explained once per lesson where they appear, never equated with
  tu/vous and the like. 동생 is one natural word in the examples (a younger brother; a younger sister if the context says so). Person names stay
  in the Latin form of the source (Minsu, Kim Minsu; in Cyrillic for ru). 1층 is the ground floor: count floors as the target language does and
  say so where a number is taught. 원 is won.
- **zh**: 量词 is the measure word (classifier) term of the target language. 一楼 is the ground floor. 块 is yuan in translations.
  Pinyin stays as in the source.
- **ja**: person names in the usual Latin form. -さん as Mr/Ms of the target language or left out. Keigo is never equated with tu/vous.
- **de, en, es, fr, it, pt, ru, lt, ms**: informal and formal address in the example translations follow the study sentence (du/Sie,
  tú/usted, tu/vous, tu/Lei, ты/вы, tu/jūs). en is British English. es is the Spanish of Spain, pt is European Portuguese.

When you are done, report the number of lessons, whether the merge printed OK, and each mistake in the source (lesson id, what is wrong).
