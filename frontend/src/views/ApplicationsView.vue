<script setup lang="ts">
import { computed, h, onMounted, ref } from 'vue'
import type { ColumnDef } from '@tanstack/vue-table'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import DataTable from '@/components/DataTable.vue'
import api from '@/lib/api'
import { formatDiscount } from '@/lib/discount'

type Row = {
  id: number
  name: string
  contact_name: string
  contact_phone: string
  commission_mode: string
  status: string
  reject_reason?: string
  referrer_name?: string
  remark?: string
  tg_account?: string | null
  discount_percent?: string | number | null
  created_at: string
}

const loading = ref(true)
const rows = ref<Row[]>([])
const total = ref(0)
const keyword = ref('')
const status = ref('pending')
const tableKey = ref(0)
const msg = ref('')
const err = ref('')
const rejectTarget = ref<Row | null>(null)
const rejectReason = ref('')
const busy = ref(false)

const statusLabel: Record<string, string> = {
  pending: '待审核',
  approved: '已通过',
  rejected: '已拒绝',
}

const columns = computed<ColumnDef<Row>[]>(() => [
  { accessorKey: 'id', header: 'ID' },
  { accessorKey: 'name', header: '供货商名称' },
  { accessorKey: 'contact_name', header: '联系人' },
  { accessorKey: 'contact_phone', header: '电话' },
  {
    accessorKey: 'tg_account',
    header: 'TG 号',
    cell: ({ row }) => (row.original.tg_account ? '@' + row.original.tg_account : '—'),
  },
  {
    accessorKey: 'discount_percent',
    header: '优惠比例',
    cell: ({ row }) => {
      const text = formatDiscount(row.original.discount_percent)
      if (text === '—') return text
      return h(
        'span',
        { class: 'inline-flex items-center rounded-full border border-[rgba(63,122,92,0.24)] bg-[rgba(63,122,92,0.08)] px-2.5 py-0.5 text-xs font-medium whitespace-nowrap text-[#3f7a5c]' },
        text,
      )
    },
  },
  {
    accessorKey: 'commission_mode',
    header: '分佣模式',
    cell: ({ row }) => (row.original.commission_mode === 'level' ? '等级模式' : '代理模式'),
  },
  {
    accessorKey: 'referrer_name',
    header: '推荐代理',
    cell: ({ row }) => row.original.referrer_name || '—',
  },
  {
    accessorKey: 'status',
    header: '状态',
    cell: ({ row }) =>
      h(
        Badge,
        {
          tone:
            row.original.status === 'approved'
              ? 'success'
              : row.original.status === 'rejected'
                ? 'danger'
                : 'warning',
        },
        () => statusLabel[row.original.status] || row.original.status,
      ),
  },
  {
    accessorKey: 'created_at',
    header: '申请时间',
    cell: ({ row }) => new Date(row.original.created_at).toLocaleString('zh-CN'),
  },
  {
    id: 'actions',
    header: '操作',
    cell: ({ row }) => {
      if (row.original.status !== 'pending') {
        return row.original.reject_reason || '—'
      }
      return h('div', { class: 'flex flex-wrap gap-2' }, [
        h(
          'button',
          {
            class: 'rounded-lg border border-[rgba(63,122,92,0.28)] bg-[rgba(63,122,92,0.08)] px-2.5 py-1 text-xs text-[#3f7a5c]',
            onClick: () => approve(row.original),
          },
          '通过',
        ),
        h(
          'button',
          {
            class: 'rounded-lg border border-[rgba(180,90,78,0.28)] bg-[rgba(180,90,78,0.06)] px-2.5 py-1 text-xs text-[#b45a4e]',
            onClick: () => openReject(row.original),
          },
          '拒绝',
        ),
      ])
    },
  },
])

async function load() {
  loading.value = true
  err.value = ''
  try {
    const { data } = await api.get('/merchant-applications', {
      params: {
        page: 1,
        page_size: 50,
        keyword: keyword.value || undefined,
        status: status.value || undefined,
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

async function approve(row: Row) {
  if (busy.value) return
  busy.value = true
  err.value = ''
  msg.value = ''
  try {
    const { data } = await api.post('/merchant-applications/' + row.id + '/approve')
    if (data.code !== 0) throw new Error(data.message || '审核失败')
    msg.value = '已通过「' + row.name + '」，已生成正式供货商'
    await load()
  } catch (e: any) {
    err.value = e?.response?.data?.message || e.message || '审核失败'
  } finally {
    busy.value = false
  }
}

function openReject(row: Row) {
  rejectTarget.value = row
  rejectReason.value = ''
}

async function confirmReject() {
  if (!rejectTarget.value) return
  const reason = rejectReason.value.trim()
  if (!reason) {
    err.value = '请填写拒绝原因'
    return
  }
  busy.value = true
  err.value = ''
  msg.value = ''
  try {
    const { data } = await api.post('/merchant-applications/' + rejectTarget.value.id + '/reject', { reason })
    if (data.code !== 0) throw new Error(data.message || '拒绝失败')
    msg.value = '已拒绝「' + rejectTarget.value.name + '」'
    rejectTarget.value = null
    await load()
  } catch (e: any) {
    err.value = e?.response?.data?.message || e.message || '拒绝失败'
  } finally {
    busy.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="space-y-4">
    <Card class="flex flex-wrap items-center justify-between gap-3 !py-4 anim-fade-up">
      <div>
        <div class="text-sm text-muted">共 {{ total }} 条申请 · 通过后成为正式供货商，拒绝需填写原因</div>
        <p v-if="msg" class="mt-1 text-sm text-[#3f7a5c]">{{ msg }}</p>
        <p v-if="err" class="mt-1 text-sm text-[#b45a4e]">{{ err }}</p>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <select v-model="status" class="h-11 rounded-xl border border-[rgba(74,120,124,0.16)] bg-white px-3 text-sm" @change="load">
          <option value="pending">待审核</option>
          <option value="approved">已通过</option>
          <option value="rejected">已拒绝</option>
          <option value="">全部</option>
        </select>
        <Input v-model="keyword" class="max-w-xs" placeholder="搜索名称/电话" @keyup.enter="load" />
        <Button variant="outline" size="sm" @click="load">刷新</Button>
      </div>
    </Card>

    <Card :eave="false" class="!p-0 overflow-hidden anim-fade-up" style="animation-delay: 0.08s">
      <DataTable :key="tableKey" :columns="columns" :data="rows" :loading="loading" />
    </Card>

    <div
      v-if="rejectTarget"
      class="fixed inset-0 z-40 flex items-center justify-center bg-[rgba(30,45,50,0.28)] p-4 backdrop-blur-[2px]"
      @click.self="rejectTarget = null"
    >
      <Card class="w-full max-w-sm">
        <div class="section-title mb-3 text-base">拒绝入驻申请</div>
        <p class="mb-3 text-sm text-muted">供货商「{{ rejectTarget.name }}」将被拒绝，请填写原因。</p>
        <Input v-model="rejectReason" placeholder="拒绝原因" />
        <div class="mt-4 flex justify-end gap-2">
          <Button variant="outline" size="sm" @click="rejectTarget = null">取消</Button>
          <Button size="sm" :disabled="busy" @click="confirmReject">确认拒绝</Button>
        </div>
      </Card>
    </div>
  </div>
</template>
