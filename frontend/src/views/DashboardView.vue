<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import { Store, Users, ShoppingBag, Wallet } from '@lucide/vue'
import Card from '@/components/ui/Card.vue'
import AnimatedNumber from '@/components/AnimatedNumber.vue'
import { peek, load } from '@/lib/cache'

import TrendChart from '@/components/charts/TrendChart.vue'
import ShareChart from '@/components/charts/ShareChart.vue'

const cached = peek<any>('dashboard')
const loading = ref(!cached)
const stats = ref<any>(cached ?? null)

onMounted(async () => {
  try {
    stats.value = await load('dashboard', '/dashboard/stats')
  } finally {
    loading.value = false
  }
})

const cards = computed(() => [
  { label: '成交订单额', value: stats.value?.order_amount ?? 0, icon: ShoppingBag, hint: '已支付订单合计' },
  { label: '累计佣金', value: stats.value?.commission_amount ?? 0, icon: Wallet, hint: '佣金流水合计' },
  { label: '活跃商户', value: stats.value?.merchant_count ?? 0, icon: Store, hint: '启用中的商户', money: false },
  { label: '推广代理', value: stats.value?.agent_count ?? 0, icon: Users, hint: '启用中的代理', money: false },
])
</script>

<template>
  <div class="mx-auto flex w-full max-w-[1180px] flex-col items-center gap-5">
    <!-- 第一层塔台：指标卡，最宽 -->
    <div class="anim-tower w-full stagger" style="animation-delay: 0s">
      <div class="mb-3 flex items-center justify-center gap-2">
        <span class="h-px w-8 bg-[linear-gradient(90deg,transparent,rgba(184,160,106,0.5))]" />
        <span class="text-[11px] tracking-[0.2em] text-muted">一层 · 核心指标</span>
        <span class="h-px w-8 bg-[linear-gradient(90deg,rgba(184,160,106,0.5),transparent)]" />
      </div>
      <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
        <Card
          v-for="c in cards"
          :key="c.label"
          :layer="1"
          class="group !pl-5"
        >
          <div class="absolute left-0 top-4 bottom-4 w-[3px] rounded-full bg-[#4a787c] opacity-75 transition-[opacity,transform] duration-300 group-hover:opacity-100" />
          <div class="mb-4 flex items-center justify-between pl-2">
            <div class="text-[13px] tracking-[0.1em] text-muted">{{ c.label }}</div>
            <div class="rounded-xl bg-[rgba(74,120,124,0.10)] p-2.5 text-primary transition-[transform,background-color] duration-300 group-hover:scale-110 group-hover:bg-[rgba(74,120,124,0.16)]">
              <component :is="c.icon" class="h-4 w-4" :stroke-width="1.7" />
            </div>
          </div>
          <div class="pl-2 text-[27px] font-semibold tracking-[0.02em] text-[#1e2d32]">
            <template v-if="c.money === false">{{ c.value }}</template>
            <AnimatedNumber v-else :value="c.value" prefix="¥" />
          </div>
          <div class="mt-2 pl-2 text-xs text-muted">{{ c.hint }}</div>
        </Card>
      </div>
    </div>

    <!-- 第二层塔台：图表，略收窄 -->
    <div class="anim-tower w-full max-w-[1080px]" style="animation-delay: 0.08s">
      <div class="mb-3 flex items-center justify-center gap-2">
        <span class="h-px w-8 bg-[linear-gradient(90deg,transparent,rgba(184,160,106,0.5))]" />
        <span class="text-[11px] tracking-[0.2em] text-muted">二层 · 趋势洞察</span>
        <span class="h-px w-8 bg-[linear-gradient(90deg,rgba(184,160,106,0.5),transparent)]" />
      </div>
      <div class="grid gap-4 xl:grid-cols-3">
        <Card :layer="2" class="xl:col-span-2 min-h-[340px]">
          <div class="mb-4 flex items-center justify-between">
            <div>
              <div class="section-title">近 7 日趋势</div>
              <div class="mt-1 text-xs text-muted">订单金额 vs 佣金金额</div>
            </div>
          </div>
          <TrendChart v-if="stats" :data="stats.trend || []" />
        </Card>

        <Card :layer="2" class="min-h-[340px]">
          <div class="mb-4">
            <div class="section-title">分佣占比</div>
            <div class="mt-1 text-xs text-muted">按代理层级汇总</div>
          </div>
          <ShareChart v-if="stats" :data="stats.share_by_level || []" />
        </Card>
      </div>
    </div>

    <!-- 第三层塔台：说明，继续收窄 -->
    <div class="anim-tower w-full max-w-[920px]" style="animation-delay: 0.16s">
      <div class="mb-3 flex items-center justify-center gap-2">
        <span class="h-px w-8 bg-[linear-gradient(90deg,transparent,rgba(184,160,106,0.5))]" />
        <span class="text-[11px] tracking-[0.2em] text-muted">三层 · 说明</span>
        <span class="h-px w-8 bg-[linear-gradient(90deg,rgba(184,160,106,0.5),transparent)]" />
      </div>
      <Card :layer="3">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div>
            <div class="section-title">演示提示</div>
            <div class="mt-1.5 text-sm leading-relaxed text-muted">
              当前为初版演示数据。分佣按代理上下级链路异步计算，每笔佣金写入流水并保证幂等。
            </div>
          </div>
          <div class="rounded-full border border-[rgba(184,160,106,0.28)] bg-[rgba(184,160,106,0.08)] px-3.5 py-1 text-[11px] font-medium tracking-[0.12em] text-[#8a7340]">示例数据</div>
        </div>
      </Card>
    </div>
  </div>
</template>
