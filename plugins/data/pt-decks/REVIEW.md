# pt-decks: review of the Portuguese theme decks (#750)

The eight decks, their order, titles and notes, and the meanings their words show were reviewed by agents, in four
rounds, until the adjudicator had no blocking point (Portuguese plan, P17). **Reviewed by agents acting as
native-speaker teachers of European Portuguese and as native German and English speakers, not yet by a person**
(`humanReviewed` false; the manifest notice says so). The owner reviews in use.

## Who reviewed

Agents, each with the whole material (every word with its key, variety, IPA and the English and German meanings the
cards show) and the builder's hard limits (only `pt-words` headwords, no phrases or inflected forms, meanings changed
only by lines of `gloss-overrides.tsv`, the owner's ruling on vulgar meanings: labelled, never first, never removed):

- `pt-teacher-1`: a native European Portuguese speaker from Lisbon who teaches PLE to adults;
- `pt-teacher-2`: a native European Portuguese speaker from Porto who teaches Portuguese to German- and
  English-speaking adults;
- `de-reviewer-1` (a German editor of learning materials, Hamburg) and `de-reviewer-2` (an Austrian teacher of German
  as a foreign language, Munich), for the German false friends, the German meanings and the German titles and notes;
- `en-reviewer-1` (a British dictionary editor) and `en-reviewer-2` (an American English reviewer), for the
  English false friends, the English meanings and the English titles and notes;
- `pt-adjudicator`: the head of a PLE department in Lisbon, who saw the reviews, what was applied and the final cards,
  and decided the remaining points.

## Round 1 (2026-12-22): the drafted lists, all six reviewers

- **Lists:** survival + perdão, pois, porque, multibanco, urgência; numbers + agora, fim de semana; family + homem,
  companheiro, viúvo; food + pingado, fino, tosta, prego; pt-br − peúga/meia (meias is the everyday word in Portugal);
  address: nós and a gente after vós; ff-en − assumir, carta, + simpático, atualmente, ultimamente, excitado, suportar,
  leitura, deceção, propina, ordinário, intoxicação, strongest first; ff-de − preservativo, chefe (true friends),
  apelido, bife, liceu, colégio, fantasia, ordinário, ordenado (no German look-alike, or the same meaning), + professor,
  massa, tapete, dose, balcão, costume, compromisso, constipação, reforma, local, promoção, renda, cartão, tempo,
  notícia, bravo, esquisito, saco, assistir.
- **Notes** rewritten: numbers (feminine hundreds, cem/cento), family, food (um café everywhere, bica in Lisbon,
  cimbalino in Porto, fino in the north), pt-br, address (tu, o senhor / a senhora, você, doutor), both false-friend
  decks.
- **Meanings:** about 380 lines of `server/tools/portuguesepacks/gloss-overrides.tsv`: the everyday Portugal sense first
  (bica, galão, conta, farmácia, ementa, esplanada …); the Brazilian word's pair sense first and labelled in pt-br;
  false friends' meanings no longer repeating the trap (pretender, atual, injúria, sensível, compromisso, êxito,
  preservativo …); vulgar senses labelled (bacalhau, ovo); German definitions replaced by the plain German word; wrong
  German senses removed (maio, rato „Hunger/Moment“, banheiro „Wanne“, frango „Gurke“). To do that the overrides gained
  a `-` replacement that removes a gloss, and a replaced gloss is final (a later line cannot match it again).

## Round 2 (2026-12-22): the decks after round 1

Both teachers, `de-reviewer-1` and `en-reviewer-1`. **Blocking**, all fixed: bravo ("angry" is Brazilian: wild, fierce
first, angry labelled), renda (rent first), ultimamente „in letzter Zeit“, pois (the Portugal agreeing sense first),
suco (the Brazilian label), saco („Tüte, Beutel, Sack — ein Sakko ist um casaco“). Also: Brazil labels and "— in
Portugal …" on the Brazilian half of every remaining pair; trap tails on atualmente, ultimamente, parente, puxar,
livraria, data; ff-en − propina (not an English word); ff-de − romance, taxa, + sorte, cola, esperto last; the German
food title „Essen, Trinken und Café“. About 105 more meaning lines.

## Round 3 (2026-12-22): the adjudicator

Four blocking points, all in the Portugal and Brazil deck and fixed as ruled: legal (the German card opened with
„rechtlich“), carona (German „Trampen“ before the lift), rato (English "rat" first, so the pair rato/mouse was not
taught; now "mouse; rat"), presunto (the German card did not say that Brazilian presunto is fiambre). Nice points also
applied: trap tails on lanche, fábrica, oficina, apontar, recordar, resumir, advertir, cigarro, largo, atender, jornal;
the German trap named on the English cards of dose, cartão, notícia; leitura's lecture trap; registo, professor,
contacto, chuveiro in German; the brav tail kept on the German bravo card only.

## Round 4 (2026-12-22): confirmation

**BLOCKING: none** (verdict: ship). Applied: chuveiro „Duschkopf; (v. a. Brasilien) Dusche — in Portugal duche“, and
legal's repeated German senses merged. Not applied: professor "(Brazil) referee", lanche's Portuguese roll sense and a
clumsy Brazilian slang sense of bravo (each is a correct, labelled meaning; only wording).

## Sizes

survival 53, numbers 76, family 46, food 71, pt-br 61 pairs (122 words), address 25, ff-en 46, ff-de 34. Every word is
a `pt-words` key; every meaning line applies to the build it was written against (all lines found).

## Not applied, and why

- The decks are dictionary forms only: phrases such as até já, até amanhã, em frente and couvert are not `pt-words`
  headwords; the survival note says how desculpe, não percebo and chamo-me are filed.
- Titles and notes are in English and German only (ruling R17.6); other interface languages show the English.
- Cards have no note of their own (ruling R17.4): a false friend is taught by the meaning on the back.
- Outside this pack (sent to the owner as follow-ups): the genders of duche and mapa, the IPA of dezassete, camião,
  amanhã and equipa, odd plural fields (filha, avó), words with no German meaning (the card shows English), and
  repeated German senses (conta, esposa, receção). Fixed at their source after the merge
  (`server/tools/portuguesepacks/REVIEW.md`, "The decks' word data"); after the teachers' round on that fix (#860) every
  deck word has a German meaning (the café, dishes, forms of address and false friends hand-added in the readers'
  wording).
