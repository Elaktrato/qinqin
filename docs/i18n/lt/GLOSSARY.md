# Lithuanian glossary (qinqin, lt)

Standard Lithuanian (bendrinė kalba) as Lithuanian software writes it (Google, Microsoft, Apple and Mozilla in
Lithuanian, Lithuanian government sites). The typical reader is a Lithuanian who learns Japanese, Chinese, Korean,
German or another language, or a learner of Lithuanian who wants the interface in Lithuanian, often on a phone. Follow
the VLKK (State Commission of the Lithuanian Language) recommendations: no barbarisms, no calques.

## Address and verb forms

- The learner is **jūs** (polite plural), lowercase in running text: "Jūsų kortelės", "Ar norite…?". Never "tu".
  Mails use jūs too.
- **Buttons, menu items, tabs and actions** use the **infinitive**: Išsaugoti, Atšaukti, Ištrinti, Pridėti kortelę,
  Pradėti mokytis, Tęsti, Uždaryti, Prisijungti. (This is the convention of Lithuanian Windows, Office and Firefox.)
- **Instructions in prose** use the imperative of jūs: Įveskite slaptažodį. Pasirinkite kaladę. Bandykite dar kartą.
  "Prašome" only in a polite request in a message, never on a button.
- **Status messages** prefer the passive participle or a noun: Išsaugota. Ištrinta. Slaptažodis pakeistas. Įkeliama…
- **Sentence case** in titles and buttons (Paskyros nustatymai, not Paskyros Nustatymai).

## Plurals (important)

