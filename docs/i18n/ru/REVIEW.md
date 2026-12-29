# Review record: Russian interface catalogue (ru)

## First catalogue (2026-12-29)

Style: standard Russian: вы in lower case, ё always written, «» with „“ inside, four plural forms. The rules and the settled terms are in [GLOSSARY.md](GLOSSARY.md).

How it was made: an agent wrote the glossary, then 15 drafting agents translated the English catalogue (every key,
about 9,990) in chunks, with the translator notes and the glossary. Every chunk passed the catalogue checks (same
arguments, tags and plural categories as English, Intl.PluralRules('ru')).

Then the strings were reviewed by agents, never by a person:

- Round 1: 15 fresh reviewer agents, each briefed as a native-speaker teacher and localiser, read every key of their
  chunk against the English and the glossary. 498 fixes (wrong meaning, calques, agreement under numbers and
  arguments, button forms, quoted screen names that did not match their real labels).
- Consistency pass: one agent read the reviewers' catalogue-wide findings, settled each term once ("Settled during
  drafting" in the glossary) and applied it across the catalogue (36 keys).

The mails (`server/internal/mail/messages/ru.json`) and the Android widget and shortcut strings
(`values-ru/strings.xml`) were translated by agents with the same glossary and were not reviewed separately.

**Agent review only; no person has reviewed these strings.** Corrections from people who read Russian are welcome
through pull requests ([Translating qinqin](../../wiki/Translating-qinqin.md)).
