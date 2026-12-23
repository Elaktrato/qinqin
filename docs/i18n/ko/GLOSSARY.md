# Korean glossary (qinqin, ko)

Standard Korean (`ko`, South Korean standard, 표준어 and 한글 맞춤법 spacing). The typical reader is a Korean speaker
who learns Chinese, Japanese, English-language content or German with qinqin, mostly on a phone.

- **Speech level:** sentences, notices, errors and help text use polite **해요체** (저장했어요, 불러올 수 없어요,
  다시 시도해 주세요), as current Korean apps do (Kakao, Toss, Naver). Never 반말, never 하십시오체 except in the
  formal mails (`server/internal/mail/messages/ko.json`: 합니다체).
- **Labels, buttons, tabs, headings, menu items:** short noun phrases (저장, 취소, 카드 추가, 계정 설정), not
  sentences and not imperatives with -세요. A button that confirms an action may use the action noun
  (삭제, 보내기, 가져오기).
- **No pronoun for the learner.** Never 당신 or 너; drop the subject (내 덱 = "my decks" is fine for possessive
  labels: 내 덱, 내 그룹).
- **Spacing (띄어쓰기)** follows 한글 맞춤법: 할 수 있어요, 저장할 수 없어요, 카드 3장, 다시 시도.
- FSRS, Anki, PWA, qinqin, XP, HSK, JLPT, TOCFL, TOPIK, OCR, CSV, URL, API, SMTP, OIDC, S3, WebAuthn and every
  dictionary, pack, font and licence name stay as they are, in Latin letters.

## Grammar traps (read these)

1. **Particles after an argument.** Korean particles change with the last syllable (이/가, 을/를, 은/는, 와/과,
   으로/로), and a `{name}`, `{deck}`, `{language}`, `{title}`, `{count}` can end in anything. Never attach a
   particle straight to an argument. Instead:
   - put a noun after the argument and attach the particle to that noun: `{deck} 덱으로 옮겼어요`,
     `{group} 그룹에 참여했어요`, `{language} 학습`;
   - or use a label: `덱: {name}`, `언어: {language}`, `삭제됨: {name}`;
   - the double form `(으)로`, `을(를)` is the last resort, only where nothing else reads naturally.
   Particles that do not alternate (에, 에서, 의, 도, 만, 부터, 까지, 에게, 한테) may follow an argument directly:
   `{date}에 만듦`, `{name}의 덱`.
2. **Plurals.** Korean has one plural category: `{count, plural, other {카드 #장}}`. Never add `one`. Counters
   follow the noun: 카드 #장, 단어 #개, 책 #권, 덱 #개, 문제 #개, 복습 #회, #일, #분, #명 (people), #건
   (items such as reports, entries, invitations). A plain `{count}` with no plural in English goes into label form
   or with its counter: `카드: {count}장`, `총 {count}개`.
