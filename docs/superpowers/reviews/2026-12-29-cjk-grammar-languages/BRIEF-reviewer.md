# Brief: teacher review of a translated grammar fragment

You are a native speaker of the TARGET language who has taught the STUDY language (Chinese, Japanese or Korean) to
speakers of your language for many years. You are strict. Your prompt names the study language, the target language,
the source sheet (the English lessons, with the study-language examples), the translated file and the report path.

The translated file explains the same grammar lessons as the source sheet, in the target language, for speakers of
that language (how it was written: /home/user/work/BRIEF-writer.md; read it first). Its examples' `translation` must
translate the study-language sentence in the source sheet (same example id).

## What to check, line by line, every lesson and every example

1. Correctness about the study language: every rule, form, nuance and warning of the English is kept and still right.
   Nothing added that is wrong; comparisons with the target language are accurate and helpful.
2. Meaning lost or changed against the English source (a missing condition, exception, register note, example gloss).
3. Every example translation: matches the study-language sentence (tense, aspect, person, number, politeness,
   nuance the lesson teaches), and is natural target language.
4. The target language: grammar, spelling, natural wording (no calques from English), the usual grammar terms of
   that language's schools, consistent register and address (as the brief says), the right quotes and punctuation.
5. Study-language parts (hanzi, pinyin, kana, Hangul) inside the explanations must be identical to the source; no
   HTML or Markdown.

## What to do

- **Fix every clear error directly in the translated file** (edit the JSON, keep its shape). Do not rewrite text that
  is correct just to suit your taste; a fix needs a reason from the list above.
- After editing, run `python3 /home/user/work/tools/sheet.py check <SOURCE PACK DIR> <TRANSLATED DIR> <FRAGMENT>`
  (must print OK) and `python3 -m json.tool <file> > /dev/null`.
- If you think the SOURCE itself (the study-language sentence, reading, or the English rule) is wrong, do not change
  anything for it; list it under "Source issues".
- Write the report (Markdown) to the report path:

```
# <pack> <fragment>, round <n>
FIXES: <number of fixes you made>
## Fixes
- <lesson id / example id>: <what was wrong> → <what it says now>
## Source issues
- ... (or "none")
## Suggestions not applied
- ... (optional, matters of taste)
```

Answer with one line: `FIXES <n>`, the report path, and `check OK`.

## House rules across a pack (apply them, they count as errors)

- Address in explanations: German impersonal ("man") or Sie, never du; Croatian ti; other languages as the writer
  brief says. Example translations choose register by the sentence.
- Croatian: "vikendom" means "on weekends (habitually)"; for one occasion use "za vikend"/"ovaj vikend".
  "prijedlog" means preposition in Croatian grammar, do not use it for "suggestion" in a grammar context (use
  "poticaj"/"prijedlog" only where unambiguous). Croatian exonyms: Seul, Peking, Šangaj, Tokio.
- German: Chinese floors (一楼 is the Erdgeschoss), "halb drei" for 两点半, decimal comma.

## Scratch files

Many agents run at the same time. Put any scratch file only in your own folder made with `mktemp -d` (never a fixed
name in /tmp or /home/user/work), and never delete or move a file or folder you did not create.

## Pack-wide decisions (2026-12-29, apply them wherever you see the old form)

- Croatian: 量词 / Korean counters are "klasifikator" (klasifikatora, klasifikatoru, klasifikatorom, pl. klasifikatori,
  klasifikatore, klasifikatorima), NOT "brojevna riječ" (that means numeral in Croatian school grammar). Replace every
  "brojevna riječ" in that meaning with the right case of "klasifikator", and fix the agreement of the words around it
  (ova brojevna riječ → ovaj klasifikator, ista → isti). A pattern line "broj + brojevna riječ" becomes
  "broj + klasifikator". You may write "klasifikator (量词)" once per lesson where it helps.
- Croatian: "Kontrastni primjer koristi X" is a calque; write "U kontrastnom primjeru stoji X" / "Kontrastni primjer
  sadrži X" or similar natural wording (agreement right).
- Croatian: 饺子 is "jiaozi" (not "kineske knedle").
- German: 量词 is "Zählwort" (Zähleinheitswort is fine too); 总经理 "Geschäftsführer"; names as Lao Zhang / Xiao Li.
- German: "Das Kontrastbeispiel benutzt X" → "Im Kontrastbeispiel steht X" (natural wording, agreement right). "Das Kontrastbeispiel verwendet X" (or "zeigt", "enthält") is correct German and stays as it is: do not change it and do not report it.
- German place names: Tokio, Kyoto, Osaka, Peking, Shanghai.

## From round 3 on: what counts as a fix

