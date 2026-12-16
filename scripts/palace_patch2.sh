cd /workspace/commission-site/frontend/src && python3 - <<'PY'
def sub(path, pairs):
    s=open(path,encoding='utf8').read()
    for a,b in pairs:
        if a not in s: print("MISSING", path, a[:60])
        s=s.replace(a,b)
    open(path,'w',encoding='utf8').write(s)

sub('layouts/AppLayout.vue',[
 ("  Sparkles,\n} from '@lucide/vue'", "} from '@lucide/vue'"),
 ('''    <aside class="sticky top-0 flex h-screen w-64 shrink-0 flex-col border-r border-black/[0.06] bg-white/90 px-4 py-5 backdrop-blur-xl">
      <div class="mb-8 flex items-center gap-3 px-2">
        <div class="flex h-10 w-10 items-center justify-center rounded-xl bg-gradient-to-br from-primary to-accent shadow-lg shadow-primary/20 transition-transform duration-300 hover:scale-105">
          <Sparkles class="h-5 w-5 text-white" :stroke-width="1.6" />
        </div>
        <div>
          <div class="text-sm font-semibold tracking-wide text-foreground">玲珑分佣</div>
          <div class="text-xs text-muted">Commission OS · 演示</div>
        </div>
      </div>''',
 '''    <aside class="sticky top-0 flex h-screen w-64 shrink-0 flex-col border-r border-[rgba(154,123,60,0.22)] bg-[rgba(252,251,248,0.78)] px-4 py-6 backdrop-blur-xl">
      <div class="mb-7 flex items-center gap-3 px-2">
        <div class="gf-seal h-11 w-11 text-lg">玲</div>
        <div>
          <div class="font-song text-[17px] font-semibold tracking-[0.28em] text-foreground">玲珑分佣</div>
          <div class="mt-1 flex items-center gap-1.5 text-[10px] tracking-[0.26em] text-accent">
            <i class="gf-diamond !h-[5px] !w-[5px]" />天宫仙阙 · 演示
          </div>
        </div>
      </div>
      <div class="mb-5 flex items-center gap-2 px-2">
        <span class="h-px flex-1 bg-gradient-to-r from-transparent to-[rgba(154,123,60,0.45)]" />
        <i class="gf-diamond !h-[5px] !w-[5px]" />
        <span class="h-px flex-1 bg-gradient-to-l from-transparent to-[rgba(154,123,60,0.45)]" />
      </div>'''),
 ('''          class="pointer-events-none absolute left-0 right-0 rounded-xl bg-primary/10 shadow-inner will-change-transform"''',
  '''          class="nav-indicator pointer-events-none absolute left-0 right-0 rounded-[4px] will-change-transform"'''),
 ('''            'group relative z-[1] flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm text-muted',''',
  '''            'group relative z-[1] flex items-center gap-3 rounded-[4px] px-3 py-2.5 text-sm tracking-[0.18em] text-muted font-song','''),
 ('''      <div class="mt-4 rounded-2xl border border-black/[0.06] bg-slate-50/80 p-3">
        <div class="mb-2 text-xs text-muted">当前账号</div>''',
  '''      <div class="mt-4 rounded-[5px] border border-[rgba(154,123,60,0.22)] bg-[rgba(231,236,238,0.35)] p-3">
        <div class="mb-2 flex items-center gap-1.5 text-xs tracking-[0.2em] text-muted"><i class="gf-diamond !h-[5px] !w-[5px]" />当前账号</div>'''),
 ('''          class="flex w-full items-center justify-center gap-2 rounded-xl border border-black/10 bg-white py-2 text-xs text-muted transition-[transform,background-color,color] duration-300 hover:-translate-y-0.5 hover:bg-slate-50 hover:text-foreground active:scale-[0.98]"''',
  '''          class="flex w-full items-center justify-center gap-2 rounded-[4px] border border-[rgba(154,123,60,0.35)] bg-[rgba(252,251,248,0.9)] py-2 text-xs tracking-[0.2em] text-muted transition-[transform,background-color,color,border-color] duration-300 hover:-translate-y-0.5 hover:border-[rgba(154,123,60,0.6)] hover:bg-[#fbfaf6] hover:text-foreground active:scale-[0.98]"'''),
 ('''      <header class="sticky top-0 z-20 flex items-center justify-between border-b border-black/[0.06] bg-[#f6f4f0]/80 px-8 py-4 backdrop-blur-xl">
        <div class="anim-fade-up">
          <h1 class="text-xl font-semibold tracking-tight">{{ title }}</h1>
          <p class="mt-0.5 text-xs text-muted">演示数据 · 非生产环境</p>
        </div>
        <div class="rounded-full border border-primary/15 bg-primary/10 px-3 py-1 text-xs font-medium text-primary">
          演示模式
        </div>
      </header>
      <div class="flex-1 px-8 py-6">''',
  '''      <header class="sticky top-0 z-20 flex items-center justify-between border-b border-[rgba(154,123,60,0.2)] bg-[rgba(247,246,243,0.72)] px-10 py-5 backdrop-blur-xl">
        <div :key="route.fullPath" class="anim-fade-up">
          <div class="mb-1 flex items-center gap-2 text-[10px] tracking-[0.36em] text-accent">
            <span class="gf-hairline !w-6" />TIAN GONG · 天宫仙阙
          </div>
          <h1 class="font-song flex items-center gap-3 text-[22px] font-semibold tracking-[0.3em] text-foreground">
            <i class="gf-diamond" />{{ title }}
          </h1>
          <p class="mt-1 pl-[22px] text-xs tracking-[0.14em] text-muted">演示数据 · 非生产环境</p>
        </div>
        <div class="rounded-[3px] border border-[rgba(154,123,60,0.4)] bg-[rgba(252,251,248,0.8)] px-3 py-1 text-xs font-medium tracking-[0.24em] text-[#7d6230]">
          演示模式
        </div>
      </header>
      <div class="relative flex-1 px-10 py-8">
        <div class="gf-mist gf-mist-a" aria-hidden="true" />
        <div class="gf-mist gf-mist-b" aria-hidden="true" />'''),
 ('''          <component :is="Component" :key="route.fullPath" class="page-enter-active" />''',
  '''          <component :is="Component" :key="route.fullPath" class="page-enter-active relative z-[1]" />'''),
])
PY
cat layouts/AppLayout.vue | sed -n 1,20p; grep -n Sparkles layouts/AppLayout.vue