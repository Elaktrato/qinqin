# ko-de-ai: teacher review of a sample

The German meanings were written by AI agents from krdict's English and Korean definitions (28 batches, 11,094 words). An agent acting as a German teacher of Korean then reviewed a random sample of 608 words (300 beginner, 300 intermediate, 8 the writers flagged); its fixes are applied in `ai-glosses-de.jsonl.gz`. Its report follows.

# ko-de-ai: teacher review, round 1

Reviewer's view: a native German speaker who teaches Korean to German speakers. Sample:
`review/sample.jsonl` (608 entries, 1,048 senses). Every sense was checked against the Korean definition, and the
English was used as a second reference. Findings, one row per sense: `review/round1.tsv`.

## Counts

| | entries | with a blocking finding | with minor findings only | any finding |
|---|---:|---:|---:|---:|
| Beginner | 302 | 1 (0.3 %) | 14 (4.6 %) | 15 (5.0 %) |
| Intermediate | 306 | 1 (0.3 %) | 11 (3.6 %) | 12 (3.9 %) |
| **All** | **608** | **2 (0.3 %)** | **25 (4.1 %)** | **27 (4.4 %)** |

There are 28 finding rows: 위 has two. Of the 1,048 senses, 28 (2.7 %) got a comment, and 2 (0.2 %) are blocking.
The 8 entries the writers flagged (the last 8 lines of the sample: 초승달, 고추냉이, 섬마을, 엠티, 유자, 수, 보다,
애기) are fine except 유자, which has a minor finding. 애기 follows the brief.

### Blocking

- **금상** (gold prize): "der Goldpreis" means the market price of gold in German. Fix: "der erste Preis; die
  Goldmedaille; der Hauptpreis".
- **게임방** (PC-bang): the first gloss, "die Spielhalle", is a gambling hall with slot machines in German. Fix: "das
  PC-Café (für Computerspiele); das Internetcafé".

## What is good

- Articles and genders are correct throughout. I found no wrong gender in 608 entries. Nouns almost always carry
  their article.
- The sense count and order match krdict everywhere. Where the English is misleading, the writers followed the
  Korean definition correctly, for example 지하 "afterlife/heaven" → "das Totenreich", 초승달 "new moon" → "die
  zunehmende Mondsichel", 커피포트 → "der Wasserkocher".
- Register is handled well. Honorific forms carry (höflich), humble forms (bescheiden), 속된 말 senses
  (umgangssprachlich) and 낮잡아 senses (abwertend). A scan of all 11,094 entries against the krdict markers
  (높임말로, 낮잡아, 속된 말로, 낮춤말로) found only 4 senses without the note. Two are fine (드리다 is marked
  "bescheiden", which is correct; 귀하 has the explanation in brackets). 짜다 "knauserig" carries the stinginess
  in the word itself.
- Korean adjectives come out as German adjectives. The 7 "… sein" glosses on adjectives in the whole pack are
  justified (있다, 없다, 아니다, 멀다 "weit entfernt sein von" ...).
- -적 words are rendered the same way throughout (noun or determiner → German adjective: 반복적 "wiederholt",
  근본적 "grundlegend"). That is the right choice for learners. Auxiliaries get a short bracketed function plus a
  German cue (두다 "(Hilfsverb: Ergebnis beibehalten) im Voraus; schon einmal", 계시다), which also works.
- Counters, sound-symbolic words and Korean cultural terms (Hanbok, Soju, Gochujang, Chuseok style) follow the brief.

## Recurring patterns (the minor findings)

1. **False friends, usually in the second or third gloss** (the main pattern, also behind both blocking cases):
   Goldpreis, Spielhalle, Menü (for the menu card), Veranda (for an apartment balcony), Hüfte (for 허리), Phrase
   (for a short text), Neuzeit (for 현대), Internist (for the department 내과), Zitrone (for yuzu). The first gloss is
   usually right, and a later one picks up a German word that looks or sounds right but means something else.
2. **A gloss that belongs to a neighbouring sense or homonym**: 다섯째 "der Fünfte" on the "five in total" sense,
   티켓 "die Fahrkarte" on the figurative "ticket to the finals" sense, 이후 "danach" on the "from now on" sense.
