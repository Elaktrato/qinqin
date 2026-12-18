# Croatian glossary (qinqin, hr)

Standard Croatian (`hr`): ijekavian, Croatian vocabulary, Croatian computing terms (as Microsoft and Google hr use
them). The typical reader is a Croatian speaker who learns German (or Chinese or Japanese) and uses the app on a phone.

- **Address:** the learner is **ti** everywhere, the mails included (never Vi). Buttons and menu items use the ti
  imperative, as Croatian software does (Spremi, Odustani, Dodaj karticu); instructions too (Odaberi…, Upiši…).
- **Croatian, not Serbian or Bosnian:** tisuća (not hiljada), tjedan (not nedelja/sedmica), točka, račun, računalo,
  datoteka, mapa (folder), izbornik (menu), preglednik (browser), poslužitelj (server), glazba, sveučilište,
  znanost, povijest, obitelj, uvjet, vlak, tko, što. Ijekavian: rječnik, vrijeme, mjesec, primjer, uvijek, lijevo,
  ponoviti, nedjelja. Infinitives end in -ti/-ći (pročitati, a ne pročitat). Use the infinitive after a modal (moraš
  spremiti, never "moraš da spremiš").
- **Diacritics always:** č ć đ š ž. Never write them as c, dj, s, z.
- **Sentence case** in titles and buttons (Postavke računa, not Postavke Računa).
- FSRS, Anki, PWA, qinqin, XP, HSK, JLPT, TOCFL, OCR, CSV, URL, API, SMTP, OIDC, S3, WebAuthn and every dictionary,
  pack, font and licence name stay as they are.

## Grammar traps (read these)

Croatian inflects for case and gender; English placeholders do not. These rules keep a message correct whatever the
argument holds.

1. **Arguments stay in the nominative.** A `{name}`, `{language}`, `{deck}`, `{title}`, `{group}` … arrives in the
   nominative and cannot be declined. Never put it where the sentence needs another case. Rewrite instead:
   - a label: `Špil: {name}`, `Jezik: {language}`, `Izbrisano: {name}`;
   - an apposition after a common noun that takes the case: `u špil „{name}“`, `u grupu {group}`,
     `za jezik {language}` (the common noun inflects, the argument stays as it is);
   - English "Study {language}" → `Uči jezik: {language}` or `Učenje: {language}`, never `Uči {language}` with an
     accusative form you cannot produce.
