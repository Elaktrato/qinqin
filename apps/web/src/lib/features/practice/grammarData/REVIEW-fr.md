# French grammar drills: review notes

`fr.json` holds the project's part of the three French drills of Practice (Noun gender, Plurals, Verb forms) for the
French of France: each gender's definite articles, the tenses the verb drill asks with one person cue per tense and
person, and the skip lists. The words, their genders, plurals, tables and meanings are not in it: the drills read them
from the installed `fr-words` and meaning packs (Wiktionary via kaikki.org, CC BY-SA 4.0). Licence: CC BY-SA 4.0
(`NOTICE`).

**Status: reviewed by agents, rounds 1 to 3.** The file was written for qinqin, checked against real data and reviewed in
teacher roles, not yet by a person (`humanReviewed: false`). The review follows the Italian one (`REVIEW-it.md`). No
fresh review agents could be started in the session that built it, so the building agent played both teachers in two
separate passes; a review by fresh agents or a person is still open.

## How the file was made

Samples from the drill code itself (`genderItems`, `pluralItems`, `verbFormItems`) on the pinned `fr-words` pack
(release data-2026-12-25) with English meanings from `enwiktionary-fr-en` and the `fr-levels` list: the words placed
≈ A1–B1 (the first entry of a form the list gives without a key), 1,349 gender questions, 91 plural questions and 671
verbs after the skip lists; the ≈ B2 words were read for the plural drill too (161 questions before the skips).

- **Articles** come from the noun, not the file (`frenchArticles.ts`): le and la, elided to l' before a vowel or a mute
  h. The dictionary does not mark an aspirated h (its IPA has no sign of it), so the gender drill asks every noun that
  begins with a vowel or an h by **un** or **une** (une eau, un hibou, un hôtel), which never elide and always show the
  gender; other nouns by le or la (y keeps le: le yaourt; so do onze, oui, ouistiti, ouate). The plural drill shows the
  singular with le, la or l' and the plural with les, or un and des before an h (un hibou, des hiboux). The Starter
  front, which has no choice to make, reads a short list of common words with an aspirated h (le hibou, la hache, le
  haricot, le héros) and elides before every other h.
- **Persons**: je, tu, il/elle, nous, vous, ils/elles (`1s` … `3p`). The cue is the bare pronoun with a gap (`vous ___`),
  as in the other Romance files. je becomes j' before a form that begins with a vowel or a mute h (j'aime, j'irai,
  j'habite; je vais, je hais: `frenchCueBefore`), joined without a space. The form for il is also the form for elle and
  on, which the drill's description says.
- **Tenses**: the présent, the imparfait and the futur simple. Not the passé composé (a compound form the tables do not
  hold); the passé simple, the conditionnel and the subjonctif (présent, and the literary imparfait) are in the
  conjugation trainer, off by default.

## Round 1 (2026-12-25)

Two passes: a teacher of English-speaking adults in Paris read the three samples, then a teacher of German-speaking
adults at a Volkshochschule read them again with the word page.

- **Gender skips** (74): plural forms the dictionary lists as nouns without marking them plural-only (lunettes,
  courses, affaires, ciseaux, toilettes, devoirs, pâtes, données, maths, vacances, menottes, enchères, travaux: they
  would be shown as la lunettes), the singular vacance and félicitation, the twelve months (used without an article),
  est and ouest, internet, madame and mademoiselle (la madame is not standard), adjectives used as nouns (le pire, le
  mieux, le malin, le gay), la plupart, aise, après-midi (both genders are accepted), and person nouns used for both
  sexes that the dictionary gives one gender (juge, pilote, agent, chef, élève, camarade, collègue, artiste,
  journaliste, touriste, secrétaire, ministre, dentiste, photographe, saint, enfant). Nouns of common gender
  (médecin, enfant) and nouns whose feminine is the word itself are left out by the code. A word with two genders by
  meaning (le livre, la livre; le tour, la tour; la poste, le poste) is kept: the drill asks the entry of the card, and
  its meaning is shown under the word.
- **Plurals**: the drill asks the nouns whose plural is not just the word and -s, or whose ending makes a learner
  doubt it: -eau, -au and -eu (bateaux, cheveux; pneus), -ou (bijoux, choux, genoux; trous, cous, bisous), -al
  (chevaux, journaux; festivals, bals), -ail (travaux; détails), the nouns in -s, -x or -z that do not change (le bras,
  la voix, le nez, la souris: the dictionary lists them without a plural) and the irregular plurals (œil, yeux; ciel,
  cieux; monsieur, messieurs; bonhomme, bonshommes). The wrong choices are the other ending (-x or -s, -aux or -s) and
  the singular; -aus fills in where the noun lists both plurals (travail: travaux, travails). A noun in -s gets -es
  and -x as wrong choices; -es can make a real word (le cas: cases, le cours: courses), which the teachers kept: it is
  still not the plural of the noun asked. Skips (80): the plural forms above, months, uncountable nouns and loanwords
  that the dictionary lists without a plural (riz, paix, temps, repos, toux, tennis, stress, chaos, jazz, maïs,
  business, whisky, match, maximum, minimum), languages (le chinois, which as les chinois are people), madame and
  mademoiselle (mesdames is the plural of the title, not of la madame), mieux, pis, moral, envers, fonds, bétail
  (the dictionary's bétails), ail and mail (the -ail rule would offer aux and maux, both words), idéal (idéaux and
  idéals are both used), gentleman, minus, monseigneur.
