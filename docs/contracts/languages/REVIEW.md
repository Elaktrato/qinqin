# Teacher review: the Portuguese matching rules (#735)

The rules of `diacritics.json`, the Portuguese cases of `../cards/typed-answers.json` and `../offline/search.json`,
the curated minimal pairs (`apps/web/src/lib/languages/minimalPairs.ts`), the "Older spelling" notes on Project
Gutenberg's Portuguese books and the voice hint decide what a learner of European Portuguese is told is right, wrong or
found. They were reviewed on 2026-12-20 by agents acting as native European Portuguese teachers (Portuguese plan §4:
`claude -p --effort high`, no tools): **pt-teacher-1** (Lisbon, fifteen years of PLE for adults, CAPLE preparation),
**pt-teacher-2** (Porto, teaches German- and English-speaking adults, writes graded readers) and **pt-adjudicator** (head
of a PLE department), who saw both reviews and the builder's facts and decided every point. **Reviewed by agents
acting as native-speaker teachers, not yet by a person** (`humanReviewed: false`).

## Round 1

Both teachers confirmed every example for AO1990 as Portugal applies it (ação, ótimo, direção, adotar, acionar,
receção, dececionar, exato, ato; Portugal keeps facto, pacto, contacto; fato "suit"; pôde and pôr compulsory;
económico vs Brazilian econômico; ônibus Brazilian). Applied, as the adjudicator decided:

- **Curated minimal pairs** (both, blocking): the check of "another word" read only the dictionary's headwords, and
  most pairs teachers correct are inflected forms (está, têm, pôde, dê). A list of pairs now joins the headwords:
  a/à, as/às, aquele(s)/àquele(s), aquela(s)/àquela(s), aquilo/àquilo, e/é, esta/está, estas/estás, por/pôr,
  pode/pôde, tem/têm, vem/vêm, contem/contém/contêm, obtém/obtêm, mantém/mantêm, detém/detêm, pais/país, nos/nós,
  vos/vós, da/dá, das/dás, de/dê, se/sé/sê, mas/más, porque/porquê, que/quê, avó/avô, bebe/bebé, pratica/prática,
  publico/público, duvida/dúvida, fabrica/fábrica, secretaria/secretária, maca/maça/maçã, caca/caça, faca/faça,
  manha/manhã, saia/saía, sai/saí, la/lá, ate/até. Left out on purpose: pára/para and pêlo/pelo (spellings from before
  1990, the same word today).
- **A Brazilian accent spelling is a slip, not another word** (teacher 1): the marks are required only when the typed
  form is itself another word, or when it has no marks at all and the answer has a partner (avo says neither avó nor
  avô). So bebê for bebé is right with the correction, as econômico for económico.
- **-ámos** (teacher 2, over the builder's proposal to defer it; teacher 1 wanted the accent always required, rejected:
  AO1990 makes it optional): falamos typed for the past falámos is right with a correction; falámos typed for the
  present falamos is wrong.
- **Spellings of the same word never count as another word** (teacher 2, blocking): the card's own entry and entries
  whose `variety` is `BR` or `pre1990` are left out; a double spelling (sector/setor) must be one entry in P2.
- **Regression cases** (both): opção, secção, contacto, apto, rapto are found as themselves and never become oção,
  seção, contato, ato, rato; factos, pactos, contactos, raptos find no fato, pato, contato or rato. "Cafezinho" (reads
  Brazilian) replaced by "cafetaria" in the search fixture. Contract cases added: a/à, tem/têm, obtem/obtém, caca/caça,
  bebe/bebé, bebê, falamos/falámos, Janeiro (case is ignored), trem and registro (Brazilian words, wrong).
- **Gutenberg** (both): the reforms are 1911, 1945 and 1990 (the example is pharmacia, not "pharmácia"); one line above
  the list now also says that some books are Brazilian Portuguese (per book it cannot be known).
- **No Portuguese voice at all** (adjudicator): in the Android app Settings → Audio now says no Portuguese voice is
  installed (as for Chinese and Japanese); the device voice stays silent and its play buttons do not appear.

Not now, with the item they belong to:

- Inflected forms from the form index joining the check, and which forms may block a match (numero, historia must
  not; pratica, fabrica should), with forma/fôrma and demos/dêmos: **P3**. Hyphens (fim-de-semana, hei-de,
  auto-estrada) as today's forms, only where the result is a dictionary word (cor-de-rosa keeps them): **P3**.
- Double spellings as one entry, checked against the VOP (sector/setor, carácter/caráter, ténis/tênis, bebé/bebê,
  económico/econômico); Brazilian spellings without the consonant (contato for contacto) as `BR` spellings of the
  entry, right with a "pt-BR" correction unless they are another pt-PT word (fato): **P2** (a blocking acceptance test
  there).
- The correction's label ("Atenção ao acento: café", "pt-BR; em Portugal: económico", "older spelling"): **P8**; the
  adjudicator asks that it ship in the same release as these rules.
- Stricter dictation from B1, and a warning on dictation cards when only a Brazilian voice speaks: for the owner
  (ruling 8.6 accepts accent slips) and a follow-up.
- ph → f, th → t, y → i lookups in old texts: **P19** (#752: `lemma/README.md`, "Older Portuguese spellings").

The adjudicator found no blocking point left in P1 after these changes.

## P3 (#741)

The conditions above for P3 (inflected forms in the check, which of them block, forma/fôrma, demos/dêmos, the hyphens)
were reviewed with the clitic rules by the same three agents: `plugins/data/pt-lemma/REVIEW.md`. In short: another
form of the answer's own word blocks; a form of another word blocks only with a frequency pack whose counts leave out
other words' forms written without their marks, within its 5,000 most frequent words (`pt-frequency` since #812, with the teachers' verdicts on the pairs ranked
2,000 to 8,000); fôrma, dêmos and
-ámo- before a pronoun work as -ámos; the hyphens the 1990 agreement dropped are older spellings, and a missing or
extra hyphen or space is corrected unless it makes another word.

