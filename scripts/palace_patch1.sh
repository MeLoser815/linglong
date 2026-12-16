cd /workspace/commission-site/frontend/src && python3 - <<'PY'
def sub(path, pairs):
    s=open(path,encoding='utf8').read()
    for a,b in pairs:
        if a not in s: print("MISSING", path, a[:60])
        s=s.replace(a,b)
    open(path,'w',encoding='utf8').write(s)

sub('components/ui/Card.vue',[
 ("'soft-card rounded-2xl p-5 transition-[transform,box-shadow,border-color] duration-300 ease-out',",
  "'soft-card gf-corners rounded-[5px] p-5 transition-[transform,box-shadow,border-color] duration-300 ease-out',"),
 ("'hover:-translate-y-0.5 hover:shadow-[0_14px_36px_rgba(28,36,52,0.08)] hover:border-black/10',",
  "'hover:-translate-y-0.5 hover:shadow-[0_16px_36px_rgba(61,85,99,0.09)] hover:border-[rgba(154,123,60,0.42)]',"),
])
sub('components/ui/Button.vue',[
 ("'inline-flex items-center justify-center gap-2 rounded-xl font-medium',",
  "'inline-flex items-center justify-center gap-2 rounded-[4px] font-medium tracking-[0.22em]',"),
 ("'bg-primary text-white shadow-md shadow-primary/25 hover:shadow-lg hover:shadow-primary/30',",
  "'border border-[rgba(154,123,60,0.45)] bg-[linear-gradient(120deg,#5a7380_0%,#62737a_60%,#7a6640_100%)] text-[#fbf8f0] shadow-[0_8px_22px_rgba(61,85,99,0.16)] hover:shadow-[0_12px_28px_rgba(61,85,99,0.22)] hover:brightness-[1.04]',"),
 ("hover:bg-black/[0.04]", "hover:bg-[rgba(154,123,60,0.08)]"),
 ("'border border-black/10 bg-white hover:bg-black/[0.02] hover:border-black/15 text-foreground',",
  "'border border-[rgba(154,123,60,0.4)] bg-[rgba(247,246,243,0.7)] hover:bg-[#fbfaf6] hover:border-[rgba(154,123,60,0.6)] text-[#3d5563]',"),
])
sub('components/ui/Input.vue',[
 ("rounded-xl border border-black/10 bg-white", "rounded-[4px] border border-[rgba(154,123,60,0.28)] bg-[rgba(255,254,251,0.9)]"),
 ("focus:border-primary/40 focus:bg-white focus:ring-4 focus:ring-primary/10", "focus:border-[rgba(154,123,60,0.7)] focus:bg-white focus:ring-4 focus:ring-[rgba(154,123,60,0.12)]"),
])
sub('components/ui/Badge.vue',[
 ("'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium transition-transform duration-300',",
  "'inline-flex items-center rounded-[3px] border px-2 py-0.5 text-xs font-medium tracking-[0.08em] transition-[transform,border-color] duration-300',"),
 ("'bg-slate-100 text-slate-600'", "'border-[rgba(90,115,128,0.22)] bg-[rgba(231,236,238,0.7)] text-[#4e606a]'"),
 ("'bg-emerald-50 text-emerald-700'", "'border-[rgba(79,122,98,0.28)] bg-[rgba(79,122,98,0.08)] text-[#3f6a53]'"),
 ("'bg-amber-50 text-amber-700'", "'border-[rgba(154,123,60,0.32)] bg-[rgba(154,123,60,0.09)] text-[#7d6230]'"),
 ("'bg-rose-50 text-rose-700'", "'border-[rgba(163,93,82,0.28)] bg-[rgba(163,93,82,0.08)] text-[#8f4f45]'"),
 ("'bg-indigo-50 text-indigo-700'", "'border-[rgba(90,115,128,0.28)] bg-[rgba(90,115,128,0.09)] text-[#4a6270]'"),
])
sub('components/DataTable.vue',[
 ('class="overflow-hidden rounded-2xl border border-black/[0.06] bg-white"', 'class="overflow-hidden rounded-[5px] border border-[rgba(154,123,60,0.18)] bg-[rgba(253,252,249,0.6)]"'),
 ('class="border-b border-black/[0.06] bg-slate-50/80 text-left text-muted"', 'class="border-b border-[rgba(154,123,60,0.2)] bg-[rgba(231,236,238,0.45)] text-left text-[12px] tracking-[0.16em] text-[#4e606a]"'),
 ('class="anim-row border-b border-black/[0.04] transition-[background-color,transform] duration-300 ease-out hover:bg-primary/[0.04] hover:translate-x-[1px]"',
  'class="anim-row border-b border-[rgba(154,123,60,0.1)] transition-[background-color,transform,box-shadow] duration-300 ease-out hover:bg-[rgba(154,123,60,0.06)] hover:translate-x-[1px] hover:shadow-[inset_2px_0_0_rgba(154,123,60,0.6)]"'),
])
sub('components/charts/ShareChart.vue',[("const colors = ['#4f6ef7', '#0d9488', '#059669', '#d97706']","const colors = ['#5a7380', '#9a7b3c', '#8fa3ad', '#b08a78']"),
 ('<i class="h-2 w-2 rounded-full"','<i class="h-2 w-2 rotate-45"')])
