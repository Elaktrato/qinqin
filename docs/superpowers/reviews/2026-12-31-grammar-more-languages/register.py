"""register.py <pack>...   finish packs whose parts are all written and reviewed (run from the repository root):
twin.json, manifest.json, ATTRIBUTION.md, REVIEW.md, LICENSE, the lists in scripts, tests and docs, and the courses' grammarLanguages.
A pack that is listed already gets only its REVIEW.md again. Build the packs after it (scripts/build-grammar-pack.mjs)."""
import glob, json, os, re, shutil, sys
D = os.path.dirname(os.path.relpath(__file__))
STUDY = {'zh': 'Chinese', 'ja': 'Japanese', 'ko': 'Korean', 'de': 'German', 'en': 'English', 'ru': 'Russian', 'es': 'Spanish', 'pt': 'Portuguese', 'fr': 'French', 'it': 'Italian', 'lt': 'Lithuanian', 'ms': 'Malay'}
GLOSS = {**STUDY, 'pt': 'European Portuguese'}
SIB = {'ko': 'es', 'ja': 'es', 'zh': 'es', 'es': 'ko', 'pt': 'ko', 'fr': 'ko', 'it': 'ko', 'de': 'it', 'en': 'it', 'ru': 'it', 'lt': 'it', 'ms': 'it'}
RANGE = {'zh': 'HSK 1–9', 'ja': 'JLPT N5–N1', 'de': '≈ A1–B2', 'en': '≈ A1–B2'}
N = {  # the study language in each explanation language
 'fr': {'ko': 'coréen', 'ja': 'japonais', 'zh': 'chinois'}, 'it': {'ko': 'coreano', 'ja': 'giapponese', 'zh': 'cinese'},
 'pt': {'ko': 'coreano', 'ja': 'japonês', 'zh': 'chinês'},
 'lt': {'ko': 'korėjiečių', 'ja': 'japonų', 'zh': 'kinų', 'de': 'vokiečių', 'en': 'anglų', 'es': 'ispanų', 'fr': 'prancūzų', 'it': 'italų', 'pt': 'portugalų', 'ms': 'malajų'},
 'ms': {'ko': 'Korea', 'ja': 'Jepun', 'zh': 'Cina', 'de': 'Jerman', 'en': 'Inggeris', 'es': 'Sepanyol', 'fr': 'Perancis', 'it': 'Itali', 'pt': 'Portugis', 'ru': 'Rusia', 'lt': 'Lithuania'},
 'ru': {'lt': 'литовск', 'ms': 'малайск'}, 'ja': {'ru': 'ロシア語', 'lt': 'リトアニア語', 'ms': 'マレー語'},
 'ko': {'ru': '러시아어', 'lt': '리투아니아어', 'ms': '말레이어'}, 'zh': {'lt': '立陶宛语'}}
FEM = {'coréen': 'coréenne', 'japonais': 'japonaise', 'chinois': 'chinoise', 'coreano': 'coreana', 'japonês': 'japonesa', 'chinês': 'chinesa'}
RKO = {'fr': 'niveaux 1–4', 'it': 'livelli 1–4', 'pt': 'níveis 1–4', 'lt': '1–4 lygiai', 'ms': 'tahap 1–4'}
VAR = {'lt': {'en': 'britų anglų kalba', 'es': 'Ispanija', 'pt': 'Portugalija'}, 'ms': {'en': 'Inggeris British', 'es': 'Sepanyol', 'pt': 'Portugal'}}
def name(s, t):
    n, r = N[t][s], RANGE.get(s, '≈ A1–B1')
    if s == 'ko': r = RKO[t]
    if s in VAR.get(t, {}): r = f'{VAR[t][s]}, {r}'
    return {'fr': f'Grammaire {FEM.get(n, n)} expliquée en français ({r})', 'it': f'Grammatica {FEM.get(n, n)} spiegata in italiano ({r})',
            'pt': f'Gramática {FEM.get(n, n)} explicada em português ({r})', 'lt': f'{n.capitalize()} kalbos gramatika lietuviškai ({r})',
            'ms': f'Tatabahasa bahasa {n} dalam bahasa Melayu ({r})', 'ru': f'{n.capitalize()}ая грамматика на русском ({r})',
            'ja': f'{n}文法（日本語で解説・{r}）', 'ko': f'{n} 문법 (한국어 설명, {r})', 'zh': f'{n}语法（中文讲解，{r}）'}[t]