3. **Honorifics:** -시- only in instructions to the learner where it reads naturally (확인해 주세요, 입력해 주세요);
   never for `{name}` (a friend's name gets plain verbs: `{name} 님이 그룹에 참여했어요` is fine with 님).
   Other people named by `{name}` take ` 님` after the argument: `{name} 님`.
4. **Errors:** "Could not X." → `X할 수 없어요.` or `X하지 못했어요.`; "Try again." → `다시 시도해 주세요.`;
   "Something went wrong." → `문제가 생겼어요.`
5. **Status lines:** `불러오는 중…`, `저장하는 중…`, `확인하는 중…`.

## Typography

- Quotes for a feature, button, screen or setting in running text: single curly quotes ‘…’ (‘저장’을 누르세요);
  settings paths with arrows inside one pair: ‘설정 → AI’.
- Ellipsis: one `…` character as in the English.
- Dash: a spaced en dash ` – ` where the English uses a spaced em dash; ranges unspaced (1–5).
- Colon: half-width with a space after it, as the English (`{label}: {value}`); the ` · ` separator stays.
- Numbers and dates arrive already formatted; never add separators to an argument. `{percent}` keeps the English
  spacing.
- Latin letters and digits stay half-width.

## Terms

| English | Korean | Note |
|---|---|---|
| deck | 덱 | as Anki's Korean UI |
| card / flashcard | 카드 / 플래시카드 | counter 장 |
| note (Anki note) | 노트 | a user's own note on an entry = 메모 |
| review (flashcards, noun/verb) | 복습 / 복습하다 | spaced repetition |
| review (journal: the AI's feedback on an entry) | 첨삭 / 첨삭하다 | what a teacher does to a written entry; never 복습 |
| correction (one fix in an entry) | 교정 | |
| due | 복습 예정 | count label 복습 3; "Due only" = 복습 예정만 |
| overdue | 기한 지남 | |
| new / learning / young / mature / mastered | 새 카드 / 학습 중 / 미숙 / 숙련 / 통달 | stages of a card |
| lapse | 망각 | count 망각 3회 |
| leech | 거머리 | as Anki ko; leech rescue = 거머리 카드 구하기 |
| Again / Hard / Good / Easy | 다시 / 어려움 / 좋음 / 쉬움 | grade buttons |
| grade (verb) | 평가하다 | |
| streak | 연속 학습 | "{n}-day streak" = {n}일 연속 |
| goal / daily goal | 목표 / 하루 목표 | |
| XP | XP | |
| level (XP / game) | 레벨 | |
| level (HSK, JLPT, TOPIK, course, level list) | 급 | HSK 3급, JLPT N5; level list = 급별 목록 |
| level check | 실력 점검 | |
| placement / find your place | 시작 위치 찾기 | |
| workspace | 워크스페이스 | |
| study language | 학습 언어 | |
| interface language | 표시 언어 | |
| meaning language (gloss language) | 뜻 언어 | |
| Reader (feature) | 리더 | |
| look up / lookup | 찾아보기 / 사전 찾기 | lookup history = 찾아본 기록; search = 검색 |
| popup | 팝업 | |
| entry (dictionary) | 항목 | headword = 표제어 |
| entry (journal) | 일기 | count #편 |
| reading (of a word) | 읽는 법 | pinyin/kana readings; Korean pronunciation = 발음 |
| gloss / meaning / sense | 뜻 / 뜻 / 의미 | numbered sense = 의미 1 |
| example sentence | 예문 | own sentence = 직접 만든 예문 |
| cloze | 빈칸 채우기 | 빈칸 카드 |
| reverse card | 역방향 카드 | |
| listening / dictation / speaking (card types) | 듣기 / 받아쓰기 / 말하기 | the model pronunciation = 모범 발음 |
| Word Salad (unscramble a sentence) | 문장 배열 | |
| drill | 연습 문제 | |
| practice (area / verb) | 연습 / 연습하다 | |
| course / unit / lesson / section | 코스 / 단원 / 레슨 / 섹션 | section exam = 섹션 시험; unit test = 단원 평가 |
| mistake notebook | 오답 노트 | |
| graded reader | 수준별 읽기 자료 | |
| journal | 일기 | |
| conversation / partner (AI) | 대화 / 대화 상대 | |
| study buddy (mascot) | 학습 친구 | |
| widget | 위젯 | |
| data pack / pack | 데이터 팩 / 팩 | package (server-built download) = 패키지 |
| dictionary | 사전 | |
| frequency list | 빈도 목록 | |
| sources / credits / attribution | 출처 / 크레딧 / 저작자 표시 | |
| backup / restore | 백업 / 복원 | |
| account / administrator / user | 계정 / 관리자 / 사용자 | |
| sign in / sign out / sign up | 로그인 / 로그아웃 / 가입 | |
| two-step sign-in | 2단계 인증 | recovery code = 복구 코드; authenticator app = 인증 앱; the code = 인증 코드 |
| passkey | 패스키 | |
| study session | 학습 세션 | sign-in session = 로그인 세션 |
| offline / sync | 오프라인 / 동기화 | |
| settings / appearance / theme | 설정 / 화면 / 테마 | |
| romanisation | 로마자 표기 | pinyin = 병음, kana = 가나 |
| tone / tone sandhi | 성조 / 성조 변화 | tones 1–4 = 1성–4성, neutral tone = 경성 |
| stroke order / strokes / radical | 획순 / #획 / 부수 | |
| writing pad | 필기 패드 | |
| measure word (Chinese) / counter (Japanese) | 양사 / 조수사 | |
| conjugation | 활용 | |
| look-alike characters | 비슷한 글자 | |
| variant (character) | 이체자 | |
| heatmap / stats / activity | 히트맵 / 통계 / 활동 | |
| milestone | 마일스톤 | achievement = 업적, badge = 배지 |
| study plan / exam target | 학습 계획 / 목표 시험 | |
| browser add-on | 브라우저 확장 프로그램 | |
| highlight (Reader) | 하이라이트 | bookmark = 책갈피 |
| known word / I know this | 아는 단어 / 알아요 | |
| library | 서재 | |
| upload / download / import / export | 업로드 / 다운로드 / 가져오기 / 내보내기 | |
| device | 기기 | device voice = 기기 음성 |
| AI key / provider | AI 키 / 제공업체 | |
| suspend / unsuspend | 출제 중지 / 출제 재개 | bury (until tomorrow) = 내일로 미루기 |
| hint | 힌트 | |
| Check (answer button) | 정답 확인 | |
| Correct! / Not quite. | 정답이에요! / 아쉬워요. | "The answer is X" = 정답: X |
| Retry (button) | 다시 시도 | Try again (a test) = 다시 도전 |
| Not now | 나중에 | |
| vacation | 휴가 | |
| review ahead / cram | 미리 복습 / 집중 연습 | |
| interval / stability / optimise (FSRS) | 간격 / 안정도 / 최적화 | |
| recall | 기억률 | |
| syllable | 음절 | |
| group / friend / challenge | 그룹 / 친구 / 챌린지 | |
| invite / invite link | 초대 / 초대 링크 | |
| inbox | 알림함 | |
| announcement | 공지 | |
| Starter mode / Starter words | 스타터 모드 / 스타터 단어 | |
| General (the default deck) | 기본 | |
| feature switch | 기능 스위치 | |
| report a problem | 문제 신고 | |

## Settled while translating (first catalogue)

| English | Korean | Note |
|---|---|---|
| grammar point | 문법 항목 | |
| main goal | 주요 목표 | |
| maintenance (mode) | 점검 / 점검 모드 | |
| mnemonic | 암기법 | |
| reader key (problem reports) | 열람 키 | |
| shared total (challenge) | 공동 합계 | |
| natural voice | 자연스러운 음성 | |
| moderators / dismiss (reports) | 운영진 / 기각 | |
| Setup (first-run wizard) | 초기 설정 | keeps it apart from Settings (설정) |
| Progress (nav) | 진도 | |
| Ready-made decks / level deck | 준비된 덱 / 급별 덱 | |
| uninstall, remove (packs, languages) | 제거 | deleting user data = 삭제 |
| Read the sentence / Build the sentence (cards) | 문장 읽기 / 문장 만들기 | |
| learner's own proficiency (AI examples, feeds) | 수준 / 초급·중급·고급 | 급 only for exam and list levels |
| audit line | {who} · {what} | actions as noun phrases (계정 생성) |