- **Verb skips** (22): impersonal verbs (pleuvoir, neiger, falloir), verbs met almost only as pronominal verbs whose
  table holds the bare forms (s'asseoir, s'enfuir, se dépêcher, se moquer, se taire, se doucher, se souvenir,
  s'évanouir, se méfier, s'absenter, s'écrier, s'efforcer, se repentir, s'agenouiller; asseoir also lists the reformed
  assois before assieds), ficher and foutre (slang), and accueillir, cueillir and recueillir, whose future the table
  gives as accueillirai first. Verbs written with their pronoun (se laver, s'appeler) are left out by the code.

Kept after discussion: the tables give the spelling of the 1990 reform first in the future of -é-er verbs (espèrerai,
préfèrerai; espérerai is the second form) and the y spelling first in -ayer verbs (paye, paie). Both spellings are
correct; the drill offers one form per person and never marks the other one wrong.

Found for the word page, fixed in the same change: a French verb's participe présent and participe passé were labelled
with the Portuguese and German names (gerúndio, Partizip II); they are now named participe présent and participe
passé, the imperative impératif, and the tenses présent, imparfait, futur simple, passé simple, conditionnel présent,
subjonctif présent and subjonctif imparfait.

Found for the dictionary packs, not for this file (a later data build): first English meanings that are historical,
obsolete or odd (voiture "(historical) car", cochon "(obsolete) piglet", question "(historical) torture", client
"(Ancient Rome)", assiette "(horse racing) seat", blague "pouch", gomme "gum", chemisier "shirtmaker", collège
"academy", boulevard "bulwark", yaourt "a song where the singer…", haricot "a stew of lamb"); the drills skip the
labelled ones (archaic, obsolete, dated, historical, or of a region outside France). pouvoir's present 1s lists a
second "form" pø. Plural forms are listed as nouns without plural-only (lunettes, ciseaux), and the aspirated h is not
marked anywhere in the data.

## Round 2 (2026-12-25)

A fresh agent acting as a native teacher of French (France) for adult beginners ran the drill code (`genderItems`,
`pluralItems`, `verbFormItems`) over the same pack and read every question: 1,348 gender questions, 89 plural
questions (and 57 from the ≈ B2 words) and 671 verbs. The plural rules (`frenchPlurals.ts`) and the plural sample held
up; the fixes are in the skip lists and the aspirated-h list.

- **Gender skips** (+2): coach and guide (the person), used as un or une for both sexes like pilote and journaliste.
- **Verb skips** (+8): verbs met only or almost only as pronominal verbs, whose bare forms the drill would ask
  (j'avère, je soucie): s'avérer, se débrouiller, s'effondrer, s'envoler, se rebeller, se soucier, se suicider; and
  sommer, which the list has from nous sommes (être) and whose table (je somme) would only confuse.
- **Aspirated h** (`frenchHAspire`, +16): every h-word of the level list was checked; handicapé was missing (le
  handicapé), and common words were added for the Starter front and the je cue: hachis, hargne, hobby, hochet,
  hold-up, hollandais, hongrois, hors (hors-jeu, hors-d'œuvre), houblon, hourra, handicaper, hagard, haineux, hautain.
  No word on the list has a mute h. The h-verbs the drill asks get the right cue (je hais, je hurle; j'habite,
  j'hésite, j'honore, j'humilie).

## Round 3 (2026-12-25)

A fresh agent acting as a native teacher of French (France) ran `verbFormItems` and `pluralItems` over the same pack
and the ≈ A1–B1 words and read a new sample, the verb forms first: every je/j' cue of the 663 verbs asked (1,989 items),
the full tables of the irregular verbs (être, avoir, aller, faire, pouvoir, vouloir, savoir, venir, prendre, boire,
mourir, naître, recevoir, résoudre, vaincre, haïr …) and of the -er verbs with a spelling change (appeler, jeter,
épeler; acheter, lever, mener, peser, geler; préférer, espérer, répéter, céder; manger, nager, protéger; commencer,
placer, lancer, avancer; payer, essayer, envoyer, nettoyer, employer, ennuyer), and the cells that list two forms.
Every form and cue held: j' before a vowel or a mute h (j'achète, j'habite, j'hésite, j'envoie, j'enverrai), je before
an aspirated h (je hais, je hurle) and before a consonant (je vais, je jette, je paye); -ll-, -tt- and -è- where the
ending is mute and in the whole future (appelle, appelons, appellerai; achète, achetons, achèterai), ç and ge before a
and o (commençais, commençons, commencions; mangeais, mangeons, mangions), -oie- and -uie- (nettoie, nettoierai;
ennuie) and the future enverrai. The 89 plural questions held up too.

- **Verb skips** (+2): balader and fâcher, met almost only as pronominal verbs (se balader, se fâcher), whose bare forms
  (je balade, je fâche) a learner would not meet; balader's first meaning, "to stroll", is the pronominal one.

Kept after discussion: verbs with a common pronominal use and a common transitive one (coucher, laver, lever,
réveiller, promener le chien, habiller, inquiéter, ennuyer, concentrer, détendre, disputer un match); their bare forms
are the pronominal verb's forms too. Spellings with two correct forms (paye and paie, épelle and épèle, the future of
-é-er verbs) stay as round 1 left them: the first form is asked, the second is never offered as wrong.

The conjugation trainer was checked too: its French tense names (présent, imparfait, futur simple, passé simple,
conditionnel présent, subjonctif présent and the literary subjonctif imparfait) and pronouns (je/j', tu, il/elle/on,
nous, vous, ils/elles) are the ones a teacher uses, in English and German beside the French name. Open for later, not
for this file: the passé composé, the first past tense a French learner meets, is in neither drill, because the tables
do not hold compound forms; the subjonctif is asked with je, not que je.
