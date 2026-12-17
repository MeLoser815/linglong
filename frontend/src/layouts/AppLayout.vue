<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter, RouterLink } from 'vue-router'
import {
  LayoutDashboard,
  Store,
  GitBranch,
  ShoppingBag,
  Wallet,
  Receipt,
  Settings2,
  LogOut,
  UserRound,
  Users,
  ScrollText,
  ArrowRightLeft,
  ChevronDown,
  ClipboardCheck,
  ShieldCheck,
} from '@lucide/vue'
import { canSeeMenu } from '@/lib/menus'
import { useAuthStore } from '@/stores/auth'
import { cn } from '@/lib/utils'
import gsap from 'gsap'
import { prefetchLists } from '@/lib/cache'

const prefetch = [
  () => import('@/views/DashboardView.vue'),
  () => import('@/views/MerchantsView.vue'),
  () => import('@/views/ApplicationsView.vue'),
  () => import('@/views/MerchantProductsView.vue'),
  () => import('@/views/AgentsView.vue'),
  () => import('@/views/OrdersView.vue'),
  () => import('@/views/CommissionsView.vue'),
  () => import('@/views/SettlementsView.vue'),
  () => import('@/views/RulesView.vue'),
  () => import('@/views/ProfileView.vue'),
  () => import('@/views/AgentManageView.vue'),
  () => import('@/views/OperationLogsView.vue'),
  () => import('@/views/AgentMigrateView.vue'),
  () => import('@/views/PermissionsView.vue'),
  () => import('@/components/charts/TrendChart.vue'),
  () => import('@/components/charts/ShareChart.vue'),
]

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const navRef = ref<HTMLElement | null>(null)
const indicator = ref({ top: 0, height: 0, opacity: 0 })
const indicatorReady = ref(false)

const personalPaths = ['/profile', '/agent-manage', '/operation-logs', '/agent-migrate']
const personalOpen = ref(personalPaths.includes(route.path))

const allNav = [
  { to: '/', key: 'dashboard', label: '数据总览', icon: LayoutDashboard },
  { to: '/merchants', key: 'merchants', label: '供货商管理', icon: Store },
  { to: '/applications', key: 'applications', label: '入驻审核', icon: ClipboardCheck },
  { to: '/agents', key: 'agents', label: '代理关系', icon: GitBranch },
  { to: '/orders', key: 'orders', label: '订单', icon: ShoppingBag },
  { to: '/commissions', key: 'commissions', label: '佣金流水', icon: Wallet },
  { to: '/settlements', key: 'settlements', label: '结算单', icon: Receipt },
  { to: '/rules', key: 'rules', label: '分佣规则', icon: Settings2 },
  { to: '/permissions', key: 'permissions', label: '权限分配', icon: ShieldCheck },
]

const allPersonalChildren = [
  { to: '/profile', key: 'profile', label: '个人中心', icon: UserRound },
  { to: '/agent-manage', key: 'agent-manage', label: '代理管理', icon: Users },
  { to: '/operation-logs', key: 'operation-logs', label: '操作日志', icon: ScrollText },
  { to: '/agent-migrate', key: 'agent-migrate', label: '上级迁移', icon: ArrowRightLeft },
]

// 只显示管理员分配给当前账号的菜单（管理员显示全部）
const nav = computed(() => allNav.filter((item) => canSeeMenu(auth.user, item.key)))
const personalChildren = computed(() => allPersonalChildren.filter((item) => canSeeMenu(auth.user, item.key)))

const personalActive = computed(() => personalPaths.includes(route.path))

watch(
  () => auth.user?.menus?.join(','),
  () => nextTick(() => moveIndicator()),
)

function isNavActive(to: string) {
  if (to === '/merchants') return route.path === to || /^\/merchants\/[^/]+\/products/.test(route.path)
  return route.path === to
}

function logout() {
  auth.logout()
  router.push('/login')
}

const title = computed(() => (route.meta.title as string) || '商户分佣')

function togglePersonal() {
  personalOpen.value = !personalOpen.value
  nextTick(() => moveIndicator())
}

