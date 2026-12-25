# en-decks: review of the English theme decks

The ten decks, their order, titles and notes (English, German and Croatian) were drafted by an AI model from the
`en-words` dictionary and reviewed by two agents: one acting as a teacher of British English to German-speaking adults
(a native German speaker), one as a teacher of British English to Croatian-speaking adults (a native speaker of
standard Croatian). Each saw every deck word with its estimated level and the first English definitions, German and
Croatian meanings a card shows. **Reviewed by agents acting as teachers, not yet by a person.** The owner reviews in
use. The work files are kept outside the repository.

## What changed

- **Lists**: about 140 words added and a dozen dropped. The direction words became adverbs (*left*, *right*: the nouns
  show die Linke and pravo), *today*, *tomorrow* and *yesterday* adverbs, *how much* the determiner. Added: *you're
  welcome*, *no problem*, *of course*, *pleased to meet you*, *loo*; *forty* (the spelling trap), *past*, *date*,
  *a.m.*, *p.m.*; *relative*, *kid*, *mate*; *chip* and *crisp* (en-words has no plural entries), *jam*, *toast*,
  *sausage*, *pudding*; *car park*, *high street*, *ground floor*, *first floor*, *traffic light*; top verbs (*try*,
  *use*, *call*, *meet*, *feel*, *play*, *get up*); more opposite pairs; the missing halves of the British and American
  pairs (*lorry*, *mail*, *cell phone*, *shop*/*store*, *football*/*soccer*, *return ticket*/*round trip*); more German
  false friends (*actual*, *rent*, *hose*, *ordinary*, *pregnant*, *caution*, *blame*, *familiar*, *fabric*, *brief*).
- **A deck for Croatian speakers** (`ff-hr`, proposed by the Croatian reviewer): *eventually* (not eventualno),
  *receipt* (not recept), *magazine* (not magazin), *billion* (milijarda), *preservative* and 30 more.
- **Notes**: wrong claims fixed (most food words are not uncountable; adjectives change for comparison, not for gender,
  number or case; *get up* as the phrasal-verb example; *half three* is 3:30 in casual British speech, not 2:30 as
  German halb drei and Croatian pola tri); British floor numbering, chips and crisps, *loo* added.

## Fixed in the dictionaries

The reviewers listed about 170 cards whose first German or Croatian meaning was wrong for the deck: a British sense
missing (*flat* gave Ebene and snizilica, *underground*, *chemist*, *tap*, *pavement*, *rubbish*), the rarer sense
first (*holiday* Feiertag, *bill* Gesetzentwurf, *people* Volk, *be* werden, *start* zapustiti), Serbian or Bosnian forms
first in Croatian (*videti*, *takođe*, *pozorište*, *januar*, *sedmica*), dialect or grammar slips in German (*baba*,
*der Erwachsener*, *wieviel*) or no meaning at all (*petrol*, *nappy*, *crisp*, *underground*). They are fixed in
`server/tools/englishpacks/gloss-overrides.tsv` (the theme decks section), and a build fix keeps a word's later
Wiktionary page in its first 32 meanings (*flat*, an apartment). They show from the next English data release.

## Left open

*fortnight* has no en-words entry (the numbers note mentions it); the British *subway* (an underpass) is not the
American one the card shows; *excuse me* starts with an old dance in the English definitions.