def levels(s, t):
    n = N[t][s]
    # first sentences, everyday language, connected speech, nuances, formal language, mastery, sounds, survival basics, daily life, reported speech
    W = {'fr': ['Premières phrases', f'Le {n} au quotidien', 'Parler avec aisance', 'Nuances et style', 'Langue soutenue', 'Maîtrise', 'Sons et orthographe', 'Les bases du quotidien', 'Se débrouiller', 'Nuances et discours rapporté'],
         'it': ['Prime frasi', f'Il {n} di tutti i giorni', 'Parlare con scioltezza', 'Sfumature e stile', 'Lingua formale', 'Padronanza', 'Suoni e ortografia', 'Le basi di ogni giorno', 'Cavarsela', 'Sfumature e discorso indiretto'],
         'pt': ['Primeiras frases', f'O {n} do dia a dia', 'Falar com fluência', 'Nuances e estilo', 'Linguagem formal', 'Mestria', 'Sons e ortografia', 'O essencial do dia a dia', 'Desenrascar-se', 'Nuances e discurso indireto'],
         'lt': ['Pirmieji sakiniai', f'{n.capitalize()} kalba kasdien', 'Rišli kalba', 'Niuansai ir stilius', 'Knyginė kalba', 'Meistriškumas', 'Garsai ir rašyba', 'Kasdienės kalbos pagrindai', 'Kasdienės situacijos', 'Niuansai ir netiesioginė kalba'],
         'ms': ['Ayat pertama', f'Bahasa {n} seharian', 'Bertutur dengan lancar', 'Nuansa dan gaya', 'Bahasa formal', 'Penguasaan', 'Bunyi dan ejaan', 'Asas seharian', 'Situasi seharian', 'Nuansa dan cakap pindah'],
         'ru': ['Первые фразы', f'{n.capitalize()}ий на каждый день', 'Связная речь', '', '', '', 'Звуки и орфография'],
         'ja': ['はじめての文', f'毎日の{n}', 'なめらかに話す', '', '', '', '音とつづり'], 'ko': ['첫 문장', f'매일 쓰는 {n}', '자연스럽게 말하기', '', '', '', '소리와 철자'],
         'zh': ['第一句话', f'日常{n}', '连贯表达', '', '', '', '语音与拼写']}[t]
    L = {'fr': 'Niveau {}', 'it': 'Livello {}', 'pt': 'Nível {}', 'lt': '{} lygis', 'ms': 'Tahap {}', 'ru': 'Уровень {}', 'ja': 'レベル {}', 'ko': '레벨 {}', 'zh': '{} 级'}[t]
    f = lambda k, i: f'{L.format(k)} · {W[i]}'
    if s == 'ko': return {'level-1': f('1', 0), 'level-2': f('2', 1), 'level-3': f('3', 2), 'level-4': f('4', 9)}
    if s == 'ja': return {'n5': f('N5', 0), 'n4': f('N4', 1), 'n3': f('N3', 2), 'n2': f('N2', 3), 'n1': f('N1', 5)}
    if s == 'zh': return {'hsk-1': f('1', 0), 'hsk-2': f('2', 7), 'hsk-3': f('3', 8), 'hsk-4': f('4', 2), 'hsk-5': f('5', 3), 'hsk-6': f('6', 4), 'hsk-7-9': f('7', 5)}
    d = {'a1': f('A1', 0), 'a2': f('A2', 1), 'b1': f('B1', 2)}
    if s in ('de', 'en'): d['b2'] = f('B2', 3)
    return d if s in ('de', 'ru') else {'sounds': W[6], **d}
