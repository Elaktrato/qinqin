# Travel Portuguese (Portugal): review notes

`course.json` (a specialised course of 12 units in 3 sections: getting there, out and about, when things go wrong)
was written for qinqin and **reviewed by agents acting as native-speaker teachers, not yet by a person**; the
manifest's attribution and notice say so. The owner reviews and corrects it later, in use. Licence: CC BY-SA 4.0
(`LICENSE`).

## How it was made

1. **Draft (the writer, 2026-12-24).** Sections, units, notes, build items, checks and one dialogue or short text per
   unit, in European Portuguese (comboio, autocarro, casa de banho, telemóvel, o senhor / a senhora) for learners at
   about A1–A2, with explanations in English and German. Each unit lists its own words, looked up in the Portuguese
   dictionary on the server; twelve `pt-grammar` lessons (one per unit) are placed where they fit the scene.
2. **Two teachers, independently**, with the whole course:
   - `pt-teacher-1`: a native European Portuguese speaker from Porto, a Portuguese teacher who used to work in tourism.
   - `pt-teacher-2`: a Portuguese–German bilingual teacher from Coimbra living in Cologne, who teaches European
     Portuguese A1–A2 to German speakers.
   They raised 70 items (14 must-fix).
3. **Adjudicator** (`pt-adjudicator`: the director of studies at a Portuguese language school in Lisbon, a native
   speaker fluent in English and German), who decided every item: 61 applied, 8 applied in another form, none rejected,
   1 left for the owner. The source is `special-courses/pt-travel/*.py`; `gen.py` writes `course.json`.

## What the review changed

- **Facts, checked on the web in December 2026.**
  - Lisbon's historic *elevadores*: Glória, Bica, Lavra and the Santa Justa lift have been out of service since the
    Glória accident of 3 September 2025 (Graça reopened on 30 April 2026). The note no longer presents them as
    transport; it says most are still closed, points to the Carris website, and the example now takes the tram.
  - The Lisbon paper card is the *navegante ocasional* (formerly Viva Viagem), 50 cents, as CP sells it.
  - Porto's metro has no gates: validate the Andante on the platform before boarding and again when you change (CP's
    Andante page).
  - Non-EU visitors are registered by the EU Entry/Exit System (fully running since 10 April 2026) with a photo and
    fingerprints. ETIAS has been postponed to 2027, so the note says "check the current entry rules" instead of
    naming it.
