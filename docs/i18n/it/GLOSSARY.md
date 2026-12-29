# Italian glossary (qinqin, it)

Standard Italian (`it`) as Italian software writes it: Google, Apple, Mozilla and Duolingo in Italian. Friendly and
plain, never bureaucratic ("Impossibile salvare.", not "Si è verificato un errore durante il salvataggio dei dati").
The typical reader is an Italian learning Japanese, Chinese, Korean, German or another language, often on a phone.

FSRS, Anki, PWA, qinqin, XP, HSK, JLPT, TOCFL, TOPIK, OCR, CSV, JSON, URL, API, SMTP, OIDC, S3, WebAuthn, CC BY-SA and
every dictionary, pack, font and licence name stay as they are.

## Address and verb forms

- The learner is **tu** everywhere, the mails included (never Lei, never voi for one person): "le tue schede",
  "Vuoi continuare?". Possessives lowercase.
- **Buttons, menu items, tabs and actions: the tu imperative** (decision for this glossary; Google, Apple and
  Microsoft Italian do the same): Salva, Annulla, Elimina, Aggiungi scheda, Inizia a studiare, Continua, Chiudi,
  Accedi, Esci, Riprova. Never the infinitive on a button (not "Salvare"). Pronoun clitics attach: Mostralo, Rimuovila.
  A menu item that names a place, not an action, is a noun: Impostazioni, Statistiche, Home.
- **Instructions in prose: tu imperative.** Scegli un mazzo. Inserisci la password. Tocca «Salva». "Tocca" covers
  touch and mouse ("fai clic" only where the text is about a mouse); type on a keyboard = digita / scrivi.
- **Status messages:** a noun for ongoing work, a past participle for results: Caricamento… · Salvataggio… · Invio… ·
  Salvato. · Eliminato. When the subject is named, agree with it: "Scheda eliminata.", "Mazzo eliminato.",
  "Impostazioni salvate." A participle with no visible subject is masculine singular ("Salvato.").
- **Errors:** "Could not X." = "Impossibile X." (Impossibile salvare.) In a longer sentence: "Non è stato possibile
  caricare il mazzo." "Try again." = "Riprova."
- **Sentence case** in titles, buttons and tabs: Impostazioni dell'account, not Impostazioni Dell'Account.
- **Gender-neutral where it costs little.** Avoid forms that agree with the learner: "Vuoi davvero eliminarlo?" or
  "Confermi?", not "Sei sicuro?"; "Ti diamo il benvenuto", not "Benvenuto"; "Hai completato la sessione", not "Sei
  stato bravo". For roles in prose prefer the function: "l'amministrazione del server", "chi amministra il gruppo",
  never "l'amministratore" in running text.

## Plurals

The app's check demands **exactly three branches for Italian: `one`, `many`, `other`**. `many` is CLDR's category for
one million and its exact multiples ("1 milione di schede"); `other` covers 0, 2 … and everything else.

- `{count, plural, one {# scheda} many {# di schede} other {# schede}}`
- `{count, plural, one {# giorno} many {# di giorni} other {# giorni}}`
- `{count, plural, one {# nuova scheda} many {# di nuove schede} other {# nuove schede}}`
- `{count, plural, one {# scheda eliminata} many {# di schede eliminate} other {# schede eliminate}}`
- `{count, plural, one {Hai # scheda da ripassare} many {Hai # di schede da ripassare} other {Hai # schede da
  ripassare}}`

Rule for `many`: where `#` is followed directly by its noun (or adjective + noun), insert `di` after `#`; where `#`
stands alone or after the noun ("Schede: #", "# / {total}"), copy `other` unchanged. Verbs and participles agree in
every branch (`one {È stata eliminata # scheda}` / `other {Sono state eliminate # schede}`).

If the English `one` branch has no `#` ("a card", "this card"), Italian may drop it too: `one` is only ever 1 in
Italian. Write `one {Una scheda}` or `one {Questa scheda}` as the English does. Never drop `#` from `many` or `other`.
A plural is always the whole message, as in the English; an `=0` branch the English has stays, translated.

## Arguments

- `{name}`, `{deck}`, `{title}`, `{group}`, `{language}`, `{provider}` … arrive as fixed strings. Never put an
  article, an articulated preposition or an elision onto a placeholder ("dell'{deck}", "il {deck}", "l'{name}").
- Things: introduce them with a noun in apposition and quote titles the learner typed: "il mazzo «{deck}»", "nel
  mazzo «{deck}»", "il libro «{title}»", "il gruppo {group}" (group and provider names unquoted, as names). Or use a
  colon: "Mazzo: {deck}", "Eliminato: {deck}".
