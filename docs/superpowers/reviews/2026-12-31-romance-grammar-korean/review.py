# review.py <W> <lang>: writes REVIEW.md of <lang>-grammar-ko from the review logs (run from the repo root)
import sys,re,os
W,lang=sys.argv[1:3]
NAME={'pt':('European Portuguese','Portuguese'),'fr':('French','French'),'it':('Italian','Italian')}[lang]
PARTS=['sounds','a1-part-a','a1-part-b','a2-part-a','a2-part-b','b1-part-a','b1-part-b']
rows=[];F=B=0;multi=0
for p in PARTS:
    fx=[];bl=[]
    for r in range(1,9):
        q=f'{W}/logs/{lang}/r{r}/{p}.md'
        if not os.path.exists(q): break
        m=re.match(r'FIXES: (\d+) BLOCKING: (\d+)',open(q).readline()); fx.append(int(m[1])); bl.append(int(m[2]))
    assert bl and bl[-1]==0,(p,bl)
    F+=sum(fx);B+=sum(bl); multi+=len(fx)>1
    rows.append(f"| {p} | {len(fx)} | {' → '.join(map(str,fx))} | {' → '.join(map(str,bl))} |")
open(f'plugins/data/{lang}-grammar-ko/REVIEW.md','w').write(f"""# {lang}-grammar-ko: review of the {NAME[0]} grammar lessons explained in Korean

The lessons are the reviewed lessons of `{lang}-grammar` (see its `REVIEW.md`), written again in Korean for Korean speakers,
with the same ids and the same {NAME[1]} examples. **Reviewed by agents acting as Korean-speaking teachers of
{NAME[0]}, not yet by a person** (the manifest notice says so).

## How it was made

1. **Writing.** Seven agents (Claude) acting as Korean-speaking teachers of {NAME[0]} wrote one part each from the
   English-explained source: only the label, title, summary, pattern, body and translations; a script merged them with the
   source, so ids, {NAME[1]} text, gaps, wrong answers and readings are the source's.
2. **Review.** Fresh agents acting as strict Korean-speaking teachers of {NAME[0]} read every lesson and example against
   the source, until a round found nothing blocking: a wrong rule, a wrong translation, a false claim about Korean, or a
   translation that makes a wrong answer right.
3. **Particles.** A script listed the Korean particle after every {NAME[1]} word, and the ones that did not fit the word's
   last sound were corrected.

| Part | Rounds | Fixes per round | Blocking per round |
|---|---|---|---|
{chr(10).join(rows)}

{F} fixes in all, {B} of them blocking. The fixes of a part's last round, and the particle corrections, were not reviewed
again. Where a statement of the English source was too sweeping, the Korean is mostly narrower than `{lang}-grammar`.

The briefs, the logs and the list of source issues are in
`docs/superpowers/reviews/2026-12-31-romance-grammar-korean/`.
""")
print(lang,F,B,multi)
