# Korean culture: review notes

`course.json` (a specialised course of 12 units in 3 sections: people, everyday life, the country) was written for
qinqin and **reviewed by agents acting as native-speaker teachers, not yet by a person**; the manifest's attribution
and notice say so. The owner reviews and corrects it later, in use. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **Draft (the writer, 2026-12-24).** Three sections of four units, each with two notes, a word list, sentences to
   build and a reading text (dialogue, blog post, letter, interview, diary, advice column, quiz show, press
   interview), for learners at about TOPIK 2–3, with explanations in English and German. Twelve `ko-grammar` lessons
   are reused, one per unit. Every listed word was checked against a real fill (`TestSpecialCoursesRealFill`).
2. **Two teachers, independently**, with the whole course:
   - `teacher-1`: a native Korean teacher who checked every fact that could have changed (the 2026 holidays, the 2025
     census, the age law, the school calendar) and every word card.
   - `teacher-2`: a native Korean teacher from Busan who teaches Korean in Germany, strict about the German and about
     customs stated as rules.
   They raised 74 items (10 must-fix).
3. **Adjudicator** (the director of a Korean language institute in Seoul, native speaker, fluent in English and
   German), who decided every item: 73 applied (several in another form, overlaps merged into one fix), 1 rejected,
   and the larger additions both teachers listed left for the owner.

## What the review changed

- **Facts, checked on the web.** 노동절 (1 May) and 제헌절 (17 July) are public holidays from 2026 (amended
  public-holiday rules passed by the cabinet on 28 April 2026); the note now says plainly "since 2026" and that
  근로자의 날 used to be a day off mainly for private-sector employees. One-person households above a third in the 2025
  census (36.6%, released July 2026) confirmed. Graduation is now "January or February; more and more schools hold it
  in early January" (Korean regional and teacher press since 2018, faster since COVID). The 52-hour week and 15 days of
  leave are marked as applying to workplaces with five or more employees. The baseball date in cu-media now starts
  at five (Saturday KBO games start at 17:00 in 2026 outside July and August; 18:30 is the weekday time). Hiking is popular with young people too since about
  2020. Buddha's Birthday and 현충일 are marked as days off; Chuseok falls "in September or early October".
- **Tone (MUST).** The cu-icons example 한국 사람들은 빨리빨리를 좋아해요 became 한국에서는 '빨리빨리'라는 말을 자주
  들어요. "every photo of young people" became "many photos"; German "weil alle in ihre Heimat fahren" became
  "viele"; "Every Korean home" became "Almost every".
- **Customs stated as rules.** Shoes are lined up neatly, some guests turn them to the door; compliments may be
  answered modestly, but a simple 감사합니다 is fine too; 폐백 is held by some couples (fewer than before), a bow to
  the groom's family (often both today), dates and chestnuts caught in the bride's skirt; money at funerals is
  condolence money (부의금), not a present.