- People: `di {name}`, `a {name}`, `con {name}`, `da {name}` are safe (Italian puts no article before a person's name).
  Write `di`, never `d'` before a placeholder.
- `{language}` arrives as an Italian language name, usually lowercase ("giapponese"). Safe frames: "in {language}"
  (Scrivi in {language}), "Lingua: {language}", "parole ({language})". Never "del {language}", "il {language}".
  At the start of a label write "Lingua: {language}" so lowercase does not head the label.
- **Gender of a `{name}` person:** any gender. The passato prossimo with *essere* agrees ("{name} si è iscritto/a"),
  so prefer *avere* verbs or a noun: "{name} ha accettato la tua richiesta", "{name} ha lasciato il gruppo", "Nuovo
  membro: {name}", "{name} fa ora parte del gruppo". No "amico/amica" about one person: "{name} è nella tua lista
  di amici". The learner as object: avoid reflexive or essere forms ("ti sei unito"); "{name} ti ha invitato" is fine.
- `{count}` outside a plural (e.g. "{count} / {total}") stays as is.

## Terms (use these every time)

| English | Italiano | Note |
|---|---|---|
| card / flashcard | la scheda | "flashcard" only if the English stresses it; never "carta" |
| deck | il mazzo | |
| note (Anki note) / note (learner's own) | la nota | |
| review (noun / verb, flashcards) | il ripasso / ripassare | |
| review (journal: the AI's feedback) | la revisione / rivedere; button Rivedi | never ripasso |
| due / overdue | da ripassare / in ritardo | "3 da ripassare"; due date column = Prossimo ripasso |
| new / learning / young / mature / mastered | nuova / in apprendimento / giovane / matura / padroneggiata | stats labels: Nuove, In apprendimento, Giovani, Mature, Padroneggiate; stage = la fase |
| lapse | la dimenticanza | "dimenticata 3 volte" |
| leech | la scheda problematica | literal tag value "leech" stays "leech" |
| interval / stability / difficulty | l'intervallo / la stabilità / la difficoltà | FSRS; optimiser = l'ottimizzatore, optimise = ottimizza |
| Again / Hard / Good / Easy | Ripeti / Difficile / Bene / Facile | as Anki IT; grade (verb) = valutare |
| suspend / unsuspend | Sospendi / Riattiva | |
| bury / buried | Rimanda a domani / rimandata | "Not today" = Oggi no |
| review ahead / cram | Anticipa i ripassi / Ripasso intensivo | |
| streak / day streak | la serie / giorni di fila | |
| goal / daily goal | l'obiettivo / l'obiettivo giornaliero | |
| XP / level (XP) | XP / il livello | |
| level (HSK, JLPT, course) | il livello | "HSK 3", "livello N5" |
| placement test / level check | il test di livello / la verifica del livello | |
| workspace | lo spazio di lavoro | |
| study language / interface language | la lingua di studio / la lingua dell'interfaccia | |
| meaning language / explanation language | la lingua dei significati / la lingua delle spiegazioni | |
| dictionary / entry / headword | il dizionario / la voce / il lemma | |
| character (CJK) / character (text length) | il carattere / i caratteri | kanji, hanzi, hangul stay |
| reading (of a word) | la lettura | on/kun: lettura on / lettura kun; Chinese: la pronuncia where clearer |
| meaning / sense / gloss | il significato / l'accezione / la traduzione | |
| stroke order / stroke / radical | l'ordine dei tratti / il tratto / il radicale | |
| sentence / example sentence / own sentence | la frase / la frase di esempio / la tua frase | |
| grammar point / pattern | il punto grammaticale / la struttura | |
| course / unit / lesson / section exam / unit test | il corso / l'unità / la lezione / l'esame di sezione / il test dell'unità | |
| Reader (feature) / Read (nav) | il Lettore / Leggi | |
| feed / graded readers | il feed / le letture graduate | |
| library / book / chapter | la biblioteca / il libro / il capitolo | |
| highlight / bookmark / tag | l'evidenziazione, Evidenzia / il segnalibro / il tag | |
| journal | il diario | |
| AI | l'IA | "Leggi con l'IA"; API key = la chiave API |
| provider (AI, sign-in) | il fornitore | sign-in service (OIDC) = il servizio di accesso |
| tokens (AI usage) / access token | i token / il token di accesso | invariable; revoke = revoca |
| practice (area) / practise (button) / drill | Esercizi / Esercitati / l'esercizio | |
| dictation / translation | il dettato / la traduzione | |
| exam / practice exam | l'esame / la simulazione d'esame | |
| mistake notebook | il quaderno degli errori | |
| follow-up question | la domanda di approfondimento | |
| conversation partner (AI) / study buddy | il partner di conversazione / il compagno di studio | |
| group / member / invite | il gruppo / il membro / l'invito, Invita | invite link = link di invito |
| friend / friend request | gli amici (list) / la richiesta di amicizia | nudge = la sollecitazione, Sollecita; cheer = Incoraggia |
| challenge / milestone | la sfida / il traguardo | |
| settings / account / profile | le Impostazioni / l'account / il profilo | |
| password / passkey | la password / la passkey | as Google and Apple IT |
| two-step sign-in | la verifica in due passaggi | code = il codice di verifica; recovery code = codice di recupero; authenticator app = app di autenticazione |
| passphrase | la frase segreta | |
| sign in / sign out / sign up | Accedi / Esci / Registrati | noun: l'accesso, la registrazione |
| session (study) / sign-in session | la sessione di studio / la sessione | |
| user / admin | l'utente / Admin (label); prose: l'amministrazione | "Server admin" = Amministrazione del server |
| disable / enable (an account) | Disattiva / Riattiva | block (a person) = Blocca / Sblocca |
| server / instance | il server / l'istanza | |
| pack / data pack | il pacchetto / il pacchetto di dati | download package = il pacchetto di download |
| import / export | Importa / Esporta; l'importazione / l'esportazione | |
| backup / restore | il backup / Ripristina, il ripristino | off-site backup = backup esterno |
| upload / download | Carica / Scarica; il caricamento / il download | |
| delete / remove / clear | Elimina (gone for good) / Rimuovi (from a list) / Cancella (text, history) | empty a list = Svuota |
| edit / rename / save / cancel | Modifica / Rinomina / Salva / Annulla | |
| undo | Annulla | if one screen has both, cancel = Chiudi |
| share / link / copy | Condividi / il link / Copia | |
| notification / reminder / quiet hours | la notifica / il promemoria / le ore di silenzio | |
| theme / appearance / font | il tema / l'aspetto / il carattere tipografico | short label: Font |
| offline / sync | offline (label), senza connessione (prose) / sincronizza, la sincronizzazione | |
| add-on (browser) / app / widget | il componente aggiuntivo / l'app / il widget | as Firefox IT |
| Home / stats / heatmap / activity | Home / le Statistiche / la mappa di calore / l'attività | |
| progress (nav) / forecast / overview | Progressi / la previsione / Panoramica | |
| card types: Vocab, Reverse, Cloze, Listening, Dictation, Speaking, Tone, Writing | Vocaboli, Inversa, Completamento, Ascolto, Dettato, Parlato, Toni, Scrittura | {kind} card = scheda {kind} |
| Read the sentence / Word Salad | Leggi la frase / Insalata di parole | |
| session tasks: Recognise, Recall, Fill the gap, Listen, Listen and type, Build the sentence, Say it, Write | Riconosci, Ricorda, Completa lo spazio, Ascolta, Ascolta e scrivi, Componi la frase, Dillo, Scrivi | |
| tile (sentence building) | la tessera | |
| Starter mode / Starter words / starter deck | la modalità Base / le parole di base / il mazzo di base | |
| ready-made decks / shared deck | i mazzi pronti / il mazzo condiviso | |
| cache / Setup (first run) / maintenance | la cache / la configurazione iniziale / la manutenzione | study setup = le opzioni di studio |
| dashboard / health (server) | il pannello / lo stato | |
| report (moderation, problem) | la segnalazione / Segnala; Segnala un problema | |
| dismiss | Ignora (a suggestion, a correction); Chiudi (a banner) | |
| memory hook / mnemonic | il trucco mnemonico | |
| pitch accent / tone / tone sandhi | l'accento tonale / il tono / il sandhi tonale | |
| measure word (Chinese) / counter (Japanese) | il classificatore / il contatore | "Counting words" drill = Parole per contare |
| conjugation / particles / cases / noun gender | la coniugazione / le particelle / i casi / il genere dei nomi | |
| word family / sayings / phrasebook | la famiglia di parole / i detti / il frasario | |
| collocations ("Words that go together") | le collocazioni / Parole che vanno insieme | |
| romanisation / script (simplified/traditional) | la romanizzazione / la scrittura | Scripts trainer = Sistemi di scrittura |
| look-alike characters / writing pad | i caratteri simili / il riquadro di scrittura | |
| study plan / exam target | il piano di studio / l'obiettivo d'esame | |
| hint / I know this | l'indizio, Indizio / Lo so | |
| shortcut (keyboard) / popup / lookup | la scorciatoia / il popup / la ricerca | lookup history = cronologia delle ricerche |
| read aloud / natural voice / speech engine | leggi ad alta voce / la voce naturale / il motore vocale | |
| licence / attribution / sources | la licenza / l'attribuzione / le Fonti | |
| vacation / Time off (screen) | la vacanza / Pause | |
| announcement / audit log / release | l'avviso / il registro di controllo / la versione | |

## Typography

- Quotes: caporali «…» with no inner spaces for a button, screen, setting or user title in running text: Tocca
  «Salva». Nested quotes: “…” inside «…».
- Settings paths: one pair of quotes with arrows: «Impostazioni → Account», «Impostazioni → Amministrazione del server
  → E-mail».
- Ellipsis: one `…` character (Caricamento…), never three dots.
- Dash: a spaced en dash ` – ` where the English has a spaced dash; ranges unspaced (1–5).
- No space before `: ; ! ?` (Italian, unlike French). Apostrophes are the plain `'` (the catalogue treats it as a
  literal; elide normally: l'account, dell'interfaccia, un'app).
- Accents: È (capital, never "E'"), perché, più, già, così, può.
- Numbers, dates and percentages arrive pre-formatted; never add separators. `{percent}%` keeps the English spacing.
- Keys: Maiusc, Invio, Backspace, Esc, Tab, la barra spaziatrice in prose (labels: Spazio).
- `{label}: {value}` and the ` · ` separator stay as in the English.

## Keep exactly

Every placeholder, every ICU construct (translate only branch text; never the category keywords `one`/`many`/`other`/
`=0` or `select` values), `#`, `<tag>…</tag>`, Markdown, `\n`, URLs, and the brand, pack, dictionary and licence names
listed at the top.

## General phrases

| English | Italiano |
|---|---|
| Loading… / Saving… / Sending… / Checking… / Deleting… | Caricamento… / Salvataggio… / Invio… / Verifica… / Eliminazione… |
| Saved. / Could not save. | Salvato. / Impossibile salvare. |
| Try again. / Retry (button) | Riprova. / Riprova |
| Something went wrong. / That did not work. | Si è verificato un errore. / Non ha funzionato. |
| Are you sure? | Confermi? (or "Vuoi davvero …?") |
| Optional / Required | Facoltativo / Obbligatorio |
| On / Off (state) · Turn on / off | Attivo / Disattivato · Attiva / Disattiva |
| Yes / No / OK | Sì / No / OK |
| Learn more / See all / Show more | Scopri di più / Mostra tutto / Mostra altro |
| Not now / Done / Back / Next / Close | Non ora / Fine / Indietro / Avanti / Chiudi |
| Continue / Skip / Start | Continua / Salta / Inizia |
| Search / Filter / Sort | Cerca / Filtra / Ordina |
| Today / Yesterday / Never | Oggi / Ieri / Mai |

## Short labels

The phone tab bar and small buttons have little room: take the shortest natural form (Home, Studia, Leggi,
Progressi, Altro; Cerca, not "Esegui la ricerca"). Drop the article in labels and column heads (Mazzo, Schede da
ripassare). Italian runs ~20 % longer than English: prefer a shorter synonym over a cut word, never abbreviate with a
dot ("imp.") except standard ones (min, s, n.).

## Language names

Lowercase in running text and after a colon: cinese, giapponese, coreano, tedesco, spagnolo, portoghese, russo,
lituano, malese, inglese, italiano, francese, croato. Capitalised only at the start of a label or list item
(Giapponese). No article in labels; in prose "studi giapponese", "in giapponese", "il dizionario di giapponese".

## Settled during drafting

Terms settled by the translators and reviewers go here.

| English | Italiano | Reason |
|---|---|---|
| Activity log / audit log (admin section) | il registro attività | the section label (admin.section.audit) is "Activity log"; every mention follows it, replacing "registro di controllo" in the table above |
| known (word state) | conosciuta / conosciute (word, entry), conosciuto (level, "tutto") | "nota/note" collides with nota = note; ring label Conosciuta |
| defaults (bare noun) | i valori predefiniti / le impostazioni predefinite | never "i predefiniti", "al predefinito"; "Reset to default" = Ripristina le impostazioni predefinite |
| moderators (in prose) | la moderazione | gender-neutral function rule |
| Home (the screen) in running text | Home, capitalised | matches nav.home; "Modifica la Home", "nella Home" |
| accent (theme colour) | il colore di accento | bare "accento" reads as diacritic or pitch accent; also "Colore di accento: {slot}" (not "Colore principale", not "Colori di risalto") |
| Word Salad card in prose | la scheda «Insalata di parole» | the card type (study.cardType.sentence); «Componi la frase» is only the session task |
| Script practice (widget) | Sistemi di scrittura | same as scripts.title; "Esercizi di scrittura" reads as the Writing card |
| grade and mode names in running text | «Ripeti», «Anticipa i ripassi», «Ripasso intensivo» | caporali like every other button name |
| recall (stats label) | Memoria | kept as drafted everywhere (stats, flashcards, entry) |
| Settings → Server admin path | «Impostazioni → Amministrazione del server → …» | the real screen title (settings.screens.admin) |
| Changing… (status) | Modifica in corso… | bare "Modifica…" reads as the Edit button |
| pack review screen | «Controlla prima di installare» / il controllo | packs.review.title; not "verifica" |