sub('components/charts/TrendChart.vue',[
 ('color="rgba(79,110,247,0.14)"','color="rgba(90,115,128,0.14)"'),
 ('color="#4f6ef7" :curve-type="CurveType.MonotoneX" :line-width="2.5"','color="#5a7380" :curve-type="CurveType.MonotoneX" :line-width="2.5"'),
 ('color="#0d9488"','color="#9a7b3c"'),
 ('color="#6b7285"','color="#5f7380"'),
 ('color="rgba(28,36,52,0.2)"','color="rgba(154,123,60,0.45)"'),
 ('<i class="h-2 w-2 rounded-full bg-primary" />','<i class="h-2 w-2 rotate-45 bg-primary" />'),
 ('<i class="h-2 w-2 rounded-full bg-accent" />','<i class="h-2 w-2 rotate-45 bg-accent" />'),
])
sub('views/DashboardView.vue',[
 ('<div class="rounded-xl bg-primary/10 p-2 text-primary transition-transform duration-300 group-hover:scale-110">',
  '<div class="rounded-[4px] border border-[rgba(154,123,60,0.3)] bg-[rgba(90,115,128,0.07)] p-2 text-primary transition-[transform,border-color,color] duration-300 group-hover:scale-110 group-hover:border-[rgba(154,123,60,0.6)] group-hover:text-accent">'),
 ('<div class="text-sm text-muted">{{ c.label }}</div>','<div class="font-song text-sm tracking-[0.18em] text-muted">{{ c.label }}</div>'),
 ('<div class="text-2xl font-semibold tracking-tight text-foreground">','<div class="font-song text-[26px] font-semibold tracking-[0.04em] text-foreground">'),
 ('<div class="font-medium">近 7 日趋势</div>','<div class="section-title">近 7 日趋势</div>'),
 ('<div class="font-medium">分佣占比</div>','<div class="section-title">分佣占比</div>'),
 ('<div class="font-medium">演示提示</div>','<div class="section-title">演示提示</div>'),
 ('<div class="rounded-full bg-amber-50 px-3 py-1 text-xs font-medium text-amber-700">示例数据</div>',
  '<div class="rounded-[3px] border border-[rgba(154,123,60,0.35)] bg-[rgba(154,123,60,0.08)] px-3 py-1 text-xs font-medium tracking-[0.2em] text-[#7d6230]">示例数据</div>'),
])
sub('views/RulesView.vue',[('<div class="text-lg font-semibold">{{ r.name }}</div>','<div class="font-song text-lg font-semibold tracking-[0.12em]">{{ r.name }}</div>')])
PY
sed -i 's#<title>玲珑分佣 · Demo</title>#<title>玲珑分佣 · 天宫仙阙</title>#; /fonts.googleapis/d; /fonts.gstatic/d' ../index.html
cat ../index.html
grep -rn "rgba(28,36,52\|black\|slate" . 