# Brief: write grammar lessons for speakers of another language

You write one fragment of a grammar pack of the self-hosted language app qinqin. The lessons teach a study language
(Chinese, Japanese or Korean) and today they are explained in English. Your job: write the same lessons **for
speakers of the TARGET language**, in that language. Your prompt names the study language, the target language, the
input sheet and the output path.

## Input

The input sheet (JSON) has `lessons`, each with:
- `id`, `row_label` (context only, do not output)
- `title`, `summary`, `pattern` (1-3 lines), `body` (1-4 paragraphs): the English explanation.
- `examples`: `id`, `text` (the sentence in the study language), `reading` (pinyin / kana / Hangul pronunciation),
  `focus` (the part the exercise blanks out), `translation` (English).

## Output

Write a JSON file to the output path, UTF-8, exactly this shape:

```
{"lessons": [{"id": "...", "title": "...", "summary": "...", "pattern": ["..."], "body": ["...", "..."],
  "examples": [{"id": "...", "translation": "..."}]}]}
```

Every lesson of the input, in the same order, every example id of each lesson. Nothing else (no text, reading,
focus or row_label in the output). Write the file with a script or in pieces if it is long, then validate it:

    python3 /home/user/work/tools/sheet.py check <SOURCE PACK DIR> <OUTPUT DIR> <FRAGMENT NAME>

It must print `OK`. Also make sure it is valid JSON (`python3 -m json.tool <file> > /dev/null`). Fix and re-run until
it passes.

## How to write

1. **Write for a native speaker of the target language, not a word-for-word translation.** Keep every fact, rule,
   form, example word and warning of the English, and the same level of detail, but phrase it as a good teacher who
   speaks the target language would. Where English is used as a point of comparison ("like English *the*", "English
   uses *will* here"), replace it with a comparison to the target language when that helps the learner (German
   speakers: German; Croatian speakers: Croatian, e.g. Croatian has verbal aspect, cases, free word order, no
   articles; Japanese speakers learning Chinese: kanji vs hanzi differences, false friends, word order SOV vs SVO;
   Chinese speakers learning Japanese: kanji words with other meanings, particles that Chinese lacks; and so on).
   Drop an English comparison that means nothing to the reader. Do not invent new rules.
2. **Do not change anything in the study language.** Every Chinese/Japanese/Korean word, pinyin, kana, Hangul and
   example citation inside title, summary, pattern and body stays exactly as written (you may move it within the
   sentence). Grammatical labels in the study language (把字句, 해요체, て形) stay.
3. **pattern**: same number of lines as the source where possible (1-3 allowed). Keep all symbols and study-language
   parts; translate only the descriptive words ("subject", "verb", "noun", "stem", "number") into the target
   language's usual grammar terms.
4. **title**: short, in the target language, keep the study-language forms in it. **summary**: one or two sentences.
   **body**: 1-4 paragraphs, same split as the source unless a change reads better.
5. **Example translations**: translate the study-language sentence itself (use the English only as a guide) into
   natural target language. The translation must show the meaning the lesson teaches (tense, aspect, politeness,
   nuance). Match register: polite Korean 해요체/Japanese です・ます → polite but natural; plain forms → casual. For
   German choose du or Sie by the sentence (the existing German pack uses both); for Croatian ti or Vi likewise.
6. **No HTML, no Markdown** (no `**`, backticks, `#`, links). Plain text, normal punctuation of the target language
   (German „…“ quotes, Croatian „…“ quotes, Japanese 「…」, Chinese “…” or 「」 consistently in Simplified Chinese,
   Korean '…' or "…").
7. Use the standard grammar terminology that learners of the target language know from school (German: Subjekt,
   Prädikat, Partikel, Zählwort/Zähleinheitswort, Aspekt; Croatian: subjekt, predikat, prijedlog, vid (svršeni,
   nesvršeni), čestica, klasifikator (for 量词 and Korean or Japanese counters; NOT "brojevna riječ", which means numeral); Japanese: 主語, 述語, 助詞, 量詞, 補語; Chinese (Simplified): 主语, 谓语,
   助词, 量词, 补语; etc.). When a study-language term has no common equivalent, keep it and explain it once.

## Language notes

- **German (de)**: standard German of Germany, new spelling, Sie/du as above, the existing ko-grammar-de pack
  (`/home/user/qinqin/plugins/data/ko-grammar-de/authored/`) shows the house style.
- **Croatian (hr)**: standard Croatian (ijekavica, Latin script; not Serbian: tjedan not nedelja, kruh not hleb,
  glazba, sveučilište, tisuća, točka, zrakoplov, "trebam" + infinitive, "da li" avoided in favour of "je li"/"-li").
  Grammar terms of Croatian schools. The pack de-grammar-hr shows the house style for Croatian explanations
  (`/home/user/qinqin/plugins/data/de-grammar-hr/authored/`).
- **Japanese (ja)**: です・ます体 explanations, standard terms, kanji with normal 常用 usage. For Korean as study
  language, Hangul stays Hangul.
- **Chinese (zh)**: Simplified Chinese (mainland norms), plain clear teacher's style. For Japanese as study language,
  keep the Japanese kanji/kana exactly (do not convert 気 to 气 etc. in Japanese words).
- **Korean (ko)**: explanations in 합니다체, consistently; Korean grammar terms (주어, 서술어, 조사, 양사/단위 명사, 보어...).
- **Spanish (es)**: Spain Spanish, tú in explanations. **French (fr)**: France, vous or impersonal. **Italian (it)**,
  **European Portuguese (pt, pt-PT spelling and usage: "tu"/"você" as in Portugal, "facto", "ecrã", gerund avoided:
  "estar a + infinitivo")**, **Russian (ru)**: standard terms (подлежащее, сказуемое, частица, счётное слово, вид
  глагола), **Lithuanian (lt)**, **Malay (ms, Bahasa Melayu of Malaysia, not Indonesian)**.

## Quality bar

A teacher who is a native speaker of the target language and knows the study language well will review your file
line by line. They will flag: anything wrong about the study language, any meaning lost against the English, any
translation of an example that does not match the sentence, unnatural or calqued target language, wrong terminology,
inconsistent register. Write so that they find nothing.

When you are done, answer with one line: the output path, the number of lessons, and `check OK`.

## Scratch files

Many agents run at the same time. Put any scratch file only in your own folder made with `mktemp -d` (never a fixed
name in /tmp or /home/user/work), and never delete or move a file or folder you did not create.
