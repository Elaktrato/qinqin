# Review record: Croatian interface catalogue (hr)

## Theme decks (2026-12-21, #726)
4 new keys (`flashcards.title.themeDeck`, `flashcards.theme.loadFailed`, `packs.type.decks`, `packs.uninstall.decks`),
translated by the builder from the English with the catalogue's existing names (Ready-made decks, the starter-deck and
uninstall strings). Read by one native-Croatian reviewer agent (a localiser; `claude -p --effort high`, no tools). **Agent review only;
no person has reviewed these strings.** Applied: `packs.uninstall.decks` „iz odjeljka „Gotovi špilovi““ (the label as on
screen) and „zajedno s karticama“; the other three OK.

## Topic labels credit names European Portuguese (2026-12-22, #747)
1 changed key (`sources.core.topicLabels`): the teachers' languages now "kineskog, japanskog, ruskog i europskog
portugalskog", the sources "CC-CEDICT-a, JMdicta, OpenRussiana i engleskog Wiktionaryja". Read by one native-Croatian
reviewer agent (a localiser; `claude -p --effort high`, no tools) with the English before and after. **Agent review
only; no person has reviewed this string.** Not applied: "Wječnik" for Wiktionary, because the app writes
"Wiktionaryja" elsewhere; otherwise OK.

## Topic labels credit names Russian (2026-12-21, #723)
1 changed key (`sources.core.topicLabels`): the teachers' languages now "kineskog, japanskog i ruskog", the dictionaries
"iz CC-CEDICT-a, JMdicta i OpenRussiana". Read by one native-Croatian reviewer agent (a localiser; `claude -p --effort
high`, no tools) with the English before and after. **Agent review only; no person has reviewed this string.** OK as
drafted (OpenRussiana takes -a with no hyphen, as JMdicta).

## Chip for a slur (2026-12-21, #789)
1 key: `entry.senses.mark.slur` „diskriminirajuće“ (the chip of a meaning that insults a group: an ethnic, religious or homophobic
slur, beside the vulgar and derogatory chips), drafted by the builder (an agent) after the reviewed German
„diskriminierend“ and Japanese 「差別語」. **Not reviewed yet** (the run's reviews were for German and Japanese); a
review of this language should read it.

## The Android app's own update (#731, 2026-12-20)
The 25 strings `banners.appUpdate.*` and `pwa.appUpdate.*` were drafted by the builder (an agent) following this
glossary and the existing `pwa.update.*` and `pwa.dictionaries.*` wording. **Not reviewed yet** (the run's reviews were
for German and Japanese); a review of this language should read them.

## First catalogue (2026-12-18, v0.14)

**Agent translation and agent reviews only; no person has reviewed these strings.** The owner asked for a Croatian
interface so that a Croatian speaker can learn German with qinqin; a native reader's pass is still wanted.

- **Draft.** The 8,982 web strings were drafted in 16 chunks of about 560 keys by translator agents
  (`general-purpose` subagents, no person), each with the English, the reviewed German as a second view of the
  meaning, the translator notes, the glossary ([GLOSSARY.md](GLOSSARY.md)) and the app's source for context. Each
  chunk passed the catalogue's parity check (arguments, tags, and Croatian's three plural categories `one`, `few`,
  `other`) before it was accepted.
- **Grammar rules written down first.** Croatian declines nouns and shows gender in the past tense, which English
  placeholders cannot follow. The glossary's "Grammar traps" keep every `{argument}` in the nominative (label form
  `Špil: {name}` or an apposition after a declined noun `u grupi {group}`), never use a past tense or adjective that
  shows the learner's or another person's gender (present tense, verbal nouns, impersonal forms instead), and give
  every count all three plural forms with agreeing adjectives and verbs. A plain count without an ICU plural is
  written as a label or with an abbreviation (`{minutes} min`).
- **Terms settled across chunks.** Where chunks disagreed the decision is in the glossary's "Settled after the
  draft" table (Način za početnike, gramatička jedinica, zapis for a journal entry, „Zatraži osvrt“, proračun for the
  AI budget, vanjska sigurnosna kopija, pristupna fraza, Pisma for the script trainer, Vježbe for practice drills,
  „Postavke → Rječnici i paketi“, Izgled i prikaz).
- **First review.** Every chunk was read again by a second agent acting as a native teacher of German, Chinese and
  Japanese who localises software (meaning, natural standard Croatian, clitic order, cases after numbers, the grammar
  traps, glossary terms, quoted labels matching the real control). 287 strings changed. Recurring fixes: settled
  terms the draft had not used yet; clitics moved to second position; calques ("za napraviti", "za dodati");
  counts with a case ending that fits only some numbers moved into label form; "Sign-in providers" became „Usluge
  prijave“; one naming of the accent colour (naglasna boja) and of the oracle-bone script (pismo na proročanskim
  kostima).
- **Kept on purpose.** Where the English drops the number in a plural's `one` branch, Croatian keeps `#`, because
  `one` also covers 21, 31, …. `study.summary.new` follows a bold number but has no plural in English, so "novih"
  reads wrong after 1–4; the English message needs a `{count}` plural for a correct Croatian form.
- **Mails and Android.** `server/internal/mail/messages/hr.json` (drafted and reviewed the same way) and
  `apps/android/android/app/src/main/res/values-hr/strings.xml` use the web catalogue's terms (kôd za prijavu, kôd za
  provjeru, pristupni ključ, pristupni token, vanjska sigurnosna kopija, niz, kartice na redu); settings paths in mails
  use the screen names with arrows („Postavke → Obavijesti“). The Android first-run screen takes its strings from the
  web catalogue.
