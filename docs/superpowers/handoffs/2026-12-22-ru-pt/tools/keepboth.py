import sys,re
for f in sys.argv[1:]:
    s=open(f).read()
    s=re.sub(r'^<<<<<<< [^\n]*\n(.*?)^=======\n(.*?)^>>>>>>> [^\n]*\n', lambda m: m.group(1)+'\n'+m.group(2) if not m.group(1).endswith('\n\n') else m.group(1)+m.group(2), s, flags=re.S|re.M)
    open(f,'w').write(s)
