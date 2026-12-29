# zh-grammar authored/hsk-5-part-b.json second review
Reviewer: Native Mandarin teacher from Shanghai, advanced learners (HSK 5-9) and writing; strict on register, collocations and pinyin.
Items read: 20 lessons (rows 22-39), 127 examples (text, reading, translation, gap and distractors), all titles, summaries, patterns and body paragraphs.

## Fixed (applied)
- hsk5-v-bude body[0]: "The verb takes no object after 不得; the thing is named first, as a topic." → "The thing concerned is usually named first, as a topic, rather than put after 不得 as an object." V不得 does take objects in normal speech (他这个人开不得玩笑, 吃不得辣的), so "takes no object" is false.
- hsk5-v-bude body[1]: "The positive form V得 (qù de) says" → "The positive form V得 (such as 去得, qù de) says". The pinyin was attached to the placeholder V得, which made no sense.
- hsk5-v-bude body[3]: "A common mistake is to add an object after 不得: say 这个玩笑开不得, not 开不得这个玩笑 as an ordinary statement; keep the thing in front." → "A common mistake is to confuse V不得 with 不得不 + V (have to): 这种药吃不得 means you must not take it, but 这种药不得不吃 means you have no choice but to take it." The "mistake" given was not a mistake (你可开不得这个玩笑 is natural); replaced with a real, frequent learner confusion.
- hsk5-xialai-xiaqu-state body[1]: "With an adjective it says a bad trend goes on: 再这样瘦下去." → "With an adjective it says a trend goes on, often an unwelcome one: 再这样瘦下去." Adj + 下去 is not limited to bad trends (天气一直好下去).
- hsk5-budan-faner body[2]: "…, and only after a negative 不但不 / 不但没." → "…, and in a 不但 sentence only after a negative 不但不 / 不但没." 反而 is common without 不但 (他没生气，反而笑了); the old wording said it needs 不但不.
- hsk5-compressed-clauses body[3]: "the frame is 不……不…… ." → "the frame is 不……不……." Stray space before the full stop.

## Suggestions (not applied)
- hsk5-serial-verb-relations body[3]: "A common mistake is to add a comma and a conjunction where the short form is natural" is not really an error (他因为有事，所以没来开会 is grammatical, just heavier); consider keeping only the word-order mistake.
- hsk5-de-budeliao / hsk5-de-state-phrases: the pack treats 高兴得极了 / 忙得极了 as wrong (distractors). Textbook-correct, but 好得极了 does occur in speech and some writing; fine for HSK teaching, just be aware.
- hsk5-wei-de-shi-4 translation "He works himself hard" is a bit unnatural in English; "He works flat out to give his family a better life" would read better.
- hsk5-yidan-jiaru-2 translation "If this illness is found" could be "Once this illness is detected" to show the 一旦 nuance.
- hsk5-budan-faner-4 / -5: 不是只……，还…… is acceptable colloquially, but 不只 / 不光……，还…… is the more natural everyday form; a note could mention it.
- hsk5-wei-de-shi body[1]: "it always opens the second clause" is slightly strong (他来北京为的是学中文, with no comma, is also fine); could say "comes after the action".

## Needs the same fix elsewhere
- None found. The V不得 object claim may be repeated in other packs (for example a German or other-language version of this lesson, if there is one). That is worth checking.

Check: `node scripts/build-grammar-pack.mjs --pack zh --check --complete` passed (322 rows, 386 lessons, exit 0).
