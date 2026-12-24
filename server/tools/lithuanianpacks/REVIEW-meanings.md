# Lithuanian meanings: review fixes (#206)

The meaning faults an earlier review of the Lithuanian packs found, what each one was in the build of 2026-12-23 and
how it is fixed. A wrong or missing gloss is fixed in `gloss-overrides.tsv` (read by `lithuanianpacks build`, applied
to the pack that holds the word's meanings: `glossoverrides.go`); a fault of the build itself is fixed in the code. The
fixes were made by an agent (Claude) from the extracts, the packs and its knowledge of Lithuanian, **not yet checked by
a person**; the items marked *check* are the ones a teacher should look at first.

## Fixed in the build

- **berniukas, aktorė, gydytoja, švietimas** (244 senses in all): English Wiktionary writes a diminutive, a feminine or a
  verbal noun as a "form of" page (berniukas: diminutive of bernas), which the build read as an inflected form and
  dropped. Such a page names no case, number, person or tense: it is now an entry with its meaning and its declension
  (`isDerivedWord`). berniukas had only German Wiktionary's entry, with no English meaning and no table.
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
  nonstandard) a Chinese man — the standard word is kinas"; the German (lt-de-ai, "Chinese" twice) likewise.
- **tik**: German Wiktionary's only sense, the Partikel "nur, bloß, allein", had joined English Wiktionary's particle
  "-ever, no matter"; it moves to the adverb "just, only", and the particle gets "(mit Fragewörtern) … auch immer".
  The English meanings were right; the call to chickens is a homograph of its own (an interjection).

