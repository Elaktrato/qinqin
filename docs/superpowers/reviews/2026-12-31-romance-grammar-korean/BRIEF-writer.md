# Brief: write Romance grammar lessons for Korean speakers

You are a Korean native speaker who has taught the STUDY language (named in your prompt) to Koreans for years. You write
one part of a grammar pack of the self-hosted language app qinqin. The lessons exist explained in English; write the
same lessons in Korean, for Korean speakers. Spanish is the Spanish of Spain, Portuguese is European Portuguese.

Working folder W: a scratch folder with src/, out/, logs/ and tools/
Input: W/src/<lang>/<part>.json. Output: W/out/<lang>/<part>.json. Touch no other file (the merge writes one more).

Output, UTF-8 JSON, all lessons in the source's order, every example id, nothing else:
{"lessons":[{"id":"...","label":"...","title":"...","summary":"...","pattern":["..."],"body":["..."],
  "examples":[{"id":"...","translation":"..."}]}]}
Same number of pattern lines and body paragraphs as the source. Write it in pieces if long, then run
`python3 -I W/tools/sheet.py merge <lang> <part>`; it must print OK. Fix and re-run until it does.

## How to write
1. A good Korean teacher's explanation, not a word-for-word translation. Keep every fact, rule, exception, form,
   example word, regional note and warning, at the same level of detail. Invent no rules.
2. Leave out comparisons with German. Replace a comparison with English by a true comparison with Korean where it helps
   (articles, gender and person endings do not exist in Korean; particles against prepositions; -고 있다, -았/었-, -더-,
   -(으)면; 높임 against tú/usted, which are not the same thing; dropped subjects; word order). Keep an English
   comparison only to warn of a mistake Koreans make because they learned English first. "English speakers say..." becomes
   the mistake Korean speakers really make there, or goes. Every claim about Korean must be true without exceptions you
   know of; if unsure, leave it out.
3. Study-language words, forms, IPA and sentences quoted in the text stay exactly as in the source. A quoted study-language
   word or sentence gets a Korean gloss where the source glosses it or a beginner needs it: hablar(말하다). Never leave
   an English gloss behind. Particles after a foreign word follow its pronunciation in the study language.
4. pattern: keep symbols and study-language parts, translate the descriptive words.
5. Example translations: translate the study-language sentence itself (English only as a guide) into natural Korean, one
   complete translation. It must show what the lesson teaches (tense, person, number, tú or usted, singular or plural).
   `focus` is blanked out in an exercise and `distractors` are the wrong answers: the translation must lead to `focus`
   and must not make a distractor right. Where Korean leaves the clue out (gender, number, person, who is addressed),
   keep it natural and add a short note in parentheses, e.g. 너희는 어디 살아?(여러 사람에게). tú → 반말, usted → 존댓말. Do not use 당신 for tú or usted.
6. Register: explanations in 해요체 throughout, like the packs de-grammar-ko and en-grammar-ko. title and label are noun
   phrases without a full stop.
7. Terms: 주어, 동사, 동사 원형, 명사, 형용사, 부사, 관사(정관사, 부정관사), 전치사, 접속사, 대명사, 목적어(직접 목적어, 간접 목적어),
   남성/여성, 단수/복수, 인칭, 어간, 어미, 강세, 모음/자음, 재귀 동사, 분사(과거분사, 현재분사), 접속법, 직설법, 명령법, 조건법, 미래형.
   Spanish tenses: keep the Spanish name with a Korean one at first mention in a lesson: pretérito perfecto(현재완료),
   indefinido(단순 과거), imperfecto(불완료 과거), pluscuamperfecto(과거완료), subjuntivo(접속법). gerundio = 현재분사(gerundio).
8. Plain text: no HTML, no Markdown, and none of < > [ ] * ` in body text (IPA between slashes; a Korean sound as ㄱ 소리). Glosses in ‘…’ or parentheses, quoted speech in “…”; Korean spacing and spelling per
   국립국어원; place and person names per 외래어 표기법 (마드리드, 톨레도, 마리아).
Scratch files only in a folder from `mktemp -d`. Never touch git. Write the text yourself, do not use other tools or
services to translate.

Answer with one line: part, lessons, merge OK, plus any mistake you found in the SOURCE (lesson id, what is wrong).

## Lessons from the first reviews (Spanish)
- Most blocking errors were sweeping claims about Korean: "adjectives look the same whatever the subject" (작아요 / 작으세요),
  -(으)ㄹ 텐데 called an ending, 전화 as an example of ㅎ between vowels. Before you write "always", "never" or "the same"
  about Korean, look for the counterexample (높임, contractions, ㅎ, spoken forms). Prefer one narrow true statement.
- Do not add emphasis the source lacks ("the most common mistake").
- Would-have is not could-have; a rule about reported statements must not rule out reported commands.
- Where the SOURCE itself is wrong or too absolute, write the Korean correctly with the smallest change (a short limit such
  as ‘목적어일 때’) and report it. Quoted study-language words, examples and titles still stay as in the source.
