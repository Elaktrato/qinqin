# Portuguese forms of address and paperwork (Portugal): review notes

`course.json` (a specialised course of 12 units in 3 sections: addressing people, papers and offices, living and
working) was written for qinqin and **reviewed by agents acting as native-speaker teachers, not yet by a person**; the
manifest's attribution and notice say so. The owner reviews and corrects it later, in use. Licence: CC BY-SA 4.0
(`LICENSE`).

## How it was made

1. **Draft (the writer, 2026-12-24)**, an agent acting as a teacher of European Portuguese for foreigners living in
   Portugal, following `special-courses/business-brief.md` (section pt-paperwork) and the travel, culture and readd
   briefs. For learners at about A2–B1. Each unit has two notes of two pages (examples with translation, 2–3 quick
   checks each), 14–20 words, 5–6 sentences to build and one reading text of 128–194 words (dialogues, a formal
   email, an office list, a form with its instructions, a chat, a forum post, a phone call). European Portuguese
   (AO90 spelling as in the dictionary), explanations in English and German. One `pt-grammar` lesson per unit, each
   once: `a1-address`, `a1-gender`, `b1-formal-address`, `a2-polite-requests`, `a2-se-impersonal`, `a2-obligation`,
   `b1-conjuntivo-impersonal`, `a2-imperative-polite`, `b1-conditions`, `a2-perfeito-regular`,
   `a2-time-expressions`, `b1-passive`. pt-culture's cu-polite and cu-work and pt-travel's pharmacy and phone units
   are not repeated; this course goes further (the pronoun left out, *o seu / consigo* vs *o teu / contigo*, titles as
   address, letter formulas, the counter, the offices).
2. **Two teachers, independently**, with the whole course (generated from its source; they could not see this file):
   - teacher 1: a native-speaker teacher of European Portuguese in Lisbon who teaches Português Língua de Acolhimento,
     focused on usage (tu / você / o senhor, letters, the counter), spelling and the facts about Portuguese offices;
   - teacher 2: a native teacher of European Portuguese in Porto, fluent in German and English, who teaches
     German-speaking newcomers, focused on the German and English explanations, the word-card meanings, the checks and
     the facts on AIMA, the SNS, IRS and banking.
   They raised 68 items (teacher 1: 6 must, 9 should, 17 could; teacher 2: 5 must, 14 should, 17 could), many of them
   the same point, and each a list of what a newcomer needs that the course leaves out.
3. **Adjudicator**, an agent who decided every item, checked the disputed facts on the web (December 2026) and
   applied the corrections to the source: 60 applied (one needing no change), 8 applied in another form, none rejected; the larger additions
   are left for the owner (below). The source is `special-courses/pt-paperwork/*.py`; `gen.py` checks the format
   limits, that every word is listed once and appears in a Portuguese line of its unit, and writes `course.json`.

## What the review changed

- **Facts corrected.**
  - Lei 61/2025 (October 2025) did not create a job-seeker visa (it has existed since 2022): it made family
    reunification harder and limited the job-seeker visa to qualified workers.
  - Rent: the example and the build said *pago três meses adiantados*; the law (Civil Code art. 1076, since 2023)
    allows at most two months in advance, agreed in writing, and a caução of at most two rents. The line now says
    *dois meses*, and the note states today's limits and that a revision in parliament may raise them.
  - The Cartão de Cidadão is also for Brazilians with the *estatuto de igualdade*.
  - Telecoms: an outage of more than 24 hours through no fault of the customer is deducted from the bill
    automatically (Lei 16/2022, art. 129); the operator's line and the note now say so instead of "you can ask for a
    discount".
  - Payments to Finanças and Segurança Social go through the separate *Pagamentos ao Estado* menu with a 15-digit
    reference and no entidade; entidade + referência is for utilities, phone companies and shops.
  - The NIF dialogue: no tax representative because Lukas *lives* in Portugal (*O senhor mora cá*), not because he
    is German.
  - The número de utente: anyone living in Portugal can register, also while a residence application is pending;
    centres ask for proof of address, often the junta's atestado de residência, and without the papers the
    registration stays provisional (*em curso*). Some urgências (above all for children and pregnant women) see only
    patients sent by SNS 24 or the INEM (one line and an example).
  - The AIMA renewal receipt is valid for a limited time; the note says to check its date and ask AIMA's portal for a
    new certificate if it runs out (no number, because AIMA has changed the validity more than once).
  - Work: the trial period is often 90 days for a permanent and 30 (or 15) days for a fixed-term contract; renewals of
    a fixed-term contract together may not last longer than the first period; *most* people (not everyone) file the
    IRS; IRS Jovem makes part of a young worker's income (up to 35) tax-free for some years, it is not a lower rate.
  - Priority at the counter (DL 58/2016): pregnant women, people with disabilities, older people with evident
    limitations and people carrying a child up to two.
  - The atestado de residência's witnesses are two *eleitores recenseados* of the parish, not just neighbours. The
    criminal record paper is the *certificado de registo criminal*, not a certidão; the no-debt papers are
    *declarações de não dívida*.
  - The Loja do Cidadão text: Mia leaves with the receipt of her NISS application; the number comes by post. In the
    SNS text Rita says *Levem o número de utente e o passaporte* (there is no separate SNS card) and *Pede à médica a
    baixa para assistência a filho* (the certificate that gives the legal absence).
