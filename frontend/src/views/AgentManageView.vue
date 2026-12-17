<script setup lang="ts">
import { computed, h, onMounted, ref } from 'vue'
import type { ColumnDef } from '@tanstack/vue-table'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import DataTable from '@/components/DataTable.vue'
import api from '@/lib/api'
import { formatRate } from '@/lib/utils'

type Row = {
  id: number
  name: string
  username?: string
  level: number
  grade: number
  grade_label: string
  rate: number | string
  parent_name?: string
  parent_id?: number | null
  status: number
  path: string
}

const loading = ref(true)
const rows = ref<Row[]>([])
const total = ref(0)
const page = ref(1)
const keyword = ref('')
const status = ref('')
const tableKey = ref(0)
const msg = ref('')
const err = ref('')

const platformDefaultRate = ref('0.2')
const draftDefaultRate = ref('0.2')
const savingDefault = ref(false)

const showForm = ref(false)
const editing = ref<Row | null>(null)
const form = ref({ name: '', parent_id: '', status: '1', rate: '' })
const options = ref<Row[]>([])
const saving = ref(false)
const confirmRow = ref<Row | null>(null)

const columns = computed<ColumnDef<Row>[]>(() => [
  { accessorKey: 'id', header: 'ID' },
  { accessorKey: 'name', header: '代理名称' },
  {
    accessorKey: 'username',
    header: '账号',
    cell: ({ row }) => row.original.username || '—',
  },
  {
    accessorKey: 'rate',
    header: '费率',
    cell: ({ row }) => formatRate(row.original.rate),
  },
  {
    accessorKey: 'parent_name',
    header: '上级',
    cell: ({ row }) => row.original.parent_name || '（平台直属）',
  },
  {
    accessorKey: 'level',
    header: '层级',
    cell: ({ row }) => h(Badge, { tone: 'info' }, () => `L${row.original.level}`),
  },
  {
    accessorKey: 'status',
    header: '状态',
    cell: ({ row }) =>
      h(Badge, { tone: row.original.status === 1 ? 'success' : 'default' }, () =>
        row.original.status === 1 ? '启用' : '停用',
      ),
  },
  {
    id: 'actions',
    header: '操作',
    cell: ({ row }) =>
      h('div', { class: 'flex flex-wrap gap-2' }, [
        h(
          'button',
          {
            class:
              'rounded-lg border border-[rgba(74,120,124,0.2)] bg-white px-2.5 py-1 text-xs text-[#4a787c] hover:border-[rgba(74,120,124,0.4)]',
            onClick: () => openEdit(row.original),
          },
          '编辑',
        ),
        h(
          'button',
          {
            class:
              'rounded-lg border border-[rgba(74,120,124,0.2)] bg-white px-2.5 py-1 text-xs text-[#4a787c] hover:border-[rgba(74,120,124,0.4)]',
            onClick: () => (confirmRow.value = row.original),
          },
          row.original.status === 1 ? '停用' : '启用',
        ),
      ]),
  },
])

async function loadSettings() {
  const { data } = await api.get('/settings')
  platformDefaultRate.value = formatRate(data.data.platform_default_agent_rate)
  draftDefaultRate.value = platformDefaultRate.value
}

async function saveDefaultRate() {
  const text = draftDefaultRate.value.trim()
  const n = Number(text)
  if (!Number.isFinite(n) || n < 0 || n > 1) {
    err.value = '默认费率需为 0 到 1 的小数，如 0.2'
    return
  }
  savingDefault.value = true
  err.value = ''
  msg.value = ''
  try {
    const { data } = await api.put('/settings', { platform_default_agent_rate: text })
    if (data.code !== 0) throw new Error(data.message || '保存失败')
    platformDefaultRate.value = formatRate(data.data.platform_default_agent_rate)
    draftDefaultRate.value = platformDefaultRate.value
    msg.value = '平台直属下级默认费率已更新为 ' + platformDefaultRate.value
  } catch (e: any) {
    err.value = e?.response?.data?.message || e.message || '保存失败'
  } finally {
    savingDefault.value = false
  }
}

