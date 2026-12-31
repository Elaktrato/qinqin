"""register.py <lang>: list <lang>-grammar-ko everywhere <lang>-grammar-ja is listed (run from the repo root)."""
import sys,re,json,shutil,glob
lang=sys.argv[1]; J,K=f'{lang}-grammar-ja',f'{lang}-grammar-ko'
NAME={'es':'스페인어 문법 (한국어 설명, 스페인, ≈ A1–B1)','pt':'유럽 포르투갈어 문법 (한국어 설명, ≈ A1–B1)','fr':'프랑스어 문법 (한국어 설명, ≈ A1–B1)','it':'이탈리아어 문법 (한국어 설명, ≈ A1–B1)'}[lang]
R=lambda p:open(p,encoding='utf-8').read()
def Wr(p,t): open(p,'w',encoding='utf-8').write(t)
ko=lambda s:s.replace(J,K).replace('Japanese','Korean').replace('(`ja`)','(`ko`)').replace("gloss: 'ja'","gloss: 'ko'").replace('{"ja"','{"ko"')
def dup(p,least=1,skip=lambda l:False):
    out=[];n=0
    for l in R(p).split('\n'):
        out.append(l)
        if J in l and not skip(l): out.append(ko(l)); n+=1
    assert n>=least,(p,n); Wr(p,'\n'.join(out)); print(p,'+',n)
def ins(p,a,b,n=None):
    t=R(p); c=t.count(a); assert c==(n or c) and c,(p,a,c); Wr(p,t.replace(a,b)); print(p,'~',c)
m=json.load(open('plugins/data/%s/manifest.json'%J)); ja_name=m['name']
d=f'plugins/data/{K}'
m={k:(ko(v) if isinstance(v,str) else v) for k,v in m.items()}; m['name']=NAME; m['glossLanguage']='ko'
Wr(d+'/manifest.json',json.dumps(m,ensure_ascii=False,indent=2)+'\n'); shutil.copy(f'plugins/data/{J}/LICENSE',d+'/LICENSE')
t=ko(R(f'plugins/data/{J}/ATTRIBUTION.md')); a='make no\ncomparisons with English or German'; print('attribution phrase',t.count(a))
t=t.replace(a,'make no\ncomparisons with German (English comes in only to warn of a mistake that comes from it)')
t=re.sub(r'until a\n(\s*)round found no error',r'until a\n\1round found no blocking error',t); Wr(d+'/ATTRIBUTION.md',t)
dup('scripts/check-sources.mjs',2); dup('server/cmd/qinqin/seed_notice_test.go'); dup('server/internal/grammar/translation_test.go')
ins('server/cmd/qinqin/autoseed_grammar_test.go',f'"{J}"',f'"{J}", "{K}"',1)
ins('LICENSING.md',f'`{J}`',f'`{J}`, `{K}`')
dup('docs/wiki/Data-and-licences.md'); ins('docs/wiki/Data-and-licences.md',f'| {ja_name} (`{K}`)',f'| {NAME} (`{K}`)',1)
dup('docs/sources.md',1,lambda l:l.startswith('- **')); 
t=R('docs/sources.md').split('\n'); i=[n for n,l in enumerate(t) if l.startswith('- **') and J in l]; assert len(i)==1
t[i[0]]=t[i[0]].replace(f'`{J}`',f'`{J}`, `{K}`'); t[i[0]+2]=t[i[0]+2].replace('Chinese, Japanese)','Chinese, Japanese, Korean)'); Wr('docs/sources.md','\n'.join(t))
for p in glob.glob(f'plugins/data/{lang}-*/course.json'):
    t=R(p)
    if J not in t: print('no grammarLanguages',p); continue
    t2=re.sub(rf'^(\s*)"ja": "{J}",$',rf'\g<0>\n\1"ko": "{K}",',t,flags=re.M); assert t2!=t,p; Wr(p,t2); json.loads(t2)
    q=p.replace('course.json','manifest.json'); s=R(q); v=re.search(r'"version": "(\d+)\.(\d+)"',s); n=f'"version": "{v[1]}.{int(v[2])+1}"'; Wr(q,s.replace(v[0],n)); print(q,v[0],'→',n)
t=R('scripts/check-sources.test.mjs'); Wr('scripts/check-sources.test.mjs',t.replace("'ru', 'zh', 'ja'].includes(p.gloss)","'ru', 'zh', 'ja', 'ko'].includes(p.gloss)"))
