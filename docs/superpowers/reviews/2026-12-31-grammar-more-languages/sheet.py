"""sheet.py show <study> <part>              print the source lessons (what a writer reads)
   sheet.py merge <study> <target> <part>     check $GW/out/<study>-grammar-<target>/<part>.txt and write plugins/data/<pack>/authored/<part>.json
   sheet.py parts <study>                     list the parts
The study-language text, ids, gaps, wrong answers and readings always come from the source pack."""
import collections, json, os, re, sys

HERE = os.path.dirname(os.path.abspath(__file__))
DATA = os.path.normpath(os.path.join(HERE, '../../../../plugins/data'))
GW = os.environ.get('GW', '/home/user/gw')
# The pack a writer reads. Same ids, rows and examples as the PACKS entry that twin.json names.
READ = {'de': 'de-grammar-en', 'en': 'en-grammar-de'}
BASE = {'de': 'de-grammar-hr', 'en': 'en-grammar-de'}
SCRIPT = {'ko': '\u3131-\u318e\uac00-\ud7a3', 'ja': '\u3005\u3040-\u30ff\u4e00-\u9fff', 'zh': '\u3400-\u9fff', 'ru': '\u0400-\u04ff\u0301'}
NEED = {'ja': '\u3040-\u30ff\u4e00-\u9fff', 'zh': '\u4e00-\u9fff', 'ko': '\uac00-\ud7a3', 'ru': '\u0400-\u04ff'}
QUOTES = {'fr': '«»', 'it': '«»', 'pt': '«»', 'ru': '«»', 'lt': '„“', 'ms': '“”', 'ja': '「」', 'zh': '“”', 'ko': '‘’'}

def load(p):
    with open(p, encoding='utf-8') as f: return json.load(f)

def parts(study):
    names = [f[:-5] for f in os.listdir(f'{DATA}/{READ.get(study, study + "-grammar")}/authored') if f.endswith('.json') and f not in ('twin.json', 'diagrams.json')]
    order = lambda n: (0 if n.startswith('sounds') else 1, [-ord(n[1]) if n[0] == 'n' else 0], n)
    return sorted(names, key=order)

def short(i): return i.rsplit('-', 1)[-1]

def show(study, part):
    for r in load(f'{DATA}/{READ.get(study, study + "-grammar")}/authored/{part}.json')['rows']:
        l = r['lesson']
        print('\n##', l['id'], '   (row:', r['label'] + ')')
        print('T', l['title']); print('S', l['summary'])
        for x in l.get('pattern', []): print('P', x)
        for x in l['body']: print('B', x)
        for e in l['examples']:
            extra = [f'gap: {e["focus"]}'] if e.get('focus') else []
            if e.get('distractors'): extra.append('wrong: ' + ', '.join(e['distractors']))
            if e.get('contrast'): extra.append('contrast example (shows the other form or a mistake)')
            print('E', short(e['id']), e['text'], '=', e['translation'], *(f' [{x}]' for x in extra))

def typography(target, v):
    if target != 'fr': return v
    v = v.replace("'", '’')
    v = re.sub('«[ \u202f]', '«\u00a0', v)
    v = re.sub('[ \u202f](»|:)', '\u00a0\\1', v)
    v = re.sub('[ \u00a0](;|\\?|!)', '\u202f\\1', v)
    return re.sub(r'(?<=\d) (?=\d{3}(?!\d))', '\u202f', v)

def read_out(path):
    lessons = []
    for n, line in enumerate(open(path, encoding='utf-8').read().split('\n'), 1):
        if not line.strip(): continue
        k, _, v = line.partition(' '); v = v.strip()
        if k == '##': lessons.append({'id': v.split()[0], 'P': [], 'B': [], 'E': {}})
        elif not lessons or k not in ('T', 'S', 'P', 'B', 'E'): sys.exit(f'line {n}: starts with none of ## T S P B E: {line[:60]}')
        elif k == 'E': i, _, t = v.partition(' '); lessons[-1]['E'][i] = t.strip()
        elif k in 'PB': lessons[-1][k].append(v)
        else: lessons[-1][k] = v
    return lessons

