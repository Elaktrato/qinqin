# ko-decks: review of the Korean theme decks (#209, K17)

**Reviewed by agents acting as native-speaker teachers, not yet by a person.** The eight decks, their order, titles
and notes (English and German), and the English meanings added for the deck words in
`server/tools/koreanpacks/overrides.tsv` were drafted by an AI model (Claude, Anthropic), then reviewed in three rounds
by independent agents (below). No person has reviewed them yet; the owner reviews in use.

## What the draft did

- Every word is a `ko-words` entry chosen by key, checked against the built pack (`go run ./tools/koreanpacks decks
  --words`): the key exists and its written form is the source's. A word the dictionary lacks was left out, never
  invented (안녕하세요, 어떻게, 저기요, 화이팅, 아이쇼핑, 스킨십 are not `ko-words` headwords: the notes give the
  greetings and forms instead).
- Beginner words of the Basic Korean Dictionary first; a few intermediate ones where the topic needs them (외삼촌,
  사촌, 장인, 님, 어르신, 당신, the irregular 붓다, 잇다, 깨닫다, 이르다, and many loanwords), one advanced word (호프,
  common in speech), and dish names that carry no level in krdict (비빔밥, 김밥, 떡볶이).
- Homographs named by key: 네 yes (not four or your), 저 I, 일/이 the numerals, 분 the honorific person and 분 the
  minute, 차 tea, 배 pear, 사과 apple, 듣다 hear, 걷다 walk, 묻다 ask, 붓다 pour, 쓰다 write, 이르다 reach, 장인 the
  father-in-law, 부인 the wife.
- Particles: the cards show one particle each; the note and the per-word notes (the review files) give them in
  sentences. Their English meanings in krdict-en were only romanizations, so their first sense gets a meaning in
  `overrides.tsv` (also some counters, 누구, 그것, 님, 빌라 and 비닐; 외삼촌's text broken at an HTML entity had a line
  too, until round 2 fixed the build).
- Irregular verbs grouped by kind (ㅂ, ㄷ, ㅅ, 르, ㅎ, ㅡ, ㄹ, 러, 여).

## Review round 1 (2026-12-23)

Two independent agents reviewed the review files (one TSV per deck: word, key, the meaning a card shows, a note; and
the titles and notes): **a Korean teacher from Seoul who teaches adult learners** (every list: choice, order,
homographs, meanings, register of the address terms, the irregular groups, the English notes) and **a German teacher
and translator who knows Korean** (the German titles and notes, and the false friends for German speakers). Every
blocking finding and the minor ones were applied except those listed under "Not taken".

### What changed

- **Meanings** (`overrides.tsv`; each line restates the sense krdict's Korean definition gives, in better English; no
  meaning is moved to another sense): 생선 "fish (as food)" (not "raw fish": that is 회), 린스 "hair conditioner"
  (not "rinse"), 커피's first sense now starts with "coffee" (the Starter review's line amended, not a second one:
  krdict's sense 1 is the roasted beans and their powder, which "coffee" names too), 어르신 sense 1 "someone else's
  father (honorific)" and sense 2 "elderly person (honorific); sir, madam (to an elder)", 계시다 "stay, live
  (honorific)" and "be, stay (honorific)", 괜찮다 "all right, okay", 여기 "here, this place", 저기 "over there, that
  place", 층 sense 2 "floor, storey", 아저씨 "middle-aged man, mister" and 아주머니 "middle-aged woman, ma'am" (their
  second sense; the first is the uncle or aunt), 동생 "younger sibling", 사장님 "boss, (company) president; shop
  owner", 계산 sense 3 "paying, the bill", 어떻다 "how (is it), what kind" (was "such"), 빨갛다 "red" (was
  "crimson"), 짓다 "build, make (rice, clothes, a house)", 파이팅 "Go for it! / Come on!"; and for the new words whose
  krdict English is a romanization: 이다 "be (the copula)", 번째 "-th (ordinal)", 회 "raw fish, sashimi", -쯤
  "about, around".
