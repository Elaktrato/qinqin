# lists every Latin word directly followed by a Korean particle, with counts per part, to check by ear
import json,sys,re,os,collections
W=os.path.dirname(os.path.dirname(os.path.abspath(__file__))); lang=sys.argv[1]
P='은|는|이|가|을|를|과|와|으로|로|이나|나|이라고|라고|이에요|예요|이고|이라는|라는|이든|든|이며|며|이란|란|아|야'
R=re.compile(r"([A-Za-zÀ-ÿœŒ'’\-]+)(\)?)("+P+r")(?![가-힣])")
C=collections.defaultdict(lambda: collections.defaultdict(collections.Counter))
def walk(o):
    if isinstance(o,dict):
        for v in o.values(): yield from walk(v)
    elif isinstance(o,list):
        for v in o: yield from walk(v)
    elif isinstance(o,str): yield o
for f in sorted(os.listdir(f'{W}/out/{lang}')):
    for s in walk(json.load(open(f'{W}/out/{lang}/{f}'))):
        for m in R.finditer(s): C[m[1].lower()][m[3]][f[:-5]]+=1
V={'는','가','를','와','나','라고','예요','라는','든','며','란'}; K={'은','이','을','과','으로','이나','이라고','이에요','이고','이라는','이든','이며','이란'}
for w in sorted(C):
    v=[p for p in C[w] if p in V]; k=[p for p in C[w] if p in K]
    tag='MIXED' if v and k else ('V' if v else ('C' if k else '-'))
    print(tag,w,' '.join(f"{p}({','.join(f'{a}:{n}' for a,n in C[w][p].items())})" if tag=='MIXED' else p for p in C[w]),sep='\t')