- **Address and register.** The build *Devia ligar para o SNS 24* (a *você* form translated with *du*) is now *Devias…*,
  like Rita's informal register. *Esteja à vontade* means "make yourself comfortable", not an offer of tu. Who offers
  tu: the older or higher-ranking person, "traditionally also the woman". The formal plural *os senhores / as
  senhoras* (*Os senhores já foram atendidos?*) was added. *Senhora* + surname is normal at a counter and in
  business, *Dona* + first name for a woman you know, and letters write *Sra. D. Ana Reis* (the example and a line). In
  the neighbours' dialogue Inês no longer says tu before Jonas asks. The NIF clerk now uses the imperative (*Entre no
  portal e confirme*).
- **Letters.** The gender-neutral *Exmo.(a) Senhor(a),* and *Melhores cumprimentos* were added; *Dra.* is explained to
  German readers as a degree, not a doctorate; *Atentamente* is rendered "Mit freundlichen Grüßen (förmlich)", not the
  archaic *Hochachtungsvoll*; the letter and envelope address positions are told apart; *Beijinhos* is also used
  among some colleagues, never with clients or offices; the date example is 12/03/2026; no comma after a German
  closing.
- **Smaller fixes.** *Está lá?* when the caller hears nothing; *algarismos* for digits; *Não rasure: peça outro
  impresso* (a prohibition, not "no need to"); *caducar* for documents; *denunciar* as the legal word beside
  *rescindir*; *bilha* beside *botija*; *Passei a efetivo* / *Sou efetivo*; a clearer *Prof. Alves, um cliente que dá
  aulas na universidade*; the forum post's Christmas pay "que me disseram que recebo em dezembro"; better distractors
  (*Tu queres almoçar?* to two people; "it replaces the contract"); "as Finanças" in quotes, and the NIF can also be
  asked for at a Loja do Cidadão or online by a representative.
- **German.** Portuguese nouns now take their Portuguese gender in the German text (*in der Loja do Cidadão*, *den
  recibo de renda*, *den aviso prévio*, *ein reembolso*, *eine conta bancária*, *dem cartão de débito*, *einen número
  de utente*, *einem período experimental*, *der recibo de vencimento*, *den IRS automático*). *Entität* became
  *Empfängernummer* (entidade); *Die Krankenschwester verabreicht die Impfung*.

## Word cards (step 4b checked)

All 210 words were run through the real fill with `QINQIN_COURSE_GLOSSES=1` before and after the review, and every
gloss line was read: 210 listed, 210 placed, 0 unplaced. The log shows the English gloss; the German card was checked
against the first sense in `dewiktionary-pt-de`, which the teachers flagged. 97 words now name a `key` and/or a
`meaning` (29 with a key, 84 with a meaning, in English and German):
- Key picks the entry: *desconhecido*, *idoso*, *licenciado*, *diretor*, *médico*, *anexo*, *remetente*,
  *contribuinte*, *imposto*, *representante*, *fiscal*, *estrangeiro*, *residente*, *seguro*, *saúde*, *comprovativo*,
  *visto*, *renda*, *chave*, *quarto*, *montante* (`montante|noun|2`, amount), *titular*, *contador*
  (`contador|noun|2`, meter), *técnico*, *termo*, *trabalhador*, *ordenado*, *Natal*, *horário*.
