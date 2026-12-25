# Italian grammar drills: review notes (Italian plan I6)

`it.json` holds the project's part of the three Italian drills of Practice (Noun gender, Plurals, Verb forms) for
standard Italian: each gender's definite articles, the tenses the verb drill asks with one person cue per tense and
person, and the skip lists. The words, their genders, plurals, tables and meanings are not in it: the drills read them
from the installed `it-words` and meaning packs (Wiktionary via kaikki.org, CC BY-SA 4.0). Licence: CC BY-SA 4.0
(`NOTICE`).

**Status: reviewed by agents, round 1.** The file was written for qinqin, checked against real data and reviewed by
agents acting as native teachers of Italian (round 1 below), not yet by a person (`humanReviewed: false`). The review
follows the Spanish one (`REVIEW-es.md`).

## How the file was made

Samples from the drill code itself (`genderItems`, `pluralItems`, `verbFormItems`) on the pinned `it-words` pack
(release data-2026-12-25) with English meanings from `enwiktionary-it-en` and the `it-frequency` list: the nouns and
verbs among the most frequent words with an estimated level A1–B1, 1,265 gender questions, 171 plural questions and
651 verbs.

- **Articles** come from the noun, not the file: Italian chooses the article by the next sound. The code
  (`italianArticles.ts`) gives il, lo (before s + consonant, z, gn, ps, pn, x, y and i + vowel) or l' (before a vowel
  or h + vowel) and la or l' in the singular, i, gli and le in the plural. The file's `m` il, i and `f` la, le are only
  the fallback. The gender drill offers the noun's own pair (il or la, lo or la); where both would be l' (acqua), it
  asks un or un' instead, so the choice still shows the gender. An elided article is written joined (l'amico).
- **Persons**: io, tu, lui/lei, noi, voi, loro (`1s` … `3p`). The cue is the bare pronoun with a gap (`voi ___`), as
  in `pt.json` and `es.json`: a frame with a time adverb makes non-sentences for verbs that need a complement. The
  form for lui is also the form for lei and the formal Lei, which the drill's description says.
- **Tenses**: the present, the imperfetto and the futuro semplice. Not the passato prossimo (a compound form the
  tables do not hold); the passato remoto, the condizionale and the congiuntivo are in the conjugation trainer, off by
  default.

## Round 1 (2026-12-25)

Four reviews: the gender sample in two halves, the plural sample and the verb sample.

- **Gender skips** (61): plural forms the dictionary lists as nouns (spalle, braccia, fiori, modi, arrivi, piani),
  plural-only and mostly plural nouns (soldi, contanti, capelli, auguri, saldi, complimenti, congratulazioni),
  adjectives and ordinals listed as nouns (lunga, bianca, seconda, terza, mezza, medio), nouns whose gender is split
  or changes the meaning (fine, fronte, fonte, metro, moto, meteo, internet), nouns used for both sexes (medico, capo,
  agente, comandante, sergente), the dictionary's wrong gender (email is feminine), frequency artefacts (averla,
  carter, martin, percento, dubito, frattempo), month and holiday names (agosto, aprile, ottobre, Pasqua), the article
  una, est and ovest, and archaic or vulgar senses.
  Loanwords beginning with h, w, y, k, j or x and nouns beginning with ps, pn or gn are left out by the code
  (`italianArticleUnsure`): usage of their article varies (lo/il pneumatico, un hotel); so are abbreviations and
  initialisms (SMS is l'SMS, by its letter names; code review round 3).
- **Plurals**: the drill asks a noun whose plural is not just -o → -i, -a → -e or -e → -i: -co/-go (amici, laghi),
  -ca/-ga (amiche), -cia/-gia (camicie, spiagge), -io (zii, studi), masculine -a (problemi), irregular plurals
  (uomini, uova, with le), and nouns that do not change (città, film), which the dictionary lists without a plural.
  The wrong choices keep the noun's gender and offer the other spelling of its ending (amico: amichi, not the feminine
  amiche, which is a real word; amica: amice). Skips (59): uncountable nouns (coraggio, panico, odio, fiducia; after
  the code review also est, ovest, nord, sud and their compounds, smog, stress, caos, relax, privacy and other
  loanwords, gioventù, virtù, which the dictionary lists without a plural, as it does the nouns that do not change),
  shortened forms (signor, san, mal), adjectives (lunga, bianca, medio), dio (gli dei, an irregular article), nouns
  with an accepted second plural (farmaco: farmachi, genio: genii, olio: olii; chirurgo, stomaco, sarcofago, manico,
  intonaco), nouns with two plurals of different meaning (muro: muri, mura; filo; ginocchio), pesca and mezzanotte.
- **Verb skips** (26): impersonal verbs and verbs used in the third person (piovere, nevicare, succedere, accadere,
  capitare, avvenire, spettare, bastare, importare, dispiacere, parere, scadere, occorrere, bisognare, grandinare,
  tuonare), tables with non-standard forms (riavere, sedere and possedere: siederò, compiere: compievo, eseguire:
  eseguisco), and verbs a learner meets as another word (popolare, militare, starare) or only as pronominal
  (vergognare, arrendere). Verbs whose infinitive does not end in -re, the pronominal verbs and verbs with a pronoun
  joined (chiamarsi, andarsene, esserci, farcela) are left out by the code: their tables hold the bare forms without
  the pronoun.


Found for the dictionary packs, not for this file (a later data build): first English meanings that are rare or
archaic (ufficio "moral duty", penna "feather", stazione "posture", testo "earthenware lid"), accents on monosyllables
in tables (fà, và), non-standard forms (siederò), invariable nouns without a plural, radio with the plural radi and
email as masculine. The drills show the first meaning that is not labelled archaic, obsolete or dated.