def merge(study, target, part):
    pack = f'{study}-grammar-{target}'
    src = load(f'{DATA}/{BASE.get(study, study + "-grammar")}/authored/{part}.json')
    seen = load(f'{DATA}/{READ.get(study, study + "-grammar")}/authored/{part}.json')
    out = read_out(f'{GW}/out/{pack}/{part}.txt')
    errs, warns = [], []
    want = [r['lesson']['id'] for r in src['rows']]
    if [x['id'] for x in out] != want:
        got = [x['id'] for x in out]
        sys.exit(f'lesson ids differ: missing {[i for i in want if i not in got]}, unknown {[i for i in got if i not in want]}, or another order')
    words = lambda t: set(re.findall(r"[^\W\d_]{4,}", t.lower()))
    vocab, gloss = set(), set()
    for r in seen['rows']:
        for e in r['lesson']['examples']: vocab |= words(e['text']); gloss |= words(e['translation'])
    for r, s, x in zip(src['rows'], seen['rows'], out):
        l, q = r['lesson'], s['lesson']; i = l['id']
        def chk(v, at, most, need):
            v = typography(target, v or '')
            if not v: errs.append(f'{at}: empty'); return v
            if len(v) > most: errs.append(f'{at}: {len(v)} characters, at most {most}')
            if re.search(r'[<>[\]*`]', v) and at.split('.')[-1][0] in 'BST': errs.append(f'{at}: none of < > [ ] * ` in this text')
            if '"' in v: errs.append(f'{at}: straight quotes; use {QUOTES[target]}')
            if need and target in NEED and not re.search(f'[{NEED[target]}]', v): errs.append(f'{at}: no text in the target language')
            return v
        T, S = chk(x.get('T'), f'{i}.T', 120, True), chk(x.get('S'), f'{i}.S', 300, True)
        P = [chk(v, f'{i}.P{n}', 120, False) for n, v in enumerate(x['P'], 1)]
        B = [chk(v, f'{i}.B{n}', 2000, True) for n, v in enumerate(x['B'], 1)]
        if len(P) != len(q.get('pattern', [])): errs.append(f'{i}: {len(P)} P lines, source {len(q.get("pattern", []))}')
        if len(B) != len(q['body']): errs.append(f'{i}: {len(B)} B lines, source {len(q["body"])}')
        a = ' '.join([q['title'], q['summary'], *q.get('pattern', []), *q['body']]); b = ' '.join([T, S, *P, *B])
        if study in SCRIPT:
            tok = lambda t: set(re.findall(f'[{SCRIPT[study]}]+', t))
            miss, new = tok(a) - tok(b), tok(b) - tok(a)
            if miss: errs.append(f'{i}: study-language text of the source is missing: {sorted(miss)}')
            if new: warns.append(f'{i}: study-language text the source does not have: {sorted(new)}')
        else:
            miss = {w for w in (words(a) & vocab) - gloss - words(b)}
            if miss: warns.append(f'{i}: words of the source that look like study language and are gone: {sorted(miss)}')
        ids = [short(e['id']) for e in l['examples']]
        if list(x['E']) != ids: errs.append(f'{i}: E ids {list(x["E"])}, source {ids}'); continue
        l['title'], l['summary'], l['body'] = T, S, B
        if P: l['pattern'] = P
        else: l.pop('pattern', None)
        for e in l['examples']: e['translation'] = chk(x['E'][short(e['id'])], f'{i}.E{short(e["id"])}', 500, True)
    for w in warns: print('look at:', w)
    if errs: print('\n'.join(errs[:80])); sys.exit(1)
    d = f'{DATA}/{pack}/authored'; os.makedirs(d, exist_ok=True)
    with open(f'{d}/{part}.json', 'w', encoding='utf-8') as f: f.write(json.dumps(src, ensure_ascii=False, indent='\t') + '\n')
    print('OK', pack, part, len(out), 'lessons')

if __name__ == '__main__':
    cmd, *a = sys.argv[1:]
    {'show': show, 'merge': merge, 'parts': lambda s: print(*parts(s))}[cmd](*a)
