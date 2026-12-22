# Review of the variety filter and the filing rule

I wrote this from knowledge of the language. I haven't run the regexes or checked Wiktionary's labels or Tatoeba's tags, so test the list on the corpus and read a sample of the hits first.

**Main changes needed:** both "fato" phrases, `estado` in the gerund rule, the missing patterns for "Eu te amo" and "pode me ajudar", and agreement in the filing rule.

## A. False positives

| European sentence | Marker | Verdict |
|---|---|---|
| Ele foi **de fato** e gravata. / Estava **de fato** de treino. | 5 | **BLOCKING.** Remove `\bde fato\b`. Use `START De fato,` (with the comma) and `, de fato,` instead. |
| Onde está **o fato de** banho? / **O fato de** que te falei é azul. | 5 | **BLOCKING.** Replace with `\bfato de (não\|eu\|ele\|ela\|eles\|elas\|nós\|você\|vocês\|ser\|estar\|ter\|haver\|existir\|poder)\b`. Leave out "que", as the second example shows. |
| O **estado** dela vai **melhorando**. / O **Estado** foi **aumentando** os impostos. | 3 | **BLOCKING.** "Ir + gerund" is standard in Portugal. Count `estado` as a form of estar only directly after a form of ter or haver. |
| Estou em **Orlando**. / Está com o **Armando**. / Está com um **formando**. | 3 | **BLOCKING.** These look like gerunds of orlar, armar and formar. Ignore capitalised words, and gerunds directly after an article, possessive or preposition. |
| Quem **está** pronto vai **andando**. | 3 | NOTE. Stop the search at any form of ir or vir. The 3-word window can stay. |
| O **bem-estar** vai **aumentando**. | 3 | NOTE. Treat hyphenated compounds as one word. |
| **Estou comendo**. (Alentejo, Algarve) | 3 | NOTE. Acceptable loss: the app should teach *estou a comer*. |
| A que horas é que o Dr. **me** pode receber? | 4 | **BLOCKING.** After . ! ? require a capital letter (Me, Te, Lhe). |
| O **trem** de aterragem avariou. / um **trem** de cozinha | 1 | NOTE. Exempt `trem de (aterragem\|cozinha)`. |
| Comprei um **abacaxi**. / Bebi uma **caipirinha**. | 1 | **BLOCKING.** Only a plain "Brazil" label should count, not "chiefly Brazil". Words for Brazilian things (caipirinha, samba, favela) are not markers. |
| O **sector** privado cresceu. | 2 | **BLOCKING.** Portugal accepts *sector* and *setor*. The same applies to *espectador, expectativa, característica, infeccioso*. Never mark *facto, contacto, secção, ficção, convicção, impacto, pacto*. Check against the Vocabulário Ortográfico do Português. |
| Foi uma **óptima** ideia. | 2 | NOTE. Acceptable loss, but these sentences are reliably European. Save them in a list for respelling. |

## B. Missed Brazilian sentences

**Proclisis list:** add nothing (NOTE). It is complete. "Se" and "nos" are rightly left out.

`START` means the start of the text or after `[.!?]` plus a space, allowing an opening quotation mark or dash.

**BLOCKING additions** (very frequent on Tatoeba)

| Pattern | Reason |
|---|---|
| `START(Eu\|Tu\|Ele\|Ela\|Nós\|Eles\|Elas\|Você\|Vocês) (me\|te\|lhe\|lhes)\b` | *Eu te amo*; Portugal: *Eu amo-te*. Only at the start, because *se eu te disser* is European. Leave out "se": *Eu se fosse a ti…* is European. |
| `\b(vou\|vais\|vai\|vamos\|vão\|posso\|podes\|pode\|podemos\|podem\|podia\|poderia\|quero\|queres\|quer\|querem\|queria) (me\|te\|lhe\|lhes) \w+r\b` | *Pode me ajudar?*; Portugal: *Pode ajudar-me?* or *Pode-me ajudar?* Leave out "se": *vai se quiser*. |
| `START(O que\|Onde\|Como\|Quanto\|Quantos\|Quantas) (você\|vocês\|ele\|ela\|eles\|elas) [^,?]*\?` | *O que você quer?*; Portugal: *O que é que você quer?* or *O que quer?* Without the question mark, *Como você sabe, …* is European. Leave out "Quando". |
| `STARTPor que (você\|vocês\|ele\|ela\|eles\|elas\|eu\|nós\|não)\b` and `\bpor quê\b` | Portugal writes *Porque* and *Porquê*. Leave out "é" and "está": *Por que estás à espera?* is correct. |
| `\btodo mundo\b` | Portugal: *toda a gente*, *todo o mundo*. |

