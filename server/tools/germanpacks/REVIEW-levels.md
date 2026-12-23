# de-levels: how the levels were placed

`levels-placements.tsv` gives 4,959 German words an estimated level, A1 to B2. It is qinqin's own estimate, not the
Goethe-Institut's levels: no openly licensed German CEFR word list exists (`docs/sources.md`, "German for Croatian
speakers"), and the official lists (Goethe, telc, ÖSD, Profile Deutsch) and the research lexicons (DAFlex, GerVLPro)
were not consulted or reproduced. The placements were made and reviewed by agents acting as native-speaker teachers
of German as a foreign language (2026-12-22), not yet by a person.

## Candidates

The 8,000 most frequent words of `de-frequency` (data-2026-12-18) that are headwords of `dewiktionary-hr` or `de-hr-ai`
(data-2026-12-19): ranks 1 to 8,042, shown with their article and first Croatian meanings.

## Round 1: placing (8 teachers, 1,000 words each)

Each word got A1, A2, B1, B2, C (above B2: no level) or `-` (not a card of its own). `-` covers inflected forms with a
dictionary form of their own (sind, ging, Männer, einen), names, English words German does not use, subtitle noise and
vulgar or offensive words. Wrong-case spellings from the lower-case subtitle list (zeit, hausen, tagen) went to their
headword (Zeit, Haus, Tag) where the dictionary has it; a word reached twice keeps its lower level. Pronouns in every
case (mich, mir, ihm), der/die/das, the possessives in their dictionary form and lexicalised participles (geschlossen,
verheiratet, aufgeregt) stay cards. Result: A1 597, A2 1,271, B1 2,348, B2 2,023.

## Round 2: one teacher per level

Each level was read as a whole against target sizes (A1 about 650, A2 850, B1 1,400, B2 2,000). The A1 and A2 reviewers
moved function words, modal verbs and body and clothing basics down to A1 and added basic words the subtitle list
ranks low or not at all (the numbers 14 to 19 and the tens, Haltestelle, Straßenbahn, Fahrplan, Kugelschreiber,
Wörterbuch, Wohnort, Geburtsdatum, bewölkt, Rindfleisch, Reisepass), each checked against the dictionary headwords.
A2 moved 417 less central words up to B1; B1 moved 1,328 up to B2; B2 moved 711 rare, literary or genre words (crime,
fantasy) to C.

## Round 3: trimming B2 and checking A1/A2

One teacher moved 590 more B2 words to C and 15 to `-` (feminine and adjectival duplicates of another card: Zeugin,
Verlobter), and 9 down to B1. Another checked A1 and A2 as the base of a beginner course (not built yet): 13 changes (E-Mail to A1, trotzdem, sonst and
ziehen to A2, kroatisch, Familienname and Postleitzahl added to A1), verdict "fit to build a beginner course".

Final: A1 697, A2 845, B1 1,402, B2 2,015.

## Known gaps

Basic words without an entry in the German dictionaries got no level at first: Abendessen, T-Shirt, S-Bahn, Klasse
(noun), Fest, Recht (noun), Mittel, Rahmen, Krach, Schnupfen, Staatsangehörigkeit, Familienstand, Wiedersehen. The
frequency list writes every word in lower case, and the build took the lower-case headword (the verb abendessen, the
adjective klasse) whenever there was one. Since the dictionary-gaps fill (2026-12-22) such a word's count is shared
with the noun by how Wiktionary's examples write it, the nouns got AI meanings, and 58 of them were placed by hand
(Abendessen, Klasse, T-Shirt, S-Bahn, Staatsangehörigkeit, Familienstand A1; Fest, Recht, Schnupfen A2; Mittel,
Rahmen, Krach B1, ...): 5,017 words. A few nouns are still only reached through a capitalised headword that is also a
rarer verb (Würde as "dignity" at B2).

The round files (batches, answers, moves) are kept outside git; changing a level is an edit of
`levels-placements.tsv` and a rebuild (`docs/wiki/Data-and-licences.md`, "German for Croatian speakers").
