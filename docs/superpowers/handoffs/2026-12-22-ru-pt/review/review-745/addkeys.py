import json,sys,collections
# usage: addkeys.py keys.json  ; keys.json: {"key": {"en":..,"de":..,"ja":..,"note":..}}
base='/home/user/qinqin/.claude/worktrees/745/apps/web/src/lib/i18n/messages/'
keys=json.load(open(sys.argv[1]))
for k,v in keys.items():
    area=k.split('.')[0]
    for lang,field in [('en','en'),('de','de'),('ja','ja'),('notes','note')]:
        p=f'{base}{lang}/{area}.json'
        d=json.load(open(p),object_pairs_hook=collections.OrderedDict)
        d[k]=v[field]
        d=collections.OrderedDict(sorted(d.items()))
        with open(p,'w') as f:
            f.write(json.dumps(d,ensure_ascii=False,indent='\t')+'\n')
print('ok',len(keys))
