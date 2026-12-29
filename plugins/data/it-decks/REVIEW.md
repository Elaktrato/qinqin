# it-decks: review of the Italian theme decks

**Status: reviewed by agents acting as native-speaker teachers, not yet by a person.** The eight decks, their order,
titles and notes were drafted by an AI model (Claude, Anthropic) from the `it-words` build of 2026-12-25 (the release
packs `it-words`, `enwiktionary-it-en`, `dewiktionary-it-de`), then read by two agents acting as teachers of Italian
(below, "The review"). No person has reviewed them (`humanReviewed` false; the manifest notice says so). The draft and
the review followed `es-decks` (`plugins/data/es-decks/REVIEW.md`).

## How it was made

The source is `server/tools/romancepacks/theme-decks-it.json`, in the format of the Spanish
`server/tools/spanishpacks/theme-decks.json`. The builder's hard limits, checked while drafting and again by
`go run ./tools/romancepacks decks --language it --words <build>/it-words`: every key an entry key of `it-words`, none
marked regional or old, none a pointer to another spelling, no word twice in a deck, titles and notes in English and
German only, at most 600 bytes a note (ruling R17.6), no note per card (R17.4), so a false friend is taught by the
meaning on its back. Standard Italian of Italy throughout; a regional word is named in a note, never on a card (*babbo*
stays out, `it-words` does not mark it regional).

## The draft (2026-12-25)

| Deck | Words | What it holds |
|---|---|---|
| `survival` | 67 | greetings (buongiorno … ci vediamo), grazie, prego, scusi/scusa, permesso, mi dispiace (filed under dispiacere), yes and no, pronto, the question words, places and signs (bagno, pronto soccorso, bancomat, libero/occupato, vietato) |
| `numbers-time` | 80 | 0–21, the tens, cento, duecento, mille, milione, ordinals 1–3, mezzo, quarto, meno, mezza, clock and calendar words, the days and months |
| `family` | 59 | the nuclear and extended family, in-laws, step-family, partners, wedding and marital status, children |
| `food-bar` | 80 | the bar (caffè, macchiato, corretto, cappuccino, cornetto, bancone, cassa, scontrino), aperitivo, the meals and the courses of a meal, staples, cutlery, coperto, conto, ordering and paying |
| `address` | 46 | tu, Lei (`lei|pronoun|2`), voi, Loro, dare del tu, titles (signore, dottore …), letter formulas, polite replies |
| `getting-around` | 77 | station and train (binario, regionale, carrozza), bus, metro, tickets and stamping (convalidare, timbrare, obliterare), delays and strikes, streets and directions, other transport |
| `false-friends-en` | 66 | camera, parente, libreria, fattoria, magazzino, morbido, attualmente, eventualmente, simpatico … and shifted loans (smoking, golf, box, slip, footing) |
| `false-friends-de` | 33 | caldo, regalo, burro, tassa, tasca, cantina, stipendio, firma, bravo, salato, lampo, brutto, mappa, carta, termine, lager, stufa … |

### Not in the decks, and why

- Phrases that are no `it-words` headword (arrivederLa, vorrei, quanto costa, a domani, piacere mio, di niente, buon
  viaggio, andata e ritorno, sempre dritto, vietato fumare, al banco, da portare via, piatto del giorno …): the notes
  name them, or the card of their main word does (figurati and si figuri under figurarsi).
- Words the dictionary lacks or only has in another form: spritz, latte macchiato, gassata and liscia (frizzante and
  naturale stand for sparkling and still water), parenti (only the singular parente), the train names Frecciarossa and
  Intercity.
- Left out on purpose: babbo (regional "dad"; named in the family note), menù (a spelling of menu), cin cin (a spelling
  of cincin), Lei (a spelling of lei; `lei|pronoun|2` is the polite one), dov'è (a contraction).

### Points for the reviewers

- **The first meaning is not the one the deck teaches** (the card shows the first meanings first): cassa (case, crate
  before the cash desk), asporto, dolce, coperto, servizio, corsa (run before a bus or train trip), piantina (seedling
  before map), quarto, obliterare, ricoverare, sensibile ("sensible" first: the very trap the English deck warns
  about), conferenza, golf (the sport before the jumper), box, posto, insalata, cioccolata, binario.
- **Vulgar or slang senses on cards:** pesce and cappuccino (a slang sense further down), casino ("brothel" first);
  the `pt-decks` and `es-decks` ruling: labelled, never first.
- **German deck choices:** gentile left out (no misleading German look-alike); conto, prospetto and locale dropped as
  only partly false; timbro, fantasia, tasca, promozione, scala and mantello partly false, taught by the card's meaning.
- **Keys to confirm:** `quanto|pronoun`, perché as the conjunction, `riso|noun|2` (rice; `riso|noun` is laughter),
  `metro|noun|2` (the underground), `lei|pronoun|2`.

## The review (2026-12-25)

