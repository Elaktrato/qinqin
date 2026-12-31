import sys,re,os,json
W,lang=sys.argv[1:3]
TOV={'은':'는','이':'가','을':'를','과':'와','이라고':'라고','이에요':'예요'}; TOC={v:k for k,v in TOV.items()}
S={'fr':({"t'appelles","elles","parle","viennes","vingt","prochaine","pommes","simple"},{"part","travail"}),'pt':({"são","órfão"},set())}[lang]
R=re.compile(r"(?<![A-Za-zÀ-ÿœ'’\-])([A-Za-zÀ-ÿœ'’\-]+)(\s?[?!.]?\([^()]*\))(이라고|라고|이에요|예요|은|는|이|가|을|를|과|와)(?![가-힣])")
for f in sorted(os.listdir(f'{W}/out/{lang}')):
    p=f'{W}/out/{lang}/{f}'; t=open(p).read()
    def r(m):
        w=m[1].lower().replace('’',"'"); q=TOC.get(m[3]) if w in S[0] else TOV.get(m[3]) if w in S[1] else None
        if not q: return m[0]
        print(f[:-5],m[0],'→',q); return m[1]+m[2]+q
    u=R.sub(r,t); json.loads(u)
    if u!=t: open(p,'w').write(u)
