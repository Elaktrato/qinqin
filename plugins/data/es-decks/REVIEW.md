# es-decks: review of the Spanish theme decks (#207)

**Status: awaiting an independent teacher review.** The eight decks, their order, titles and notes were drafted by an
AI model from the `es-words` build of 2026-12-23 (the release packs `es-words`, `enwiktionary-es-en`,
`dewiktionary-es-de`). They have **not yet been reviewed** by agents acting as native-speaker teachers of Spanish from
Spain or as native German and English speakers, and not by a person (`humanReviewed` false; the manifest notice says
so). The review follows the rounds of `pt-decks` (`plugins/data/pt-decks/REVIEW.md`); its findings and what was applied
go below this draft's notes.

## What the reviewers get

Every word with its key, variety, IPA and the English and German meanings the cards show, the deck notes, and the
builder's hard limits: only `es-words` headwords (no inflected forms, no other spellings, nothing obsolete); a word
`es-words` marks Latin American only as the second word of a pair in the Spain and Latin America deck; titles and notes
in English and German only, at most 600 bytes a note (ruling R17.6); no note per card (R17.4), so a false friend is
taught by the meaning on its back.

## The draft (2026-12-23)

| Deck | Words | What it holds |
|---|---|---|
| `survival` | 59 | greetings and courtesy (hola … con permiso, oiga, *vale*), yes and no, question words, the places and signs a visitor needs (baño, servicio, urgencias, parada, billete, cajero automático, salida …) |
| `numbers` | 79 | 0–20, the tens, cien/ciento, hundreds, mil, millón, ordinals 1–3, halves and quarters, clock and calendar words, the days and months |
| `family` | 51 | the nuclear and extended family, in-laws and step-family, marital status, children (niño, chico, *chaval*) |
| `food` | 75 | the bar and its coffees (café solo, cortado, café con leche, caña), meals at Spain's hours, tapas, raciones, pinchos and the classic dishes, cutlery, ordering and paying |
| `es-latam` | 55 pairs | the word of Spain first, a Latin American word for the same thing second (see below) |
| `address` | 25 | tú, usted, vosotros/vosotras, ustedes, tutear, señor/señora/señorita, don/doña, letter openings and closings, dos besos |
| `ff-en` | 49 | false friends for English speakers, the strongest first (embarazado, constipado, éxito, carpeta, librería, actual …) |
| `ff-de` | 30 | false friends for German speakers (regalo, mantel, gimnasio, bravo, colegio, falda, rato, rata, tasca, vaso …) |

### The Spain and Latin America deck

`pt-decks` taught the word of Portugal and showed the Brazilian word to recognise it, in pairs, Portugal first
(`pt-br`); `es-latam` does the same for Spain. Each pair is the word of Spain, then a word used for the same thing in
much of Latin America (coche/carro, ordenador/computadora, móvil/celular, zumo/jugo, conducir/manejar, patata/papa,
gafas/lentes, billete/boleto, piso/departamento, aparcar/estacionar, … , tú/vos, vosotros/ustedes). The deck note
says the second word is for recognition and names the traps (camión, carro and vereda mean something else in Spain;
*coger* is vulgar in much of Latin America). The builder enforces the order: a word `es-words` marks LatAm cannot
stand first in a pair or in any other deck. Many Latin American words are not marked LatAm in `es-words` because they
also exist in Spain with another sense (carro, jugo, papa, camión, vereda); for those the labelled Latin American sense
is on the card, but usually not first.

Latin America is not one variety: where the counterpart differs by country (gasolina: nafta in the Río de la Plata,
bencina in Chile; piscina: alberca in Mexico, pileta in Argentina), the draft takes one widespread word and the meaning
names the countries. Reviewers should say where another word is the better choice.

## Points for the reviewers

These were seen while drafting and are left to the review; `pt-decks` fixed such points with lines of
`server/tools/portuguesepacks/gloss-overrides.tsv`. **`spanishpacks` has no gloss overrides yet**, so a meaning fix the
review asks for needs that file ported first (a separate change: it alters the meaning packs' build, not this pack).

- **The first meaning is not the one the deck teaches** (the card shows the first meanings first): tía ("(colloquial,
  Spain) girl, woman" — aunt is missing in English), novia ("(El Salvador) a type of sweet roll" before girlfriend),
  caña (cane before the glass of beer), tapa (lid before the tapa), pincho, servicio (service before the toilets),
  cuenta (count before the bill), carta (letter before the menu), policía (an old general sense first), billete
  (banknote before ticket). In the Latin American halves: carro (cart), jugo (substance), manejar (to handle), camión
  (lorry), departamento, nafta, llanta, vereda, cola/fila, durazno (an informal "buttock" sense before peach), damasco,
  arveja (vetch), regadera, alberca, plata (silver), manteca (lard), crema, pollera.
- **Wrong or trap-repeating German meanings:** local „Lokal“, prospecto „Prospekt“, colegio „Kollegium“ and bravo
  „brav“ (the German card repeats the very look-alike the ff-de deck warns about); decepción „Täuschung“ (the English
  trap *deception*); educado „stubenrein“; mascota „Maskottchen“ before pet; izquierda (a left hook in boxing), abierto and
  cerrado („scharf“) open with an unusual German sense.
- **Missing meanings:** coger has its Latin American vulgar sense only in German, not in English (the note warns);
  79 of the 478 deck words have no German meaning (the card shows the English), among them the counterparts carro,
  jugo, celular, boleto, lentes, ustedes and vos.
- **Labels:** huevo's German „umgangssprachlich: Testikel“ is not marked vulgar; chorizo and leche carry labelled
  vulgar senses second (the pt-decks ruling: labelled, never first).
- **Choices to confirm:** embarazado stands for embarazada (the headword is the masculine; the note names the feminine);
  constipado as the adjective; *vale* (marked ES) in survival; hombre as an interjection in address; the plain
  word baño beside servicio (aseo's first meanings are cleaning and tidiness, so it was left out); tableta was dropped
  from ff-de (it means a pill, as German Tablette does).

## Not in the decks, and why

- Phrases that are no `es-words` headword (¿cuánto cuesta?, me llamo, y cuarto) and plural-only forms (padres, hijos,
  abuelos as one card): the notes say how they are filed.
- vos is Latin American (LatAm in `es-words`): only in the Spain and Latin America deck, beside tú.
- Sizes are close to `pt-decks` (53–76 a deck, 61 pairs); the review may shorten them.
