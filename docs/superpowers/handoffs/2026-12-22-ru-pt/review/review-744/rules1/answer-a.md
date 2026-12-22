# Review of the variety filter and the filing rule

**Verdict:** don't run it yet. The two `fato` phrases drop core European vocabulary, dictionary labels alone will miss many Brazilian words, and the filing rule misreads *estar a* + infinitive. The commonest Brazilian clitic patterns also get through.

I had no access to Wiktionary or Tatoeba here, so points about their content are marked "check".

## A. False positives

**A1. BLOCKING: `\bde fato\b` and `\bo fato de\b` hit the suit.**
- Wrongly dropped: *Ele vai sempre de fato e gravata. Esqueci-me do saco e o fato de banho ficou em casa. O fato de treino está sujo.*
- Remove both phrases and invert the rule: drop any sentence with `fato` or `fatos` unless it shows clothing.
- Clothing means a match of this pattern, or a form of *vestir* or *despir*, or *gravata, camisa, casaco, calças, alfaiate, lavandaria* in the sentence:

`\bfatos? (?:de (?:banho|treino|macaco|mergulho|gala|cerimónia|linho|lã)|e gravata|completo|escuro|preto|cinzento|azul|às riscas|por medida)\b`

**A2. BLOCKING if gerunds are found by their ending.**
- *Estava em casa quando ligaste. Está um dia lindo. Quem está no comando? O lume está brando.*
- Use the dictionary's gerund forms, never `-ndo`.

**A3. NOTE: European gerunds inside the window.**
- *Quem está pronto vai andando. Estou a ir andando.* (*ir* + gerund is good European Portuguese.)
- Keep the window of 3, but do not fire if a form of *ir* or *vir*, `a` + infinitive, or *que, quando, se, e* stands between.

**A4. NOTE: `estado` is also a noun.**
- *O estado dele vai melhorando.*
- Count `estado` as a form of *estar* only after a form of *ter* or *haver*.

**A5. NOTE: other gerund losses are acceptable.**
- *Estás mais seguro ficando em casa* is correct. *Estou comendo* is native in the Alentejo, the Algarve and the islands, but it is not the standard you teach.

**A6. NOTE: rule 4 after abbreviations and ellipses.**
- *Foi o que o Dr. me disse. Quando ele... te viu, fugiu.*
- After `. ! ?`, require a capitalised pronoun.

**A7. NOTE: `sector`.**
- The 1990 agreement itself lists *sector/setor* as optional, so it is not purely pre-1990. The loss is acceptable, since *setor* is the form to teach.
- Make sure these are never markers: *facto, contacto, pacto, ficção, convicção, opção, corrupção, característica, espectador, subtil, húmido, amnistia, indemnizar, connosco* and *-ámos* preterites (*falámos*).

**A8. NOTE: `trem`.**
- *O trem de aterragem falhou. Comprei um trem de cozinha.*
- Exempt `trem de (?:aterragem|cozinha)`.

## B. Missed Brazilian sentences

**B1. BLOCKING: merge rules 1 and 2.**
- *Recepção, perspectiva, detectar* are current in Brazil and pre-1990 in Portugal. With one entry of each kind, a word passes both rules.
- Drop a word when every entry is Brazilian **or** pre-1990. This should also catch *idéia, vôo, freqüente*.

**B2. BLOCKING: resolve inflected forms to their lemma.**
- *Econômicas* or *planejou* may be listed only as "form of", with no Brazilian label (check).
- Also add this pattern, which covers names too (*Antônio, Polônia, prêmio, gênero*):

`\b(?!estômago|fêmea|sêmola|sêmea|êmulo|cômoro)\w*[êô][mn][aeiou]\w*\b`

**B3. BLOCKING: check that these words are markers, and add the missing ones by hand.**
- **Everyday:** ônibus, metrô, bonde, caminhão, pedestre, carona, aeromoça, garçom, esporte, gol, goleiro, torcedor, equipe, bebê, mamãe, papai, mamadeira, xampu, xícara, geladeira, cadê
- **Work and media:** usuário, mídia, registro, contato, aluguel, loteria, bilheteria, planejar, gerenciar, parabenizar, estresse, xingar
- **Spelling:** úmido, sutil, anistia, indenizar, conosco
- **Numbers:** quatorze, dezesseis, dezessete, dezenove, bilhão
- **Places and peoples:** Moscou, Amsterdã, Irã, Vietnã, Cingapura, Nova York, Copenhague, polonês, canadense, israelense, tcheco

*Celular* should fail your own test, because the adjective is European (*divisão celular*). The phrase list below catches the noun.

**B4. BLOCKING: proclisis after a subject pronoun.**
- *Eu te amo, Ele me disse, Você me viu* are the commonest Brazilian pattern, and rule 4 misses them.
- Add: sentence start + `eu|tu|ele|ela|nós|eles|elas|você|vocês|a gente` + `me|te|lhe|lhes|vos` + verb form.
- Leave out `se` (*Eu se fosse a ti não ia* is ours) and `nos`.
- The only cost is formulas such as *Eu vos declaro marido e mulher*.

