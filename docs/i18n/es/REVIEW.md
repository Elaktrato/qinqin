# Review record: Spanish interface catalogue (es)

## Theme decks (2026-12-21, #726)
4 new keys (`flashcards.title.themeDeck`, `flashcards.theme.loadFailed`, `packs.type.decks`, `packs.uninstall.decks`),
translated by the builder from the English with the catalogue's existing names (Ready-made decks, the starter-deck and
uninstall strings). Read by one native-Spanish reviewer agent (a localiser; `claude -p --effort high`, no tools). **Agent review only; no
person has reviewed these strings.** Applied: `packs.uninstall.decks` «dejan de aparecer al instante en …», «ya hayan
hecho», «mazos propios de cada estudiante» (clearer owner); the other three OK.

## Topic labels credit names European Portuguese (2026-12-22, #747)
1 changed key (`sources.core.topicLabels`): the teachers' languages and the sources now include European Portuguese and
English Wiktionary. Read by one native-Spanish reviewer agent (a localiser; `claude -p --effort high`, no tools) with
the English before and after. **Agent review only; no person has reviewed this string.** Applied: «docentes nativos de
chino, japonés, ruso y portugués europeo», and «el Wiktionary en inglés» as the app names Wiktionary elsewhere.

## Topic labels credit names Russian (2026-12-21, #723)
1 changed key (`sources.core.topicLabels`): the teachers' languages now "chino, japonés y ruso", the dictionaries
"CC-CEDICT, JMdict y OpenRussian". Read by one native-Spanish reviewer agent (a localiser; `claude -p --effort high`, no
tools) with the English before and after. **Agent review only; no person has reviewed this string.** OK as drafted.

## Chip for a slur (2026-12-21, #789)
1 key: `entry.senses.mark.slur` „discriminatorio“ (the chip of a meaning that insults a group: an ethnic, religious or homophobic
slur, beside the vulgar and derogatory chips), drafted by the builder (an agent) after the reviewed German
„diskriminierend“ and Japanese 「差別語」. **Not reviewed yet** (the run's reviews were for German and Japanese); a
review of this language should read it.

## The Android app's own update (#731, 2026-12-20)
The 25 strings `banners.appUpdate.*` and `pwa.appUpdate.*` were drafted by the builder (an agent) following this
glossary and the existing `pwa.update.*` and `pwa.dictionaries.*` wording. **Not reviewed yet** (the run's reviews were
for German and Japanese); a review of this language should read them.

## First catalogue (2026-12-16, v0.14)

**Agent translation and agent reviews only; no person has reviewed these strings.** The owner asked for Spanish as the
next interface language; a native reader's pass is still wanted.

- **Draft.** The 8,505 web strings were drafted in 15 chunks of 567 keys by translator agents (`general-purpose`
  subagents, no person), each with the English, the reviewed German as a second view of the meaning, the translator
  notes, the glossary ([GLOSSARY.md](GLOSSARY.md)) and the app's source for context. Each chunk passed the catalogue's
  parity check (arguments, tags, and Spanish's three plural categories `one`, `many`, `other`) before it was accepted.
- **Terms settled across chunks.** The drafters listed the recurring terms they chose; where chunks disagreed the
  decision is in the glossary's "Settled" sections (card types and session tasks in the tú imperative, «Lee la
  oración»; Scripts = «Escrituras»; modo Inicial / mazo inicial / palabras iniciales; sistema de niveles; fase for
  the study tiers; puntos débiles; pautas de corrección; video without an accent; denuncia for moderation reports,
  aviso for content errors and announcements; amistad for friends).
- **First review.** Every chunk was read again by a second agent acting as a native teacher of Chinese and Japanese
  who localises software (meaning, natural neutral Spanish, glossary, tú, quoted labels matching the real control,
  length on a 360 px phone, gender-neutral wording where cheap). 276 strings changed, applied by script only where
  the reviewed text was still the draft. Recurring fixes: settings paths quoted as on screen («Ajustes → Diccionarios
  y paquetes», «Ajustes → Teclado y consulta», «Ajustes → Admin del servidor → …»); no grammatical gender on an
  argument of unknown gender («Se instaló {name}.»); `one` branches without «1» where it read badly; «Casi» (label)
  versus «No exactamente.» (feedback); calques of "corrected to", "repeat reviews", "out of reach".
- **Coordinator decisions after the review.** `admin.section.home` is «Admin del servidor» (as `settings.screens.admin`);
  the dictionaries screen is quoted as «Diccionarios y paquetes» (`search.coverage.noDictionaryAdmin`,
  `scripts.mode.writeMissing`); the weekly view is «Progreso → Tu semana» (`widgets.activity.week.link`).
- **Language list.** Spanish names itself «español» in lower case; the interface-language choices now upper-case the
  first letter of each language's own name (`autonym` in `lib/i18n/format.ts`), so the list reads «Español».
- **Mails and Android.** `server/internal/mail/messages/es.json` and
  `apps/android/android/app/src/main/res/values-es/strings.xml` were written with the web catalogue's terms (código de
  inicio de sesión, código de verificación en dos pasos, llave de acceso, token de acceso, copia de seguridad externa,
  racha, tarjetas pendientes); settings paths in mails follow the English commas («Ajustes», «Notificaciones»). The
  Android first-run screen takes its strings from the web catalogue.