- **Portuguese lines.**
  - *Não preciso de saco* (the customer's own words; *Não precisa* was a Brazilian-style shortcut).
  - Julia, a German tourist, carries *o meu cartão de identidade*, not the Portuguese *cartão de cidadão*.
  - Sophie, on the phone, says *os dados móveis não funcionam* (not "no signal" while she is calling).
  - Counter staff say *Faça favor.*, *Diga.* or *Sim, diga.*, never *Diga, por favor*; the hotel answers with its name,
    not *Estou?*, and the caller says *Fala a Sophie Braun*.
  - The waiter dialogue: Ana is allergic to shellfish and asks for a vegetarian dish (no "I'm vegetarian… no, I'm
    not"); Paul asks *Pode trazer a conta?* (no double *favor*).
  - *Venho passar uma semana de férias*; *suba as escadinhas* (not a street name); *ao fim do quarteirão*; *O quarto
    fica no segundo andar*; *Liguei para o banco com o telemóvel do meu namorado*; *Queria levantar dinheiro*;
    *Socorro! / Ajudem-me!*; *À segunda-feira muitos museus estão fechados*; *o Museu do Azulejo*; *Só não se pode
    trepar às muralhas* (at São Jorge visitors do walk the walls).
  - Checks: *Estou uma reserva* as a clearly wrong answer; the Schengen check is now a yes/no question with matching
    answers in both languages.
- **Explanations.** *marisco* is shellfish (*peixe* is fish), so every English "seafood" became "shellfish" (the
  German *Meeresfrüchte* stays). The meaningless sentence about shop signs became *caro / barato* in use and the
  January and July *saldos*. *Saber* is labelled as knowing a fact. One line on the three jobs of *ligar*; *Suprimido*
  and *Atrasado* on the departure board; *Queria o dinheiro de volta* as the everyday refund phrase; *mala* is also a
  handbag; *se faz favor* explained in unit 1; *um cimbalino* in Porto; drivers must stop at a *passadeira*, but wait
  until they do.
- **German.** *Wie komme ich zu…?*; *Stadtführerin*; *multa (Strafe)*; *Am Flughafen Lissabon ist viel los*; *Ein
  Ticket beim Fahrer kostet mehr*; *werden … nach quilo verkauft*; *die Unterlagen deiner Reiseversicherung*; the
  hotel's *Nummer des Zimmers (quarto) und das Stockwerk (andar)* and *Handtuch (toalha)*; *Und von der Straße kommt
  viel Lärm*; *Vor allem mag ich…*; the transport card is a *Fahrkarte*, so it no longer clashes with the *Karte* (map)
  in the next line.
- **Word cards (step 4b checked).** Every listed word was run through the real fill with `QINQIN_COURSE_GLOSSES=1`
  and every logged gloss read. Portuguese readings are IPA and identical across a spelling's entries, so `form|reading`
  cannot pin an entry: a word whose card showed another meaning was swapped or dropped.
  - Dropped because the card showed another word (an adjective or another noun entry wins): *metro* (metre),
    *elétrico* (electric), *quarto* (fourth), *andar* (to walk), *elevador*, *empregado* (employed), *imperial*,
    *tamanho* (huge), *provador* (testing), *caixa* (box), *contribuinte* (contributory), *comprimido* (compressed),
    *seguro* (safe), *esquadra* (fleet), *carregador* (carrier), *responsável*, *gerente*.
  - Dropped because the meant sense is not the first one shown: *linha*, *revisor*, *carregar*, *atravessar*,
    *experimentar*, *talão* (heel), *levantar*, *tempo* (time), *receita* (recipe), *rede* (net), *tomada*, *engano*
    (deceit), *desculpa* (pretext). Also dropped as unused in their unit: *frente*, *cama*, *preço*, *consulta*,
    *sinal*, *erro*, *devolver*; *ajuda* became *ajudar* (*Ajudem-me!*).
  - Added: *ida*, *regresso*, *viagem*, *caminho*, *noite*, *balcão*, *marisco*, *peixe*, *calças*, *casaco*,
    *aprender*, *brisa*, *medicamento*, *dados móveis*, *culpa*; *país*, *chuva* and *emergência* are now used in
    their notes. 200 words, all found in the dictionary, 0 unplaced. Accepted as close enough: *porta* (door, for the
    gate), *despachar* (dispatch), *ida* (going), *lugar* (place), *reserva* (reserve), *receção* (reception), *caro*
    (dear), *fotografia* (photography).
- **Not applied, and why.** Nothing was rejected. Where the teachers differed: the waiter dialogue uses teacher 2's
  version (it teaches the vegetarian question) with teacher 1's "shellfish"; the castle rule uses teacher 2's *trepar
  às muralhas* (teacher 1's *comer aqui dentro* does not fit a scene on the walls); *Tem cartão?* stays in Portuguese
  (natural at a tram stop) and only the translations changed. *obrigado* stays in tr-smalltalk, whose note teaches
  *obrigado / obrigada*. Not cards, because the dictionary lacks them or shows another meaning: *saldos* (*saldo* shows
  "balance"), *fino* ("thin"), *escada* ("ladder"; the text keeps *escadinhas*), *centro de saúde*, *em frente*,
  *suprimido*. The contactless-card tip for the Lisbon metro was left out (teacher 1 was not sure it is current).

## Left for the owner

- **Word cards that need the dictionary pack** (my recommendation: yes, then put the words back). The core words
  *quarto* (room), *andar* (floor), *metro*, *elétrico* (tram), *elevador* (lift), *empregado* (waiter), *tamanho*
  (size), *provador*, *caixa* (till), *contribuinte*, *comprimido*, *seguro* (insurance), *carregador* (charger),
  *responsável*, *gerente*, *imperial* and *fino* (beer) resolve to an adjective or another noun entry with the same
  IPA; *talão* (receipt), *receita* (prescription), *tempo* (weather), *carregar* (top up), *revisor*, *tomada*
  (socket), *engano* (mistake), *levantar* (withdraw), *experimentar* (try on) and *desculpa* show another sense first;
  *esquadra* has no police-station sense and *linha* no railway-track sense. The fix belongs in
  `server/tools/portuguesepacks` (entry ranking and `gloss-overrides.tsv`), or in a way for a course to name an entry.
- **Queixa Eletrónica** (teacher 1 #27): reporting some thefts online through the MAI portal. [Yes, one line in
  tr-lost, after checking which offences and languages the portal accepts.]
- From both teachers' gap lists, larger additions that need new notes:
  - Tap water and *natural ou fresca?*, *sem glúten / sem lactose / não como carne* [yes: one page in tr-cafe].
  - Prices in speech (*doze e quarenta*, *euro e meio*, decimal commas on labels) [yes: one page in tr-shopping].
  - Check-out and leaving luggage (*A que horas é o check-out? Posso deixar a mala aqui?*) [yes: tr-hotel].
  - *Não percebi* and *Fala inglês?* on day one [yes: one example each in tr-airport].
  - Taxis and ride-hailing (receipt, luggage supplement, night tariff, licensed apps, *É para o nome de…*) [yes: a
    page in tr-tickets].
  - Beach safety flags and the *nadador-salvador*; wildfire season alerts [yes: a note in tr-help or the culture
    course].
  - Driving: car hire, tolls and Via Verde, electronic-only motorways, petrol stations [a separate unit, later].
  - MB WAY (travellers cannot use it but are asked); Sunday, holiday and August closures; accessibility words; young
    staff switching to *tu* [one line each where they fit].
  - Culture: fado etiquette, the *santos populares*, regional food (francesinha, bifana, prego, caldo verde) [for the
    planned culture course, not this one].
