<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import type { ColumnDef } from '@tanstack/vue-table'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import DataTable from '@/components/DataTable.vue'
import { peek, load } from '@/lib/cache'

type Row = { id: number; name: string; level: number; parent_name?: string; path: string; status: number }

// 预取缓存命中时首帧直接渲染表格，不再出现“加载中”
const cached = peek<any>('agents')
const loading = ref(!cached)
const rows = ref<Row[]>(cached?.list ?? [])
const total = ref(cached?.total ?? 0)

const columns: ColumnDef<Row>[] = [
  { accessorKey: 'id', header: 'ID' },
  { accessorKey: 'name', header: '代理名称' },
  {
    accessorKey: 'level',
    header: '层级',
    cell: ({ row }) => h(Badge, { tone: 'info' }, () => `L${row.original.level}`),
  },
  {
    accessorKey: 'parent_name',
    header: '上级代理',
    cell: ({ row }) => row.original.parent_name || '—',
  },
  { accessorKey: 'path', header: '关系路径' },
  {
    accessorKey: 'status',
    header: '状态',
    cell: ({ row }) => h(Badge, { tone: row.original.status === 1 ? 'success' : 'default' }, () => (row.original.status === 1 ? '启用' : '停用')),
  },
]

onMounted(async () => {
  try {
    const data = await load('agents', '/agents', { page: 1, page_size: 50 })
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
      <div class="text-sm text-muted">共 {{ total }} 名代理 · 支持上下级关系（演示）</div>
    </Card>
    <Card :eave="false" class="!p-0 overflow-hidden anim-fade-up" style="animation-delay: 0.08s">
      <DataTable :columns="columns" :data="rows" :loading="loading" />
    </Card>
  </div>
</template>
