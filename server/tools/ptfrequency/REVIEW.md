# pt-frequency: teacher review (P5a, #737)

Two teachers, independently, and an adjudicator who saw both reviews and the builder's hard facts (`claude -p --effort
high`, no tools; Portuguese plan §4). They are agents acting as native-speaker teachers of European Portuguese, not yet
a person; the pack's notice says so.

- `pt-teacher-1`: a native speaker from Lisbon, fifteen years teaching Português Língua Estrangeira to adults (A1–B2,
  CAPLE), strict about pt-PT usage, AO1990 spelling as Portugal applies it, clitics and register, quick to flag
  Brazilianisms;
- `pt-teacher-2`: a native speaker from Porto who lived in Germany, teaches Portuguese to German- and English-speaking
  adults and writes graded readers;
- `pt-adjudicator`: the head of a PLE department at a Portuguese university.

## Round 1 (2026-12-20): the Top 500 material

**What was reviewed.** `pt-words` (P2, #736) is not built yet, and the cloud cannot reach kaikki.org, so the lemma
ranking itself could not be produced here. The teachers reviewed the **1,200 most frequent forms** of the pinned list
(rank, form, count; they hold the main forms of almost every word of the future Top 500) and 150 rarer forms chosen for
the spelling and Brazilianism questions, as the material of a Top 500 deck for adult A1–A2 learners: junk, names,
vulgarity, Brazilianisms, old spellings the automatic rule misses, and missing core words. The builder's hard facts given
to the adjudicator: a line that names a word the dictionary lacks matches nothing (and is reported); the automatic
pre-1990 rule never moves a word that exists (facto, contacto, secção, pacto stay: ruling P1.5); a spellings line has
one target; a form shared by several words counts for each established one, with no hand split and no cap; a Brazilian
line removes a word's count unless the dictionary marks it; the list is never edited.

**Both teachers:** the list is clearly European (tu-forms estás, tens, sabes above você; equipa, telemóvel, rapariga,
miúdo, fixe, pronto, sítio, altura, connosco, facto, contacto, bebé); Brazilian leakage (pra, idéia, garota, the gerund
fazendo) is small. The distortions are the subtitle ones: names, English, dubbing translationese (você, lamento,
esposa, Sr.), crime/war/sci-fi words (polícia, arma, capitão, dólares), and too little everyday A1 life.

**Decided by the adjudicator** (all applied; the files carry each line's reason):

- `stoplist.tsv`: 26 names (John, Jack, Sam, Michael … Maria, João; Jesus and Cristo, mostly dubbed exclamations;
  América; Deus stays: meu Deus, graças a Deus) and 8 very strong obscenities and slurs (puta, foder, foda, foda-se,
  caralho, cabrão; cona and paneleiro as a precaution for the Top 2000) as words; 32 listed forms (English: the, i, you,
  and, to, of, yeah, okay, hey; interjection noise: ok, oh, ah, ei, uau, uh, hmm, hum; fragments s, á, iorque; mr, mr.,
  mrs., miss; fbi; tom, whose count is the name Tom; tradução, inflated by subtitle credit lines; and the strong
  obscenities again as forms, so that puta cannot land on puto, "kid").
- `spellings.tsv`: 56 forms the automatic rule misses: accents the 1990 agreement dropped (pára → parar, vêem → ver,
  dêem, lêem, crêem, vôo, enjôo, abençôo, pêlo → pelo the noun, pêra, pólo, jóia, bóia, heróico), hyphens it dropped
  (hei-de, há-de, hás-de, hão-de → haver; fim-de-semana, casa-de-banho, dia-a-dia, auto-estrada, pára-quedas,
  pára-choques), old Brazilian spellings (idéia, estréia, platéia, assembléia, européia, geléia, apóio, the trema:
  tranqüilo, freqüência, agüentar, cinqüenta, conseqüência, lingüiça; registro → registo), abbreviations (sr., sra.,
  dr., dra.), clipped forms (pra, pro → para; tá, tô → estar) and broken forms (nao, näo → não).
- `brazilian.tsv`: 8 Brazilian-only words with the pt-PT word instead: cadê (onde está?), né (não é?), geladeira
  (frigorífico), xícara (chávena), grana (dinheiro), ônibus (autocarro), esporte (desporto), time (equipa).

**Disputed points, as decided:**

- *ok, oh, ah, ei, uau*: all stopped (teacher 2). Learners know them, ei is dubbed "hey"; the pt-PT equivalents (está
  bem, pronto, olha) count anyway. *ai* stays, a genuine pt-PT interjection.
- *pra, pro, tô*: counted for para and estar (teacher 1), not branded Brazilian: they are clipped uses also heard in
  pt-PT speech ('tou, p'ra) and can never surface as cards. *tá* → estar, confirmed.
- *banheiro*: not Brazilian (teacher 1): pt-PT banheiro is a beach attendant; listing it would delete the word. The
  "bathroom" sense is a sense label for P2.
- *foda, foda-se*: stopped as words beside foder, and as forms (Wiktionary gives them their own headwords).
- *dra.* → doutora (the build reaches doutor if doutora is only its form).
- *tradução*, *tom*: stopped as forms; the losses (tradução as a word, tom "tone") are recorded for the level lists.
- *registro*: a spelling of registo, not a Brazilian word.
- *homographs* (para, como, consigo, foi, pelo, casa, era): left to the build's established-word rule; sente-se may
  count for sentir only, accepted since sentar keeps senta-te and its other forms.
- *Brazilian senses* of garota, garoto, moça, moço, cara, legal, celular, trem: not listed (both teachers): sense labels
  are P2's variety overrides. Cards must give the pt-PT words (rapariga/miúda, casa de banho, telemóvel, comboio).
- *você* keeps its count; its card teaches tu and o senhor/a senhora first and says você can sound blunt in Portugal.

**Missing core words** (recorded for the estimated level lists, P5b, and the theme decks, P17; the frequency list is
never edited): euro, preço, custar, barato, comboio, autocarro, metro, bilhete, estação, pequeno-almoço, almoço,
almoçar, pão, leite, peixe, restaurante, supermercado, morar, morada, casa de banho, fim de semana, estudar, aula,
cadeira, português, férias, praia, chuva, chover, calor, calhar (se calhar), giro, the days of the week, the months, the
numbers (the adjudicator: the full set 0–100), the basic colours, and tom and tradução at B1. Both teachers: the Top 500
of a film corpus must be paired with a hand-made A1 core list.

**Notes for other items** (not this pack's): register labels on bué, fixe, pá, gajo, gaja, merda, porra (P8 cards);
cross-variety warnings on rapariga and puto; obrigada as a form of obrigado; multiword headwords (fim de semana, casa de
banho, se calhar, por favor, com licença) need dictionary support (P2/P3), or their counts scatter onto the parts.

**Blocking left: none.**

**To check at pin time** (owner, §6): the build's `REPORT-frequency.md` lists "The Top 500 as the decks take it",
the lemma ranking this round could not see. Before the pack is pinned, that list gets the same review (round 2): junk
that reaches it through a lemma the forms did not show, Brazilian words `pt-words` does not mark, and the stoplist and
spellings lines that matched nothing.
