# Portuguese culture (Portugal): review notes

`course.json` (a specialised course of 12 units in 3 sections: people, everyday life, the country) was written for
qinqin and **reviewed by agents acting as native-speaker teachers, not yet by a person**; the manifest's attribution
and notice say so. The owner reviews and corrects it later, in use. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **Draft (the writer, 2026-12-24).** Sections, units, two notes per unit, build items, checks and one reading text
   per unit (a dialogue, a blog post, a letter, an interview, a list), in European Portuguese for learners at about
   A2–B1, with explanations in English and German. Each unit lists its own words, looked up in the Portuguese
   dictionary on the server; twelve `pt-grammar` lessons (one per unit) are placed where they fit the text.
2. **Two teachers, independently**, with the whole course:
   - `pt-teacher-1`: a native European Portuguese teacher from Lisbon.
   - `pt-teacher-2`: a native European Portuguese teacher from Porto who teaches Portuguese in Germany.
   They raised 76 items (30 and 46; 7 must-fix) and checked the facts on the web.
3. **Adjudicator** (`pt-adjudicator`: the director of studies at a Portuguese language school in Coimbra, a native
   speaker fluent in English and German), who decided every item: 63 applied, 10 applied in another form, 3 rejected;
   the larger additions from both gap lists are left for the owner. The source is `special-courses/pt-culture/*.py`;
   `gen.py` writes `course.json`.

## What the review changed

- **Facts, checked on the web in December 2026.**
  - Foreign residents: AIMA's *Relatório de Migrações e Asilo 2024* gives 1,543,697 foreign residents, 31.4 % of them
    Brazilian. cu-today now says "according to official figures (2024), almost a third … by far the largest group"
    (it said "more than a third", true for 2023).
  - Smoking in cafés and restaurants has been banned since 1 January 2008 (Lei 37/2007), with few exceptions; the note
    no longer says it "has become rare".
  - Full-time week: 40 hours in private companies, 35 in the civil service (Lei 18/2016).
  - The national football team won the UEFA Nations League in 2019 and 2025 (beat Spain on penalties, 8 June 2025),
    added beside Euro 2016.
  - Pastéis de Belém: the Belém bakery has made them since 1837 and uses *Pastéis de Belém* as its own registered
    name; other cafés in Belém sell pastéis de nata. The note said the tart "is called pastel de Belém" in Belém.
  - "Millions sold a day" had no source (the teachers found tens of thousands a day in Belém, millions a *year* for
    the big chains): the cu-icons text keeps the passive without a number.
  - The bolo-rei *brinde* is a tradition many bakeries dropped years ago, not a legal ban (RTP); the letter's
    childhood memory stays true.
  - 1 November is All Saints' Day (graves are visited then because it is the holiday); the English said "the day of the
    dead".
- **Tone.** "Germans and Swiss are known for being direct" became a line addressed to anyone used to direct speech.
  The Porto/Lisbon dialogue no longer says "like all alfacinhas", "people are friendlier" or "the food is better"
  (*como muita gente de Lisboa*, *as pessoas aqui são muito diretas*, *come-se muito bem*); the Azores accent line is
  now "for many people, the São Miguel accent is hard to understand" (also the build). "Titles matter more than in
  Germany" became "are used more widely". *Já ninguém anda com dinheiro* became *Já quase não ando com dinheiro:
  pago quase tudo…* (the note itself says small cafés prefer cash).
- **Portuguese lines.** *as filhós* (feminine); the bolo-rei line made sense again (the cousins hunt for the toy,
  nobody wants the bean); *Este bolo é de comer e chorar por mais*; *Este vendedor é um chico-esperto* (*esperto* is
  mostly "clever"); the granddaughter keeps to the third person (*quando a avó era nova*), and the note now teaches
  that point; *E agora fazem-se em quintas*; *Quando estou fora, tenho saudades*; Julia says *O Tiago chama-lhe Quim*;
  *Não, não, não é preciso!*; in the Minho one asks for *uma malga de vinho verde*.