- **Words added** (each by its exact key; 29 in, counting 깁스 in its new deck, and 1 out: 376 → 404 words):
  - survival (50 → 53): 이다 (the copula `krdict:86232`, not the listing particle `krdict:86118`), 아니다, 한국어.
  - numbers (59 → 67): 예순, 일흔, 여든, 아흔 (the numerals, as 쉰), 공 (zero, `krdict:18686`, not the ball), 억, 사람
    (as a counter), 번째.
  - family (47 → 52): 외할아버지, 외할머니, 시아버지, 장모, 아이 (the child, not the interjection).
  - food (60 → 63): 회 (raw fish `krdict:87810`, not the counter), 포장 (packing, `krdict:71349`, not paving: 포장해
    주세요), 배달.
  - irregular (53 → 57): 고맙다, 눕다 (ㅂ), 따르다 (follow) and 들르다, which look like 르 verbs but only drop ㅡ.
  - particles (34 → 36): 이다, -쯤 (`krdict:88691`, a suffix in krdict, written -쯤).
  - loanwords (45 → 49): 엘리베이터, 와이파이, 스마트폰, and 깁스 moved here from the false friends.
  - false friends (28 → 27): 깁스 out (German Gips is the cast too, so it is no false friend for German speakers).
- **Notes**: survival (de) "Die wichtigsten Wörter und Wendungen", the polite forms "sind davon abgeleitet", "안녕
  allein sagt man nur unter Freunden und zu Kindern", and 저기요 and 어떻게 (not headwords) named in both languages;
  numbers: native numbers go only up to 99, 공 for zero in phone numbers, the German wording asked for ("rein
  koreanischen", "verkürzt", "stehen für Minuten, Datumsangaben, Geldbeträge", "heißt also"); family: 동생 "a younger
  brother or sister", uncles, aunts and grandparents by side (외-), "Ältere spricht man weder mit „du“ noch mit „Sie“
  oder dem Namen an", "이모 die Wirtin eines kleinen Lokals", 친구 a friend of your own age; food: 잘 먹겠습니다,
  포장해 주세요, "dient als Gruß", "bezahlt wird oft an der Kasse", "Gleich geschrieben, aber verschiedene Wörter";
  irregular: "an ending that starts with a vowel", ㅂ→오 in 돕다, 러 (이르다, 이르러요), 하다 → 해요, ㅡ- and
  ㄹ-dropping "strictly regular but learnt here", "Ähnlich aussehend, aber regelmäßig"; particles: "으로 (but 로
  after ㄹ)" and the German wording asked for; loanwords: 오토바이 and 와이셔츠 were made in Japan from English parts
  and came via Japanese (셀카 named as a Korean coinage instead), "Englischsprachige kennen sie nicht", 깁스 from
  German; false friends: 미팅 is "also" a group blind date (at work it is a business meeting, as in English), 핸들,
  린스 and 프로 for English speakers, 깁스 out, and in German 원피스, 헬스, 서비스 "etwas, das aufs Haus geht", 호프
  "eine Bierkneipe". The English and German notes say the same things.
- **Per-word notes** (the review files): 누구 + 가 → 누가, 수고하다 to staff or equals and not to seniors, 쉰, 몇,
  친구, 씨 (with the full or given name; 김 씨 sounds condescending), 돕다 (도와요 but 도우면), 어떻다 (어떻게 keeps
  ㅎ), 오토바이, 와이셔츠, 백미러 and 모닝콜 via Japanese, 아이스커피 "ice coffee" = iced coffee (kept, with that
  note), 프로 (percent from Dutch procent; 프로그램 and "pro" are other words written 프로), 미팅, 펑크 (펑크 내다;
  punk music is the same spelling), 클래식 (클래식한, classic in style).

### Not taken, and why

