# Review record: French interface catalogue (fr)

## First catalogue (2026-12-29)

Style: France French: vous, infinitive buttons, French typography (no-break space before : and inside « », narrow no-break space before ; ! ? %). The rules and the settled terms are in [GLOSSARY.md](GLOSSARY.md).

How it was made: an agent wrote the glossary, then 15 drafting agents translated the English catalogue (every key,
about 9,990) in chunks, with the translator notes and the glossary. Every chunk passed the catalogue checks (same
arguments, tags and plural categories as English, Intl.PluralRules('fr')).

Then the strings were reviewed by agents, never by a person:

- Round 1: 15 fresh reviewer agents, each briefed as a native-speaker teacher and localiser, read every key of their
  chunk against the English and the glossary. 313 fixes (wrong meaning, calques, agreement under numbers and
  arguments, button forms, quoted screen names that did not match their real labels).
- Consistency pass: one agent read the reviewers' catalogue-wide findings, settled each term once ("Settled during
  drafting" in the glossary) and applied it across the catalogue (73 keys).

The mails (`server/internal/mail/messages/fr.json`) and the Android widget and shortcut strings
(`values-fr/strings.xml`) were translated by agents with the same glossary and were not reviewed separately.

**Agent review only; no person has reviewed these strings.** Corrections from people who read French are welcome
through pull requests ([Translating qinqin](../../wiki/Translating-qinqin.md)).
