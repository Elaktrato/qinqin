# ja-goroawase course.json second review
Reviewer: native Japanese teacher who teaches 語呂合わせ and number readings; decoded every number digit by digit and checked every quick-check option against the digits.
Items read: 8 units, 8 texts, 16 notes (33 pages, 110 examples, 46 quick checks), 46 build sentences, 124 words.

## Fixed (applied)
- go-classic / greetings, check "How is 4649 read?": wrong answer よむよく → よろこぶ. よむよく is a valid digit-by-digit reading of 4649 (よ4 む6 よ4 く9), so it was not genuinely wrong. よろこぶ decodes to 4652, so it is.
- go-pager / codes, check "How is 14106 read?": wrong answer いしいれる → あいしてく. いしいれる is a valid reading of 14106 (い1 し4 い1 れ0 る6). あいしてく decodes to 14109.
- go-make / practice, check "How can you read 4126?": wrong answer よいにむ → よいふく. よいにむ is a valid reading of 4126 (よ4 い1 に2 む6). よいふく decodes to 4129.
- go-math / elements, page 2 (九九): "they use the same trick of short readings: にさんがろく (2 × 3 = 6), with が added for rhythm, so the chant sticks." → "they use the same trick of fitting readings to a rhythm: にさんがろく (2 × 3 = 6), with が added when the answer has one digit, so the chant sticks; some lines also shorten or change a reading, as in ににんがし (2 × 2 = 4)." にさんがろく has no shortened reading, so it did not show what the page claimed. The page now also says when が is added: when the answer has one digit. This was an English note only. No Japanese line or word list changed.

## Suggestions (not applied)
- go-classic / greetings: 0833 おやすみ explains す as "3, from スリー". Sources disagree here (some give 3 → さ/さん bent to す). The page could say "a bent 3".
- go-make text: 2960 is split into 29 and 60, but then it is read ふ・く・ろ・お. The split into pieces adds nothing there. It works as it is.
- go-phone / prices-plates: "Each digit of a number is one 桁 (keta), so a plate has a four-digit number" reads as a non sequitur. Better: "a plate number has four digits (四桁, four 桁)".
- go-math / roots-pi: the gloss for 人並みにおごれや ("Treat people like everyone else does") could also mention the other sense, "live as lavishly as others".
- I agree with the items REVIEW.md leaves for the owner: 0120 and 0570, the いい○○の日 pattern, まる for 0 in times, and the shortened 九九 readings as an example.

## Needs the same fix elsewhere
- None found. The changed checks and the 九九 page occur only in this file.

Check: `cd server && go test ./internal/courses -count=1`: ok (after the edits). The JSON is valid, and only the 4 lines above changed (diff against the copy taken before the edits).