2. **No past tense or adjective that agrees with an unknown gender.** Croatian past tense and many adjectives show the
   subject's gender (naučio/naučila, spreman/spremna). Neither the learner's gender nor that of `{name}` is known.
   - For the learner (ti): use the present, a noun or an impersonal form: "You reviewed 20 cards" → `Danas ponovljeno:
     20 kartica` or `Ponovljenih kartica: 20`; "Are you ready?" → `Možemo li početi?`; "You're all caught up" → `Sve je
     ponovljeno.`; "You joined {group}" → `Član si grupe {group}` is gendered too, so `Sada si u grupi {group}.`
   - For `{name}`: `{name} se pridružuje grupi` (present), `Novi član: {name}`, `Pridruživanje: {name}`; never
     `{name} se pridružio`. Same for "{name} sent you a request" → `Zahtjev za prijateljstvo od: {name}`.
   - Passive/impersonal is fine for things: `Spremljeno.`, `Kartica je izbrisana.` (the noun's gender is known).
3. **Numbers and nouns agree through plurals.** A count in ICU plural form needs all three Croatian categories:
   `{count, plural, one {# kartica} few {# kartice} other {# kartica}}` (one: 1, 21, 31, …; few: 2–4, 22–24, …;
   other: 0, 5–20, 25–30, … and decimals). Adjectives follow: `one {# nova kartica} few {# nove kartice} other {#
   novih kartica}`. Verbs too: `one {Čeka # kartica} few {Čekaju # kartice} other {Čeka # kartica}`.
   A plain `{count}` that is not a plural (no ICU plural in English) goes into label form so no ending is needed:
   `Kartice: {count}`, `Ukupno: {count}`.
4. **"one" without the number:** where `# ` reads badly in the `one` branch the English may drop it ("a card"); in
   Croatian keep `#` unless English drops it, then write the word alone (`kartica`).
5. **Code:** write **kôd** (with the circumflex) in the nominative and accusative singular, where it could be read
   as the preposition kod (Upiši kôd.); the other forms take no mark (koda, kodom, kodovi).

## Typography

- Quotes: Croatian quotes „…“ (low-high, U+201E U+201C) for a feature, button, screen or setting quoted in running
  text (pritisni „Spremi“); nested ‚…‘.
- Settings paths in running text: one pair of quotes with arrows, „Postavke → Račun“ ("Settings → AI" = „Postavke →
  AI“).
- Ellipsis: one `…` character as in the English (Učitavanje…, Spremanje…).
- Dash: a spaced en dash ` – ` where the English uses a spaced em dash; ranges unspaced (1–5).
- `{label}: {value}` keeps the colon and space; the ` · ` separator of stats rows stays ` · `.
- Numbers and dates arrive already formatted (decimal comma, dotted dates); never add separators to an argument.
  Ordinals written by hand take a dot (1. razina).
- `{percent} %`: keep the spacing of the English (the argument is already formatted).
- Keyboard keys: Shift, Enter, Backspace, Esc, Tab stay as printed on the keys; Space = razmaknica.

## General phrases

- "Could not X." → Nije uspjelo: X / Spremanje nije uspjelo. / Nije moguće spremiti. · "Try again." → Pokušaj
  ponovno. · Retry (button) → Pokušaj ponovno.
- "Loading…" → Učitavanje… · "Saving…" → Spremanje… · "Saved." → Spremljeno. · "Sending…" → Slanje… · "Checking…"
  → Provjera…
- "That did not work." → Nije uspjelo. · "Not now" → Ne sada · Cancel → Odustani · Close → Zatvori · Back → Natrag ·
  Next → Dalje · Done → Gotovo · OK → U redu · Continue → Nastavi · Skip → Preskoči.
- Delete → Izbriši · Remove (from a list) → Ukloni · Clear → Očisti · Edit → Uredi · Rename → Preimenuj · Copy →
  Kopiraj · Copied → Kopirano · Search → Pretraži · Filter → Filtriraj · Show more → Prikaži više.
- Turn on / off → Uključi / Isključi · On / Off (state) → Uključeno / Isključeno · Enable / disable (a feature) →
  omogućiti / onemogućiti.
- Tap/click in prose → pritisni (works for touch and mouse); type (keyboard) → upiši; select/choose → odaberi.
- Yes / No → Da / Ne. Optional → (neobavezno). Required → obavezno.

## Terms

| English | Croatian | Note |
|---|---|---|
| deck | špil | |
| card / flashcard | kartica | |
| note (Anki note) | bilješka | |
| review (noun / verb, flashcards) | ponavljanje / ponoviti | "reviews" = ponavljanja |
| review (journal: the AI's feedback) | osvrt / dati osvrt | keeps it apart from flashcard ponavljanje |
| due / overdue | na redu / zakašnjela | "3 na redu", "kartice na redu"; Due tab = Na redu |
| new / learning / young / mature / mastered | nova / u učenju / mlada / zrela / savladana | stats labels Nove, U učenju, Mlade, Zrele, Savladane |
| lapse | zaborav (zaboravljena) | "zaboravljena 3 puta" |
| Again / Hard / Good / Easy | Ponovno / Teško / Dobro / Lako | grade buttons |
| grade (verb/noun) | ocijeniti / ocjena | |
| suspend / unsuspend | pauzirati / vratiti u učenje | |
| bury / buried | odgoditi / odgođena (do sutra) | |
| leech | problematična kartica | |
| review ahead / cram | Ponovi unaprijed / Intenzivno ponavljanje | |
| schedule (due dates) | raspored ponavljanja | |
| interval / stability / difficulty | interval / stabilnost / težina | FSRS |
| streak / day streak | niz / dani zaredom | "niz od 5 dana" |
| goal / daily goal | cilj / dnevni cilj | |
| level (XP, HSK, JLPT, course) | razina | "HSK 3", "razina N5" |
| placement test / level check | test razine / provjera razine | |
| workspace | radni prostor | |
| study language / interface language | jezik učenja / jezik sučelja | |
| explanation language | jezik objašnjenja | |
| meaning language (glosses) | jezik značenja | |
| reader (feature) | Čitač | |
| lookup / look up | pretraga / potražiti | lookup history = povijest pretraga |
| popup | skočni prozor | |
| entry / headword | natuknica / natuknica (riječ) | |
| reading (of a word) | čitanje | on/kun: čitanje on / čitanje kun; Chinese: izgovor where clearer |
| gloss / meaning / sense | prijevod / značenje / značenje (podznačenje) | |
| example sentence | primjer rečenice | plural primjeri rečenica |
| cloze | popunjavanje praznina / kartica s prazninom | card type label: Praznina |
| reverse card | obrnuta kartica | |
| Listening / Dictation / Speaking (card types and tasks) | Slušanje / Diktat / Govor | "{kind} card" = kartica: {kind} |
| Word Salad | Salata od riječi | |
| Build the sentence | Složi rečenicu | |
| drill | vježba | |
| practice (area / verb) | Vježbanje / vježbati | |
| course / unit / lesson / section exam | tečaj / cjelina / lekcija / ispit odjeljka | |
| graded reader | stupnjevano štivo | |
| mistake notebook | bilježnica pogrešaka | |
| journal | dnevnik | |
| follow-up question | dodatno pitanje | |
| conversation partner (AI) | sugovornik | |
| study buddy (mascot) | prijatelj za učenje | |
| pack / data pack | paket / podatkovni paket | |
| package (server-built download) | paket za preuzimanje | |
| dictionary / frequency list / sources | rječnik / popis čestotnosti / izvori | Sources page = Izvori |
| fonts | fontovi | avoids a clash with Izvori |
| backup / restore | sigurnosna kopija / vratiti, vraćanje | |
| account | račun | |
| administrator / admin | administrator / admin | labels: Admin, Admin poslužitelja, Admin grupe; in prose prefer administracija / osobe s administratorskim pravima |
| server | poslužitelj | |
| sign in / sign out / sign up | prijaviti se, prijava / odjaviti se, odjava / registrirati se, registracija | |
| two-step sign-in | prijava u dva koraka | the code: kôd za provjeru; recovery code = kôd za oporavak |
| passkey | pristupni ključ | as Google and Apple hr |
| password | lozinka | |
| access token | pristupni token | |
| disable / disabled / enable (an account) | blokirati / blokiran / deblokirati | never "deaktivirati" for accounts |
| session (study) / sign-in session | sesija učenja / sesija | |
| offline / sync | izvanmrežno, bez veze / sinkronizirati, sinkronizacija | |
| settings / appearance / theme | Postavke / Izgled / tema | |
| romanisation | romanizacija | |
| tone / tone sandhi / tone pair | ton / tonski sandhi / tonski par | |
| pitch accent | tonski naglasak | |
| stroke order / stroke / radical | redoslijed poteza / potez / radikal | |
| writing pad | ploča za pisanje | |
| measure word / counter | klasifikator | |
| conjugation | konjugacija | |
| mastery map | karta savladanosti | |
| heatmap | toplinska karta | |
| activity / stats / milestone | aktivnost / statistika / prekretnica | |
| achievement / badge | postignuće / značka | |
| study plan / exam target | plan učenja / ciljni ispit | |
| add-on (browser) | dodatak (za preglednik) | |
| widget | widget | |
| library | knjižnica | |
| upload / download | učitati, prenijeti / preuzeti | |
| AI / API key / provider | AI / API ključ / pružatelj usluge | AI kept as the recognisable abbreviation (umjetna inteligencija in prose where helpful) |
| notification / reminder / quiet hours | obavijest / podsjetnik / tihi sati | |
| e-mail | e-pošta (service), e-poruka (one message) | |
| tag | oznaka | |
| highlight / bookmark | isticanje, istaknuti / knjižna oznaka | |
| licence / attribution / public domain | licenca / navođenje autora / javno vlasništvo | |
| instance (self-hosted server) | instanca | |
| vacation / time off | odmor / pauza | |
| hint | nagovještaj | |
| I know this (button) | Ovo znam | |
| group / member / challenge | grupa / član / izazov | |
| friend / friend request | prijatelj / zahtjev za prijateljstvo | |
| invite / invite link | pozivnica / poveznica za pozivnicu | |
| link (URL) | poveznica | |
| phone / device / computer | telefon / uređaj / računalo | |
| browser | preglednik | |
| file / folder | datoteka / mapa | |
| report (moderation) / report a problem | prijava, prijaviti / Prijavi problem | content error = Prijavi pogrešku |
| announcement | obavijest (banner) | |
| shortcut (keyboard) | prečac | |

## Screen names (quote them exactly)

Početna (Home), Napredak (Progress), Više (More), Učenje (Study), Postavke (Settings), „Postavke → Račun“,
„Postavke → Značajke“ (Features), „Postavke → Pomoć pri čitanju“ (Reading aids), Vizualna pomagala (Visual aids),
Lakše čitanje (Easier reading), Pauze (Time off), Raspored (Scheduling), „Postavke → Tipkovnica i pretraga“ (Keyboard
and lookup), „Postavke → Rječnici i paketi“ (Dictionaries and packs), „Postavke → Administracija poslužitelja“
(Server admin), Izvori (Sources), Čitač (Reader), Dnevnik (Journal), Vježbanje (Practice), Špilovi (Decks).

Terms drafters add while translating go under a new heading at the end, with the chunk that settled them.

## Settled after the draft (binding where chunks disagreed)

| English | Croatian | Note |
|---|---|---|
| Welcome to qinqin (first-run title) | Dobro došli u qinqin | fixed greeting, read as neutral even in a ti interface |
| Starter mode / starter deck / starter words | Način za početnike / početni špil / početne riječi | never "Starter" |
| grammar point | gramatička jedinica | pattern = struktura, grammar topic tag = tema |
| journal entry / correction / suggestion / draft | zapis / ispravak / prijedlog / skica | dictionary entry stays natuknica |
| Review (journal button) | „Zatraži osvrt“ | Review again = Novi osvrt |
| character (hanzi, kanji) | znak | |
| off-site backup / passphrase / restore | vanjska sigurnosna kopija / pristupna fraza / vraćanje, Vrati | |
| AI budget / calls / tokens | proračun / pozivi / tokeni | never "budžet" |
| provider / sign-in service / endpoint | pružatelj usluge / usluga prijave / krajnja točka | `{provider}` as apposition: putem usluge {provider} |
| upload (verb / process) | učitati, Učitaj / prijenos | Učitavanje… stays Loading… |
| install / uninstall | instalirati / deinstalirati | Available to install = Dostupno za instalaciju |
| nudge / cheer | poticaj / bodriti (Bodri) | |
| assignment / class / students / teachers | zadatak / razred / učenici / nastavnici | |
| highlight / bookmark | isticanje / knjižna oznaka | |
| feed (RSS) | feed (feedovi) | |
| Practice drills (feature) | Vježbe | Practice (area) = Vježbanje |
| Scripts (trainer) | Pisma | |
| Sign-up (admin section) / Forgot password? | Registracija / Zaboravljena lozinka? | |
| Health check / Server totals | Provjera stanja / Ukupno na poslužitelju | |
| Settings → Data (packs) | „Postavke → Rječnici i paketi“ | the real screen name |
| Appearance and layout | Izgled i prikaz | Raspored is Scheduling |
| Not quite (label) | Ne baš | |
| Study all | Uči sve | |
| model (pronunciation to imitate) / recording | uzorak / snimka | |
| minutes, seconds, weeks as a plain (non-plural) argument | {minutes} min, {seconds} s, or label form | never a case ending that only fits some numbers |
| `{percent}` | spacing as in the English | the argument is formatted already |
