"""Makes sans.ttf and bold.ttf for the menu from the fonts of the window: only the letters it needs, and digits that all have the same height and width."""
from fontTools.ttLib import TTFont
from fontTools import subset
for w,o in (('500','sans.ttf'),('700','bold.ttf')):
    f=TTFont('../ui/fonts/sans-%s.woff2'%w); f.flavor=None
    g=f['GSUB'].table; maps=[]
    for tag in ('lnum','tnum'):
        i=next(x.Feature.LookupListIndex for x in g.FeatureList.FeatureRecord if x.FeatureTag==tag)
        for k in i:
            for st in g.LookupList.Lookup[k].SubTable: maps.append(getattr(getattr(st,'ExtSubTable',st),'mapping',{}))
    for t in f['cmap'].tables:
        for c in range(0x30,0x3a):
            n=t.cmap.get(c)
            for m in maps: n=m.get(n,n)
            if n: t.cmap[c]=n
    opt=subset.Options(); opt.layout_features=['kern']; opt.hinting=False; opt.name_IDs=[0,1,2,13,14]
    s=subset.Subsetter(opt); s.populate(unicodes=list(range(0x20,0x7f))); s.subset(f); f.save(o); print(o,[f.getBestCmap()[c] for c in (0x30,0x37)])