**NOTE additions**

| Pattern | Reason |
|---|---|
| `START\w+, (me\|te\|lhe\|lhes)\b` | *Tom, me ajude*; *Desculpe, me enganei*. |
| `\b(tinha\|tinham\|tenho\|tem\|têm\|havia) (me\|te\|lhe\|lhes) (\w+do\|dito\|visto\|feito\|posto\|escrito)\b` | *tinha me dito*; Portugal: *tinha-me dito*. |
| `STARTNos (vemos\|encontramos\|conhecemos\|divertimos\|casamos\|mudamos)\b` | *Nos vemos amanhã*. Do not generalise to -mos: *Nos termos da lei*. |
| `\b(amo\|vi\|vejo\|conheço\|conheci\|encontrei) (você\|ele\|ela)\b` | A stressed pronoun as object. |
| `\bdeix[ae] eu\b` | *Deixa eu ver*; Portugal: *deixa-me ver*. |
| `\bcheg\w+ em casa\b` | Portugal: *chegar a casa*. |
| `\bcafé da manhã\b` | Portugal: *pequeno-almoço*. "Morning coffee" is possible but rare, so I accept that loss. |
| `\b(o\|no\|um\|do\|este\|neste) final de semana\b(?! e mei)` | Portugal: *fim de semana*. |
| `\b(o\|um\|meu\|teu\|seu\|no\|do\|pelo\|telefone) celular\b` | See E3. |
| `\bbat\w+ papo\b`, `\btoda vez que\b`, `\bcarteira de motorista\b`, `STARTMeu nome é\b` | Brazilian idiom; Portugal: *O meu nome é*. |

**Gerund after other verbs: BLOCKING.** Apply marker 3 to **continuar** and **ficar** when the gerund follows directly (*continua chovendo*, *ficou olhando*). Exempt *sabendo* (*fique sabendo que…*). Add the short forms tô, tá, tava and tavam to estar, and recognise gerunds with a pronoun attached (*fazendo-o*). Never add **ir** or **vir**.

**"Você" plus informal context: no safe pattern.** *Não te trato por você* contains both te and você and is perfectly European. *Para você ver* and *com vocês* also occur in Portugal. The safe signals are word order (*O que você quer?*) and você as object (*amo você*), both covered above.

## C. The filing rule

**1. Require agreement (BLOCKING).** This prevents more errors than any change to the lists.
- **Noun:** the determiner must match in gender and number. Otherwise *Estamos **a jantar*** files *jantar* as the noun.
- **Verb:** the form must match the person. Otherwise *Ele **como** professor…* files *como* as "I eat".

**2. Remove from nounAfter (BLOCKING):**
- **este(s), esta(s), esse(s), essa(s), aquele(s), aquela(s):** *Esta **era** a casa*; *Estes **são** os meus pais*.
- **todos, todas, muitos, muitas, poucos, poucas:** *Todos **são**…*
- **muito, pouco, outro, outra:** *De pouco **vale***; *O outro **vale** mais*.

**3. Restrict in nounAfter (BLOCKING):**
- **o, a, os, as, nos** are also pronouns. Do not file after não, nunca, já, que, quem, se, também, só, ainda, quando or onde (*não a **compra***), or before an infinitive after a preposition (*sem o **saber***).
- **a, ao** never count before an infinitive (*ao **olhar** para ele*).
- **um, uma** do not count after cada (*cada um **vale** dez euros*).
- **são, era, vão** are never nouns after a possessive (*A minha **era** azul*).

**4. Restrict verbAfter (BLOCKING):**
- **me, te, se, lhe, lhes, vos** count only as separate words, not after a hyphen: *Diz-me **como** se faz*; *Faz-me **falta***.
- Remove **também**: *Vendem também **casas***.

**5. Take these words out of the general rule (BLOCKING):** como, para, sobre, entre, nada, fora, cedo, caso, conforme, pelo, pela, pelas. Examples: *não **para** mim*, *já **nada** me surpreende*, *também **pelo** telefone*. File them as verbs only in fixed frames:
- **para:** *(não|nunca|ele|ela) para de* + infinitive
- **como:** *(eu|não|nunca) como* + article or a food word
- **nada:** *(ele|ela) nada (bem|mal|muito)*

