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

const actionLabel: Record<string, string> = {
  login: '登录',
  update: '修改',
  change_password: '修改密码',
  create: '新增',
  enable: '启用',
  disable: '停用',
  migrate: '迁移',
  approve: '审核通过',
  reject: '审核拒绝',
  pay: '支付',
}

function actionText(action: string) {
  return actionLabel[action] || action
}

function cnDate(v: string) {
  if (!v) return ''
  const [y, m, d] = v.split('-')
  return y + '年' + Number(m) + '月' + Number(d) + '日'
}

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
  {
    accessorKey: 'action',
    header: '动作',
    cell: ({ row }) => actionText(row.original.action),
  },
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

function resetFilters() {
  operator.value = ''
  moduleFilter.value = ''
  keyword.value = ''
  from.value = ''
  to.value = ''
  void load()
}

onMounted(load)
</script>

<template>
  <div class="space-y-4">
    <Card class="!py-4 anim-fade-up">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="shrink-0 text-sm text-muted">共 {{ total }} 条操作日志 · 只读审计</div>
        <div class="flex flex-wrap items-center gap-2">
          <div class="w-32 shrink-0">
            <Input v-model="operator" placeholder="操作人" @keyup.enter="load" />
          </div>
          <select v-model="moduleFilter" class="h-11 shrink-0 rounded-xl border border-[rgba(74,120,124,0.16)] bg-white px-3 text-sm" @change="load">
            <option value="">全部模块</option>
            <option value="auth">登录</option>
            <option value="profile">个人中心</option>
            <option value="agent">代理管理</option>
            <option value="agent_migrate">上级迁移</option>
            <option value="application">入驻审核</option>
            <option value="rules">分佣规则</option>
            <option value="order">订单</option>
          </select>
          <div class="w-36 shrink-0">
            <Input v-model="keyword" placeholder="关键词" @keyup.enter="load" />
          </div>
          <label class="relative flex h-11 w-[150px] shrink-0 cursor-pointer items-center rounded-xl border border-[rgba(74,120,124,0.16)] bg-white px-3 text-sm transition-[border-color] duration-300 hover:border-[rgba(74,120,124,0.35)]">
            <span class="mr-1.5 shrink-0 text-xs text-muted">起</span>
            <span :class="from ? 'text-foreground' : 'text-muted/80'">{{ from ? cnDate(from) : '开始日期' }}</span>
            <input v-model="from" type="date" aria-label="开始日期" class="absolute inset-0 h-full w-full cursor-pointer opacity-0" @change="load" @click="($event.target as HTMLInputElement).showPicker?.()" />
          </label>
          <label class="relative flex h-11 w-[150px] shrink-0 cursor-pointer items-center rounded-xl border border-[rgba(74,120,124,0.16)] bg-white px-3 text-sm transition-[border-color] duration-300 hover:border-[rgba(74,120,124,0.35)]">
            <span class="mr-1.5 shrink-0 text-xs text-muted">止</span>
            <span :class="to ? 'text-foreground' : 'text-muted/80'">{{ to ? cnDate(to) : '结束日期' }}</span>
            <input v-model="to" type="date" aria-label="结束日期" class="absolute inset-0 h-full w-full cursor-pointer opacity-0" @change="load" @click="($event.target as HTMLInputElement).showPicker?.()" />
          </label>
          <Button size="sm" variant="outline" class="shrink-0" @click="load">查询</Button>
          <Button v-if="operator || moduleFilter || keyword || from || to" size="sm" variant="ghost" class="shrink-0" @click="resetFilters">重置</Button>
        </div>
      </div>
    </Card>
    <div v-if="err" class="text-sm text-[#9a4a40]">{{ err }}</div>
    <Card :eave="false" class="!p-0 overflow-hidden anim-fade-up" style="animation-delay: 0.06s">
      <DataTable :key="tableKey" :columns="columns" :data="rows" :loading="loading" />
    </Card>
  </div>
</template>
