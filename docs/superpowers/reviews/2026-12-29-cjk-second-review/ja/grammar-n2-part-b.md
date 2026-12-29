# ja-grammar authored/n2-part-b.json second review
Reviewer: Native Japanese teacher from Tokyo, JLPT N2-N1 and business Japanese, strict on 書き言葉 register, collocations and readings.
Items read: 28 lessons (rows 28-55), 172 examples with readings, translations and gap distractors, every summary, pattern and body paragraph.

## Fixed (applied)
- n2-nai-koto-ni-wa-2 (社長の許可がないことには…), distractor: でない → がなくて. 社長の許可でないことには is grammatical ("unless it is the president's permission"), so the distractor also fit the gap.
- n2-ni-sotte-3 (お客様のご要望に沿って…), distractor: 沿えて → 沿んで. ご要望に沿える is the standard business collocation (the potential of 沿う), so it was not clearly wrong.
- n2-ni-sotte-5 (計画に沿って…), distractor: に沿えて → に沿いて. Same reason: 沿える is a real potential form, not a broken one.
- n2-hanmen-4 (フリーランスは自由である反面…), distractor: の → で. 自由の反面 is common, natural written Japanese (自由 is also a noun), so the distractor was correct.
- n2-monono-4 (春とはいうものの…), distractor: とはいえる → とはいわ. 春とはいえるものの (although one could call it spring) parses as valid Japanese; とはいわものの cannot.
- n2-o-hajime-5 text: 今回の会議は、環境問題を中心に話し合われた。 → 今回の会議では、環境問題を中心に話し合われた。 The reading changed to match: こんかいのかいぎは、 → こんかいのかいぎでは、. A meeting is not what gets 話し合われる; it is where the talking happens, so では is required. The translation is unchanged.

## Suggestions (not applied)
- n2-monono-3 distractor 小さな: as a conjunction, 小さなものの is wrong, but a learner can read 小さなもの (a small thing) + の. 小ささ or 小さかろう would be safer.
- n2-o-hajime-7 distractor ほど: りんごやみかんほどの果物 is odd but can just about be parsed. A cleaner wrong answer, such as だけに, would remove any doubt.
- n2-nai-koto-wa-nai-1 distractor ないことにする: 食べられないことにするが… is grammatical, just nonsensical in context. Acceptable, but a pure form error would be clearer.
- n2-dokoroka body: "Nouns and な-adjectives attach directly". な-adjectives also take な (静かなどころか). Worth saying "directly or with な".
- n2-to-iu-yori body: nouns and な-adjectives can also take だ (友人だというより). The body says "usually", so it is not wrong.
- n2-mono-nara body: the rule "not with a plain dictionary form" is the textbook simplification. Passives such as 許されるものなら also occur. It is fine for N2.
- n2-nai-koto-wa-nai-6: the translation uses straight apostrophes (There's); every other example uses ’. This is cosmetic.

## Needs the same fix elsewhere
- plugins/data/ja-grammar/lessons.json holds the same items (n2-o-hajime-5 text and reading, plus the five distractors above). It is generated, so the coordinator's rebuild will pick these up.
