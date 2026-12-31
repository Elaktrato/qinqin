"""sheet.py make <lang>            write src/<lang>/<part>.json (what a writer reads)
   sheet.py merge <lang> <part>     check out/<lang>/<part>.json and write plugins/data/<lang>-grammar-ko/authored/<part>.json"""
import json,sys,os,re
W=os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
R=os.path.join(os.environ['QINQIN_REPO'],'plugins/data')
PARTS=['sounds','a1-part-a','a1-part-b','a2-part-a','a2-part-b','b1-part-a','b1-part-b']
def load(p): return json.load(open(p,encoding='utf-8'))
def dump(o,p):
    os.makedirs(os.path.dirname(p),exist_ok=True); open(p,'w',encoding='utf-8').write(json.dumps(o,ensure_ascii=False,indent='\t')+'\n')
cmd,lang=sys.argv[1:3]
if cmd=='make':
    for part in PARTS:
        s=load(f'{R}/{lang}-grammar/authored/{part}.json'); out=[]
        for r in s['rows']:
            l=r['lesson']; ex=[]
            for e in l['examples']:
                x={k:e[k] for k in ('id','text','reading','focus','distractors','contrast','translation') if k in e and e[k] not in (None,False,[])}
                ex.append(x)
            out.append({'id':l['id'],'label':r['label'],**{k:l[k] for k in ('title','summary','pattern','body') if k in l},'examples':ex})
        dump({'lessons':out},f'{W}/src/{lang}/{part}.json'); print(part,len(out),sum(len(x['examples']) for x in out))
else:
    part=sys.argv[3]; s=load(f'{R}/{lang}-grammar/authored/{part}.json'); t=load(f'{W}/out/{lang}/{part}.json')['lessons']; errs=[]
    HAN=re.compile('[가-힣]')
    def chk(v,at,need=True):
        if not isinstance(v,str) or not v.strip(): errs.append(f'{at}: empty'); return
        if v!=v.strip(): errs.append(f'{at}: outer spaces')
        if need and not HAN.search(v): errs.append(f'{at}: no Korean')
        if '.body[' in at and re.search(r'[<>[\]*`]',v): errs.append(f'{at}: the build forbids < > [ ] * ` in body text (write a sound as ㄱ 소리, not in brackets)')
        m=next((n for k,n in (('.title',120),('.summary',300),('.pattern[',120),('.body[',2000)) if k in at),500)
        if len(v)>m: errs.append(f'{at}: {len(v)} characters, at most {m}')
    if [x['id'] for x in t]!=[r['lesson']['id'] for r in s['rows']]: sys.exit('lesson ids or order differ from the source')
    for r,x in zip(s['rows'],t):
        l=r['lesson']; i=l['id']
        chk(x['label'],f'{i}.label'); r['label']=x['label']
        for k in ('title','summary'): chk(x[k],f'{i}.{k}'); l[k]=x[k]
        for k in ('pattern','body'):
            if k not in l: continue
            if len(x[k])!=len(l[k]): errs.append(f'{i}.{k}: {len(x[k])} items, source {len(l[k])}')
            for n,v in enumerate(x[k]): chk(v,f'{i}.{k}[{n}]',k=='body')
            l[k]=x[k]
        if [e['id'] for e in x['examples']]!=[e['id'] for e in l['examples']]: errs.append(f'{i}: example ids differ'); continue
        for e,y in zip(l['examples'],x['examples']): chk(y['translation'],f"{e['id']}"); e['translation']=y['translation']
    if errs: print('\n'.join(errs[:60])); sys.exit(1)
    dump(s,f'{R}/{lang}-grammar-ko/authored/{part}.json'); print('OK',part,len(t),'lessons')