- Meaning added in this review, where the German (or English) first sense was another meaning: *chamada* (Anruf, not
  Abfrage), *diretor* (Direktor, Leiter, not Regisseur), *anexo* (Anhang, not Nebengebäude), *caro* (lieber; teuer),
  *dedução* ((Steuer-)Abzug), *rendimento* (Einkommen), *renovar* (verlängern, erneuern), *exame* (Untersuchung;
  Prüfung), *desconhecido* (Fremder, Unbekannter), *tratar* (anreden; behandeln), *assunto* (Betreff;
  Angelegenheit), *atestado* (Bescheinigung; Attest), *idoso* (älterer Mensch, Senior), *título* (Titel),
  *fornecedor* (Anbieter, Versorger), *cancelar* (kündigen; absagen), *residência* (Wohnsitz; Aufenthalt),
  *instalação* (Installation, Anschluss), *balcão* (Schalter, Theke), *recibo* (Quittung, Beleg); changed: *entidade*
  (Empfängernummer), *atentamente* (mit freundlichen Grüßen (förmlich)), *cerimónia* (ceremony; formality),
  *consigo* (with you (formal); with oneself; also: I manage, the homograph of *conseguir*).
- Meaning set by the writer: *senha*, *ligar*, *marcação*, *vez*, *engano*, *receita*, *análise*, *consulta*,
  *naturalidade*, *campo*, *morada*, *renovação*, *senhorio*, *caução*, *condomínio*, *levantar*, *comissão*,
  *extrato*, *luz*, *fidelização*, *leitura*, *potência*, *botija*, *dona*, *D.*, *licenciatura*, *declaração*,
  *rescindir*, *reembolso*, *despedir*, *segurança social* and others in the source.
- Swapped: *número* (A1) for *dívida* (debt), with a line in the pp-nif note and an example.
- Not dictionary entries, so used in lines but not listed: *NIF*, *IBAN*, *MB WAY*, *Exmo.*, *recibo verde*,
  *contrato a termo*, *centro de saúde*, *médico de família*, *Loja do Cidadão*, *Portal das Finanças*, *a senhora*
  (so *senhora* stays without its article, beside *o senhor*).

## Facts checked on the web (December 2026)

The writer's checks:
- **AIMA and residence.** AIMA (replaced SEF in 2023) handles residence permits; the gov.pt service page says renewal
  must be requested before the permit expires, by the channel AIMA publishes. AIMA's notice: from 15 October 2025
  expired permits are no longer extended automatically; renewals are requested online and the paid request gives a
  receipt (first said to be valid 180 days). Manifestação de interesse ended in June 2024 (Decreto-Lei 37-A/2024).
- **EU citizens**: certificado de registo at the Câmara Municipal of residence, within 30 days after the first three
  months (AIMA page).
- **NIF**: in person at Finanças, free; since DL 44/2022 a non-resident outside the EU/EEA gets the NIF without a
  representante fiscal, then either names one or signs up for electronic notifications (Portal das Finanças; corrected
  in the second review, 2026-12-29). NISS: online form, or requested by the employer.