**B5. NOTE: rule 4 itself.**
- The list of five pronouns is right. Add `nos` only before a finite form that has no other dictionary entry (*Nos vemos amanhã*). Exclude participles (*Nos referidos casos*) and *termos* (*Nos termos da lei*).
- Let a sentence start also follow an opening quotation mark, a dash or a colon, with a capitalised pronoun.

**B6. BLOCKING: extend rule 3 to `ficar`, `continuar` and `andar`.**
- *Continua chovendo, ficou olhando* are the same Brazilian structure.
- Fire only when the gerund is the very next word, and exempt *ficar sabendo*. Do not add *ir, vir, viver* or *acabar*.

**B7. BLOCKING: phrases.**

```json
[
{"pattern":"(?:^|[.!?]\\s+)por favor, (?:me|te|lhe|lhes)\\b","why":"Portugal: Por favor, ajude-me"},
{"pattern":"\\b(?:posso|podes|pode|podemos|podem|podia|poderia|vou|vais|vai|vamos|vão|quero|queres|quer|queremos|querem|queria|devo|deves|deve|devia) (?:me|te|lhe|lhes|nos) \\w+r\\b","why":"Portugal: pode ajudar-me or pode-me ajudar, with hyphen"},
{"pattern":"\\b(?:tenho|tem|temos|têm|tinha|tinham|havia|haviam) (?:me|te|lhe|lhes) \\w+(?:ado|ido|to)\\b","why":"Portugal: tinha-me dito"},
{"pattern":"(?:^|[.!?]\\s+)por que (?:você|vocês|eu|tu|ele|ela|eles|elas|nós|não)\\b","why":"Portugal: Porque não...? / Porque é que ele...?"},
{"pattern":"\\bpor quê\\b","why":"Portugal: porquê"},
{"pattern":"(?:^|[.!?]\\s+)(?:o que|onde|aonde|de onde|como|quando|quem|quanto) (?:você|vocês) \\w+(?: \\w+)?\\?","why":"question without inversion or é que"},
{"pattern":"\\bcom você\\b","why":"Portugal: consigo"},
{"pattern":"\\b(?:a|de|em|para|sem) você(?=\\s*(?:[.,;:!?…]|$))","why":"Portugal: si after a preposition"},
{"pattern":"(?<!por )\\bvocê\\b[^.!?;:]*\\b(?:te|ti|contigo|teu|tua|teus|tuas)\\b","why":"mixes você and tu"},
{"pattern":"\\b(?:te|ti|contigo|teu|tua|teus|tuas)\\b[^.!?;:]*(?<!por )\\bvocê\\b","why":"mixes tu and você"},
{"pattern":"\\btodo mundo\\b","why":"Portugal: toda a gente, todo o mundo"},
{"pattern":"\\bcafé da manhã\\b","why":"Portugal: pequeno-almoço"},
{"pattern":"\\b(?:telefone|o|os|um|uns|no|do|dos|ao|num|pelo|meu|teu|seu|nosso|este|esse|aquele) celular(?:es)?\\b","why":"noun; Portugal: telemóvel"},
{"pattern":"\\b(?:no|(?:ir|vou|vai|fui|foi) ao) banheiro\\b","why":"Portugal: casa de banho; other uses can mean lifeguard"},
{"pattern":"\\b(?:o|os|um|uns|esse|esses|este|aquele|aqueles) caras?\\b(?![- ](?:de|ou|podre|metade)\\b)","why":"cara 'guy'; feminine in Portugal, except um cara de pau"},
{"pattern":"\\bcarteira de (?:motorista|habilitação|identidade)\\b","why":"Portugal: carta de condução, bilhete de identidade"},
{"pattern":"\\bassist\\w+ (?:TV|tevê|televisão|(?:o|um|este|esse) (?:filme|jogo|programa))\\b","why":"Portugal: ver televisão, assistir a um filme"},
{"pattern":"\\bcheg\\w+ em casa\\b","why":"Portugal: chegar a casa"}
]
```

**B8. BLOCKING: `\b` and accents.**
- In JavaScript, `\b` and `\w` know only ASCII, so `\bvocê\b` never matches *você* followed by a space.
- There, use the `u` flag with `(?<!\p{L})` and `(?!\p{L})`, and `[\p{L}]` for `\w`. Python's `re` handles this on normal strings.

**B9. NOTE: is any "você + informal context" pattern safe?**
- Three are, and all are listed above: *você* mixed with *te/teu/contigo*, *você* after certain prepositions, and short questions such as *Onde você mora?*
- *Você* + slang or a colloquial verb is not safe.
- Never include `por você`: *Não me trates por você* is entirely ours.
- `para você` is unsafe before a verb (*Trouxe isto para você ver*), hence the end-of-clause condition.