The draft went as one packet (every word with its key, the deck notes, the draft's points) to two agents:

- teacher 1: a native teacher of Italian from Bologna, strict about standard Italian, register and regionalisms;
- teacher 2: a native teacher of Italian from Milan who lived in Germany and teaches English and German speakers; read
  the English and German notes and titles and the false friends.

They found no wrong homograph key (`riso|noun|2`, `metro|noun|2`, `lei|pronoun|2`, `quarto|noun` in its time sense,
`quanto|pronoun` and `secondo|adjective` for the ordinal are right; the `|2` twins of mamma, corsa, treno, scala, ora
and others are rare or off-topic senses) and no regional word on a card (brioche and cocomero are standard, with a
regional spread the notes name). The titles were checked and kept. 23 words were added and 5 removed, and every note
was rewritten in part, in English and German:

- **survival**: added chi and quale (who and which were missing). The note no longer says prego "also means please":
  prego answers grazie and means go ahead, after you; to ask for something you say per favore.
- **numbers-time**: added secondo the noun (the unit of time; the deck had only the ordinal) and the seasons (stagione,
  primavera, estate, autunno, inverno). The note's "la sera starts in the late afternoon" was wrong: buonasera is said
  from late afternoon, in parts of Italy right after lunch. German: „Fahrpläne nutzen die 24-Stunden-Zählung“.
- **family**: added separato (a legal status before divorce, on every form), padrino and madrina. The article with a
  possessive and a plural family word is always there, not "often" (gli zii are uncles and aunts); il mio ragazzo is
  my boyfriend; babbo is regional, not only Tuscan.
- **food-bar**: added zucchero, verdura, cucchiaino (what comes with caffè; cucchiaio is a soup spoon) and tovagliolo.
  The note now says cornetto is brioche in the north, that latte alone is just milk (the classic ordering mistake),
  that the aperitivo comes before dinner, which starts about eight, and that tipping is not expected (coperto and
  sometimes servizio are on the bill). German: „Menüfolge“ (a German Menü is a set menu).
- **address**: words unchanged. Capital Lei is "often" written in letters, not a rule of formal writing; dottore is
  also said alone (buongiorno, dottore); the line on cheek kisses went, to stay under 600 bytes.
- **getting-around**: added aereo and volo. The ticket rule is now exact: bus and metro tickets and regional train
  tickets without a set train are validated, before boarding a train, on boarding a bus; Frecce and Intercity tickets
  with a seat are not; city bus tickets come from the tabaccheria or an app.
- **false-friends-en**: added noioso (boring, not noisy), annoiato (bored, not annoyed) and caldo (hot: the C on a
  tap); removed footing (dated). romanzo and firma are fully false for English speakers; the partly false ones are
  conferenza, argomento, processo and occasione. The loans are glossed in the note (smoking, golf, box, slip).
- **false-friends-de**: added cappotto (not kaputt), rotto (not rot) and sale (not Saal); removed tanto (no misleading
  look-alike), baldo (literary, rare), camerata (a loaded word, only partly false) and fantasia (hardly false).

Sizes now: survival 69, numbers-time 86, family 62, food-bar 84, address 46, getting-around 79, false-friends-en 68,
false-friends-de 32 (526 words).

### First meanings

The reviewers named 69 deck words whose first English or German meaning misleads (42 English, 27 German): the meaning
the deck teaches goes first (cassa "cash desk, till", coperto "cover charge", corsa „Fahrt“, binario "platform", golf
"jumper", box "garage", sensibile "sensitive", ragazzo "boy; boyfriend" …), and a vulgar sense goes after the everyday
one (casino "mess, racket" first). All 69 are fixed in `server/tools/romancepacks/gloss-overrides-it.tsv` (67 lines
marked "decks review"; servizio and accidente already had a line from the A1–B1 review, and the code review made
accidente lead with mishap in German too, not the false friend „Unfall“). The Italian packs pinned on
release data-2026-12-25.2 apply them.

## Points left open

- Notes are near the 600-byte limit, so some facts were cut (cheek kisses, Handy for the German deck); they can come
  back if the limit is raised.
- Many German meanings are long definitions rather than dictionary words (aereo „Luftfahrzeug, das schwerer als Luft
  ist …“, estate, formaggio, pane); right in meaning, but short overrides would read better on cards. cocomero's
  English meaning starts "watermelon, specifically:".
- A person has not reviewed the decks (`humanReviewed` false).

## Second teacher review (2026-12-29)

One fresh agent acting as a native teacher of standard Italian, who had not seen the material, read every item again for the owner's second review of all French, Italian, Spanish and Portuguese courses, grammar lessons and decks: the target language, the English and German explanations and translations, every check or distractor (exactly one right answer), the level and. Blocking findings were fixed; minor ones were fixed where the reviewer was sure. The pack's version was raised so installed servers reimport it. The full log is kept with the project's review files (`second-review/it-decks.md` in the project files).

1 blocking fixed (in `server/tools/romancepacks/theme-decks-it.json` too): the family note said possessives drop the article before any singular relative; *loro* keeps it (*il loro padre*). 2 minor: German „mein fester Freund“, *un'ora* in the numbers note.
