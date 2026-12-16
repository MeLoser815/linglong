<script setup lang="ts">
import { h, onMounted, ref } from 'vue'
import type { ColumnDef } from '@tanstack/vue-table'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import DataTable from '@/components/DataTable.vue'
import api from '@/lib/api'

type Row = {
  id: number
  operator_name: string
  module: string
  action: string
  target: string
  detail: string
  ip: string
  created_at: string
}

const loading = ref(true)
const rows = ref<Row[]>([])
const total = ref(0)
const tableKey = ref(0)
const operator = ref('')
const moduleFilter = ref('')
const keyword = ref('')
const from = ref('')
const to = ref('')
const err = ref('')

const moduleLabel: Record<string, string> = {
  auth: '登录',
  profile: '个人中心',
  agent: '代理管理',
  agent_migrate: '上级迁移',
  application: '入驻审核',
  rules: '分佣规则',
  order: '订单',
}

const columns: ColumnDef<Row>[] = [
  { accessorKey: 'id', header: 'ID' },
  { accessorKey: 'operator_name', header: '操作人' },
  {
    accessorKey: 'module',
    header: '模块',
    cell: ({ row }) => h(Badge, { tone: 'info' }, () => moduleLabel[row.original.module] || row.original.module),
  },
  { accessorKey: 'action', header: '动作' },
  { accessorKey: 'target', header: '对象' },
  {
    accessorKey: 'detail',
    header: '详情',
    cell: ({ row }) => row.original.detail || '—',
  },
  { accessorKey: 'ip', header: 'IP' },
  {
    accessorKey: 'created_at',
    header: '时间',
    cell: ({ row }) => new Date(row.original.created_at).toLocaleString('zh-CN'),
  },
]

async function load() {
  loading.value = true
  err.value = ''
  try {
    const { data } = await api.get('/operation-logs', {
      params: {
        page: 1,
        page_size: 50,
        operator: operator.value || undefined,
        module: moduleFilter.value || undefined,
        keyword: keyword.value || undefined,
        from: from.value || undefined,
        to: to.value || undefined,
      },
    })
    rows.value = data.data.list || []
    total.value = data.data.total || 0
    tableKey.value++
  } catch (e: any) {
    err.value = e?.response?.data?.message || e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="space-y-4">
    <Card class="flex flex-wrap items-center justify-between gap-3 !py-4 anim-fade-up">
      <div class="text-sm text-muted">共 {{ total }} 条操作日志 · 只读审计</div>
      <div class="flex flex-wrap items-center gap-2">
        <Input v-model="operator" class="w-32" placeholder="操作人" @keyup.enter="load" />
        <select v-model="moduleFilter" class="h-11 rounded-xl border border-[rgba(74,120,124,0.16)] bg-white px-3 text-sm" @change="load">
          <option value="">全部模块</option>
          <option value="auth">登录</option>
          <option value="profile">个人中心</option>
          <option value="agent">代理管理</option>
          <option value="agent_migrate">上级迁移</option>
          <option value="application">入驻审核</option>
          <option value="rules">分佣规则</option>
          <option value="order">订单</option>
        </select>
        <Input v-model="keyword" class="w-40" placeholder="关键词" @keyup.enter="load" />
        <input v-model="from" type="date" class="h-11 rounded-xl border border-[rgba(74,120,124,0.16)] bg-white px-3 text-sm" />
        <input v-model="to" type="date" class="h-11 rounded-xl border border-[rgba(74,120,124,0.16)] bg-white px-3 text-sm" />
        <Button size="sm" variant="outline" @click="load">查询</Button>
      </div>
    </Card>
    <div v-if="err" class="text-sm text-[#9a4a40]">{{ err }}</div>
    <Card :eave="false" class="!p-0 overflow-hidden anim-fade-up" style="animation-delay: 0.06s">
      <DataTable :key="tableKey" :columns="columns" :data="rows" :loading="loading" />
    </Card>
  </div>
</template>
