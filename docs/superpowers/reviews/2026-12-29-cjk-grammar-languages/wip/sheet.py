#!/usr/bin/env python3
"""extract: write translation sheets for a source grammar pack.
   python3 sheet.py extract <src-pack-dir> <out-dir>
merge: build a twin pack's authored fragments from source + translated sheets.
   python3 sheet.py merge <src-pack-dir> <sheets-dir> <dst-pack-dir>
A sheet: {"fragment": name, "lessons": [{id,title,summary,pattern,body,words?,examples:[{id,text,reading?,focus,translation}]}]}
A translated sheet: {"lessons": [{id,title,summary,pattern,body,examples:[{id,translation}]}]}"""
import json, sys, os, glob, re

def frags(src):
    return sorted(f for f in glob.glob(os.path.join(src, 'authored', '*.json')) if not f.endswith('diagrams.json'))

def extract(src, out):
    os.makedirs(out, exist_ok=True)
    for f in frags(src):
        d = json.load(open(f))
        name = os.path.basename(f)[:-5]
        ls = []
        for r in d['rows']:
            l = r['lesson']
            s = {'id': l['id'], 'row_label': r['label'], 'title': l['title'], 'summary': l['summary'],
                 'pattern': l['pattern'], 'body': l['body']}
            ex = []
            for e in l['examples']:
                x = {'id': e['id'], 'text': e['text']}
                if 'reading' in e: x['reading'] = e['reading']
                x['focus'] = e['focus']
                x['translation'] = e['translation']
                ex.append(x)
            s['examples'] = ex
            ls.append(s)
        json.dump({'fragment': name, 'lessons': ls}, open(os.path.join(out, name + '.json'), 'w'), ensure_ascii=False, indent=1)
        print(name, len(ls))

def check_sheet(srcfrag, sheet):
    """Problems of a translated sheet against its source fragment."""
    errs = []
    d = json.load(open(srcfrag))
    by = {l['id']: l for l in sheet.get('lessons', [])}
    ids = [r['lesson']['id'] for r in d['rows']]
    if set(by) != set(ids):
        errs.append(f'lesson ids differ: missing {sorted(set(ids)-set(by))}, extra {sorted(set(by)-set(ids))}')
    for r in d['rows']:
        l = r['lesson']; t = by.get(l['id'])
        if not t: continue
        for k in ('title', 'summary'):
            if not isinstance(t.get(k), str) or not t[k].strip(): errs.append(f"{l['id']}.{k}: empty")
        for k in ('pattern', 'body'):
            v = t.get(k)
            if not isinstance(v, list) or not v or not all(isinstance(x, str) and x.strip() for x in v):
                errs.append(f"{l['id']}.{k}: want a list of non-empty strings")
            elif len(v) > (3 if k == 'pattern' else 4):
                errs.append(f"{l['id']}.{k}: {len(v)} items, at most {3 if k == 'pattern' else 4}")
        for x in [t.get('title',''), t.get('summary','')] + list(t.get('body') or []) + list(t.get('pattern') or []):
            if isinstance(x, str) and re.search(r'<[a-zA-Z/][^>]*>|\*\*|__|`|^#|\[[^\]]*\]\(', x):
                errs.append(f"{l['id']}: HTML or Markdown in {x[:40]!r}")
        te = {e.get('id'): e for e in t.get('examples', [])}
        for e in l['examples']:
            x = te.get(e['id'])
            if not x or not isinstance(x.get('translation'), str) or not x['translation'].strip():
                errs.append(f"{l['id']}: example {e['id']} has no translation")
        if set(te) - {e['id'] for e in l['examples']}:
            errs.append(f"{l['id']}: unknown examples {sorted(set(te) - {e['id'] for e in l['examples']})}")
    return errs

def merge(src, sheets, dst):
    os.makedirs(os.path.join(dst, 'authored'), exist_ok=True)
    bad = 0
    for f in frags(src):
        name = os.path.basename(f)[:-5]
        p = os.path.join(sheets, name + '.json')
        if not os.path.exists(p):
            print('MISSING', name); bad += 1; continue
        sheet = json.load(open(p))
        errs = check_sheet(f, sheet)
        if errs:
            print(name, 'ERRORS'); [print('  ', e) for e in errs[:30]]; bad += 1; continue
        by = {l['id']: l for l in sheet['lessons']}
        d = json.load(open(f))
        for r in d['rows']:
            l = r['lesson']; t = by[l['id']]
            for k in ('title', 'summary', 'pattern', 'body'):
                l[k] = t[k]
            te = {e['id']: e for e in t['examples']}
            for e in l['examples']:
                e['translation'] = te[e['id']]['translation']
        out = os.path.join(dst, 'authored', name + '.json')
        txt = json.dumps(d, ensure_ascii=False, indent=1) + '\n'
        open(out, 'w').write(txt)
    dg = os.path.join(src, 'authored', 'diagrams.json')
    if os.path.exists(dg):
        open(os.path.join(dst, 'authored', 'diagrams.json'), 'w').write(open(dg).read())
    print('merged' if not bad else f'{bad} fragments not merged')
    return bad

if __name__ == '__main__':
    cmd = sys.argv[1]
    if cmd == 'extract': extract(sys.argv[2], sys.argv[3])
    elif cmd == 'check':
        src, sheets = sys.argv[2], sys.argv[3]
        tot = 0
        only = sys.argv[4] if len(sys.argv) > 4 else None
        for f in frags(src):
            name = os.path.basename(f)[:-5]; p = os.path.join(sheets, name + '.json')
            if only and name != only: continue
            if not os.path.exists(p): print(name, 'missing'); continue
            try: e = check_sheet(f, json.load(open(p)))
            except Exception as ex: e = [f'unreadable: {ex}']
            print(name, 'OK' if not e else e[:5]); tot += len(e)
        sys.exit(1 if tot else 0)
    elif cmd == 'merge': sys.exit(1 if merge(sys.argv[2], sys.argv[3], sys.argv[4]) else 0)