- **Explanations.** *quinta* as a country estate, often with vineyards, rented for weddings; *os noivos* (bride and
  groom; fiancé(e) before the wedding) with an example; *o batizado* and *o batismo*; *guitarra* (the Portuguese
  guitar) and *viola* (the classical guitar); *Parabéns!* on a birthday; the *figa* described; *um café* everywhere,
  *bica* and *cimbalino* as local words; the Queima das Fitas above all for final-year students; Christmas Day marked
  as a holiday; octopus at the Consoada in parts of the north; municipal holidays "often" a patron saint; *terra* here
  is home town or village; the UNESCO sentence in correct English; *Dona* never with the surname alone.
- **German.** The broken "Wer zum Geburtstag einlädt oder wenn …" sentence; *Grüß deinen Vater von mir*; *Ingenieure
  werden mit engenheiro angesprochen*; *Sie* in the checks for *Esteja à vontade* and *Deixe estar*; *ich muss morgen
  früh raus*; *Im August gibt es ein Fest*; *Im Sommer geht man vor allem an den Strand*; *Würde sie nicht bezahlen*;
  *Ich habe eine Siebzehn*; *einen Platz bekommen hatte*; *Pois drückt … aus*; *Mich auch* became *Freut mich auch*;
  *Der Minho*; *zu petiscos*; *Die Mahlzeiten eines Tages*; *Man kann den Leuten nur vor den Kopf gucken*; *die Mieten
  steigen seit einiger Zeit*; *Menschen, die remote arbeiten* for "digitale Nomaden".
- **Story titles** (the final titles of PR 967, named once each where the story fits): *A voz do fado* in cu-media,
  *Um verão no Algarve* and *Uma semana nos Açores* in cu-regions.
- **Word cards (step 4b checked).** Every listed word was run through the real fill with `QINQIN_COURSE_GLOSSES=1`
  and every logged gloss read. Portuguese readings are IPA and identical across a spelling's entries, so
  `form|reading` cannot pin an entry: a word whose card showed another meaning was swapped, or the note was made to
  match the card.
  - Swapped: *litoral* (adjective "coastal") → *costa*; *habitação* ("the act of inhabiting") → *arrendamento*
    ("lease", now in the note); *aplicação* → *app*; *passa* ("dried fruit") → *uva passa* (its card says "raisin");
    *horário* (unused, "timetable") → *fazer ponte*, which the unit teaches. Added: *mau-olhado* (taught in the note).
    *cortiça* moved to cu-icons, where it is used.
  - Made to match the card: *quinta* (wine estate), *noivo* / *noiva*, *batismo*, *parabéns*, *guitarra*, *terra*.
  - Listed words that appeared only in English or German are now in the Portuguese of their unit: *nome próprio*,
    *simpático*, *flor*, *avô*, *escola*, *universidade*, *colega*, *chefe*, *emprego*, *crisântemo*, *estádio*,
    *passear*, *feriado*, *procissão*, *ilha*, *montanha*, *planície*, *queijo*, *reciclagem*, *lata*.
  - Accepted as close enough: *esquina* (angle), *pastelaria*, *fadista*, *padroeiro*, *partilhar* (to share),
    *interior* (adjective "inner; interior"), *visita* (visit; *a visita* is also the guest), *alfacinha*.
  205 words, all found in the dictionary, 0 unplaced.
