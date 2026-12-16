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
  order_no: string
  merchant_name: string
  agent_name: string
  amount: string
  status: string
  paid_at?: string
}

// 预取缓存命中时首帧直接渲染表格，不再出现“加载中”
const cached = peek<any>('orders')
const loading = ref(!cached)
const rows = ref<Row[]>(cached?.list ?? [])
const total = ref(cached?.total ?? 0)

function statusTone(s: string) {
  if (s === 'paid') return 'success'
  if (s === 'pending') return 'warning'
  if (s === 'refunded') return 'danger'
  return 'default'
}
function statusLabel(s: string) {
  return ({ paid: '已支付', pending: '待支付', refunded: '已退款', cancelled: '已取消' } as any)[s] || s
}

const columns: ColumnDef<Row>[] = [
  { accessorKey: 'order_no', header: '订单号' },
  { accessorKey: 'merchant_name', header: '商户' },
  { accessorKey: 'agent_name', header: '推广代理', cell: ({ row }) => row.original.agent_name || '—' },
  {
    accessorKey: 'amount',
    header: '金额',
    cell: ({ row }) => `¥${formatMoney(row.original.amount)}`,
  },
  {
    accessorKey: 'status',
    header: '状态',
    cell: ({ row }) => h(Badge, { tone: statusTone(row.original.status) as any }, () => statusLabel(row.original.status)),
  },
  {
    accessorKey: 'paid_at',
    header: '支付时间',
    cell: ({ row }) => (row.original.paid_at ? new Date(row.original.paid_at).toLocaleString('zh-CN') : '—'),
  },
]

onMounted(async () => {
  try {
    const data = await load('orders', '/orders', { page: 1, page_size: 50 })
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
      <div class="text-sm text-muted">共 {{ total }} 笔订单 · 订单号含 DEMO 前缀为演示数据</div>
    </Card>
    <Card :eave="false" class="!p-0 overflow-hidden anim-fade-up" style="animation-delay: 0.08s">
      <DataTable :columns="columns" :data="rows" :loading="loading" />
    </Card>
  </div>
</template>
