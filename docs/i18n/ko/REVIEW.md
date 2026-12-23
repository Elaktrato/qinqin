# Review record: Korean interface catalogue (ko)

## First catalogue (2026-12-23, v0.15, #209)

**Agent translation and agent reviews only; no person has reviewed these strings.** The owner asked for a Korean
interface beside Korean as a study language; a native reader's pass is still wanted.

- **Glossary.** `GLOSSARY.md` was written first (해요체 for sentences, noun labels, the particle rule for arguments,
  one plural category, counters, ‘…’ quotes, a term table modelled on the Japanese one) and extended with the terms
  the drafters had to settle ("Settled while translating").
- **Draft.** The 9,244 web strings were drafted in 18 chunks of about 514 keys by translator agents
  (`general-purpose` subagents acting as Korean software localisers, no person), each with the English, the
  reviewed Japanese as a second view of the meaning and the translator notes. Term clashes between chunks (mnemonic,
  maintenance, reader key, grammar point, natural voice, shared total) were settled in the glossary.
- **Review round 1.** Nine reviewer agents, each a native Seoul Korean teacher and localisation reviewer, read two
  chunks each against the English and the glossary and changed 226 strings (about 2.4 %): glossary terms, ‘…’
  quotes, translationese, a few meaning errors (revoke 폐기 instead of 취소 for access tokens, which clashed with
  Cancel; weekend 주말; syllable counts), -세요 imperatives on labels.
- **Mails** (`server/internal/mail/messages/ko.json`, formal 합니다체) and the **Android** widget and shortcuts
  (`values-ko`) were written by the builder (an agent) after the glossary. **Not reviewed yet.**
- **Known limits.** Arguments never take an alternating particle, so some messages are labels (`덱: {name}`) where
  Korean would rather run a sentence; a person may find better wordings. A few stats fragments that follow a bold
  number in a fixed English word order read tersely (`12 카드 · 2 덱`).
