# fixparticles.py <lang> [--write]: corrects the Korean particle directly after a foreign word whose last sound is known
import json,sys,re,os
W=os.path.dirname(os.path.dirname(os.path.abspath(__file__))); lang=sys.argv[1]; write='--write' in sys.argv
TOV={'은':'는','이':'가','을':'를','과':'와','으로':'로','이나':'나','이라고':'라고','이에요':'예요','이라는':'라는','이든':'든','이며':'며','이란':'란'}
TOC={v:k for k,v in TOV.items()}
P='|'.join(sorted(set(TOV)|set(TOC),key=len,reverse=True))
R=re.compile(r"(?<![A-Za-zÀ-ÿœ'’\-])([A-Za-zÀ-ÿœ'’\-]+)("+P+r")(?![가-힣])")
VOW={'fr':set("gentil vieil fille veste vêtement".split())-{'vêtement'},'pt':set("quais conjuntivo se trar- darei dei sei cá venhas ano lhes português obrigado presente que as".split()),'it':set()}[lang]
CON={'fr':set("il ils elle elles lesquelles laquelle quelle quelles médecin vingt cent".split()),'pt':set("abrem vem podem devem estão vão são não conhecem conseguem sabem têm vêm em sem bem tem eram foram".split()),'it':set("un il per con non qual buon".split())-{'per'}}[lang]
SKIP={'it':{'rome','come','telephone'}}.get(lang,set())   # English words quoted in the Italian pack
def end(w):
    w=w.lower().replace('’',"'")
    if w in SKIP: return None
    if w in CON: return 'C'
    if w in VOW: return 'V'
    if lang=='it' and len(w)>1 and re.search(r"[aeiouàèéìòù]$",w): return 'V'
n=0
def fix(s,where):
    def r(m):
        global n
        e=end(m[1]); p=m[2]; q=TOV.get(p) if e=='V' else TOC.get(p) if e=='C' else None
        if not q: return m[0]
        n+=1; print(where, s[max(0,m.start()-12):m.end()+8].replace('\n',' '),'=>',m[1]+q,sep=' | '); return m[1]+q
    return R.sub(r,s)
def walk(o,wh):
    if isinstance(o,dict): return {k:walk(v,wh) for k,v in o.items()}
    if isinstance(o,list): return [walk(v,wh) for v in o]
    return fix(o,wh) if isinstance(o,str) else o
for f in sorted(os.listdir(f'{W}/out/{lang}')):
    p=f'{W}/out/{lang}/{f}'; raw=open(p).read(); d=json.loads(raw); e=walk(d,f[:-5])
    if write and e!=d: open(p,'w').write(json.dumps(e,ensure_ascii=False,indent=1 if raw.startswith('{\n ') else None)+'\n')
print(n)
