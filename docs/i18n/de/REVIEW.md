# Review record: German interface catalogue (de, #144)

## Starter-Wörter: europäisches Portugiesisch (2026-12-22, #748)
1 changed key (`sources.core.starterWords`: European Portuguese added to the languages of the Starter words and to the
teachers who reviewed them), read by one native-German reviewer agent (an editor of interface texts) against the
English and the glossary. **Agent review only; no person has reviewed this string.** No blocking points.
- OK: „europäisches Portugiesisch“ (as in `settings.audio.voiceBrazilianOnly`), „Starter-Wörter“ / „Starter-Modus“
  (glossary), „jeweils … für“ for "for each of".
- Not applied: shortening the second list of languages (the English names all four twice).

## Russische Übungen: Genus, Aspektpaare, Kasusendungen (2026-12-21, #722)
23 keys (`practice.genders.*`, `practice.aspectPairs.*`, `practice.caseEndings.*`: the three Russian drills of Üben;
`activity.source.drill.genders|aspectPairs|caseEndings.label|count`; `sources.credit.grammarDrills`), read by two
native-German reviewer agents (R1 a localiser from Munich who knows German grammars of Russian, R2 a teacher of Russian
at a Volkshochschule in Berlin; `claude -p --effort high`, no tools). **Agent reviews only; no person has reviewed these
strings.** No blocking points. Applied:
- Both: `askPerfective` / `askImperfective` „Welches Verb ist der vollendete / unvollendete Partner?“ (the draft's
  „vollendete Aspektpartner“ doubled the word of the title).