Lithuanian has four ICU plural categories, and **every plural must have exactly these four branches: `one`, `few`,
`many`, `other`** (the app's check refuses any other set):

- `one`: 1, 21, 31 … (not 11): nominative singular: `# kortelė`
- `few`: 2–9, 22–29 … (not 12–19): nominative plural: `# kortelės`
- `many`: fractions (1,5): genitive singular: `# kortelės`
- `other`: 0, 10–20, 30 …: genitive plural: `# kortelių`

Example: `{count, plural, one {# kortelė} few {# kortelės} many {# kortelės} other {# kortelių}}`.
`{count, plural, one {# žodis} few {# žodžiai} many {# žodžio} other {# žodžių}}`,
`{count, plural, one {# diena} few {# dienos} many {# dienos} other {# dienų}}`,
`{count, plural, one {# minutė} few {# minutės} many {# minutės} other {# minučių}}`.
The adjective and verb agree inside each branch: `one {# nauja kortelė} few {# naujos kortelės} many {# naujos
kortelės} other {# naujų kortelių}`; `one {Ištrinta # kortelė} few {Ištrintos # kortelės} many {Ištrinta # kortelės}
other {Ištrinta # kortelių}`. If the English `one` branch has no number ("a card"), write the Lithuanian branch with `#`
anyway: `one` also covers 21, 31, 101 …, so a `one` branch without `#` ("Ištrinta kortelė") is wrong for those counts. A `=0` branch the English has
stays (translated) in addition to the four.

## Arguments and cases

- `{name}`, `{deck}`, `{title}`, `{language}`, `{user}` … arrive in the nominative and **cannot be declined**. Build the
  sentence so the argument stays in the nominative: put a declinable noun before it as apposition ("kaladė „{deck}“",
  "kaladėje „{deck}“", "naudotojas {name}", "naudotojui {name}") or use a colon ("Kalba: {language}"). Never write a
  case ending onto a placeholder.
- `{language}` is a language name in the interface language: write "kalba: {language}" or "{language} (kalba)" where a
  case would be needed. Where the English builds "{language} words", write "žodžiai ({language})" or rephrase.
- **Gender:** a `{name}` person can be a man or a woman. Avoid past active participles and adjectives that agree with
  the person ("{name} prisijungė" is fine: the past tense has no gender; "{name} yra prisijungęs" is not). Prefer finite
  verbs and nouns.
- `{count}` outside a plural (e.g. "{count} / {total}") stays as is.

## Terms (use these every time)

card kortelė · flashcards kortelės · deck kaladė · note (flashcard note) įrašas · review (SRS) kartojimas, to review
kartoti · due (cards) laukia kartojimo / reikia kartoti · new (card) nauja · learning mokomasi · known / mature
išmokta · leech „dėlė“ (nuolat pamirštama kortelė) · interval intervalas · ease lengvumas · streak serija · goal
tikslas · XP XP · achievement pasiekimas · level lygis · workspace darbo sritis · study language mokomoji kalba ·
interface language sąsajos kalba · meaning language (gloss) reikšmių kalba · dictionary žodynas · entry įrašas
(žodyno įrašas) · word žodis · character (Chinese/Japanese) rašmuo (pl. rašmenys) · kanji kanji · reading (of a word)
tarimas / skaitymas (for kana readings: skaitymas) · stroke order brūkšnių tvarka · sentence sakinys · example
pavyzdys · grammar gramatika · lesson pamoka · course kursas · unit skyrius · section dalis · reader (feature) Skaityklė
· book knyga · chapter skyrius · library biblioteka · feed (RSS) naujienų srautas · journal dienoraštis · AI DI
(dirbtinis intelektas): write "DI" in labels, "dirbtinis intelektas" once in long help · practice pratybos · drill
pratimas · dictation diktantas · translation vertimas · quiz testas · exam egzaminas · practice exam bandomasis
egzaminas · group grupė · friend draugas · member narys · invite pakviesti · settings nustatymai · account paskyra ·
profile profilis · password slaptažodis · passkey prieigos raktas · two-factor dviejų veiksnių · sign in prisijungti ·
sign out atsijungti · sign up užsiregistruoti · user naudotojas · admin administratorius · server serveris · pack
(data pack) paketas (duomenų paketas) · import importuoti · export eksportuoti · backup atsarginė kopija · restore
atkurti · upload įkelti · download atsisiųsti · delete ištrinti · remove pašalinti · edit redaguoti · save išsaugoti ·
cancel atšaukti · close uždaryti · back atgal · next toliau / kitas · previous ankstesnis · done baigta / atlikta ·
search ieškoti / paieška · filter filtras · sort rūšiuoti · undo anuliuoti · copy kopijuoti · share bendrinti · link
nuoroda · email el. paštas (address: el. pašto adresas) · notification pranešimas · reminder priminimas · theme tema ·
font šriftas · audio garsas · voice balsas · microphone mikrofonas · offline neprisijungus · sync sinchronizuoti ·
browser naršyklė · add-on (browser) priedas · app programėlė · home (page) pradžia · stats statistika · today šiandien.

Brand and technical names stay: qinqin, FSRS, Anki, PWA, XP, HSK, JLPT, TOCFL, TOPIK, OCR, CSV, JSON, URL, API, SMTP,
OIDC, S3, WebAuthn, and every dictionary, pack, font and licence name. Language names are adjectival genitives with
"kalba" where needed (anglų, japonų, kinų, korėjiečių, vokiečių, prancūzų, ispanų, portugalų, rusų, kroatų, lietuvių,
malajų, indoneziečių, italų, arabų kalba); alone in a list they may stand as "anglų", "japonų" only if the list is
clearly of languages, else "anglų k." is not used: write the full "anglų kalba".

## Typography

- Quotes: Lithuanian „…“ (low-high) for a button, screen or setting named in running text: spustelėkite „Išsaugoti“.
- Settings paths: „Nustatymai → Paskyra“.
- Ellipsis: one `…` as in the English (Įkeliama…, Išsaugoma…).
- Dash: a spaced en dash – where English uses a dash in prose; keep ranges as the English writes them.
- Decimal comma and thousands spaces come pre-formatted in arguments; never add separators to an argument.
  `{percent}%` keeps the English spacing.
- Keyboard keys stay as printed: Shift, Enter, Backspace, Esc, Tab, tarpo klavišas for Space in prose.
- Lithuanian letters always (ą č ę ė į š ų ū ž), never stripped.

## Keep exactly

Every placeholder (`{name}`, `{count}` …), every ICU construct (translate only the text inside branches; never the
keys `one`/`few`/`many`/`other`/`=0` or `select` values), `#`, HTML-like tags (`<b>`, `<a>`, `<link>` …), Markdown,
`\n`, URLs. A `select` keeps all its branches including `other`.

## General phrases

Loading… Įkeliama… · Saving… Išsaugoma… · Saved. Išsaugota. · Sending… Siunčiama… · Checking… Tikrinama… · Deleting…
Trinama… · Could not save. Nepavyko išsaugoti. · That did not work. Nepavyko. · Try again / Retry Bandyti dar kartą ·
Something went wrong. Kažkas nepavyko. · Are you sure? Ar tikrai? · Optional neprivaloma · Required privaloma ·
On / Off Įjungta / Išjungta · Yes / No Taip / Ne · Learn more Sužinoti daugiau · See all Rodyti viską.

## Settled during drafting (use these; they override any other choice in the drafts)

two-step / two-factor sign-in dviejų veiksnių prisijungimas · access token prieigos žetonas · revoke (a token, a key)
panaikinti · session (signed-in device) seansas · endpoint galinis taškas · provider (AI, sign-in) teikėjas · tokens
(AI usage) žetonai · passphrase slaptafrazė · off-site backup išorinė atsarginė kopija · cache podėlis · Setup (first
run) Sąranka · maintenance techninė priežiūra · dashboard suvestinė · health (server) būklė · report (moderation, safety,
problem) pranešimas (a problem report: pranešimas apie problemą) · block / unblock blokuoti / atblokuoti · dismiss
atmesti (a banner or notice: paslėpti) · mnemonic / memory hook mnemoninė užuomina · note (the learner's own note on an
entry) pastaba · milestone etapas · challenge iššūkis · widget valdiklis · heatmap aktyvumo žemėlapis · grammar point
gramatikos taisyklė · measure word (Chinese) skaitvardinis žodis · counter (Japanese) skaitiklis · radical (character)
raktas · pitch accent tono kirtis (Hear the pitch: Klausyti tono kirčio) · tone tonas · aspect (Russian) veikslas,
imperfective / perfective eigos / įvykio veikslas · character (length of a text or field, any script) simbolis (simbolių; „ženklas“ only for a stress, tone or accent mark) · graded readers
skaitiniai pagal lygį · feed naujienų srautas (short: srautas) · highlight paryškinimas · bookmark žymė · tag žyma ·
suspend / unsuspend sustabdyti / grąžinti į kartojimą · bury atidėti iki rytojaus (buried: atidėta) · cram intensyvus kartojimas
(Cram these cards: Intensyviai kartoti šias korteles) · lapses pamiršimai · new / learning / young / mature / mastered
nauja / mokomasi / jauna / išmokta / įvaldyta · recall (retention figure) prisiminimas · answer grades „Dar kartą“ /
„Sunku“ / „Gerai“ / „Lengva“ · card types: Vocab „Žodžiai“, Reverse „Atvirkštinė“, Cloze „Praleistas žodis“,
Listening „Klausymas“, Dictation „Diktantas“, Speaking „Kalbėjimas“, Read the sentence „Perskaityti sakinį“, Build the
sentence „Sudėlioti sakinį“ · tile (sentence building) plytelė · Starter words / Starter mode / starter deck
pradedančiųjų žodžiai / pradedančiųjų režimas / pradinė kaladė · theme deck teminė kaladė · level deck lygio kaladė ·
shared deck bendrinama kaladė · Practise (button) Praktikuotis · Practice (area) Pratybos · mistake notebook klaidų
sąsiuvinis · placement test lygio nustatymo testas · journal AI review peržiūra (never kartojimas) · the literal tag
value "leech" stays „leech“; the concept is „dėlė“ · Word Salad stays in English.

## Settled in review round 1

reset (two-step sign-in, a setting, a schedule) nustatyti iš naujo (atkurti only means restore; "password reset link"
slaptažodžio atkūrimo nuoroda stays) · two-step sign-in is always dviejų veiksnių prisijungimas (never dviejų žingsnių
or etapų) · update to version X atnaujinti iki versijos X · a sender ("From {group}") Skelbia / Siuntėjas: …, never
"nuo" · stage (New … Mastered) pakopa · revoke an invite atšaukti kvietimą (tokens and keys: panaikinti) · "su" +
instrumental for a means is an error: write "naudojant …" · host name pagrindinio kompiuterio vardas · Continue with
{provider} Tęsti naudojant {provider} · I know this (button) „Žinau“ · the seed command: komanda „seed“.
release (software) laida (Laidos puslapis, laidos pastabos) · nudge paraginimas · study session sesija · Open (status
of a report or correction) Neišspręsta · levels as level words: Pradedančiųjų / Pradinis / Vidutinis / Pažengusiųjų ·
"nėra ko + infinitive" (never "nėra ką") · mastery map įvaldymo žemėlapis · tutor (AI) korepetitorius · gap in an
exercise tuščia vieta (tarpas is the space character) · fall back to the device voice vėl naudoti įrenginio balsą ·
cloze descriptor praleisto žodžio (never užpildymo) · lapse pamiršimas.
study setup (the study window's choices) mokymosi nustatymai (sąranka is only the first-run setup) · web push
žiniatinklio tiesioginiai pranešimai (push alone: tiesioginiai pranešimai) · Reset to default(s) Grąžinti numatytąjį …
/ Grąžinti numatytuosius nustatymus · vocabulary cards žodžių kortelės (never žodyno kortelės: žodynas is a
dictionary) · {language} in running text: "(kalba: {language})" or "šiai kalbai: {language}", never "kalbai
{language}" · sentence diagram roles: veiksnys, tarinys, papildinys (object), komplementas (Chinese complement),
pažyminys, aplinkybė · visual aids Vaizdinės priemonės · text length counts simboliai (ženklas only for a mark: kirčio
ženklas, prekės ženklas).
