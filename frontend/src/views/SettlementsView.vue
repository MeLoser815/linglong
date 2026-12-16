<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import type { ColumnDef } from '@tanstack/vue-table'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import DataTable from '@/components/DataTable.vue'
import { peek, load } from '@/lib/cache'
import { formatMoney } from '@/lib/utils'

type Row = {
  id: number
  settlement_no: string
  agent_name: string
  amount: string
  period_start: string
  period_end: string
  status: string
  paid_at?: string
}

// 预取缓存命中时首帧直接渲染表格，不再出现“加载中”
const cached = peek<any>('settlements')
const loading = ref(!cached)
const rows = ref<Row[]>(cached?.list ?? [])
const total = ref(cached?.total ?? 0)

function tone(s: string) {
  if (s === 'paid') return 'success'
  if (s === 'processing') return 'info'
  if (s === 'failed') return 'danger'
  return 'warning'
}
function label(s: string) {
  return ({ paid: '已打款', processing: '处理中', pending: '待结算', failed: '失败' } as any)[s] || s
}

const columns: ColumnDef<Row>[] = [
  { accessorKey: 'settlement_no', header: '结算单号' },
  { accessorKey: 'agent_name', header: '代理' },
  {
    accessorKey: 'amount',
    header: '金额',
    cell: ({ row }) => `¥${formatMoney(row.original.amount)}`,
  },
  {
    id: 'period',
    header: '结算周期',
    cell: ({ row }) =>
      `${new Date(row.original.period_start).toLocaleDateString('zh-CN')} ~ ${new Date(row.original.period_end).toLocaleDateString('zh-CN')}`,
  },
  {
    accessorKey: 'status',
    header: '状态',
    cell: ({ row }) => h(Badge, { tone: tone(row.original.status) as any }, () => label(row.original.status)),
  },
  {
    accessorKey: 'paid_at',
    header: '打款时间',
    cell: ({ row }) => (row.original.paid_at ? new Date(row.original.paid_at).toLocaleString('zh-CN') : '—'),
  },
]

onMounted(async () => {
  try {
    const data = await load('settlements', '/settlements', { page: 1, page_size: 50 })
    rows.value = data.list
    total.value = data.total
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="space-y-4">
    <Card class="!py-4 anim-fade-up">
      <div class="text-sm text-muted">共 {{ total }} 张结算单 · 演示周期结算</div>
    </Card>
    <Card :eave="false" class="!p-0 overflow-hidden anim-fade-up" style="animation-delay: 0.08s">
      <DataTable :columns="columns" :data="rows" :loading="loading" />
    </Card>
  </div>
</template>
