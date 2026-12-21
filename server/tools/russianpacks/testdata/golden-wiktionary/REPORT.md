# Russian packs openrussian@50e210c+kaikki@2026-12-20

OpenRussian export https://github.com/Badestrand/russian-dictionary at 50e210c (2020-09-09).

## Read

- nouns.csv: 31 lines
- verbs.csv: 14 lines
- adjectives.csv: 6 lines
- others.csv: 8 lines
- lines with more fields than the header (joined into the last): 1; with fewer: 0

## ru-words

- words: 55 (a second line with a key already taken: 2, its meanings kept)
- left out, by the teacher review: 1 (переборот)
- left out, not Russian letters: 1 (Kалькутта)
- stress marks written: 504; words with two or more marks: 2; words of several vowels with no mark and no ё: 11
- marks dropped: on ё 0, on a one-vowel word 19, after no vowel 0
- ё put back from the bare form: 1; bare and accented forms disagreeing (left unmarked): 1; letter case taken from the accented form: 0
- stress corrections from the teacher review: 1
- tables: 24 declensions, 13 conjugations, 4 comparisons
- forms left out: rare (*) 6, not Russian letters 8 (_устар._застона'ю, _устар._, _устар._, _устар._, _устар._, _устар._, _устари', _устари'те); columns or tenses left out for an empty cell: 0
- homograph-order.tsv: 36 words listed, 2 moved before the other words of their form, 0 already first; naming no word: 34 мочь|verb, знать|verb, помо́чь|verb, тут|other, пра́вый|adjective, пе́ред|other, уж|other, больно́й|adjective, бе́лый|adjective, просто́й|adjective; a form named twice: 

## openrussian-en

- words with meanings: 45 (65 senses, 114 glosses); words without: 12
- glosses left out: over 20 in a sense or senses over 32: 0; over 300 characters or with a control character: 0

## openrussian-de

- words with meanings: 56 (79 senses, 128 glosses); words without: 1
- glosses left out: over 20 in a sense or senses over 32: 0; over 300 characters or with a control character: 0

## Wiktionary

### English Wiktionary

- Input: enwiktionary-Russian.jsonl, kaikki.org's extract of English Wiktionary (https://kaikki.org/dictionary/Russian/; 16571 bytes, sha256 b9de53bef8f5207327a6276063d92883c69fdbe3eddbb155e15d3bda6ca38544)
- lines: 35 (not JSON: 1); entries of another language: 1
- left out: inflected forms 1, alternative forms and entries without a meaning 2, other parts of speech 1 (suffix), not Russian letters 1
- lemmas: 28 (noun 17, verb 4, adjective 2, other 5; names 4), 32 senses; glosses over 300 characters or with a control character left out: 0
- with a stressed head (a mark or ё): 27; with gender or aspect: 21; with tables: 5
- senses left out: German descriptions rather than translations 0, "diminutive of" senses of a lemma with others 1

### German Wiktionary

- Input: dewiktionary-Russisch.jsonl, kaikki.org's extract of German Wiktionary (https://kaikki.org/dewiktionary/Russisch/; 4090 bytes, sha256 2819468a31f08d5af760031414be11a80ef2d6a3985fe0eb0b1a91c9c33dca94)
- lines: 11 (not JSON: 0); entries of another language: 0
- left out: inflected forms 1, alternative forms and entries without a meaning 1, other parts of speech 0 (), not Russian letters 0
- lemmas: 9 (noun 5, verb 2, adjective 1, other 1; names 1), 10 senses; glosses over 300 characters or with a control character left out: 0
- with a stressed head (a mark or ё): 6; with gender or aspect: 4; with tables: 2
- senses left out: German descriptions rather than translations 1, "diminutive of" senses of a lemma with others 0

### ru-words: stress filled in

- stress filled in: 6 from English Wiktionary, 1 from German Wiktionary (ё put back: 2, letter case taken: 2)
- kinds (read in full before pinning, REVIEW.md round 4): de 1, mismatch 1, proper 2, ё 2
- left unmarked: the two Wiktionaries disagree 1 (сыскной: сыскно́й, сы́скной); several stresses 1; surnames 1; a name where the export's English meaning is none 0; no lemma 1
- every word filled in is listed in stress-filled.tsv, with its kinds and meanings

### ru-words-wiktionary

- words: 10 (homographs of export words: 1; only from German Wiktionary: 1)
- left out: names 2, removed by the teacher review 1, every sense labelled (obsolete, vulgar …) 1, nouns without animacy 0, the export's words 22, unmarked where Wiktionary gives several stresses 0, longer than 100 characters 0

### enwiktionary-ru-en

- ru-words words without a meaning in openrussian-en that gain one: 7; ru-words-wiktionary words: 9; senses: 18
- left out: words whose spelling has several stresses in Wiktionary 2; senses past 32 0

### dewiktionary-ru-de

- ru-words words without a meaning in openrussian-de that gain one: 1; ru-words-wiktionary words: 2; senses: 4
- left out: words whose spelling has several stresses in Wiktionary 0; senses past 32 0

### gaps.tsv

- lines by reason (no-meaning: among the first 2000 of each export file): alternative-form 1, definition 1, diminutive-only 1, homograph-added 1, homographs 1, mismatch 1, no-meaning 5, other-pos 1, stress-conflict 1, surname 1

## Meaning corrections

- gloss-overrides.tsv: 567 lines, 12 applied; finding nothing: 555 openrussian-de име́ть|verb label bumsen; openrussian-de име́ть|verb label vögeln; openrussian-de име́ть|verb label ficken; openrussian-de краси́вый|adjective remove halskette; openrussian-de вы|other replace Sie (höfliches Du); openrussian-en у|other replace (possession); openrussian-de у|other add -; openrussian-en знать|verb remove aristocracy; openrussian-en знать|verb remove nobility; openrussian-en знать|verb remove the elite
