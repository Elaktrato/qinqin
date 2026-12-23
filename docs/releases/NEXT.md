# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.14.0's are in
[`v0.14.0.md`](v0.14.0.md).

## Upgrading

(nothing yet)

## New

- **The interface in Korean.** qinqin now speaks 한국어: the web app, the server's mails, the Android widget and
  shortcuts, and the Android first-run screen. A browser or phone set to Korean gets it by default; anyone can choose
  it in Settings → Account (Interface language) or per workspace. Translated and reviewed by AI agents acting as
  native teachers; no person has reviewed it yet (`docs/i18n/ko/`).
- **Korean search** (#209): in a Korean workspace, the Revised Romanization finds a word (`saram` finds 사람) and so do
  its initial consonants (`ㅅㄹ` finds 사랑), as in a Korean dictionary; typed answers on cards do not judge spaces
  (공부 하다 is right for 공부하다), and Hangul pasted as separate letters is read as the syllables it spells. The Korean
  dictionary data follows.
- **Korean word forms** (#209): the Reader and the lookup take Korean particles and endings off a word (학교에서는 →
  학교, 먹었어요 → 먹다, 공부했습니다 → 공부하다), irregular verbs included, and say which endings they took off. A rule
  table of the bundled `ko-lemma` pack, not yet reviewed by native-speaker teachers.
- **Korean levels, frequency and more words** (#209): the Korean data builds now include the Basic Korean Dictionary's
  own learner levels as level decks (Beginner, Intermediate, and Advanced split into its 2,000 most frequent words and
  the rest; not TOPIK levels), a word frequency list from film and TV subtitles that gives Korean workspaces their Top
  500, 1,000 and 2,000 decks, and about 11,600 words from English Wiktionary that the dictionary lacks, with their
  English meanings. They arrive as remote packs once uploaded; the frequency ranks are not yet reviewed by teachers.