- **A gloss of the deck's own on the card** (asked for 커피, and the way the findings wanted 어르신 and 핸들 fixed):
  a deck pack has no such field (`docs/contracts/deck-packs/README.md`: an entry is key, form and reading); a card
  shows the dictionary's meanings, and a list its first one. Only `overrides.tsv` changes what a card shows, and it
  restates krdict's own senses. So:
  - **핸들** keeps "handle, grip" first: krdict's sense 1 *is* the handle (a part to open, lift or hold by hand); the
    steering wheel is sense 2, which the card shows below it. The deck notes now say 핸들 is a steering wheel.
  - **어르신** keeps "someone else's father (honorific)" first, as krdict's sense 1 defines it; sense 2, the elder,
    now reads "elderly person (honorific); sir, madam (to an elder)".
  - **층** shows "layer" first (krdict's sense 1); sense 2 now reads "floor, storey". **계산** shows "calculation"
    first; sense 3 now reads "paying, the bill". **몇**, **식당** and **형제** keep krdict's first sense ("some,
    several"; "cafeteria, restaurant"; "brothers"): it is what krdict defines first, and the asked-for meaning is the
    next sense on the card. 부르다 already starts with "call" and has "sing" as its fourth sense.
- **Not headwords of `ko-words`** (left out; the notes give the form where it fits): 저기요, 어떻게, 잘 먹겠습니다
  (survival and food notes), 쯤 as a free word (in as the suffix -쯤), and the false friends 아이쇼핑, 스킨 (toner),
  매직 (marker), 화이트 (correction fluid).
- Duplicates across decks (물, 그릇, 메뉴, 노트북, 아르바이트, 아프다, 맵다, 커피, 고맙다, 이다): kept, as the reviewer
  allowed.

### Open points for a next round

Whether 감사하다 should be the adjective or the verb entry; whether 있다 should be the adjective (existence,
possession) or the verb entry; whether a deck pack should carry a gloss per word (a format change, ContractVersion and
contract fixtures) so that 핸들, 어르신 and 층 can show their everyday meaning first.

## Review round 2 (2026-12-23)

One independent agent, **acting as a Korean teacher from Seoul who reads German**, reviewed the review files of round 1's
result (every deck, the titles and notes in both languages). Verdict: shippable as "reviewed by agents acting as
native-speaker teachers, not yet by a person" once the broken 어머니 sense is fixed. Everything was applied except what
"Not taken" lists.

### What changed

- **The meaning build** (`server/tools/koreanpacks`, so every word of `krdict-en` and `krdict-es`, not only the deck
  words):
  - *Blocking, fixed:* the export keeps HTML entities inside its XML (`&amp;apos;` reads as `&apos;`), and the build
    split an equivalent at the entity's semicolon: 어머니 showed "ma&apos, am", 외삼촌 "one&apos, s maternal uncle".
    Entities are now decoded before a lemma or definition is split (45 English and 13 Spanish senses in the current
    export), and a double-quoted span is no longer split at its comma (Spanish `"pil, pil"`). 외삼촌's override, which
    only worked around the broken text, is gone: the card reads "one's maternal uncle".
  - A sense whose meanings are only the headword's romanization ("i", "eun", "reul", "beon") or only "(no equivalent
    expression)" is left out when the word keeps another sense (a word of such senses only stays as it was), and a sense
    equal to an earlier sense of the same word is left out ("again / again / again", "yes sir, yes ma'am" twice,
    "hurting, aching" twice, 어머니's "mother" six times). The romanization is Revised Romanization of the headword and
    of its pronunciation with the sound changes krdict writes (`senses.go`); a loanword's English (라디오 radio) and a
    capitalised name (Busan) never count as one. REPORT.md counts all three. On the current export (estimated from the
    built `krdict-en`/`krdict-es` with the new rules and the overrides): English 215 romanization-only, 452 "no
    equivalent" and 3,595 repeated senses left out (3,332 of 54,870 words change); Spanish 49, 923 and 5,357.
  - `overrides.tsv` addresses senses as krdict's equivalents give them, before the drops (its header says so): the
    particles' and counters' first-sense meanings replace a romanization, and the romanizations left beside them then
    go, so 가, 의, 번 and the other particles now show one sense, their meaning. No existing override shifted or went
    stale.
- **Meanings** (`overrides.tsv`): 사람 sense 3 "talent, responsible member" (the export's typo "reponsible"); 떡 sense
  2 "a sticky clump, matted hair" (was "mat"); 갈비 sense 1 "galbi, beef or pork ribs (as food)": the export gives only
  "galbi", which the new rule would drop, so the food deck's card would have read "rib" (the bone, sense 2).
- **Notes**: numbers (en, de): only 1–4 and 20 shorten before a counter ("1–4 und 20 werden vor einem Zählwort
  verkürzt"); irregular (en, de): the stem changes "mostly" before a vowel ending, ㅎ verbs also before ㄴ and ㅁ, "ㅎ
  drops (그렇다, 그래요, 그런)"; German "Diese Verben ändern den Stamm …", "… ist eigentlich regelmäßig, wird aber hier
  mitgelernt" (to stay within a note's 600 bytes the German note gives -아요 alone and the ㄹ drop without "vor ㄴ, ㅂ,
  ㅅ"; the English note keeps both).
- **Per-word notes** (the review files): 이것 and 저것 are insulting or rude said of a person; 저기 is the pronoun, the
  interjection 저기/저기요 "um, excuse me" calls someone; 안녕하세요 is 안녕하다's polite question form, literally "are you
  at peace?"; 삼촌 is the father's brother (used to address an unmarried one), loosely any uncle, also the mother's
  brother; 에게 and 에게서 are "neutral or formal (written and careful speech)"; 의 is "usually" said [에]; 호프 loses "an
  advanced word in krdict but common"; 볼펜 was made in Japan from English parts ("ball pen", ボールペン), via Japanese.

### Not taken, and why

- **삼촌** gets the asked-for wording as its note, not as a meaning: krdict's sense is "uncle, paternal uncle", which
  the note now qualifies; a meaning that adds "used to address an unmarried one" would go beyond krdict's definition.
- **떡 sense 2** is overridden on the strength of the export's "mat" (the Korean definition was not at hand to
  re-read); a person should confirm it is the clump sense.

### Open points for a next round

The romanization rule never drops a word's first sense: for culture words whose English is only a romanization (씨름,
씨름하다, 마루, 보름, 딱지, 바가지, 비지, 먹물, 인정, 띠, 소리's "sori") it is the English name of the thing, and a later
sense is often figurative (씨름 "struggle"). Those first senses would read better with a short gloss in `overrides.tsv`
(the next sample review of the short meanings). The points of round 1 (감사하다, 있다, a per-word gloss in a deck pack) stand.

The review files of the current data (one TSV per deck: word, key, the first sense a card shows with `overrides.tsv`
and the build's sense rules applied, the note, and the next three senses) are written for the next round.

## Review round 3 (2026-12-23)

One independent agent, **acting as a Korean teacher from Seoul who reads German**, reviewed the review files of round
2's result (every deck, the titles and notes in both languages, the meanings a card shows). Verdict: **0 blocking, 9
minor findings, ready to ship** as "reviewed by agents acting as native-speaker teachers, not yet by a person". The
minor findings below were applied; a code review of the branch at the same time changed the meaning build.

### What changed

- **Notes** (each within a note's 600 bytes):
  - family: 아저씨 addresses "a middle-aged man" (de "einen Mann mittleren Alters"), not any man; the German says
    "zwischen väterlicher und mütterlicher Seite (외- kennzeichnet die mütterliche)".
  - irregular: ㅎ verbs change "also before 으 (-은, -으면): 그런, 그러면" (was "also before ㄴ and ㅁ"), and 그런 left
    the ㅎ example; the German now matches and carries "-아요/-어요" and "ㄹ vor ㄴ, ㅂ, ㅅ (살다, 삽니다)", which round 2
    had cut for length.
  - survival (en, de): 이것 and 저것 (this, that) are for things; said of a person they are insulting.
- **Meanings** (`overrides.tsv`, the same sense reworded): 있다 sense 1 "exist, be; there is" (was "existent,
  existing"), 없다 sense 1 "not exist; there is not" (was "non-existent").
- **The meaning build** (`server/tools/koreanpacks`, every word of `krdict-en` and `krdict-es`):
  - A first sense that is only the headword's romanization stays and now counts as a meaning, so the "(no equivalent
    expression)" senses and later romanizations beside it go (-아서 shows "-aseo" once).
  - The romanization writes ㄷ and ㅌ before 이 as ㅈ and ㅊ, as Revised Romanization does, so 같이's second sense
    "gachi" goes beside its "like, as".
  - An equivalent with an odd number of double quotes is split at its commas as if it had none (an unpaired quote no
    longer keeps the rest of the line in one meaning).

The open points of rounds 1 and 2 stand.

## Second teacher review (2026-12-29)

A fresh round of agents acting as native-speaker teachers (one per file, not the earlier reviewers) read every item
again, as part of a second review of all Chinese, Japanese and Korean content. They fixed only clear errors (wrong
answers that were also right, false "always/never" claims, wrong readings or translations, wrong facts) and left
matters of taste and larger changes as suggestions for the owner: 0 fixes applied, 5 suggestions not applied.
Every change and suggestion is listed in [`ko/decks-starter-ko.md`](../../../docs/superpowers/reviews/2026-12-29-cjk-second-review/ko/decks-starter-ko.md). Still not reviewed by a person.