3. **The most common plain word left out** in favour of rarer ones: 연습하다 "proben; einüben" without "üben";
   아프다 with "schmerzhaft" first instead of "wehtun".
4. **Bracketed glosses split at a semicolon** (a formatting bug): "(Beruf, Stelle" + "als Wortbestandteil)".
5. Rare style slips: a noun without its article (위 "Vorgesetzte"), plurals where the brief wants the singular
   (사무기기 "die Bürogeräte"), coinages without the explanation the brief asks for (냉방병, 불구경 "Brandtourismus").

## Verdict

**Fit to ship as "AI-written, a sample checked by a teacher"**, after one small mechanical fix across all batches
and after applying this round's corrections. The rate of meaning errors (2 of 608 entries, about 0.3 %; with 95 %
confidence below about 1.2 %) is lower than in many printed pocket dictionaries. The minor rate (about 4 % of
entries) is about style and nuance, not misinformation. No pattern is systematic enough to justify rewriting a whole
batch. Beginner and intermediate batches are equally good.

Fix across all batches before shipping (mechanical):

- **Split brackets**: any gloss with an unequal number of "(" and ")". In the full pack there are exactly 5:
  가지다 (aux, krdict:61191), 갖다 (aux, krdict:73401), 나누다 sense 7 (krdict:29749), 구이 sense 2 (krdict:35747),
  직 sense 4 (krdict:83966). Join each pair back into one gloss, with a comma instead of the semicolon.
- **Nouns without an article**: a capitalised one-word gloss with no article on a noun sense. 26 hits in the pack.
  Almost all are legitimate (proper names such as Gott, Südamerika, Celsius; Neujahr, Übersee). Only a few need an
  article (위 "Vorgesetzte", 이상 "Ende", 별말 "Unsinn", 기타 "Sonstiges"). A two-minute manual pass.

Optional, with a word list: grep for the false friends found here (Spielhalle, Goldpreis, Veranda, Hüfte, Neuzeit,
Menü, Phrase, Internist). I checked the other pack hits: 금값 "der Goldpreis", 정식 "das Menü", 구 "die Phrase"
(linguistics), 근대 "die Neuzeit" and 오락실 "die Spielhalle" are correct or acceptable. False friends cannot be
detected reliably by machine beyond a list, so a second sample (for example 200 intermediate entries, batches 15–28)
after release would be the sensible next check.


## Full review (every word)

After the sample, seven agents acting as German teachers of Korean read all 11,094 words, sense by sense against
krdict's Korean definition, beginner batches first. They changed 253 senses, 36 of them blocking (wrong meaning,
false friend, wrong gender or a historically loaded word); all changes are applied. Per batch (changes / blocking):
01 16/2, 02 6/1, 03 7/1, 04 7/1, 05 11/2, 06 5/3, 07 10/0, 08 7/0, 09 8/0, 10 11/1, 11 4/0, 12 4/0, 13 9/2, 14 5/0, 15 7/1, 16 7/2, 17 8/2, 18 6/1, 19 3/1, 20 7/2, 21 13/1, 22 10/0, 23 13/4, 24 18/0, 25 9/2, 26 19/4, 27 16/3, 28 7/0.

What they fixed most: German false friends (Spielhalle for 게임방 and 오락실, Veranda for 베란다, Orient for 동양,
Phrase for 글귀, Goldpreis and Silberpreis for 금상 and 은상, Hauptschule for 본교, Ausverkauf for 매진, Leiterwagen,
Kunsthalle, Dessin, Volksgenosse for 동포), wrong genders of less common nouns (Tempura, Puffmais, Luffa, Stoppel,
Brikett, Purpur, Popsong), glosses from a neighbouring sense, reflexive verbs without "sich", nouns without an
article, plurals given as dictionary forms, and register notes on the wrong gloss. Two more were fixed by hand after
a search over the whole list (고교 "Gymnasium", 동방 "Orient"). The answers and the per-batch review files are kept
outside the repository with the project's working files.
