<script setup lang="ts">
import { ref, onMounted } from 'vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import { peek, load } from '@/lib/cache'
import { formatRate } from '@/lib/utils'

type Rule = {
  id: number
  name: string
  level: number
  rate: string
  description: string
  status: number
}

const cached = peek<Rule[]>('rules')
const loading = ref(!cached)
const rules = ref<Rule[]>(cached ?? [])

onMounted(async () => {
  try {
    rules.value = (await load<Rule[]>('rules', '/rules')) || []
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="space-y-4">
    <Card class="!py-4 anim-fade-up">
      <div class="text-sm text-muted">初版假设：按代理层级固定比例分佣（可后续改为可配置策略）</div>
    </Card>

    <div v-if="loading" class="text-muted">加载中…</div>
    <div v-else class="grid gap-4 md:grid-cols-3 stagger">
      <Card
        v-for="r in rules"
        :key="r.id"
        class="relative overflow-hidden anim-fade-up"
      >
        <div class="mb-3 flex items-center justify-between">
          <Badge tone="info">L{{ r.level }}</Badge>
          <Badge :tone="r.status === 1 ? 'success' : 'default'">{{ r.status === 1 ? '启用' : '停用' }}</Badge>
        </div>
        <div class="text-lg font-semibold tracking-[0.08em]">{{ r.name }}</div>
        <div class="mt-3 text-3xl font-semibold text-accent">{{ formatRate(r.rate) }}</div>
        <p class="mt-3 text-sm text-muted">{{ r.description }}</p>
      </Card>
    </div>
  </div>
</template>
