# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.13.0's are in
[`v0.13.0.md`](v0.13.0.md).

## Upgrading

- **Docker:** the server now runs as a non-root user, and the host update agent can check image signatures. Both
  have upgrade steps, under Security below (#574, #582).
- **First start:** the update builds two database indexes once (#588, #589); on a large server it can take a few
  seconds.
- **From v0.12.x, tested end to end (#425):** an in-app update through the host agent and a manual one (new
  `QINQIN_IMAGE`, same compose file) keep accounts, sessions, cards, reviews, books, profile pictures and the off-site
  backups; the server then runs as uid 10001 (see *Non-root server* under Security). Nothing to do for a named volume
  or a bind mount root owns. A bind-mounted data directory your own account owns needs `chown -R` of what the old
  server wrote in it before the first start, or the container restarts with a log line naming the file and the `chown`.
- **The way back after an update** (previous image, pre-update server backup) now ends with a `chown`
  ([Backup, recovery and the command line](https://github.com/Elaktrato/qinqin/wiki/Admin-backup-and-recovery#restoring-a-server-backup-offline)):
  a server backup stores no owner, so one restored as root (any backup, old or new) leaves root's database in the
  directory uid 10001 owns, and the new image then refuses to
  start with a log line that names the file and the `chown` to run. After running an older image on the data, stop it
  and run that `chown -R` before you start the new one again: files the older image wrote as root are not all checked.
- **Servers upgraded from v0.12.x or earlier** lack the bundled pitch pack `wiktionary-pitch` (new in v0.13.0) until
  `qinqin seed` runs once (`docker compose exec qinqin qinqin seed`); Server admin → Health names it. **Run seed** on
  the Updates page refreshes installed packs only.
- **From v0.13.0, tested end to end.** The first start of v0.14.0 on a v0.13.0 server applies migrations 127 to 145
  and was up in about 5 seconds on a test server with three users, five workspaces, about 1,070 cards and 7,900
  reviews; every account, card, review, deck, book, journal entry, group, token, authenticator, AI key, mail setting
  and off-site backup setting was still there, and the data packages are rebuilt on their own. Three steps are yours
  afterwards, and Server admin → Health lists what is left:
  - **Run seed** on the Updates page (about a minute) brings the Chinese and Japanese grammar packs to version 1.1
    (their key words, below).
  - **New packs are not installed on their own.** Server admin → Packs → **Languages on this server** adds a whole
    language or its meanings in another language (Kanji Kentei levels come with **Install** on Japanese). Packs of no
    one language, such as the ancient character forms (`glyph-forms`), only come with `qinqin seed`
    (`docker compose exec qinqin qinqin seed`, about 5 minutes), which on a server upgraded from v0.13.0 installs
    every bundled pack: Russian, Portuguese and German too, and a font you uninstalled. Health names each missing
    pack; ignore the ones you do not want.
  - **A v0.13.0 server backup restored on a second machine keeps its off-site schedule** (only backups made by
    v0.14.0 turn it off, #579): turn it off there yourself, or both servers write to and prune the same target.
- **Russian needs its data packs (#705).** The Russian course, grammar lessons, theme decks, Starter words, Cyrillic
  trainer and fonts come with the server, but the words they use (`ru-words` and its meaning packs), the form index
  the Reader looks words up through (`ru-forms`), the frequency list and levels behind the ready-made decks and the
  example sentences are remote packs. They arrive with `make data` and the image once their zips are published on a
  `data-*` pre-release and pinned; until then a Russian workspace has its letters and grammar but no words
  ([Data and licences › Russian](https://github.com/Elaktrato/qinqin/wiki/Data-and-licences#russian)).
- **Portuguese needs its data packs (#732).** The Portuguese course, grammar and sounds lessons, theme decks, clitic
  rules and IPA font come with the server, but the words they use (`pt-words` and its meaning packs), the form index
  the Reader looks inflected words up through (`pt-forms`), the frequency list and levels behind the ready-made decks
  and the course's units, and the example sentences are remote packs. They arrive with `make data` and the image once
  their zips are published on a `data-*` pre-release and pinned; until then a Portuguese workspace has its sounds and
  grammar lessons but no words
  ([Data and licences › Portuguese](https://github.com/Elaktrato/qinqin/wiki/Data-and-licences#portuguese)).
- **Yomitan dictionaries imported before this release** count as English (their meaning language was not kept);
  re-import one whose meanings are in another language to get its meaning language.

## Changed

- **Russian from the alphabet (#705, #729).** A Russian workspace now goes the whole way: learn the letters in
  Scripts, follow the course from "Before the words" to about B1, read with stress marks and inflected-word lookups in
  the Reader, and study the words in decks, with English or German meanings.
  [Getting started](https://github.com/Elaktrato/qinqin/wiki/Getting-started#learning-russian-from-the-alphabet)
  walks through it; the entries below say what each part does. An end-to-end test now goes through this path.
- **Russian course and verb pairs tidied (#721, #725).** Everyday words the level list put at B1 (тот, свой, сам,
  тут, дать, взять, жизнь, мо́ре) come earlier, до́лжен replaces the bookish до́лжный, the directions, classroom things
  and nature words land in the units about them, and about 220 frequent verbs now show their aspect partner on the
  word page (ви́деть – уви́деть, идти́ – пойти́). Reviewed by agents acting as native Russian teachers, not yet by a
  person. Needs the next Russian data packs.
- **European Portuguese from the first sounds (#732, #753).** A Portuguese workspace now goes the whole way: learn
  how the Portuguese of Portugal sounds and is spelt in the course's start section (IPA, stress, the weak and nasal
  vowels), follow the course to about B1, read with lookups of inflected words and of verbs with their pronouns
  (chama-se, dar-lhe-ei) in the Reader, and study the words in decks, with English or German meanings.
  [Getting started](https://github.com/Elaktrato/qinqin/wiki/Getting-started#learning-european-portuguese) walks
  through it; the entries below say what each part does. An end-to-end test now goes through this path.
- **Learning Cyrillic.** The Russian alphabet in Scripts now teaches reading as well as letters: about 65 everyday
  words shown with their stress mark (молоко́) and their meaning in English or German, hard and soft syllables
  (ма or мя), **Reading rules** on stress, unstressed vowels, ё, the soft and hard signs and voiced consonants at the
  end of a word, and an **Italic** mode for the letters whose italic or handwritten form looks different (т looks like
  m, и like u), drawn in PT Serif Italic and the school cursive Marck Script.
  Type can hint at a phonetic keyboard (ЯВЕРТЫ) instead of ЙЦУКЕН. The Russian content was reviewed by agents acting
  as native Russian teachers, not yet by a person (#711).
- **Cyrillic fonts (#713).** Russian text is set in PT Sans (the reader's Serif and Kai in PT Serif) instead of the
  device's font, with the stress marks over the right letter; the interface stays in Figtree. The three font packs (PT
  Sans, PT Serif and the handwriting face Marck Script for learning the alphabet, all SIL OFL 1.1, about 740 KB together)
  are bundled and installed on the next start, like the Latin reading fonts; an administrator can uninstall them under
  Server admin → Packs. With OpenDyslexic chosen for Latin text, Russian text stays in PT Sans: OpenDyslexic draws the
  stress mark beside some letters.
- **An IPA font (#739).** Pronunciations in IPA (German, European Portuguese, every language whose dictionary gives
  them) are set in a font that has every IPA letter and places the marks over and under them: the word's header, the
  readings on cards, and the IPA lines of grammar examples. Until now they fell back to the device's font letter by
  letter. The font pack (qinqin IPA, a subset of Noto Sans, SIL OFL 1.1, about 230 KB) is bundled and installed on the
  next start, like the reading fonts; an administrator can uninstall it under Server admin → Packs. It is used whatever
  font you chose for Latin text.
- **The Android app updates itself (#731).** Once a day, while it is open and online, the app asks GitHub whether a
  newer release exists; if so, one small notice says "Version X is ready", with the start of the release notes,
  **Update** and **Later**. Update downloads the release's APK, checks its checksum and that it is signed with the
  project's key, and Android asks you to install it (the first time, Android asks you to allow qinqin to install apps).
  Settings, About and licences shows the state and has the switch **Check for app updates** (on by default); off, the
  app sends nothing. GitHub sees one request a day from your phone's address and nothing else
  ([Android](https://github.com/Elaktrato/qinqin/wiki/Android#app-updates)). The notice comes with this release's web
  app: phones update themselves from the next release on. For the owner: releases that should not reach phones are
  published as pre-releases, and both APK files must be attached under their usual names.
- **Rude meanings last, slang in place (#789).** Vulgar, derogatory and slur meanings are recognised in German as well
  as English ("vulgär", "abwertend", "diskriminierend", "(ethnic slur)" …): they come last, marked, folded on cards;
  slurs get their own, stronger tag ("slur"). The "Show more meanings" button now says what it hides ("· vulgar").
  Slang and colloquial meanings, and German "salopp" and "derb", now count as normal meanings: they keep their place
  and their label. A qualified label ("sometimes derogatory") no longer folds a meaning. Searching by a meaning lists
  the words found only by a rude meaning after all the others, tagged, with the meaning they were found by.
- **German "dick" is thick again (#799).** The words that mark an unlabelled meaning as vulgar now go by the language
  of the meaning: German meanings such as "dick" (thick) in HanDeDict and German JMdict are no longer folded as vulgar,
  German words (ficken, Nutte, Prostituierte …) are recognised instead, and HanDeDict's own "(vulg)" label is read. In
  the Wiktionary meaning packs, which label rude meanings themselves, neutral words such as Portuguese *pénis* or
  *prostituta* are no longer shown as vulgar. The HanDeDict pack (data-2026-12-22) labels five vulgar words it left
  unmarked (鸡巴, 屌 …).
- **Portuguese rude meanings labelled, with Brazil warnings (#799).** In the Portuguese meaning packs, vulgar meanings
  Wiktionary left unlabelled (cu, merda, foder, puta …) are now labelled and folded, and neutral words that are rude in
  the other country say so: *rapariga* (girl; rude in Brazil), *broche*, *bicha*, *pica*, *veado*, *camisola* and more.
- **More and better first meanings in the Portuguese meaning packs (#742, #736).** About 2,400 more Portuguese words
  have German meanings (*mesa* Tisch, *filha* Tochter, *pé* Fuß, *família* Familie, *metro* U-Bahn), and words whose
  main meaning was lost now show it first (*médico* doctor, *casa* house, *comer* to eat, *carro* car, *chá* tea).
  A word's main German meaning is the plain word (*cão* Hund, not "Hund (Haustier, …)"), and core meanings no
  dictionary table gave were added (*em* in, *muito* sehr, *perceber* verstehen).
- **Portuguese melhor, pior and vários are words, and Portugal's meanings come first (#835).** *melhor* (better,
  best), *pior* (worse, worst) and *vários* (several) have entries of their own with English and German meanings, so
  they reach the A2 level deck; *nos* reads "us; to us; ourselves" (no longer "we"), *scanner* is the word of Portugal
  (*scâner* its Brazilian spelling), and Portugal's everyday sense comes first for *bicha* (queue), *pica* (kick,
  buzz), *fação* (faction) and *manifestação* (demonstration). Brazilian slurs and vulgar senses (*boiola*, *buceta*,
  *perereca*, *picudo*, *esporro*) are labelled and come last.
- **Portuguese lookups no longer name rare verbs for common words.** The Portuguese form index stops leading common
  words to rare verbs that share their spelling (*aquela* to *aquelar*, *quarto* and *quarta* to *quartar*, *humana*
  to *humanar*, *começo* to *comedir*) and drops the made-up forms of obsolete verb spellings (*far*: *fada*, *fado*),
  so the Reader and lookups show the word you are reading. Real verb forms stay (*nada* still finds *nadar*). The
  dictionary labels *bica* (Lisbon), *garoto* (Portugal's small coffee with milk), *propina* (tuition in Portugal,
  a bribe in Brazil), *baixa* (sick leave), *mano* (brother) and the insults of *cabra* and Brazilian *rapariga*
  (vulgar, never first), in English and German.
- **Russian groundwork (#709).** A Russian workspace shows the letter Я instead of a flag. Search in Russian ignores
  stress marks and takes е for ё (`еще` finds ещё, `молоко́` finds молоко), on the server and in the offline
  dictionary, and typed answers on cards do the same: stress is never typed, е is right for ё, and the card shows the
  word with its ё. Setup offers Russian, with German meanings as an extra choice, once Russian dictionaries are
  bundled (they follow in later changes).
- **European Portuguese groundwork (#735).** A Portuguese workspace shows the flag of Portugal, and its study text is
  marked as European Portuguese (`pt-PT`), so the device voice prefers a voice of Portugal; when the device has only a
  Brazilian voice, that one speaks and Settings → Audio says so. Search in Portuguese ignores accents, the tilde and
  the cedilla (`cafe` finds café, `acao` ação) and finds a spelling from before the 1990 agreement as today's (`acção`
  finds ação), on the server and in the offline dictionary. Typed answers on cards take a slip of the accents or an
  older spelling as right and show the correct spelling, but where the accent makes another word (avô/avó, e/é,
  a/à, tem/têm) it has to be typed. The Reader lists Project Gutenberg's Portuguese books, marked "Older spelling"
  (some of them are Brazilian Portuguese, the list says). Setup
  offers Portuguese, with German meanings as an extra choice, once Portuguese dictionaries are bundled (they follow in
  later changes). Server admins: the first start adds a search key to every written form (migration 141; Portuguese
  forms only get one, so it is quick).
- **Portuguese words and meanings from Wiktionary (#736).** Three packs for a Portuguese workspace, built by the new
  `portuguese-packs` workflow from English and German Wiktionary: `pt-words` (every word in its European spelling,
  with the pronunciation of Portugal in IPA, its gender, plural and feminine forms and its conjugation tables; Brazilian
  words, Brazilian spellings and spellings from before 1990 are marked, and the latter lead to the European word:
  *econômico* to *económico*, *acção* to *ação*), and the meanings in English (`enwiktionary-pt-en`) or German
  (`dewiktionary-pt-de`), the senses used in Portugal first and Brazilian ones last with a label. A Portuguese verb's
  page shows its ten tenses, both imperatives (with *não*) and its gerund. They become installable once a maintainer
  publishes them in a data release.
- **Portuguese Top 500/1000/2000 decks (#737).** Once the `pt-frequency` pack is installed, a Portuguese workspace
  offers the Top 500, 1000 and 2000 decks like any other language, from a European Portuguese film-subtitle list:
  each word counts with all its forms, old spellings (óptimo) count for today's (ótimo), and names, subtitle noise and
  the strongest obscenities are left out. The decks never take a word the dictionary marks as Brazilian or as a
  spelling from before 1990 (the same rule holds for any language whose dictionary marks words so). Maintainers: the
  pack is built with `server/tools/ptfrequency` from `pt-words` and published like the other remote packs.
- **Portuguese typed answers know more words apart (#812).** The `pt-frequency` list now counts a word the subtitles
  wrote without its accents (*numero*, *policia*) for the word it is (*número*, *polícia*), not for a rare verb spelled
  so. With that pack installed, a typed answer that drops the accents and lands on a form of another frequent word
  (*pratica* for *prática*, *copia* for *cópia*) is marked wrong, as the curated pairs were; a slip that makes no
  frequent word stays a slip with a correction. European Portuguese teachers checked the borderline pairs.
- **The Portuguese word page and cards (#745).** A Portuguese noun shows its gender in its colour (with **Gender
  colours** on) and its plural, an adjective its feminine and plurals; cards mark a noun m, f or m/f. Brazilian words
  and spellings and spellings from before 1990 are labelled, with the word of Portugal as a link, and meanings used
  only in Brazil carry a **Brazil** label. The IPA of Portugal shows in the reader's popup and on cards with the answer
  (never as a hint on the front); Settings → Reading aids → **IPA on cards** can turn it off for cards. Conjugation
  tables fold *vós* as archaic or regional. A typed answer accepted with a slip now says what was corrected: the
  accents, a spelling from before 1990, or the hyphens.
- **Estimated German level decks.** A German workspace now has four level decks under Ready-made decks, "≈ A1" to
  "≈ B2" (697, 845, 1,402 and 2,015 words), from the bundled `de-levels` pack, "German levels, estimated (not official
  Goethe levels)": no openly licensed German word list by level exists, so agents acting as native-speaker teachers
  placed the 8,000 most frequent German words and reviewed each level, not yet a person. The German course fills its
  units from them.
- **German with English meanings.** A new remote pack, `enwiktionary-de-en` (English Wiktionary, CC BY-SA 4.0), gives
  about 91,000 German words their English meanings, with the article and plural of nouns, so German no longer needs
  Croatian, and a new server offers German in Setup and under Packs → Languages (both list only languages with an
  English dictionary; the Croatian ones come as extra meanings). Inflected forms (ging, wurde, mir) say what they are
  a form of and what that word means. The order of meanings was reviewed by agents acting as native-speaker teachers,
  not yet by a person.
- **Topics for ≈ B2 German words.** The 2,030 ≈ B2 words of the German levels now have topics too (5,017 German words
  in all), so the German course can fill its ≈ B2 units by theme. Labelled and reviewed by agents acting as teachers
  of German, not yet by a person.
- **A German course for Croatian speakers.** A German workspace gets a course, `de-course`, from the first sounds to
  about B2, explained in Croatian (English in an English interface). It starts with "Before the words" (Prije riječi):
  spelling, long and short vowels, ä ö ü, ei and ie, the two kinds of ch, stress, words that differ in Austria and
  Switzerland, du and Sie, numbers and the clock, with listening checks such as schon or schön. Then come ≈ A1, ≈ A2,
  ≈ B1 and ≈ B2, filled from `de-levels` by theme, with every German grammar lesson in Croatian and, in ≈ A1 and ≈ A2,
  a short reading text with Croatian and English translations. Written by AI and reviewed by AI agents acting as
  Croatian and German teachers of German and a Croatian copy editor, not yet by a person.
- **Topics for German words.** The server knows the themes of the 2,944 German words of ≈ A1 to ≈ B1, so the German
  course fills its units by theme. Suggested by AI and reviewed by AI agents acting as teachers, not yet by a person.
- **Estimated Portuguese level decks (#743).** Once the `pt-levels` pack is installed, a Portuguese workspace has four
  level decks under Ready-made decks, "≈ A1" to "≈ B2", named "Portuguese levels, estimated (not official Camões
  levels)": European Portuguese words only, A1 and A2 placed theme by theme (numbers, family, food, …), B1 and B2 the
  next most frequent words. They are an estimate, not the official Camões / CAPLE lists. Maintainers: the
  `portuguese-packs` workflow now also builds `pt-frequency` and `pt-levels`.
- **Portuguese theme decks (#750).** The bundled `pt-decks` pack gives a Portuguese workspace eight decks under
  Ready-made decks: survival words and phrases, numbers and time, family, food and drink and the café (*bica*, *galão*,
  *pastel de nata*), Portugal and Brazil (61 pairs, the word of Portugal first: *comboio*/*trem*, *autocarro*/*ônibus*),
  forms of address, and false friends for English speakers (*constipação*, *puxar*, *pretender*) and for German
  speakers (*ginásio*, *marmelada*, *concurso*). The lists, and the meanings their words show (the sense used in
  Portugal first, Brazilian senses labelled), were reviewed by agents acting as native European Portuguese teachers and
  native German and English speakers, not yet by a person. Their words' data was corrected after that review: German
  meanings for every deck word that showed English (*olá* hallo, *bica* Espresso, *travão* Bremse, *ônibus*
  "(Brasilien) Bus — in Portugal autocarro") and for *martelo* (Hammer), *melhorar* (verbessern) and *depois de*
  (nach), the genders of *duche* and *mapa* (masculine) and of about 90 more nouns (*wok* and *cookie* masculine), no
  more masculine forms or the label "metaphonic" listed as plurals (*filha*, *avó*, *desporto*), the Portugal IPA of
  *dezassete*, *camião*, *amanhã* and *equipa*, and German meaning lists the reviewers corrected (*esposa* Ehefrau,
  Gattin; *comum* without "platt"); a German word's other senses stay meanings of their own (*apagar*: löschen a fire,
  a light, data).

- **More German meanings for Portuguese words (#742).** German Wiktionary has far fewer Portuguese entries than English
  Wiktionary, so `dewiktionary-pt-de` now also gives a word with no German meaning of its own the German words whose
  translation table lists it (*pequeno-almoço*: "(Portugal) Frühstück"), with Brazil and Portugal labels kept and rude
  senses labelled (false friends such as *constipação* are checked); `enwiktionary-pt-en` does the same with English Wiktionary's English entries. Maintainers:
  the `portuguese-packs` workflow now also downloads kaikki.org's German and English entries (gigabytes; the job may run
  up to two hours) and reports how many of the 5,000 most frequent words have a meaning before and after, with
  `gaps.tsv` of those that still have none.

- **European Portuguese example sentences (#744).** Two new packs, `pt-sentences-tatoeba-en` and
  `pt-sentences-tatoeba-de`, put Tatoeba's Portuguese sentences under the words they use, with an English or a German
  translation (one pack per language; the German one comes with German meanings), each credited to its owner, at most
  five a word, shortest first, and those with a usage less common in Portugal (*você*, *em um*, *colocar*) after the
  others (#837). Tatoeba mixes Portugal and Brazil, mostly Brazil, so only European and neutral Portuguese is kept: a
  sentence with a Brazilian word or spelling, a spelling from before 1990 (*recepção*, *aspecto*), *estou falando* or
  a pronoun before the verb at the start (*Me diga*, *As coisas se acalmaram*) is left out; a name (*Oscar Wilde*) does
  not count as a Brazilian word. Words with a Brazilian meaning (*fato*, *propina*) get
  no examples yet, and a sentence that uses one is shown under none of its words. The sentences shown for the 1,500
  most frequent words and those with such a word were read by agents acting as native European Portuguese teachers
  (not yet a person): about 4,300 Brazilian, unnatural or unsuitable sentences, wrong translations and sentences under
  the wrong word are left out. Administrators: the packs become available once their zips are pinned (`make
  data`); maintainers: the `portuguese-packs` workflow builds them.

- **A European Portuguese course (#749).** A Portuguese workspace gets a course, `pt-course`, from the first sounds to
  about B1, in the Portuguese of Portugal, with titles, explanations and translations in English and German. It starts
  with "Sounds and spelling": the pronunciation lessons (stress and accents, the weak vowels, open and closed vowels,
  nasal vowels, the special consonants, each with IPA), then first phrases (greetings, *tu* and *o senhor / a
  senhora*, please and thank you) and numbers to 20. Then come ≈ A1, ≈ A2 and ≈ B1, whose units the server fills from
  the installed `pt-levels` list by theme, with the Portuguese grammar lessons (the German ones in a German interface)
  and, in every unit of ≈ A1, ≈ A2 and ≈ B1, a short reading text set in Portugal with its translation (the ≈ B1
  texts use the unit's grammar: the conjuntivo, conditions, reported speech, pronouns joined to the verb). The course
  leaves out about 100 words (word forms, names, Brazilian-only and genre words). Written by AI and reviewed by AI
  agents acting as native European Portuguese teachers (and native German editors for the German), not yet by a
  person. Its units fill once `pt-levels` is installed.
- **Set phrases count as met in a course's reading texts.** Once you have met a set phrase the course teaches as one
  word, such as *bom dia* or *faz favor*, its words no longer show a reading and a meaning where the phrase stands in a
  unit's text. The Portuguese texts now greet with *Bom dia!* and order *por favor*.

- **Portuguese word forms and clitics (#741).** With the new `pt-forms` pack (built by the same workflow) the Reader,
  lookups, the browser add-on and the server's segmentation lead a Portuguese word to its dictionary word: a conjugated
  verb with the form named (*fui*: *ir* and *ser*, both listed), a plural, a feminine, a diminutive (*minha*: *meu*),
  a contraction and its parts (*do*: *de* and *o*), and a verb with its pronouns joined by hyphens, as European
  Portuguese writes them (*chama-se*, *fazê-lo*, *dão-no*, *dar-lhe-ei*): the verb first, then the pronoun. The clitic
  rules (`pt-lemma`) come with the server. Typed answers on Portuguese cards count another form of the same word as
  another word (*mantém* for *mantêm* is wrong), and more pairs whose accent makes another word (*crítica*/*critica*,
  *início*/*inicio*); they accept *forma* for *fôrma*, *demos* for *dêmos* and *sentamo-nos* for *sentámo-nos* with a
  correction, a missing or extra hyphen or space (*cor de rosa* for *cor-de-rosa*, unless that makes another word), and
  take *fim-de-semana*, *hei-de*, *auto-estrada*, *pára-quedas* as older spellings of *fim de semana*, *hei de*,
  *autoestrada*, *paraquedas*. Server admins: the first start adds a column and an index to the word forms table (migration 143,
  instant; filled only by a Portuguese form index).
- **A form before a spelling-only entry (#835).** When a word you look up or search for is a dictionary entry that only
  points at another word and also a form of a word, the word comes first: *acabo* ("(Brazil) nonstandard form of
  acabado") finds *acabar* (I finish) first, in the Reader's lookup, the browser add-on and the dictionary search
  (online; the offline search keeps its order). An entry with a meaning of its own keeps its place (*como*: how, then
  *comer*). Any language with a form index (Portuguese, Russian) does the same.
- **The browser add-on gets new versions from GitHub releases (#754).** In Firefox the release's add-on is now
  signed by Mozilla (unlisted, not public on addons.mozilla.org): install `qinqin-addon-firefox-<version>.xpi` once, it
  stays installed across restarts and keeps its address (no more "Load Temporary Add-on" after each start), and Firefox
  updates it itself. In Chrome and Edge the add-on asks GitHub once a day for the newest release and shows "Version X
  is available." with a dot on its button, on the toolbar panel and the options page, with the release page and
  **Later**; **Check for add-on updates** on the options page turns it off (nothing is sent then). GitHub sees the
  browser's IP address and the browser, nothing of you or your server. No new permission. For the owner: two repository secrets from
  addons.mozilla.org, `AMO_JWT_ISSUER` and `AMO_JWT_SECRET` ([release checklist](../release-checklist.md), "Firefox
  signing"); a release published without them keeps its unsigned zip.
- **Starter mode for European Portuguese (#748).** A Portuguese workspace now gets Starter mode and its offer on Home:
  151 common words of Portugal with pictures (autocarro, comboio, telemóvel, pequeno-almoço; never the Brazilian
  word). Each card shows the picture and the word with its article (o gato, a casa, os óculos) first, then the word
  with the picture as a hint, then the normal card; the back shows the meaning of your English or German Portuguese
  dictionary and the IPA. The words, articles, English and German glosses and pictures were reviewed by agents acting
  as native European Portuguese teachers (and German reviewers), not yet by a person. The pictures come with the
  images packs, which now also map these Portuguese words. The Portuguese dictionary now marks óculos and calças as
  plural-only and bebé as masculine, as Portugal uses them.
- **Starter mode for Russian (#724).** A Russian workspace now gets Starter mode and its offer on Home: 150 common
  words with pictures from the A1–A2 words (people and family, numbers, food, the home, the body, clothes, transport,
  places, nature, colours, a few verbs and animals). Each card shows the picture and the word with its stress mark
  (ко́шка) first, then the stressed word with the picture as a hint, then the normal card; the back shows the meaning of
  your English or German Russian dictionary. The words, stress, English and German glosses and pictures were reviewed
  by agents acting as native Russian teachers (and German reviewers), not yet by a person. The pictures come with the
  images packs (`images-openmoji`, `images-mulberry`), which now also map these Russian words.
- **Russian in the Reader, translation exercises and stories (#728).** A Russian workspace's library opens: import
  texts, web pages and epubs, Project Gutenberg's Russian works, news feeds and a story from your words. With the
  `ru-forms` pack installed, the Words tab counts the words you know (by dictionary form: книгами counts as книга), word
  highlighting and Smart stress marks work, and the browser add-on looks up Russian words whole, stress marks and е for
  ё included. Practice offers the translation exercises in Russian; the corrections, model translations and stories
  show stress drawn from the dictionaries, never the AI's own. German books now get Words tab counts and word
  highlighting too.
- **Portuguese in the Reader, translation exercises and stories (#752).** A Portuguese workspace's library opens:
  import texts, web pages and epubs, Project Gutenberg's Portuguese works (marked "Older spelling"), RTP Notícias as a
  suggested news feed, and a story from your words. With `pt-forms` and `pt-lemma` installed, the Words tab counts the
  words you know by dictionary form (falámos counts as falar, chama-se as chamar), word highlighting works, and the
  browser add-on looks up Portuguese words whole. A word written as before the spelling reforms, common in older
  books, is looked up as today's (pharmacia is farmácia, elle ele, acção ação). A verb with se joined to it shows its reflexive
  meanings first (chama-se: "to be called"). Practice offers the translation exercises in Portuguese, and every AI
  feature of a Portuguese workspace is asked for European Portuguese.
- **Older Russian books in the Reader.** A word printed in the spelling from before 1918 (ѣ, і, ѳ, ѵ, a final ъ,
  endings such as -аго and -ыя), as in most of Project Gutenberg's Russian books, is looked up and counted as today's
  word: хлѣбъ is хлеб, Россія Россия, новаго нового, разсказъ рассказ. The browser add-on reads them the same way, and
  dictionary search finds today's word when the old spelling finds nothing (`хлѣбъ` finds хлеб), on the device too.
- **On-screen Russian keyboard (#712).** In a Russian workspace the answer field of reverse, cloze and dictation
  cards, the Cyrillic trainer's Type mode and Search have a keyboard button that opens on-screen Cyrillic keys under
  the field (ЙЦУКЕН with ё and ъ, or the phonetic ЯВЕРТЫ order with the Phonetic key), for a computer or phone without
  a Russian keyboard. It is off until you turn it on, and it stays on or off per workspace on that device.
- **German for Croatian speakers.** German can now be a study language with meanings in Croatian: a German–Croatian
  dictionary from German Wiktionary (with the article and plural of nouns, and short entries for irregular forms such
  as *ging* and *Häuser*), Croatian meanings written by an AI for frequent words Wiktionary has no translation for
  (marked as AI-made on the Sources page), a frequency list for starter decks, Tatoeba example sentences with Croatian
  translations, and lookup rules that find *machte* under *machen*. German workspaces show the German flag.
- **German in the reader and the browser add-on.** A German workspace can now import texts, web pages, epubs and
  Project Gutenberg books, and the reader and the add-on look German up word by word: a capital at the start of a
  sentence still finds the word (Der → der), inflected forms find the dictionary form with the German lemmatizer
  (Kindern → Kind), a compound the dictionary lacks is shown as its parts (Hundehütte → Hund + Hütte), and a word is
  never cut into a shorter one (no Kinder inside Kindergarten). New and learning German words are underlined, and the
  Words tab counts how much of a chapter you know. Other alphabetic languages (Spanish, Russian) get the same
  whole-word lookups; Chinese and Japanese are unchanged.
- **German separable verbs and missing basic words.** In the reader and the add-on, a German verb split in a sentence
  is found from either part: in "Er steht um sieben auf" both *steht* and *auf* show *aufstehen* first (labelled
  separable verb). The German–Croatian dictionary gains basic nouns it lacked because the frequency list writes every
  word in lower case (*Abendessen*, *Klasse*, *T-Shirt*, *Fest*, *Recht*, *Schnupfen*, *S-Bahn* and about 530 more,
  with AI-written Croatian meanings), 58 of them with an estimated level (≈ A1 *Abendessen*, *Klasse*, *T-Shirt*).
  Slang and rude meanings in it now carry a Croatian note (*žargon*, *vulgarno*, *pogrdno*), so *schwul* in the sense
  "uncool" and *geil* are marked; the new packs need the next German data release.
- **Suggested news feeds in German and Russian.** The reader's News page now suggests German feeds (DW's Top-Thema
  with vocabulary, ≈ B1, and its slowly spoken news, ≈ B2, then DW Deutsch and tagesschau) and Russian ones (BBC News
  Русская служба, DW на русском, Медуза), with CEFR levels beside the HSK and JLPT ones. Neither language has a
  beginner feed yet.
- **Whole articles straight from the feed in German, Russian and Portuguese.** A feed that carries its articles in full
  (Meduza, tagesschau) is now read from the feed for these languages too, marked **Full text**, instead of fetching
  each article's page: an article's own text counts as whole from 80 words, as it did from 400 Chinese or Japanese
  characters. A feed that carries a sentence or two, or a longer text cut off with "…" or a "Read more" link, still
  reads the page, and a list of links to other articles inside a feed's text (Meduza's «Читайте также») is left out.
- **A new server asks which languages to install.** The first administrator's Setup opens with **Languages on this
  server**: pick the study languages (Chinese and Japanese start picked) and any meaning languages besides English,
  and only their dictionaries and data are installed, with the progress on screen. `QINQIN_SEED_LANGUAGES=zh,ja` (and
  `QINQIN_SEED_MEANINGS`) decide it without asking, and an image built with `--build-arg DATA_LANGUAGES=...` only
  downloads those languages' packs. Existing servers are not affected.
- **Add or remove one language later.** Server admin → Packs now starts with **Languages on this server**: each
  language the image bundles, how much of it is installed and how many workspaces and cards use it. **Install** adds
  one language (with meanings in other languages if you switch them on) and **Remove** takes its dictionaries and
  data off again, after your password. Learners keep their workspaces, cards and progress; the meanings come back
  when the language is installed again.
- **The interface in Croatian.** qinqin now speaks hrvatski: the web app, the server's mails, the Android widget and
  shortcuts, and the Android first-run screen. A browser or phone set to Croatian gets it by default; anyone can
  choose it in Settings → Account (Interface language) or per workspace. Croatian is also an explanation language for
  the journal's AI. Translated and reviewed by AI agents acting as native teachers; no person has reviewed it yet
  (`docs/i18n/hr/`).
- **German grammar explained in Croatian.** A new grammar pack, `de-grammar-hr`, teaches German to Croatian speakers:
  109 lessons from ≈ A1 to ≈ B2 (cases, word order, the Perfekt, subordinate clauses, the passive, Konjunktiv I and
  II and more), each with example sentences, Croatian translations and the fill-the-gap and word-order exercises. A
  server that installs German gets it with the other German packs. Written by AI and checked by AI reviewers acting
  as Croatian-speaking German teachers, not yet by a human native speaker or teacher; the Sources page says so.
- **Russian grammar, explained in English and in German** (#714). Two new grammar packs, `ru-grammar` (English) and
  `ru-grammar-de` (German), teach the same 91 Russian grammar points from ≈ A1 to ≈ B1 (gender, the six cases one by
  one, the present and past, aspect, verbs of motion, short adjectives, comparatives, numbers with nouns, чтобы and
  бы, reported speech, participles and verbal adverbs to recognise, and more),
  each with example sentences marked for stress, translations and fill-the-gap exercises. A server that installs
  Russian gets both, and a workspace shows the lessons in one of the two languages (below). Written by AI and reviewed by
  AI agents acting as native Russian teachers (and native German speakers for the German), not yet by a person; the
  Sources page says so.
- **A Russian course** (#725). A Russian workspace gets a course, `ru-course`, from the Cyrillic alphabet to about
  B1, with titles, explanations and translations in English and German. It starts with "Before the words": the letters
  in five groups (each with practice in the Cyrillic trainer), stress and unstressed vowels, reading rules, hard and
  soft consonants and first phrases. Then come ≈ A1, ≈ A2 and ≈ B1, whose units the server fills from the installed
  `ru-levels` list by theme, with the Russian grammar lessons (in the workspace's grammar explanation language, below,
  when that pack is installed) and, in ≈ A1 and ≈ A2, a short reading text with stress marks and its translation.
  The course leaves out about twenty ≈ B1 words of war and literature. Written by AI and reviewed by AI agents acting
  as native Russian teachers (and native German editors for the German), not yet by a person. Its units fill once
  `ru-levels` is installed.
- **Topics for Russian words** (#723). The server now knows the themes (food, family, travel …) of 1,244 Russian
  words: every word of A1 to B1 and the other levelled words that have a picture, so a Russian course can fill its units
  by theme. Suggested by AI and reviewed by AI agents acting as native Russian teachers, not yet by a person; the
  Sources page credits OpenRussian for them.
- **Topics for European Portuguese words** (#747). The server now knows the themes of 2,659 Portuguese words: every
  word of ≈ A1 to ≈ B1 and the other levelled words that have a picture, so a Portuguese course can fill its units by
  theme. Suggested by AI and reviewed by AI agents acting as native teachers of European Portuguese, not yet by a
  person; the Sources page credits English Wiktionary for them.
- **Grammar lessons in one explanation language per workspace** (#766). When a language's grammar comes explained in
  more than one language (Russian and Portuguese, in English and in German), the Grammar page shows each lesson once,
  in the workspace's language: its meaning language at first, and any other from the new "Explanations in" choice at
  the top of the Grammar page. Practice, reviews, courses, the notebook and the word page follow it, and switching
  keeps every lesson's progress and reviews. A grammar pack's manifest can now name its explanation language
  (`glossLanguage`) and the pack it translates (`translationOf`).
- **European Portuguese grammar, explained in English and in German** (#740). Two new grammar packs, `pt-grammar`
  (English) and `pt-grammar-de` (German), teach the same 91 grammar points of the Portuguese of Portugal from ≈ A1 to
  ≈ B1 (articles and their contractions, ser, estar and ficar, tu and o senhor, estar a, where the object pronoun goes,
  the pretérito perfeito and imperfeito, the European meaning of tenho feito, polite requests with queria, por and
  para, the conjuntivo with the futuro do conjuntivo, the personal infinitive, mo and lho, mesoclisis to recognise,
  and more), each with example sentences, translations, fill-the-gap and word-order exercises, and IPA where the
  sound matters. Twelve "Sounds and spelling" lessons come first (#738): how European Portuguese sounds and how each
  sound is written (the weak vowels, nasal vowels and ão, s said as sh, lh and nh, the two r sounds), how to read the
  IPA the app shows, each word with its IPA and the device voice, and a spelling exercise; the Grammar page's new
  topic "Pronunciation" finds them. Brazilian forms are named as Brazilian, never taught as the norm. Written by AI
  and reviewed by AI agents acting as native European Portuguese teachers (and native German speakers for the
  German), not yet by a person; the Sources page says so. A server that installs Portuguese gets both, and the Grammar page lists each under
  its own name.
- **German search and typing without ä, ö, ü, ß.** Search ignores capitals in German (and the other languages written
  with an alphabet): `haus` finds Haus, and from two letters it also finds the words you begin (`hau` finds Haus and
  Haut, the shortest first). In German, ae, oe, ue and ss stand for ä, ö, ü and ß, in search (`Strasse` finds Straße)
  and in typed answers on reverse, cloze and dictation cards and in sentence dictation, so a Croatian keyboard can
  answer. A reverse card of a German noun also takes the noun with its article (`das Haus`), and only the right one.
  The device's offline search does the same.
- **der, die or das, and gender colours (#429).** A new Practice drill for German asks the article of the nouns you
  study, each on its own schedule. German nouns are shown in their gender's colour in the dictionary, the reader's
  word card and on flashcards (der blue, die orange, das green, each also with its own underline), with a switch
  under Settings → Visual aids.
- **German conjugation and declension tables, and case colours (#429).** A German word's page now shows its forms
  under its meanings: a noun's declension in all four cases with its articles, a verb's present, Präteritum, Perfekt
  and Konjunktiv II (where German Wiktionary has the full table; otherwise ich, du and er/sie/es in the present), its
  imperative, past participle and haben or sein, and an adjective's comparative and superlative. With the new **Case
  colours** switch (Settings → Visual aids, on by default) each case row has its own colour. The tables come with
  updated German dictionary packs.
- **Practice for German.** German workspaces now get the Practice area with sentence dictation and translation
  exercises (AI-reviewed, with your AI key), which were offered for Chinese and Japanese only.
- **Words without meanings, and meanings one language at a time (#710).** A dictionary pack can now hold a
  language's words with their stress, grammar and tables and no meanings, and a meaning pack can add a word's senses
  in one language to them. A word whose dictionaries give it no meaning now says "No meaning in English yet" (in the
  interface language) instead of showing an empty card. A word's page shows Russian declension and conjugation tables:
  six cases, an adjective's genders and short forms, a perfective verb's future and the past by gender.
- **Russian word pages and cards (#721).** A Russian word's page names its grammar under the headword: a noun's
  gender (in its colour with **Gender colours** on, masculine blue, feminine orange, neuter green), whether it is
  animate, singular or plural only or indeclinable; a verb's aspect, with its aspect partner as a link (говори́ть →
  сказа́ть) where the dictionary pairs the two both ways. Its declension or conjugation tables show the stress on every form, the six case rows in their colours
  with **Case colours** on (instrumental blue-violet and prepositional brown are new), a note under the past on its
  gender agreement and, for an imperfective verb, one on the future with бу́ду. The Forms section of every word page (German
  and Portuguese too) is now folded until you press **Show forms**. Cards show a Russian word's gender or aspect as a
  small mark beside it (m, f, n, m/f, pl; impf, pf). "No meaning in … yet" names the workspace's meaning language. In a Russian
  book, the Reader's Display tab offers Font again: the app setting, Sans (PT Sans) or Serif (PT Serif).
- **Russian drills (#722).** Practice has three drills for Russian, built from the words you study: **Noun gender**
  (masculine, feminine or neuter), **Aspect pairs** (pick a verb's partner of the other aspect, говори́ть → сказа́ть,
  from a list of 100 common pairs) and **Case endings** (put a noun into a short sentence such as Э́то для ___. by
  choosing its form). Their pairs and sentences were reviewed by agents acting as native Russian teachers, not yet by a
  person.
- **Portuguese drills (#746).** Practice has three drills for European Portuguese, built from the words you study:
  **Noun gender** (o or a), **Plurals** (nouns in -ão, -l and -m: o cão → os cães, o papel → os papéis, o homem → os
  homens) and **Verb forms** (the present, preterite and imperfect for eu, tu, ele, nós and eles). Their word lists and
  person cues were reviewed by agents acting as native European Portuguese teachers, not yet by a person.
- **Russian example sentences (#720).** Two new packs, `ru-sentences-tatoeba-en` and `ru-sentences-tatoeba-de`, put
  Tatoeba's Russian sentences under the words they use, with an English or a German translation (one pack per
  language; the German one comes with German meanings), each credited to its owner. A sentence is filed under the
  dictionary form of each of its words through `ru-forms` (пьёт under пить), at most five a word, shortest first; a
  word that could belong to two words, or a name such as Том, is left out of the filing. The sentences shown for the
  most frequent words are reviewed by agents acting as native Russian teachers before the packs are pinned (not yet
  a person). Administrators: the packs become available once their zips are pinned (`make data`); a sentences pack may
  now name its translations' language (`glossLanguage`), and a sentence group may name the entry key it belongs to.
- **Russian in the Reader and lookups, with every inflected form (#716).** Pointing at a Russian word in the Reader,
  in the browser add-on or in a lookup now finds its dictionary form: книгами finds книга, пошла пойти, лучше хороший,
  and a form that belongs to two words (стали: сталь, стать) lists both; the popup names the form ("instrumental
  plural"). It needs the new `ru-forms` pack, a form index built from OpenRussian's tables and OpenCorpora's
  dictionary (CC BY-SA). Administrators: a new pack type, **Word forms** (`lemma-forms`), appears under Server admin →
  Packs; without such a pack Russian is not looked up at all. The `ru-forms` pack becomes available once its zip is
  pinned (`make data`); a full index takes a few hundred megabytes of the database.
- **Russian stress in the text (#719).** The Reader draws a stress mark over the stressed vowel of each Russian word
  (кни́гами, пошла́); **Display → Stress marks** chooses Never, Always or Smart (no marks on words you know), and a
  Russian workspace starts with Always. A word whose form can be stressed two ways (ру́ки / руки́, за́мок / замо́к) gets no
  mark, and the lookup lists each with the forms it is. The lookup popup, a word's page, search results, cards and
  example sentences show the word with its stress, and ё always. The marks are drawn, not written into the text:
  copying Russian text gives it without them. Cards no longer offer the stressed word as a reading hint on reverse,
  dictation and cloze cards (it was the answer), and sentence dictation ignores stress marks you type.
- **Russian words and meanings, as data packs (#710).** A new `russian-packs` workflow builds three packs from
  OpenRussian's export (CC BY-SA 4.0): `ru-words`, about 58,700 Russian words with their stress, grammar (gender,
  animacy, aspect and partner) and declension and conjugation tables, and no meanings; and one meaning pack per
  language, `openrussian-en` and `openrussian-de`, which add English or German meanings to those words. Agents acting
  as native Russian teachers checked the stress of the most frequent words (not yet a person). Administrators: the
  packs become available once their zips are pinned (`make data`).
- **Corrected Russian meanings (#778).** Agents acting as native Russian teachers read the English and German
  meanings of the 2,000 most frequent Russian words, but no person has reviewed them yet. The `openrussian-en` and
  `openrussian-de` packs now leave out wrong glosses (a necklace on краси́вый, Uzbek on говори́ть), and vulgar, slang
  or derogatory meanings are labelled and come after the neutral ones (име́ть: haben, besitzen, then "(salopp) bumsen"
  …), never first. They also fix typos and add missing core meanings such as его́ "his" and всё "everything". The corrections
  live in a file the build reads; OpenRussian's text is not edited.
- **Russian words under the right part of speech (#842).** About 185 words that OpenRussian files under the wrong
  part of speech now show as what they are: adverbs such as до́низу no longer appear as adjectives, and nouns such as
  виндсерфинг get their gender. Agents acting as native Russian teachers decided each one, not yet a person.
- **Better first meanings on Russian cards (#799).** Agents acting as native Russian teachers, and for the German
  native German reviewers, checked the first meaning of every card of the Top 2000 and the A1–B1 levels in English and
  German (not yet a person): нога́ now leads with "Bein", гуля́ть with "go for a walk", муж with "Ehemann", па́спорт
  with "Pass"; stray articles and garbage are gone from the first meaning. Glosses that are themselves offensive
  (German „Neger“ on негр) stay, labelled „diskriminierend“ or "offensive" and after the neutral word („Schwarzer“).
  German Wiktionary meanings tagged as a slur are now labelled „diskriminierend“ instead of „beleidigend“, so they get
  the slur tag. Administrators: the packs change once their zips are pinned again (`make data`).
- **Russian words from Wiktionary fill the gaps (#717).** The `russian-packs` workflow also reads English and German
  Wiktionary (via kaikki.org, CC BY-SA 4.0): the rarer OpenRussian words that had no stress mark get Wiktionary's
  stress where it gives one; `ru-words-wiktionary` adds the words OpenRussian lacks, with their stress, grammar and
  tables; and `enwiktionary-ru-en` and `dewiktionary-ru-de` give English or German meanings to words that had none in
  that language (about 12,700 words had no English meaning). Administrators: the packs become available once their
  zips are pinned (`make data`).
  Swear words, slurs and vulgar meanings are kept, labelled in front ("(vulgar)", "(vulgär)") and after a word's other
  meanings; slang meanings are labelled and keep their place (#783).
- **Top 500, 1000 and 2000 for Russian (#715).** A new pack, `ru-frequency`, ranks Russian words by how often they
  occur in film and TV subtitles (Hermit Dave's FrequencyWords list, CC BY-SA 4.0), each form counted for its
  dictionary word through `ru-words`' tables. With it installed, a Russian workspace offers the same Top 500, 1000 and
  2000 decks as Chinese, Japanese and German (no app update needed). Agents acting as native Russian teachers checked
  the decks (names, мат and words that only borrowed another word's count are left out; not
  yet a person). The `russian-packs` workflow builds it with the other Russian packs.
- **Russian level decks A1–C2 (#718).** A new pack, `ru-levels`, puts about 5,200 Russian words into levels A1 to C2:
  OpenRussian's own levels, labelled "OpenRussian levels (not official ТРКИ levels)". With it installed, a Russian
  workspace shows the six level decks under Ready-made decks and level badges on words (no app update needed). Agents
  acting as native Russian teachers moved 370 words: basic words OpenRussian placed high (быть, кни́га, молоко́, the
  months, numbers and colours) now sit at A1 or A2, and rare or military words moved up (not yet checked by a person).
  The `russian-packs` workflow builds it once the export is uploaded to the `data-2026-12-21` pre-release.
- **Russian theme decks (#726).** Ready-made decks now has a third kind of deck besides the level and Top decks:
  theme decks from a new kind of data pack. The bundled `ru-decks` pack gives a Russian workspace eight of them:
  survival words, numbers, family, food and drink, verbs of motion, 100 common aspect pairs, and false friends for
  German and for English speakers. Each deck shows its licence and a short note; adding one makes an ordinary deck that
  says where it came from. Unlike level decks, theme decks give words no level badge. The lists, and the meanings their
  words show (above all the false friends' meanings), were reviewed by AI agents acting as native Russian teachers
  and, for the false friends, native German and English speakers, not yet by a person. Administrators: deck packs are a
  new pack type (`decks`) in Server admin → Packs; the Russian decks need the `ru-words` and meaning packs, and the
  meaning corrections reach a server with the next build of the Russian packs.
- **Settings → Appearance and Easier reading save each change as you make it** (no **Save** or **Discard changes**
  any more). On a phone the Save button sat far below the themes, so going back right after picking a theme quietly
  returned to the old one.
- **Home no longer flickers when you switch workspaces.** The start card ("How would you like to start?") and the
  count on **Study all** stay put while they are worked out again, and the app keeps Home's last numbers for each of
  your recent workspaces (not only the last one), so after a restart, switching to another workspace shows its streak,
  goal and summary at once instead of an empty page that fills in.
- **Fast keys in a study session grade the right cards.** A reveal or grade key pressed while the last grade was
  still saving was dropped, so with quick typing every later grade landed one card off. Such keys now wait and go to
  the next cards in order; after a grade that fails to save they are dropped with it.
- **The Docker image reports its commit as the app version** (problem reports, the offline cache's name) instead of
  `nogit`: the image's web build takes it from the `COMMIT` build argument.
- **A toned pinyin search over many results says what it checked.** `shi4shi2` showed its 2 matches under "Showing the
  first 50 results"; it now says only the first 50 dictionary results were checked for that reading.
- **Smaller fixes:** pages no longer shift sideways when their scrollbar appears; the Server admin totals keep their
  space while they load, so the tiles below do not move under the pointer; the reader's tab titles and the Graded
  readers tab are translated; the journal editor no longer shows a stray character count under the review count;
  the Japanese flag keeps a visible edge on light themes.

- **Leech rescue.** A card you keep failing can now get something other than more reviews: **Rescue it** after the
  leech line in a session, or the leech's panel in the card browser, offers a memory hook written by your AI provider
  (kept as your note on the word), cards for the word's characters, a rest of 3, 7 or 14 days, or a fresh start
  without the `leech` tag.
- **A weekly board for your groups.** A group's new **Board** tab is a small leaderboard of the members who join it:
  days studied, reviews and study minutes, this week or last. Joining is your choice, per group, and mutual (you see
  the others only while you show your own week); it shows numbers only, never what anyone studied.
- **The activity heatmap shows all activity.** The row of per-type tabs (Card reviews, Reading, Journal, ...) above
  the heatmap is gone: every activity type always counts. A type you had hidden counts again.
- **Pinyin search ranks your tones first.** A Chinese search for a word with tone numbers or marks (`shi4shi2`,
  `wo3men5`, `shìshí`) now finds the words with those tones even when many words share the spelling, also offline;
  `0` works as the neutral tone (`wo3men0`), and a syllable without a tone matches any.
- **Community achievements.** Progress → Milestones has a new **Community** area: friends made, claps on the
  milestones and decks you share, people who imported your decks, and group challenges joined and completed. It
  appears when your account may use the social features.
- **A full achievement list.** Progress → Milestones now lists every milestone you can earn in the workspace,
  reached or still locked, grouped by area, each with a bar toward its next step; open one to see every step and its
  date or progress. Fifteen new kinds join them: grammar lessons, drill answers, card types tried, listening,
  speaking, dictation and writing reviews, texts read, reading days, perfect weeks, and the badges Weekend warrior,
  Big day, Early bird, Night owl and Comeback. The first visit after the update shows one card with what you had
  already earned.
- **A word's sentences feed one Build the sentence card.** The card shows a different example sentence each time it
  comes up, taking turns among the word's first eight sentences, your newest own sentences first (saved from the
  reader, typed on the word's page, kept AI examples), so a sentence you add joins the turns. "Save this sentence" in
  the reader now adds the sentence to the word instead of making a new card per sentence; cards made that way before
  keep their sentence. Your own sentences now also come first on the word's page.
- **Grammar lessons link their key words.** A lesson shows the dictionary words it is about, the word's page lists
  its grammar lessons, and once you pass a lesson its key words get no new Build the sentence or Fill the gap card:
  the grammar review practises them. The Chinese and Japanese grammar packs (version 1.1) name their key words;
  run the bundled re-seed after the update to get them.
- **Report a problem from the app.** Settings → Report a problem (also on the error page and in the browser
  add-on's panel) lets anyone on your server tell you about something that does not work, wrong content or an idea,
  without a GitHub account. With their consent the app's details go along (version, browser and system, window
  size, languages and the last errors, scrubbed; never the account or study content), and **Your reports** shows
  what became of each. Administrators read them under Server admin → **Problem reports** (open, filed with the
  issue's address, closed), export them as one Markdown file for an AI, or make a **reader key** so an AI agent can
  list them and mark them filed itself ([Problem reports](https://github.com/Elaktrato/qinqin/wiki/Problem-reports)).
- **Setup asks how you want to study.** A new account picks one or more goals (learn words, read real texts, listen
  and speak, write) and only those study modes start on, so the app is calm at first; **Choose each one** lists every
  area, card type and Practice drill. A last step picks light or dark and a theme, shown live. Practice drills can now
  be hidden one by one in a workspace (Settings → Features → Practice drills). **Use AI features** (Setup, and
  Settings → Features) switches off everything AI-powered for those who would rather not use AI.
- **Translations by people:** the interface is translated and reviewed through pull requests (GitHub's file editor
  works from the browser), and `docs/i18n/<lang>/reviewed.json` records which strings a person who reads the language has checked
  (`node scripts/i18n-review.mjs status` in `apps/web` shows how far each language is;
  [Translating qinqin](https://github.com/Elaktrato/qinqin/wiki/Translating-qinqin#translating-and-reviewing-through-pull-requests)).
- **Audio files and automatic subtitles on the video page.** Read → Add text → **Watch a video or listen to audio
  with subtitles** now plays audio files too, such as a downloaded podcast episode (.mp3, .m4a, ...), with the same
  clickable subtitle bar, lookups and cards. Without a subtitle file, choose **Write them automatically**: your speech
  recogniser (OpenAI, Gemini or a Whisper endpoint, the same one that checks your pronunciation) writes the lines.
  The file stays on your device; its sound is sent in pieces of up to 30 seconds and kept nowhere. Up to 2 hours for
  an MP3, 30 minutes for other files. The times of the lines are estimated.
- **Talk out loud with the conversation partner.** In Journal → Talk with the AI, **Speak your reply** records up to a
  minute, has the provider that checks pronunciation write it down into your message to check and send, and the
  partner's answer to a spoken message is read aloud; every reply has a play button (new route
  `POST /api/hearing/transcribe`).
- **Sentence dictation.** Practice has a new drill: it plays the sentences you saved (in the reader, a video, a
  grammar lesson or a conversation), you type what you hear, and **Check** marks each word heard or missed. Every
  sentence has its own schedule like any drill item, and the cards of the words you missed come up in your next
  reviews. It needs a voice for the language (the device voice, the AI voice or the server's natural voice).
- **Kanji Kentei levels for Japanese.** A new bundled level list groups kanji by the 12 levels of the Kanji Kentei
  (漢検), 10級 to 1級, for the character map's Group by, badges and search filters. 10級 to 2級 follow the 2020
  tables; 準1級 and 1級 are unverified, as the test publishes no free full list for them. An existing server gets it
  with `qinqin seed`.
- **Listening drills: hear the tones and hear the pitch.** Practice has two new drills that play a word with no text.
  In Chinese, mark the two tones you heard (the tone pairs' words and patterns, scheduled apart); in Japanese, pick
  the pitch-accent pattern among those of the word's length (needs a pitch-accent pack; heiban and odaka count for
  each other, since alone they sound the same). Both count as practice in goals, the heatmap and the weekly summary
  ([Practice and drills](https://github.com/Elaktrato/qinqin/wiki/Practice-and-drills)).
- **Time this week as a pie.** On Progress → Overview, **Time this week** has a Bar · Pie switch; the pie shows
  the same areas with the same legend, and the browser remembers your choice.
- **A weekly coach.** Your week (Progress → Your week) now ends with **Next week**: a short plan from your own
  data, the new words a day your study plan needs (or the study days to aim for), your leeches, the mistake notebook
  and the kind of mistake your journal had most this week, each with a link. With an AI provider, **Write it up with
  AI** turns it into a short note in your interface language.
- **Progress shows recall by card type and words known over time.** Progress → Overview adds the recall of the last
  30 days for each card type (so you can see that listening cards slip more than word cards) and a line of the words
  you knew at the end of each of the last 12 weeks. The 30-day review forecast stays under Progress → Forecast.
- **Stories from your due words.** **Story** on the library page has your AI write a short graded story around the
  words you review next (up to 12, soonest due first, untick any; a level and an optional topic). It is saved as a
  text of your library and opens in the reader, with lookups, read-aloud and comprehension questions.
- **News and feeds in the reader.** Follow news sites and blogs through their RSS or Atom feeds (**News** on the
  library page): a built-in list of Chinese and Japanese news and reading sites with a rough level (Beginner,
  Intermediate, Advanced) and a level filter, your own feeds per workspace (any feed address, or a site that links to
  one), and **Read** to open an article as a library text with lookups, highlights and Read next. The server fetches a
  feed only when you open it, through the same network guard as the web page import; reading feeds needs **Upload
  books and texts**.

- **Dictionaries in your own language.** A dictionary pack can now give its meanings in a language other than
  English (its `glossLanguage`: a Japanese–German or Japanese–Spanish JMdict, HanDeDict for Chinese–German). Such
  dictionaries come first for people whose interface language they match, then English ones, also for the one meaning
  on cards, lessons and search rows, until you order your dictionaries yourself (the meaning the server picks for
  starter decks, characters, search hits, compounds, homophones, the measure-word drill, the card browser's search
  and a card export's meanings follows your interface
  language too, a workspace's own included; AI examples and translations are given English meanings first, as they
  ask for English translations); a
  Yomitan dictionary's meaning language is the one its file names. Setup asks which language the meanings should be in
  when a language's dictionaries offer more than one, and Settings → Dictionaries names each one's meaning language.
  The packs themselves come later (contract 191, migration 137).
- **German and Spanish dictionaries, built.** A new `gloss-packs` workflow builds JMdict with its Spanish or German
  meanings (`jmdict-es`, `jmdict-de`) and HanDeDict (`handedict`, Chinese–German) as data packs, each with its licence
  and credits; they ship once their zips are published.
- **The interface in Spanish.** qinqin now speaks español: the web app, the server's mails, the Android widget and
  shortcuts, and the Android first-run screen. A browser or phone set to Spanish gets it by default; anyone can choose
  it in Settings → Account (Interface language) or per workspace, where the languages are now listed with a capital
  (Español). Translated and reviewed by AI agents acting as native teachers; no person has reviewed it yet
  (`docs/i18n/es/`).
- **Ancient script forms of characters (#312).** A character's page (and its card in a course lesson) shows, under
  its origin, how it was written in oracle bone, bronze, seal and clerical script, as far as Wikimedia Commons' Ancient
  Chinese characters project has drawn it, each with its period, author and licence. The drawings take the theme's
  text colour. They come as the new data pack `glyph-forms`, downloaded like the other large packs (`make data`, the
  image's data stage); Sources lists the credits.
- **The interface in Simplified Chinese (#146).** qinqin now speaks 简体中文: the web app, the server's mails, the
  Android widget and shortcuts, and the Android first-run screen. A browser or phone set to mainland Chinese gets it
  by default; anyone can choose it in Settings → Account (Interface language) or per workspace. Translated and
  reviewed by AI agents acting as native teachers; no person has reviewed it yet (`docs/i18n/zh-Hans/`).
- **Was it understood? (#430).** After a speaking take, **Check if it was understood** sends the take to a speech
  recogniser and shows what it heard, unit by unit, with the sound that differed where it can tell (pinyin initial,
  final and tone; Japanese long vowels, っ, ん and voicing) and a short tip. It uses OpenAI or Google Gemini with your
  key, the server's AI key, or a Whisper server your administrator adds as a custom endpoint with the new
  **Transcription model** field. The provider is named before anything is sent; qinqin keeps nothing of the take
  (the provider's own data policy applies) and the text you meant is not sent. Transcriptions have their own limit (120 an hour). Research notes for real sound-level
  scoring: [Pronunciation scoring research](https://github.com/Elaktrato/qinqin/wiki/Pronunciation-scoring-research).
- **Sign in with GitHub, Discord or X (#343).** Server admin → Sign-in has a **Service** choice when adding one:
  OpenID Connect as before, or GitHub, Discord or X, which need only the client ID and secret of an app registered at
  the service. They follow the same rules as the other sign-in services (linking only while signed in, new accounts
  only where allowed, qinqin's own second step unless trusted); their tokens are revoked right after reading the
  account.
- **German and Japanese read more consistently.** Every string of both interfaces was checked again: 95 German and
  122 Japanese texts now use the same terms as the rest of the app (two-factor sign-in, sign-in services, „Deck“,
  ログイン, インポート and others), and a few that were wrong or clumsy were fixed, among them the PDF and photo
  lookup texts, the natural voice and the e-mail that confirms an account change. **Check my understanding** in the
  Reader now shows its translations and explanations in the journal's explanation language (the Journal page's
  settings) instead of always in English.
- **AI explanations start in your interface language.** Until you choose an explanation language in the journal's
  settings, the journal, translation practice and **Check my understanding** explain in your interface language
  (German, Spanish, Croatian, Japanese or Simplified Chinese when the interface is in one of them) instead of English. A language you chose stays.
- **German: one word for each thing.** The German interface now always says „API-Schlüssel“ (no more
  „KI-Schlüssel“), and an account that was turned off, by an administrator or for being unused, is always „gesperrt“
  (the inactivity steps, their log lines and the e-mails used to say „deaktiviert“).
- **AI provided by the server, with monthly budgets (#342).** An administrator can store one AI key for the server in
  Server admin → AI and let chosen groups use it (the new group permission "AI from the server", off by
  default): their members need no key of their own. Monthly limits of calls and tokens can be set per person, per
  group and for the whole server, and the page shows this month's spending. Learners see in Settings → AI that their
  AI comes from the server, their budget, and that their text goes to the provider through the server's account. A
  learner's own key still comes first and never counts toward a budget.
- **Your server's own name, logo and legal pages (#339).** Server admin → Branding sets a name, a logo and an accent
  colour for the sign-in screens, the browser tab (next to qinqin) and the mails, and holds the terms of use, privacy
  policy and imprint, in each interface language. They are linked from the sign-in screens and the account menu. An
  administrator can require acceptance of the terms: new users accept them when they sign up, and everyone else,
  including people already signed in, before they can go on using the app, again with each new version of the terms.
- **Sign-ups through a sign-in provider wait for approval, and provider groups can map to qinqin groups (#379).** With
  registration set to “With approval”, signing up through a provider that allows sign-ups now puts the person in the
  sign-up queue like a password sign-up, instead of refusing them; approving links the new account to the provider.
  Each provider can name its groups claim and a list of rules: an exact group value at the provider gives a qinqin
  group or the server administrator role when the account is made. Only the listed values do anything, and an approval
  never makes an administrator.
- **The Android app no longer closes when Google Play services restarts (#770).** The app used to load its emoji
  font from Play services at start, and Android closes every app that does so whenever Play services restarts or
  updates; on a phone this looked like a random crash. The app now loads no font from Play services; emoji look the
  same, as the page draws its own.
- **The Android app works offline on a plain-http server (#456).** On a server reached over plain `http://` on
  your own network, the app now runs the web app built into it, which Android lets keep its files and your cards
  offline: it starts, studies and looks words up without the server, as on an https server. It signs in with a
  session token instead of the cookie and follows the app's version, so update the app with the server. An https
  server is unchanged. An app that already used such a server (or was installed before this version) moves over once nothing waits to be sent and it keeps no file only on the phone (Reader photos
  or PDFs, second subtitles, video line clips, kept recordings), the next time it
  starts; you then sign in once more. Servers allow the app with the new `QINQIN_APP_ORIGINS` (on by default; `none` turns it off).
- **A German or Japanese interface starts with less to download (#592).** The app no longer waits for the English
  texts (about 140 KB compressed) before it starts, except as a fallback for a language that is missing some texts.
- **The browser add-on downloads less in every tab (#595).** Each open page used to download your whole study
  history (every card and every review of the workspace) as soon as it loaded. Now a page reads it only when you first
  look up a word there, which the popup's word state needs; a page you never look anything up in downloads none of it.
- **The repository no longer carries the large data files (#421).** The dictionaries, example sentences, frequency
  list, pitch accents and KanjiVG parts are now zips on `data-*` releases, each with its licence and attribution
  inside, pinned by SHA-256 in `plugins/data/remote-packs.tsv`. Nothing changes for servers: the image downloads and
  checks them when it is built and still seeds offline. From a checkout, run `make data` once before seeding or
  testing. A server without internet can install a pack's zip in Server admin → Packs (**Upload a pack**).
- **Syncing applies all of a device's changes or none of them (#587).** When the server failed partway through a sync,
  part of what a phone or browser sent was saved and the rest was not. Now a sync is saved whole or not at all, and the
  device simply sends it again. Large syncs are also faster.
- **An older version no longer starts on a newer database.** Starting a qinqin on a database a newer version has
  migrated (an older image put back after an update, before its backup was restored) used to serve it as if nothing
  were wrong, writing rows the newer schema reads differently. The server and `qinqin seed` now refuse to start and
  log which migration they do not know; restore the backup made before the upgrade, or run the newer image again.
  v0.13.0 and older do not have this check.
- **Word lists and sentences are built after Setup, without a restart.** On a fresh server that picked Russian (or
  several big languages) in Setup, the frequency, level and sentence lists of some languages stayed "never built" in
  Health until the next restart: the packages built while the large Russian import held the database failed and
  were not tried again. Setup, Packs → Languages (install or remove) and Updates → "Run seed" now rebuild what is
  missing once they finish.
- **A restored server no longer takes over the old server's off-site backups (#579).** A server backup now turns
  scheduled off-site backups off in its copy of the database, so a restore on a second machine does not write to the
  same storage and delete the old server's backups. Server admin → Backups says so; turn the schedule on again there
  when the restored server replaces the old one.
- **`QINQIN_PUBLIC_URL` is the public address for everything (#578).** Links in mails and push reminders, and the
  Health page's public URL check, now use `QINQIN_PUBLIC_URL` when it is set, as passkeys already did; the public URL
  of the email settings is the fallback. A fresh server with `QINQIN_SECRET`, `QINQIN_PUBLIC_URL` and a first backup
  now shows a green Health page.
- **Faster database reads (#585).** The server now keeps the database statements it runs most often ready on each
  connection instead of preparing them again for every request. Small reads, which most requests are, take about a
  quarter of the time they did.
- **A faster friends page (#589).** The "new cards today" number a friend shares no longer reads their whole review
  history (about 160 ms at 100,000 reviews, now under 1 ms), and the friends list asks the database about a third
  less per friend. The update adds one database index, built once at the first start (it can take a few seconds on
  a large server).
- **Faster English search in the dictionary (#588).** Searching by meaning (an English word in a Japanese or
  Chinese dictionary) now looks the word up in a full-text index instead of reading every entry of the language: on
  the full JMdict a search such as "water" takes about 10 ms instead of 150 ms, and one with no match under 1 ms.
  The results and their order are the same. The update builds the index once at the first start (a second or two
  for the full JMdict) and it takes about 13 MB of disk for it.
- **A failing background job no longer stops the server (#596).** The janitors and the other jobs that run on a
  timer (session and photo clean-up, reminders, held pushes, announcement mails, the inactive account policy, the
  off-site backup schedule, the rule-table watch, the upload sweeper) now share one loop. If one pass of a job
  crashes, the server logs it with the details and the job runs again at its next interval, instead of the whole
  server exiting.
- **Deleting a group clears its accepted-correction notices (#591).** A member's inbox no longer keeps "your
  correction was accepted" items for a deleted group's corrections, which opened nothing and named the gone group.
- **Card browser fixes (#593).** The undo toast always closes again after you use Undo. Switching workspace during a
  bulk change no longer shows the old workspace's cards or its undo, and a saved filter you pick right after typing
  in the search field is no longer replaced by what you typed. A saved filter stored while you switch workspace stays
  with its own workspace.
- **Android app: a voice you install shows at once (#594).** After Settings, Audio, Open voice settings, coming back
  to the app asks the phone again: a Chinese or Japanese voice installed there is used without reloading the app.
  Checking which voice the phone has also no longer runs on the screen's thread.
- **Android app: re-planning reminders reschedules only what changed (#594).** Opening the app, or coming back to it,
  re-plans the study reminders; this used to cancel every reminder and schedule them all again. Now only the
  reminders whose time or text changed are rescheduled, in one step. Re-planning still removes the reminders already
  showing, so no old count stays in the shade. With an older app version the reminders are re-planned as before.
- **A smaller Android app.** The release APK is now shrunk (R8 removes the unused library code and resources). The
  emulator check in CI runs a build shrunk the same way, so a part the app needs that the shrinking removed fails there.
  The release script also keeps the shrinking's mapping file (`dist/qinqin-<version>-mapping.txt`), which turns a crash
  report from that APK back into readable names; keep it, it is not uploaded.
- **Less offline storage for the interface languages (#592).** The app used to save the texts of every interface
  language for offline use (about 0.6 MB each). It now saves only the languages this device used in the last 30 days;
  another language downloads the first time you switch to it online and then works offline too.

- **Home's streak strip is full width again.** The 28 days under the streak had shrunk to a narrow column of dots
  with a squashed lotus in some browsers; they spread over the row again.
- **The Study all switches no longer flicker in a level session.** Each switch read the level again, and while it
  loaded every card type showed for a moment; the level is now read only when it changes.
- **File sizes read the same everywhere.** The app showed sizes three ways (KB counted in 1,024s in Settings → App,
  KiB on the Your data page, kB in Server admin). Every size now uses decimal units in your interface language's
  number format (`1.5 kB`, `136 MB`, German `1,5 kB`), with one decimal under 10 and whole units above.
- **Accessibility.** The grade buttons are named by what they show ("Good 10m"), so voice control finds them by
  what you see; screen readers still hear the next review and the key after it. The Settings and admin screens'
  headings follow the page outline (no level skipped), the Sources tables and the conversation partner's topic ideas
  no longer share a region name with their section, and the course roadmap fits a 320 px window (400 % zoom)
  without scrolling sideways. CI now fails on any axe finding (best practices and label-in-name included), audits
  the states a page load never shows (both sides of the cards, the study window, the lookup popup and sheet, menus)
  and the browser add-on's pages.
- **Writing cards can be typed.** For a learner who cannot draw (keyboard only, a screen reader, low dexterity),
  Settings → Study → More study options → **Writing cards** → **Type the word** answers every writing card by typing
  the word with a keyboard or an input method; **Type instead** switches a single card before a stroke is drawn, also
  when the pad could not load the first character. Each character is checked and the answer marks the wrong ones. A new wiki
  page, [Accessibility](https://github.com/Elaktrato/qinqin/wiki/Accessibility), lists what qinqin offers, how to
  study without a mouse and the known limits.
- **Group members can switch milestone sharing on in a quiet group.** The way to **Your sharing** showed only once
  the group had shared milestones, so in a new group nobody but its admins could start sharing. The group page's
  **Milestones** (formerly **Latest**) now always has a **Your sharing** row that opens straight on the switches.
- **Every API route is documented, generated from the code.** The new wiki pages
  [API endpoints](https://github.com/Elaktrato/qinqin/wiki/API-Endpoints) and
  [API types](https://github.com/Elaktrato/qinqin/wiki/API-Types) say what each route does, who may call
  it, and the JSON it reads and answers, and `docs/api/openapi.json` is the same as an OpenAPI 3.1 document for API
  clients, code generators and viewers. Both are generated from the route table and the handlers' doc comments, and
  CI fails on a route without a description.
- **Reader sources only in your language.** Browse graded readers and public-domain texts shows only the sources
  that hold texts in the workspace language, so Aozora Bunko appears in Japanese workspaces only.
- **Look up from a photo when the connection drops (#765).** If the connection went just as the page learnt what
  the server can read, the page threw that answer away and kept **Read the text** off until the device was back
  online. It now keeps it: the read is offered, and says it needs the server.
- **Imported decks show on the deck list at once (#806).** A deck imported from Anki could stay missing from the deck
  list until the page was reloaded, when the app's own refresh ran in the same second as the import. The app now keeps
  refreshing until it has read past the moment of the import.

- **A large Anki import or restore shows up everywhere at once (#806).** An import or a restore that wrote for more
  than 30 seconds could commit cards, decks and reviews after an open tab or device had already synced past them,
  so that tab did not show them until its next full sync (within about 5 minutes, or on a reload or sign-in).
  Nothing was lost on the server. Syncs that run while such a write is in progress now wait for it. If imported or
  restored cards seem missing on a device, reload the page or sign out and in again: that syncs everything anew.

## Security

- **The dictionary needs a sign-in.** Looking words up, searching, entries, the character and part lists, grammar
  lessons, level word lists, starter sets and handwriting shapes now answer only to a signed-in user (or an access
  token, as before), so a stranger can no longer use your server as a free dictionary. The sign-in page, the legal
  pages and Sources (the credits) work signed out as before.

- **The version is hidden from strangers.** A signed-out visitor no longer sees which qinqin release a server runs
  (`GET /api/version` names it only after sign-in). Settings → About still shows it, and the Android app's first-run
  screen now says "Found a qinqin server" without a version.

- **Post-quantum passkeys (#423).** Adding a passkey now offers the post-quantum ML-DSA-44, ML-DSA-65 and ML-DSA-87
  signatures first, so a phone, security key or password manager that supports one makes a quantum-safe passkey; every
  other device makes the same passkey as before. Existing passkeys keep working. Few devices offer ML-DSA yet.

- **Third review of the whole app** ([`docs/security/review-v0.14.md`](../security/review-v0.14.md)): no high
  findings, 2 medium and 3 low, all fixed. Yomitan dictionaries with a row over 2 MiB are refused (no real dictionary
  comes close), and a row keeps its first 256 glosses. The host update agent now refuses a shared directory that is a
  link or sits inside a directory the container owns: keep it outside the data volume, as the install steps show
  (`/srv/qinqin/updates`).

- **Import limits.** Every library import (a file, a paste, a web page, an epub upload) now takes your one import slot: while
  another import of yours runs, a new one is refused with "another import is running". One tag or text run of an epub
  chapter is at most 4 MiB. A web page is not imported (nor read for its feed) when one
  element has more than 64 attributes, the page more than 200,000 tags or one tag or text run over 4 MiB; a feed
  is not read when an element has more than 64 attributes, an item more than 256 child elements or elements nest
  more than 128 deep, nor a feed in UTF-16 or ISO-2022-JP or one that declares a second encoding. A text or PDF over 500,000 paragraphs or 2,000 chapters, or a subtitle file over 2,000,000 cues, is refused as
  soon as it passes them. Real books, pages and feeds stay far below these.
- **Problem-report reader keys.** Making a reader key asks for your password (or passkey) like other administrator
  actions. **Sign everyone else out now** (with required two-step sign-in) also revokes every reader key, and a key
  is deleted once the administrator who made it is no longer an administrator (demoted, disabled or deleted).
- **Older spellings in the Reader** are looked up only in the dictionaries you can see.

- **Hardening from the threat model:**
  - *Android:* moving to a new phone no longer copies the app's data, the saved server and the signed-in session
    included (#581). From Android 12, turning off backups no longer covered device-to-device transfer. Sign in again
    on the new phone.
  - *Audit log:* installing a pack (uploaded, staged or fetched), adding a study language, adding or changing a shared
    AI endpoint, switching natural voices on or off, and a group admin removing a shared book or adding or removing a
    group dictionary are now in the audit log (#583). A test keeps every new admin route in it, or says why not.
  - *Host update agent:* with [cosign](https://docs.sigstore.dev/cosign/system_config/installation/) installed on the
    host, the agent checks the image's signature in the registry before it changes anything (a release tag must be
    signed by qinqin's release workflow at that tag, `latest` by a run on `main`), refuses one that fails, and pulls and
    starts the digest it checked (#582). `VERIFY_SIGNATURE=require` in `/etc/qinqin-update.conf` refuses updates without cosign.
    **Upgrading:** copy the new `qinqin-update.sh` to `/usr/local/sbin/`; with cosign installed the agent no longer
    goes back to a release before v0.11.0, which was not signed.
  - *Non-root server:* the server no longer runs as root in the container but as the user `qinqin` (uid 10001, #574).
    **Upgrading:** nothing to do for the data volume: at the first start the container gives `/data` to that user
    (and the directories `QINQIN_BACKUP_LOCAL_DIR` and the host agent's shared directory, with the `qinqin-backup-*`
    archives in the first), then drops to it; the log says how many entries it changed. Files you mount for the
    server, such as a `QINQIN_*_FILE` secret, must be readable by uid 10001 (on the first start the server stays on
    uid 0 until it is; the log names it). A directory mounted below `/data` is not changed; the log names it with the `chown` to run.
    `docker compose exec qinqin qinqin …` commands run as that user too. A `cap_drop` must keep `CHOWN`, `SETUID`
    and `SETGID`. Under rootless Docker or Podman set `QINQIN_RUN_AS=` (empty) before the first start of the new image, which keeps
    the old behaviour. A
    bind-mounted data directory that another non-root user owns (your own account, say) is left alone and the server
    runs as that user, so files the old root server wrote in it need `chown -R` to that user (or to `10001:10001`)
    on the host before the first start of the new image; the log names the first one; a
    backup or agent directory another user owns is left alone and the first start stays on uid 0; the log says which
    `chown` moves it to the new user.
  - *Text recognition as its own user:* Tesseract, which reads the photos sent for offline reading, runs as a second
    user, `qinqin-helper` (uid 10002, `QINQIN_HELPER_AS`), with no access to the data or the server, and gets the photo
    on standard input instead of a temporary file (#574). **Upgrading:** nothing to do with the image's own models. A
    `QINQIN_TESSERACT` or `TESSDATA_PREFIX` of your own (models in `/data`, say) must be usable by uid 10002; until it
    is, the log says so and Tesseract runs as the server's user as before.
  - *The natural voice as its own user:* the speech engine runs as that same user too (#622). The server opens the
    speech pack's files and hands them to it, so it needs no access to the data. **Upgrading:** nothing to do with the
    image's own engine. A `QINQIN_SPEECH_ENGINE` or `ORT_DYLIB_PATH` of your own must be usable by uid 10002; until it
    is, the log says so and the engine runs as the server's user as before.
