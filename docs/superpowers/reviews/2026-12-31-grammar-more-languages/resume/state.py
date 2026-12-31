import re,os,json,sys,glob
src=open('/home/user/gw/packs.js').read()
P=dict(re.findall(r"^  (\w\w): '([^']+)',",src,re.M)); REST=re.search(r"REST = '([^']+)'",src)[1]
packs=[(s,t) for s in('ko','ja','zh') for t in('fr','it','pt','lt','ms')]+[(s,t) for t in('ms','lt') for s in('de','es','fr','it','pt','en')]+[x.split('-') for x in 'ms-lt lt-ms ru-ja ru-ko ru-ms lt-ru ms-ru lt-ja lt-ko lt-zh ms-ja ms-ko'.split()]
R='docs/superpowers/reviews/2026-12-31-grammar-more-languages'
out=[];tot=[0]*4
for s,t in packs:
  pk=f'{s}-grammar-{t}';c=dict(done=[],half=[],new=[],none=[])
  for p in P.get(s,REST).split():
    a=os.path.exists(f'plugins/data/{pk}/authored/{p}.json');d=os.path.exists(f'/home/user/gw/out/{pk}/{p}.txt')
    b=[]
    for r in range(1,9):
      q=f'{R}/logs/{pk}/r{r}/{p}.md'
      if not os.path.exists(q):break
      b.append(int(re.search(r'BLOCKING: *(\d+)',open(q).read())[1]))
    k='none' if not a else 'new' if not b else 'done' if b[-1]==0 else 'half'
    c[k].append(p+('(draft)' if d and not a else '')+(f'[{b}]' if k=='half' else ''))
    out.append(dict(study=s,target=t,part=p,state=k,round=len(b)+1))
  n=[len(c[k]) for k in('done','half','new','none')];tot=[x+y for x,y in zip(tot,n)]
  print(pk,n,'none:',c['none'] if c['none'] else '')
print(len(packs),tot);json.dump(out,open('/home/user/gw/state.json','w'))