def rd(p): return open(p, encoding='utf-8').read()
def wr(p, t): open(p, 'w', encoding='utf-8').write(t)
def review(s, t, pack, base):
    sys.path.insert(0, D); parts = sorted(f[:-5] for f in os.listdir(f'plugins/data/{pack}/authored') if f != 'twin.json')
    rows, F, B = [], 0, 0
    for p in parts:
        fx, bl = [], []
        for r in range(1, 9):
            q = f'{D}/logs/{pack}/r{r}/{p}.md'
            if not os.path.exists(q): break
            m = re.search(r'FIXES: *(\d+)\W+BLOCKING: *(\d+)', rd(q)); assert m, q
            fx.append(int(m[1])); bl.append(int(m[2]))
        assert bl and bl[-1] == 0, (pack, p, bl)
        F += sum(fx); B += sum(bl); rows.append(f"| {p} | {len(fx)} | {' → '.join(map(str, fx))} | {' → '.join(map(str, bl))} |")
    T, S = GLOSS[t], STUDY[s]
    wr(f'plugins/data/{pack}/REVIEW.md', f"""# {pack}: review of the {S} grammar lessons explained in {T}

The lessons are the reviewed lessons of `{base}` (see its `REVIEW.md`), written again in {T} for its speakers,
with the same ids and the same {S} examples. **Reviewed by agents acting as {T}-speaking teachers of {S},
not yet by a person** (the manifest notice says so).

## How it was made

1. **Writing.** One agent (Claude) per part wrote the titles, summaries, patterns, explanations and example translations.
   A script merged them with the source. The ids, {S} text, gaps, wrong answers and readings are those of the source.
2. **Review.** A fresh agent per part and round compared every lesson and example with the source. The rounds stopped when
   one found nothing blocking: a wrong rule, a wrong translation, a false claim about {T}, or a translation that makes
   a wrong answer right.

| Part | Rounds | Fixes per round | Blocking per round |
|---|---|---|---|
{chr(10).join(rows)}

{F} fixes in all, {B} of them blocking. No one reviewed the fixes of the last round of a part again. The briefs and the logs
with the mistakes found in the source are in `docs/superpowers/reviews/2026-12-31-grammar-more-languages/`.
""")
def dup(p, sib, new, conv, least):
    out, n, L = [], 0, rd(p).split('\n')
    for l in L:
        if sib + "'" in l or sib + '"' in l or f'`{sib}`' in l:
            k = l if l.rstrip().endswith((',', '|', ')')) else l + ','
            out += [k, conv(l)]; n += 1
        else: out.append(l)
    assert n >= least, (p, sib, n); wr(p, '\n'.join(out))
def after(p, a, b, n=1):
    t = rd(p); assert t.count(a) >= n, (p, a, t.count(a)); wr(p, t.replace(a, a + b))
