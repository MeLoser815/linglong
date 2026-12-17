<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { Motion } from 'motion-v'
import { Lock, User } from '@lucide/vue'
import gsap from 'gsap'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import { useAuthStore } from '@/stores/auth'
import { load, prefetchLists } from '@/lib/cache'
import { canSeeMenu, homePathFor, menuKeyForPath } from '@/lib/menus'

const auth = useAuthStore()
const pagodaRef = ref<SVGSVGElement | null>(null)

const fadeIn = { opacity: 0.7, y: 10 }
const fadeShow = { opacity: 1, y: 0 }
const fadeTween = { duration: 0.45, ease: 'easeOut' as const }
const cardIn = { opacity: 1, y: 12, scale: 0.985 }
const cardShow = { opacity: 1, y: 0, scale: 1 }

onMounted(() => {
  void import('@/layouts/AppLayout.vue')
  void import('@/views/DashboardView.vue')
  void import('@/components/charts/TrendChart.vue')
  void import('@/components/charts/ShareChart.vue')

  const svg = pagodaRef.value
  if (svg) {
    const paths = svg.querySelectorAll('path, line, polyline, polygon')
    paths.forEach((el) => {
      const path = el as SVGGeometryElement
      let len = 120
      try {
        if ('getTotalLength' in path) len = (path as SVGPathElement).getTotalLength()
      } catch {
        /* ignore */
      }
      gsap.set(el, { strokeDasharray: len, strokeDashoffset: len, opacity: 1 })
    })
    gsap.to(paths, {
      strokeDashoffset: 0,
      duration: 1.35,
      ease: 'power2.out',
      stagger: 0.08,
    })
  }
})

const router = useRouter()
const route = useRoute()
const username = ref('admin')
const password = ref('admin123')
const loading = ref(false)
const error = ref('')