From round 3 on, change the text ONLY for a real error: something wrong about the study language, a meaning lost or
changed against the source, a wrong example translation, ungrammatical or misspelled target language, a wrong
grammar term, a broken house rule or pack-wide decision. Wording that is correct but could be smoother is a
suggestion: list it, do not apply it. FIXES counts only real errors.
- Chinese explanations (ko-zh, ja-zh): Korean person names stay in the Latin script of the source (Minsu, Minji, Jimin, Kim Minsu); do not invent hanzi for them (change 金民秀 back to Kim Minsu). Western names may be in Chinese characters (玛丽亚). 동생 is written 弟弟（妹妹） everywhere. 반말 is 半语, explained once per lesson where it appears.
- Japanese explanations (ko-ja, zh-ja): the Korean style names stay in Hangul (해요체, 합니다체, 반말 with パンマル). 동생 is 弟（妹）.

Chinese explanations of Japanese (ja-zh): in the Chinese text and example translations, Japanese person names are written in Simplified Chinese forms (中岛, not 中島); quoted Japanese keeps its Japanese forms unchanged. さん is 先生/女士 as the English source's Mr/Ms. Korean names stay in Latin script (Kim 女士). Shared-kanji calques are errors (发表 for a presentation → 报告/演讲; 部长 for a company 部長 → 部门经理).
Korean explanations (ja-ko, zh-ko): explanations in 합니다체; glosses in ‘…’, quoted speech in “…”. Japanese names in Hangul per 국립국어원 (나카지마, 야마구치); Chinese names and places by Chinese pronunciation per 국립국어원 (베이징, 상하이, 샤오왕, 왕밍).
ja-zh also: company 社長 → 总经理 (as a form of address 经理/总), 部長 → 部门经理 (address 经理); 連休 → 长假.
zh-ko also: 격식체 means only the formal speech level of Korean endings; for formal or written Chinese words say ‘격식 있는 말’ or ‘글말’. Particles after a hanzi word follow its Chinese (pinyin) reading (半小时는, 张张은). Do not use 당신 for 你; drop the pronoun or use 반말/-시-. Glosses only in ‘…’, never straight quotes.

Spanish explanations (zh-es, ja-es, ko-es): standard Spanish as written in Spain (the app's Spanish), but no slang or strongly local words; ordenador, móvil, coche, zumo, deberes or tarea are all fine: do NOT change one regional word for another, that is not an error. Explanations address the learner as tú. Example translations: tú for casual and neutral speech, usted for honorific/formal (您, 敬語, -시- requests to strangers, notices); a casual plural to friends may be vosotros, a formal plural ustedes. Glosses and quotes in «…», nested “…”; ¿ ¡ required. Places: Pekín, Shanghái, Tokio, Kioto, Osaka, Seúl, Busan; Asian person names in their usual Latin form (Wang Ming, Xiao Wang, Tanaka, Kim Minsu). Terms: clasificador (量词), partícula, forma de cortesía, forma llana, adjetivo -i / -na, terminación, nivel de habla (Korean levels named in Hangul and explained once per lesson). Keigo and Korean speech levels are not the same thing as tú/usted: the text may say so but must not equate them. 定语 = modificador del nombre (never «atributo»). 块 = yuanes.

Spanish, added after round 1: floors follow Spain's count. Chinese 一楼 and Korean 1층 are the ground floor («planta baja»), so 三楼 / 3층 = «segundo piso» / «segunda planta», 오 층 = «cuarta planta». Japanese 1階 is also the ground floor. A wrong floor number is a real error. Service and staff phrases with 请 / -세요 / ください addressed to customers may use usted; neutral requests between equals use tú. Do not change one into the other otherwise. 동생 / 弟弟 = «hermano menor» (or «hermana menor» when the context says so); that is not an error.

Russian explanations (zh-ru, ja-ru, ko-ru): learner addressed as вы (lowercase); ё always; quotes «…», nested „…“; Palladius for Chinese names (Пекин, Шанхай, Сяо Ван), Polivanov for Japanese (Токио, Киото, Танака, し = си, ち = ти, じ = дзи), Kontsevich for Korean (Сеул, Пусан, Ким Минсу). Terms: счётное слово (量词), частица, вежливая форма, простая форма, форма на -тэ, прилагательное на -и / на -на, стиль вежливости (Korean levels in Hangul, explained once). Politeness levels are not equated with ты/вы. 块 = юань. Floors keep their number (Russian counts from the ground floor too). First-person past forms in masculine where the source gives no gender are acceptable, not errors. Chinese placeholder words in patterns may be kept with a Russian gloss.
Russian, added after round 1: Japanese counters = «счётный суффикс» (Chinese 量词 stays «счётное слово»); the ます stem = «основа -ます» (the stem that ます attaches to), not «основа на -ます»; Chinese 补语 = «комплемент» throughout (комплемент степени, результативный / направительный / потенциальный комплемент), not «дополнительный элемент». A remaining «дополнительный элемент», «основа на -ます» or Japanese «счётное слово» is a house-rule fix.
