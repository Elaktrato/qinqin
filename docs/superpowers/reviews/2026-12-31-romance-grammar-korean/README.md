# Spanish, Portuguese, French and Italian grammar explained in Korean (from 2026-12-31)

How the `<lang>-grammar-ko` packs are made, and the review logs. One writer agent per part under
[BRIEF-writer.md](BRIEF-writer.md), then a fresh reviewer per part and round under [BRIEF-reviewer.md](BRIEF-reviewer.md)
until a round finds nothing blocking.

- `sheet.py` lives in the `tools/` folder of a scratch folder W (`QINQIN_REPO` is the checkout): `make <lang>` writes the sheets a writer reads
  (only the text that changes), `merge <lang> <part>` checks a written part and merges it with the source.
- `register.py <lang>` lists the pack wherever `<lang>-grammar-ja` is listed. By hand: `REVIEW.md`, the wiki's
  Grammar-lessons page, `NEXT.md`.
- `review.py W <lang>` writes a pack's `REVIEW.md` from the logs. `particles.py <lang>` lists the Korean particle after
  every foreign word (MIXED ones first), `fixparticles.py <lang> [--write]` and `fixparen.py W <lang>` correct the known
  ones; read what they would change first, quoted English words are not Italian ones.
- [SOURCE-ISSUES.md](SOURCE-ISSUES.md): mistakes and too sweeping statements found in the English source, **not fixed yet**
  there or in its other translations.

| Pack | State | Logs |
| --- | --- | --- |
| es-grammar-ko | done | [es](es/) |
| pt-grammar-ko | done | [pt](pt/) |
| fr-grammar-ko | done | [fr](fr/) |
| it-grammar-ko | done | [it](it/) |
