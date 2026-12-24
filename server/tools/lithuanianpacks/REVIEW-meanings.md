# Lithuanian meanings: review fixes (#206)

The meaning faults an earlier review of the Lithuanian packs found, what each one was in the build of 2026-12-23 and
how it is fixed. A wrong or missing gloss is fixed in `gloss-overrides.tsv` (read by `lithuanianpacks build`, applied
to the pack that holds the word's meanings: `glossoverrides.go`); a fault of the build itself is fixed in the code. The
fixes were made by an agent (Claude) from the extracts, the packs and its knowledge of Lithuanian, **not yet checked by
a person**; the items marked *check* are the ones a teacher should look at first.

## Fixed in the build

- **berniukas, aktorė, gydytoja, švietimas** (142 senses in all in the build of 2026-12-24): English Wiktionary writes a
  diminutive, a feminine or a verbal noun as a "form of" page (berniukas: diminutive of bernas), which the build read as
  an inflected form and dropped. Such a page names no case, number, person, tense or gender, and a derivation
  (diminutive, augmentative, verbal noun, reflexive, causative, attributive, compound), or it is a noun's page that
  names only a gender (aktorė, gydytoja): it is now an entry with its meaning and its declension (`isDerivedWord`). An
  adjective's form that names only a gender (gera: neuter of geras; lietuviška) or nothing (antri, pirmasis: "inflection
  of pirmas") stays a form, no entry. berniukas had only German Wiktionary's entry, with no English meaning and no
  table.
- **šalti** "to be cold" is headed Noun on English Wiktionary; its head template is `lt-verb`, which now makes it a
  verb (`entryPos`), with its conjugation. Its key changes from `šalti|noun` to `šalti|verb` (levels-placements.tsv,
  the topic labels).
- **Velykos** "Easter": the AI wrote the word in lower case (lt-words-ai's only source: English Wiktionary's page is a
  proper noun, which the build leaves out). The AI's answer in `ai-gaps.jsonl.gz` now reads `Velykos`; the key is
  `Velykos|noun` (levels-placements.tsv, the topic labels).

## Fixed in gloss-overrides.tsv

- **atsiprašau**: the page's gloss is "excuse me; I'm sorry", but the build keeps a sense's last gloss, the sub-gloss
  "expression of request for attention …". Now "excuse me; I'm sorry (literally "I apologise": atsiprašyti)"; the form
  index already leads atsiprašau to atsiprašyti "to apologize".
- **berniukas**: "diminutive of bernas; lad" → "boy (diminutive of bernas)": berniukas is the everyday word for a boy.
- **anūkė**: no English meaning (German Wiktionary's entry only): "granddaughter" added.
- **manyti**: only "to deem"; "to think, to believe, to suppose" added first (manau, kad …).
- **sveiki**: "hello (informal to more than one person …)" → "hello (to several people, or politely to one person)":
  sveiki is the polite greeting as well (labas is the informal one); German "seid gegrüßt" likewise.
- **aikštė**: "square" moved before "glade, clearing" (English and German).
- **švarus**: "sanitary, clean" → "clean (free of dirt); neat; sanitary".
- **miltas**: "grain of flour" came first; "(usually in the plural: miltai) flour" now leads (English and German).
- **šokti**: "dance" was last of five; moved first (English and German; *check*: jump is as old a sense, but dance is
  the one a learner meets first).
- **narys**: the everyday sense "member (person who belongs to an organization, etc.)" came seventh, after joint,
  knuckle, ankle and link; moved first (the "+" line names Wiktionary's gloss, so it moves and is not added twice).
- **ryšys**: "connection, tie, link" moved first; the bare duplicate "connection" names the telecommunications sense
  (ryšio nėra "no signal").
- **tirpti**: "to melt" and "to dissolve" moved first; "to solidify" removed as the opposite of the verb's sense
  (*check*: no such sense in LKŽ that the agent knows of).
- **kinietis**: Wiktionary tags the word colloquial, sometimes derogatory and proscribed (the standard word is kinas);
  the build kept only "(derogatory)", which made the app fold every sense. Now "(colloquial, sometimes derogatory,
  nonstandard) a Chinese man — the standard word is kinas"; the German (lt-de-ai, "Chinese" twice) likewise, and its
  third sense, "chinesisches Produkt", gets the English one's label "(umgangssprachlich, mitunter abwertend)".
- **tik**: German Wiktionary's only sense, the Partikel "nur, bloß, allein", had joined English Wiktionary's particle
  "-ever, no matter"; it moves to the adverb "just, only", and the particle gets "(mit Fragewörtern) … auch immer".
  The English meanings were right; the call to chickens is a homograph of its own (an interjection).

## Derived verb forms (lt-forms, derive.go)

A later review of the forms derive.go writes found three faults; the choices, made by the agent and **not yet checked
by a person**:

- **Homographs of the verb a prefixed or reflexive verb is built on**: minti is two verbs, "to tread" (mina, mynė) and
  "to remember" (mena, minė), and the build gave both tables to every verb in -minti (prisiminti: prisimena and
  prisimina, prisiminė and prisimynė). Now a verb built on a verb with several tables takes, of a short hand-written
  list (`homographChoice`), the homograph whose meaning it has: prisiminti, atsiminti, atminti, nusiminti: minti "to
  remember"; paminti: minti "to tread"; apginti, apsiginti: ginti "to defend" (apgina, not apgena); nulipti: lipti "to
  climb" (nulipa, not nulimpa); sugesti: gesti "to break down" (sugenda, not sugęsta); sektis, pasisekti, susekti: sekti
  "to follow" (sekasi, pasiseka, suseka, not senka). Every other such verb (*check*: in the build of 2026-12-24 only
  pridengti, from the two tables of dengti) gets only the forms all the tables share, mostly the future, the
  conditional and the imperative: a form left out is better than another meaning's. A listed verb whose form is in no table of
  its verb would get the shared forms too: REPORT.md names it (`homographMisses`), and a test checks the list against
  the pinned lt-forms.
- **A prefixed būti** (pabūti, išbūti, užbūti, užsibūti) was the prefix and esu, yra, esąs, esantis (paesu, payra,
  paesantis, and negated nepayra). Its present is built on būn- (pabūnu, pabūna, pabūnantis); English Wiktionary's table
  of būti has no būn- forms, so a prefixed būti now has no present tense and no present participles or gerund (its past,
  frequentative, future, conditional and imperative stand). The build takes būn- forms from būti's table when it has
  them.
- **A verb that is no prefix and verb**: pažinoti "to know (a person)" was built as pa + žinoti (present pažinau,
  pažino, which are pažinti's past); its present is pažįstu, pažįsta, borrowed from pažinti. A short hand-written list
  (`notDerived`: pažinoti, pažinotis) leaves such a verb underived.
- **ne- before a form that has it already**: lt-forms-ai's forms of a verb with no table are negated as written, and the
  AI wrote some of them negated (nepyk, neįsivaizduoju): the build made nenepyk and neneįsivaizduoju (32 rows). A form
  in ne- of a verb that does not start with ne- is no longer negated, nor is a verb in nebe- (nebenorėti, the joke word
  nebeprisikiškiakopūsteliauti). A verb whose own stem starts with ne- does take ne- (nešti: nenešė; nervinti,
  nerimauti, neigti, neraminti: nenervink, nenerimauju, neneigia, neneramina), so lt-forms keeps rows in nene- for
  those verbs only (313 in the build of 2026-12-24; *check* nekantrauti: nenekantrauti is rare).
