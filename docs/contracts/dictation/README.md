# Sentence dictation (the drill `sentence-dictation`)

The learner hears a sentence they saved (in the reader, a video text, a grammar lesson or a conversation: their own
sentences, `reader/saved-sentences.json`) and types what they hear. Each sentence is a drill item with its own
schedule (`drills/README.md`); the words missed bring their cards forward (`study/sooner.json`).

## The list (`GET /api/dictation/sentences?workspace=`)

`200 {"sentences": [{id, entryIds, text, translation, source?}]}`: the caller's own sentences of active entries of the
workspace's language that an AI did not write (no `ai_provider`, no `ai_model`), deleted ones left out. Rows whose
texts are the same (`reader/saved-sentences.json`, whitespace runs folded) are one sentence: `id` is the lowest row
id (the drill's item key, as a decimal string), `entryIds` every entry it was saved for in row order, `text` the
normalised text, `translation` the newest row's non-empty one (`""` without), `source` the source of the newest row
that has one (`reader/sentence-sources.json`; absent when none has). Newest first (by each text's newest row), at most 500.
Another user's workspace, or an unknown one, is `404 workspace_not_found`. Nothing is written; the service worker does
not cache it (offline the drill has no items). Go: `server/internal/sentences/dictation_test.go`; the route's access
is in `auth/permissions.json`.

## The item and the event

Item key: the sentence's `id` (`"4711"`). Mode: `type`. Grade (`check.json`): 3 every word heard and nothing extra
typed, 2 at least 80 % of the characters of the words heard (or all heard with something extra), 1 otherwise. A
missed item is in the mistake notebook like every drill item.

## The check (`check.json`)

1. **Words.** The sentence is cut by `POST /api/segment` with `readings: true` (`segment/README.md`); its matches
   are words, with their offsets in code points, the entry of the first candidate the sentence was saved for (`saved`, the item's
   `entryIds`), else of the first candidate, the reading and `function`. Between
   matches, and for the whole sentence when segmentation fails (offline), a run of letters, digits and marks is one
   word, except that every Han or kana character (and ー ｰ 々 〆), with the combining marks after it (a decomposed
   dakuten, a variation selector, the halfwidth ﾞ ﾟ), is a word of its own. Combining marks alone (right after a match, say) join the
   word they follow (which then has no kana form unless the marks normalise to nothing), or are not a word when none comes before them. Everything else (punctuation,
   symbols, spaces) is not a word and is never scored. Matches that overlap an earlier one or leave the text are
   ignored.
2. **Normalising** (both sides): NFKC, lower case, katakana as hiragana, and only `\p{L}`, `\p{N}` and `\p{M}`
   kept, less the variation selectors (`葛\u{E0100}` is `葛`). Accents are letters: `dias` does not match `días`.
3. **Forms.** A word is heard when the answer holds one of its forms whole: its written form, or, when the match
   carries a `kana` reading, the kana of its surface. The segmenter's reading is the lemma's (食べる たべる for the
   surface 食べました): where the surface and the lemma are the same, it is the reading as sent; else, where they share
   the part before their trailing kana (食), the lemma's trailing kana (べる) is taken off the reading's end and the
   surface's (べました) put on (たべました); a reading that already ends with the surface's trailing kana is taken as
   it is; otherwise the word has no kana form. Two stems change with the ending and take their own kana
   instead, alone or ending a compound (帰って来た かえってきた, 格好良かった かっこよかった; the reading must end
   with くる, or いい or よい; 出来る できる is an ordinary verb): 来 (く before る and れば, こ before な, よ, さ, ら, い, ず and any other れ, else き: 来ます きます,
   来ない こない, 来い こい, 来れば くれば, 来れない これない) and 良 (always よ: 良かった よかった). A match through a compound's stem (`stem`: 勉強 for
   勉強しています) carries the stem's reading; its kana form is that reading and the surface's kana after the stem
   (べんきょうしています), and none when that rest is not all kana. Any other reading type (pinyin, romaji, bopomofo) is no form. A word
   counts with the code points of its normalised written form, whichever form was typed. German (the profile folds
   umlauts): the written form spelled with ae oe ue ss is a form too. Russian (the profile folds stress and yo, #719):
   the written form without stress marks and with ё as е is a form, and the **answer** is read without the stress
   marks a learner types (U+0301, U+0300) and with ё as е, as a whole and character by character for `extraTyped`
   (a mark there stays in its run).
4. **Alignment.** The words, in sentence order, are aligned with the normalised answer so that the most characters
   are heard; a typed character that belongs to no heard word is **extra**. Walking back from the end, a word is
   heard where one of its forms (in order: written, reading) ends at the current place and keeps the best total,
   else the word is missed, else the typed character is extra.
5. **Result.** `pieces` (the sentence in order: a word with `heard` true or false, the text between words with
   `heard` null), `extra` (the extra characters, normalised), `extraTyped` (the same characters as typed, for display: the
   answer's own characters, NFC, with at least one extra normalised character, in runs of neighbouring characters
   joined by one space, where a mark or format character (`\p{M}`, `\p{Cf}`) that normalises to nothing stays in the run; `extra` when the answer does not normalise character by character as it does whole), `heard` and `total` (characters), `grade`, and
   `missedEntries`: the entries of the missed words that are not function words, once each, in sentence order.

Web: `apps/web/src/lib/features/practice/dictation/check.contract.test.ts`.

## Bringing cards forward

After a check, every card of the workspace whose entry is in `missedEntries` gets `extra.sooner = {at: now}`
(`study/sooner.json`) where that changes its due: a card with a review, not suspended, due later than now. A card
that was never reviewed stays new. The drill says how many cards (duplicates counted once) came forward.