- R2: `aspectPairs.description` „…: zum unvollendeten Verb das vollendete oder umgekehrt.“ (R1's „das vollendete Verb
  zu einem unvollendeten“ says the same; R2's is shorter).
- Both: the credit „Lückensätze“ for „Satzrahmen“ (which German learners know as the verbal bracket), „wurden …
  ausgewählt und verfasst“, „Von KI-Agenten in der Rolle von Lehrkräften mit Russisch als Muttersprache geprüft“ as in
  the look-alike credit; R2: the drill's title „Genus der Nomen“ in the parenthesis. R2 asked whether „Übungen“ names
  the section: the section is „Üben“; „Übungen“ here means the drills, as in the counters credit („Zählwort-Übungen“).
- OK from both: Genus der Nomen, Aspektpaare, Kasusendungen, maskulin / feminin / neutral as „Maskulin“, „Feminin“,
  „Neutral“ (the buttons), „Welches Genus hat dieses Nomen?“, „Genus wählen“, „Partner wählen“, „Form wählen“,
  „Lücke“ (the gap's label for screen readers), and the activity counts.

## Themen-Decks (2026-12-21, #726)
4 new keys (`flashcards.title.themeDeck` „Themen-Deck“, `flashcards.theme.loadFailed` „Die Themen-Decks ließen sich
nicht laden.“, `packs.type.decks` „Themen-Decks“, `packs.uninstall.decks`: the theme decks of deck packs under
„Vorgefertigte Decks“ and their pack type in Server admin → Packs), read by two native-German reviewer agents (R1 a
localiser, R2 an Austrian editor of UI texts for language-learning apps; `claude -p --effort high`, no tools) with the
related starter-deck and pack strings. **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `uninstall.decks` „Kopien, die Lernende schon angelegt haben, bleiben samt ihren Karten als eigene Decks
  erhalten.“ for the draft „… bleiben ihre eigenen Decks mit ihren Karten.“ (two „ihre“, unclear whose decks); R2's
  wording taken („schon“ kept, as the other uninstall texts say it).
- OK from both: the other three keys.

## Russische Wortseite und Karten (2026-12-21, #721)
27 keys (`entry.inflection.show`, `.hide`, `.case.genitiveRu`, `.pastAgreement`, `.compoundFuture`; `entry.word.*`: the
line under a Russian headword; `flashcards.card.gender.*`, `.pluralOnly`, `.aspect.*`: the marks on cards) and the
changed `settings.aids.genderColorsNote` and `.caseColorsNote`, read by two native-German reviewer agents (R1 a
localiser from Munich who knows German grammars of Russian, R2 a teacher of Russian at a Volkshochschule in Berlin;
`claude -p --effort high`, no tools) in two rounds, the second after the Russian teachers' review changed the English
(`server/tools/russianpacks/REVIEW.md`, round 5). **Agent reviews only; no person has reviewed these strings.** Applied:
- Both, blocking: `entry.word.gender.common` „maskulin oder feminin“ for „zweigeschlechtlich“ (a biology word; the
  teachers said the same).
- Both: `entry.inflection.show` „Formen anzeigen“ (the usual pair with „ausblenden“); `genderColorsNote` a semicolon for
  the comma splice before „ein deutsches Nomen“.
- R2: the past note's „(ein Mann)“ draft was replaced by the teachers' wording „Ein Mann sagt …, eine Frau …; im Plural
  gibt es nur eine Form: …“ (round 2: OK from both; the capital after the colon starts a sentence).
- The teachers: `entry.word.indeclinable` „undeklinierbar“ (round 2: OK from both).
- Round 2, R2: `caseColorsNote` „jede Zeile mit dem Namen ihres Kasus beschriftet“ (a row has no name of its own);
  „blauviolett“ for the new instrumental colour, kept apart from the genitive's „lila“.
- OK from both: maskulin, feminin, neutral, belebt, unbelebt, nur Singular, nur Plural, unvollendet, vollendet,
  „unvollendet und vollendet“, the partner labels „vollendet:“ and „unvollendet:“, the card marks m, f, n, m/f, Pl., uv.,
  v., uv./v., Genitiv for the Russian table, „Präteritum“ as in the table's caption.

## Chip „diskriminierend“ for a slur (2026-12-21, #789)
1 key: `entry.senses.mark.slur` „diskriminierend“ (the chip of a meaning that insults a group: an ethnic, religious or
homophobic slur; beside „vulgär“ and „abwertend“, on cards, in the lookup popup, after „{n} weitere Bedeutungen
zeigen“ and before a search result's meaning), read by two native-German reviewer agents (R1, R2; `claude -p --effort
high`, no tools). **Agent reviews only; no person has reviewed this string.** OK from both, as drafted: Duden's label
for group slurs (Neger, Zigeuner), an adjective like the other chips; „rassistisch“ (too narrow), „herabsetzend“ (=
abwertend), „Beleidigung“ (a noun, any insult) and „Schimpfwort für eine Gruppe“ (too long) set aside. Both: the chip
must not break inside the word (it does not: chips cut with an ellipsis and the button's text wraps between words).

## Topic labels credit names European Portuguese (2026-12-22, #747)
1 changed key (`sources.core.topicLabels`, the notice under „qinqin topic labels“ on the Sources page): the teachers'
languages now „Chinesisch, Japanisch, Russisch und europäisches Portugiesisch“, the sources „CC-CEDICT, JMdict,
OpenRussian und dem englischen Wiktionary“. Read by two native-German reviewer agents (`claude -p --effort high`, no
tools) with the English before and after. **Agent reviews only; no person has reviewed this string.** Both: OK as
drafted.

## Topic labels credit names Russian (2026-12-21, #723)
1 changed key (`sources.core.topicLabels`, the notice under „qinqin topic labels“ on the Sources page): the teachers'
languages now „Chinesisch, Japanisch und Russisch“, the dictionaries „CC-CEDICT, JMdict und OpenRussian“. Read by two
native-German reviewer agents (R1 a localiser, R2 a Volkshochschule teacher of Russian and Japanese; `claude -p --effort
high`, no tools) with the English before and after. **Agent reviews only; no person has reviewed this string.** Both:
OK as drafted (names uninflected after „von“).

## Betonungszeichen im Reader (2026-12-21, #719)
3 new keys (`reader.display.stress`, `reader.display.smartStress`, `reader.display.hideStress`: the Reader's Display
panel in a Russian book, where the readings choice draws stress marks in the text instead of readings over it), read
by two native-German reviewer agents (R1 a localiser from Munich, R2 a teacher of Russian at a Volkshochschule in
Hamburg; `claude -p --effort high`, no tools) with the panel and its Chinese and Japanese siblings described. **Agent
reviews only; no person has reviewed these strings.** Applied:
- Both: `smartStress` „Automatisch (Betonungszeichen bekannter Wörter ausblenden)“ for the draft „… (Zeichen bekannter
  Wörter ausblenden)“: „Zeichen“ alone reads as characters or punctuation. The English now says "stress marks" too.
- OK from both: `stress` „Betonungszeichen“ (the textbook term) and `hideStress` „Betonungszeichen von Wörtern mit einem
  Gedächtniswert ab {score} ausblenden.“ (as `hideReadings`).

## Portuguese conjugation tables and the German meaning pack's lines (2026-12-20, #736)
14 keys (`entry.inflection.*`: the captions of a Portuguese verb's tables, `tense.presentPt`, `tense.preterite`,
`tense.imperfect`, `tense.pluperfect`, `tense.futurePt`, `tense.conditional`, `tense.presentSubjunctive`,
`tense.imperfectSubjunctive`, `tense.futureSubjunctive`, `tense.personalInfinitive`, and the labels `imperativePt`,
`negativeImperative`, `gerund`, `participlePt`), and the German lines `dewiktionary-pt-de` writes for other spellings
(„brasilianische Schreibweise von X“, „alte Schreibweise von X (vor der Rechtschreibreform von 1990)“, „veraltete
Schreibweise von X“, „Nebenform von X“) and its labels („(Brasilien) …“, „(Brasilien, abwertend) …“), read by two
native-German reviewer agents (R1 a localiser, R2 a Volkshochschule teacher of Spanish and Portuguese; `claude -p
--effort high`, no tools), after the European Portuguese teachers had fixed the Portuguese terms
(`server/tools/portuguesepacks/REVIEW.md`). **Agent reviews only; no person has reviewed these strings.** Both: every
string OK as drafted („Perfekt“ for the pretérito perfeito simples is what German grammars of Portuguese say, the
bracket keeps it apart from the composto; „Partizip Perfekt“ rather than „Partizip II“ for a Romance verb; „Verneinter
Imperativ“). Not taken: R1's optional „vor dem Rechtschreibabkommen von 1990“: the teachers chose „Rechtschreibreform“
(German learners know the word), and R2 found it right. Both asked that a long caption wrap before the bracket, which it
does (captions wrap; only row headers do not).

## Grammar topic „Aussprache“ (2026-12-20, #738)
1 key: `grammar.tag.pronunciation` „Aussprache“ (the topic chip and filter of the sounds-and-spelling lessons of the
Portuguese grammar packs), read by two native-German reviewer agents (R1 a localiser, R2 a teacher; `claude -p --effort
high`, no tools) with the Grammar list described, together with the German pack's first level name „Laute und
Schreibung“ (pack data, not a catalogue key). **Agent reviews only; no person has reviewed these strings.** Both: OK as
drafted („Schreibung“, not „Rechtschreibung“, which would suggest spelling rules). Not taken: R1's optional „Laute und
Buchstaben“.

## Word forms packs (2026-12-20, #716)
2 new keys (`packs.type.lemmaForms`, the heading of the new pack type in Server admin → Packs; `packs.uninstall.lemmaForms`,
the warning before uninstalling one), read by two native-German teacher agents (R1, R2, `claude -p --effort high`, no
tools) with the list and the sibling strings (`lemmaRules`) described. **Agent reviews only; no person has reviewed
these strings.** Applied:
- `type.lemmaForms` „Wortformen“: OK from both.
- `uninstall.lemmaForms`: both: „der Sprache des Pakets“ for „seiner Sprache“ (the sentence never names the pack) and
  „funktioniert das Nachschlagen dann gar nicht mehr“ for „schlagen sie ihre Wörter gar nicht mehr nach“ (circular,
  and „ihre“ is ambiguous). R2's „des Pakets“ taken over R1's „dieses Pakets“; „bleiben erhalten“ kept (R2; the pitch
  and glyph-forms warnings say it; R1 preferred „bleiben“ as in the lemmaRules warning).

## Portuguese voice hint and older spelling (2026-12-20, #735)
2 keys: `settings.audio.voiceBrazilianOnly` (Settings → Audio of a Portuguese workspace when the device has only a
Brazilian Portuguese voice) and `reader.sources.olderSpelling` (the note on Project Gutenberg's Portuguese books), read
by two native-German reviewer agents (R1 a localiser, R2 a teacher; `claude -p --effort high`, no tools) with the screens
described. **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `voiceBrazilianOnly` „…, daher wird eine brasilianische Stimme verwendet.“ („spricht eine brasilianische
  Stimme“ read as incomplete); „gibt es keine Stimme“ kept (R2), as the neighbouring hint. The English now says "a
  Brazilian Portuguese voice is used" too.
- `olderSpelling` „Ältere Rechtschreibung“ kept (R2). Not taken: R1's „Alte Rechtschreibung“: in German it names the
  German spelling before 1996, which would mislead here.
- Round 2: the new line above Gutenberg's list, `reader.sources.olderSpellingNote` (added after the Portuguese teachers'
  review), read by the same two reviewers: both „in brasilianischem Portugiesisch verfasst“ for „auf brasilianischem
  Portugiesisch“; R2's „verwenden die Rechtschreibung aus der Zeit vor den Reformen …; einige …“ taken.

## Bildschirmtastatur (2026-12-20, #712)
5 keys (`common.keyboard.*`: the keyboard button at the end of an answer or search field in a Russian workspace, the
on-screen keyboard's name for screen readers, its „Phonetisch“ key, and the names of its space bar and backspace key),
read by two native-German reviewer agents (R1 a localiser, R2 a teacher; `claude -p --effort high`, no tools) with the
keyboard described. **Agent reviews only; no person has reviewed these strings.** Applied:
- OK from both, as drafted: `show` „Bildschirmtastatur“ (a noun, so one name for both states of the toggle), `name`
  „Tastatur: {language}“ („Russisch-Tastatur“ is wrong and an adjective cannot come from the placeholder), `phonetic`
  „Phonetisch“ (as „Russisch – Phonetisch“ in the Cyrillic trainer), `space` „Leertaste“ and `backspace` „Rücktaste“
  (as the shortcut screen).
- Both warned that „Phonetisch“ could break on a 75 px key; the first phone shot showed „Phonetisc/h“. The key now
  takes the width of its word on one line (no abbreviation, as both asked). R1's optional „Bildschirmtastatur:
  {language}“ for `name` not taken: the group sits right under the button of that name.


## The Android app's own update (#731, 2026-12-20)
The 25 strings `banners.appUpdate.*` and `pwa.appUpdate.*` (the notice "Version X is ready" and Settings, About and
licences, App updates) were drafted by the builder and read by two reviewer agents (`claude -p --effort high`, no tools,
each told to review as a native German translator of Android apps); the builder adjudicated. **Agent reviews only; no
person has reviewed these strings.** Applied: „Version {version} ist verfügbar“ (heading and About; „ist bereit“ was a
calque) in `banners.appUpdate.heading` and `pwa.appUpdate.ready`; „Die heruntergeladene Datei …“ for the file in
`pwa.appUpdate.error.apk`, `.certificate`, `.sha` (with „stimmt nicht mit ihrer Prüfsumme überein“), keeping „der
Download“ for the process; „wurde nicht abgeschlossen … herunter“ in `.network`; „Speicherplatz“ in `.space`; „Die Suche
nach Updates ist ausgeschaltet.“ in `pwa.appUpdate.off` („Prüfung“ is the exam in this app); „lädt sie … herunter“ in
`pwa.appUpdate.readySub`. Not taken: „Version {version} ist da“ (reviewer 2; „verfügbar“ matches `pwa.update.available`).
The English of `pwa.appUpdate.error.apk`, `.certificate`, `.sha` now says "The downloaded file" as well.

## Browser add-on updates (2026-12-20, #754)

The 7 new keys of the add-on's update notice and its switch (`reader.addon.update.*`), read by two native-German
teacher agents (R1, R2; `claude -p`, no tools) with the screens described and the glossary, then the revised strings
again by both. **Agent reviews only; no person has reviewed these strings.** Applied:

- Both, round 1: `steps` names the file and says „in den Ordner … ersetze dabei die alten Dateien“ („über den Ordner
  entpacken“ is a calque; „sie“ pointed back to the version) and the page by its name in Chrome and Edge, „Erweiterungen“
  in „…“. Both found the English unclear ("Unzip it" had no file): the English now says "Download the Chromium zip,
  unzip it into the add-on's folder over the old files, then reload …". Round 2 (both, optional): „Lade das Add-on
  danach …“ so the two sentences do not both open with the same „Lade“.
- Both: `privacy` „dabei“ ties the IP address to the check; round 2: „welchen Browser du nutzt“ (not „deinen
  Browser“), and „sonst nichts über dich“, because an IP address counts as personal data (DSGVO). Both also found the
  English too absolute ("nothing else is sent": the browser sends its usual headers): the English now says GitHub sees
  "your IP address and which browser you use, nothing else about you or what you read".
- Not applied: R1's „Ausblenden“ for `later` (the owner chose "Later", as the Android app's notice; „Später“ is its
  translation, R2 OK) and „Download-Seite“ for `page` (R2: „Release-Seite“ is fine for people who run a server, and it
  names what GitHub shows).
- Glossary: a section „Browser add-on updates (#754)“.

## Terms settled by the owner (2026-12-16, v0.14 follow-ups)
- **„API-Schlüssel“, not „KI-Schlüssel“:** every „KI-Schlüssel“ of the catalogue (14 strings, among them
  `account.data.downloadHint`, `admin.aiServer.intro`, `entry.examples.noKey`, `groups.permissions.key.aiOwnKey.hint`,
  `search.photo.readByAi`, `settings.audio.ai.serverModel`) now says „API-Schlüssel“, as the AI settings' field did;
  the glossary follows. This settles the open note of the 2026-12-15 sweep below.
- **„sperren“ / „gesperrt“ for a disabled account, never „deaktivieren“:** the inactivity rule's steps, settings,
  preview and audit lines (`admin.inactivity.*`, `admin.audit.action.inactive*`) and the mails `mail.inactiveDisableOn`
  and `mail.inactiveDisabled` now say „gesperrt“ like the user list, its filter and the sign-in error („entsperren“
  for the way back). Not reviewed by a person.

## Russische Tabellen und Wörter ohne Bedeutung (2026-12-20, #710)
Nine new strings (`entry.inflection.case.instrumental`, `.case.prepositional`, `.case.short`, `.gender.masculine`,
`.gender.feminine`, `.gender.neuter`, `.tense.future`, `.tense.pastPlain`, `entry.senses.noMeaning`), read by two
native-German reviewer agents (`claude -p --effort high`, no tools; a teacher and UI editor from Hamburg, a translator
who teaches Russian at a Volkshochschule in Vienna). **Agent reviews only; no person has reviewed these strings.**
Applied: `entry.inflection.tense.pastPlain` „Präteritum“ instead of „Vergangenheit“ (both: the Latin terms of the other
captions, the term German grammars of Russian use; in Austrian school grammar „Vergangenheit“ is the Perfekt);
`entry.senses.noMeaning` „Noch keine Bedeutung auf {language} vorhanden.“ (a verb, so the note does not read cut off;
the language name is always the primary one, „Deutsch“, never „Österreichisches Deutsch“). Kept: „Instrumental“,
„Präpositiv“ (more common in textbooks than „Präpositional“ or „Lokativ“), „Kurzform“, „Maskulinum“, „Femininum“,
„Neutrum“, „Futur“. The Russian teacher agents of #710 read the labels too and agreed.

## Sweep of the whole catalogue (2026-12-15, v0.14)
Every German string was read again by native-German teacher agents (`general-purpose` subagents, no person): the 362
strings that were drafted without a review (the PDF import #469, the photo lookup #467, #540, the natural voice and Say
it drafts of 2026-12-09/10, and every key added since 2026-12-13) at the bar of a first review, the server's mail
catalogue and the Android strings with them, and the other ~7,900 strings in seven parts at a light bar (only what a
careful reviewer would change: English left, wrong, clumsy, against the glossary). **Agent reviews only; no person has
reviewed these strings.** The sections above marked "not reviewed yet" are covered by this run. No English was left.
Applied (84): `admin.backup.error.insufficientStorage`, `admin.backup.restore.empty`, `admin.backup.securityNote`,
`admin.health.f.packs.manifest.invalid`, `admin.health.f.settings.postQuantum.noPublicUrl`,
`admin.health.f.settings.postQuantum.plainHttp`, `admin.inactivity.step.notifyNow`, `admin.section.storage`,
`admin.signin.addTitle`, `admin.signin.new`, `admin.signin.providers`, `admin.speech.engineFailed`,
`admin.speech.intro`, `admin.update.apply.seed.failed`, `admin.update.checkedAt`, `admin.user.resetMfa`,
`admin.user.resetMfa.title`, `admin.user.since`, `admin.user.storage.sub`, `admin.user.twoStep`,
`admin.users.filter.noTwoStep`, `admin.users.flag.noTwoStep`, `admin.users.status.disabled`,
`apiError.accountDisabled`, `apiError.fetchBusy`, `apiError.importEmpty`, `apiError.insufficientStorage`,
`apiError.notFound`, `apiError.speechBusy`, `apiError.speechNoReading`, `app.maintenance.updating`,
`courses.build.empty`, `courses.build.tiles`, `courses.choose.romaji.showNote`, `flashcards.anki.importing`,
`flashcards.anki.reading`, `flashcards.deck.moveNote`, `flashcards.shared.admin.waiting`,
`flashcards.shared.comments.failed`, `flashcards.shared.waitingShort`, `flashcards.widget.wordsDescription`,
`groups.admin.defaults`, `groups.class.page.assignNew`, `groups.dashboard.closedDays`,
`groups.defaults.theme.noneOfMine`, `journal.margin.notMistakes`, `lookups.eventsNotDeleted`,
`mail:mail.confirmChange.body`, `mail:mail.emailChanged.body`, `mail:mail.test.body`, `packs.contrast.allPass`,
`packs.contrast.color.accent`, `packs.contrast.color.panel`, `packs.contrast.color.raised`, `pwa.app.nothingWaiting`,
`pwa.app.waiting`, `pwa.offline.waiting`, `reader.comprehension.failed`, `reader.contents.currentSuffix`,
`reader.pdf.drawing`, `reader.pdf.offlineNote`, `reader.pdf.pageFailed`, `reader.pdf.problem.timeout`,
`reader.pdf.problem.tooLarge`, `reader.pdf.problem.tooManyPages`, `reader.pdf.readByAi`, `scripts.keyboard.bopomofo`,
`search.photo.privacy`, `search.photo.sendNote`, `search.photo.unsupported`, `settings.ai.add.byAdmin`,
`settings.ai.adminLine`, `settings.audio.voiceMissing`, `settings.dictionaryAdd.reading`,
`settings.features.scopeAccountSub`, `settings.levelCheck.exact`, `settings.navLayout.onPhone`,
`settings.screens.tokens`, `settings.screens.twostep`, `settings.tokens.yours`, `study.menu.suspendSub`,
`study.speaking.problem.denied`, `study.speaking.problem.failed`, `study.speaking.problem.insecure`.
Main lines: „Zwei-Faktor-Anmeldung“ everywhere (no „zweistufige Anmeldung“, „Anmeldung in zwei Schritten“);
„Anmeldedienst“ for sign-in providers; „gesperrt/entsperren“ for disabled accounts; „Deck“ (not „Stapel“); „Kacheln“
for the course's word tiles; „Versuch es noch einmal“ and „fehlgeschlagen“; „HTTPS“; „Datenträger des
Datenverzeichnisses“ (not „Datenvolume“); „die Administration“ (not „dein Admin“); no space before a trailing „…“; the
theme colours of the contrast check as in the theme editor; the mail's „Zugriffstoken“ (a „Zugangsschlüssel“ is a
passkey). `reader.comprehension.showEnglish`/`hideEnglish` were retired for `showTranslation` „Übersetzung zeigen“ and
`hideTranslation` „Übersetzung ausblenden“: the translations follow the journal's explanation language now.
After the first PR review: the account state „gesperrt“ also in `admin.dashboard.disabled`,
`admin.audit.action.userDisabled`, `.userEnabled`, `safety.action.suspend`, `safety.queue.suspendTitle`,
`.suspendWhat`, `safety.resolution.suspend`; „Dienste“ in `admin.security.providersSub`;
`apiError.insufficientStorage` as `admin.backup.error.insufficientStorage`. The inactivity steps keep „deaktiviert“ (a
decision for that whole feature).
After the second PR review: „Konten“ (the section's name) in `admin.overview.detail.manage`, `admin.email.dependents`
and the path of `safety.queue.suspendWhat`; the English source says Accounts there too. „HTTPS“ in `settings.speaking.mic.insecure`.
After merging develop (2026-12-16): „Versuch es“ in the new `auth.terms.failed`.
Not taken: `stats.overview.donutLabel`, `stats.map.sheet.label` („Zeichenübersicht“ was chosen on purpose, see below);
„API-Schlüssel“ → „KI-Schlüssel“ in `settings.audio.ai.lede`, `.noKey` (the AI settings' field says „API-Schlüssel“;
the glossary and the catalogue disagree here, a decision for the whole catalogue).

## Links zum Video (2026-12-13, #554)
1 new key (`reader.video.chooseAgainAt`, the choose-again step of the video page opened from a sentence's source link:
`chooseAgain` plus where the video opens), read by two native-German teacher agents (R1, R2, `claude -p --effort
high`, no tools) with the screen described, the glossary and the existing strings („Wähle das Video aus, …“, „Aus
{title}, bei {time}“). **Agent reviews only; no person has reviewed this string.** Applied:
- Both: the time in brackets, „… ({time}).“, like „({length})“ in the first sentence (the draft's „bei … bei {time}“
  was clunky).
- R1: „deinem Beispielsatz“ (the glossary's example sentence; „Satz“ alone could be read as „eigener Satz“). R2 had
  „deinem Satz“.

## Ausschnitte auf Karten (2026-12-13, #554)
2 new keys (`entry.sentences.playClip`, the accessible name of the small ▶ after a video sentence's source line, and
`entry.sentences.clipKept`, its tooltip) and 1 changed (`reader.video.stays`, the privacy line under the player, now
naming the lines' sound), read by two native-German teacher agents (R1, R2, `claude -p --effort high`, no tools) with
the screen described, the glossary and the existing strings („Zeile erneut abspielen“, „Aus {title}, bei {time}“,
„… ihre Zeilen bleiben nur auf diesem Gerät“). **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `stays` with „die Audioausschnitte der Zeilen“ (the glossary keeps „Ton“ for tones; „Klang“ is a word's
  sound) and R1's „aus denen du Wörter hinzufügst“ (a learner adds words, not lines); its second half now names the
  server („dein Server speichert nur …“), so the clips kept on the device do not contradict it. New glossary row
  „der Audioausschnitt“ (R2).
- R2: `clipKept` „Bleibt nur auf diesem Gerät“ („gespeichert“ is what the server keeps in `stays`; „bleiben“ as in the
  second subtitle's note). R1 had the draft OK.
- Both OK: `playClip` „Zeile aus dem Video abspielen“.

## Lernwerkzeuge im Video (2026-12-13, #554)
38 new keys: 28 `reader.video.*` (the player's previous and next line, the study tools sheet: pause after each line,
the speed, the A–B loop, the second subtitle, the status line under the player) and 10 `app.shortcuts.*` (the scope
`video` and its entries in the shortcut list), read by two native-German teacher agents (R1, R2, `claude -p --effort
high`, no tools) with the screen described, the glossary and the existing terms („Zeile erneut abspielen“,
„Vorlesen: starten, pausieren oder fortsetzen“, „Tastenkürzel“). **Agent reviews only; no person has reviewed these
strings.** Applied:
- Both: `pausesAfter` „Pause nach jeder Zeile“ (a status line stays neutral, no dropped subject); `pauseAfterSub` „…
  spielst du weiter, kommt die nächste.“ („beim Abspielen“ read as "during playback"); `speed` „Tempo“ and
  `videoSpeed` „Tempo ändern“ (the glossary's „normales Tempo“); `videoSecond` „Zweiten Untertitel ein- oder
  ausblenden“; buttons as infinitives: `loopEnd` „Schleifenende hier setzen“ (R2; „Schleife hier beenden“ would read
  as Stop), `loopLine` „Diese Zeile in Schleife abspielen“ (R2; „wiederholen“ stays with card reviews).
- R1: `loopStart` „Schleife hier starten“; `videoLoop` „Schleife: starten, Ende setzen oder beenden“ (a verb list as
  the read-aloud entry, with R2's „Ende setzen“); `videoPlay` „Abspielen oder pausieren“ („anhalten“ is the pause
  after each line); `secondAlways` „Immer einblenden“ (the einblenden/ausblenden pair).
- R2: `loopSub` „Dieselben Zeilen werden immer wieder abgespielt.“; `secondReading` „Die Untertiteldatei wird
  gelesen…“.
- Both OK: `previous`, `next`, `tools`, `pauseAfter`, `loop`, `loopFrom`, `loopStop`, `loopingLine`, `loopingLines`,
  `second`, `secondSub`, `secondAdd`, `secondOther`, `secondRemove`, `secondAlwaysSub`, `secondShow`, `secondHide`,
  `shortcuts`, `speedRate`, the other shortcut entries and `scope.video`.

## Video with subtitles (2026-12-12, #470)
36 new keys: `reader.video.*` (the video page: choosing a video and its subtitles, the player, its subtitle bar and
the choose-again step), `reader.import.video`, `.watchVideo`, `.watchVideoSub` (the row on the Import page),
`reader.library.videoSub` (a video text's library row) and `entry.sentences.sourceAt`, `.sourceUntitledAt` (a saved
sentence's source with its time on the video), read by two native-German teacher agents (R1, R2, `claude -p --effort
high`, no tools) with the screen described, the glossary and the existing terms („Zum Deck hinzufügen“, „Bibliothek“,
„Lesungen über Wörtern“, „Aus {title}, Kapitel {n}“). **Agent reviews only; no person has reviewed these strings.**
Applied:
- Both: `watchVideo` „Video mit Untertiteln ansehen“ (matches the page title, shorter in the row); `loading` with the
  glossary's „…“ without a space; `notVideo` „… keine Zeitangaben für ein Video“; `otherLength` „… für ein {saved}
  langes Video erstellt. Die Zeilen passen vielleicht nicht.“ (R2's wording); `privacy` with the glossary's en dash
  before „als Text in deiner Bibliothek“.
- Both: `sourceAt` „Aus {title}, bei {time}“ (and „Aus einem Text ohne Titel, bei {time}“): a bare „10:05“ reads as a
  time of day, which the glossary would write with „Uhr“.
- R1: `intro` „… mit der Zeile als Beispielsatz zu einem Deck hinzufügen“ (the glossary's term for what the line
  becomes); `needSubtitles` „Wähle noch die Untertiteldatei zu diesem Video aus.“; `subtitlesHint` „höchstens 20 MB“
  as `reader.error.fileTooLarge`; „Position“ for the place in the video in `privacy` and `stays` (R2 kept „Stelle“);
  `replay` „Zeile erneut abspielen“, since the glossary keeps „wiederholen“ for card reviews (R2 found „wiederholen“
  clear beside the player; the longer label still fits a 360 px phone, checked by `phone-width.spec.ts` in German).
- R2: `start` „Video starten“ (a bare „Ansehen“ on a form button can read as "view the file").
- Both OK: the pickers, the full-screen buttons, `lineOf` (as „Kapitel {chapter} von {count}“), `tapWord`,
  `tapWhilePlaying`, `beforeFirst`, `chooseAgain`, `readText`, `videoSub`.

## PDFs im Reader (2026-12-12, #469)
31 new keys (29 `reader.pdf.*`: the PDF import's steps, its scanned pages and a PDF page in the Reader;
`reader.import.format.pdf`; `sources.core.pdfjs`) and 2 changed (`reader.import.fileHint`, `reader.import.fileLabel`
now name PDF). **Drafted with the change; not reviewed yet (no agent or person).** Wording follows the photo lookup
(„Texterkennung“, „mit deinem eigenen Schlüssel an deinen KI-Anbieter“, „stündliches Limit“) and the Reader („Seite
zeigen“ like „Foto zeigen“); the engine choice reuses `search.photo.readWith`, `engineOffline`, `engineAi` and
`vertical`.

## Android: the home-screen widget and the app shortcuts (2026-12-12, #468)
New native strings in `apps/android/android/app/src/main/res/values-de/strings.xml` (`shortcut_study`,
`shortcut_look_up`, `shortcut_add_word`; `widget_label`, `widget_description`, `widget_due`, `widget_new`,
`widget_streak_preview`, `widget_open_to_update`, `widget_updated`, `widget_look_up`, `widget_add_word`, the TalkBack
`widget_a11y_counts` and `widget_a11y_stale`, the plurals `widget_streak`, `widget_a11y_due`, `widget_a11y_new`,
`widget_a11y_streak`) and 1 new web key (`search.start.add`: the line under Search's field after the widget's
„Wort hinzufügen“), read by two native-German teacher agents (R1, R2, `claude -p --effort high`, no tools) with the
widget described and the existing terms („Lernen“, „fällig“, „neu“, „Serie“, „Tage in Folge“, „Zum Deck hinzufügen“).
**Agent reviews only; no person has reviewed these strings.** Applied:
- Both: the shortcuts, the labels under the numbers, „Zum Aktualisieren öffnen“, „Nachschlagen“ and „Wort hinzufügen“ OK.
- Both: `widget_description` with the two button names in quotes; R2's „neue Karten für heute“ (the draft's „heute
  noch neue Karten“ read awkwardly in a list).
- R2 (R1 as an option): `widget_updated` „Stand: %1$s“, the usual German for a data timestamp, instead of
  „Aktualisiert um …“.
- R1: „Öffnet „Lernen“.“ in both TalkBack texts („Lernen“ alone reads as a verb).
- R2: `widget_a11y_streak` „Serie: %d Tag/Tage“ (read aloud after the other counts, „3 Tage in Folge“ did not say what
  the days are); the English source now says "%d-day streak" for the same reason. The visible label keeps „Tage in
  Folge“ under the number.
- Both: `search.start.add` with „zu einem Deck hinzufügen“ (echoing „Zum Deck hinzufügen“) and R1's „dann“; „Suche“, as
  the catalogue's other imperatives („Wähle“, „Öffne“).
- Both, for the English source: the description names the two buttons as buttons. Not taken: a separate signed-out
  text (the widget's title falls back to the app's name, never empty, and a tap opens the sign-in, then Study).
- 2026-12-13: the owner named the widget "Today's study" (ja 今日の学習), so `widget_label` „Fällige Karten“ became
  „Heute lernen“, read by two more native-German teacher agents (R1, R2, `claude -p --effort high`, no tools) with the
  picker described and the alternatives „Lernen heute“, „Heutiges Lernen“, „Für heute“ and „Heute“. **Agent reviews
  only.** Both: „Heute lernen“ is natural (an infinitive label like „Nachschlagen“, reusing „Lernen“); „Lernen heute“
  reads like a translated headline, „Heutiges Lernen“ stiff, „Für heute“ and „Heute“ too vague in a picker.
  `widget_description` is unchanged (it lists what the widget shows).

## Look up from a photo (2026-12-12, #467)
48 new keys: `search.byPhoto`, `search.photo.*` (the photo lookup page) and `reader.book.photo.*` (the photo of a Reader
text sent from it). **Drafted with the change; not reviewed yet (no agent or person).** Wording follows the journal's
photo to entry where the meaning is the same („Foto aufnehmen“, „Foto auswählen“, „Lesen mit“, „Senkrecht geschriebenes
Japanisch“, „Sendet … mit deinem eigenen Schlüssel an deinen KI-Anbieter“); the engine choices continue „Lesen mit“
(„Diesem Server“, „Deiner KI“). „Reader“ is kept as the place's name.

## Android 17: the local network permission on the first-run screen (2026-12-12, #459)
7 new keys (`app.firstRun.localNetwork.title`, `.why`, `.maybe`, `.allow`, `.refused`, `.settings` and
`app.firstRun.saved.localNetwork`: the step that asks for Android 17's local network permission, its refusal and the
saved server that waits for it), read by two native-German teacher agents (R1, R2, `claude -p --effort high`, no
tools) with the first-run screen's existing strings and the screen described. **Agent reviews only; no person has
reviewed these strings.** Applied:
- Both: `allow` „Zugriff erlauben“, `settings` „Einstellungen öffnen“ and the title OK.
- Both: „Android lässt qinqin nur mit deiner Erlaubnis darauf zugreifen“ instead of „… lässt qinqin ihn … erreichen“
  (the pronoun between two names was clumsy; „zugreifen“ repeats the title's and the button's „Zugriff“), the same in
  `why` and `saved.localNetwork`; R2's „Wenn dieser Server … ist, lässt Android …“ for `maybe` (the draft's „Falls …:“
  read stiff).
- Both: `refused` names the settings as Android does („Einstellungen“, matching the button, not
  „Systemeinstellungen“), the path quoted with an arrow („Berechtigungen“ → „Geräte in der Nähe“, Android's German
  labels) and Android's verb „zulassen“ (R1); R1's „Server im Internet (HTTPS) brauchen sie nicht“.
- Both, for the English source: "home network" is too narrow (a school's server on the school's network) and the
  existing strings say "your own network"; the source now says "local network" (Android's own term), German „lokales
  Netzwerk“ in all five sentences instead of the draft's „Heimnetz“. Not taken: changing the existing
  `problem.insecurePublic` (out of this change's scope).

## Learner messages without the server secret's name (2026-12-12, #540)
4 changed keys, after the owner decided that learners should not read `QINQIN_SECRET`: each now says the server is not
set up and sends the reader to „die Administration deines Servers“ (as `account.mfa.totpUnavailable` already did).
**Drafted with the change; not reviewed yet (no agent or person).** The admin pages (`admin.*`) keep the name.
- `account.mfa.totpUnavailable` „Authenticator-Apps sind auf diesem Server nicht eingerichtet. Frag die Administration
  deines Servers.“
- `apiError.secretUnavailable` „Dafür ist der Server nicht eingerichtet. Frag die Administration deines Servers.“
- `settings.ai.banner.noSecret` „KI-Funktionen sind aus: Dieser Server ist dafür nicht eingerichtet. Frag die
  Administration deines Servers.“
- `settings.ai.banner.invalidSecret` „KI-Funktionen sind aus, weil bei der Einrichtung des Servers etwas nicht stimmt.
  Frag die Administration deines Servers.“ (the old text named the variable and its format, 32 Bytes in Base64).

## Settings: the journal link without its arrow, Features without a second title (2026-12-09)
No new key and no new wording, so no reviewer run. `settings.ai.journalLink` lost its trailing `→` in every catalogue
(now „Tagebuch-Einstellungen (Korrekturhinweise, Erklärungssprache)“): the row is a link row whose chevron already says
it opens a page. Removed from every catalogue: `settings.features.title` (retired; Settings → Features shows its title
in the back bar alone, from `settings.screens.features`).

## Settings: romaji named, furigana left alone (2026-12-08, owner)
2 new keys (`settings.romanisation.titleRomaji`, `settings.romanisation.introRomaji`: the heading and intro of Settings →
Study → Romanisation in a Japanese workspace, which has the romaji switch alone) and 1 changed key
(`settings.romanisation.romajiNote`), after the owner read „Umschrift“ as covering furigana too. Read by two native-German
teacher agents (R1, R2, `claude -p --effort high`, no tools) with the screen described. **Agent reviews only; no person
has reviewed these strings.** Applied:
- Both: `titleRomaji` „Romaji“ OK.
- Both: no imperative in the intro („Blende … aus“ read as an order); R1's „Hier kannst du … ausblenden“ taken, with R2's
  „lateinische Buchstaben“ (closer to "Latin letters" than „Lateinschrift“). R1's „per Romaji-Eingabe“ and „erscheint …
  als letzter Hinweis“ (the draft's „ist … der letzte Hinweis“ could read as "the latest hint").
- Both: the note without „dieser Schalter“ (the control is a radio group) and without a capital „Sie“ after the colon (read
  as the formal you); R1's „Furigana (Kana über Kanji) sind davon nicht betroffen: Dafür gibt es im Reader eine eigene
  Einstellung.“ taken over R2's, which said „Einstellung“ twice.

## The removal notice and a removal no longer allowed (2026-12-06, #447, #448)

Three new keys (`mail.emailRemoved.subject`, `mail.emailRemoved.body`: the notice to an address that was removed;
`account.emailChange.stillRequired`: the link page after Agree when addresses became required meanwhile), read by two
native-German teacher agents (R1, R2, `claude -p --effort high`, no tools) with the existing `mail.emailChanged.*`,
`mail.emailRemoveConfirm.subject`, `account.emailChange.invalid`, `account.emailChange.cancel`,
`apiError.emailRequired` and the glossary. **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: the subject OK. The body says „Anmeldesitzung“ (the glossary's sign-in session; bare „Sitzung“ is the study
  session). `stillRequired` „Auf diesem Server ist inzwischen eine E-Mail-Adresse erforderlich, daher kann diese
  Adresse nicht entfernt werden. Das Entfernen wurde abgebrochen.“ („inzwischen“: the rule changed while the removal
  waited; „erforderlich“ as in `apiError.emailRequired`; R2's „diese Adresse“, since „sie“ pointed back to the
  indefinite „eine E-Mail-Adresse“).
- R1 only, taken: „… hat jemand … die Adresse entfernt“ instead of „hat sie jemand … entfernt“ (the nearest „sie“ is
  the plural „Links“ of the paragraph before).
- R1 only, not taken: putting „Anmeldecodes“ before „Links zum Zurücksetzen des Passworts“ (it keeps the "changed"
  mail's order; the two mails stay parallel).
- Open for the owner (both): the existing `mail.emailChanged.body` also says „Sitzung“; „Anmeldecode“ has no glossary
  row (the passwordless sign-in code, apart from the second step's „Bestätigungscode“). Both also noted, for the
  English source, that after a removal through the link "someone with access to your session" understates it (that
  person also reached the mailbox); kept, since the direct removal of an unconfirmed address sends the same notice
  without the mailbox's consent, and it matches the "changed" notice.

## The last pass: theme editor, scheduling page, signed-in devices (2026-12-05, #369)

Three new keys (`settings.themeEditor.defaultAccentChoice`, `study.sched.backToSettings`,
`settings.account.sessions.signOutNamed`), read by two native-German teacher agents (R1, R2, `claude -p --effort high`,
no tools) with their screens described. **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `study.sched.backToSettings` „Zurück zu den Planungseinstellungen“ (the compound, shorter, keeps „Planung“).
- `defaultAccentChoice`: R1 proposed „Standardakzent“, R2 kept „Standard-Akzentfarbe“ (matches the heading
  „Akzentfarben“ and cannot be read as a pronunciation accent in a language app): kept (R2).
- `signOutNamed`: R1 proposed „Abmelden: {device}“, R2 kept „{device} abmelden“ (the natural phrasing; the name still
  contains the visible „Abmelden“, matched without case): kept (R2).
- Seven retired keys (`settings.themeEditor.defaultAccent`, `settings.themeEditor.keep`, `study.sched.back`,
  `study.sched.noWorkspace`, `packs.scoped.keep`, `notes.keep`, `notes.editShort`) and two more
  (`settings.account.sessions.revokeNamed`, `settings.workspaces.deleteOf`) deleted from every catalogue.
- Second round (the same day): `reader.entry.masteryStats` (the reader ring of a single character opens its stats),
  `search.parts.intro`, `search.parts.greyed` (find by parts), read by two more reviewer runs (R1, R2). Both:
  `search.parts.intro` „Wähle die Teile, die du im Zeichen siehst. Jede Auswahl grenzt die Treffer weiter ein.“
  („eingrenzen“ is the usual word; „im Zeichen“ says where to look). `masteryStats` and `greyed`: OK from both.

## Server admin, part 2: the sections, Packs, Languages, AI, Moderation (2026-12-05, #367)

Sixty-one new or changed keys of the restyled admin sections (the confirm sheets' titles and texts
`admin.*.confirmTitle`, `admin.*.saveTitle`, `admin.storage.*`, `admin.review.*`, `admin.signin.*`, `admin.signups.*`,
`admin.security.*`, `packs.tab.*`, `settings.ai.custom.*`, `settings.languages.*`) and the new activity-log actions
(`admin.audit.action.*`), read by two native-German teacher agents (R1, R2, `claude -p --effort high`, no tools) with
the glossary. **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `admin.backup.confirmTitle` „Serversicherung“ (the glossary's one word); `admin.signin.reauthText` „Zugang zu
  Konten“ (R2's sentence); `admin.update.checking.title` „Update-Prüfung“ (a heading needs a noun, not the button
  infinitive).
- R1 only, taken: `admin.security.providersSub` „Beliebige …“; `settings.ai.custom.removeText` names the people's own
  KI-Schlüssel; `settings.languages.intro` „eine Sprache, die noch genutzt wird“.
- The rest OK from both.

## Study, second part: practice, notebook, course results, scripts, decks (2026-12-05, #360)
The 79 new keys of #360's second PR: the practice list and a round's end (`practice.*`, `practice.translation.*`), the
notebook's tabs and buttons (`study.notebook.*`), the course's test line and results (`courses.player.*`,
`courses.summary.met`, `courses.placement.*`, `courses.graduation.*`, `courses.reading.kicker`), the script trainer
(`scripts.*`), grammar practice (`grammar.practice.*`), deck settings and publishing (`flashcards.settings.*`,
`flashcards.publish.*`, `settings.deckLimits.*`), ready-made decks (`flashcards.ready.*`, `flashcards.system.*`), a
card's details and filters (`flashcards.browse.*`) and shared decks (`flashcards.shared.*`). Two native-German teacher
agents (R1, R2, `claude -p --effort high`, no tools) read them with the glossary. **Agent reviews only; no person has
reviewed these strings.** Applied (both agreed unless named):
- Glossary terms: lapses „vergessen“ (`browse.filter.lapsesAtLeastRow` „Mindestens so oft vergessen“), „Intervall“
  (`browse.panel.interval`), meet a word „kennenlernen“ (`summary.met` „Kennengelernte Wörter“), Practise weakest
  „Schwächen üben · {count}“, the area name „Üben“ (`grammar.practice.title`), „Wiederholen“ kept for flashcard reviews
  (`translation.again` „Sätze für einen neuen Versuch“), „die Administration … freigeben“ (`publish.everyoneSub`).
- Buttons in the infinitive and instructions in the du-imperative: `browse.filter.show` „… anzeigen“,
  `placement.startAt` „Bei {section} beginnen“, `scripts.build.hint` „Setz … zusammen“.
- Meaning: `scripts.letter.apart` „So unterscheidest du es“ (not „gut zu unterscheiden“), `grammar.practice.doneTitle`
  „Übung abgeschlossen“, `practice.weakest.line` with „das, was …“.
- One reviewer, applied: `ready.intro` „unverändert lernen“ (R1); `deckLimits.own` „Eigenes Limit“ (R2).
- Not as proposed: R2's `system.addCount` „# Deck …“ (the count is words, not decks). The rest OK from both.

## Community and You, the inbox (2026-12-05, #364, #365)

The 117 new keys of the profile pages and the privacy table (`profile.*`), the Community place's tabs
(`nav.community.*`), the friends tab (`friends.requests.{wants,notNow,waiting}`, `friends.sharing.{note,change}`,
`friends.goal.title`), `groups.start`, the inbox (`inbox.*`), the People switches (`settings.reminders.people.*`) and
the inbox push (`settings.reminders.notify.inbox.*`). Two native-German teacher agents (R1, R2, `claude -p --effort
high`, no tools) read them with the glossary. **Agent reviews only; no person has reviewed these strings.** Applied
(both agreed unless named):

- Glossary terms: no masculine singular „Freund“ (`profile.action.add` „Freundschaftsanfrage senden“,
  `profile.preview.friend` „Eine befreundete Person“); „als hilfreich markieren“, never „hochstimmen“
  (`inbox.item.upvote`); day streak „Tage in Folge“ (`profile.stat.streak`); notification „Mitteilung“
  (`notify.inbox.body`, `people.hint`); the fallback error „Das ist fehlgeschlagen. Versuch es noch einmal.“
  (`profile.error.action`); „Speichern fehlgeschlagen. …“ (`privacy.error`); „Person“ not „Leute“
  (`audience.everyoneSub`); the address is „E-Mail-Adresse“ (`privacy.exact`, `groupRequestsOff`).
- `inbox.item.cheer` past tense; `studyTogether` „… lernen wollt“; `requests.waiting` „Antwort steht noch aus“;
  `sharing.note` one sentence with a dash; `profile.more` „Weitere Aktionen für {name}“; `notFound.text`,
  `edit.nameHint`, `edit.usernameFixed`, `privacy.intro` (gender-neutral), `privacy.exactSub`, `part.about` (the field
  name in quotes), `privacy.sheet` „Sichtbarkeit: {part}“, `people.journal` „Korrekturen im Tagebuch“.
- One reviewer, applied: `challengeHalfway` „Halbzeit bei …“ (R2); `edit.colourAuto` „Nach meinem Namen“ (R1);
  `people.legend` „Von anderen“ (R2; R1 „Andere Lernende“).
- Not as proposed: `profile.preview.title` both proposed „So sieht es {who}“; with the capitalised labels this reads
  „So sieht es Eine befreundete Person“, so it is „Vorschau: {who}“ (builder). The rest OK from both.

## Course lessons, decks and cards, grammar, scripts (2026-12-05, #360)

The 82 new or changed keys of the course stream and a lesson's start (`courses.stream.*`, `courses.start.*`,
`courses.roadmap.noneTitle`), the answer rows (`common.answer.*`), `common.action.done`, the grammar list and point
(`grammar.browse.*`, `grammar.lesson.*`), the scripts chart's actions (`scripts.practice.*`), the deck list
(`flashcards.list.*`), one deck's page (`flashcards.deck.*`), one word's cards (`flashcards.word.*`) and the tab titles
(`flashcards.title.*`). Two native-German teacher agents (R1, R2, `claude -p --effort high`, no tools) read them, with
each place described and the glossary. **Agent reviews only; no person has reviewed these strings.** Applied (both
reviewers agreed unless a name is given):

- Glossary terms: suspended is „ausgesetzt“ (`deck.due.suspended`, `deck.tab.suspended`); level is „Stufe“ and level
  decks are „Stufendecks“ (`list.emptyText`, `list.readySub`).
- `word.deleteText`: a sentence-initial „Ihr“ reads as Sie, so the text is now „Der Fortschritt dieser Karten …“.
- `grammar.lesson.nextReview`: „nächste Wiederholung: {when}“ (the bare adjective had no noun).
- `courses.stream.toTake`: „Noch offen“ (both rejected „abgelegt“ for a lesson; R1 „Noch offen“, R2 „Noch nicht
  begonnen“).
- `deck.deleteDeckText` names the deck „Allgemein“ in quotes; `list.ankiSub` „mit deinen bisherigen Wiederholungen“;
  `title.word` „Karten zum Wort“; `start.part.say` „Die Wörter aussprechen“; `browse.noMatch` „Kein passender
  Grammatikpunkt.“; `browse.searchPlaceholder` „… oder „bevor““; `practice.more` „Weitere Übungsarten“.
- One reviewer, applied: `list.ready`, `list.readyAction`, `title.ready` „Vorgefertigte Decks“ (R2: „Fertige“ can
  mean finished).
- Not applied: `list.shared` „Geteiltes Deck finden“ (R1, improve). The rest OK from both.

## Read and Journal (2026-12-05, #362)
The 37 new or changed keys of the Read place (`reader.places.*`, `reader.library.{continue,bookSub,moreNamed,deleteText,emptyHintAdd}`),
the Import page (`reader.import.{own,libraries}`), the word popup (`reader.study.{actions,deckShort,sentenceShort,inStudyNamed}`,
`reader.entry.{entryShort,openNamed,mastery,tags,inDecks}`), the reader's top row (`reader.rail.marks`,
`reader.book.progress*`) and the journal list and entry (`journal.list.{idea,write,talk,photo,entries,chars,count}`,
`journal.status.*`, `journal.editor.{back,deleteWhy}`), read by two native-German teacher agents (R1, R2,
`claude -p --effort high`, no tools) with each place described (four tiles in a 360 px grid) and the glossary.
**Agent reviews only; no person has reviewed these strings.** Applied, agreed by both unless named:
- Glossary: `reader.entry.tags` „Kennzeichen“ (the glossary's term for an entry's labels, not „Merkmale“).
- `reader.entry.mastery` „{term}: Lernstand {percent} Prozent, {stage}. Eintrag öffnen“ (R2): „zu 100 Prozent
  beherrscht, Beherrscht“ repeated the stage name.
- `reader.library.moreNamed` „Weitere Aktionen für {title}“ (R1; R2 „Optionen für“): „Mehr zu“ reads as more
  information.
- `reader.library.deleteText` with „samt“ (R2's wording, with the glossary's spaced dash).
- `reader.places.graded` „Stufen­lektüre“ with a soft hyphen (both: 13 letters do not fit a tile on one line);
  `reader.places.addText` „Neuer Text“ (R1: shorter, a noun like the other tiles); `reader.places.label`
  „Lesebereiche“ (R1; R2 „Bereiche zum Lesen“): „Orte“ sounds like physical places.
- `reader.import.own` „Eigener Text“; `journal.list.photo` „Aus einem Seitenfoto“ (R2; R1 „Von einer fotografierten
  Seite“); `journal.list.talk` „Darüber sprechen“ (R2: „üben“ clashed with the Üben area).
- Source changes both asked for, made in English too: `reader.book.progressLabel` „Reading progress“ /
  „Lesefortschritt“ (a screen reader said „Kapitel, Kapitel 3 von 12“); `reader.library.moreNamed` „More actions
  for {title}“; `reader.library.deleteText` „is removed from … along with …“; the Library tile is „Libraries“ /
  „Bibliotheken“ (it is the free libraries, not the workspace's own library).
- Not applied, left for the owner: „Talk it through“ has no referent for „it“ in English (both); `journal.list.idea`
  is singular over an ideas button (R2); `{n}` and `{chapter}` name the same value in two keys (R2).
- The rest OK from both.

## Home and the Study hub (2026-12-05, #358)

The 62 new keys of Home's head (`app.home.streak.*`, `app.home.day.*`, `app.home.strip.label`, `app.home.level.*`,
`app.home.studying.*`, `app.home.area.*`, `app.home.studyAllName`, `app.home.minutesToday`, `app.home.load*`), the
start offer (`app.home.start.*`), the Study all sheet (`study.start.*`), "What to study" (`study.choose.*`) and the
Study place's counts (`study.place.{due,toPractise,cards,grammar,nothingDue}`), read by two native-German teacher
agents (R1, R2, `claude -p --effort high`, no tools) with each place described and the glossary. **Agent reviews
only; no person has reviewed these strings.** Applied, agreed by both unless named:

- Glossary terms: `area.drills` „Übungen“, `area.flashcards` „Lernkarten“; the XP level is „das Level“ (`level.*`:
  „Level {level}“, „Dein Level“, „Fortschritt zum nächsten Level“, „Noch {xp} XP bis Level {level}“); the course
  placement is „Einstieg finden“ (`start.check` „Erst meinen Einstieg finden“, `checkSub` „Ein paar kurze Tests
  zeigen, wo du im Kurs einsteigst.“); unit = Einheit (`courseSub` „Einheit für Einheit, von den ersten Lauten an.“).
- „Einheit“ is the course unit, so studied items are „Lerninhalte“ (`day.studied`, `studying.totals` „Alle
  Lerninhalte nach Phase“, with the glossary's „Phase“ for the stages).
- „Alles Fällige“ would name both the sheet and its „All due“ length: the sheet title and Home's spoken button are
  „Alles lernen“ (`study.start.title`, `studyAllName`).
- „What to study“: `study.choose.title` „Was möchtest du lernen?“, `from` „Quelle“ with the nominative „Eine Stufe“
  (R1 must, R2 improve), `levelNote` „Du lernst die Wörter der Stufe, auch wenn sie in keinem deiner Decks sind.“
- `study.place.grammar`: „3 Grammatik“ is wrong; a plural „# Grammatikpunkt(e)“ (the English became a plural message
  too).
- One reviewer, applied: `study.start.planned` „Plan für heute · {count}“, `study.start.length` „Umfang“ (R2).
- Not applied (one reviewer, improve): `start.course` „Mit dem Kurs lernen“ (R1), `strip.label` shortened (R2),
  `loading` „Dein Lernverlauf wird geladen“ (R2). The rest OK from both.

## Community, moderation and admin strings (2026-12-03, #376)

### Who reviewed

- **Reviewer A, "Frau Albers"** and **Reviewer B, "Herr Vogt"**: agents acting as native-German teachers and
  software localisers. They worked independently and did not see each other's findings.
- **Adjudicator**: an agent acting as a senior German localisation editor and native German teacher. It applied the
  findings, settled the disagreements and swept the whole catalogue for the decisions.
- Date: 2026-12-03. **These are agent reviews only; no person has reviewed these strings.** The owner reviews later.

Scope: the 1,496 keys added or changed in v0.10.0 (1,472 interface keys of `apps/web/src/lib/i18n/messages/de.json`
and 24 mail keys of `server/internal/mail/messages/de.json`), with the English source and the developer's note. The
mail keys had no finding.

### Counts

| Reviewer | error | improve | total | applied as proposed | merged | decided against |
|---|---|---|---|---|---|---|
| A (Frau Albers) | 29 | 84 | 113 | 97 | 16 | 0 |
| B (Herr Vogt) | 21 | 80 | 101 | 80 | 19 | 2 |
| total | 50 | 164 | 214 | 177 | 35 | 2 |

The findings cover 133 keys; both reviewers flagged 81 of them. 131 keys changed. „Merged“ means the key was fixed
with the other reviewer's wording or a combined one. All 50 error findings are fixed. Decided against (both B,
improve): `admin.security.passwords.fixed` back to „Zahl“ (the learner's checklist now says „Ziffer“ instead, as A
proposed and #316 decided) and `groups.error.action` to „Das hat nicht geklappt“ (the fallback goes the other way).

The sweep then changed 11 more strings outside the reviewed findings: seven fallback errors
(`account.mfa.failed`, `account.passkeys.failed`, `admin.reauth.error.fallback`, `admin.users.error.action`,
`lookups.actionFailed`, `study.actions.failed`, `flashcards.browse.export.failed` „Der Export ist fehlgeschlagen.“),
`groups.defaults.study.from` / `.noneOfMine` („kopieren“, with the button), and two sentences whose opening read as
the formal address: `journal.settings.guidanceHint` („Sie können weder …“ → „Die Sprachen und das Format der
Durchsicht lassen sich damit nicht ändern.“) and `sources.lede` („Ihre Nachweise …“ → „Die Nachweise und Lizenzen
dazu …“). The mail catalogue needed no change.

Code: the rating average of shared decks (#336) was passed to the message as a raw number and showed „4.5“. It is
now formatted in the interface locale with at most one decimal (`formatRating` in
`features/flashcards/shared/feedback.ts`, for the list and the deck page; „4,5 ★ (2)“, „4,5 von 5“), in every
language. Tests pin the `de` locale in `SharedDecks.dom.test.ts` and `DeckFeedback.dom.test.ts`.

### Glossary decisions

Written into `GLOSSARY.md` („Community, moderation and admin strings (#376)“).

| Term | Before | Now | Who |
|---|---|---|---|
| fallback error | „Das hat nicht geklappt.“ / „Das ist fehlgeschlagen.“, „Versuche es“ | „Das ist fehlgeschlagen. Versuch es noch einmal.“ everywhere | A (B proposed the other direction) |
| assign (group classes) | aufgeben / Aufgabe stellen | zuweisen („Zuweisen“, „Zugewiesen.“, „Aufgabe zuweisen“) | A; B's „Aufgabe stellen“ not used |
| upvote | Hochstimmen / hochstimmen | toggle „Hilfreich“, prose „als hilfreich markieren“, count „Stimme(n)“ | B; A's „Stimme geben“ not used |
| applaud | „{name} applaudieren“ | verb with a dative („ihnen applaudieren“, B); the toggle's name a noun „Applaus für {name} (bisher {count})“ (A) | both, combined |
| Activity feed (permission) | Aktivitäten | „Meilensteine in Gruppen“; „Aktivität“ stays the group admins' numbers view | combined (A „Meilensteine teilen“, B „Meilensteine“) |
| friend | „als Freund“, „Von einem Freund“, „# Freund“ | plural „Freunde“ kept; neutral singulars („Freundschaftsanfrage“, „befreundet“, „Freundschaften“) | both |
| learner / participant | Leser, Verfasser, Autor | Lernende / Teilnehmende / Person / Mitglieder | both |
| moderators | „Eine Moderation“, „Eine Moderatorin oder ein Moderator“ | „die Moderation“ | both |
| mnemonic, report, nudge, challenge | – | Eselsbrücke, melden/Meldung, Anstupser, Challenge (kept) | both |
| reviewer's / teacher's note | Notiz, Hinweis | Anmerkung | both |
| shared total (challenges) | Gemeinsames Ziel | Gemeinsame Summe | B |
| group admins / server admins | Gruppenadmins, Serveradmins, Administratorin oder Administrator | Gruppen-Admins / die Administration | both |
| journal photos | Journalfotos | Tagebuchfotos | both |
| digit (passwords) | Zahl (learner) / Ziffer (admin) | Ziffer | A |
| decimal separator in ratings | raw „4.5“ | locale-formatted „4,5“ (code) | both |

### Notable corrections

Meaning
- `admin.maintenance.forced`: „hält die Wartung an“ (= stops it) → „hält die Wartung eingeschaltet“ (both; A's verb).
- `safety.queue.warnWhat`: „Wer gemeldet hat, sieht sie nie.“ (the reporter never sees the warning) → „Wer sie
  gemeldet hat, erfährt sie nie.“ (both).
- `admin.dashboard.busiestDay`: „Höchstens“ (= at most) → „Höchster Tageswert“ (both; B's wording).
- `groups.class.assign.submit` / `.done` / `.none`: „Aufgeben“, „Aufgegeben.“ read as „give up“ → „Zuweisen“,
  „Zugewiesen.“, „Noch nichts zugewiesen.“.
- `groups.join.privacy`: „deinen Benutzernamen, nur als Zahlen“ → „… und, nur als Zahlen, wie aktiv du bist“ (B).
- `admin.signups.approve*` / `deny*`: the registration is approved, not the person (A; glossary #321).
- `challenges.total.hint`: „Die Summe zählt die Personen“ → „In die Summe fließen nur die Zahlen der Personen ein, die
  du sehen kannst.“ (B's point, the adjudicator's wording).
- `flashcards.publish.level`: „Niveau“ → „Stufe“ (both; HSK/JLPT level).

Grammar
- `notes.shared.copyTooLong`: „würde zu lang“ → „würde zu lang werden“ (both).
- `admin.inactivity.state.onSince`, `admin.maintenance.statusOnSince`: „seit dem {date}“ (A).
- `flashcards.shared.report.flagged`: „aus dem geteilten Deck entfernt“, tag in „…“, no „der Autor“ (B).

Register
- Sentence-initial „Sie“/„Ihr(e)“ that read as the formal address: `admin.inactivity.unwarnable`,
  `flashcards.shared.fileIntro`, `groups.activity.intro`, `notes.shared.confirmWithdraw`, `reader.share.hint`,
  `safety.blocked.intro` (and two more in the sweep).
- `friends.goal.proposed`: the dropped-subject „Warte auf {name}.“ → „Die Antwort von {name} steht noch aus.“ (both).
- Thirteen trailing ellipses lost their space („Wird geladen…“; both).

### Left for the owner's review

- „Hilfreich“ for the upvote toggle next to the count „# Stimmen“: please check it on screen.
- „Meilensteine in Gruppen“ as the permission label (neither reviewer's exact wording).
- Generic masculine kept in two non-person labels: `reader.library.unknownAuthor` „Unbekannter Autor“ and the search
  placeholder `reader.sources.placeholder` „Titel, Autor oder …“ (book metadata, not a person in the app).
- „Niveau“ stays in the prose „auf deinem Niveau“ / „Dein Niveau“ (entry examples, AI conversation); the glossary's
  „Stufe“ rule was applied only to the HSK/JLPT level in `flashcards.publish.level`.

## Who reviewed

- **Reviewer A, "Dr. Keller"**: an agent acting as a native-German teacher, at high reasoning effort.
- **Reviewer B, "Herr Brandt"**: an agent acting as a native-German teacher, at high reasoning effort.
- **Adjudicator**: an agent acting as a senior German localisation editor and native German teacher. It applied the
  findings, settled the keys where A and B disagreed, and ran the glossary decisions across the whole catalogue.
- Date: 2026-11-29.

Both reviewers read every string independently: the 24 interface chunks, the mails and the Android strings. They
did not see each other's findings. **No person has reviewed the catalogue yet.** The owner reviews it later; until
then this is an agent review only.

## Counts

Findings per reviewer:

| Reviewer | error | improve | total |
|---|---|---|---|
| A (Dr. Keller) | 16 | 187 | 203 |
| B (Herr Brandt) | 29 | 177 | 206 |
| total | 45 | 364 | 409 |

The findings cover 253 distinct keys. Both reviewers flagged 156 of them. 11 findings were glossary-level
proposals, not single strings.

What happened to them:

| Outcome | A | B | total |
|---|---|---|---|
| applied as proposed | 160 | 155 | 315 |
| merged (key fixed with the other reviewer's wording or a combined one) | 36 | 43 | 79 |
| glossary proposals adopted (via the decisions file) | 7 | 7 | 14 |
| skipped | 0 | 1 | 1 |

All 45 error findings are fixed. The glossary sweep then changed 72 more strings across the catalogue, none of them
flagged by either reviewer (see below). Every chunk, `mail.de.json` and `android.de.json` passes `tools.py check de`
with 0 errors.

## Glossary decisions

These are binding, from `glossary-decisions-de.md`, and are now written into `glossary-de.md`.

| Term | Before | Now |
|---|---|---|
| AI partner levels | Einstieg / Grundstufe / Mittelstufe / Fortgeschritten | Anfangsstufe / Grundstufe / Mittelstufe / Oberstufe |
| drill item | Element | Aufgabe (Schwächste Aufgaben, Schwächen üben) |
| two-step sign-in / two-factor | Anmeldung in zwei Schritten / Zwei-Schritt-Bestätigung | Zwei-Faktor-Anmeldung; the code: Bestätigungscode |
| mastery map | Wissenskarte (and bare "Karte") | Lernlandkarte |
| dash | — | spaced en dash " – " |
| status lines | Warte noch auf … / Prüfe … / Suche … | … steht noch aus / Wird geprüft … / … werden gesucht |
| Recall (Scripts mode, session task) | Erinnern | Abrufen |
| server-built package | Bündel | Download-Paket |
| ahead of / behind plan | Vor dem Plan / Hinter dem Plan | Dem Plan voraus / Im Rückstand |
| known mark (noun) | Markierung | "Kenne ich"-Angabe, or "als bekannt markiert"; Markierung only for reader highlights |
| formatted date | gelernt {when} | gelernt am {when} |
| "on your reviews" | auf deinen Wiederholungen | bei deinen Wiederholungen / gemessen an allen deinen Wiederholungen |
| writing a character | Zeichne das Zeichen | Schreibe das Zeichen |
| Retry button | Erneut versuchen / Noch einmal | Noch einmal versuchen |

Changes from the sweep outside the flagged keys: 22 two-factor strings, 19 mastery-map strings (four of them
used bare "Karte" for the map), 3 drill-item strings, 3 package strings, 2 Recall labels, 2 plan statuses,
8 Retry buttons, 2 AI levels, the "Suche nach Ideen…" status line, the known-mark noun in
`settings.levelCheck.coverageNote`, and "markieren" for selecting a word in `lookups.empty`/`lookups.recordHint`,
which became "auswählen". Two more were for consistency: "Kopieren ging nicht." became "Kopieren fehlgeschlagen."
(5 strings, the same register fix as `common.notRefreshed`), and `study.types.intro` now says "Satz-, Schreib- und
Ton-Karten" like the other two strings for the same cards.

## Notable corrections

Meaning
- `app.home.courseStart.newTitle`: "Ich fange mit {language} neu an" (= starting over) → "{language} ist neu für mich"
- `courses.player.saidIt`: "Hab ich gesagt" (also reads as "told you so") → "Nachgesprochen"
- `courses.player.locked`: "… um vorzuspringen" (= to jut out) → "… um sie zu überspringen"
- `entry.examples.stillWaiting` and 4 siblings: "Warte noch auf die Antwort…" (reads as an order) → "Die Antwort steht noch aus…"
- `reader.study.markFailed`: "Diese Markierung ließ sich nicht speichern." (points at highlights) → "Die „Kenne ich“-Angabe ließ sich nicht speichern."
- `settings.languages.addHint`: "Fügt die Sprache der Liste der Arbeitsbereiche hinzu." → "Danach steht die Sprache für Arbeitsbereiche zur Auswahl."
- `settings.tokens.revokedToo`: "… sind ebenfalls widerrufen" (shown before the action) → "… werden ebenfalls widerrufen"
- `packs.contrast.below`: "Darunter" → "Zu niedrig"; `flashcards.sched.savedSets`: "Gespeicherte Sätze" → "Gespeicherte Parametersätze"

Grammar
- `account.data.downloadHint`: "… Wortänderungen, eigenen Sätze" → "… eigene Sätze" (strong inflection without a determiner)
- `admin.delete.preview.studyEvents`: "# gespeicherte Wiederholung oder Lernereignis" → "# gespeichertes Lern- oder Wiederholungsereignis"
- `flashcards.salad.empty`: "Tippe oder zieh die Wörter …" (tippen = type) → "Tippe die Wörter … an oder zieh sie hierher."
- `goals.progress.studyTime`: "{amount} von # Minuten Lernkarten heute" → "… # Minuten Lernzeit mit Lernkarten heute"
- `lookups.prompt.add`: "Dieses # zu {deck} hinzufügen" → "Dieses Wort …" / "Diese # Wörter zu {deck} hinzufügen"
- `reader.error.mismatch`: "… aber dieser Arbeitsbereich ist {workspace}" → "… dieser Arbeitsbereich aber für {workspace}"
- `settings.known.preview`: "würde als bekannt markiert." → "würde als bekannt markiert werden."
- `weekly.window.nothing`: "Letzte Woche gibt es nichts …" → "Letzte Woche gab es nichts …"

Register
- `study.outbox.notSaved` and siblings: "…: Ihr Arbeitsbereich wurde gelöscht" (reads as formal Sie) → "…, weil ihr Arbeitsbereich gelöscht wurde"
- `apiError.animatedImage`: "Animierte Bilder gehen nicht." → "Animierte Bilder lassen sich nicht verwenden."
- `settings.ai.usage`: "Tokens rein, … raus" → "Tokens Eingabe, … Ausgabe"
- `journal.settings.placeholder`: "Ich bin Anfänger, …" → "Ich fange gerade erst an, …"

## Skipped findings

- `weekly.row.studyTime` (B, improve, "Lernzeit mit Karten"): kept "Lernzeit mit Lernkarten" so that it matches
  `goals.metric.studyTime` and the goal progress line. The English stresses "flashcard", and that is where the
  glossary uses "Lernkarte".

## Left for the owner's review

- **Generic masculine kept in two short labels**: "Gesprächspartner" (AI partner: `journal.talk.waiting`,
  `journal.talk.thinking`) and "Benutzer" (the admin list, "unter Benutzer"). A neutral form would be longer.
- **"tippen" vs "klicken"**: the catalogue says "tippen" everywhere, as the glossary decided, desktop included.
- **"Abrufen" in compounds**: `study.session.cardHeading` builds "{kind}-Karte", so the Recall task reads
  "Abrufen-Karte". It read "Erinnern-Karte" before and was no better. Please check it on screen.
- **`stats.map.slot.secondary`**: KANJIDIC grade 8 is now "Sekundarstufe (Kategorie 8)". It is not a school year,
  so B's "Schuljahr 8" was not used.
- **"Element" kept twice**: in `admin.delete.preview.keyedRows` and `apiError.studyRowUnreadable` it means a
  generic stored record, not a drill item, so the Aufgabe decision does not apply.
- **"Markiere den Link / die Codes"** (copy fallbacks): "markieren" here is the standard verb for selecting text,
  outside the reader. It was left as is.
- **`settings.conjugation.later`**: "Formen für den Einstieg" (beginner forms) is kept. "Einstieg" was dropped
  only as an AI level name.
- **`apiError.followupsFull` / `apiError.threadFull`**: "so viele Fragen gestellt, wie … erlaubt" was kept. The
  person is the subject, so it reads naturally, unlike the "Höchstzahl" limit messages.
- **Judgement calls between A and B** (both proposals were acceptable): `settings.ai.add.working` = "Läuft…"
  (B, shorter than "Einen Moment…"); `scripts.build.result` = "Aussprache: {roman}" (B); `practice.weakest.*` =
  "Schwächen üben" (A); `flashcards.sched.previewLine` = "Median-Intervall" (a combined wording).

## Added after the review (2026-11-29, #145)

Four keys came from code changes that the Japanese review prompted, after this review: `lookups.where.book`
(„{title}“), `account.backup.unresolvedWord` ({word} ({details})), `reader.words.joinClauses` ({before}; {after}) and
`stats.reviewsPerDay.dayToday` (… Wiederholungen, heute). They are short and follow the reviewed wording, but no
teacher agent read them: look at them in the owner's review.

## The review fix wave (2026-11-29)

Two new keys, each read by both teacher agents (A and B, as above): `practice.conjugation.typeFirst` ("Tippe zuerst die
Form ein.", OK by both) and `courses.player.testUnavailable` (both proposed "…nicht gestartet, und es wurde nichts
gespeichert." for "…nicht gestartet und nichts wurde gespeichert."; applied).

## OpenJLPT grammar strings (2026-11-30, v0.9.0 Task B)

Five new keys of the Grammar page, read by two native-German teacher agents ("Becker", "Wolf"):

- `grammar.browse.lessonDone`: both: „Erledigt“ claims the lesson is finished, but the check mark only means a practice
  result exists (and „Fertig“ is an action label nearby). Applied: „Geübt:“ (the English source became "Practised:"
  for the same reason).
- `grammar.browse.sameAs`: both: {title} is a full lesson title with its own colon, so German needs „wie in“ and
  quotation marks; Wolf: the line wraps to three lines at 360 px, so „Punkt“ instead of „Grammatikpunkt“. Applied:
  „Derselbe Punkt wie in „{title}“ ({level})“.
- `grammar.lesson.related`: Becker: „Dieser“ points at the point shown; Wolf: the 44-character heading wraps at
  360 px. Applied (orchestrator's combination): „Dieser Punkt in anderen Lektionen“.
- `grammar.browse.alsoIn`: Becker (nit) proposed „Auch im Paket {pack}:“. Not applied: the bare pack name already
  reads well and matches „Aus {pack}“ elsewhere; kept „Auch in {pack}:“.
- `grammar.browse.levels`: no finding; kept „Stufen“.

## Suspended cards (2026-11-30, v0.10.0 #302)

25 new keys (`study.actions.(un)suspended`, `study.session.suspend*`/`unsuspend*`, `entry.study.suspend*`,
`entry.cards.(un)suspend*`/`showSuspended`, `flashcards.deck.suspendedCount`, `stats.summary.suspended`,
`stats.map.cellPaused`/`tipPaused`), plus `stats.map.cell` from the fix wave. Read by two native-German teacher agents
("Becker", "Wolf"); both: ship after fixes, nothing blocking. The term („aussetzen“ / „wieder aufnehmen“ /
„ausgesetzt“, Anki DE, apart from „zurückstellen“ for burying) had no finding.

- `study.session.suspendLabel`, `entry.study.suspendLabel`: both: „kommt in keiner Wiederholung mehr“ is not
  idiomatic (Wolf: „kommen“ needs „vor“; Becker proposed „Lernsitzung“). Applied (Wolf's wording): „Sie erscheint
  nicht mehr in deinen Wiederholungen …“ / „Seine Karten erscheinen nicht mehr in deinen Wiederholungen …“.
- `entry.study.suspendFailed`: both: one does not „change“ a suspension; the message serves both directions.
  Applied (Wolf): „Dieses Wort ließ sich nicht aussetzen oder wieder aufnehmen.“
- `stats.summary.suspended`: both: „zählt … für deine Wiederholungen“ is wrong, German says „zur Trefferquote“; Becker:
  the capital „Sie zählen“ after the colon reads like formal Sie. Applied (Becker): „… ist ausgesetzt und bleibt bei
  deinen Wiederholungen und der Trefferquote außen vor.“ (plural „bleiben“).
- `study.session.suspendedNote`: Wolf: „Mit Z“ gives a phone user nothing to act on; name the visible Back button.
  Applied, in every language (the English source changed too): „Karte ausgesetzt. Über „Zurück“ (Taste Z) kannst du
  sie wieder aufnehmen.“
- `study.session.keysSuspend`: both (nit): „S setzt aus“ evokes a stalling engine. Applied: „{keys} · S setzt die
  Karte aus“.
- `stats.map.tipPaused`: Becker (nit): needs the possessive; Wolf (nit): a fragment like the other tip parts. Applied
  (both combined): „Alle Karten dieses Zeichens ausgesetzt“.
- `study.session.unsuspendedNote`: Becker (nit): „kommt … noch einmal“ is colloquial. Applied: „Sie erscheint nach der
  aktuellen Karte noch einmal.“
- `flashcards.deck.suspendedCount`: Wolf (nit): alone on the deck page „3 ausgesetzt“ lacks a noun. Not applied
  (orchestrator: keep the rest); the line sits under the deck's numbers, which name the cards.
- `stats.map.cell` (new in the fix wave, „{char}, {stage}“): the cell label was a hard-coded template; no teacher read
  it (it has no words).

## Keyboard shortcuts (2026-11-30, #306)

The 66 new keys of the `?` overlay, Settings → Keyboard and the study key line, read by two native-German teacher
agents ("Becker", "Wolf"). Both approved after the should-fixes. Applied (orchestrator's decisions):

- Code, found by Wolf: the refusal of a Ctrl/Meta press printed a hard-coded „Ctrl“. The modifier names are catalogue
  keys now (`app.shortcuts.key.ctrl` „Strg“, `app.shortcuts.key.meta` „Meta“); Apple devices keep ⌃ ⌘ ⌥ ⇧.
- Code, found by Wolf: a grade without a key read „…, Taste Keine Taste“ in the grade buttons' accessible names. Four
  variants without the key part now (`study.session.grade{Next,NextSuggested,Practice,PracticeSuggested}NoKey`).
- `app.shortcuts.action.grade` (Wolf): it was quoted again inside other messages („Taste für „Mit „Gut“ bewerten“
  ändern“). Now quote-free „Bewerten: {grade}“ (English "Grade: {grade}").
- `app.shortcuts.scope.tone` (both): „Ton-Karten“ (glossary).
- `settings.keyboard.reserved` (both: „Wähl“ → „Wähle“; Wolf: a named key needs an article): „Diese Taste ({key}) ist
  für den Browser oder das System reserviert. Wähle eine andere.“
- `settings.keyboard.saved` (Wolf: „… nutzt jetzt Leertaste.“ has no article): „Neue Taste für „{action}“: {key}.“
- `settings.keyboard.clash` (Wolf, same reason): „Diese Taste ({key}) ist schon für „{other}“ vergeben.“
- `app.shortcuts.action.closeLookup` (both: a verbal noun can't be closed): Becker's „Wörterbuch-Pop-up schließen“
  (the reader calls it Pop-up); not Wolf's „Wörterbuchfenster schließen“.
- `study.session.keysCustom` / `keysCustomNoHelp` (both; Becker's compact form, matching the other key lines):
  „Tasten: eigene Belegung · {key} zeigt sie“, „Tasten: eigene Belegung · siehe Einstellungen → Tastatur“ (arrow as
  in the glossary). Not applied: Wolf's sentence forms.
- `settings.keyboard.intro` (both): no bare „?,“, „Tastenbelegung“, „der aktuellen Ansicht“ (Wolf's word in Becker's
  sentence).
- `app.shortcuts.action.help` (both, nit): „Tastenkürzel zeigen“.
- `settings.keyboard.needsKeyboard` (both, nit): „physische Tastatur“.
- `settings.keyboard.saveFailed` (Becker, nit): „Deine Tastenbelegung ließ sich nicht speichern. …“
- `settings.keyboard.resetDone` (both, nit): Wolf's „„{action}“ nutzt wieder die Standardbelegung.“ (an action may
  have two keys); not Becker's „… ist wieder auf den Standard zurückgesetzt.“
- `app.shortcuts.scope.choice` (both, nit): Wolf's „Antwortmöglichkeiten“; not Becker's „Antwortauswahl“.
- `app.shortcuts.noKey`: kept „Keine Taste“ (fine alone, Wolf; it is no longer composed after „Taste“).
- Glossary: „Tastatur“ added to the Settings tabs row.

## Review forecast (2026-11-30, #304)

The 21 new keys of the forecast widget (`widgets.forecast.*`, `stats.forecast.*`), read by two native-German teacher
agents ("Becker", "Wolf"). Two must-fixes (both teachers found both), the rest should-fixes and nits. Applied
(orchestrator's decisions):

- `stats.forecast.summary` (must-fix, both): it had no full stop, and the widget put `newCards` straight after it in
  the same paragraph („… 4 heute Dazu kommen …“; English and Japanese the same). Now a full sentence in every language
  with Wolf's „davon“: „… in den nächsten {days} Tagen, davon {today} heute.“ The widget joins the two sentences per
  language (code: `joinSentences`, no space after 。).
- `stats.forecast.overdueAfter` (must-fix, both): „für 3. Dez.“ lacks the article and breaks the glossary's „am“ before
  a date. Now „Darunter ist/sind # überfällige Karte(n), sie wird/werden nach deinem Urlaub am {day} mitgezählt.“
  (Becker's „Darunter“, Wolf's „am … mitgezählt“; not Wolf's longer „Unter den Wiederholungen“).
- `stats.forecast.overdue` (both): parallel: „Darunter ist/sind …, sie wird/werden heute mitgezählt.“
- `stats.forecast.newCards` (both: „nach deinen Tageslimits“ reads as temporal): Becker's „im Rahmen deiner
  Tageslimits“; not Wolf's „laut deinen Tageslimits“.
- `stats.forecast.note` (both: „Plan“ collides with the Lernplan; „stehen“ is loose): Wolf's „Berechnet nach dem
  heutigen Stand deiner Karten. Jede Wiederholung plant spätere ein, die hier noch nicht zu sehen sind.“
- `stats.forecast.allVacation` (Wolf, nit: „im … im“): „Du hast den ganzen Zeitraum Urlaub.“ (orchestrator's wording).
- `study.session.unsuspendedNote` (Wolf, nit, a #302 leftover: the capital „Sie“ after the colon reads like the formal
  Sie): „Karte wieder aufgenommen – sie erscheint nach der aktuellen Karte noch einmal.“
- Not applied: `widgets.forecast.title` „Wiederholungsprognose“ (Becker, nit, optional); „Wiederholungsvorschau“ fits
  360 px and stays.

## Review ahead and cram (2026-11-30, #303)

The 32 new keys of review ahead and cram (`study.practice.*`, `study.session.practice*`, `activity.source.practice.*`),
read by two native-German teacher agents ("Becker", "Wolf"). No must-fix. Applied (orchestrator's decisions):

- Behaviour, all languages (both, should-fix/nit; Japanese and the English source the same): with „Als echte
  Wiederholungen zählen“ on, the hints and the title still promised an unchanged schedule. The promise is now its own
  line, `study.practice.unchanged` „Dein Wiederholungsplan bleibt, wie er ist.“, shown only while the answers are
  practice; the title is neutral („Wiederholungen vorziehen oder pauken“, Wolf's idea, with the full form); the hints
  lost the sentence (aheadHint takes Wolf's „die am frühesten fälligen zuerst“). Test in `StudyModal.dom.test.ts`.
- `study.practice.fromSetup` (both): the practice view replaces the study window, so „hier gewählten“ pointed at
  nothing, and „Nutzt …“ dropped the subject (Wolf): Wolf's „Es gelten die zuvor gewählten Decks oder die Stufe sowie
  die Kartentypen.“
- `study.practice.sourceSetup` (both): Becker's „Zuvor gewählte Decks oder Stufe“; not Wolf's „Gewählte Decks oder
  Stufe“.
- `study.practice.open` (both): bare „Vorziehen“ reads as „bevorzugen“: „Wiederholungen vorziehen oder pauken…“.
- `study.practice.realNote` (both): „Intervalle“ as in the catalogue, the comparison with a review on the due day:
  Wolf's wording with „weniger stark“.
- `study.practice.sourceFailed` (Becker): „Kürzlich nicht gewusst“ (a later Gut does not undo it).
- `study.session.practiceXp` (Becker): „Kartenübungen“, not the area name „Üben“.
- `study.practice.cramHint` (both, nit): Becker's „Karten deiner Wahl, so oft du willst.“
- Glossary: bare „Vorziehen“ only for the chip and the tag (both); Wiederholungsplan apart from Zeitplan / Lernplan /
  Zeitplanung (Becker).
- Not applied: `study.practice.ahead` as the session tag (Wolf, nit, „acceptable“): the tag keeps the chip's word next
  to the card's kind.


## Card browser (2026-11-30, #305)

The 121 new keys of the card browser (`flashcards.browse.*`, `flashcards.title.cards`), read by two native-German
teacher agents ("Becker", "Wolf"). Wolf's two must-fix and the shared should-fix applied (orchestrator's decisions):

- Behaviour, all languages: `panel.days` is a plural with the number passed in (both: „1 Tage“ / "1 days");
  `done.tagged` / `done.untagged` quote the tag („{tag}“; Wolf; en “{tag}”, ja 「{tag}」); the wide table's Last
  review column is 9rem and Lapses 5.5rem, so „Zuletzt wiederholt“ and „Vergessen“ are not cut (Wolf); the phone
  row's lapses text does not wrap (Wolf). Tests: `plurals.test.ts`.
- `reset.text`, `delete.text` (both; Wolf must-fix): sentence-initial „Ihre …“ read as Sie next to „deinem“: „Die
  bisherigen Wiederholungen …“, „zählen weiterhin“ (Wolf); the one form „Die Karte beginnt von vorn …“ (Becker).
- `reset.confirm` (Becker): one form „Karte zurücksetzen“ (the panel's single card).
- `panel.suspendedSince` (Becker): „seit dem {day}“.
- `filter.dueHint` (both): „Tage, von heute aus gezählt: … Ein leeres Feld bedeutet: keine Grenze.“ (Becker's opening,
  Wolf's ending).
- `filter.tags` (both): Wolf's „Tags (Karte hat alle)“, not Becker's longer „… alle gewählten“.
- `lapsesShort` (both): „#× vergessen“ as the glossary writes it.
- `state.learning` (Wolf): „In Lernphase“, beside „In Wiederholung“ (kept; Becker's „In Wiederholungsphase“ nit not
  applied).
- `move.deck` (both): „Zieldeck“. `filter.lapses` (both): „Wie oft vergessen“. `saved.deleteNamed` (Wolf): „…“ quotes.
- Glossary (Wolf): the Tag row says German Anki mostly writes „Schlagwörter“ and we keep „Tag“ for brevity.
- Not applied (nits): `panel.when` „Zeitpunkt“, `filter.dueFrom` „Von Tag“, `bulk.reset` „Zeitplan zurücksetzen…“,
  `done.moved` „ins Deck …“ (would need `flashcards.deck.moveQuestion` too) (Becker); `filter.due` „Fälligkeit“,
  `saved.delete` „Filter löschen“ (Wolf).
- New with the #303 merge: `bulk.cram` „Diese Karten pauken“ (#303's term).


## Multiple daily goals (2026-11-30, #162)

The 22 new and changed keys of several daily goals (`goals.name.*`, `goals.item.status`, `settings.goal.*`,
`weekly.goal.other*`, `weekly.term.otherGoal`, `widgets.goal.*`), read by two native-German teacher agents ("Becker",
"Wolf"). No must-fix. Applied (orchestrator's decisions):

- All languages (both): `settings.goal.formLabel` names the main goal („Hauptziel dieses Arbeitsbereichs“; en "Main
  goal of this workspace"), so a screen reader tells the forms apart; `settings.goal.title` and `widgets.goal.title`
  plural („Tagesziele“; en "Daily goals").
- `settings.goal.hint` (both, should-fix): the plural clause „frühere Tage behalten ihre damaligen Ziele“; the opening
  „Tagesziele für diesen Arbeitsbereich:“ (Becker).
- `settings.goal.duplicate` (Wolf): „Diese Aktivität zählt schon ein anderes Ziel; wähle eine andere.“
- `settings.goal.gone` (Wolf): „… an anderer Stelle geändert oder entfernt …“.
- `widgets.goal.description` (both): „Fortschritt bei deinen Tageszielen“.
- `settings.goal.mainHint` (Becker): „sowie“ for the first „und“.
- Not applied: `goals.name.studyTime` „Minuten Kartenlernen“ (Wolf, nit; it would have to change with
  `goals.progress.studyTime`).

## Leeches (2026-11-30, #66)

The 19 new keys of leeches (`study.session.leech.*`, `flashcards.browse.filter.leech`, `flashcards.browse.saved.leeches`,
`settings.leeches.*`), read by two native-German teacher agents ("Becker", "Wolf"). No must-fix. Applied
(orchestrator's decisions):

- `settings.leeches.action.tag` / `.suspend` (both, should-fix): „Tag „leech“ hinzufügen“ / „Tag „leech“ hinzufügen und
  aussetzen“ (Wolf's verb, as the browser's „Tag hinzufügen…“; the old 42-character option would be cut off in the
  closed select at 360 px). Becker's „vergeben“ not applied.
- `settings.leeches.threshold` (Wolf, should-fix): „Grenze für Problemkarten“; „Problemkarte ab“ + „8× vergessen“ was
  „ab vergessen“. The option stays „#× vergessen“.
- `settings.leeches.hint` (both, should-fix): present perfect, noun phrases with the glossary terms, three sentences,
  „die die Grenze schon erreicht haben“ and „zu Beginn deiner nächsten Lernsitzung“ (Wolf's version).
- The three session lines (Wolf should-fix, Becker nit): „#-mal“, as the catalogue and Duden write it with digits.
- `study.session.leech.offline` (Wolf): „Sie wird markiert, sobald du wieder online lernst.“ (no second „Problemkarte“;
  it happens at the next online session, not on reconnecting).
- `settings.leeches.intro` (Wolf, nit): „Die Einstellung betrifft alle deine Arbeitsbereiche.“ (no doubled „gilt“).
- Glossary (Wolf, nit): the Leeches rows follow the decisions; nested quotes as ‚leech‘ inside „…“.

## Listening cards (2026-11-30, #135)

The 23 new and changed keys of listening cards (`study.cardType.listening`, `study.session.kind.listening`,
`study.session.keys.listening`, `study.setup.info.listening`, `settings.hints.kind.written*`, `flashcards.listening.*`,
`flashcards.hint.shownWritten`, `flashcards.hint.written`, and the opt-in lists `flashcards.deck.optInHint`,
`flashcards.list.extras`, `flashcards.settings.cardTypesHint`, `study.types.intro`), read by two native-German
teacher agents ("Becker", "Wolf") after a first builder-side review. Applied (orchestrator's decisions):

- All languages (Wolf, must-fix): the written-form hint was announced as the picture; new
  `flashcards.hint.shownWritten` „Hinweis gezeigt: die Schreibung.“ The hidden label before the word was read in the
  study language; it now comes from `flashcards.hint.written` „Schreibung: {written}“ with only the word in `lang`.
- `noSound.noClip` (both, should-fix): „Kein installiertes Audiopaket enthält eine Aufnahme dieses Worts.“ (the old
  line assumed packs were installed; en changed with it).
- `noSound.noVoice` (both): „Auf diesem Gerät ist keine Stimme für diese Sprache installiert; in den
  Sprachausgabe-Einstellungen des Geräts kannst du eine hinzufügen.“
- `settings.hints.kind.writtenNote` (Becker): „… Nur auf Hören-Karten, die vorne nur den Klang abspielen.“
- `homophones` (Becker): „Gleich klingende Wörter“ (glossary row too). `skipNote` (Wolf): „Die Karte wird nicht
  bewertet und bleibt fällig.“ `front` (Becker): „Wort zum Anhören“. Keys line without „noch einmal“ (Becker).
- Glossary (Wolf): the Listening row note names the {kind}-Karte template and the prose lists, and „abspielen“ is the
  verb, „Klang“ the noun.
- Not applied: `homophones` „Klingt gleich“ (Wolf; Becker's plural noun phrase taken), `skipNote` „Es wird keine
  Bewertung gespeichert …“ (Becker; Wolf's taken), `noClip` „Für dieses Wort ist keine Aufnahme installiert.“ (Wolf;
  Becker's taken).

## Focus sessions (2026-11-30, #76)

The 18 new keys of focus sessions (`study.focus.*`, `stats.map.practiseWeak`, `flashcards.widget.focus`), read by two
native-German teacher agents ("Becker", "Wolf"). No must-fix. Applied (orchestrator's decisions):

- `study.focus.weakHint` (both, should-fix): a noun phrase with the head noun first, like the leeches hint: „Die
  schwächste Karte jedes Worts, das eines deiner schwächsten Zeichen auf der Lernlandkarte enthält.“
- `study.focus.fromSetup` (both, should-fix): „aus allen Decks“ read as belonging to the card types; Wolf's „Es gelten
  die zuvor gewählten Kartentypen; geübt wird mit Karten aus allen Decks.“
- `study.focus.intro` (Becker should-fix, Wolf nit): no „Übe … Übung“; Becker's „Übe gezielt, wo es am meisten hakt.
  Deine Antworten zählen als normale Wiederholungen – dein Wiederholungsplan und die Lernlandkarte passen sich daran
  an.“
- `study.focus.emptyText` (Becker nit, Wolf should-fix): Becker's „bereits wiederholte Karte … lerne erst noch etwas
  weiter“.
- `study.focus.start` (both, nit): „Schwächen üben“ (as practice.weakest.start and the heading); „Üben starten“ stays
  review ahead and cram's, which leave the schedule alone.
- `study.focus.suspended` (Becker, nit): „… wird/werden nicht abgefragt.“ instead of the colloquial „bleibt außen vor“.
- Glossary (both, nit): rows for the start button, the Problemkarten chip and the reviewed card.
- Not applied: the tag „Schwachstellen“ (Becker, optional; the glossary's „Schwächen“ stays).

## Dictation (2026-11-30, #229)

The 21 new keys of dictation cards and the four changed opt-in lists, read by two native-German teacher agents
("Becker", "Wolf"). One input verb throughout: „eintippen“ (aufschreiben/schreiben suggested the Schreiben card).
Applied (orchestrator's decisions):

- `flashcards.dictation.freeLeft` (both, should-fix): one „Du kannst es noch einmal abspielen, ohne dass es als
  Hinweis zählt.“, other „Du kannst es noch #-mal abspielen, ohne dass es als Hinweis zählt.“ (Wolf). With no free
  replay left (also 0 free before the first play) the card shows `replayHint` instead (a code change, tested; the
  parser refuses `=0`). Becker's „Abspielen ohne Hinweis: noch #“ not used.
- `study.setup.info.dictation` (Wolf, should-fix): „Hör dir das Wort an und tipp es ein (nur Wörter).“
- `flashcards.dictation.prompt` (both, nit): „Hör zu und tipp dann das Wort ein.“ (Wolf; Becker's „schreib … auf“ not used).
- `flashcards.dictation.field` (Wolf): „Tipp ein, was du hörst“. `flashcards.dictation.front` (Wolf): „Wort zum Anhören und Eintippen“.
- `flashcards.dictation.answer` (both): „Richtige Schreibung“.
- `settings.dictation.intro` (Wolf): „So spielen Diktat-Karten das Wort ab, bevor du es eintippst.“
- `settings.dictation.slowNote` (both): „… mit „Normales Tempo“ auf der Karte …“.
- `settings.dictation.freeReplaysNote` (Becker): „zählt als Hinweis“ (no „ein“) and „bevor du antwortest“.
- Glossary (Wolf): the Diktat row says the learner's input is „eintippen“.
- Not applied: none beyond the alternatives named above.

## Read aloud (2026-11-30, #232)

The 30 new keys of read aloud in the reader (`reader.aloud.*` and four `app.shortcuts.action.*`), read by two
native-German teacher agents ("Becker", "Wolf"). Applied (orchestrator's decisions):

- `reader.aloud.shadowing` (Wolf should-fix; Becker kept the loanword): „Nachsprechen“ — the mode pauses so the
  learner repeats afterwards, which German teaching calls Nachsprechen; it matches the hint and „Sprich den Satz nach“.
  The hint is now visible under the switch (a code change, tested; both reviewers noted it was only a tooltip).
- `reader.aloud.selectionEnd` (both, should-fix): „Ende der Auswahl“ (Becker), parallel to „Ende des Buchs“.
- `reader.aloud.noVoice` (Wolf, nit): „Auf diesem Gerät ist keine Stimme für {language} installiert, …“.
- `reader.aloud.noVoiceFix`, `reader.aloud.failed` (both, nit): „Sprachausgabe-Einstellungen deines Geräts“, as the
  button under the message.
- `reader.aloud.nothing` (Wolf, nit): „Hier gibt es nichts vorzulesen.“
- The no-voice sentences are joined with `joinSentences` (a code change for Japanese; German unchanged).
- Glossary: rows for Sprachausgabe, Stimme, Vorlesen and Nachsprechen.
- Not applied: Wolf's „Auswahl zu Ende vorgelesen“ (Becker's shorter form chosen).

## Text import (2026-11-30, #69)

The new keys of the text import (`reader.import.*`, `reader.source.*`, `reader.error.textImport`, five `apiError.*`)
and the neighbours it made stale, read by two native-German teacher agents ("Becker", "Wolf"). Applied
(orchestrator's decisions):

- `apiError.importEmpty` (both, must-fix): „Darin wurde kein chinesischer oder japanischer Text gefunden. Nimm einen
  Text, eine Datei oder eine Webseite auf Chinesisch oder Japanisch.“ (Becker); en and ja got a next step too.
- `apiError.importUnsupported` (both): „Dieses Format lässt sich nicht importieren. Nimm eine Text-, EPUB- oder
  Untertiteldatei oder gib eine Webadresse ein.“ — the code also answers a web address.
- `apiError.importEncoding`: matches the English (a file: save as UTF-8; a web page: copy and paste the text).
- `reader.import.reading` (both): „Text wird eingelesen…“ (Wolf). `reader.import.formatTerm` (both): „Format“ (Wolf).
- `reader.error.textImport` (both): „Der Text ließ sich nicht importieren. Versuch es noch einmal.“ (Wolf).
- `reader.import.hint` (both): „… Der Text kommt in die Bibliothek …“.
- `reader.import.chooseFile` / `chosenFile` (both): „Datei auswählen“ / „Ausgewählt: {name}“.
- `reader.import.urlHint` (both): „Der Server ruft die Seite ab …“. `apiError.urlBlocked` (Becker): „Gib … ein“.
- `reader.import.moreChapters` (Wolf, nit): „… und # weitere Kapitel“.
- `reader.library.emptyHint` (both): retired (its meaning changed); new `reader.library.emptyHintImport` „Füge oben
  einen eigenen Text hinzu oder importiere einen Text aus einer Quelle.“
- `apiError.epubUnreadable` (now reachable from the panel): a next step, „Wähle eine andere EPUB-Datei oder kopiere
  den Text und füge ihn ein.“
- Code: an import over 20 MB shows the limit (`reader.error.fileTooLarge` for a file, new `reader.error.textTooLarge`
  „Dieser Text ist zu groß für den Import (höchstens 20 MB).“ for a paste or page) instead of the generic too-large text.
- Not applied: Becker's „Text wird analysiert…“ and „Erkannt als“ (Wolf's forms chosen).
- Follow-up (second review of the two late strings): `reader.error.textTooLarge` says what to do and that splitting
  only helps a pasted text: „Dieser Text ist zu groß für den Import (höchstens 20 MB). Einen eingefügten Text kannst
  du in mehreren Teilen importieren.“; `reader.library.emptyHintImport`: „Füge oben einen eigenen Text hinzu oder
  importiere etwas aus einer Quelle.“ Code: the empty-library line lost the space between its two sentences (Svelte
  drops the whitespace at the start of an `{#if}` block); it is joined with `joinSentences` now (tested).

## Card export (2026-11-30, #141)

The 21 new keys of the card export (`flashcards.browse.export.*` and three `apiError.export*`), read by two
native-German teacher agents ("Becker", "Wolf"). Applied (orchestrator's decisions):

- Every language: `failed` says what to do („… Versuch es noch einmal.“, both); `apiError.exportTooLarge` names the
  one switch („… oder ohne Wiederholungsplan und bisherige Wiederholungen.“, both); `schedulingHint` says only the
  exported file starts over („Sonst beginnt in der exportierten Datei jede Karte als neue Karte.“).
- `sources` (Becker must-fix, Wolf should-fix): „… werden nicht exportiert. Die Datei nennt die Wörterbücher und
  Beispielsätze, die sie nutzt: Lass diese Nachweise drin, wenn du die Datei weitergibst.“ — credits are „Nachweise“
  as on the Sources page (Wolf); „Angaben“ are the known-word declarations. Becker's „Quellenangaben“ not taken.
- `noAnki` / `apiError.exportNoAnkiCards` (Becker): „Keine dieser Karten lässt sich als Anki-Paket exportieren. Wähle
  CSV.“ / „… Exportiere sie als CSV.“ — „passt in …“ read as a size limit.
- `csvOnly` (both): „# Karte kommt / # Karten kommen nicht in die Anki-Datei. Nur als CSV exportieren lassen sich:
  {kinds}.“ (Becker's form; „fehlt“ sounded like data loss).
- `apiError.exportNoCards` (both, nit): „Diese Karten gibt es nicht mehr. …“.
- `tooMany` (both, nit): „Ein Export kann höchstens # Karten umfassen. Filtere enger oder wähle weniger Karten aus.“
- `csv` (Becker, nit): „CSV für Tabellenprogramme“; `csvHint` (Wolf, nit): „… die Nachweise der Karte“; `apkgHint`
  (Becker, nit): „… eines Wortes … zu einer gemeinsamen Anki-Notiz …“.
- Glossary: credits = „die Nachweise“ (not „Angaben“), the CSV row, the csvOnly and noAnki patterns.
- Not applied: Wolf's „Lass diese Nachweise in der Datei“ and his tooMany wording (Becker's forms chosen).

## AI voices (2026-11-30, #301)

The 27 new keys of AI voices (`settings.audio.ai.*`, `common.audio.aiVoice*`, `apiError.noSpeech`,
`admin.delete.preview.aiAudio`, `sources.audio.aiVoice`, the changed `settings.workspaces.audioHint`), read by two
native-German teacher agents ("Becker", "Wolf"). Applied (orchestrator's decisions):

- `common.audio.aiVoiceUnavailable` (Wolf should-fix, Becker nit; code): two variants, „Die KI-Stimme ist gerade nicht
  verfügbar.“ and, when the device voice takes over, „…, deshalb spricht die Gerätestimme.“ (`…Device`, tested).
- `settings.audio.ai.lede` (both): „Gerätestimme“ and the cost per new clip: „…; dein Anbieter kann dir jeden neuen
  Clip in Rechnung stellen.“
- `settings.audio.ai.storage` (both): „auf diesem Server“, „insgesamt bis zu 200 MB“, „Serversicherungen“.
- `settings.audio.ai.usage` (both; Wolf: the cache is per account): „KI-Audio für dein Konto auf diesem Server: …“;
  `settings.workspaces.audioHint` says the stored KI-Audio belongs to the account.
- `settings.audio.ai.privacy` (both): „Nur der Text, der vorgelesen werden soll, wird … gesendet.“
- `settings.audio.ai.playing` (both): no space before the ellipsis.
- `sources.audio.aiVoice` (both): who switches it on (eine lernende Person) and what is kept (die Clips), Wolf's form.
- `settings.audio.ai.noKey` (both, nit): two short sentences. `settings.audio.ai.choose`: „Anbieter auswählen…“.
  `settings.audio.ai.sampleFailed` (Wolf): „ließ sich … nicht abspielen“. `apiError.noSpeech` (both): „bietet keine
  KI-Stimmen an. Wähle in den KI-Einstellungen …“.
- Not applied: Becker's „Sie springt ein…“ lede and „Kosten anfallen“ (the cost wording now names each new clip).

## Handwriting lookup (2026-12-01, #70)

The 15 new keys of the handwriting lookup (`search.byDrawing`, `search.draw.*`, `search.handwriting.*`,
`flashcards.dictation.write`), read by two native-German teacher agents ("Becker", "Wolf"). Applied (builder's
decisions):

- `search.draw.unsupported` (both, should-fix): „Zeichen durch Schreiben finden kannst du nur in einer Lernsprache mit
  Strichdaten, etwa Chinesisch oder Japanisch.“ — no spoken „geht nur“, and it names the study language.
- `search.handwriting.clear` (both, should-fix): „Alles löschen“ (not „Leeren“, a container's word).
- `search.handwriting.noData` (both, should-fix): „…, deshalb kannst du keine Zeichen durch Schreiben finden.“ (Becker's
  form; „das Schreiben findet“ was a calque).
- Glossary: a section „Handwriting lookup (#70)“; the writing pad row's example now uses the short imperative
  („Schreib das Zeichen …“, Becker).
- Not applied: Becker's nits on `search.draw.intro` („spielt keine Rolle“; Wolf: „egal“ suits du) and
  `search.handwriting.noMatch` („Versuch, …“; Wolf: OK as is).

## Translation exercises (2026-12-01, #307)

The 57 new keys of translation exercises (`practice.translation.*`, `activity.source.drill.translation.*`,
`admin.delete.preview.translationExercises`), read by two native-German teacher agents (R1, R2). Applied:

- Agreed by both: `answerHint` (R2: „Schreib sie … Geprüft wird über deinen eigenen KI-Schlüssel.“: „ihn“ had no
  referent, the glossary's KI-Schlüssel), `askAboutReview` („Rückfrage zur Korrektur insgesamt“, R2's form),
  `checking`/`generating` (no space before the ellipsis), `description` („… und lass ihn von deiner eigenen KI
  korrigieren. Sätze, bei denen du Fehler gemacht hast, kommen hier wieder dran.“), `drill.askAi` („… und von der KI
  prüfen lassen“: not a Rückfrage), `drill.hadIt` („Hatte ich richtig“), `drill.hint` (R2's form with „überleg sie dir
  nur“), `drill.notYetDone` („Wird bald noch einmal abgefragt.“: no dropped subject), `level`/`noneAi` („Stufe“; Niveau
  is only the Niveau-Check), `noneCourse`/`noneTatoeba` (spaced en dash and lower-case „sie“: a capital „Sie“ after a
  colon reads as formal address), `waiting` („Das dauert länger – die Antwort steht noch aus…“), `translateThis` (a
  heading, so the imperative „Übersetze diesen Satz“).
- R1 only: `source.courseLine` „Aus dem Kurs „{course}““ (an English title in quotes).
- Glossary: model translation = „Musterübersetzung“; the self-grade pair „Hatte ich richtig“ / „Noch nicht“.

## Health checks (2026-12-01, #309)

The 92 new keys of Settings → Admin → Health (`admin.health.*`, `settings.admin.health`, two audit actions), read by two
native-German teacher agents (R1, R2) in two rounds (the second after the plurals were rebuilt to span whole messages,
which the message format requires). Applied:

- Agreed by both: `admin.audit.action.healthRepair` („über/in der Systemprüfung eine Reparatur“: the check itself is
  not repaired), `cliHint` („Prüfsummen aller Dateien“), `error`/`loadError` (not the colloquial „laufen“), the
  integrity finding („Beende den Server, leg eine Kopie … an“: „sichere“ clashed with „Sicherung“, „anhalten“ reads as
  pausing), `migrations.newer` (the version reference and „wieder her“), `migrations.pending` (no restart as subject;
  round 2: „steht noch aus“), the plural agreement of `packs.files.ok`, `packs.orphans.orphans`, `seed.missing.ok` and
  `secret.unsealable` (now whole-message plurals), `seed.missing.missing` („Bei einer Neuinstallation wäre es
  vorhanden“), `seed.missing.outdated` („Version {bundled}“), `mail.notConfigured` (Bestätigungscodes, glossary),
  `push.notCreated` (not „anmelden“, reserved for sign-in), `push.ok`/`secret.ok`/`secret.unsealable` („entschlüsseln“,
  the opposite of the „verschlüsselt“ used for sealed), `secret.invalid` („kein Base64-Wert von 32 Byte“),
  `secret.missing` (Authenticator-App), `backup.none`, `disk.critical` (Download-Pakete, not Pakete), `intro`,
  `repairStarted` („Die Reparatur läuft …“), `run` „Noch einmal prüfen“.
- One reviewer, applied: `packages.state.failed` „Der letzte Build …“ (R2), `staleTerms` (R2, keeps „gespeichert“),
  `publicUrl.mismatch` „unter {seen}“ (R2), `disk.low`/`disk.ok` word order (R1); round 2: `more` one branch „… und
  noch #.“ (gender), „Schriftartdatei“ (R2: „Schrift“ is the Scripts feature), `rotationPending` „beim nächsten
  Start“, `orphans.orphans` one branch „zu einem gelöschten Konto“ (the English follows).
- Not applied: none.
- Glossary: a section „Health checks (#309)“.

## Reading settings (2026-12-01, #234)

The 31 new keys of Settings → Appearance → Reading (`settings.appearance.reading.*`, `uiSize`, `studySize`, `size`,
`latinFont`, `lineSpacing`, `letterSpacing`, `wordSpacing`, `textSpacing`, `contrast`, `readingRuler`,
`preview.translation`), read by two native-German teacher agents (R1, R2). Applied:

- Agreed by both: `reading.hint` „Abstände im Text“ (bare „Abstände“ is the layout setting on the same tab);
  `size.percent` „{percent} %“ with a non-breaking space; `latinFont.legend` „Schriftart für lateinische Buchstaben“
  (parallel to the hanzi font, no „Schriftart … Schrift“); `latinFont.system` names the device's installed copy;
  spacing options „Normal / Groß / Größer“ and line spacing „Normal / Größer / Am größten“ (a lone „Weiter“ reads as
  Continue); `letterSpacing.legend` „Buchstabenabstand“ („Zeichen“ means hanzi and kana here); `textSpacing.hint`
  („… behält seine Abstände“); `contrast.system` „Wie auf dem Gerät“; `readingRuler.hint` „hebt … hervor“ (never
  „markiert“: that is the reader's highlight) and „an der angetippten Stelle“.
- Both changed `studySize.legend` to the glossary's Lernsprache: R2's „Textgröße der Lernsprache“ (R1: „in der“).
  `latinFont.system`: R2's „Auf diesem Server ist die Schriftart nicht installiert, …“. `readingRuler.hint`: R2's
  „Streifen“ (a „Band“ is also a volume), R1's „unter dem Mauszeiger“.
- R1 only: `contrast.hint` („Bei hohem Kontrast wird … verwendet“, not a setting as the subject of „zeigt“),
  `contrast.active` („ist aktiv“, „dein gewähltes Design“).
- Glossary: a section „Reading settings (#234)“.
- Sources page (second round, two more agents): `sources.fonts.notice` reworded in English for the Latin packs („the
  hanzi and kanji packs here“); German „die hier aufgeführten Hanzi- und Kanji-Pakete, sofern eines installiert ist“
  and „Jedes dieser Pakete“ (both: „hier, wo“ read as a place; the reading fonts must not be included), R2's
  „jeweils“ and „ihre Lizenz“. New `sources.fonts.readingNotice`: „Leseschriften für lateinischen Text“ (both: no
  „Schriften … Schrift“), R2's „Originaldateien“.

## Storage overview (2026-12-01, #310)

The 67 new keys of the storage overview (`admin.storage.*`, `settings.admin.storage`, two audit actions), read by two
native-German teacher agents (R1, R2). Applied:

- Agreed by both: `admin.audit.action.safetyExportsPruned` (R1's relative clause „…, die vor einer Wiederherstellung
  angelegt wurden“: „vor“ attached to „entfernt“), `actionError` (not the spoken „geklappt“: „Das ist
  fehlgeschlagen.“, R2), `backupsHint` (R1's form: „dieser Person“ had no referent), `clearConfirm` (KI-Schlüssel; R2's
  form), `largest` „Größte Einzelposten“ („Eintrag“ is reserved), `usersHint` (one clause, R2), `group.userData`
  „Benutzerdaten“.
- `scan.files` (both nits): „1 Dateien“ is fixed at the source: the English, German and Japanese messages are now
  plurals over the raw count (`{count}`), German with R2's „bisher # Dateien mit {size}“.
- Glossary: a section „Storage overview (#310)“.
- Not applied: none.

## Search your own texts (2026-12-01, #308)

The 18 new keys of the own-content search (`search.own.*`, `admin.delete.preview.searchIndex`), read by two
native-German teacher agents ("Becker", "Wolf"). Applied (builder's decisions):

- `search.own.also` (both, should-fix): „Es wurde auch nach {words} gesucht.“ — a whole sentence instead of the
  clipped participle. The list inside is built with the interface locale (`formatList`, „… und …“).
- `search.own.searching` (both, should-fix): no space before the ellipsis („…durchsucht…“), as the other status lines.
- `search.own.none` (both, nit): „„{query}“ kommt in deinem Tagebuch, deinen Büchern, Notizen und Sätzen nicht vor.“
  (Becker's word order).
- `search.own.more`: „Mehr zeigen“, the wording of the reader's read-next list (both had passed „Mehr anzeigen“).
- `search.own.untitled` dropped: the journal's own „Eintrag ohne Titel“ (`journal.untitled`) is used.
- Glossary: „deine eigenen Texte“, Ergebnis / Treffer, the also-searched sentence.
- Checked, nothing to change: the retry button is the shared „Noch einmal versuchen“; „Notizen“ matches the entry
  page; the deletion line has no possessive.

## Vertical text (2026-12-01, #150)

The 4 new keys of the reader's writing direction (`reader.display.writing`, `.horizontal`, `.vertical`,
`.declaredVertical`), read by two native-German teacher agents ("Becker", "Wolf"). Applied (builder's decisions):

- `reader.display.declaredVertical` (both, nit): „Dieses Buch ist im Original senkrecht gesetzt.“ — the hint stays
  visible after switching to Waagerecht; „im Original“ keeps it true and says why vertical was chosen.
- `writing`, `horizontal`, `vertical` (both): fine as they are; the pair Waagerecht/Senkrecht kept.
- Glossary: a section „Vertical text (#150)“.

## Updates from Settings (2026-12-01, #153, #155)

The 94 new keys of applying an update (`admin.update.apply.*`, four audit actions, seven `apiError.*`), read by two
native-German teacher agents (R1, R2). Applied (builder's decisions):

- Agreed by both: `waiting` as a status line („Version {version} wird gestartet. …“, not the order „Warte, bis …“);
  „Anbieter“ → „Update-Dienst“ / „der Dienst“ in every provider string (Anbieter is the AI provider); `manual.image`
  and `rollback.image` with the object „den Stack neu bereitstellen“ and „die Option „Re-pull image““;
  `manual.check` without a sentence-initial „Sie“ after the colon (R2's form); `backup.needed` („muss … vorliegen“,
  R1); `rollback.restoreAny` (R2's relative clause, no „deine“); `oneWay` (R1's form); `blocked.imagePinned`
  („an einen festen Tag gebunden“); `problem.insecureUrl` („unverschlüsseltes HTTP an eine öffentliche Adresse“).
- One reviewer, applied: `state.sent` („die neue Version steht noch aus“, R2), `log.deletedUser` („ein gelöschtes
  Admin-Konto“, R2), `back`, `backup.none`, `composeNote` („Das Update tauscht nur das Image aus“), `notWritable`
  and `badDir` („Agentenverzeichnis“), `blockedUrl` („nicht erlaubte Adresse“) (R1/R2 nits).
- Fixed before the review: `error.backupRequired` said „ohne zu aktualisieren“ (not to update at all); now „ohne
  Sicherung zu aktualisieren“.
- Glossary: a section „Updates from Settings (#153, #155)“.

## Upload intake (2026-12-01, #324)

One new key, `apiError.uploadTimeout` (an upload stopped for taking too long), read by two native-German teacher
agents. Both kept „Der Upload hat zu lange gedauert und wurde abgebrochen. Versuch es mit einer schnelleren
Verbindung noch einmal.“ (glossary „der Upload“, the catalogue's „Versuch es … noch einmal“; plain „Verbindung“
reads as the device's network link). Nothing changed.

## Character origins (2026-12-01, #230)

The 21 new keys of the character origin (`entry.origin.*`, `sources.origins.*`, `sources.error.origins`,
`packs.type.origins`, `packs.uninstall.origins`), read by two native-German teacher agents (R1, R2). Applied:

- Both, should-fix: `kind.ideogrammicCompound` „Zusammengesetztes Ideogramm“ and `kind.phonoSemanticCompound`
  „Laut-Bedeutungs-Zeichen“ (the German terms name a kind of Zeichen, not a „Zusammensetzung“; the latter mirrors the
  role labels Laut / Bedeutung); `packs.uninstall.origins` (no plural „Zeichenherkünfte“, „bleiben erhalten“, „die
  mitgelieferten Pakete neu“); `sources.origins.notice` („Jede Erklärung … verlinkt auf …“, R1's form).
- Both, nit: `otherLanguage` „Aus dem Wiktionary-Eintrag, Abschnitt {language}.“ (not readable as the entry for the
  word „Chinesisch“, and no declension of the placeholder).
- Decided: `kind.phoneticLoan` „Lehnzeichen“ (R1; R2 offered „Lautentlehnung“ as a nit): it names a kind of character
  like the others. `shownFor` „Gezeigt wird die Herkunft der Form {char}.“ (R1's clearer form over R2's „Bezieht sich
  auf …“). `role.part` stays „Teil“ (R2: „Bestandteil“ is too long for the small label; R1's nit not applied).
- Glossary: the six categories, the roles, Zeichenherkunft without a plural.

## Browser add-on toolbar panel (2026-12-01, #372)

The 21 new keys of the add-on's toolbar panel (`reader.addon.popup.*`), read by two native-German teacher agents (R1,
R2) with the screen described and the glossary. Applied:

- Agreed by both: `notSetUp.missing` with the full imperative „wähle einen Arbeitsbereich aus“ (glossary „Wähle …“;
  R2's „auswählen“ for a select); `unreachable`: no trailing „ebenfalls“.
- Both R1 and the Japanese reviewers found the English of `unreachable` indirect ("Lookups need the server too"): the
  English is now "Lookups won't work until it can be reached.", and the German takes R1's matching sentence
  („Nachschlagen funktioniert erst wieder, wenn der Server erreichbar ist.“).
- R1 only: `notSetUp.token` „ein neues Token ein“ (the bare „ein neues ein“ stalls the reader).
- Not applied: R1's optional „am Mac“ for `hint.alt` (R2: OK as „auf dem Mac“).
- Glossary: a section „Browser add-on toolbar panel (#372)“.

## Vertical Japanese in the photo import (2026-12-01, #152)

The 3 new keys `journal.photo.vertical`, `journal.photo.verticalNote`, `journal.photo.verticalMissing` and the changed
`journal.credit.tesseract` (adds `jpn_vert`), read by two native-German teacher agents (A, B). Applied (builder's
decisions):

- `journal.photo.vertical` (B; A: OK): „Senkrecht geschriebenes Japanisch“ — the writing is vertical, not the language.
- `journal.photo.verticalNote` (B; A: OK): „… kommt mit beiden Schreibrichtungen zurecht.“ — bare „Richtungen“ could
  read as top-down and right-left.
- `journal.photo.verticalMissing` (both: „Lies das Foto mit KI“ is off): „Dieser Server hat kein Modell für senkrecht
  geschriebenes Japanisch. Lass die Seite mit KI lesen oder tippe den Eintrag selbst ab.“ (A's „Lass … lesen“, B's
  „die Seite“).
- `journal.credit.tesseract` (both; B optional): „…; es wird nichts weitergegeben.“ instead of the word-for-word
  „nichts wird irgendwohin gesendet“.

## Theme editor (2026-12-01, #311)

The 101 new keys `settings.themeEditor.*`, `settings.appearance.makeTheme`, `settings.appearance.ownThemes`,
`apiError.themeContrast`, `apiError.themeInvalid`, `apiError.themeLimit` and `admin.delete.preview.ownThemes`, read by
two native-German teacher agents (R1, R2) with the screen described and the glossary (theme = das Design). Applied
(builder's decisions):

- Agreed by both: `check.warns` „Zu niedrig, nur eine Warnung“ („Hinweis“ is the glossary's hint); `derived.hint`
  „Diese Farben werden aus den Farben oben abgeleitet, damit sie lesbar bleiben. Um sie anzupassen, ändere die Farben
  oben.“; `filesHint` without the capitalised „Sie“ after a colon (R2's „Ein Design-Paket kann ein Admin für alle auf
  diesem Server installieren.“); `full` with the glossary formula „bereits die Höchstzahl von {count} Designs“;
  `startHint` „von jedem anderen Design entsteht eine neue Kopie“ (R2; the original stays); `apiError.themeContrast`
  „zu blass zum Lesen“ (R2, as `blocked`); `deleteHint` „Überall, wo du es verwendest, gilt stattdessen das
  Standarddesign von qinqin.“ (R2's „Überall, wo“, R1's „gilt stattdessen“).
- R1 only: `check.blocks` „Zu niedrig, Speichern nicht möglich“ (the comma kept, as `check.warns`); `accentsHint`
  „heben … hervor“ (the glossary keeps „markieren“ for reader marks); `token.panel` „Hintergrund“ („Nebentext auf
  Seite“ read like a page reference); `token.raised` „Nebenflächen“ („Text auf Abgehobene Flächen“ did not decline).
- R2 only: `started` „Ausgangsdesign: „{name}“.“ (the term of `startFrom`); `token.accentNamed` „Akzentfarbe {name}“
  (as the group and the hints).

## Off-site backups (2026-12-01, #233)

The 120 new keys of the off-site backups (109 `admin.offsite.*`, four audit actions, seven `apiError.*`) and the failure
mail (`mail.offsiteFailed.*`, server catalogue), read by two native-German teacher agents (R1, R2,
`claude -p --effort high`, no tools). Applied (builder's decisions):

- Agreed by both: `passphrase.set` (the date in brackets tied to the key, R1's form), `ownPassword` „Dein Passwort zum
  Speichern“ and `ownPasswordKey` „Dein Passwort zum Festlegen der Passphrase“, `target.title` „Ziel der Sicherungen“
  and `field.target`, `local.on` („abgelegt“, not „gehen in“), `secret.set` (one sentence: „Es“ did not fit
  „Schlüssel“), `secret.undecryptable` (R2's „Zugangsdaten … Gib sie erneut ein.“), `secret.keep` „Gespeicherte
  Zugangsdaten behalten“ (a noun, merging both), `keep` „Anzahl aufbewahrter Sicherungen“, `status.testFailed` (a full
  sentence), `status.off` „ausgeschaltet“, `runStarted` / `test.started` („wurde gestartet … sobald“, R2),
  `error.insufficientStorage` (Datenträger and Speicherplatz, as #310's glossary).
- One reviewer, applied: `actionError` „Das ist fehlgeschlagen. Versuch es noch einmal.“ (R1: „geklappt“ is spoken;
  the wording of #310), `field.endpoint` / `field.url` HTTPS in capitals (R1), `passphrase.warning` „wiederbeschaffen“,
  `restoreHelp` („Zum Wiederherstellen …“), `runs.manual` „manuell“ („von Hand“ is the handwriting term),
  `error.wrongPassphrase` (no calque of „öffnet“), `field.username` (R2).
- `keepHint` was rewritten in all three languages after the Japanese review (it read as "every older backup").
- The failure mail: both passed it as it is.
- Glossary: a section „Off-site backups (#233)“.

## Grammar topics (2026-12-01, #373)

The 73 new keys (`grammar.browse.topic`, `grammar.browse.allTopics`, `grammar.lesson.topics` and the 70 labels
`grammar.tag.*` of OpenJLPT's topic tags), read by two native-German teacher agents (R1, R2) with the screens described
and the glossary. Applied (builder's decisions):

- Agreed by both: `topic` „Satzthema (は)“ (not „Thema (は)“ next to the filter „Thema“), `emphasis` „Hervorhebung“
  („Betonung“ reads as stress or pitch accent), `degree` „Ausmaß“, `addition` „Hinzufügung“ („Ergänzung“ is the
  valency term), `limitation` „Einschränkung (nur)“, `tendency` „Tendenz“ (R1 nit, R2 should-fix).
- `range` (both: „Umfang“ is size): „Bereich“ instead of the proposed „Spanne (von … bis)“ — the tag also covers
  scope (〜に限らず, 〜を問わず, 〜の中で一番), not only spans.
- R1 only (nit): `recollection` „Erinnern“ („Erinnerung“ reads as a reminder; R2 agreed with a caveat).
- Not applied: `appearance` „Anschein (wirkt, sieht aus)“ (R1 nit, optional; R2: unambiguous); `demonstrative`
  „Demonstrativa“ (R2 nit; R1 accepted „Zeigewörter“).

## An address in use on another account (2026-12-01, #325)

The changed `apiError.emailTaken` ("That email address is already in use on another account. Use a different
address."; it now shows when the code for a new address is entered, and to administrators), read by two native-German
teacher agents (R1, R2) with both screens described and the glossary. Both: the draft is OK. Applied R1's polish:
„Diese E-Mail-Adresse wird bereits von einem anderen Konto verwendet. Gib eine andere Adresse ein.“ („bereits“ as in
the old string; „Gib … ein“ names the action in both forms, where R2 kept „Nimm“).

## Passkeys (2026-12-01, #156)

The 51 new keys of passkeys (`account.passkeys.*`, `account.mfa.statePasskey`, `auth.signIn.passkey*`,
`auth.mfa.*Passkey*`, `admin.*.passkeys`, `apiError.passkey*`, `apiError.confirmationInvalid`), read by two
native-German teacher agents (A, B) with `claude -p --effort high`. Applied (builder's decisions):

- Both agreed: „unterstützt keine Passkeys“ (the Chrome/Android/Windows wording); the admin hints as „Für Passkeys …
  Wende dich an einen Admin.“ (no sentence starting with „Bitte einen Admin“); `defaultName` „{browser} ({platform})“
  (no one preposition fits „auf dem iPhone“ / „unter Linux“); „den Passkey“ instead of „ihn“ in `removeConfirm`; the
  glossary limit pattern „bereits die Höchstzahl von 20 Passkeys erreicht“; `confirmFailed` with „ließ sich nicht“;
  never „nimm dein Passwort“ but „verwende dein Passwort“; one biometric trio „Fingerabdruck, Gesichtserkennung oder
  (Geräte-)PIN“, never bare „Gesicht“.
- One reviewer, taken: `adding` „Warten auf dein Gerät…“ (B: a status line, no imperative); `statePasskey` „per
  Passkey“ (A); `passkeyExpired` „von vorn“ (A); `passkeyInvalid` „angenommen“ (A); `passkeyExists` „Diesen Passkey
  hast du schon hinzugefügt.“ (A: one verb, hinzufügen); `passkeyRejected` as an instruction (B); `passkeyIntro`
  „verlangt dazu …“ (A).
- From the Japanese review: „On this device only“ was wrong when the list is read on another device; English is now
  „On one device only“, German „Nur auf einem Gerät“.
- Glossary proposal (not yet added): der Passkey / die Passkeys, synchronisiert, Passwortmanager, Gesichtserkennung.

## Watch out on grammar lessons (2026-12-01, #375)

The 5 new keys `grammar.watchOut.*` (the box on a grammar lesson with the learner's own journal corrections on the
point), read by two native-German teacher agents (A, B) with the screen described and the glossary. Applied (builder's
decisions):

- `title` (both): „Aufgepasst“ — „Vorsicht“ reads like a hazard sign.
- `intro` (A; B: OK either way): „… zu diesem Grammatikpunkt:“ — the glossary term, clearer than a bare „Punkt“.
- `fix` (both: „…, korrigiert zu …“ is a calque): „Du hast {quote} geschrieben, die Korrektur lautet {correction}“
  (B's wording; A's „richtig ist“ would vouch for the AI). B's product note applied in every language: no final full
  stop, because a correction may end in its own 。.
- `more` (both: „Und 1 weitere“ is poor; A: add the noun, B: a full sentence): „In deinem Tagebuch steht noch eine
  weitere Korrektur.“ / „… stehen noch # weitere Korrekturen.“
- `entry` (both OK): „{title}, {date}“.

## Password policy and bulk account actions (2026-12-02, #316)

The new keys `account.password.*` (the rule checklist), `apiError.weakPassword*`, `apiError.invalidSelection`,
`admin.security.passwords*`, `admin.bulk.*`, three audit lines, two `admin.users.select*` labels and the three
notification mails (`mail.passwordChangeRequired.*`, `mail.signedOut*`), read by two native-German teacher agents
(A, B) with the screens described and the glossary. Applied (builder's decisions):

- Both agreed: `weakPasswordCommon` „wird zu häufig verwendet“ (not „zu gängig“); the bulk audit lines without
  „viele“ (a selection can be two people): „hat von mehreren Personen auf einmal neue Passwörter verlangt“ / „hat
  mehrere Personen auf einmal abgemeldet“ (A's wording, B's „per Sammelaktion“ not taken); `passwordExpired` as a
  request, „wurde um ein neues Passwort gebeten“ (A); `everyone.text` „Bei einem Sicherheitsvorfall“; `tokenLine`
  without a sentence-initial „Sie“: „Diese Personen haben {tokens}.“ (B); `includesSelf` „Das schließt dich ein“ (B;
  „Du bist dabei“ sounds like „you're in“); `notify` „E-Mail an # Person(en) mit bestätigter Adresse senden“; `self`
  „falls andere es kennen könnten“ (B); `done` „{people} betroffen“ (people are not „geändert“; English changed to
  „affected“ to match).
- One reviewer, taken: `hint` „… sowie einem Sonderzeichen“ (B); `invalidSelection` „alle oder einzelne Personen“
  (A); `requireChangeHint` with a second „werden“ (A, repairs the zeugma).
- The rule texts use „! oder %“: „#“ cannot appear in a message outside a plural.

## Access token expiry (2026-12-01, #328)

Two new keys (`settings.tokens.expiringSoon`, `settings.tokens.renewSoon`) and one changed
(`settings.tokens.form.expiryRange`, now with `{max}`), read by two native-German teacher agents (R1, R2) with the
screen described and the glossary. Applied (builder's decisions):

- Agreed by both: `expiryRange` „Die Gültigkeitsdauer muss 1 bis {max} Tage betragen.“ (R1 should-fix, R2 nit:
  „Gültigkeit … betragen“ pairs a non-amount with *betragen*).
- Both OK: `expiringSoon` (Skript = program script here, not Schriften), `renewSoon` „Bald ersetzen“.
- Not applied: a plural on `{max}` for a one-day maximum (both nits, English too) — an administrator capping tokens
  at one day is not a realistic setting.

## Groups with group admins (2026-12-02, #313)

The 110 new keys (`groups.*`, `admin.groups.*`, the user list's groups dialog `admin.users.groups.*` and its action,
`admin.delete.preview.groups`, `settings.admin.groups`, `settings.account.groups.*`, `apiError.groupNameTaken`,
`apiError.groupLocked`, `apiError.lastGroupAdmin`), read by two native-German teacher agents (R1, R2, `claude -p
--effort high`, no tools) with the screens described and the glossary. Applied (builder's decisions):

- Agreed by both: „gesperrt“ alone reads as a banned account, so the lock is „Austritt gesperrt“ (tag), „Austritt
  sperren: Mitglieder können die Gruppe nicht selbst verlassen“ (box), and R2's „Diese Gruppe kannst du nicht selbst
  verlassen. Frag die Gruppen-Admins …“ (`groups.leave.locked`, `apiError.groupLocked`; plural, gender-neutral);
  `apiError.lastGroupAdmin` „Niemand außer dir ist Gruppen-Admin. Die Administration muss zuerst eine weitere Person
  dazu ernennen.“ (R2; the glossary avoids „der letzte …“); `newAccountsHint` without „Ihre“ after the colon (R1's
  form, naming „An“); `invites.intro` „Wer einen dieser Links hat, …“; `join.error` „Dieser Link oder Code lässt sich
  nicht verwenden.“ („Einladung“ stays for the invitation by username); `page.gone` „… oder du bist kein Mitglied.“;
  `apiError.groupNameTaken` „Es gibt schon eine Gruppe mit diesem Namen.“
- `groups.error.action`: both proposed „funktioniert“; applied the wording #233 settled on, „Das ist fehlgeschlagen.
  Versuch es noch einmal.“
- One reviewer, applied: the re-authentication prompts as „Bestätige mit deinem Passwort, dass …“ (R1),
  `lockedHint` „weiterhin“ (R1), the typed name in „…“ (R1), `join.hint` „Link oder Code bekommst du von den
  Gruppen-Admins.“ (R2), `add.user` „Person hinzufügen“ (R2), `admin.groups.intro` „die Lerndaten der Mitglieder“ (R2).
- Not applied: „der Gruppe „{name}““ around group names (R1, optional): it costs width on a phone.
- The English lock labels were sharpened to match („Leaving locked“, „Lock leaving: …“). The delete dialog's line was
  split into the plural part and `admin.groups.delete.keeps` (a plural must be the whole message), and
  `groups.members.withdrawn` was added for a withdrawn invitation.
- Glossary: a section „Groups (#313)“.

## Permissions per group (2026-12-02, #319)

The 31 new keys (`groups.permissions.*`, `apiError.permissionDenied`), read by two native-German teacher agents (R1,
R2, `claude -p --effort high`, no tools) with the screens described and the glossary. Applied (builder's decisions):

- Agreed by both: „Anzeigesprache“ for the interface language (`key.changeLanguage.label` „Anzeigesprache ändern“,
  `off.changeLanguage`, R2's „… kann hier nicht geändert werden“); „Tagebuch-Durchsichten“ in `key.aiOwnKey.hint`
  (the glossary's term for the AI review); `key.changeTheme.hint` „Hellen oder dunklen Modus, Designs und
  Akzentfarbe wählen. Lese- und Barrierefreiheitseinstellungen lassen sich immer ändern.“ („bleiben frei“ was
  unclear); `liftNamed` with the permission name in „…“ (it is an infinitive phrase); `admin.intro` without the
  genitive chain, „hat ein „Verbieten“ in einer davon Vorrang … Gruppen-Admins können Berechtigungen nur
  ausschalten.“; `defaults.heading` „Standardberechtigungen“.
- One reviewer, applied: „mitgeliefert“ for the built-in sources (R1, glossary); the closed compound „Serverstandard“
  in both options and the quote in `defaults.intro` (R1; R2 accepted the hyphen, the glossary closes such compounds).
- English follow-up: `liftNamed` quotes the name too („Turn “{name}” back on“).
- Glossary: a section „Permissions per group (#319)“.

## Optional common-password list and group bulk action (2026-12-02, #316 after the owner's decision)

Five keys (`admin.security.passwords.fixed`, `.commonOn`, `.commonOff`, `admin.bulk.group.open`,
`admin.bulk.dialog.titleGroup`), two reviewers (A, B). Both: `fixed` needs „Ziffer“ (not „Zahl“) and the username rule
in its own clause; B's wording taken („…; der Benutzername ist als Passwort nicht erlaubt.“). The rest OK from both.

## Registration approval (2026-12-02, #321)

## Sign-in services and linked accounts (2026-12-02, #337)

The 104 new keys (`auth.oidc.*`, `account.linked.*`, `admin.signin.*`, `settings.admin.signin`,
`admin.delete.preview.linkedAccounts` and 14 `apiError.*` codes), read by two native-German teacher agents (R1, R2,
`claude -p --effort high`, no tools) with the screens described and the glossary. „Anbieter“ stays the AI provider
and „Dienst“ the update service, so the sign-in providers are „Anmeldedienste“. Applied (builder's decisions):

- Agreed by both: `orSignUpWith` „Oder registriere dich mit einem anderen Konto:“; `shellHint` „funktioniert“ for the
  spoken „geht“; `admin.signin.trustOn` without the Sie-like „Ihre“ („Zwei-Faktor-Anmeldung des Dienstes zählt“);
  `secretHint` in German word order; the unambiguous „dieses Konto“ in `lastMethod`, `apiError.oidcNotLinked` and
  `apiError.providerAccountExists` (R2's wording each); `admin.signin.intro` (R2), `allowSignupHint` and
  `trustMfaHint` (R2's sentences, no double „nach“).
- One reviewer, applied: `unlinkOf` „Verknüpfung mit {provider} aufheben“ (R1, a screen reader label may be
  explicit), `providerDiscoveryFailed` „ließen sich nicht … abrufen. Prüf die URL …“ (R1), `deleteConfirm` „Es ist
  kein Konto damit verknüpft.“ (R2), `scopesHint` „angefordert“ (R2), `passwordNotSet` „eines“ (R2).

## Bulk password change and accounts without a password (2026-12-02, #337 × #316)

One new key, `admin.bulk.preview.passwordless`, read by two native-teacher agents (R1, R2, `claude -p --effort high`,
no tools). Both proposed a rewrite; applied as they agreed (German: both the same text, the passive „wird abgemeldet“
and „Anmeldung über einen Anmeldedienst“, since an account does not sign itself in; Japanese: 「該当するアカウント」 for
any count, and R2's 「ログイン用サービスを利用しています」 against the doubled ログイン).

## Study stages (2026-12-04, #354)

Seven new keys (`study.stage.none|new|learning|young|mature|mastered`, `stats.wordStateSummary.mastered`) and two
summary fragments for context, read by two native-German teacher agents (R1, R2, `claude -p --effort high`, no tools)
with the stage key described. Both: everything OK, Gefestigt and Beherrscht clearly apart. Applied: `study.stage.learning`
„In Lernphase“ (R1; R2 if there is room): a bare „Lernen“ reads as an action among the adjectives of the key. The
summary fragment was already „{count} in Lernphase“.

## Pitch accent (2026-12-04, #182)

Four new keys (`packs.type.pitch`, `packs.uninstall.pitch`, `sources.error.pitch`, `sources.pitch.title`), read by two
native-German teacher agents (R1, R2, `claude -p --effort high`, no tools) with the analogous character-origin strings.
Both found „Tonhöhenakzent“ the right term and the uninstall text fine. Applied: R2's `sources.error.pitch` „Die
Nachweise zum Tonhöhenakzent ließen sich nicht laden.“ (the genitive plural read as credits for single accents; „zum“
matches the heading). R1 had found the old wording OK.

## Component library: states, confirm sheet, stage names (2026-12-04, #355)

Seventeen new keys (`common.state.*`, `common.confirm.*`, `common.stage.*`, `common.mastery.label`,
`common.tags.more`), read by two native-German teacher agents (R1, R2, `claude -p --effort high`, no tools) with each
place described. Twelve OK by both. Applied:

- Agreed by both: menu paths with „unter“ (`confirm.noWay`, `state.off.text`); `state.off.text` with „das“, which
  fits after any feature title (an „es“ only after a neuter one); `mastery.label` „Zu {percent} Prozent beherrscht,
  {stage}“ (a noun stack read aloud otherwise); `state.noWorkspace.text` names the studied language, not a working
  one — R2's „Dafür brauchst du eine Sprache, die du lernst.“; `state.notFound.title` without „gibt es nicht mehr“
  (it contradicts „verschoben“) — R2's „Das ist nicht mehr da“.
- `confirm.noWay`: R2's sentence (one verb, „anlegen“ for both).
- `tags.more`: both warned that „1 weiterer Tag“ is read as „one more day“; the app says „Tags“ everywhere, so the
  neuter „# weiteres Tag / # weitere Tags“ (das Tag) keeps the term and loses the day.

## Water switches (2026-12-04, #357)

Five new keys (`settings.appearance.water.title`, `.koi.label`, `.koi.sub`, `.waterMotion.label`, `.waterMotion.sub`),
read by two native-German teacher agents (R1, R2, `claude -p --effort high`, no tools) with the place described. All
five OK by both: „Kois“ is the Duden plural (both), „Wellen“ is the everyday word for the ripples, and „still“ fits the
water. Kept as written; R1's „verlangt“ for „wünscht“ was offered only as a more neutral option.

## Email-change confirmation (2026-12-05, #378)

The 19 new keys `account.emailChange.*` (the pending-change box on the account screen and the public `/email-change`
link page) and the two mails to the old address (`mail.emailChangeConfirm.*`, `mail.emailRemoveConfirm.*`), read by
two native-German teacher agents (R1, R2, `claude -p --effort high`, no tools) with each place described, the related
`settings.account.email.*` and `mail.emailChanged` strings and the glossary. Applied (builder's decisions):

- Agreed by both: the notice titles without „wartet“ (a change does not wait in German), with the glossary's
  „… ausstehend“ as in „Freigabe ausstehend“; R2's parallel forms, which also make clear that {address} is the new
  one: `changeTitle` „Neue Adresse {address} – Bestätigung ausstehend“, `removeTitle` „Entfernen der Adresse –
  Bestätigung ausstehend“.
- Not applied (one reviewer each, improve): „Jemand anderes kennt es“ in `cancelledByLink` and the mails, and „in
  deinem Konto bei {site} angemeldet“ in both mails (R1); `confirmed` „wird erst wirksam, wenn …“ (R2); `intro`
  „– die Adresse, an die wir diesen Link geschickt haben“ for „– diese hier –“, since the page shows no address (R2;
  R1 proposed only „in einem qinqin-Konto“ there). Left for the owner's review.
- Both noted a source point: `done` („… wurde geändert“) and the link page's `cancel` („Änderung abbrechen“) are also
  shown for a removal, while the removal mail says „brich das Entfernen ab“. The English has the same mismatch; a
  removal variant would be „Die E-Mail-Adresse wurde entfernt.“ / „Entfernen abbrechen“.
- The rest OK from both, the mails included.

## The frame and navigation, the workspace order (2026-12-04, #356, #398)

Twenty-two new or changed keys (the five places `nav.study`, `nav.read`, `nav.dictionary`, `nav.progress`,
`nav.community`; the bell `nav.bell`, `nav.bell.new`; the workspace sheet `nav.workspaces.add`,
`nav.workspaces.current`; the offline note `pwa.offline.*`; the Study place `study.place.*`; the workspace order
`settings.workspaces.move*`, `settings.workspaces.moved`; `settings.navLayout.ruleFits`), read by two native-German
teacher agents (R1, R2, `claude -p --effort high`, no tools) with the frame described (five labels side by side on a
360 px phone). Fifteen OK by both. **Agent reviews only; no person has reviewed these strings.** Applied, all agreed
by both:

- `nav.bell.new`: „Benachrichtigungen, # neue“ (a bare „neu“ after the number sounds clipped read aloud).
- `settings.workspaces.moveUp`/`moveDown`: „verschieben“, the usual verb for reordering.
- `settings.navLayout.ruleFits`: „Alle deine Bereiche passen in die Leiste, daher werden sie alle angezeigt.“ (R2).
- `study.place.all`: „Alles Fällige lernen“ — „Alles lernen“ reads as „learn everything“; the button studies the due
  cards.
- `study.place.tools`: „Lernmöglichkeiten“ — „Bereich“ already names the places.
- `pwa.offline.unreachableSince`: both against the inverted word order; R2's „Gespeicherte Daten werden angezeigt
  (Stand: {time} Uhr).“, which cannot be read as „from 14:02 on“.

## The study session, the card menu, the session end, More ways to study (2026-12-05, #359)

Forty-eight new keys (the card menu `study.menu.*`; the session end `study.done.*`; More ways to study
`study.custom.*`; the answer choices' names `common.choice.right`/`wrong`; the grade split's name
`common.grade.count`), read by two native-German teacher agents (R1, R2, `claude -p --effort high`, no tools) with
the screens described (a bottom sheet of rows with sub lines on a 360 px phone; the end-of-session screen). Thirty-five
kept. **Agent reviews only; no person has reviewed these strings.** Applied:

- Both: `study.custom.title` „Weitere Lernmodi“, `study.custom.way` „Lernmodus“ („Lernweg“ sounds like a curriculum);
  `study.done.title` „Fürs Erste fertig“ („Fertig für jetzt“ is a calque); `study.done.hardOnes` „Schwierige Karten
  üben“; `study.menu.suspendSub` „Aussetzen; du findest sie im Stapel wieder“ (the glossary's „Stapel“).
- `study.done.trouble`: both against „Schwierig heute“; R2's „Schwierige Karten“ (R1: „Hier hakte es“), which matches
  the hard-ones link.
- `study.done.level`: „Level {level}, {percent} % bis Level {next}“ (R1; {next} is a bare number).
- `study.menu.entrySub` „Wörterbuchseite zu {word}“ (both; no article, like the other sub lines); `study.menu.edit`
  „Karte bearbeiten“ (R2); `study.menu.reportSub` „Fehler bei Audio, Bedeutung oder Lesung“ (R2: the source means the
  recording); `study.done.reshown` „nicht gewertet“ (R2).
- `study.done.gradeAgain`/`gradeHard`: „# Mal „Nochmal““ / „# Mal „Schwer““ — the bare „# Mal Nochmal“ reads as the adverb
  (R1, as polish; R2 proposed „# ×“); R1's quotes taken.

## The Dictionary, entries, characters and their stats (2026-12-05, #361, #399)
Fifty-four new keys (the Dictionary's tabs, tone choice, character strip, sections, built-with and "more ways" links
`search.*`; the entry's tags, "Kenne ich", parts tree and words `entry.known.*`, `entry.parts.*`, `entry.tags.label`,
`entry.wordsWith.*`; the character stats page `entry.stats.*`; sharing to all one's groups `notes.shared.allGroups`,
`notes.shared.sharedGroups`, `notes.shared.form.whoAllGroups`), read by two native-German teacher agents (R1, R2,
`claude -p --effort high`, no tools) with the screens described. **Agent reviews only; no person has reviewed these
strings.** Applied:
- Both: `entry.known.failed` „„Kenne ich“ konnte nicht gespeichert werden. Versuch es noch einmal.“ (passive, names
  the button); `entry.stats.memoryLabel` „nach # Wiederholungen“ (R1; R2 „in“) — „über #“ reads as „more than #“;
  `search.builtWithAll` „Alle {count} in der Bestandteilsuche“ (shorter on a phone); `search.moreWays` „Weitere
  Suchmöglichkeiten“; `entry.stats.firstSeen` „Erste Wiederholung“ (R1; R2 „Erstmals gelernt“), which pairs with
  „Nächste Wiederholung“.
- R1 only, taken: `entry.stats.emptyTitle` „Du hast {char} noch nicht geübt“ („gelernt“ sounds like mastered).
- R2 only, taken: `search.tabs.label` „Ergebnisse anzeigen“ (a bare „Anzeigen“ can be heard as the noun „ads“).
- Not applied: R1's „Lernstand“ for „Gedächtnis“ (optional). Both checked „Deck“ and „sie“ (Eselsbrücke) against the
  other strings: consistent.
- The rest OK from both.

## Pitch-accent lines (2026-12-05, #281)
Twelve new keys (the Visual aids switch `settings.aids.pitchAccent`, `settings.aids.pitchAccentNote`; the line's
screen-reader name, kinds, drop and credit `study.aids.pitch.*`), read by two native-German teacher agents (R1, R2,
`claude -p --effort high --tools ""`) with the screens described. **Agent reviews only; no person has reviewed these
strings.** Applied:
- Both: `settings.aids.pitchAccentNote` „… wo die Tonhöhe fällt …, auf der Antwortseite einer Karte …, sofern …“
  (Tonhöhe as in the names; „des Lesers“ reads as the person, so „im Nachschlage-Popup beim Lesen“, the app's
  „Lesen“ and „Nachschlage-“); `study.aids.pitch.noDrop` „fällt nicht“ („Abfall“ is also rubbish read aloud, and
  it parallels „fällt nach More {n}“).
- Not applied: R1's ordinal „fällt nach der {n}. More“ for `study.aids.pitch.dropAfter`: R2 keeps „nach More {n}“,
  which does not rely on a screen reader reading „2.“ as an ordinal.
- The rest OK from both (the kinds as capitalised nouns, the name, the credit, the title).

## Speaking cards, Say it and Keep my recordings (2026-12-05, #134, #136)

Fifty-five new keys (the speaking card `flashcards.speaking.*`, `study.cardType.speaking`, `study.session.kind.speaking`,
`study.setup.info.speaking`, `study.session.keys.speaking`; the recorder `study.speaking.*`; Slower and Say it on the
listening card `flashcards.listening.slower`, `flashcards.listening.sayIt`; Settings `settings.speaking.*`) and three
changed lists of the opt-in kinds (`flashcards.deck.optInHint`, `flashcards.settings.cardTypesHint`,
`study.types.intro`), read by two native-German teacher agents (R1, R2, `claude -p --effort high`, no tools) with the
screens described. **Agent reviews only; no person has reviewed these strings.** Applied:

- Both: the model pronunciation is „die Vorlage“, not „das Vorbild“ (a role model): `study.speaking.playModel`
  „Vorlage abspielen“, `legend.model`, `lines.both`, `noModel`, `study.session.keys.speaking` (glossary row added);
  Say it is „Nachsprechen“ (shadowing in German teaching); status lines without a dropped subject and with the
  glossary's unspaced ellipsis („Warten auf das Mikrofon…“, „Aufnahme läuft…“, „Deine Aufnahme wird ausgewertet…“);
  `problem.denied` „Der Mikrofonzugriff ist nicht erlaubt …“; `firstTry` „… vom {date} …“ (the date rule);
  `mic.prompt` „abgefragt“; `mic.denied` a capital after the colon; `mic.insecure` „Sichere Verbindung (https) nötig“.
- R1 only, taken: `advice.accent` „Hör noch einmal: Wo fällt die Tonhöhe?“.
- R2 only, taken: `settings.speaking.keep` „Aufnahmen aufbewahren“ (no „Meine“ in the du-voice), `keepSub` „So hörst
  du später deine Fortschritte. Nur auf diesem Gerät.“.
- The card type and task stay „Sprechen“ / „Sprechen-Karte“ (both). The rest OK from both.

## Settings, dictionary names and order, the workspace order (2026-12-05, #366, #397, #398)
Seventy new or changed keys (the Settings list and screen names `settings.screens.*`, `settings.list.*`; the reorder
buttons `common.sort.*`; the dictionary list, page and add screen `settings.dictionaryList.*`,
`settings.dictionary.*`, `settings.dictionaryAdd.*`; About `settings.about.*`; `settings.workspaces.hint`,
`settings.workspaces.delete`), read by two native-German teacher agents (R1, R2, `claude -p --effort high`, no tools)
with the screens described. **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `common.sort.moved` „auf Platz {position}“; `settings.about.data` „Herkunft der Wörterbuchdaten“;
  `settings.dictionary.earlier`/`later` „Nach vorn“/„Nach hinten“; `settings.dictionary.lookup` „Im Reader und beim
  Nachschlagen per Maus“; `settings.dictionary.packName` „Originalname: …“; `settings.dictionary.saveFailed` (names the
  change); `settings.dictionaryAdd.chooseSub`, `formats` „Unterstützte Formate“, `note` („angerechnet“);
  `settings.dictionaryList.label` „Reihenfolge deiner Wörterbücher“; `settings.screens.sound` „Audio und
  Sprachausgabe“.
- R1 taken: `settings.dictionary.who` „Wer es nutzen kann“ (and `dictionaryAdd.details` with it), `useSub`,
  `dictionaryList.hint`, `dictionaryList.off` „Aus“, `settings.workspaces.hint` „im Arbeitsbereichsmenü“.
- R2 taken: `settings.dictionary.positionSub` „Kleinere Zahlen kommen zuerst“ (shorter), `removeText` „… bleiben
  erhalten“.
- Not applied: R2's „Verfügbarkeit“ (R1's wording says it plainly). The rest OK from both.

## Server admin (2026-12-05, #367)
144 new or changed keys (the admin home `admin.home.*`, the section names `admin.section.*`, one account
`admin.user.*`, the accounts list `admin.users.*`, the activity log `admin.audit.*`, `admin.groups.confirm.remove`,
`admin.security.openLog`), read by two native-German teacher agents (R1, R2, `claude -p --effort high`, no tools)
with the source, the notes and the house style. **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: „entfernen“ for taking someone out of a group (`admin.groups.confirm.remove`, `admin.user.removeGroup.*`;
  „nehmen“ is colloquial) and `removeGroup.text` „Die Person verliert den Zugriff auf alles, was die Gruppe … teilt“
  (the old text read as if the shared things vanished for everyone); `admin.home.group.people` „Personen“;
  `admin.user.delete.title` „alle zugehörigen Daten“ (scope); „Konto entsperren“ for enable and „entsperrst“ in the
  disable lines („freigeben“ collides with approving sign-ups); `admin.user.madeAdmin` „ist jetzt Server-Admin“;
  `admin.user.new.adminSub` „Du musst bestätigen, dass du es bist“; `admin.user.removeAdmin.text`,
  `removePicture.text` with the person as subject; „Link für neues Passwort“ in `resetLink` and `revokeLink`
  („Zurücksetzen“ alone collides with the two-step reset; „ungültig machen“ says what revoking does);
  `admin.user.signOut.text` „Alle Geräte werden abgemeldet …“ (devices do not stop working); `admin.home.badge.health`
  „# auffällige Prüfung(en)“ (R1; it is a count, not an imperative); `admin.audit.older`, `emptyFilter`,
  `resetLink.shown` with „anzeigen“; `admin.users.noMatch` „Keine passenden Konten.“
- R1 only, taken: `admin.user.newPassword.sub` „Sofort abgemeldet; neues Passwort bei der nächsten Anmeldung“;
  `resetLink.text` „Wer den Link hat, …“.
- R2 only, taken: `resetMfa.sub` „Authenticator-App“; `admin.users.create.generate` „Neu erzeugen“ (it makes a new
  temporary password).
- `admin.audit.readOnly` gained „Wird 180 Tage aufbewahrt.“ after the reviews (the server's retention); not re-read.
- The rest OK from both.

## Getting started, Setup and the Android first run (2026-12-05, #368, #405)
102 new or changed keys (sign-in, the second step and the emailed code `auth.signIn.*`, `auth.mfa.*`,
`auth.emailLogin.*`; reset `auth.reset.*`; two-step setup `account.setup.scanStep*`, `account.recovery.title`; the eye
button `common.password.show`; Setup `app.setup.*`; the first workspace `app.workspaces.*`; the Android first-run
screen `app.firstRun.*`, which the APK now takes from this catalogue), read by two native-German teacher agents (R1,
R2, `claude -p --effort high`, no tools) with the screens described. **Agent reviews only; no person has reviewed
these strings.** Applied:
- Both: `auth.signIn.emailCodeLink`/`auth.mfa.useEmail` „Code per E-Mail senden“ (an action takes the infinitive);
  `auth.reset.linkGone` „Dieser Link ist nicht mehr gültig“; `account.setup.scanStep2` „Scannen nicht möglich? Gib
  diesen Schlüssel ein:“; `account.recovery.title` „Bewahre diese Codes gut auf“ („sichern“ is the backup verb);
  `app.setup.failed` and `app.firstRun.errorTitle` „Das ist fehlgeschlagen“ (the glossary's fallback); `app.setup.finish`
  „Lernen starten“ (R1; R2 „Mit dem Lernen beginnen“); `app.setup.languages.sub` „Wähle …“;
  `app.setup.languages.appLanguage` „Anzeigesprache“ (glossary); `app.setup.start.someSub` „Wähle deine Stufe“;
  `app.setup.start.checkSub` „Kurzer Einstufungstest nach der Einrichtung“; `app.setup.goal.sub` „durchhältst …
  aufgibst“; `app.setup.goal.steady` „Normal“; `app.setup.goal.remindAt` „… {time} Uhr“; `app.setup.goal.remindSub`
  „Mitteilung“ (glossary); `app.workspaces.emptyText`; `app.firstRun.intro`/`whatServerText` (the agreement of „du …
  betreibt“); `app.firstRun.checking` without the space before „…“; HTTPS in capitals; `app.firstRun.retry` „Noch einmal
  versuchen“; `app.firstRun.saved.notQinqin` with „etwa“; `app.firstRun.failure.redirect` „leitet zu {target} weiter“.
- R1 only, taken: `auth.mfa.otherWays` „Weitere Möglichkeiten“; `app.setup.start.new` „Ohne Vorkenntnisse“ and
  `newSub` „Ganz am Anfang beginnen“; `app.setup.start.knownNote` „bis einschließlich“ (the English now says „up to and
  including“ too); `app.setup.features.reader`; `app.workspaces.emptyTitle` „Dein erster Arbeitsbereich“ (shorter);
  `app.firstRun.failure.notQinqin`; `app.firstRun.compat.shellOutdated`.
- R2 only, taken: `auth.reset.sendNew` „Neuen Link anfordern“ (the English is now „Request a new link“: the button opens
  the form); `account.setup.scanStep1`/`scanStep3`; `app.setup.features.note` „eingeschaltet“;
  `app.firstRun.compat.serverOutdated`/`missing`.
- Source changes from both: the Practice line is generic now („Kurze Übungen zu kniffligen Punkten“: tone pairs are
  Chinese only); the certificate help names the phone's security settings instead of a menu path that differs by
  vendor; no full stop after `{address}`/`{features}`.

## Progress: the place, the overview, the character map and the forecast (2026-12-05, #363)
Sixty-four keys (the view tabs and the place `stats.tabs.forecast`, `stats.tabsLabel`, `stats.backToProgress`,
`stats.week.title`; the overview `stats.overview.*`; the map's head, groups and Change sheet `stats.map.head`,
`stats.map.change`, `stats.map.groupDown`, `stats.map.showAll`, `stats.map.showFewer`, `stats.map.noneTitle`,
`stats.map.sheet.*`; the forecast's numbers, key, areas, what-if and exam row `stats.forecast.*`;
`widgets.forecast.open`), read by two native-German teacher agents (R1, R2, `claude -p --effort high`, no tools) with
the screens described. **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: „Lernkarten“ (the glossary term) for the flashcards area and `stats.forecast.offTitle`; the donut's link
  „… Zeichenübersicht öffnen“ („Zur Übersicht“ clashed with the Overview tab); `stats.forecast.busiest` „Spitzentag“
  („Meiste“ has no noun); `stats.forecast.whatIf.waiting` as a du-sentence („In # Tagen hast du alle begonnen“);
  `stats.map.sheet.outsideOff` with a capital after the colon (R1's wording); `stats.forecast.plan.onTrackJust`
  „gerade noch rechtzeitig“.
- R1 only, taken: `stats.map.showAll` / `showFewer` with „anzeigen“; `stats.map.sheet.label` „Zeichenübersicht“.
- R2 only, taken: „Auf Kurs“ for `stats.forecast.plan.onTrack` and `onTrackJust` („Im Plan“ collides with Lernplan).
- `stats.map.head` „{set} · {down} von {total} sicher“: both OK („sicher“ covers Gefestigt and Gemeistert).

## Read and Journal, part 2, and the browser add-on (2026-12-05, #362 part 2)
Seventeen keys (the photo's Read with `journal.photo.engineAi`/`engineOffline`; journal settings
`journal.settings.corrections`/`aiRow`; the talk's length `journal.talk.count`; the add-on's first run and its four
problems `reader.addon.options.setup.*`, `reader.addon.options.trouble.*`; the panel's `reader.addon.popup.open` and
`signedIn`; read aloud `reader.aloud.position`; the reader's `reader.display.knownScore` and `reader.words.list`), read
by two native-German teacher agents (R1, R2, `claude -p --effort high`, no tools) with each key's context. **Agent
reviews only; no person has reviewed these strings.** Both approved every key. Applied: `reader.display.knownScore`
„Bekannt ab Gedächtniswert“ (both: the app's own noun for the memory score, as in `reader.display.hideReadings`).

## Progress: goals, the goal sheet, your plan, your week and milestones (2026-12-05, #363 part 2)
Seventy keys (`stats.tabs.goals`, `settings.goal.moved`, `goals.sheet.*`, `goals.page.*`, `study.plan.headTitle`,
`study.plan.noneTitle`, `study.plan.unavailableTitle`, `study.plan.headSub`, `study.plan.shareLabel`, `study.plan.takes`,
`study.plan.row.*`, `study.plan.thisWeek`, `study.plan.day.*`, `weekly.page.headline`, `headlineDays`, `byDay`,
`compared`, `comparedBefore`, `value`, `reached`, `reachedPast`, `milestones.page.*`, `milestones.next.*`,
`stats.overview.monthLink`), read by two native-German teacher agents (R1, R2, `claude -p --effort high`, no tools)
with the screens described. **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `goals.page.done` „Geschafft“ (as in `doneLeft`); `goals.page.daysLeft` with a capital „Noch“ (it starts a line);
  `goals.page.openPlan` „Lernplan öffnen“; `study.plan.unavailableTitle` „Prüfungsziel …“ („Ziel“ is the daily goal);
  `study.plan.takes` „Was dafür nötig ist“; `weekly.page.byDay` „Aktivität pro Tag“; `weekly.page.reachedPast` with a
  preposition (R2's „In der Woche vom {range} erreicht“).
- R1 only, taken: `goals.sheet.countLabel` „Was gezählt wird“; `goals.page.newerTitle` „In einer neueren Version
  festgelegt“; `study.plan.headSub` „… des Wegs“ (started, not finished).
- R2 only, taken: `goals.page.othersCount` „{n} von max. {max}“; `study.plan.shareLabel` „Begonnener Anteil am
  Prüfungsziel“; `milestones.page.noWorkspace` „… um die Meilensteine zu sehen“.

## Dictionary leftovers: the lookup history, the draw page, the map's way to the stats (2026-12-05, #361b)
Seventeen keys (the lookup history's tabs, empty states, selection and deck sheet `lookups.when.*`,
`lookups.emptyTitle`, `lookups.emptyText`, `lookups.open`, `lookups.selectOften`, `lookups.addTo`, `lookups.forget`,
`lookups.selection`, `lookups.deckSheet.*`; `search.backToDictionary`; `stats.map.tapAgainStats`), read by two
native-German teacher agents (R1, R2, `claude -p --effort high`, no tools) with the screens described. **Agent
reviews only; no person has reviewed these strings.** Applied:
- Both: `lookups.when.label` „Zeitraum“ (a noun names the tab group); `lookups.emptyText` with „markiere es – oder
  öffne …“; `lookups.selectOften` with a noun after the number (R2's „# oft nachgeschlagene Wörter auswählen“, which
  keeps `#` in both forms); `lookups.forget` not „Vergessen“ (reads like the review answer „vergessen“) — both proposed
  „Aus Verlauf entfernen“, taken in its short form „Entfernen“ (R2's fallback) so the pair fits a 360 px phone.
- `lookups.addTo`: R1 asked for the noun after the number; taken in R1's short form „# Wörter hinzufügen“ (the sheet's
  title names the deck).
- R1 only, taken: `lookups.deckSheet.add` „Zu „{deck}“ hinzufügen“; `stats.map.tapAgainStats` „Tippe noch einmal für die
  Statistik dieses Zeichens.“

## Settings, part 2: the account's screens, Easier reading, time off, scheduling, adding a dictionary (2026-12-05, #366)
Sixty-seven keys (the new screens `settings.screens.*`, the Account rows `settings.account.rows.*`, the devices list
`settings.account.sessions.*`, the password switch, two-step sign-in `account.mfa.*`, `settings.tokens.yours`, Your files
`settings.account.storage.uses`, Back up, Appearance `layout`/`more`, `settings.navLayout.onPhone`, Scheduling
`settings.scheduling.*`, Time off `settings.vacation.dates`, Add a dictionary `settings.dictionaryAdd.*`), read by two
native-German teacher agents (R1, R2, `claude -p --effort high`, no tools) with the screens described. **Agent reviews
only; no person has reviewed these strings.** Applied:
- Both: `account.mfa.codesLeft` „Verbleibende Codes“; `account.mfa.recoveryNote` split so the codes do not read as
  working only after a lost phone (R2's wording; the English is now two sentences too); `settings.account.password.signOutOthers`
  „Auf anderen Geräten abmelden“ (no first person); `settings.account.storage.uses` with an object (R2 „Was Speicherplatz
  belegt“); `settings.dictionaryAdd.packSub` „In einem … – installiert von der Serveradministration“ (R2); the FSRS hint
  without „entspricht deinem Gedächtnis“; `settings.scheduling.fsrsOpen` „Parametersätze“ („Sätze“ reads as sentences).
- R2 only, taken: `settings.account.sessions.title` „Angemeldete Geräte“; `settings.account.sessions.logoutOthers` „Auf allen
  anderen Geräten abmelden“.

## How strict and Say it outside a card (2026-12-05, #136 part 2)
Seven new keys (`settings.speaking.strict.*`: How strict, its guide line and the three levels;
`study.speaking.privacy.practice`, `study.speaking.noModelPractice` for Say it on the entry page, the vocab answer, the
reader selection and grammar examples), read by two native-German teacher agents (R1, R2, `claude -p --effort high`,
no tools) with the screens described. **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `privacy.practice` „… und wird beim Schließen gelöscht.“ („das hier schließt“ is vague, „ist weg“ too casual
  for a privacy line; „beim Schließen“ fits all four places); `strict.sub` without „musst du“ (it sounds like a duty).
- R1 taken for `strict.sub`: „Die Bewertung liegt bei dir.“ (R2's „Du bewertest dich selbst“ reads as grading
  yourself as a person).
- R2 taken: `noModelPractice` „Lies es einfach laut vor.“ (the learner reads silently; works for a word and a sentence).
- Locker · Normal · Streng and „Wie streng“: OK from both.
- Second round (the same day): three advice lines for Say it outside a card, which has no grade
  (`study.speaking.advice.practiceBefore`, `practiceCompare`, `practiceSelf`: the card's lines without "grade
  yourself"), read by two more reviewer runs (R1, R2): all three OK from both, as drafted.

## Community, part 2: groups, challenges, classes, safety sheets, banners (2026-12-05, #364 and #365)
161 keys (the group page and its tools `groups.page.*`, `groups.admin.*`, `groups.manage.*`, `groups.sub.*`,
`groups.members.*`, `groups.invites.*`, `groups.join.*`, `groups.new.*`; challenges `challenges.card.*`,
`challenges.create.*`, `challenges.page.*`, `challenges.tab.*`, `challenges.list.*`; classes `groups.class.*`; the safety
sheets `safety.*`; friends' sharing and shared goal `friends.*`; Community `community.*`; the profile's Shared part
`profile.*`; the banner queue `banners.*`; corrections tabs `entry.corrections.tab.*`; `announcements.now/earlier`;
`settings.reminders.people.challenges`), read by two native-German teacher agents (R1, R2, `claude -p --effort high`)
- Both: `community.lately` „Kürzlich“; `friends.goal.sent` „Vorschlag an {names} gesendet.“; `friends.goal.sheetTitle`
  without the article; `friends.off` „… lassen keine Freundschaften zu“; `groups.activity.short`; `groups.admin.feedSub`
  „Was Mitglieder geteilt haben“; `groups.admin.needs` „Wartet auf dich“; `groups.admin.permissionsSub` „Strenger als die
  Servervorgaben“; `groups.class.page.students` „Lernende“ (like „Lehrkräfte“); `groups.feed.tab.feed` „Meilensteine“
  („Verlauf“ means history elsewhere); `groups.join.how` „gib den Code ein“; „entfernen“ for removing a member
  (`groups.members.removeTitle`, `groups.manage.canLeaveSub`); `groups.members.removeText` without „Sie“;
  `profile.note.otherShared` „dieser Person“; `profile.sharedItems.rating` „★ {average} ({count})“;
  `safety.person.more` „Weitere Aktionen für {name}“; `challenges.create.placeholder`; `challenges.list.how` „legt … fest“
  (R2's order); `challenges.page.deleteText` „der Fortschritt geht verloren“; `groups.class.mine.privacy` (R2's wording).
- R1 only, taken: `groups.invite.noThanks` „Nein, danke“; `groups.page.tab.now` „Aktuell“.
- R2 only, taken: `announcements.earlier` „Ältere“; `challenges.create.length` „Dauer“; `groups.class.assign.dueNone`
  „Kein Datum“; `groups.class.page.deleteTitle` „Aufgabe „{title}“ zurückziehen?“; `groups.class.page.deleteText`;
  `groups.new.next` as two sentences.

## Health: the proxy's post-quantum key exchange (2026-12-06, #449)
13 keys (`admin.health.f.settings.postQuantum.*`, `admin.health.pqReason.*`, `admin.health.readGuide`), read by two
native-German teacher agents (R1, R2, `claude -p --effort high`, no tools) with the page and the sentence the reasons
are inserted into described. **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `oldTls` „…, das keinen Post-Quanten-Schlüsselaustausch unterstützt“ („kennt“ too colloquial); the capitals of
  the reasons after the colon are right; `readGuide` „Anleitung lesen (auf Englisch)“ (both offered it as optional; the
  wiki page is English).
- R2 only, taken: „Reverse-Proxy“ with a hyphen (the catalogue's existing „Reverse-Proxys“); `pqReason.dns` „Der
  Hostname …“; `pqReason.blocked` „Die Adresse darf nicht für ausgehende Verbindungen verwendet werden“ (R1's „gesperrt“
  not taken: it reads as a ban of the address itself).
- The rest OK from both, as drafted.
- Second round (the same day, after the coordinator's ruling that the check never connects to a private address):
  `admin.health.f.settings.postQuantum.privateAddress`, read by two more reviewer runs (R1, R2): OK from both, as drafted.

## Courses: listening without a voice (2026-12-08, #488)
1 key (`courses.roadmap.listeningHidden`, the one quiet line under the course path when listening lessons are left out
for want of a voice, followed by a link to „Audio und Sprachausgabe“), read by two native-German teacher agents (R1,
R2, `claude -p --effort high`, no tools). **Agent reviews only; no person has reviewed this string.** Applied:
- Both: a dash instead of the colon (the colon made it a list).
- R1 taken: „sobald eine Stimme für diese Sprache verfügbar ist – auf diesem Gerät oder als KI-Stimme“ („Stimme“ no
  longer three times; „KI-Stimme“ as the catalogue names it).
- Removed with the empty lesson screen: `courses.player.noVoice`, `courses.player.noWords` (retired).

## Study cards: the re-show count and the tone button (2026-12-08, #486)
No new key, so no reviewer run. Removed from every catalogue: `study.session.progressRepeat` („{position} / {total},
{count} zu wiederholen“): a card that comes back now adds one to the total and the top bar shows `study.session.count`
alone. The tone card's new button on each pad and the group of five tones it opens take their names from the existing
`flashcards.tone.toneForN` („Ton für Silbe {n}“) and `flashcards.tone.toneFor`; `flashcards.tone.prompt` („nutze die
Schaltflächen“) still fits, the five tones are buttons behind that one.

## Grammar list: the check for a lesson done (2026-12-08, #491)
1 key (`grammar.browse.lessonDone`, the accessible name of the check at the end of a grammar row), read by two native-German
teacher agents (R1, R2, `claude -p --effort high`, no tools) with the row and how a screen reader reads it described.
**Agent reviews only; no person has reviewed this string.** Applied:
- Both: „Fertig“ instead of the draft „Erledigt“ (the course pages already say „Fertig“ for a finished lesson;
  „Erledigt“ reads as a ticked-off to-do item).

## The app's error page (2026-12-08, #490)
3 keys (`common.errorPage.title`, `.text`, `.reload`), read by two native-German teacher agents (R1, R2, `claude -p
--effort high`, no tools) with the page described (inside the app, a program error, one Reload button, Home as a link
in the line). **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `text` „… oder geh zurück zum <link>Start</link>.“ („zu Start“ clipped; the link keeps `nav.home`'s „Start“).
- R1 only, taken: `text` „Lade die Seite neu …“ (R2 kept „sie“; „die Seite“ needs no look back at the heading).
- `title` and `reload` OK from both, as drafted.

## Level deck: all of it in the decks (2026-12-08)
1 key (`flashcards.system.allAdded`, the quiet line under the buttons of a level deck once every word or character of
the level is in the learner's decks), read by two native-German teacher agents (R1, R2, `claude -p --effort high`, no
tools) with the page and its buttons („Zu meinen Decks hinzufügen“, „Diese Stufe lernen“) described. **Agent reviews
only; no person has reviewed this string.** Applied:
- OK from both, as drafted: „Alles aus dieser Stufe ist schon in deinen Decks.“ („Stufe“ as in „Diese Stufe lernen“;
  „schon“ fits the du tone).

## Editing the home page in place (2026-12-08, #493)
12 keys (`app.home.edit.*`: the edit mode's heading, hint, Add/Remove buttons, the hidden-widgets panel, the undo line
and the empty state with its link), read by two native-German teacher agents (R1, R2, `claude -p --effort high`, no
tools) with the edit mode, the panel and the undo strip described. **Agent reviews only; no person has reviewed these
strings.** Applied:
- Both: `allShown` „Alle Widgets sind schon auf der Startseite.“; `emptyLink` „<link>Bearbeite die Startseite</link>, um
  Widgets hinzuzufügen.“ (the infinitive link before „um … zu“ read clipped).
- R2 only, taken: `restored` „{widget} wieder zur Startseite hinzugefügt.“ (no verb agreement with plural widget names).
- The rest OK from both, as drafted.
- Removed with Settings → Startseite und Navigation: `app.home.chooseWidgets`, `settings.home.{hiddenHere, hint, ifAdded,
  layout.*Description, loadFailed, loading, noWidgets, notFor, on, preview, previewEmpty, previewHint,
  previewHintLanguage, title}`, `settings.screens.layout` (retired).
- Second round (the same day, after a code review: edit mode reads the layout again before changes build on it):
  `app.home.edit.loading`, `app.home.edit.loadFailed`, read by two more reviewer runs (R1, R2). `loading` OK from both,
  as drafted. Both: `loadFailed` „… ließ sich nicht laden ({reason}). Du kannst es erst ändern, wenn es geladen ist.“
  (the draft's „Deshalb kannst du es noch nicht ändern“ read stiff; the new line leads into „Wiederholen“).

## Natural voice and fetched packs: error texts (2026-12-09, drafts, not yet reviewed)
9 keys (`apiError.fetchBusy`, `apiError.packFetchDisabled`, `apiError.packFetchFailed`, `apiError.speechUnavailable`,
`apiError.speechNoReading`, `apiError.speechTooLong`, `apiError.speechBusy`, `apiError.speechFailed`,
`apiError.speechClipGone`), added with the speech contract (`docs/contracts/speech/`, contract 164) so every catalogue
code has a text. **Drafts only: no reviewer run and no person yet.** They get their reviewer run together with the
natural-voice settings strings (task D2 of `docs/superpowers/plans/2026-12-09-kokoro-speech-pack.md`); „natürliche
Stimme“ is a working term until then. `speechClipGone` and `speechFailed` say „Audio“, never „Aufnahme“: in Say it
„Deine Aufnahme“ is the learner's own recording (2026-12-09).

## Natural voice: the speech pack type in the pack list (2026-12-09, drafts, not yet reviewed)
2 keys (`packs.type.speech` „Natürliche Stimme“, `packs.uninstall.speech`), added with the pack type `speech` (task C1
of `docs/superpowers/plans/2026-12-09-kokoro-speech-pack.md`). **Drafts only: no reviewer run and no person yet.** They
get their reviewer run with the natural-voice strings of task D2. „Zur Installation verfügbar“ stands for the admin list
"Available to install" (task D3), whose German name is not settled yet; the two must match.

## Natural voice: the voice choice in Settings → Audio (2026-12-09, drafts, not yet reviewed)
12 keys (`settings.audio.natural.*`: `title` „Natürliche Stimme (vom Server)“, `female` „Weiblich“, `male`
„Männlich“, `off` „Nur Gerätestimme“, `needsServer`, `offlineNow`, `unavailableNow`, `sample` „Hörprobe abspielen“,
`playing`, `sampleFailed`, `credit`, `sources`), added with the voice choice (task D2 of
`docs/superpowers/plans/2026-12-09-kokoro-speech-pack.md`). **Drafts only: no reviewer run and no person yet.** The
reviewer run takes them together with the error texts and the pack-type strings above. „Gerätestimme“ and „die
Stimme deines Geräts“ follow `settings.audio.deviceVoice`; `playing` repeats `settings.audio.ai.playing`;
`sampleFailed` follows `settings.audio.ai.sampleFailed`. „Lizenz laut Angabe“ keeps the rule that a licence is only
ever shown as stated.

## Natural voice: Available to install and Server admin → Speech (2026-12-09, drafts, not yet reviewed)
54 keys, added with task D3 of `docs/superpowers/plans/2026-12-09-kokoro-speech-pack.md`: `packs.available.*` (the
list „Zur Installation verfügbar“ in Server admin → Pakete, with the licence check, the download progress and its
error texts), `packs.list.filesMissing`, `admin.home.tile.speech` „Sprachsynthese“ and `admin.speech.*` (the page with
the switch „Natürliche Stimme anbieten“, the engine, `QINQIN_SECRET`, each language's state, the memory, CPU and
cache notes and „Cache leeren“). **Drafts only: no reviewer run and no person yet.** The reviewer run takes them
together with the D2 strings and the error texts above. Open: whether the tile should read „Sprachsynthese“ or
„Natürliche Stimme“ like the page's heading; „Engine“ and „Clip-Cache“ are kept as admin terms; the state parts of a
language (`admin.speech.lang.*`) are joined with „ · “, so they start lower case after the first. `packs.list.filesMissing`
quotes `packs.available.title`; the two must match.

## Natural voice: the Sources page section (2026-12-10, drafts, not yet reviewed)
14 keys, added with task F1 of `docs/superpowers/plans/2026-12-09-kokoro-speech-pack.md`: `sources.speech.*` (the
section „Natürliche Stimme“ at `/sources#sources-speech`: `title`, `lede`, `none`, `signedOut`, `engine.title`
„Modelle, Aufbereitung und Engine“ and the eight credit notices `credit.*` for Kokoro-82M, misaki, PaddleSpeech,
cutlet, jpreprocess, naist-jdic, ONNX Runtime and ort) and `sources.error.speech`. **Drafts only: no reviewer run and
no person yet.** The reviewer run takes them together with the other natural-voice strings above. „Aufbereitung“
stands for the speech front ends (text → Laute); „Engine“ follows `admin.speech.*`; „die Administration“ follows the
existing „Frag die Administration deines Servers“. Dataset names, licences and links in `credit.kokoro` and
`credit.onnxRuntime` stay exactly as in English.

## Say it: the sound waves side by side (2026-12-08, #492)
17 keys (`study.speaking.slide.*`: the button under the pitch lines, the two tabs, the track labels, the slider's name
and value texts, Align and Play both, the announcement after Align), read by two native-German teacher agents (R1, R2,
`claude -p --effort high`, no tools) with the view described (model on top, the learner's take below and draggable,
the existing „Vorlage abspielen“, „Deine Aufnahme abspielen“ beside the new buttons). **Agent reviews only; no person
has reviewed these strings.** Applied:
- Both: `group` „Vorlage und deine Aufnahme im Vergleich“ (the tracks are stacked, „nebeneinander“ means left and
  right); `overlay` „Tonhöhen übereinander“ (plural, two lines); `hint` „Zieh deine Aufnahme nach links oder rechts …“
  („zur Seite ziehen“ reads as pushing it out of the way); `even` „Gleichzeitig mit der Vorlage“ („Beginnt mit der
  Vorlage“ is ambiguous); `aligned` „Bestmöglich ausgerichtet: {position}“ (the draft was stiff, with the wrong
  preposition).
- R2 only, taken: `open` „Schallwellen vergleichen“ and `modelWave` „Schallwelle der Vorlage“ (the standard word; R1
  kept „Klangwelle“); `playBoth` „Beide zusammen abspielen“ (plain „Beide abspielen“ could mean one after the other;
  the Japanese reviewers said the same, and English became „Play both together“); `later`/`earlier` with „Sekunden“
  instead of „s“ (a screen reader may read „s“ as a letter; English now says „seconds“ too).
- Not taken: R1's lower-case after the colon in `aligned` (the line is only announced, never shown).
- `view`, `waves`, `pitch`, `model`, `take`, `position`, `align` OK from both, as drafted.

## Say it: two voice-message waves instead of the pitch chart (2026-12-09, #492 rework)
After the owner tried #519: the take and the model are now drawn as rounded bars (a messenger's voice message), one
labelled row each or both on one row, with Play buttons under them; the pitch lines became a switch. **Drafted with
the change; not reviewed yet (no agent or person).** Changed or new:
- `take` „Deine Aufnahme“ → „Du“ (the row label beside „Vorlage“, as the old pitch legend „du“; capitalised at the start
  of a row).
- `overlay` „Tonhöhen übereinander“ → „Übereinander“ (a switch: both waves on one row); `pitch` „Tonhöhenlinien“ →
  „Tonhöhe zeigen“ (a switch, off by default).
- `playBoth` „Beide zusammen abspielen“ → „Beide zusammen“, in a group labelled `play` „Abspielen“ with `playModel`
  „Vorlage“ and `playTake` „Deine Aufnahme“ (new; distinct from the round „Vorlage abspielen“ and „Deine Aufnahme
  abspielen“ above).
- New: `takeWave` „Schallwelle deiner Aufnahme“; `duration` „{seconds} s“ (shown) and `durationLong` „{seconds}
  Sekunden“ (read out); `needsClip` „Zum Vergleichen der Wellen braucht es eine aufgenommene Vorlage. Die Stimme, die
  hier vorliest, lässt sich nicht als Welle zeigen.“; `unreadable` „Die Aufnahme des Worts ließ sich nicht lesen,
  deshalb siehst du nur deine Welle.“
- `advice.compare` / `advice.practiceCompare`: „Linien“ → „Wellen“.
- Removed: `slide.open`, `slide.view`, `slide.waves`, `lines.both`, `lines.yours`, `legend.model`, `legend.you` (the
  collapsed button, the tabs and the pitch chart are gone).

## Say it: the model's wave from a voice (2026-12-09, #519)
Without a recording the voice that reads the word out is now the model's wave too (the AI voice's clip, or the device
voice spoken into a file in the Android app), and its row label says which voice. **Drafted with the change; not
reviewed yet (no agent or person).** New:
- `slide.modelAi` „Vorlage · KI-Stimme“ (as `common.audio.aiVoice`); `slide.modelDevice` „Vorlage · Gerätestimme“
  (shorter than `common.audio.deviceVoice` „Stimme des Geräts“: a row label beside the length, and in Overlay beside
  „Du“ on one line). The middle dot as in the credit line („Urheber · Lizenz“).
- `needsClip` unchanged: it now shows only for the browser's device voice, which still cannot be captured.

## Natural voice: Say it and the play buttons (2026-12-10, drafts, not yet reviewed)
3 keys, added with tasks E1 and E3 of `docs/superpowers/plans/2026-12-09-kokoro-speech-pack.md`. **Drafts only: no
reviewer run and no person yet.** The reviewer run takes them together with the other natural-voice strings above.
- `study.speaking.slide.modelNatural` „Vorlage · Natürliche Stimme“: the row label beside `slide.modelAi` and
  `slide.modelDevice`, naming the voice as Settings → Audio does (`settings.audio.natural.title` without „(vom
  Server)“). The plan had „Vorlage · Sprachmodell“; the owner's review focus asks that the label name the natural voice.
- `study.speaking.privacy.natural` „Die natürliche Stimme der Vorlage macht dein eigener Server aus dem Text, nie aus
  deiner Aufnahme.“: a second sentence of the privacy line, only while the model's wave is the natural voice.
- `common.audio.naturalVoice` „Natürliche Stimme“ (task E3): the tooltip of a play button that speaks with the
  natural voice, beside `common.audio.aiVoice` „KI-Stimme“ and `common.audio.deviceVoice` „Stimme des Geräts“.

## Pitch-accent credit worded as a credit (2026-12-08, #504)
1 changed key (`study.aids.pitch.credit`, the small grey source credit under the pitch-accent lines on the entry page,
the card answer and the reader popup; the old „Tonhöhenakzent: {name}, {license}“ read like a label and its value),
read by two native-German teacher agents (R1, R2, `claude -p --effort high`, no tools) with the places and the app's
other „Aus …“ credits described. **Agent reviews only; no person has reviewed this string.** Applied:
- OK from both, as drafted: „Tonhöhenakzent aus {name} ({license})“ (no colon, so no label and value; „aus“ as in
  the other credits). R1's „laut {name}“ and R2's „nach {name}“ considered and set aside by both for „aus“.

## Home: choosing a day in the streak panel (2026-12-08)
3 keys (`app.home.strip.label` changed: the 28 days are now a group of day buttons, no longer a link to Progress;
`app.home.minutesOn` new: the minutes of a chosen past day; `app.home.day.open` new: the accessible name of the chosen
day's date, a link to that week in „Fortschritt“), read by two native-German teacher agents (R1, R2, `claude -p
--effort high`, no tools) with the panel described. **Agent reviews only; no person has reviewed these strings.**
Applied:
- Both: `day.open` without „diese Woche“ (it means the current week; a chosen day may be in an earlier one).
- R1 only, taken: `strip.label` „…, davon an # Tagen gelernt“ (the studied days are part of the {total}; R2 had the
  draft OK).
- `minutesOn` „{count} Min. gelernt“ (pairs with „Heute {count} Min.“): OK from both.
- Second round (the same day): the first round named the section „Statistik“; its name is „Fortschritt“
  (`nav.progress`). Two more reviewer runs (R1, R2) read „{date}: die Woche unter Fortschritt ansehen“. Both: „unter
  Fortschritt“ („im Fortschritt“ reads as "in progress"). R1 taken: „zugehörige Woche“ (ties the week to the date
  without a look back); R2 had the draft OK.

## Sources: Russian in the Starter words credit (2026-12-21, #724)
1 key changed (`sources.core.starterWords`: Russian added to the languages with Starter words and to the teachers who
reviewed them: „jeweils etwa 150 … für Chinesisch, Japanisch und Russisch“, „Lehrkräfte für Chinesisch, Japanisch und
Russisch“), read by two native-German reviewer agents (R1, R2, `claude -p --effort high`, no tools). **Agent reviews
only; no person has reviewed this string.** Applied:
- The Russian additions: OK from both.
- R2 only, not taken: „wurden für qinqin erstellt“ for „entstanden für qinqin“ (wording this change did not touch; R2
  said keeping it is fine).

## Cyrillic trainer: italic mode, phonetic layout, reading rules (2026-12-20, #711)
13 new keys in `scripts.*` (`mode.forms`, `mode.formsHint`, `run.prompt.forms`, `keyboard.cyrillicPhonetic`,
`run.layout`, `run.layout.standard`, `run.layout.phonetic`, `run.keyVaries`, `letter.about`, `letter.italic`,
`letter.phonetic`, `rules.title`, `rules.examples`), read by two reviewer agents (R1, R2, `claude -p --effort
high`, no tools) with the screens described and the existing strings of the trainer. **Agent reviews only; no person
has reviewed these strings.** Applied:
- Both: `formsHint` „Kursiven Buchstaben sehen, aufrechte Form wählen“ (the telegraphic pattern of the other hints;
  „gerade“ also reads as "just now").
- Both: `cyrillicPhonetic` names the setting in quotes as macOS does, „Russisch – Phonetisch“, in two sentences;
  R1 taken: „auf der Taste eines ähnlich klingenden lateinischen Buchstabens“ (a key has no sound).
- Both: `keyVaries` „Je nach phonetischer Tastatur liegt dieser Buchstabe auf einer anderen Taste. Schau auf deiner
  nach.“ (R1's two sentences; R2 had a dash).
- `run.prompt.forms`: R1 OK; R2 found „… ist das in Kursivschrift?“ open to "what is this letter in italics?" and
  proposed „steht hier kursiv“, which R1 had set aside as asking to pick the italic one. Taken in between: „Welcher
  Buchstabe ist hier kursiv geschrieben?“.
- OK from both: „Kursiv“, „Tastatur“, „Standard (ЙЦУКЕН)“, „Phonetisch (ЯВЕРТЫ)“, „Zu diesem Buchstaben“,
  „Kursiv und handschriftlich“, „Auf einer phonetischen Tastatur“, „Leseregeln“, „Beispiele“.
- Not applied: R2's „Auf der Standardtastatur“ for the old `letter.keyboard` row; the two rows stand together and the
  second names the phonetic one, so the old key keeps its text in every language.

## Cyrillic trainer: handwritten letters in the Italic mode (2026-12-20, #711, #713)
`scripts.run.prompt.formsHand` (new) and `scripts.mode.formsHint` (changed: the mode also shows letters in
handwriting), read by two reviewer agents (R1, R2, `claude -p --effort high`, no tools). **Agent reviews only.**
Applied: R2's „Schreibschrift“, the German name of school cursive (the letter is set in a font, so „mit der Hand
geschrieben“ is not quite true; R1 had „handgeschrieben“): „Welcher Buchstabe ist hier in Schreibschrift
geschrieben?“, mirroring „… kursiv geschrieben?“, and the hint „Buchstaben kursiv oder in Schreibschrift sehen,
aufrechte Form wählen“ with the same term.

## Portuguese word page and cards (2026-12-22, #745)
21 new keys (`settings.ipaCards.*`, `entry.word.variety.*`, `entry.word.spelling.*`, `entry.word.forms.*`,
`entry.word.uniform`, `entry.inflection.showPerson`/`hidePerson`, `flashcards.card.slip.*`), read by two reviewer
agents (R1, R2, `claude -p --effort high`, no tools) with the screens described. **Agent reviews only; no person has
reviewed these strings.** Applied, from both:
- `settings.ipaCards.note` „Die Lautschrift IPA zeigt, wie ein Wort klingt. Auf Wortseiten und in Pop-ups steht sie
  immer.“
- `entry.word.spelling.usual` „üblich: …“; `entry.word.forms.femininePlural` „femininer Plural …“;
  `entry.word.uniform` „maskulin und feminin gleich“.
- `flashcards.card.slip.older` and `entry.word.variety.pre1990` name the agreement, as English now does (the year
  alone reads as a date; Portugal applied the agreement from about 2009): „So schrieb man es vor dem Abkommen von
  1990.“, „Schreibung vor dem Abkommen von 1990“.
- Not applied: both proposed „Schreibweise“ for „Schreibung“ and both said to keep „Schreibung“ if the app already
  uses it; it does (14 strings), so „brasilianische Schreibung“, „andere Schreibung“ stay.
- OK from both: the rest („IPA auf Karten“, „Mit der Antwort“, „Nie“, „Brasilien“, „in Portugal: …“, „heute: …“,
  „Plural …“, „feminin …“, „{pronoun} zeigen/ausblenden“, the two other slip notes).

## Portuguese grammar drills (2026-12-22, #746)
20 new keys (`practice.genders.askArticle`/`descriptionPt`, `practice.plurals.*`, `practice.verbForms.*`,
`activity.source.drill.plurals.*`/`verbForms.*`, `sources.credit.ptGrammarDrills`), read by two reviewer agents (A,
B) with the phone screens. **Agent reviews only; no person has reviewed these strings.** Applied, from both:
- `practice.genders.askArticle` „Welchen Artikel hat dieses Nomen?“ (as `practice.genders.ask`; „es“ pointed nowhere).
- `practice.plurals.description` „Der Plural der portugiesischen Nomen auf -ão, -l oder -m, die du lernst.“
- Not applied: B proposed „Perfekt (pretérito perfeito)“, the name German grammars of Portuguese use. A and both
  Portuguese teacher agents keep „Präteritum“ (the German Perfekt is a compound tense; Portugal's perfeito composto
  means something else); the Portuguese name in brackets tells the two past tenses apart.
- OK from both: the rest („Pluralformen“, „Verbformen“, „Präsens (presente)“, „Imperfekt (pretérito imperfeito)“, the
  counts, the credit).
