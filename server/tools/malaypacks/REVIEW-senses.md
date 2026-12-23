# Which meaning comes first (sense-first.tsv, #210)

The first meaning of a word is what a flashcard and the lookup popup show. English Wiktionary lists meanings in its own
order, and for some basic Malay words a rare, archaic, dialectal or technical meaning comes first (buku: "a lumpy joint"
before "book"; bintang: "starred; spotted" before "star"; teh: the plant before the drink; surat: "document" before
"letter").

**Method (2026-12-23).** The 2,605 most frequent words of `ms-frequency` that have more than one meaning in
`enwiktionary-ms-en` (run 51305005351) were listed with their meanings in the pack's order, in 11 batches. Four agents
acting as teachers of Malaysian Malay (DBP usage) to English-speaking beginners named, conservatively, each word whose
first meaning is not the everyday one, and which meaning should lead. 284 words were named (287 after round 2); every line was checked to
match a meaning of its word that was not already first. Nothing was rewritten: a line only moves an existing
Wiktionary meaning to the front. Not reviewed by a person yet.

The build reports how many lines it applied and names any line that no longer matches a meaning (after a new extract):
review those. Inputs and answers: the project's working files, `malay/senses/`.

**Round 2 (decks review, 2026-12-23).** The teacher agent reviewing the ready-made decks flagged misleading first
meanings; most were already in the list (ya, apa, nak, semalam, lewat, tuan, kali, teh, jabatan, hendak). Added: awal
(early), bakar (grilled), nanti (later). Six lines were corrected to name a form page's gloss without the meaning the
build appends after " – " (bapak, bayangan, cerut, gak, je, salih).
