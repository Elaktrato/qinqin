# Review record: Traditional Chinese interface catalogue (zh-Hant, #143)

## First catalogue (2026-12-29)

How it was made: the reviewed zh-Hans catalogue (web, mails, Android strings) was converted with OpenCC `s2twp`
(Traditional characters plus Taiwan phrases); Simplified, Japanese and Korean examples that the English itself
shows were kept as written (簡體（简体字）, 通用规范汉字表, CL:个[ge4]); “…” quotes became 「…」.

Then three rounds of reviewer agents, each briefed as a Taiwan software localiser, read the strings against the
English with [GLOSSARY.md](GLOSSARY.md):

- Round 1: 16 reviewers, every key (9,872). 1,899 fixes (wrong one-to-many characters such as 複製/復制, 裡, 週;
  s2twp's wrong phrase swaps such as 型別, 引數, 許可權, 稽核, 釋出, 專案 for "item", 資料庫 for the reader library;
  Mainland wording left by the conversion such as 賬戶, 郵箱, 令牌, 生成, 當前; a few real mistranslations).
  Their term decisions became the "Settled in review round 1" table and 285 catalogue-wide replacements.
- Round 2: 16 fresh reviewers, every key. 170 fixes, plus 113 catalogue-wide replacements for the terms they agreed
  on ("Settled in review round 2").
- Round 3: 4 fresh reviewers, a random 2,400-key sample. 40 fixes, mostly round-2 terms not yet applied everywhere
  (變更 for "a change", tense names in 式, 明體 for serif); the terms were then applied catalogue-wide (38 keys).

The mail catalogue and the Android strings were converted the same way and corrected by the builder with the same
terms.

**Agent review only; no person has reviewed these strings.** Known open choices left as they are: 頂欄 (header),
文本 (a text), 關聯 (link an account), 評論 (comment), 批准/核准 (approve), 頁首 not used.
