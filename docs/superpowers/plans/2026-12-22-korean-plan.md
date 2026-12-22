# Korean plan: learners' dictionary, word forms and particles, Hangul, Hanja, starter course and ready-made decks (2026-12-22)

It plans **Korean as a full study language** (issue **#209**, part of #201): the data packs, how inflected words
and particles are looked up, Hangul in the Scripts trainer, Hanja, levels, frequency, sentences, the course and
the decks. It is **v0.15 work**, kept on the `feature/korean` branch and out of `develop` until v0.14 is out (owner, 2026-12-22); it builds nothing yet. Merging, tagging, publishing data releases
and pinning stay the owner's.

Read against `origin/develop` at `79f967192` (after #863). The Russian plan (`2026-12-20-russian-plan.md`) and
the Portuguese plan (`2026-12-20-portuguese-plan.md`) are the models: their rules (§4) are reused as they are, and
the engine work they did (language-only word packs, one-pair `glosses-json` meaning packs, keyed entries, the
inflection-table contract, form index packs, profile fields, per-language trainer text, the on-screen keyboard)
is what Korean builds on. Where this plan says "as Russian Rn", the Russian item's rulings apply.

## 1. Goal and decisions so far

**Goal.** Someone who cannot read Hangul can make a Korean workspace with English (and, per Q2, German) meanings,
learn Hangul in the Scripts trainer in an afternoon, follow a reviewed course from the first letter to about
intermediate level, read real Korean in the Reader with every inflected word and particle resolved to its
dictionary word, see the Hanja behind Sino-Korean words when they want to, and study from ready-made decks
(Starter words, the dictionary's three learner levels, Top 500/1000/2000, course units), all from data whose
licences are recorded.

Standing owner decisions this plan follows (from the Russian and Portuguese runs):

1. **Licence bar**: CC BY-SA 4.0 or more permissive, and CC BY-SA 3.0 (accepted in #706). Anything else is the
   owner's call (Q1). Unclear-licence data is never bundled.
2. **One language pair per meaning pack**; **shared data in language-only packs** (Russian decisions 4 and 5).
3. **Everything learners see in Korean that the project writes or chooses is reviewed by subagents acting as
   native Korean teachers** (two teachers and an adjudicator, `REVIEW.md`, `humanReviewed: false`).
4. Tie-breakers: licensing first, then the best UX; calmer, simpler screens.
5. No backwards compatibility needed (sole user).

## 2. What exists for Korean on develop, and what it lacks

| Area | Where | State for `ko` today | Gap |
|---|---|---|---|
| Language profile | `server/internal/lang/profile.go:146`, `apps/web/src/lib/languages/profiles.ts`, `docs/contracts/languages/profiles.json` | `ScriptOther`, no readings, spaces, `plainKinds`, decks+levels, `writingSystems: ["hangul"]`, no folding, **`Compounds: true`**, `wordCounts: false` | Romanisation reading (Q3), pronunciation reading, `wordCounts` once K3 lands, a Korean particle/ending reader; **`Compounds` must become false**: unknown Korean words would otherwise be cut into dictionary pieces (그는 → 그 + 는 is the lemmatiser's job, with reasons, not the compound splitter's) |
| Script check | `server/internal/lang/script.go:47` | Hangul recognised (journal corrections, uploads) | Hanja inside Korean text should also count as Korean (K1) |
| Scripts trainer | `apps/web/src/lib/features/scripts/data/hangul.json`, wiki `Scripts-trainer.md` | 40 jamo in 4 groups (consonants, tense consonants, vowels, compound vowels), **Build a syllable**, modes recognise/recall/read/type (2-set key hints), 22 words with Revised Romanisation and English glosses, CC BY 4.0, reviewed (`data/REVIEW.md`) | No final-consonant (batchim) lesson with the seven final sounds, no double batchim, no sound-change reading practice (liaison, nasalisation, tensing, ㅎ), no German glosses (per-language text as Russian R10), no on-screen 2-set keyboard, no write mode (no stroke data) |
| Input | `apps/web/src/lib/ui/ime.ts` | Korean IME composition handled in text fields | — |
| AI prompts, journal, origins | `server/internal/ai/prompts.go:13`, `journal/docs.go:80`, `origins/store.go:215` | Korean named; journal explanations may be in Korean; Wiktionary etymology section "Korean" | — |
| Dictionary, levels, frequency, sentences, lemma, course, grammar, starter, decks, fonts, voice | — | **Nothing.** No `ko` pack in `plugins/data/` or `remote-packs.tsv`, no `ko` lemma table, no topic labels | All of §5 |
| Hanja data already shipped | `unihan` remote pack (Unicode License v3), `kanjidic2` | Neither importer keeps the Korean fields (Unihan `kHangul`, `kKoreanEducationHanja`, `kKoreanName`; KANJIDIC2 `korean_h`/`korean_r`) | K9 reads them |
| Engine pieces from Russian/Portuguese | language-only `json` words with keys (ruling 13/14), `glosses-json` one-pair packs, `docs/contracts/inflection/`, form index packs (`docs/contracts/lemma/README.md` "Form index packs"), rule tables (`lemma-rules`), `lib/ui` on-screen keyboard (R11), per-language trainer text (R10 ruling 22b), profile fields, `server/tools/russianpacks` and `portuguesepacks` as builder templates | Ready | Korean-specific pieces only |

## 3. Sources and reachability

Tested today from the cloud session: **github.com (git clone), raw.githubusercontent.com and kaikki.org are
reachable; krdict.korean.go.kr, opendict.korean.go.kr and downloads.tatoeba.org are blocked** (proxy 403).
GitHub Actions runners reach all of them.

| Source | Use | Licence (as read today) | Reach |
|---|---|---|---|
| **한국어기초사전 Basic Korean Dictionary (krdict)**, NIKL. Full XML export ("사전 전체 내려받기", LMF DTD rev. 16, no sign-in), mirrored commit-pinned at `github.com/spellcheck-ko/korean-dict-nikl` @ `42c0d01` (`krdict/001–011.xml`, 397 MB, export dated 2026-06-19) | Main dictionary. **Measured today**: 56,555 entries, 76,833 senses; parts of speech (30,227 nouns, 11,180 verbs, 2,961 adjectives, 2,859 adverbs, 157 particles 조사, 504 endings 어미); **`vocabularyLevel`** 초급 2,501 / 중급 8,820 / 고급 36,294 words (+ phrases); **`origin` (원어) on 36,151 entries**, Hanja for Sino-Korean words; **standard pronunciation in Hangul** (발음, e.g. 가ː) on 46,661; **35,586 sample conjugated forms** (활용) with pronunciations; `semanticCategory` (e.g. 자연 > 지형); **996 grammar expressions** (문법‧표현, e.g. -아서/어서) with definitions; 365k phrase, 166k sentence and 63k dialogue examples (Korean only); **equivalents in 11 languages on every sense** (English, Japanese, Chinese, French, Spanish, Russian, Arabic, Mongolian, Vietnamese, Thai, Indonesian: lemma + translated definition). **No German.** | NIKL's copyright policy: text since 2019-03-11 under **CC BY-SA 2.0 KR** (mirror README; policy page `krdict.korean.go.kr/kor/kboardPolicy/copyRightTermsInfo`, to be re-read at pin time). **Audio, images and video are excluded** (not open, not redistributable). CC BY-SA 2.0 KR §4(b) allows adaptations under the same licence or another jurisdiction's BY-SA 2.0; whether it reaches 4.0 is not clear from its wording, so the packs stay **under CC BY-SA 2.0 KR itself** (Q1) | **Cloud** (git clone) |
| **English Wiktionary, Korean** via kaikki.org (wiktextract JSONL) | ko→en fill-in for words krdict lacks (57,810 word forms, incl. 12,623 Hanja character senses with their 훈음 readings), conjugation tables as a test oracle for the lemmatiser, Hanja meanings | CC BY-SA 4.0 / GFDL | **Cloud** (kaikki.org reachable now) / Actions |
| German Wiktionary, Korean | ko→de | CC BY-SA 4.0 / GFDL | kaikki.org lists **no Korean extract** for German Wiktionary; only the #558 dump reader could get its (few) entries. Not planned on (Q2) |
| **FrequencyWords** `hermitdave/FrequencyWords`, `content/2018/ko/ko_full.txt` (OpenSubtitles 2018) | `ko-frequency`; its tokens are space-separated **eojeol** (내가, 난, 그는), so counts are summed onto lemmas through K3 | README: CC BY-SA 4.0 for content | **Cloud** (raw GitHub) |
| **Tatoeba** `kor` + links to `eng`, `deu` | `ko-sentences-tatoeba-en`, `-de` (one translation language each) | CC BY 2.0 FR | Actions / local |
| **Unihan** (already the `unihan` remote pack) | Hanja readings in Hangul (`kHangul`), the 1,800 education Hanja (`kKoreanEducationHanja`), name Hanja (`kKoreanName`) | Unicode License v3 | Already pinned |
| ko.wiktionary "한문 교육용 기초 한자 1800" appendix | Middle-school 900 / high-school 900 split of the education Hanja (Unihan gives the set, not the split) | CC BY-SA 4.0 | Actions (check at pin time) |
| **Noto Sans KR / Noto Serif KR** (google/fonts) | Optional Korean study faces as installable font packs, like the hanzi faces | SIL OFL 1.1 | Cloud |
| mecab-ko-dic (eunjeon) / `kagome-dict-ko` (Go) | Alternative lemmatiser (morphological analysis) | Apache-2.0 (data) / MIT (Go module); built partly from corpus data whose provenance is not documented | Not planned (ruling 8.3) |
| 표준국어대사전, 우리말샘 (NIKL) | Monolingual Korean definitions | CC BY-SA 2.0 KR, **but their quoted examples from publications are not open** (mirror README) | Not planned |
| Not usable | TOPIK official word lists and past papers (copyright), NIKL 2003 learners' vocabulary list (no licence stated), Naver/Daum dictionaries, krdict audio and pictures, Sejong corpus (restricted), Kokoro (no Korean voice) | — | — |

## 4. Rules

The Russian plan's §4 applies unchanged: licensing first (licence recorded from the source's own page at pin time
in `manifest.json`, `LICENSE`, `ATTRIBUTION.md`, `docs/sources.md`, `LICENSING.md`, checked by
`scripts/check-sources.mjs`); one language pair per meaning pack; shared data in language-only packs; native-teacher
review of every learner-facing item the project writes or chooses; third-party bulk text not rewritten (fixes in a
committed overrides/skip file the builder reads); data runs where it can reach; profile fields instead of code
comparisons; unchanged repo rules (`AGENTS.md`, contracts on both sides with a `ContractVersion` bump, fuzz every new
parser, never loosen a test, one PR per item, merge `develop` in, close issues by hand); unattended decisions go into
§8 with the date.

Korean additions:

- **Teacher personas** for the §4 review:
  - `ko-teacher-1`: a native Korean speaker from Seoul, fifteen years teaching Korean as a foreign language to adults
    at a university language institute (KLI), TOPIK I–II, strict about standard pronunciation, spacing (띄어쓰기) and
    natural speech levels;
  - `ko-teacher-2`: a native Korean speaker who grew up partly in Germany, teaches Korean to German- and
    English-speaking adults and writes graded readers; checks the English and German glosses and false friends as
    well as the Korean;
  - `ko-adjudicator`: the head of a Korean-as-a-foreign-language department, sees both reviews and the builder's hard
    facts and decides every point. Rounds repeat until the adjudicator has no blocking point.
- **krdict media never ships.** The export carries `sound` and picture URLs; builders drop them. Nothing links to
  NIKL's media server either (no hot-linking of files that are not open).
- **The export is cleaned, not edited.** krdict's XML has stray control characters (e.g. U+0008 inside Arabic
  definitions) that make a strict parser fail; the builder strips C0 controls other than tab/newline and counts them
  in `REPORT.md`.
- **Hangul is stored precomposed (NFC).** Input in conjoining jamo (some IMEs, copied PDFs) is normalised before
  search, answers and lookups.

## 5. Work items

Each item is one agent and one PR from the latest `develop`. "Cloud" means a cloud session can build and test it
fully; "Actions" means a `korean-packs` workflow builds the data; "Local" means the owner's machine. TR means the §4
teacher review with its `REVIEW.md`.

### Wave 0

**K0. Licences and sources record** — Cloud.
- Scope: `docs/sources.md` section "Korean" (§3's table with used, rejected and why), `LICENSING.md` rows (CC BY-SA
  2.0 KR added as a licence the project ships, per Q1), `check-sources` rules for every `ko-*` and `krdict-*` pack id,
  the `remote-packs.tsv` rows' conventions (`language ko`, gloss `-`/`de`/`es`), CC BY-SA 2.0 KR licence text as
  `LICENSE` for the krdict packs.
- Acceptance: `make docs-check` green; nothing bundled. No TR.
- Depends on: Q1.

### Wave 1 (parallel)

**K1. Korean language foundation** — Cloud.
- Scope: profile changes (`Compounds: false`; reading types `pron` for the standard pronunciation in Hangul and
  `rr` for Revised Romanisation as a romanisation with its own Show switch, per Q3; Hanja counted as Korean script in
  `FitsScript`); NFC normalisation of Hangul input on both sides; search: Hangul exact and prefix (exists for
  alphabets; check it on syllable blocks), **initial-consonant search** (ㅅㄹ finds 사랑, the 초성 search every Korean
  dictionary has), RR search (`saram` finds 사람) if Q3 allows, Hanja search (學校 finds 학교 through `origin`); typed
  answers: NFC, spacing differences tolerated (공부 하다 = 공부하다) and shown corrected; a shared Hangul module on
  both sides (decompose/compose syllables into jamo, batchim tests, RR from the pronunciation); workspace creation
  offers Korean with meaning language en (de per Q2); workspace emblem per ruling 8.8.
- Acceptance: contracts (profiles, search, answers, romanisation) with fixtures on both sides; RR fixtures checked
  against the official examples of the 2000 romanisation rules (문화체육관광부 고시) including assimilation (신라
  Silla, 종로 Jongno) and the tensing it does not write (울산 Ulsan); e2e: create a Korean workspace. No TR.
- Depends on: none.

**K2. krdict word data and meaning packs** — Cloud (tool, fixtures, packs: the source is reachable).
- Scope: `server/tools/koreanpacks build --krdict <clone>` writes:
  - `ko-words` (language-only `json`, gloss `-`, licence CC BY-SA 2.0 KR): one entry per krdict lexical entry, keyed
    `krdict:<id>` (homonyms stay apart: 배¹ pear, 배² ship, 배³ belly), headword, part of speech, standard
    pronunciation (`pron`, length marks ː kept as a reading detail and dropped from RR), Hanja/원어 as an attr
    (`origin`, Hanja only when every character is Han, else the loanword's source language and form, e.g. television),
    learner level, semantic category, the sample conjugated forms (활용) as a short "forms" list with their
    pronunciations, related words (synonyms, derivatives) as links, and the grammar expressions (문법‧표현) as their
    own entries of kind `grammar`;
  - `krdict-en` (`glosses-json`, ko→en): per sense the English equivalent (`lemma`) as the short meaning and the
    translated definition as the long one; senses in krdict order;
  - `krdict-es` and other pairs only per Q4;
  - `korean-packs` workflow (label-triggered, as `russian-packs.yml`) for the Actions-only inputs of later items,
    pin lines in the summary.
- Engine: nothing new expected (the Russian keyed-entry and `glosses-json` work covers it); a word page row for
  `origin` and `pron` is K8's.
- Acceptance: hand-made fixture of ≈ 30 entries (homonyms, a 하다 verb, irregular verbs, a particle, an ending, a
  grammar expression, a loanword origin, an entry with control characters) and golden output; `REPORT.md` with the
  counts of §3; importer fuzzed if it gains a parser; the release zips built. TR of a 300-word sample of the English
  short meanings of 초급/중급 words (krdict's English is sometimes a definition, not a word: the short form is chosen
  by a rule, and the reviewed exceptions go into `overrides.tsv`).
- Depends on: K0.

**K10. Learning Hangul** — Cloud. TR.
- Scope (`apps/web/src/lib/features/scripts`, `data/hangul.json`):
  - a **final consonants** group: the seven final sounds (ㄱ ㄴ ㄷ ㄹ ㅁ ㅂ ㅇ), which letters fall into each, double
    batchim (값, 닭, 앉다) with which consonant is read;
  - **Build a syllable** gains final consonants that change the sound and shows the pronunciation in Hangul brackets
    ([갑] for 값);
  - **Read** mode gains sound-change practice in four short groups: liaison (음악 [으막]), nasalisation (한국말
    [한궁말]), tensing (학교 [학꾜]), ㅎ (좋다 [조타]) — the reading note explains the rule once, in the interface
    language;
  - per-language trainer text (`{"en","de"}`) as Russian R10 (ruling 22b); word list grown to ≈ 60 words with English
    and German glosses and RR;
  - **Type** mode with the on-screen 2-set keyboard (K11);
  - **Write** mode per Q7.
- Acceptance: trainer tests; screenshots Day/Night, phone/desktop, en/de/ja; TR of every note, word, gloss, RR and
  pronunciation, `data/REVIEW.md`.
- Depends on: K1 (Hangul module).

**K11. On-screen 2-set keyboard** — Cloud.
- Scope: the Russian R11 keyboard sheet gains a Korean layout (두벌식) with a jamo **composition automaton** (ㅎ+ㅏ+ㄴ →
  한; a following vowel moves the batchim to the next block: 한+ㅏ → 하나; Shift for the tense consonants and ㅒ ㅖ;
  backspace removes one jamo), in the answer fields of reverse, cloze, dictation, the trainer's type mode and Search.
  Off by default, remembered per workspace.
- Acceptance: automaton contract with fixtures (every composition and backspace case) on the web side; a11y (axe),
  focus, phone/desktop shots. No TR.
- Depends on: K1.

**K14. Korean grammar lessons (`ko-grammar` English, `ko-grammar-de` German explanations per Q6)** — Cloud. TR.
- Scope: ≈ beginner to intermediate, about 90–120 points in qinqin's own order and words (CC BY 4.0): particles one by
  one (이/가, 은/는, 을/를, 에, 에서, 도, 만, 와/과, 하고, (으)로, 의, 부터/까지), speech levels (해요체 first, then 합니다체,
  then 반말), the copula and 아니다, 있다/없다, tenses (-았/었-, -겠-, -(으)ㄹ 거예요), negation (안, 못, -지 않다),
  connectives (-고, -아서/어서, -(으)니까, -지만, -(으)면), honorific -(으)시-, irregular verbs by class, adnominal forms
  (-는, -(으)ㄴ, -(으)ㄹ), common patterns (-고 싶다, -(으)ㄹ 수 있다, -아야/어야 하다, -아/어 보다, -(으)려고); 4–8
  examples each with pronunciation where it differs and translations; `authored/` + `scripts/build-grammar-pack.mjs
  --pack ko`. Each lesson links the krdict grammar entry it explains (`ko-words` kind `grammar`) so a Reader lookup of
  an ending can open the lesson.
- Acceptance: pack checks; TR rounds until no blocking point; `REVIEW.md`; `COVERAGE.md`.
- Depends on: none (K2 for the links; can land first and gain them).

**K12. Korean fonts** — Cloud. Optional (Q8).
- Scope: Noto Sans KR and Noto Serif KR as installable font packs on the hanzi-face pattern (`prepare-font-pack.mjs`,
  OFL, pinned by commit), Hangul and the Hanja of `ko-words` only, for people whose device font is poor; the device
  font stays the default (every phone and desktop OS ships a Korean font).
- Acceptance: `check-sources` rule j; shots. No TR.
- Depends on: none.

### Wave 2

**K3. Word forms and particles (`ko-lemma`)** — Cloud.
- Scope: a Korean rule table on the existing chained-suffix engine (`docs/contracts/lemma/README.md`), **run on
  jamo**: the server decomposes a word into conjoining jamo before `Deinflect` and recomposes every candidate, so a
  rule can take ㅆ어요 off 갔어요 and give 가 + 다 (ruling 8.3). The table covers:
  - **particles** after nouns and pronouns, from krdict's 157 조사 with their batchim alternants (이/가, 을/를, 은/는,
    과/와, (으)로) and stacks (에서는, 에게도, 까지만), with the contractions 난/넌/날 (나는, 너는, 나를), 내가/네가/제가;
  - **verb and adjective endings** from krdict's 504 어미 and the grammar expressions: final (-아요/어요, -습니다/ㅂ니다,
    -다, -니, -자, -(으)세요), pre-final (-았/었/였-, -겠-, -(으)시-), connective and adnominal endings, with 하다 → 해/했
    and vowel contraction (가아 → 가, 오아 → 와, 되어 → 돼);
  - **irregular classes** (ㄷ 듣다→들어, ㅂ 춥다→추워, ㅅ 짓다→지어, ㅎ 그렇다→그래, 르 모르다→몰라, 러 이르다→이르러,
    우 푸다→퍼, ㄹ-drop 살다→사세요, 으-drop 쓰다→써), each a class the rules move through and checked against the
    dictionary entry's part of speech;
  - the copula (-이에요/예요, -입니다, 이다 after a noun: 학생이에요 → 학생 + 이다).
  Each candidate is checked against `ko-words`; an ambiguous form lists every reading (가요: 가다 go / 가요 popular
  song; 나는: 나 + 는 / 나다 + -는). The Reader, lookups, the add-on and `POST /api/segment` show the dictionary word
  and the chain of reasons ("past", "polite", "subject particle").
- Acceptance: lemma contract extended (Korean `deinflect.json` cases and the jamo step); **all 35,586 krdict sample
  forms resolve to their entry** (a test over the real data, opt-in like the other real-data tests, with a written
  budget for the misses) and a held-out set from English Wiktionary's conjugation tables; fuzzed; the work budget of
  `budget.json` holds; e2e: a Korean paragraph in the Reader resolves every word. TR of the rule `reason` labels
  only (they are learner-facing).
- Depends on: K1, K2.

**K5a. `ko-frequency`** — Cloud.
- Scope: FrequencyWords `ko_full.txt` at a pinned commit; every eojeol's count added to the lemmas K3 gives it (an
  ambiguous form split by the entries' learner level, the most basic first, recorded in `REPORT.md`); particles and
  endings counted too (so 이/가 rank where they belong); a stoplist of names and subtitle junk.
- Acceptance: golden fixture; Top 500/1000/2000 decks appear with no web change; TR of the Top 500 (junk, vulgarity,
  missing core words).
- Depends on: K3.

**K5b. `ko-levels`** — Cloud.
- Scope: krdict's `vocabularyLevel` as a `levels` pack with three levels, labelled "Basic Korean Dictionary level:
  beginner / intermediate / advanced (not TOPIK)" (ruling 8.6). Advanced holds 36k words, so its level deck is split
  by `ko-frequency` rank into "advanced, most frequent 2,000" and the rest.
- Acceptance: level decks in Ready-made decks with no web change; the course can fill from it.
- Depends on: K2 (K5a for the split).

**K4. Wiktionary fill-ins** — Cloud/Actions.
- Scope: `ko-words-wiktionary` (language-only: words krdict lacks, with part of speech and Hanja) and
  `enwiktionary-ko-en` (ko→en meanings for them), from the kaikki.org Korean extract; words krdict already has are not
  repeated. A `gaps.tsv` of frequent words with no meaning in a pair.
- Acceptance: fixtures; `REPORT.md`. No TR (bulk data).
- Depends on: K2, K5a (for the gaps list).

**K7. Pronunciation and romanisation in the app** — Cloud.
- Scope: the word page, popup and cards show the standard pronunciation in brackets **only when it differs from the
  spelling** (학교 [학꾜], 값 [갑]; not 나무), so it is a reading aid that appears where Korean learners need it; RR
  per Q3; the Reader's `readings` setting (never/always/smart) shows pronunciation brackets over words whose sound
  differs, off by default.
- Acceptance: settings contract; Reader e2e and shots. No TR (rendering).
- Depends on: K1, K2, K3.

### Wave 3

**K8. Word page and cards for Korean** — Cloud.
- Scope: Hanja (per Q5) with each character linked to its character page, loanword origin as a line ("from English
  television"), learner level badge, the sample forms folded as "Forms", the grammar expression page (an ending's
  meaning and its lesson link), related words, examples (K6), krdict's Korean-only example phrases as "More examples"
  (no translation shown, lookups on tap).
- Acceptance: contract fixtures; shots; e2e of a Korean deck through a study session. No TR (labels follow the en/de/ja
  interface rule).
- Depends on: K2, K7.

**K9. Hanja** — Cloud (Unihan already pinned). TR of the lists.
- Scope: the `unihan` importer keeps `kHangul` and `kKoreanEducationHanja`; a Korean character page for a Hanja (its
  Hangul reading 음, its Korean meaning 훈 from English Wiktionary's Korean Hanja entries, the `ko-words` words that
  use it: 學 → 학교, 학생, 과학); `ko-hanja` levels pack of the 1,800 education Hanja (middle school 900 / high school
  900); Hanja cards (character → reading and meaning) only as a ready-made deck, never in the default study path.
- Acceptance: importer tests; character-page shots; TR of the 900+900 split and the first 300 meanings.
- Depends on: K2, K4.

**K6. Example sentences** — Actions.
- Scope: `ko-sentences-tatoeba-en` and `ko-sentences-tatoeba-de` (one translation language each), filed under lemmas
  through K3, at most five per word, shortest first, a committed skip list.
- Acceptance: fixtures; TR of the sentences shown for the starter set and the beginner course words.
- Depends on: K3.

**K13. Topic labels for Korean** — Cloud. TR.
- Scope: `server/internal/topics/labels/ko.json` for beginner and intermediate words, **seeded from krdict's
  `semanticCategory`** (present on 4,447 of 5,000 sampled entries) mapped onto qinqin's topics by a reviewed mapping
  table, the rest by `scripts/topic-agents.mjs`.
- Acceptance: the labels process (two teacher agents + adjudicator), coverage report.
- Depends on: K2, K5b.

### Wave 4

**K15. Starter mode set (`starter-ko.json`)** — Cloud. TR.
- Scope: ≈ 150 common picturable words with pronunciation, a one-word gloss and an openmoji/mulberry picture, targets
  in `ko-words`.
- Acceptance: starter tests; TR of every word, gloss (en, de) and picture pairing.
- Depends on: K2.

**K16. Korean course (`ko-course`, ≈ beginner to intermediate)** — Cloud. TR.
- Scope: a start section "Before the words": Hangul in groups (units whose script lessons open the K10 trainer),
  syllable blocks, final consonants, the main sound changes, first phrases in 해요체 (안녕하세요, 감사합니다,
  주세요); then beginner and intermediate sections filled from `ko-levels`, topic labels and `ko-grammar`, one short
  reading text per unit with translations (English and German per Q6), within the four-new-word check of
  `server/internal/courses/realdata_test.go`; the non-Han course engine path that Russian R16 built.
- Acceptance: course contract tests; the real-data check; TR rounds on the whole course, `plugins/data/ko-course/REVIEW.md`.
- Depends on: K5b, K10, K13, K14.

**K17. Ready-made decks** — Cloud. TR.
- Scope: what comes for free (Top decks, level decks, course units, education Hanja) plus `ko-decks` (≈ 8 lists:
  survival phrases, native and Sino-Korean numbers with counters, family and address terms, food, the 50 most common
  irregular verbs, particles in context, konglish/loanwords, false friends for German and English speakers) as the
  Russian `ru-decks` mechanism.
- Acceptance: decks appear with their licence; TR of each list.
- Depends on: K2, K5a, K5b.

### Wave 5

**K18. Reader and add-on extras** — Cloud.
- Scope: Korean in the browser add-on (whole-word lookup through K3, like #698), word counts (`wordCounts: true`),
  translation exercises, Korean news feeds for the Reader's feed list if one with an open feed exists (checked then),
  the stories feature in Korean.
- Depends on: K3, K7.

**K19. Practice drills** — Cloud. TR of items.
- Scope: a particle drill (이/가 vs 은/는 vs 을/를 in short frames), a conjugation drill (polite present/past of a verb
  from its class), a native vs Sino-Korean numbers drill. Shown by profile fields.
- Depends on: K3, K8.

**K20. End-to-end, screenshots, docs, handoff** — Cloud.
- Scope: e2e of the whole path (new workspace → Hangul → course unit → Reader lookup with particles → deck session),
  screenshots, wiki pages (Getting started, Scripts trainer, Searching, Reader, Data and licences), `docs/releases/NEXT.md`,
  the owner checklist.
- Depends on: all.

Parallel plan: K0 alone; then **K1, K2, K10, K11, K12, K14** at once; then **K3, K5b, K4**; then **K5a, K7, K6, K9,
K13**; then **K8, K15, K16, K17**; K18, K19, K20 last. Unlike Russian and Portuguese, no item needs the owner's
machine: every source is reachable from the cloud or from Actions.

## 6. Owner checks (before release)

- The pins and release zips of every `ko-*`/`krdict-*` pack.
- Real Korean text in the Reader (a news article): particles and endings resolved, ambiguous forms, the pronunciation
  brackets, Hanja on the word page.
- A Korean deck through a study session, typed answers with the device IME and with the on-screen keyboard.
- The Hangul trainer on the phone, including sound changes.
- The first units of the course and the Starter words (the agents' review is not a person's).
- The device voice on the phone reading Korean.
- The workspace emblem (ruling 8.8), the screenshot set.

## 7. Not in scope

- A Korean interface.
- A natural (server) voice for Korean (ruling 8.9; follow-up issue).
- Course sections beyond ≈ intermediate; TOPIK exam preparation.
- North Korean standard (문화어) spellings and vocabulary.
- Middle Korean, Hanja-mixed text (국한문혼용) reading.
- Monolingual Korean definitions (표준국어대사전, 우리말샘).
- Handwriting input (drawing Hangul to search).

## 8. Proposed rulings (2026-12-22, unattended; the owner can change any)

1. **krdict is the backbone, from the GitHub mirror.** It was made for learners, has English on every sense, learner
   levels, Hanja, standard pronunciation, sample forms and grammar expressions, and is reachable from the cloud at a
   pinned commit. Wiktionary only fills gaps. Reason: one reviewed learners' source beats a merged crowd source for
   beginners. Cost: CC BY-SA 2.0 KR (Q1).
2. **Packs from krdict stay under CC BY-SA 2.0 KR**, not relicensed to 4.0, and are kept apart from 4.0 packs (one
   source per pack). Reason: §4(b) of 2.0 KR does not clearly reach 4.0; keeping the source's own licence needs no
   interpretation.
3. **A rule table on jamo, not a morphological analyser.** Korean inflection is regular enough for chained suffix
   rules once words are decomposed into jamo, the engine and its contract exist, the 35,586 krdict sample forms are a
   ready test set, and no dictionary of hundreds of megabytes or unclear corpus provenance (mecab-ko-dic) enters the
   binary. Reason: licensing first, one engine for every language. If K3's real-data test misses more than its budget,
   a mecab-ko-dic option is reconsidered with the owner.
4. **The standard pronunciation is a reading, shown only where it differs from the spelling.** Reason: Hangul is
   phonemic enough that a bracket on every word is noise; the brackets matter exactly where sound changes apply.
5. **Speech levels**: course and starter content start in 해요체 (polite informal), add 합니다체, and teach 반말 last.
   Reason: the order of every mainstream textbook; the teachers can move it.
6. **Levels are labelled as krdict's own** (beginner/intermediate/advanced, "not TOPIK"). Reason: TOPIK lists are not
   open; a label must not claim an exam level.
7. **Hangul trainer: no romanisation answers once Hangul is learned.** RR appears in the trainer as a learning aid
   and, elsewhere, only per Q3. Reason: as Russian ruling 9.2.
8. **Workspace emblem: a letter badge (한), not a flag.** Reason: as Russian ruling 7.8.
9. **No natural voice for Korean in this run**: Kokoro has no Korean; the device voice (Android, iOS, Windows, macOS
   all ship ko-KR) speaks. A follow-up issue records the research.
10. **Korean-only krdict examples are shown without translation** under "More examples", with lookups on tap; only
    Tatoeba sentences (with translations) become cards. Reason: 228k examples are a strong reading resource; an
    untranslated example on a card is not.

## 9. Choices only the owner can make

**Owner answer (2026-12-22): all eight recommendations taken** (Q1 a, Q2 b, Q3 b, Q4 b, Q5 a, Q6 a, Q7 a, Q8 b).

| # | Question | Options | Recommendation |
|---|---|---|---|
| Q1 | **Accept CC BY-SA 2.0 KR** for the krdict packs? | (a) Accept, packs ship under 2.0 KR with notices. (b) Refuse: Korean gets only Wiktionary data (no learner levels, thinner meanings) | **(a)**: it is the same share-alike, attribution-only licence family already accepted at 3.0, and krdict is the only open learners' dictionary with levels |
| Q2 | **German meanings** (krdict has none; German Wiktionary has almost no Korean) | (a) English only for Korean. (b) An AI-written `ko-de-ai` pack (like `de-hr-ai`) for the ≈ 11,300 beginner and intermediate words, written from krdict's English and Korean definitions, labelled AI, a sample teacher-reviewed. (c) Machine-translated English | **(b)**, after K2 lands, labelled clearly; German explanations in the trainer, grammar and course are written by us anyway (Q6) |
| Q3 | **Where Revised Romanisation appears** | (a) Trainer only (as Russian). (b) Trainer + search by RR, never shown elsewhere. (c) Also a reading with a Show switch, off by default | **(b)**: typing `saram` to find 사람 helps before the keyboard is learned, and nothing romanised is on screen to lean on |
| Q4 | **More krdict meaning languages** (it has 11: Spanish, Japanese, Chinese, French, Russian, …) | (a) English only (and German per Q2). (b) Also Spanish (qinqin has a Spanish interface). (c) All eleven | **(b)**: one small extra pack for an existing interface language; the rest when someone needs them |
| Q5 | **How visible Hanja are** | (a) Word page line + Hanja character pages + an education-Hanja deck, nothing in the Reader. (b) Also a Reader setting to show Hanja over Sino-Korean words. (c) Leave Hanja out | **(a)**: useful for learners who know Chinese or Japanese, invisible for everyone else |
| Q6 | **Explanation languages** for the grammar lessons and course | (a) English and German (as Russian). (b) English only | **(a)**, matching Russian and Portuguese |
| Q7 | **Write mode for Hangul** (no licensed stroke data exists) | (a) Draw our own stroke data for the 51 jamo (small, CC BY 4.0, teacher-reviewed against the standard order). (b) No write mode | **(a)**: 51 simple shapes, the trainer gains its fifth mode, and Cyrillic could follow later |
| Q8 | **Bundle Korean font packs** (K12) | (a) Optional Noto Sans/Serif KR packs. (b) Device fonts only | **(b) for now**: every device ships a good Korean font; K12 waits until someone reports a poor one |

## Appendix A. Measurement notes (2026-12-22)

- krdict mirror `spellcheck-ko/korean-dict-nikl` @ `42c0d01889f3` (2026-07-01), `krdict/001.xml`–`011.xml`,
  `creationDate` 2026/06/19. Parsed with control characters removed: 56,555 `LexicalEntry`, 76,833 `Sense`; lexical
  units: 단어 51,555 (초급 2,501, 중급 8,820, 고급 36,294, none 3,940), 구 1,120, 관용구 2,227, 속담 657, 문법‧표현 996;
  `origin` on 36,151 entries; a pronunciation `WordForm` on 46,661; `WordForm` types 발음 50,954, 활용 35,586;
  example types 구 365,134, 문장 165,631, 대화 63,203; `Equivalent` languages (senses): English 75,145, Chinese 75,145,
  Japanese 75,144, French 75,144, Arabic 75,143, Vietnamese 75,142, Spanish 75,142, Mongolian 75,136, Thai 75,136,
  Russian 75,135, Indonesian 75,093.
- kaikki.org English Wiktionary "Korean": 57,810 distinct word forms; 12,623 senses of part of speech Character.
- kaikki.org German Wiktionary: no Korean (Koreanisch) extract listed.
- Blocked from the cloud session: krdict.korean.go.kr, opendict.korean.go.kr, downloads.tatoeba.org.