- **Korean usage.** 말 편하게 하세요 is the wrong way round for the older person: the note now gives 말 놓을게요 (older),
  말씀 편하게 하세요 (younger) and 우리 말 놓을까요? (same age). 잠시만요 added for squeezing past. Year-based age
  (school classes, the alcohol age) explains 몇 년생이에요?. Gyeongsang 밥 묵었나? / 밥 뭇나? instead of 밥 먹었나?.
  -(으)ㄴ 편이다 after adjectives explained (the unit's own 야근이 적은 편이에요). 해야 해요 = 해야 돼요 (the grammar
  lesson's title). 과장님께서도 일본어를 배우신대요 puts the unit's honorific grammar into its text. Text fixes:
  서준's "그럼요. 편하게 불러요", 그제야 알았어요 … 안 좋아하는 것 같아요, 아는 사람을 만나면 (not 친구), the
  fourth-floor button sentence, Busan students speaking standard Korean with Lena and dialect among themselves, and
  the returnee from Germany who finds Korea's food-waste bags and card-weighing bins new (Germany has the Biotonne).
- **German.** "Ehrenwort/Ehrenverb" became "Höflichkeitswort / höfliches Verb"; "Kiosk" became "Bestellautomat";
  one rank mapping throughout (과장 Teamleiter(in), 부장 Abteilungsleiter, 대리 Daeri); "Wie ist Ihr werter Name?"
  became "Darf ich nach Ihrem Namen fragen?"; 할머니 asked her age is "(Zu einer älteren Dame)"; 잘 먹겠습니다 is "Danke
  für das Essen!", not "Guten Appetit!"; "erschrocken" became "überrascht", "alle werden alt" became "leben länger";
  "verstopfte Heimfahrt", "vorbeidrängen", "Pension" (for 하숙집), "mehr Monatsmiete" and 수고하셨습니다 reworded.
- **English.** 작심삼일 keeps its three days; 이수진 "is your age and at your level"; 두 손으로 드리세요 is "Please give
  it (to an older person) with both hands".
- **Word cards.** I ran the real fill with `QINQIN_COURSE_GLOSSES=1` and read every line, before and after the
  changes. Dropped or swapped where the first gloss is not the meaning meant: 화장지 → 선물, 학원 → 사교육, 표준어
  (dropped), 실례하다 → 솔직하다, 지방 → 비수도권, 명절 → 복날. Listed words the units never used were used (공손하다,
  방문하다) or swapped (직장 → 사원). Words the units teach but did not list were added: 동갑, 용돈, 이모, 고모,
  응원가 (for 부모님, 할머니, 할아버지, 카페, all A1 words). 232 words, all found in the dictionary, 0 unplaced; the new
  cards read "same age", "gift; present", "frank; honest", "pocket money", "aunt", "paternal aunt", "private
  education", "employee", "cheering song", "bongnal", "non-metropolitan area". Since contract 295 most of the dropped words are back
  with a key or meaning; see "Word cards after contract 295".

## Word cards after contract 295

A listed word can now name its krdict entry (`key`) and the meaning lessons show (`meaning`, English and German), so
the words that were kept off the lists for a wrong first gloss are back. The real fill was run again with
`QINQIN_COURSE_GLOSSES=1`; all 236 lines were read, 0 unplaced.

- **Put back:**
  - cu-home: 휴지 ("toilet paper; tissue" / "Toilettenpapier; Taschentuch") and 화장지 ("toilet paper" /
    "Toilettenpapier"), into the two free places; 선물 stays.
  - cu-polite: 실례하다 ("intrude (excuse me)" / "stören (Entschuldigung)"), into a free place; 솔직하다 stays.
  - cu-work: 학원 ("private academy, cram school" / "private Nachhilfeschule"), replacing its stand-in 사교육 (still
    named in the note).
  - cu-regions: 표준어 ("standard language" / "Standardsprache") into the free place, and 지방 (`krdict:71323`, "the
    provinces" / "die Provinz"), replacing its stand-in 비수도권 (still named in the note as the neutral word).
  - cu-year: 명절 ("traditional holiday" / "traditioneller Feiertag"), in place of 현충일, which only the note
    mentions; 복날 stays.
  - cu-media: 맛집 ("popular restaurant" / "beliebtes Restaurant"), in place of 영화관, which only the note mentions.
- **Meaning added to a word already listed:** 지폐 ("banknote" / "Geldschein"; the card said "bill").
- **Example added:** 저는 회사원이에요 in cu-work, so 회사원 has a line in its unit.
- **Still not listed:** 표준말 (표준어 covers it), 동지 and 삼계탕 (cu-year is full; 동지 would need
  `krdict:68936` and a meaning "winter solstice").

## Not applied, and why

- The passive 그려져 있어요 for the 10,000-won note (teacher 2, COULD): it is the -어지다 passive, while cu-icons
  teaches the -이/히/리/기- passive and -아/어지다 is cu-today's lesson; the plain 있어요 stays.
- Parts of items: 지폐 was kept as a word (its card now shows "banknote", contract 295). 삼계탕 and 동지 are not
  listed: the cu-year list is at its 20-word maximum (복날 took the free place, and 명절 is back since contract 295).
  The traditional count is still described as ageing on 1 January, the way it was practised in recent decades.

## Left for the owner

Both teachers listed topics that would be new notes or units, not fixes. My recommendations:

- **Funerals** (장례식장 at a hospital, the bow, 부의금, black clothes): yes, a note in cu-family beside weddings; it is
  the custom foreigners most fear getting wrong.
- **Ancestral rites today** (차례/제사, how they are simplified or dropped, the 명절 workload debate): yes, a page in
  cu-year or cu-family, neutral in tone.
- **Military service** as a shared life stage, and **선배/후배**: yes, one note in cu-work (school and work life).
- **Religion in everyday life** (many without religion; Protestant, Catholic, Buddhist communities): a short neutral
  page in cu-today.
- **Seasons** (장마, 미세먼지, 꽃구경, 단풍) and **bathhouse etiquette**: a page in cu-media or cu-year.
- **The birth rate figure**, **café study culture** (카공, 스터디카페), **generational slang** (MZ세대, short forms),
  **couple anniversaries and gift vouchers**, **national health insurance and local clinics**, **hangeul and hanja**,
  **beauty and appearance**: lower priority; a line each where a unit already touches the theme, with figures checked
  at the time of writing.

## Second teacher review (2026-12-29)

A fresh round of agents acting as native-speaker teachers (one per file, not the earlier reviewers) read every item
again, as part of a second review of all Chinese, Japanese and Korean content. They fixed only clear errors (wrong
answers that were also right, false "always/never" claims, wrong readings or translations, wrong facts) and left
matters of taste and larger changes as suggestions for the owner: 7 fixes applied, 5 suggestions not applied.
Every change and suggestion is listed in [`ko/course-ko-culture.md`](../../../docs/superpowers/reviews/2026-12-29-cjk-second-review/ko/course-ko-culture.md). Still not reviewed by a person.
