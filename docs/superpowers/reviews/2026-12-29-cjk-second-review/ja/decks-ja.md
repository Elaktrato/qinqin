# plugins/data/ja-decks/decks.json second review
Reviewer: native Japanese teacher from Tokyo who builds themed vocabulary decks for adult learners
Items read: 2 decks (titles and notes in en and de), 123 words (Kansai 109, Kyoto 14). Every key was checked against the installed JMdict (plugins/data/jmdict): its entry exists, the card form is one of its written forms or readings, the given reading is one of its readings, and its first sense carries the dialect tag (ksb/osb/kyb) with the intended meaning. No duplicate keys or forms within or across the decks.

## Fixed (applied)
- kyoto note.en: "Words of Kyoto speech (京言葉) that JMdict marks as Kyoto dialect:" → "Words of Kyoto speech (京言葉), most of them marked by JMdict as Kyoto dialect:". はんなり (j:2569720), おはようお帰り (j:2873254) and 芸子 (j:1842990) are tagged ksb (Kansai) in JMdict, not kyb, so "that JMdict marks as Kyoto dialect" was not true for all of them.
- kyoto note.de: "Wörter der Sprache Kyōtos (京言葉), die JMdict als Kyōto-Dialekt kennzeichnet:" → "Wörter der Sprache Kyōtos (京言葉), die meisten von JMdict als Kyōto-Dialekt gekennzeichnet:". Same fix.

## Suggestions (not applied)
- kansai 59 とこらへん (j:2790750): a rare form. Speakers say そこらへん / ここらへん / どこらへん much more often. Consider replacing it with one of those if JMdict tags one as ksb, or dropping it.
- kansai 75 げら: REVIEW.md says ゲラ was added, but the card shows げら. ゲラ (and ゲラ子) is the usual written form, and JMdict has both. This is a matter of taste.
- kansai 95 １回生: the card shows a full-width digit. 一回生 (also in JMdict) reads better on a card. This is a matter of taste.
- kansai 67 おぼこい: the JMdict gloss "childish; immature; green" misses the common Kansai sense "young-looking, innocent, cute and childlike". It is a dictionary gloss and cannot be fixed in this pack.
- kansai note.de leaves out the reason that the en note gives ("whose first dictionary meaning is standard") for keeping なんぼ, おおきに, ええ and めっちゃ out of the deck. It is not wrong, just shorter.
- Titles and notes are in en and de only, the same as every other deck pack except en-decks (+hr) and ms-decks (+ms), and the bundled test requires only en and de. Adding ja, zh-Hans or other interface languages would be a new feature for the owner to decide.

## Needs the same fix elsewhere
- None. The manifest notice and REVIEW.md say "Kansai, Osaka or Kyoto dialect", which is still accurate.