for pack in sys.argv[1:]:
    s, _, t = pack.split('-'); T, S = GLOSS[t], STUDY[s]; sib = f'{s}-grammar-{SIB[s]}'; O = GLOSS[SIB[s]]
    d, o = f'plugins/data/{pack}', f'plugins/data/{sib}'; M = json.loads(rd(o + '/manifest.json')); base = M['translationOf']
    review(s, t, pack, base)
    sp = T.replace('European ', '')
    def conv(x):
        x = x.replace(sib, pack).replace(O + ' (Spain)', T).replace(f'for {O} speakers', f'for {sp} speakers').replace(f'{O} speakers', f'{sp} speakers')
        if s in ('es',): x = x.replace('Spanish (Spain)', '\0')
        x = re.sub(rf'\b{O}\b', T, x).replace('\0', 'Spanish (Spain)')
        return re.sub(r'in (\w+) rounds', 'in rounds', x)
    x = rd('docs/sources.md').split('\n'); i = [k for k, l in enumerate(x) if l.startswith('|') and f'`{sib}`' in l]
    if i and not any(l.startswith('|') and f'`{pack}`' in l for l in x):
        x.insert(i[-1] + 1, conv(x[i[-1]]).replace(f'(`{SIB[s]}`, Spain)', f'(`{t}`)').replace(f'(`{SIB[s]}`)', f'(`{t}`)')); wr('docs/sources.md', '\n'.join(x))
    if f"'{pack}'" in rd('scripts/check-sources.mjs'): print(pack, 'listed already'); continue
    m = {k: conv(v) if isinstance(v, str) else v for k, v in M.items()}; m.update(id=pack, name=name(s, t), version='1.0', glossLanguage=t, translationOf=base)
    wr(d + '/manifest.json', json.dumps(m, ensure_ascii=False, indent=2) + '\n'); shutil.copy(o + '/LICENSE', d + '/LICENSE')
    tw = json.loads(rd(o + '/authored/twin.json')); lv = levels(s, t); assert set(lv) == set(tw['levels']), (lv, tw['levels'])
    wr(d + '/authored/twin.json', json.dumps({'of': tw['of'], 'heading': conv(tw['heading']), 'source': conv(tw['source']), 'levels': {k: lv[k] for k in tw['levels']}}, ensure_ascii=False, indent='\t') + '\n')
    n = len([1 for f in os.listdir(d + '/authored') if f not in ('twin.json',) for _ in json.loads(rd(f'{d}/authored/{f}'))['rows']])
    wr(d + '/ATTRIBUTION.md', f"""# {S} grammar explained in {T}

Grammar lessons for {S}, with the explanations, the summaries and the translations of the example sentences in {T},
for {sp} speakers who learn {S}. {n} lessons: the lessons of `{base}`, under the same ids, with the same {S}
examples, gaps, wrong answers and readings. The manifest names `{base}` as `translationOf`. A workspace shows one pack
of the group, in its explanation language, and shares the progress (docs/contracts/grammar/explanation.json).

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote each lesson for {sp} speakers from the reviewed
  lessons of `{base}`. Fresh agents that acted as {T}-speaking teachers of {S} reviewed every part in
  rounds (`REVIEW.md`). Nothing was copied or paraphrased from a textbook, a website or a published grammar list.
- **Reviewed by agents, not yet by a person.** The Sources page says so (the manifest notice). Corrections are welcome.
- Licence of the lessons: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.

## How it is built

The source is `authored/<part>.json`, with the same rows as `{base}`, and `authored/twin.json`
(scripts/grammar-twins.mjs). Build `{base}` first, then run `node scripts/build-grammar-pack.mjs --pack {pack} --complete`.
The build refuses a lesson whose {S} differs from the source and writes `lessons.json` and `COVERAGE.md`. Never edit
`lessons.json` by hand. A correction of the {S} goes into `{base}` and every pack that translates it.
""")
    code = lambda l: conv(l).replace(f"gloss: '{SIB[s]}'", f"gloss: '{t}'").replace('{"%s"' % SIB[s], '{"%s"' % t).replace(', "Spain"', '')
    dup('scripts/check-sources.mjs', sib, pack, code, 2)
    dup('server/cmd/qinqin/seed_notice_test.go', sib, pack, code, 1); dup('server/internal/grammar/translation_test.go', sib, pack, code, 1)
    after('server/cmd/qinqin/autoseed_grammar_test.go', f'"{sib}"', f', "{pack}"')
    b = 'server/internal/grammar/bundled_test.go'
    if s == 'ko': after(b, '"ko-grammar-zh", "ko-grammar-es"', f', "{pack}"'); after(b, '\tcheckSameExamples(t, "ko-grammar", "ko-grammar-es")', f'\n\tcheckSameExamples(t, "ko-grammar", "{pack}")')
    if s in ('zh', 'ja'): after(b, f'"{s}-grammar-ko", "{sib}"', f', "{pack}"')
    after('LICENSING.md', f'`{sib}`', f', `{pack}`')
    q = 'docs/wiki/Data-and-licences.md'
    L = rd(q).split('\n'); i = [k for k, l in enumerate(L) if l.startswith('|') and f'(`{sib}`)' in l]; assert len(i) == 1, i
    L.insert(i[0] + 1, f'| {m["name"]} (`{pack}`) | The lessons and {S} examples of `{base}` explained in {T}, for {sp} speakers; reviewed by agents acting as {T}-speaking teachers of {S}, not yet by a person | CC BY-SA 4.0 |')
    wr(q, '\n'.join(L))
    q = 'plugins/data/README.md'; L = rd(q).split('\n'); i = [k for k, l in enumerate(L) if l.startswith(f'| `{sib}` |')]
    if i: L.insert(i[0] + 1, f'| `{pack}` | grammar | {s} | The lessons of `{base}` explained in {T} (`translationOf`), built by `--pack {pack}`; written by an AI model and reviewed by agents acting as {T}-speaking teachers of {S}, not yet by a person (`REVIEW.md`) |'); wr(q, '\n'.join(L))
    hit = 0
    for p in sorted(glob.glob(f'plugins/data/{s}-*/course.json')):
        x = rd(p); y = re.sub(rf'^(\s*)"{SIB[s]}": "{sib}"(,?)$', lambda k: f'{k[1]}"{SIB[s]}": "{sib}",\n{k[1]}"{t}": "{pack}"{k[2]}', x, flags=re.M)
        if y == x: print('  no grammarLanguages line:', p); continue
        json.loads(y); wr(p, y); hit += 1
    print(pack, 'registered,', n, 'lessons,', hit, 'courses')
