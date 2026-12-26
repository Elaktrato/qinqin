# French course: review notes

**State: first draft (2026-12-26), not yet reviewed.** `course.json` holds a start section "Sounds and spelling" of 8
units, ≈ A1 11 units, ≈ A2 15 units and ≈ B1 14 units. An AI model (Claude, by Anthropic) drafted the skeleton and the
start section's notes and checks; the 40 reading texts of ≈ A1–B1 are placeholders whose body names the setting and
what the text is about (`"title": "TODO"`). The unit plan, with the text each unit needs, is kept beside the project
files (`french/decks-course/course-plan.md`).

## How it was made

As the Italian course (`plugins/data/it-course`):

1. **The start section.** A welcome note on the French of France (the other French-speaking countries' words labelled;
   26 letters and five marks; the apostrophe of elision; silent letters, nasal vowels, liaison; IPA and a French
   (France) voice), the 10 `fr-grammar` sounds lessons in six units (vowels; nasal vowels; silent letters and accents;
   r, c and g; liaison and elision; rhythm and intonation), first phrases (*bonjour*, *bonsoir*, *salut*, *bonne nuit*,
   *au revoir*, *à bientôt*; *tu* and *vous*, *On peut se tutoyer ?*; *s'il vous plaît*, *merci*, *de rien*, *pardon*,
   *désolé*) and numbers 0–20 (*un / une*, the final consonants of *six*, *dix*, *neuf*, *dix-sept*), each note with
   its checks, in English and German.
2. **The level sections.** Their units' themes (topic ids) and the placement of every `fr-grammar` lesson of the level,
   once each: ≈ A1 33 lessons in 11 units, ≈ A2 30 lessons in 15 units, ≈ B1 28 lessons in 14 units.
3. **The reading texts: still to write**, one per unit of ≈ A1–B1, set in France, each in its unit's grammar and
   themes, at most four new words on the real fill, with English and German translations.

## The review still to do

After the texts: two agents acting as native-speaker teachers of French (one strict on the standard French of France
and the grammar explanations; one who teaches English- and German-speaking adults and checks the translations and the
start-section notes) and an adjudicator, as for Italian. Points already open:

- The `skip` list is a first guess (ten vulgar or offensive words and English subtitle noise of ≈ B1); the real fill
  will show more (names, forms whose entry is another word).
- The ≈ B1 tail of `fr-levels` reads like film-subtitle vocabulary (*tuer*, *arme*, *cadavre*) and holds *sommer*
  (from *nous sommes*); a follow-up for the levels data (`scripts/topics/fr/REVIEW.md`), the skip list meanwhile.