**6. Safe additions (NOTE):**
- **nounAfter:** em, de, com, sem, por (not before infinitives; *em casa* and *com gosto* are very frequent); neste(s), nesta(s), nesse(s), nessa(s), naquele(s), naquela(s); alguma, qualquer, boa, bom, nova; dois, duas, três.
- **verbAfter:** quem, ninguém, alguém, isto, isso, aquilo.

**7. Pronoun bias (NOTE).** European Portuguese normally drops the subject, so verbAfter favours sentences in a Brazilian style. Also file *gosto/gostas/gosta/gostam de* at the start of a sentence as the verb.

## D. Tags

These are likely names, not confirmed ones.

- **NOTE. Matching:** ignore case, and treat hyphen, underscore and space as equal.
- **NOTE. keepTags, add:** Portuguese (Portugal), Portugal Portuguese, Continental Portuguese, Iberian Portuguese, português lusitano, português (Portugal), PT-PT, pt_PT.
- **NOTE. brazilTags, add:** Portuguese from Brazil, Portuguese (Brazil), Brazil Portuguese, português (Brasil), PT-BR, pt_BR, ptbr.
- **BLOCKING. Plain "Portugal", "Brazil" or "Brasil":** do not use them until someone has read a sample. They may mark the topic.
- **BLOCKING. Sentences with both kinds of tag:** define the result. I would keep them, since they are probably valid in both varieties.
- **NOTE. Quality tags:** drop sentences tagged as needing a check or a change (such as "@needs native check").
- **NOTE. Authors:** tags are probably sparse, and the author is a better signal. As I remember, Tatoeba exports usernames and self-declared language skills. A checked list of authors from Portugal would beat any tag.

## E. Other risks

1. **BLOCKING. Old spelling under keepTags.** "Kept whatever else it shows" lets *acção* and *óptimo* through. keepTags should override markers 1, 3, 4 and 5, but not 2.
2. **BLOCKING. Inflected forms.** Wiktionary often lists *trens*, *econômicas* or *acções* only as "plural of…", with no regional label. They must inherit the label of the base word, or they pass.
3. **BLOCKING. "Every entry" is too strict in two cases.**
   - *Celular* is also a European adjective (*divisão celular*), so marker 1 probably misses it.
   - *Recepção, aspecto, perspectiva, detectar* and *ruptura* are current in Brazil and pre-1990 in Portugal. Test markers 1 and 2 together: drop a word if each entry is either Brazilian or old.
4. **BLOCKING. Brazilian meanings of shared words.** *Isso é um fato* passes and would illustrate "suit". Show such words only after review or with a clear context word: fato, apelido, camisola, propina, banheiro, sítio, concreto, terno.
5. **BLOCKING. Accents in the code.** In JavaScript, `\b` and `\w` do not treat ê, é or ã as letters, so `\bcafé da manhã\b` fails. Use `(?<!\p{L})…(?!\p{L})` with the `u` flag, and `\p{L}` for `\w`. Never strip accents: esta/está, nos/nós and vos/vós must stay distinct.
6. **BLOCKING. No marker does not mean European.** Most of the corpus is Brazilian, so many neutral-looking survivors will be too. Rank sentences with European evidence first: *estar a* + infinitive, a hyphenated pronoun (*disse-me*), tu forms, *-ámos*, *facto, connosco, equipa, telemóvel, autocarro, comboio*.
7. **NOTE. "Você" as the default "you".** It is right not to mark it, but in Portugal it can sound distant or rude. Limit its share per word and prefer tu or no pronoun.
8. **NOTE. Missing articles.** *Meu pai é médico* and *Tom chegou* are typically Brazilian, but older or literary European usage allows them. Rank them lower and don't drop them.
9. **NOTE. Past tense without the accent.** *Ontem falamos com ele* should be *falámos* in Portugal. Send "ontem" plus -amos (not -ávamos) to the reviewers.
10. **NOTE. For the reviewers, not the filter.** *Tem* for *há* (*Tem muita gente aqui*), *ir em* or *no* for *ir a*, and *Não fala isso!* for *Não fales*. All have valid European readings.
11. **NOTE. Audio.** Do not use Tatoeba recordings unless the speaker is known to be from Portugal.
12. **NOTE. Words beyond the first 1,500.** Nobody reviews these, so have a teacher read a random sample of kept and dropped sentences before release.