- **SNS**: since 1 June 2022 user fees only at the urgência, not when referred by SNS 24 / a doctor or when admitted
  (DECO); número de utente at the first visit to a public unit; SNS 24 808 24 24 24, emergencies 112 (gov.pt
  migrants' health guide). Autodeclaração de doença: up to three days, twice a year, through SNS 24, not paid by
  Social Security (DECO).
- **IRS**: 2026 filing 1 April – 30 June, IRS automático extended to IRS Jovem, refunds/payments by 31 August (ECO,
  31 March 2026).
- **MB WAY**: linked to phone number and cards, send to a phone number, pay in shops, withdraw at a multibanco without
  the card, PIN for every operation, scam warning (DECO). Fees and limits vary by bank, so no amounts are given.
- **Fixed-term contracts**: at most two years including renewals, up to three renewals (contracts since 1 October
  2019). **Subsídio de Natal** by 15 December (Código do Trabalho art. 263); duodécimos possible.
- **Telecoms**: fidelização at most 24 months; operators must also offer contracts without and with shorter periods.

Checked again by the adjudicator, after the teachers' review:
- **Lei 61/2025** (22 October 2025): a visa only for applicants with specialised technical skills replaces the general
  job-seeker visa; family reunification normally after two years of legal residence (Cuatrecasas summary).
- **Rent** (Civil Code art. 1076, since 1 January 2023): caução at most two rents, advance rent at most two months with
  a written agreement; Proposta de Lei 103/XVII (three months, no deposit cap) approved *na generalidade* on
  30 September 2026 and still in committee in late November 2026 (simula.pt).
- **Telecom outages** over 24 hours: automatic credit on the next bill, Lei 16/2022 art. 129 (simula.pt; ECO,
  February 2026).
- **Pagamentos ao Estado**: the multibanco path is Pagamentos e outros serviços › Estado e setor público › Pagamentos
  ao Estado, with the 15-digit reference of the Finanças document (Doutor Finanças).
- **AIMA receipts**: their validity was extended in April 2026 (by 60 days, renewable until a decision), so the course
  gives no number (The Portugal News; DN).
- **SNS registration** (Despacho 3118/2026): foreigners can be registered also when irregular; an incomplete
  registration is *em curso* for 180 days, without a family doctor (simula.pt summary).
- **NIF**: since July 2025 a representative can ask for it online through the e-balcão; in person by appointment at a
  Serviço de Finanças or a Loja do Cidadão (ECO, 1 July 2025).
- **Urgências**: hospitals in Lisbon limited access to general and paediatric urgências from December 2024, and some
  obstetric urgências receive only referred patients (Observador; RR, July 2026).
- **Criminal record**: gov.pt names the service "certificado de registo criminal".

Left out because unsure or changing: MB WAY fees, the deadline for checking e-fatura invoices, the recibos-verdes
first-year exemption, notice periods of leases, the exact IRS Jovem percentages, the AIMA receipt's validity.

## Not applied, and why

Nothing was rejected outright. Applied in another form: the AIMA receipt without the 180 days (changed since); the
NIF note without the booking phone number; the distractor for item "two colleagues" uses teacher 2's *Tu queres
almoçar?* rather than teacher 1's *Tu querem almoçar?*; *a senhora* is not a dictionary entry, so the card stays
*senhora*; *die NIF* is kept in German (an abbreviation, read as *die Steuernummer*); the letter's recipient goes
"near the top, often on the right"; of the two fixes for *Devia ligar*, the informal *Devias* (it matches Rita's
register). Teacher 1's note that the fixed-term wording "at the time of writing" is right (the 2026 labour reform was
voted down) needed no change.

## Left for the owner

The teachers' lists of what a newcomer needs that the course leaves out. Each would be a new note or unit, so none was
added. Recommendation, in order:
1. **Chave Móvel Digital and the gov.pt app** (how to activate it, why almost every portal needs it): yes, as a note in
   pp-nif or a new unit; it is the most useful missing piece.
2. **Registered letters (CTT)**: *carta registada*, the *aviso* in the letterbox, the collection deadline: yes, a note
   in pp-letters; offices use them and missing one has consequences.
3. **Conta de serviços mínimos bancários** (the legally capped basic account) and the MB WAY free-transfer limits:
   yes, a page in pp-bank.
4. **ACT** (unpaid wages, no contract, falso recibo verde) and the **first year on recibos verdes** (contribution
   exemption, IVA threshold, IFICI for qualified newcomers): yes, in pp-work, checked on the web when written.
5. **The gov.pt one-stop request** for NIF, NISS and número de utente together, and the **Espaço Cidadão**: a line
   each in pp-nif / pp-phone.
6. **Learning Portuguese** (free PLA courses, PLNM at school) and **school enrolment** (Portal das Matrículas): could
   fit the pp-letters email.
7. **Driving licences** (EU licences valid, address change; exchanging a non-EU licence at the IMT), **recognition of
   foreign degrees** (links to the Doutor unit), **rent support** (Porta 65 Jovem) and the *seguro multirriscos*,
   the **EU registration certificate**'s fee, the **CPE** on the electricity contract and switching supplier, **AIMA
   contact** and the Livro de Reclamações for public services: later, if a fourth section or a second course is made.

## Second teacher review (2026-12-29)

One fresh agent acting as a native teacher of European Portuguese, who had not seen the material, read every item again for the owner's second review of all French, Italian, Spanish and Portuguese courses, grammar lessons and decks: the target language, the English and German explanations and translations, every check or distractor (exactly one right answer), the level and the facts. Blocking findings were fixed; minor ones were fixed where the reviewer was sure. The pack's version was raised so installed servers reimport it. The full log is kept with the project's review files (`second-review/pt-paperwork.md` in the project files).

1 blocking fixed: a non-resident outside the EU/EEA no longer needs a representante fiscal to get a NIF (DL 44/2022; the facts list above is corrected too). 6 minor fixed: priority at the counter for people carrying a child up to two (DL 58/2016), *die PIN*, English and German wording. Rent limits and the self-declared sick leave were checked again and still hold.
