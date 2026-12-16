<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import type { ColumnDef } from '@tanstack/vue-table'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import DataTable from '@/components/DataTable.vue'
import { peek, load } from '@/lib/cache'
import { formatMoney, formatRate } from '@/lib/utils'

type Row = {
  id: number
  order_no: string
  agent_name: string
  merchant_name: string
  level: number
  rate: string
  order_amount: string
  commission_amount: string
  status: string
  created_at: string
}

// 预取缓存命中时首帧直接渲染表格，不再出现“加载中”
const cached = peek<any>('commissions')
const loading = ref(!cached)
const rows = ref<Row[]>(cached?.list ?? [])
const total = ref(cached?.total ?? 0)

const columns: ColumnDef<Row>[] = [
  { accessorKey: 'order_no', header: '订单号' },
  { accessorKey: 'agent_name', header: '代理' },
  { accessorKey: 'merchant_name', header: '商户' },
  {
    accessorKey: 'level',
    header: '层级',
    cell: ({ row }) => h(Badge, { tone: 'info' }, () => `L${row.original.level}`),
  },
  {
    accessorKey: 'rate',
    header: '比例',
    cell: ({ row }) => formatRate(row.original.rate),
  },
  {
    accessorKey: 'order_amount',
    header: '订单金额',
    cell: ({ row }) => `¥${formatMoney(row.original.order_amount)}`,
  },
  {
    accessorKey: 'commission_amount',
    header: '佣金',
    cell: ({ row }) => h('span', { class: 'font-medium text-accent' }, `¥${formatMoney(row.original.commission_amount)}`),
  },
  {
    accessorKey: 'status',
    header: '状态',
    cell: ({ row }) =>
      h(Badge, { tone: row.original.status === 'settled' ? 'success' : 'warning' }, () =>
        row.original.status === 'settled' ? '已结算' : row.original.status === 'pending' ? '待结算' : row.original.status,
      ),
  },
  {
    accessorKey: 'created_at',
    header: '产生时间',
    cell: ({ row }) => new Date(row.original.created_at).toLocaleString('zh-CN'),
  },
]

onMounted(async () => {
  try {
    const data = await load('commissions', '/commissions', { page: 1, page_size: 50 })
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
      <div class="text-sm text-muted">共 {{ total }} 条佣金流水 · 异步计算 · 幂等键防重</div>
    </Card>
    <Card :eave="false" class="!p-0 overflow-hidden anim-fade-up" style="animation-delay: 0.08s">
      <DataTable :columns="columns" :data="rows" :loading="loading" />
    </Card>
  </div>
</template>