## C. The filing rule

**C1. BLOCKING: `a` + infinitive.**
- *Estou a jantar, Ela está a olhar, Começou a andar* would be filed as "dinner", "look" and "floor".
- Never file an infinitive after `a` or `ao`.

**C2. BLOCKING: require agreement.**
- Noun: gender and number must match the word before it.
- Verb: person must match the pronoun (*eu* + 1st singular, *ele* + 3rd singular). This blocks *ela como mãe*.

**C3. BLOCKING: `o, a, os, as` are also object pronouns.**
- *Não o corte. Ela já não a ajuda.*
- Do not file when the word before them is *não, nunca, já, também, só, ainda, que, quem, se, ninguém, para, sem, por* or *de*.
- Ignore hyphenated pronouns (*viu-o como amigo*).

**C4. BLOCKING: function words must never be filed by this rule.**
- *Falei com ele sobre isso* would become *sobrar*, *É para ti, não para mim* would become "stops", and *Ele nada disse* would become "swims".
- Exclude: *como, para, sobre, entre, nada, fora, cedo, caso, conforme, segundo, salvo, visto*. They need hand-picked examples.

**C5. BLOCKING: pronouns after a preposition.**
- Do not use *ele, ela, nós, vós, eles, elas, você, vocês* as verb signals after *a, de, para, com, por, sem, em, sobre, entre, contra* or *até*.

**C6. NOTE: remove from nounAfter.**
- `nos`: also "us".
- `outro, outra`: *uma canta e a outra dança*.
- `muito, pouco`: *Há muito trabalho aqui* has two readings.
- `todo, toda, todos, todas`: in Portugal an article normally follows.

**C7. NOTE: add to nounAfter.**
- *vosso, vossa, vossos, vossas*: alive and normal in Portugal.
- *neste, nesta, nesse, nessa, naquele, naquela, deste, desta, desse, dessa, daquele, daquela* and their plurals.
- *algum, alguma, alguns, algumas, nenhum, nenhuma*.
- *com, sem, em, de, por, para*, but only when the word is not an infinitive (*em casa, com gosto, sem falta*).

**C8. NOTE: verbAfter.**
- Add *quem, ninguém, alguém, onde*.
- Use `já` and `também` only at the start of a sentence or after a subject pronoun, because of *Há também falta de água*.
- Do not add *ainda, sempre* or *só* (*Há sempre trabalho*).

## D. Tags

**D1. BLOCKING: a keepTag must not override the old-spelling rule.** A sentence tagged European may still say *acção*. Let the tag override the variety markers only.

**D2. NOTE: likely names.** These are guesses until the build lists the real tags. Compare without case, accents, hyphens or underscores.
- **Portugal:** *Portuguese (Portugal), Portuguese (European), European Portuguese, pt-PT, pt_PT, Português (Portugal), português lusitano*
- **Brazil:** *Portuguese (Brazil), Brazilian, pt-BR, pt_BR, ptbr, Português (Brasil), português brasileiro*

**D3. NOTE: bare *Portugal, Brazil, Brasil*** may mark the topic rather than the variety. Read a sample before adding them.

**D4. NOTE: a sentence with both kinds of tag** should go through the normal markers.

**D5. NOTE: quality tags.** Drop sentences tagged as needing a correction or a native check (names like *@change*, *@needs native check*; check).

## E. What else would make Brazilian the norm

**E1. NOTE, but first after the filter: rank, don't only filter.** Most Brazilian sentences carry no marker. Prefer those with positive European evidence: *estar a* + infinitive, hyphenated pronouns in main clauses, *tu* forms, *-ámos*, *facto, telemóvel, comboio, autocarro, connosco, vosso*.

**E2. NOTE: *você* as the default.** Keeping it is right, but if it dominates, learners will address strangers in a way many Portuguese find brusque. Rank explicit *você* low, and prefer *tu*, *o senhor / a senhora* or no pronoun.

**E3. NOTE: use the author.** If the export names contributors, measure each one's share of Brazilian markers. For clearly Brazilian authors, keep only sentences with positive European evidence. This may help more than any further phrase.

**E4. NOTE: missing articles.** *Meu pai trabalha aqui* and *Tom chegou* are usually *O meu pai* and *O Tom* here. Literary Portuguese allows the bare form, so rank these lower rather than drop them.

**E5. NOTE: words that change meaning.** Send all sentences for these to a teacher, whatever their frequency: *apelido, propina, camisola, rapariga, bicha, terno, legal, tela, grama, suco, dirigir, pegar, peão, sítio*.

**E6. NOTE: checklist for the reviewing teachers.** No safe pattern exists for these:
- *ter* for *haver* (*Tem um gato na mesa*)
- *ele/ela* as object (*Vi ele*)
- *ir em* or *ir no* for *ir a*
- a noun subject + proclisis (*Meu pai me disse*)
- *-amos* with a past meaning (*Ontem falamos*)