async function onSubmit() {
  error.value = ''
  loading.value = true
  try {
    await auth.login(username.value, password.value)
    prefetchLists(auth.user)
    await Promise.race([
      load('dashboard', '/dashboard/stats').catch(() => {}),
      new Promise((r) => setTimeout(r, 800)),
    ])
    const home = homePathFor(auth.user)
    const redirect = route.query.redirect as string | undefined
    const key = redirect ? menuKeyForPath(redirect.split('?')[0]) : undefined
    router.replace(redirect && key && canSeeMenu(auth.user, key) ? redirect : home)
  } catch (e: any) {
    error.value = e?.response?.data?.message || e?.message || '登录失败'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="relative flex min-h-full items-center justify-center overflow-hidden px-4 py-10">
    <div class="pointer-events-none absolute inset-0" aria-hidden="true">
      <div class="pagoda-glow absolute left-1/2 top-[18%] h-[420px] w-[720px] -translate-x-1/2 rounded-full opacity-70"></div>
    </div>

    <div class="relative z-[1] flex w-full max-w-[880px] flex-col items-center gap-10 lg:flex-row lg:items-center lg:justify-center lg:gap-16">
      <Motion
        :initial="fadeIn"
        :animate="fadeShow"
        :transition="fadeTween"
        class="hidden w-[200px] shrink-0 sm:block lg:w-[220px]"
      >
        <svg
          ref="pagodaRef"
          viewBox="0 0 160 220"
          class="mx-auto h-auto w-full"
          fill="none"
          xmlns="http://www.w3.org/2000/svg"
          aria-hidden="true"
        >
          <line x1="80" y1="12" x2="80" y2="28" stroke="#4a787c" stroke-width="1.4" stroke-linecap="round" />
          <path d="M80 12 L86 22 L74 22 Z" stroke="#4a787c" stroke-width="1.2" stroke-linejoin="round" />
          <path d="M62 36 L80 28 L98 36 L92 48 L68 48 Z" stroke="#4a787c" stroke-width="1.35" stroke-linejoin="round" />
          <line x1="58" y1="48" x2="102" y2="48" stroke="#b8a06a" stroke-width="1" stroke-linecap="round" opacity="0.7" />
          <path d="M52 62 L80 50 L108 62 L100 78 L60 78 Z" stroke="#4a787c" stroke-width="1.35" stroke-linejoin="round" />
          <line x1="48" y1="78" x2="112" y2="78" stroke="#b8a06a" stroke-width="1" stroke-linecap="round" opacity="0.7" />
          <path d="M40 96 L80 80 L120 96 L110 118 L50 118 Z" stroke="#4a787c" stroke-width="1.35" stroke-linejoin="round" />
          <line x1="36" y1="118" x2="124" y2="118" stroke="#b8a06a" stroke-width="1" stroke-linecap="round" opacity="0.7" />
          <path d="M28 140 L80 120 L132 140 L120 168 L40 168 Z" stroke="#4a787c" stroke-width="1.4" stroke-linejoin="round" />
          <line x1="24" y1="168" x2="136" y2="168" stroke="#b8a06a" stroke-width="1" stroke-linecap="round" opacity="0.7" />
          <path d="M20 178 L140 178 L132 198 L28 198 Z" stroke="#4a787c" stroke-width="1.4" stroke-linejoin="round" />
          <line x1="16" y1="198" x2="144" y2="198" stroke="#6d9498" stroke-width="1.2" stroke-linecap="round" />
          <line x1="80" y1="50" x2="80" y2="168" stroke="#a8c0c3" stroke-width="0.8" stroke-dasharray="2 4" opacity="0.55" />
        </svg>
      </Motion>

      <Motion
        :initial="cardIn"
        :animate="cardShow"
        :transition="fadeTween"
        class="relative w-full max-w-[420px]"
      >
        <div class="pagoda-card px-9 py-10 tower-shadow-3">
          <div class="mb-8 text-center">
            <div class="pg-seal mx-auto mb-5 h-14 w-14 text-2xl">玲</div>
            <p class="mb-2 text-[11px] tracking-[0.36em] text-amber-title">玉玲珑</p>
            <h1 class="text-[28px] font-semibold tracking-[0.28em] text-ink">玲珑分佣</h1>
            <p class="mt-2.5 text-[13px] tracking-[0.1em] text-muted">商户分佣控制台</p>
          </div>

          <form class="space-y-4" @submit.prevent="onSubmit">
            <div class="anim-fade-up" style="animation-delay: 0.04s">
              <label class="mb-2 flex items-center gap-1.5 text-xs tracking-[0.12em] text-muted">
                <User class="h-3.5 w-3.5" :stroke-width="1.6" /> 用户名
              </label>
              <Input v-model="username" placeholder="请输入用户名" autocomplete="username" />
            </div>
            <div class="anim-fade-up" style="animation-delay: 0.08s">
              <label class="mb-2 flex items-center gap-1.5 text-xs tracking-[0.12em] text-muted">
                <Lock class="h-3.5 w-3.5" :stroke-width="1.6" /> 密码
              </label>
              <Input v-model="password" type="password" placeholder="请输入密码" autocomplete="current-password" />
            </div>

            <p v-if="error" class="anim-fade-in text-sm text-danger">{{ error }}</p>

            <div class="anim-fade-up pt-1" style="animation-delay: 0.12s">
              <Button class="w-full tracking-[0.22em]" type="submit" :disabled="loading">
                {{ loading ? '登录中…' : '进入控制台' }}
              </Button>
            </div>
            <p class="text-center text-[11px] tracking-[0.08em] text-muted/80">演示账号 admin / admin123</p>
            <p class="text-center text-[11px] tracking-[0.08em] text-muted/80">
              <a href="/apply" class="text-primary hover:underline">供货商入驻申请</a>
            </p>
          </form>
        </div>
      </Motion>
    </div>
  </div>
</template>

<style scoped>
.pagoda-glow {
  background: radial-gradient(ellipse at center, rgba(120, 170, 168, 0.2), transparent 68%);
}
.text-amber-title {
  color: #8a7340;
}
.text-ink {
  color: #1e2d32;
}
</style>
