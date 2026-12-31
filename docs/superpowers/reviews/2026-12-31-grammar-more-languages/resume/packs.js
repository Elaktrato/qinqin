export const meta = {
  name: 'grammar-packs',
  description: 'Write grammar packs in more explanation languages and review each part until nothing blocking is left',
  phases: [{ title: 'Write' }, { title: 'Review' }],
}
const DIR = '/home/user/qinqin/docs/superpowers/reviews/2026-12-31-grammar-more-languages'
const NAME = { zh: 'Chinese', ja: 'Japanese', ko: 'Korean', de: 'German', en: 'English (British)', ru: 'Russian', es: 'Spanish (Spain)', fr: 'French (France)', it: 'Italian', pt: 'European Portuguese', lt: 'Lithuanian', ms: 'Malay (Malaysia)' }
const PARTS = {
  ko: 'level-1-part-a level-1-part-b level-2-part-a level-2-part-b level-3-part-a level-3-part-b level-4-part-a level-4-part-b',
  ja: 'n5-part-a n5-part-b n4-part-a n4-part-b n3-part-a n3-part-b n2-part-a n2-part-b n1-part-a n1-part-b',
  zh: 'hsk-1 hsk-2 hsk-3-part-a hsk-3-part-b hsk-4-part-a hsk-4-part-b hsk-5-part-a hsk-5-part-b hsk-6 hsk-7-9-part-a hsk-7-9-part-b',
  ru: 'a1-part-a a1-part-b a2-part-a a2-part-b b1-part-a b1-part-b',
  de: 'a1-part-a a1-part-b a2-part-a a2-part-b b1-part-a b1-part-b b2-part-a b2-part-b',
  en: 'sounds a1-part-a a1-part-b a1-part-c a2-part-a a2-part-b a2-part-c b1-part-a b1-part-b b1-part-c b2-part-a b2-part-b',
}
const REST = 'sounds a1-part-a a1-part-b a2-part-a a2-part-b b1-part-a b1-part-b'
const WROTE = { type: 'object', properties: { ok: { type: 'boolean', description: 'the merge printed OK' }, lessons: { type: 'integer' }, sourceIssues: { type: 'array', items: { type: 'string' } } }, required: ['ok', 'lessons', 'sourceIssues'] }
const REVIEWED = { type: 'object', properties: { ok: { type: 'boolean', description: 'the merge printed OK and the log is written' }, fixes: { type: 'integer' }, blocking: { type: 'integer' }, sourceIssues: { type: 'array', items: { type: 'string' } } }, required: ['ok', 'fixes', 'blocking', 'sourceIssues'] }

const items = []
for (const { study, target, written = [] } of args.packs)
  for (const part of (PARTS[study] || REST).split(' ')) items.push({ study, target, part, pack: `${study}-grammar-${target}`, written: written.includes(part) })

const head = i => `STUDY language: ${NAME[i.study]} (${i.study}). TARGET language: ${NAME[i.target]} (${i.target}). Pack: ${i.pack}. Part: ${i.part}. DIR = ${DIR}. GW = /home/user/gw.`
const results = await pipeline(
  items,
  async (_, i) => {
    if (i.written) return { ok: true, sourceIssues: [] }
    return agent(`Write one part of a grammar pack. ${head(i)}\nRead ${DIR}/BRIEF-writer.md and do what it says.`, { label: `write:${i.pack}:${i.part}`, phase: 'Write', schema: WROTE })
  },
  async (w, i) => {
    if (!w || !w.ok) return { pack: i.pack, part: i.part, state: 'not written' }
    const rounds = [], issues = [...w.sourceIssues]
    for (let r = 1; r <= 5; r++) {
      const v = await agent(`Review one part of a grammar pack, round ${r}. ${head(i)}\nRead ${DIR}/BRIEF-reviewer.md and do what it says.`, { label: `review${r}:${i.pack}:${i.part}`, phase: 'Review', schema: REVIEWED })
      if (!v || !v.ok) return { pack: i.pack, part: i.part, state: `review ${r} failed`, rounds, issues }
      rounds.push([v.fixes, v.blocking]); issues.push(...v.sourceIssues)
      if (v.blocking === 0) return { pack: i.pack, part: i.part, state: 'done', rounds, issues }
    }
    log(`${i.pack} ${i.part}: still blocking errors after 5 rounds`)
    return { pack: i.pack, part: i.part, state: 'not converged', rounds, issues }
  }
)
return results.map((r, n) => r || { pack: items[n].pack, part: items[n].part, state: 'failed' })
