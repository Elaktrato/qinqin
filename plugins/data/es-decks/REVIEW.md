# es-decks: review of the Spanish theme decks (#207)

**Status: reviewed by agents acting as native-speaker teachers, not yet by a person.** The eight decks, their order,
titles and notes were drafted by an AI model from the `es-words` build of 2026-12-23 (the release packs `es-words`,
`enwiktionary-es-en`, `dewiktionary-es-de`), then read by two agents acting as teachers of the Spanish of Spain and an
adjudicator (below, "The review"), with the Starter set (`server/internal/starter/sets/REVIEW.md`, "Spanish (#207)").
No person has reviewed them (`humanReviewed` false; the manifest notice says so). The review followed the rounds of
`pt-decks` (`plugins/data/pt-decks/REVIEW.md`).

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

These were seen while drafting and left to the review; `pt-decks` fixed such points with lines of
`server/tools/portuguesepacks/gloss-overrides.tsv`. The review's answers are below ("The review"): the gloss overrides
were ported to `spanishpacks` for them (`server/tools/spanishpacks/gloss-overrides.tsv`).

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

## The review (2026-12-23)

The draft decks and the Starter set went, as one packet each (every word with its key, the first English and German
meanings the cards show, the deck notes), to two agents working independently, then to an adjudicator:

- `es-teacher-1`: a native speaker of the Spanish of Spain from Salamanca, who teaches Spanish to adult beginners.
- `es-teacher-2`: a native speaker of the Spanish of Spain from Madrid who also speaks German, teaching German-speaking
  learners; read the German meanings and notes with the Spanish.
- `es-adjudicator`: saw both reviews and the packets and decided every finding.

On the decks, `es-teacher-1` raised 150 findings (140 accepted as proposed, 7 with changes, 3 refused) and
`es-teacher-2` 177 (160, 14, 3). Refused: *dowager* for family-31, camarón (es-latam-66), alubia (es-latam-53), a
coche/auto pair, and a change to *firma* (ff-de-27). The rulings on contested points:

- **Vulgar and slang senses** among a beginner word's first meanings are removed where regional or marginal (cuchara,
  queso, oso, pájaro, amigo, plátano, chorizo, gamba, entender, caballo, perro …) and labelled where they are real usage
  in Spain (pelota and huevo: „(vulgär, meist Plural) Eier“); *coger*'s Latin American vulgar sense is kept on purpose,
  as the es-latam note teaches the contrast; leche's vulgar sense became "(colloquial, Spain) mala leche: bad temper".
- **carta**: "map" is only *carta náutica*, so it became "playing card" (and German Zuschrift „Spielkarte“); the ff-en
  and ff-de notes now say carta is only partly a false friend.
- **Meanings put first** (removed and added again first): hombre, tarta, profesor, caña, cuenta, piso, discusión, novio,
  caballero; **missing German meanings** added for many deck words (carro, jugo, celular, ustedes, policía, llamar …).
- Kept: *con permiso* (current in Spain; only its German meaning added), *estacionamiento* in its pair (relabelled
  "formal in Spain, on signs"). comer's German „fressen“ became „(Spanien) zu Mittag essen“; *bizarro* gets its labelled
  colloquial "weird"; prospecto loses „Prospekt“; excitado keeps only „(sexuell) erregt“.

Applied: 339 lines of `server/tools/spanishpacks/gloss-overrides.tsv` (the Starter set's and the decks' meaning fixes;
each checked against the release packs' `glosses.json`: all apply, none misses), and in `theme-decks.json` the
additions *a lo mejor* (survival, after tal vez), *aseo* (los aseos, after servicio), setecientos and novecientos
(numbers), *vino blanco* and *verdura* (food), *argumento* and *remover* (ff-en), every key checked against `es-words`.
Refused as taste: ensaladilla rusa, agua con/sin gas, contestar, a card for tratar de usted, falda for pasta. The
survival, numbers, food, address, ff-en and ff-de notes were rewritten as the adjudicator wrote them (tú forms beside
perdone and disculpe, me llamo under llamar; un, primer, tercer, cien mil and the irregular hundreds; almuerzo by
region; dos besos between women and between a man and a woman; carta partly false), shortened where a note passed 600
bytes. ff-en-1 asked to show embarazada: the deck format shows the word of the key (`embarazado|adjective`, the
masculine headword), so the card stays and the note names the feminine.

Sizes now: survival 61, numbers 81, family 51, food 77, es-latam 55 pairs, address 25, ff-en 51, ff-de 30 (486 words).

### Follow-ups (data-pack faults beyond these words)

From the adjudication, left to the `spanishpacks` build (`server/tools/spanishpacks/REVIEW.md`): Wiktionary markup in
German meanings (`[1]`, `^([2])`, „Koseformen zu [1]“); German meanings that give a definition before the word
(„Kardinalzahl zwischen 1 und 3“, months, weekdays, „Person, die …“); deck words with no German meaning (a check that
every deck word has one); wrong or missing region labels in the German pack („(Spanien) Natel“, Butter for manteca,
Sahne for crema); Austrian or regional German words (Geldbörsl, Obers, Binokel).

## Second teacher review (2026-12-29)

One fresh agent acting as a native teacher of the Spanish of Spain, who had not seen the material, read every item again for the owner's second review of all French, Italian, Spanish and Portuguese courses, grammar lessons and decks: the target language, the English and German explanations and translations, every check or distractor (exactly one right answer), the level and. Blocking findings were fixed; minor ones were fixed where the reviewer was sure. The pack's version was raised so installed servers reimport it. The full log is kept with the project's review files (`second-review/es-decks.md` in the project files).

0 blocking, 3 minor fixed (in `server/tools/spanishpacks/theme-decks.json`, which `decks.json` is built from): *pinchos* are typical of the north, not only found there; German *café con leche* without „großer“; *llanta* (a wheel rim) added to the Spain and Latin America note.