function moveIndicator() {
  nextTick(() => {
    const root = navRef.value
    if (!root) return
    const active = root.querySelector('[data-active="true"]') as HTMLElement | null
    if (!active) {
      gsap.to(indicator.value, { opacity: 0, duration: 0.18, ease: 'power2.out' })
      return
    }
    // 子菜单包在 relative 容器里，offsetTop 相对该容器而非 nav；
    // 用 getBoundingClientRect 相对 nav 计算，并补上 nav 的滚动偏移
    const navRect = root.getBoundingClientRect()
    const activeRect = active.getBoundingClientRect()
    const next = {
      top: activeRect.top - navRect.top - root.clientTop + root.scrollTop,
      height: activeRect.height,
      opacity: 1,
    }
    gsap.killTweensOf(indicator.value)
    if (!indicatorReady.value) {
      indicator.value.top = next.top
      indicator.value.height = next.height
      indicator.value.opacity = next.opacity
      indicatorReady.value = true
      return
    }
    gsap.to(indicator.value, {
      top: next.top,
      height: next.height,
      opacity: next.opacity,
      duration: 0.32,
      ease: 'power3.out',
    })
  })
}

onMounted(() => {
  if (personalActive.value) personalOpen.value = true
  moveIndicator()
  window.addEventListener('resize', onResize)
  navRef.value?.addEventListener('scroll', onResize, { passive: true })
  // 字体加载后行高可能微调
  if (document.fonts?.ready) void document.fonts.ready.then(() => moveIndicator())
  prefetch.forEach((load) => {
    void load()
  })
  prefetchLists(auth.user)
})
watch(
  () => route.path,
  () => {
    if (personalPaths.includes(route.path)) personalOpen.value = true
    moveIndicator()
  },
)
let followRaf = 0
// 展开/收起过渡期间逐帧跟随，结束后再校准一次
function followIndicator(duration = 420) {
  cancelAnimationFrame(followRaf)
  const start = performance.now()
  const tick = () => {
    moveIndicator()
    if (performance.now() - start < duration) {
      followRaf = requestAnimationFrame(tick)
    } else {
      setTimeout(moveIndicator, 60)
    }
  }
  followRaf = requestAnimationFrame(tick)
}

watch(personalOpen, () => {
  followIndicator()
})

onBeforeUnmount(() => {
  cancelAnimationFrame(followRaf)
  window.removeEventListener('resize', onResize)
  navRef.value?.removeEventListener('scroll', onResize)
})

function onResize() {
  moveIndicator()
}
</script>

