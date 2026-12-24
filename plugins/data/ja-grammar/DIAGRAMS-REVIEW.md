# Grammar diagrams — review notes (#276)

The 41 diagrams in `authored/diagrams.json` (one example per N5 lesson, merged into `lessons.json` by
`scripts/build-grammar-pack.mjs`) were written for qinqin (CC BY-SA 4.0) and reviewed on 2026-11-28 by two agents acting
as native Japanese teachers, each given the role definitions, the format rules and every diagram with its sentence,
translation and lesson. **Reviewed by agents, not yet by a person**; corrections are welcome.

- Reviewer A: an experienced 日本語教師 from Tokyo (fifteen years of N5–N4 classes at a language school, 日本語教育文法).
- Reviewer B: a native Japanese teacher of adult beginners abroad (twelve years with みんなの日本語 and Genki).

## What changed

Both reviewers made the same one correction, applied: **n5-kotogadekiru-1** こと `subject` → `object` (the が of ことができる marks what one can do, like 猫が好き; 私 is the doer). The other 40 were accepted ("ready to ship"). Their notes on the definitions were taken into the contract (`docs/contracts/aids/README.md`): *subject* is usually the が-phrase, but with 好き, 分かる, できる, 上手 the が-phrase is the *object*; *complement* also covers the result in ～になる (医者になりました); です is the *predicate* after a noun or な-adjective and an *auxiliary* (politeness) after an い-adjective or たい. Their suggestions for lesson texts (a question word on n5-ka-question-words, 毎日新聞 read as the newspaper's name in n5-wo-2) are content follow-ups for the lessons.

## Reviewer A

#### PART 1: Corrections

```json
[
  {
    "id": "n5-kotogadekiru-1",
    "diagram": [["私", "topic"], ["は", "particle"], ["漢字", "object"], ["を", "particle"], ["書く", "predicate"], ["こと", "object"], ["が", "particle"], ["できます", "predicate"]],
    "reason": "The が in ことができる marks what one is able to do (対象のが), the same が as in 猫が好き, which n5-ga-suki-1 correctly labels object and whose lesson explicitly covers skills. Labelling こと 'subject' (defined as 'the doer') suggests こと is the one who can do it; the doer is 私."
  }
]
```

The other 40 diagrams are fine as they stand. Their segmentation is sensible, the roles match the definitions, and the labels are consistent from one lesson to the next.

#### PART 2: General notes

- **The definitions say "subject = が-marked", but that doesn't hold for 対象のが.** With 好き, 分かる, できる, 上手, ほしい and ～たい, the が-phrase is not the doer. The diagrams handle this correctly in #20 and (after the fix) #29. I'd add a line to the "object" definition such as "…and the が-marked target of 好き/分かる/できる". That way the label doesn't contradict the definition text learners can read.
- **"Complement" for Japanese is only defined as "before a copula", but #40 uses it for 医者 in 医者になる.** That label is the right and most helpful one, because it parallels 医者です. Widen the definition to "…or the result in ～になる" so it matches.
- **です has two different roles, and that is correct.** It is predicate in 学生です but auxiliary in 軽いです and 行きたいです. This is a real and useful distinction (copula vs. politeness marker), and it is what blocks errors like ×軽いだ. A one-line note on the い-adjective lesson would turn the difference into a teaching point rather than a source of confusion.
- **Lexicalised chunks are correctly kept whole.** ではありません, 一緒に, and the て/た/ない/たり verb forms (書いて, 吸わないで, 読んだり) are single blocks even though they technically contain particles. Splitting them (e.g. 一緒／に, 書い／て, 吸わ／ないで) would produce fragments N5 learners don't recognise. Keep doing this.
- **から is labelled consistently.** It is particle in 駅から (#16) and connector in 雨ですから and してから (#33, #41). Make sure the lesson pages state this contrast, since it is a classic N5 confusion.
- **Several sentences have two "predicate" blocks** (#25, #29, #30, #33, #34, #41). That is correct for clause-linking and nominalised structures, but beginners may expect only one. A short tooltip like "each clause has its own predicate" would help.
- **Content, not the diagram: #3 has no question word** even though the lesson is "か and question words". Consider an example like 何ですか or だれですか, or make sure a second example covers it.
- **Overall verdict:** the set is high quality, linguistically sound and consistent across lessons. With the single fix above (and ideally the two definition tweaks), it is ready to ship.

## Reviewer B

#### PART 1: Corrections

```json
[
  {
    "id": "n5-kotogadekiru-1",
    "diagram": [["私", "topic"], ["は", "particle"], ["漢字", "object"], ["を", "particle"], ["書く", "predicate"], ["こと", "object"], ["が", "particle"], ["できます", "predicate"]],
    "reason": "こと is not the doer. 私 is the one who can. With できる, が marks what you are able to do, the same が as 猫が好き in n5-ga-suki-1 (whose lesson explicitly covers skills), so こと should be object. Labelling it subject contradicts that diagram and invites learners to read こと as the one who 'can'."
  }
]
```

#### PART 2: General notes

- **Overall verdict:** The set is in very good shape and ready to ship once the one fix above is made. Segmentation is consistent and beginner-friendly. Treating ではありません, 一緒に, 吸わないで and 飲みます as single blocks is the right call at N5, and every diagram reproduces its sentence exactly.
- **"Subject = が-marked" is the definition that will confuse learners.** It clashes with 猫が好き (object, correctly) and ことができる. I suggest a learner-facing line: "が usually marks the subject, but with 好き, 分かる, できる, 上手 it marks *what* you like, understand or can do." This is exactly how みんなの日本語 第9課 and Genki present it.
- **ことがある (#30) correctly keeps こと as subject.** あります there means "an experience exists", parallel to 財布があります (#9) and 犬がいます (#8). Keeping #29 as object and #30 as subject teaches a real distinction, and it is worth stating in the lesson notes.
- **"Complement" needs a wider Japanese definition.** It is currently defined as "noun or na-adjective before a copula", but #40 医者になりました rightly uses it before に + なる. Add "…and the result in になる" so the definition matches the diagram.
- **です changes role, and learners will notice.** It is predicate after nouns and na-adjectives (#1, #18) but auxiliary after i-adjectives and たい (#17, #23, #38). That is linguistically right and the definitions say so, but a one-line tooltip would help: "after an い-adjective, です only adds politeness; the adjective is already the predicate."
- **から appears in three roles:** particle "from" (#16), connector "because" (#33), and connector in てから "after" (#41). All three labels are correct. Learners will benefit if the から lessons cross-link these diagrams.
- **Object for に-marked partners (#11 友だちに会う) is helpful** for English speakers, and the definition covers it. Just make sure the learner-facing definition of object mentions に, or the label will look like an error next to を.
- **Small heads-up on #12:** 毎日新聞 is also the name of a real newspaper (Mainichi Shimbun). The diagram correctly splits it into 毎日 (adverbial) + 新聞 (object) for the intended meaning, so no change is needed. A teacher might still pick a less ambiguous sentence, e.g. 私は毎朝新聞を読みます.