# One paragraph of docs/sources.md and one sentence of the wiki name every pack of this batch.
packs = sorted(os.path.basename(os.path.dirname(p)) for p in glob.glob('plugins/data/*-grammar-*/REVIEW.md') if '2026-12-31-grammar-more-languages/' in rd(p))
if packs:
    H = '- **Grammar in more languages (2026-12-31)**'
    para = f"""{H} ({', '.join(f'`{p}`' for p in packs)}; type `grammar`; bundled): the lessons
  and examples of the first grammar pack of each language, explained in one more language (`translationOf`; each pack in
  `plugins/data/<id>` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). **Written by an AI model and reviewed in rounds by agents
  acting as teachers who speak the explanation language, not yet by a person.** CC BY-SA 4.0, credit "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin."""
    q = 'docs/sources.md'; x = rd(q)
    if H in x: x = re.sub(re.escape(H) + r'.*?(?=\n- \*\*|\n\n)', lambda _: para, x, count=1, flags=re.S)
    else:
        a = '- **Spanish, European Portuguese, French and Italian grammar in more languages**'; assert x.count(a) == 1; x = x.replace(a, para + '\n' + a)
    wr(q, x)
    q = 'docs/wiki/Grammar-lessons.md'; x = rd(q); a = '- **Japanese grammar points (OpenJLPT)**'; assert x.count(a) == 1
    H = '- **And in these languages**'; x = re.sub(re.escape(H) + r'.*\n', '', x)
    by = {}
    for p in packs: by.setdefault(p.split('-')[0], []).append(f"{GLOSS[p.split('-')[2]]} (`{p}`)")
    wr(q, x.replace(a, f"{H} (twin packs too): " + '; '.join(f"{STUDY[k]} in {', '.join(v)}" for k, v in by.items()) + '. An AI model wrote them, and AI agents that acted as teachers who speak the explanation language reviewed them in rounds, not yet a person (CC BY-SA 4.0).\n' + a))