- **Not applied, and why.** *O senhor é a visita* stays (teacher 1 #25): teacher 2 named it as natural, and Dona
  Lurdes speaks to Lukas formally throughout. *noivo* / *noiva* stay and are taught (teacher 1 #16) rather than dropped
  (teacher 2 #25): the unit is about weddings and both cards show a true meaning. *bocado* / *bocadinho* are not
  listed (teacher 2 #36): their cards show "mouthful" and "diminutive of bocado". Teacher 1's "every pastry shop"
  was too strong; the cu-icons text uses teacher 2's "all over the country and abroad". The Volta transition date
  (August 2026) was not added: it is past; "(at the time of writing)" stays. *roupa velha* on the 25th was not added
  to the letter.

## Word cards after contract 295

A listed word can now name its dictionary entry (`key`) and the meaning lessons show (`meaning`, English and German),
so the words held back above are listed. Every gloss line of the real fill was read again: 210 words listed, 210
placed, 0 unplaced.

- **Put back:** *bocadinho* (meaning a little bit / ein bisschen, cu-home); *batizado* (`batizado|noun`, christening
  (and party) / Taufe (mit Feier)) in place of *batismo* in cu-family, the word the note and the new line use; *viola*
  (`viola|noun`, classical guitar / Konzertgitarre, cu-media); *passa* (`passa|noun`, raisin / Rosine) in place of
  *uva passa* in cu-year, the form the line uses; *cravo* (carnation / Nelke, cu-year); *fino* (`fino|noun`) and
  *imperial* (`imperial|noun`, both cu-regions).
- **Keys or meanings for words already listed:** *quinta* (`quinta|noun`, country estate / Landgut), *noivo* (groom;
  fiancé), *noiva* (bride; fiancée), *parabéns* (`parabéns|noun`, congratulations), *guitarra* ((Portuguese) guitar),
  *pastelaria* (pastry shop, café), *esquina* (corner), *passear* (to go for a walk), *padroeiro*
  (`padroeiro|noun`, patron saint), *interior* (`interior|noun`, the inland regions / das Landesinnere), *terra*
  (home town or village / Heimatort), *alfacinha* (`alfacinha|noun`, Lisboner), *partilhar* (to share).
- **New example lines** so these words are in a Portuguese line of their unit: *A noiva chegou à igreja com o pai.*,
  *O batizado da minha sobrinha é no domingo.*, *No fado, a guitarra e a viola acompanham a fadista.*, *Ao domingo
  gostamos de passear junto ao rio.*, *Cada terra tem o seu santo padroeiro.*, *A Joana é alfacinha: nasceu em
  Lisboa.*
- **Still not listed:** *bocado* (only *bocadinho* is used), *litoral* and *habitação* (no Portuguese line uses them;
  *costa* and *arrendamento* stay), *lar* (not used in the unit).

## Left for the owner

From both teachers' gap lists, additions that need new notes or pages (my recommendation in brackets):

- **Religion and Fátima**: the 13 May and 13 October pilgrimages, parish life, *promessas*, and a secular Portugal
  [yes: a page in cu-year or cu-today, written carefully as description].
- **Emigration as a family story**: the 1960s emigration to France, Germany, Switzerland and Luxembourg, the August
  *emigrantes*, the *casas de emigrante* [yes: a page in cu-family or cu-today; relevant for learners in Germany].
- **Portugal and the Portuguese-speaking world**: Brazil, Angola, Mozambique, Cape Verde; Brazilian Portuguese in
  series and online; kizomba and funaná in Lisbon [yes: a page in cu-today].
- **Dia da Mãe** (first Sunday of May, unlike Germany) and **Dia do Pai** (19 March) [yes: one line in cu-year].
- **The 1755 earthquake and the Pombaline Baixa** [yes: one line in cu-icons].
- **Café culture in detail**: *galão*, *meia de leite*, *pingado*, the *tasca* [maybe: overlaps the travel course].
- **New Year's Eve and Easter details**: jumping off a chair at midnight, the northern *compasso pascal*; São João in
  more depth (*alho-porro*, fireworks, *balões*); the Azores' *Festas do Espírito Santo* [one line each in cu-year].
- **Other everyday culture**: roller hockey, the Caretos of Podence (UNESCO 2019), modern authors (Lobo Antunes,
  Valter Hugo Mãe), music beyond fado [one line each in cu-media or cu-icons].
- **Bureaucracy and *cunha*** (*tirar senha*, Loja do Cidadão) [later, described with care, if at all].
- **Cold, poorly heated houses in winter** [yes: one line in cu-today].
- **Word cards in the dictionary pack**: the course now names its entries (above), but the pack still ranks
  *batizado*, *litoral* and *fino* as adjectives first and shows *viola* as the bowed instrument; the fix belongs in
  `server/tools/portuguesepacks` (`gloss-overrides.tsv`).

## Second teacher review (2026-12-29)

One fresh agent acting as a native teacher of European Portuguese, who had not seen the material, read every item again for the owner's second review of all French, Italian, Spanish and Portuguese courses, grammar lessons and decks: the target language, the English and German explanations and translations, every check or distractor (exactly one right answer), the level and the facts. Blocking findings were fixed; minor ones were fixed where the reviewer was sure. The pack's version was raised so installed servers reimport it. The full log is kept with the project's review files (`second-review/pt-culture.md` in the project files).

1 blocking fixed: the note said smoking in cafés and restaurants has been banned since 2008; Lei 37/2007 let small venues allow it and the exceptions were narrowed step by step (smoking rooms may stay until 2030). 2 minor German fixes.
