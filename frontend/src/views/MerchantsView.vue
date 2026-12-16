<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import type { ColumnDef } from '@tanstack/vue-table'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Input from '@/components/ui/Input.vue'
import DataTable from '@/components/DataTable.vue'
import api from '@/lib/api'
import { peek, load } from '@/lib/cache'

type Row = { id: number; name: string; contact_name: string; contact_phone: string; status: number; created_at: string }

const cached = peek<any>('merchants')
const loading = ref(!cached)
const keyword = ref('')
const rows = ref<Row[]>(cached?.list ?? [])
const total = ref(cached?.total ?? 0)
const tableKey = ref(0)

const columns: ColumnDef<Row>[] = [
  { accessorKey: 'id', header: 'ID' },
  { accessorKey: 'name', header: '商户名称' },
  { accessorKey: 'contact_name', header: '联系人' },
  { accessorKey: 'contact_phone', header: '电话' },
  {
    accessorKey: 'status',
    header: '状态',
    cell: ({ row }) => h(Badge, { tone: row.original.status === 1 ? 'success' : 'default' }, () => (row.original.status === 1 ? '启用' : '停用')),
  },
  {
    accessorKey: 'created_at',
    header: '创建时间',
    cell: ({ row }) => new Date(row.original.created_at).toLocaleString('zh-CN'),
  },
]

async function load() {
  if (!rows.value.length) loading.value = true
  try {
    const { data } = await api.get('/merchants', { params: { keyword: keyword.value, page: 1, page_size: 50 } })
    rows.value = data.data.list
    total.value = data.data.total
    tableKey.value++
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="space-y-4">
    <Card class="flex flex-wrap items-center justify-between gap-3 !py-4 anim-fade-up">
      <div class="text-sm text-muted">共 {{ total }} 家商户 · 演示数据</div>
      <Input v-model="keyword" class="max-w-xs" placeholder="搜索商户名称" @keyup.enter="load" />
    </Card>
    <Card :eave="false" class="!p-0 overflow-hidden anim-fade-up" style="animation-delay: 0.08s">
      <DataTable :key="tableKey" :columns="columns" :data="rows" :loading="loading" />
    </Card>
  </div>
</template>
