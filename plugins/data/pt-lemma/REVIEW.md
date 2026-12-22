# Teacher review: the Portuguese clitic rules, form index and typed-answer rules (#741)

What item P3 decides for learners — the clitic rules of this pack and their reason texts, which pronoun entries the
pop-up shows after the verb, the labels of the form index (`pt-forms`), how a contraction's parts are read, which forms
count as "another word" in a typed answer, the optional accents, the hyphens the 1990 agreement dropped, and the
Reader's test paragraph — was reviewed on 2026-12-21 by agents acting as native European Portuguese teachers (Portuguese
plan §4: `claude -p --effort high`, no tools): **pt-teacher-1** (Lisbon, fifteen years of PLE for adults, CAPLE
preparation), **pt-teacher-2** (Porto, lived in Germany, teaches German- and English-speaking adults, writes graded
readers) and **pt-adjudicator** (head of a PLE department), who saw both reviews and the builder's facts and decided
every point. **Reviewed by agents acting as native-speaker teachers, not yet by a person** (`humanReviewed: false`).

What they saw: every rule of the table (grouped by reason), the form labels, the contraction rule, the typed-answer
rules with the frequency numbers of FrequencyWords, and the paragraph; in round 2 the adjudicator saw the results the
contract tests now expect (`docs/contracts/lemma/pt-forms.json`, `docs/contracts/cards/typed-answers.json`).

## Round 1

Both teachers confirmed the enclisis, -lo/-la, -no/-na, -mo-nos and mesoclisis groups, every example, that wrong extra
candidates (amá-lo → amaz) do no harm, the verb-then-pronoun order, the English form labels, the participles (aceite,
aceites), the contraction parts do, à, daquele, dele, num, the optional accents fôrma and dêmos (AO1990 Base IX has no
other), the hyphen rules (fim de semana, autoestrada, contrarregra, antissemita, coautor; cor-de-rosa, micro-ondas,
anti-inflamatório keep theirs), and that the paragraph is natural pt-PT. Applied, as the adjudicator decided:

- **The pronoun entries come from the rules that fired** (both, blocking): the first version showed the parts after the
  first hyphen that a list named, so dá-no-lo showed "no" ("him, after a nasal") where it is nos, and dou-vo-lo no vos.
  Now each reason names its pronoun and the pop-up shows them after the verb in the order they stand in the word
  (dá-no-lo: dar, nos, o); the lo and no forms show the entry o/a/os/as.
- **Pronoun contractions** (both, blocking): in mo, lho … the second part is the pronoun, never the article; a part is
  the preposition only if it is one, and a later part the article only after a preposition.
- **haver + de** (teacher 1, blocking): only hei-de, hás-de, há-de, heis-de, hão-de were hyphenated before 1990
  (Base XVII); havemos-de and haveis-de are no older spellings.
- **Frequency contamination** (both, blocking): subtitles write historia for história, so a lemma count that adds all
  forms would rank historiar high and fail historia for história. A form of another word blocks a typed answer only
  when that word is among the **5,000** (both teachers; not 3,000) most frequent of a frequency pack whose counts leave
  out every form that is another word's form without its marks; no such pack exists yet (`pt-frequency`, P5a #777, is
  asked for it), so today only the curated pairs block.
- **Another form of the answer's own word always blocks** (teacher 2, blocking): mantém for mantêm is wrong even
  without a frequency pack; the optional accents and the same form spelled before 1990 (lêem for leem) are not other
  words.
- Reason texts in plain words (both): "pronoun o (written lo)", "pronoun lhe (inside the verb)", "pronoun mo (me + o)",
  "pronoun lho (lhe/lhes + o)", "haver de (older spelling)", and "attached pronoun" for the pronoun's own entry (not
  "clitic pronoun", not "mesoclisis").