<template>
  <div class="flex min-h-full">
    <aside class="sticky top-0 flex h-screen w-[248px] shrink-0 flex-col border-r border-[rgba(74,120,124,0.12)] bg-white/90 px-3 py-5 shadow-[4px_0_24px_rgba(74,120,124,0.04)] backdrop-blur-xl">
      <div class="mb-6 flex items-center gap-3 px-3">
        <div class="pg-seal h-10 w-10 text-base">玲</div>
        <div class="min-w-0">
          <div class="text-[16px] font-semibold tracking-[0.16em] text-foreground">玲珑分佣</div>
          <div class="mt-0.5 text-[11px] tracking-[0.14em] text-muted">玉玲珑 · 分层秩序</div>
        </div>
      </div>

      <nav ref="navRef" class="relative flex flex-1 flex-col gap-0.5 overflow-y-auto px-1">
        <div
          class="nav-indicator pointer-events-none absolute left-0 right-0 will-change-transform"
          :style="{
            transform: `translateY(${indicator.top}px)`,
            height: indicator.height + 'px',
            opacity: indicator.opacity,
          }"
        />
        <RouterLink
          v-for="item in nav"
          :key="item.to"
          :to="item.to"
          :data-active="isNavActive(item.to)"
          :class="cn(
            'group relative z-[1] flex items-center gap-3 rounded-xl px-3 py-2.5 text-[13.5px] tracking-[0.08em] text-muted',
            'transition-[transform,color] duration-200 ease-out',
            'hover:translate-x-0.5 hover:text-foreground',
            isNavActive(item.to) && 'text-foreground font-medium',
          )"
        >
          <component
            :is="item.icon"
            class="h-4.5 w-4.5 transition-transform duration-300 group-hover:scale-110"
            :class="isNavActive(item.to) ? 'text-primary' : ''"
            :stroke-width="1.6"
          />
          <span>{{ item.label }}</span>
        </RouterLink>

        <div v-if="personalChildren.length" class="relative z-[1] mt-0.5">
          <button
            type="button"
            :class="cn(
              'group flex w-full items-center gap-3 rounded-xl px-3 py-2.5 text-[13.5px] tracking-[0.08em] text-muted',
              'transition-[transform,color] duration-200 ease-out hover:translate-x-0.5 hover:text-foreground',
              personalActive && 'text-foreground font-medium',
            )"
            @click="togglePersonal"
          >
            <Users
              class="h-4.5 w-4.5 transition-transform duration-300 group-hover:scale-110"
              :class="personalActive ? 'text-primary' : ''"
              :stroke-width="1.6"
            />
            <span class="flex-1 text-left">个人管理</span>
            <ChevronDown
              class="h-4 w-4 transition-transform duration-300"
              :class="personalOpen ? 'rotate-180 text-primary' : ''"
              :stroke-width="1.6"
            />
          </button>

          <div
            class="grid transition-[grid-template-rows,opacity] duration-300 ease-out"
            :class="personalOpen ? 'grid-rows-[1fr] opacity-100' : 'grid-rows-[0fr] opacity-0'"
          >
            <div class="overflow-hidden">
              <div class="ml-2 mt-0.5 space-y-0.5 border-l border-[rgba(74,120,124,0.12)] pl-2">
                <RouterLink
                  v-for="item in personalChildren"
                  :key="item.to"
                  :to="item.to"
                  :data-active="isNavActive(item.to)"
                  :class="cn(
                    'group relative z-[1] flex items-center gap-2.5 rounded-xl px-3 py-2 text-[13px] tracking-[0.08em] text-muted',
                    'transition-[transform,color] duration-200 ease-out',
                    'hover:translate-x-0.5 hover:text-foreground',
                    isNavActive(item.to) && 'text-foreground font-medium',
                  )"
                >
                  <component
                    :is="item.icon"
                    class="h-4 w-4 transition-transform duration-300 group-hover:scale-110"
                    :class="isNavActive(item.to) ? 'text-primary' : ''"
                    :stroke-width="1.6"
                  />
                  <span>{{ item.label }}</span>
                </RouterLink>
              </div>
            </div>
          </div>
        </div>
      </nav>

      <div class="mt-3 rounded-2xl border border-[rgba(74,120,124,0.10)] bg-[rgba(238,244,243,0.55)] p-3.5">
        <div class="mb-1 text-[11px] tracking-[0.12em] text-muted">当前账号</div>
        <div class="mb-3 truncate text-sm font-medium text-foreground">{{ auth.user?.display_name || auth.user?.username }}</div>
        <button
          class="flex w-full items-center justify-center gap-2 rounded-xl border border-[rgba(74,120,124,0.16)] bg-white py-2 text-xs tracking-[0.12em] text-muted transition-[transform,background-color,color,border-color] duration-300 hover:-translate-y-0.5 hover:border-[rgba(74,120,124,0.35)] hover:text-foreground active:scale-[0.98]"
          @click="logout"
        >
          <LogOut class="h-3.5 w-3.5" :stroke-width="1.6" />
          退出登录
        </button>
      </div>
    </aside>

    <main class="flex min-w-0 flex-1 flex-col">
      <header class="sticky top-0 z-20 flex items-center justify-between border-b border-[rgba(74,120,124,0.08)] bg-[rgba(246,249,248,0.78)] px-8 py-4 backdrop-blur-xl">
        <div :key="route.fullPath" class="anim-fade-up">
          <h1 class="text-[22px] font-semibold tracking-[0.14em] text-[#1e2d32]">{{ title }}</h1>
          <p class="mt-1 text-xs tracking-[0.08em] text-muted">演示数据 · 非生产环境</p>
        </div>
        <div class="rounded-full border border-[rgba(184,160,106,0.28)] bg-[rgba(184,160,106,0.08)] px-3.5 py-1 text-[11px] font-medium tracking-[0.14em] text-[#8a7340]">
          演示模式
        </div>
      </header>
      <div class="relative flex-1 px-8 py-7">
        <div
          v-if="route.query.denied === '1'"
          class="anim-fade-up mb-4 flex items-center gap-2 rounded-xl border border-[rgba(184,160,106,0.32)] bg-[rgba(184,160,106,0.09)] px-4 py-2.5 text-sm text-[#8a7340]"
          data-testid="denied-notice"
        >
          <ShieldCheck class="h-4 w-4" :stroke-width="1.6" />
          <span>没有权限：您的账号未被分配访问该页面的菜单，已为您跳转到可用页面。</span>
        </div>
        <RouterView v-slot="{ Component }">
          <component :is="Component" :key="route.fullPath" class="page-enter-active relative z-[1]" />
        </RouterView>
      </div>
    </main>
  </div>
</template>
