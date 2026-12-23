# Russian packs openrussian@50e210c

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
- part-of-speech corrections from the teacher review: 0 (pos-overrides.tsv)
- aspect partner lists from the teacher review: 3 (aspect-overrides.tsv)
  - lines whose verb the pack lacks: 217 (атакова́ть, бере́чь, би́ться, благодари́ть, боле́ть, боли́т, буди́ть, вали́ть, везти́, веле́ть)
- tables: 24 declensions, 13 conjugations, 4 comparisons
- forms left out: rare (*) 6, not Russian letters 8 (_устар._застона'ю, _устар._, _устар._, _устар._, _устар._, _устар._, _устари', _устари'те); columns or tenses left out for an empty cell: 0
- homograph-order.tsv: 36 words listed, 2 moved before the other words of their form, 0 already first; naming no word: 34 мочь|verb, знать|verb, помо́чь|verb, тут|other, пра́вый|adjective, пе́ред|other, уж|other, больно́й|adjective, бе́лый|adjective, просто́й|adjective; a form named twice: 

## openrussian-en

- words with meanings: 45 (65 senses, 114 glosses); words without: 12
- glosses left out: over 20 in a sense or senses over 32: 0; over 300 characters or with a control character: 0

## openrussian-de

- words with meanings: 56 (79 senses, 128 glosses); words without: 1
- glosses left out: over 20 in a sense or senses over 32: 0; over 300 characters or with a control character: 0

## Meaning corrections

- gloss-overrides.tsv: 1218 lines, 16 applied; finding nothing: 1202 openrussian-de име́ть|verb label bumsen; openrussian-de име́ть|verb label vögeln; openrussian-de име́ть|verb label ficken; openrussian-de краси́вый|adjective remove halskette; openrussian-de вы|other replace Sie (höfliches Du); openrussian-en у|other replace (possession); openrussian-de у|other add -; openrussian-en знать|verb remove aristocracy; openrussian-en знать|verb remove nobility; openrussian-en знать|verb remove the elite