async function load() {
  loading.value = true
  err.value = ''
  try {
    const { data } = await api.get('/agents/manage', {
      params: {
        page: page.value,
        page_size: 20,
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

async function loadOptions() {
  const { data } = await api.get('/agents/options', { params: { active_only: 1 } })
  options.value = data.data || []
}

function openCreate() {
  editing.value = null
  form.value = { name: '', parent_id: '', status: '1', rate: '' }
  showForm.value = true
  msg.value = ''
  err.value = ''
  void loadOptions()
}

function openEdit(row: Row) {
  editing.value = row
  form.value = {
    name: row.name,
    parent_id: '',
    status: String(row.status),
    rate: row.rate != null && row.rate !== '' ? formatRate(row.rate) : '',
  }
  showForm.value = true
  msg.value = ''
  err.value = ''
}

function closeForm() {
  showForm.value = false
  editing.value = null
}

async function submitForm() {
  const name = form.value.name.trim()
  if (!name) {
    err.value = '请填写代理名称'
    return
  }
  const rateText = String(form.value.rate ?? '').trim()
  let rateValue: string | undefined
  if (rateText !== '') {
    const n = Number(rateText)
    if (!Number.isFinite(n) || n < 0 || n > 1) {
      err.value = '个人费率需为 0 到 1 之间的小数，如 0.2'
      return
    }
    rateValue = rateText
  } else if (!editing.value && form.value.parent_id) {
    err.value = '有上级的代理必须填写费率（不会自动使用平台默认费率）'
    return
  }
  saving.value = true
  err.value = ''
  msg.value = ''
  try {
    if (editing.value) {
      const body: Record<string, unknown> = {
        name,
        status: Number(form.value.status),
      }
      if (rateValue !== undefined) body.rate = rateValue
      const { data } = await api.put('/agents/' + editing.value.id, body)
      if (data.code !== 0) throw new Error(data.message || '更新失败')
      msg.value = '代理已更新'
    } else {
      const body: Record<string, unknown> = {
        name,
        status: Number(form.value.status),
      }
      if (rateValue !== undefined) body.rate = rateValue
      if (form.value.parent_id) body.parent_id = Number(form.value.parent_id)
      const { data } = await api.post('/agents', body)
      if (data.code !== 0) throw new Error(data.message || '创建失败')
      msg.value = form.value.parent_id
        ? '代理已创建'
        : '平台直属代理已创建（未填费率时默认 ' + platformDefaultRate.value + '）'
    }
    closeForm()
    await load()
  } catch (e: any) {
    err.value = e?.response?.data?.message || e.message || '保存失败'
  } finally {
    saving.value = false
  }
}

async function confirmStatus() {
  if (!confirmRow.value) return
  const row = confirmRow.value
  const next = row.status === 1 ? 0 : 1
  try {
    const { data } = await api.post(`/agents/${row.id}/status`, { status: next })
    if (data.code !== 0) throw new Error(data.message || '操作失败')
    msg.value = next === 1 ? '已启用' : '已停用'
    confirmRow.value = null
    await load()
  } catch (e: any) {
    err.value = e?.response?.data?.message || e.message || '操作失败'
    confirmRow.value = null
  }
}

onMounted(async () => {
  await Promise.all([loadSettings(), load()])
})
</script>

<template>
  <div class="space-y-4">
    <Card class="anim-fade-up !py-4">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div>
          <div class="section-title text-base">平台直属默认费率</div>
          <p class="mt-1 text-sm text-muted">
            管理员添加、且没有上级的代理，未填费率时默认使用
            <span class="font-medium text-accent">{{ platformDefaultRate }}</span>
            。有上级的新代理必须单独填写，且不能高于上级费率。
          </p>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <Input v-model="draftDefaultRate" class="w-36" placeholder="如 0.2" />
          <Button size="sm" :disabled="savingDefault" @click="saveDefaultRate">
            {{ savingDefault ? '保存中…' : '保存默认费率' }}
          </Button>
        </div>
      </div>
    </Card>

    <Card class="flex flex-wrap items-center justify-between gap-3 !py-4 anim-fade-up" style="animation-delay: 0.05s">
      <div class="text-sm text-muted">共 {{ total }} 名代理 · 代理区分看费率，不再展示普通/银牌/金牌</div>
      <div class="flex flex-wrap items-center gap-2">
        <div class="w-44 shrink-0">
          <Input v-model="keyword" placeholder="搜索名称" @keyup.enter="load" />
        </div>
        <select
          v-model="status"
          class="h-11 shrink-0 rounded-xl border border-[rgba(74,120,124,0.16)] bg-white px-3 text-sm"
          @change="load"
        >
          <option value="">全部状态</option>
          <option value="1">启用</option>
          <option value="0">停用</option>
        </select>
        <Button size="sm" variant="outline" class="shrink-0" @click="load">查询</Button>
        <Button size="sm" class="shrink-0" @click="openCreate">新增代理</Button>
      </div>
    </Card>

    <div v-if="msg" class="text-sm text-[#2f6a4a]">{{ msg }}</div>
    <div v-if="err" class="text-sm text-[#9a4a40]">{{ err }}</div>

    <Card :eave="false" class="!p-0 overflow-hidden anim-fade-up" style="animation-delay: 0.06s">
      <DataTable :key="tableKey" :columns="columns" :data="rows" :loading="loading" />
    </Card>

    <div
      v-if="showForm"
      class="fixed inset-0 z-40 flex items-center justify-center bg-[rgba(30,45,50,0.28)] p-4 backdrop-blur-[2px]"
      @click.self="closeForm"
    >
      <Card class="w-full max-w-md !shadow-[0_20px_50px_rgba(74,120,124,0.18)]">
        <div class="section-title mb-4 text-base">{{ editing ? '编辑代理' : '新增代理' }}</div>
        <div class="space-y-3">
          <Input v-model="form.name" placeholder="代理名称" />
          <select
            v-if="!editing"
            v-model="form.parent_id"
            class="h-11 w-full rounded-xl border border-[rgba(74,120,124,0.16)] bg-white px-3 text-sm"
          >
            <option value="">上级：平台直属（无上级，默认费率 {{ platformDefaultRate }}）</option>
            <option v-for="o in options" :key="o.id" :value="String(o.id)">
              {{ o.name }}（费率 {{ formatRate(o.rate) }} · L{{ o.level }}）
            </option>
          </select>
          <Input
            v-model="form.rate"
            :placeholder="
              !editing && !form.parent_id
                ? '个人费率（可空，空则用平台默认 ' + platformDefaultRate + '）'
                : '个人费率，如 0.2（有上级时必填，且 ≤ 上级）'
            "
          />
          <select v-model="form.status" class="h-11 w-full rounded-xl border border-[rgba(74,120,124,0.16)] bg-white px-3 text-sm">
            <option value="1">启用</option>
            <option value="0">停用</option>
          </select>
          <div class="flex justify-end gap-2 pt-2">
            <Button variant="outline" size="sm" @click="closeForm">取消</Button>
            <Button size="sm" :disabled="saving" @click="submitForm">{{ saving ? '提交中…' : '确定' }}</Button>
          </div>
        </div>
      </Card>
    </div>

    <div
      v-if="confirmRow"
      class="fixed inset-0 z-40 flex items-center justify-center bg-[rgba(30,45,50,0.28)] p-4 backdrop-blur-[2px]"
      @click.self="confirmRow = null"
    >
      <Card class="w-full max-w-sm">
        <div class="section-title mb-3 text-base">确认{{ confirmRow.status === 1 ? '停用' : '启用' }}</div>
        <p class="mb-4 text-sm text-muted">
          确定{{ confirmRow.status === 1 ? '停用' : '启用' }}代理「{{ confirmRow.name }}」？
          <span v-if="confirmRow.status === 1">停用不会删除数据，有下级也可停用。</span>
        </p>
        <div class="flex justify-end gap-2">
          <Button variant="outline" size="sm" @click="confirmRow = null">取消</Button>
          <Button size="sm" @click="confirmStatus">确认</Button>
        </div>
      </Card>
    </div>
  </div>
</template>
