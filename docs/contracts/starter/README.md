# Starter mode (#214)

A gentle start for a learner who is new to a language. A short **Starter set** of common, picturable words is copied
into the learner's own deck; each word starts as a picture with its pronunciation and shows more of the real script
the better the learner knows **that word**. It is a **display rule over the ordinary vocab card**, not a card type: the
card id, its review history and its schedule are the same with Starter mode on or off, so nothing is lost when a word
reaches its normal card or the mode is switched off. Design and rulings:
`docs/superpowers/specs/2026-11-26-starter-mode-design.md`, plan `docs/superpowers/plans/2026-11-26-starter-mode.md`.

Fixtures:

- `stages.json` — the stage of a word (rule `starter/stages`): the points rule and its constants, the thresholds per
  language profile, what the front shows at each stage (and the hint modes the stage forces), and review histories
  with the stage they give. Web: `apps/web/src/lib/starter/starter.ts`, decoded by `starter.contract.test.ts`.
- `set.json` — which Starter set files a server accepts (rule `starter/set`). Go: `server/internal/starter/contract_test.go`.
- `api.json` — the answers of the two routes (rule `starter/api`, #419; "The Starter set" below). Go:
  `server/internal/api/contract_dictionary_test.go` (a live server); web: `apps/web/src/lib/api/starter.contract.test.ts`.

## The stage of a word (`stages.json`)

Derived from **one vocab card's own reviews**, never stored (like schedules and mastery). Replay the card's reviews in
time order (a stable sort on the time; a review with an unreadable time or a grade outside 1-4 is skipped):

1. `points` = 0, `lastAt` = none.
2. A success (grade 3 Good or 4 Easy) adds one point when `lastAt` is none or at least `minGapMinutes` (720, twelve
   hours) have passed since it; then `lastAt` is this review. A success that comes sooner changes nothing, so the
   learning steps of one sitting do not count, and every stage after the first needs a success on a later day. The
   first success of a card always counts (`lastAt` is none), so a new word reaches stage 2 on its first Good, even in
   the same sitting.
3. Hard (2) changes nothing: the word **pauses**.
4. Again (1) **drops the word one stage** (to the entry point of the previous stage, never below stage 1) and sets
   `lastAt`, so the relearning steps of that sitting do not count either.
5. `stage` = the highest stage whose threshold the points reach, at most the word's final stage.

| Profile | Thresholds (points to enter stage 1, 2, ...) | Final stage (its normal card) |
|---|---|---|
| `ja` | 0, 1, 2, 3, 5, 7 | 6; **4** for a word usually written in kana (JMdict `uk` on the first sense) |
| `zh` | 0, 1, 2, 4, 6 | 5 |
| `ru` | 0, 2, 4 | 3 |
| `pt` | 0, 2, 4 | 3 |
| `ms` | 0, 2, 4 | 3 |
| `ko` | 0, 2, 4 | 3 |
| `es` | 0, 2, 4 | 3 |
| `lt` | 0, 2, 4 | 3 |
| `de` | 0, 2, 4 | 3 |
| `en` | 0, 2, 4 | 3 |

`justAdvanced` is true when the stage after the card's last review is higher than the stage before it: the card shows
a one-time "New: now with hiragana" note (derived, nothing stored: the next review clears it).

The profile of a language is `ja`, `zh`, `ru`, `pt`, `ms`, `ko`, `es`, `lt`, `de` or `en` (a language tag's first subtag); a language without one has no Starter
mode until its language profile (#199) defines stages.

## What the front shows

Each stage row names the large text (`main`: `romanisation`, `reading` or `written`), a small `annotation` (`none`,
`romanisation`, `reading`), the picture (`shown`, `hint`, `normal`) and the hint modes it forces
(`forced`, the `forced` argument of `resolveHints` in `cards/hints.json`): the picture is `always` on the front, a `hint`
behind the one Hint control (same button, key and grade rule as every hint, #215), or the settings' own choice
(`normal`); the reading hint is `never` where the front already shows a reading, and at Chinese stage 4 (no pinyin on the front)
it is `hint`, so a reading setting of `always` cannot show pinyin there. The meaning is on the back at every
stage. Japanese: 1 picture + romaji, 2 picture + kana with romaji, 3 picture + kana, 4 kana (picture a hint),
5 the word with furigana (picture a hint), 6 the normal card. Chinese: 1 picture + pinyin, 2 picture + hanzi with
pinyin, 3 hanzi with pinyin (picture a hint), 4 hanzi (picture a hint), 5 the normal card. Russian (#724): 1 picture +
the stressed word, 2 the stressed word (picture a hint), 3 the normal card. Cyrillic is the only script, so the stages
let go of the picture; the stressed word is the entry's `stress` reading (ко́шка), and there is no romanisation stage (no
romanisation on cards, the Russian plan's owner answer 9.2). The picture stays on the front for two counted successes. European Portuguese (#748, contract
256) has Russian's stages; its reading is the word with its definite article from the entry's `grammar` attr (o gato, a
casa, os óculos and as calças for a plural-only noun; `ptArticles` in `stages.json`): a noun of common gender (estudante)
or with no gender in the data (capital) and every other word stay bare. IPA is never on a front (the Portuguese plan's
P8.5). Malay (#210) has Russian's stages too; its reading is the word as written (Malay has no readings or
articles), so the stages only let go of the picture. Spanish (#207, contract 289), the Spanish of Spain, has
Portugal's stages and its rule with el, la, los and las (el gato, la casa, las gafas, los prismáticos; `esArticles` in
`stages.json`), and a feminine noun that begins with a stressed a takes el in the singular (el agua, el hacha; la
abuela keeps la): the entry's IPA reading begins with ˈa (the h is silent), or, without IPA, its letters begin with á
or há. A plural-only noun always takes los or las. A noun of common gender (médico) or with no gender and every other
word stay bare, and IPA is never on a front. Korean (#209, contract 273) has Russian's thresholds: 1 picture + the written word, 2 the written word
(picture a hint), 3 the normal card. Hangul is the only script, so the stages let go of the picture; below the word
stands its standard pronunciation (the entry's `pron` reading) in brackets where the sound differs from the spelling
(학교 [학꾜]; `koFronts` in `stages.json`), never as ruby over it, and a word that sounds as written (나무) or has no
pronunciation (a loanword such as 버스) shows alone. There is no romanisation (the Korean plan's ruling 8.4).
Lithuanian (#206) has Russian's stages, its reading the word with its accent marks (the entry's `stress` reading:
vaĩkas, rankà), falling back to the written word where the dictionary has none. German has Russian's stages too; its reading is a noun
with the first article of its first `article` reading (die Katze; der/das Tee gives der Tee, the line's first
gender being the standard one; `deArticles` in `stages.json`), every other word as written. English has Russian's stages
too; its reading is the word as it is written, as Malay's (an English front never shows IPA, and English has no
gendered article to learn with a noun). Italian has Russian's stages too; its reading is a noun with its definite article by
its first sound, from the entry's `grammar` attr (il gatto, lo zaino, l'acqua joined, la casa; i, gli, le for a
plural-only noun: gli occhiali; `itArticles` in `stages.json`); a noun of common gender or with no gender and every
other word stay bare, and IPA is never on a front. French has Russian's stages too; its reading is a noun with its definite
article from the entry's `grammar` attr (le chat, la maison); where the article is elided before a vowel or a mute h
the gender follows, since l' hides it (l'eau (f.), l'arbre (m.), l'hôtel (m.)); an aspirated h of the project's list
keeps le or la (le hibou, la hache), y keeps le (le yaourt); a plural-only noun takes les and its gender (les lunettes
(f.)); `frArticles` in `stages.json`. A noun of common gender or with no gender and every other word stay bare, and IPA
is never on a front.

- **Kana are shown as the dictionary stores them.** A loanword's reading is katakana (コーヒー) and stays katakana: the
  "hiragana" stages show the entry's first `kana` reading, never a conversion.
- An annotation that equals the main text is left out (a loanword at stage 5).
- A reading the entry lacks falls back to the written form, so a front is never empty.
- A word **usually written in kana** has the kana as its normal card at stage 4 (`usuallyKanaLastStage`).
- Starter fronts apply to **vocab** (Recognise) cards only. Other card kinds are as they always were.
- A word without a picture shows the same text at the same stage, only without the picture.

## Settings

Workspace-settings key `starter` = `{"enabled": boolean, "scope": "base" | "all"}`, read member by member with the
defaults `false` and `base` (anything else is the default), changed by merge patch. `base`: the cards that are in the
deck `d-starter-<language profile>` (the deck the Starter set is copied into); `all`: every vocab card of the
workspace. See `settings/workspace-settings.json`.

## The Starter set

A shipped file per language (`set.json` is the format): `{version: 1, id, language, name, license, attribution,
humanReviewed, words: [{form, reading?, key?, gloss, glossDe?, glossHr?, picture: {pack, concept, target?}}]}` in learning order, at
most 300 words. `gloss` (English) and `glossDe` (German, contract 243) and `glossHr` (Croatian, contract 298) are review notes, never shown or stored. A word
names an entry the way a level or frequency list does (a written form and an optional reading), and may also name it by
its dictionary key (`key`, contract 243: a ru-words key such as `ко́шка|noun`, which tells the noun and the verb стать
apart): the server takes the live word entry with that key first; without a key, or when no installed dictionary has
it, it resolves the form and reading with the starter-deck rule (a kana row takes the kana-only word first), falls back to the
**character entry** of a single hanzi (CC-CEDICT's one-character lines are character entries), leaves out a word no
installed dictionary has and an entry an earlier word already took. `picture` is the picture the word is expected to
have in an images pack (`target` is the mapping's target when it is not the form: a Japanese `j:<ent_seq>` key, or a ru-words, pt-words, enwiktionary-ms-en, ko-words, lt-words, lt-words-ai or en-words key, such as `krdict:18779`, `katė|noun` or `cat|noun`); a Go
test checks every promise against the committed mapping in `scripts/images/<pack>/map.tsv`. `humanReviewed: false`
says no person has read the set yet; a shipped set with `false` names its review in `attribution` (the shipped ones:
"reviewed by agents acting as native-speaker teachers, not yet by a person", #275, checked by `TestShippedSets`), and the
client shows the word count and that review state next to "Add the Starter words". The word choice is released under CC BY-SA 4.0 (credit "qinqin contributors, CC BY-SA 4.0").

- `GET /api/starter-sets` (public, not access tokens): `[{id, language, name, license, attribution, wordCount,
  humanReviewed}]`.
- `GET /api/starter-sets/{id}` (signed-in users, not access tokens): `{id, language, name, license, attribution,
  humanReviewed, entries: [...]}`, each entry the base fields of `GET /api/schemes/{id}/entries` plus `reading` (the
  word's pinned reading as the set lists it, `""` without one), `gloss` (the entry's one gloss for that reading, the
  sense display rule of `senses/`) and `pictureConcept`, in the set's order, `written` as the set lists it (a kana row stays
  kana). 404 `not_found` for an unknown set.

A client copies the entries into the deck `d-starter-<profile>` with the ordinary add-to-deck rule
(`decks/add-to-deck.json`; a new card of an entry with a `reading` stores it as the card row's `extra.reading`, so its
back shows only that reading's meanings, `senses/README.md`): a plain deck (no `source`), new cards created in the set's order, a word that already has a
card joins the deck with its history, words marked known are left out, a second run adds nothing. A character entry is
added with `entryKind: "character"`. The pictures are fetched per entry (`GET /api/images/entries/{id}`, #216); where
no images pack is installed the cards are Starter cards without pictures.