- Rules added: tem-lo → tens, mantém-lo → manténs, põe-lo → pões, é-lo → és (both); two pronouns inside the verb
  (dir-se-lhe-ia, dar-no-lo-á, dar-vo-lo-ei; teacher 1); hei-de … in the Reader (teacher 2, with teacher 1's list);
  dão-nos keeps both readings, nos ("us") first, os ("them") second (teacher 1 blocking, decided as advice).
- Wiktionary's "per + lo" of pelo is read as por + o (teacher 1).
- Curated pairs (both): the plurals duvidas/dúvidas, praticas/práticas, fabricas/fábricas, publicas/públicas,
  secretarias/secretárias, and inicio/início, anuncio/anúncio, negocio/negócio, critica/crítica, analise/análise,
  copia/cópia, pronuncia/pronúncia, calculo/cálculo, habito/hábito, sabia/sábia, formula/fórmula.
- A missing or extra hyphen or space is right with a correction (teacher 2 over teacher 1): cor de rosa for
  cor-de-rosa, chamase for chama-se; unless the answer written as one word is a word or a form (pedia for pedi-a is
  wrong). "se chama" for chama-se stays wrong.
- -ámos before a pronoun (teacher 1): sentamo-nos for sentámo-nos is right with a correction, the reverse wrong.
- co + h keeps its hyphen (co-herdeiro; teacher 1 over teacher 2: AO1990 Base XVI's own example); co + r/s doubles
  (corréu, cosseno).
- Older spellings the rules cannot derive (both): pára-quedas → paraquedas, pára-quedista → paraquedista, pára-choques
  → para-choques, pára-brisas, pára-raios, pára-lamas, manda-chuva → mandachuva, sócio-económico → socioeconómico.
- P2 overrides: enjôo → enjoo and bóia → boia (pre1990); vôo, jóia, heróico were there.
- A non-breaking hyphen (U+2011) is read as "-" by the rules (teacher 2).
- The paragraph (both): "Ontem fui à praia com os meus amigos. A minha irmã chama-se como a avó. Amanhã dar-lhe-ei o
  livro do pai, porque ela quer lê-lo." (teacher 2's version: one register, the future after amanhã, a -lo form), with
  the adjudicator's assertions (chama-se shows no noun chama; avó no avô).

Already true (builder's facts, confirmed): a rule's result must be a verb (no chama "flame", vez, tez, por, trás); the
rules are accent-sensitive (dar-te-ás, dar-se-á); the pronoun is held to its part of speech (se not "if", a not "the");
Brazilian and pre-1990 spelling entries are the same word as their headword; the table gives the imperative dêmos and
both labels of falarmos; Portugal's participle is kept where Wiktionary gives two.

Not applied, and why:

- **Soft hyphen (U+00AD) deleted** (adjudicator): the word splitter is shared by the server and the web app for every
  language and splits at a soft hyphen today; changing it is a tokeniser item of its own (later).
- **dão-nos naming both readings in the verb's reason** (round 2, advice): a lookup shows one chain per entry; the
  pronoun entries nos and os both follow the verb.
- **A variant spelling counts as the same word only for the same part of speech** (adjudicator, interim accepted): the
  check compares the spelling the variant names, not its part of speech; P8, which has the card's part of speech,
  completes it. Tests pin today's behaviour (pêlo does not block the contraction pelo).
- Later, as decided: reflexive senses first (chamar-se, P19); subject pronouns in the labels and "absolute superlative"
  (the item that translates labels); homograph order pelo/pelo (P19); the cards' correction texts ("Brazilian spelling;
  in Portugal: bebé", "In Portugal: chama-se") and a subjunctive "demos" card (P8); the avó/avô/avo triple and the hand
  check of blocking pairs ranked 2,000–8,000 (with P5a); ei-lo (P19).

## Round 2

The adjudicator checked the results against round 1: nothing blocking left once standalone mo → me, o and lho → lhe, o
and the frequency gate (a decontaminated pack blocks pratica for prática, an unmarked one does not:
`server/internal/api/portuguese_forms_test.go`) are covered by tests; asked for tests of dar-no-lo-á, dar-vo-lo-ei,
dou-vo-lo, tem-lo, à, per, duvidas, crítica, manda-chuva and the -êem forms (lêem for leem, dêem, prevêem: right with a
correction), all added. The search fallback tries each rule's spelling (spaces for a compound with a linking word, the
joined form with r/s doubled for a prefix) when the query finds nothing. **The adjudicator found no blocking point
left in P3.** The request to P5a (#777) goes with the report.
