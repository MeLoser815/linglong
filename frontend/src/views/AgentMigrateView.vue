<script setup lang="ts">
import { computed, h, onMounted, ref } from 'vue'
import type { ColumnDef } from '@tanstack/vue-table'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import DataTable from '@/components/DataTable.vue'
import api from '@/lib/api'

type AgentOpt = { id: number; name: string; level: number; parent_id?: number | null; status: number; path: string }
type Preview = {
  agent_id: number
  agent_name: string
  old_parent_id?: number | null
  old_parent_name: string
  new_parent_id?: number | null
  new_parent_name: string
  affected_descendants: number
  new_level: number
}
type Hist = {
  id: number
  agent_name: string
  old_parent_name: string
  new_parent_name: string
  operator_name: string
  affected_descendants: number
  created_at: string
}

const options = ref<AgentOpt[]>([])
const agentId = ref('')
const newParentId = ref('')
const preview = ref<Preview | null>(null)
const loadingPreview = ref(false)
const submitting = ref(false)
const msg = ref('')
const err = ref('')
const showConfirm = ref(false)

const history = ref<Hist[]>([])
const histTotal = ref(0)
const histLoading = ref(true)
const histKey = ref(0)

const parentOptions = computed(() => options.value.filter((o) => String(o.id) !== agentId.value))

const histColumns: ColumnDef<Hist>[] = [
  { accessorKey: 'id', header: 'ID' },
  { accessorKey: 'agent_name', header: '代理' },
  { accessorKey: 'old_parent_name', header: '原上级' },
  { accessorKey: 'new_parent_name', header: '新上级' },
  {
    accessorKey: 'affected_descendants',
    header: '影响下级',
    cell: ({ row }) => h(Badge, { tone: 'info' }, () => String(row.original.affected_descendants)),
  },
  { accessorKey: 'operator_name', header: '操作人' },
  {
    accessorKey: 'created_at',
    header: '时间',
    cell: ({ row }) => new Date(row.original.created_at).toLocaleString('zh-CN'),
  },
]

async function loadOptions() {
  const { data } = await api.get('/agents/options')
  options.value = data.data || []
}

async function loadHistory() {
  histLoading.value = true
  try {
    const { data } = await api.get('/agent-migrations', { params: { page: 1, page_size: 20 } })
    history.value = data.data.list || []
    histTotal.value = data.data.total || 0
    histKey.value++
  } finally {
    histLoading.value = false
  }
}

async function doPreview() {
  err.value = ''
  msg.value = ''
  preview.value = null
  if (!agentId.value) {
    err.value = '请选择要迁移的代理'
    return
  }
  loadingPreview.value = true
  try {
    const body: Record<string, unknown> = { agent_id: Number(agentId.value), new_parent_id: null }
    if (newParentId.value) body.new_parent_id = Number(newParentId.value)
    const { data } = await api.post('/agent-migrations/preview', body)
    if (data.code !== 0) throw new Error(data.message || '预览失败')
    preview.value = data.data
  } catch (e: any) {
    err.value = e?.response?.data?.message || e.message || '预览失败'
  } finally {
    loadingPreview.value = false
  }
}

function askExecute() {
  if (!preview.value) {
    err.value = '请先预览迁移影响'
    return
  }
  showConfirm.value = true
}

async function execute() {
  if (!preview.value) return
  submitting.value = true
  err.value = ''
  msg.value = ''
  try {
    const body: Record<string, unknown> = {
      agent_id: preview.value.agent_id,
      new_parent_id: preview.value.new_parent_id ?? null,
    }
    const { data } = await api.post('/agent-migrations', body)
    if (data.code !== 0) throw new Error(data.message || '迁移失败')
    msg.value = '迁移成功：' + data.data.agent_name + ' → ' + data.data.new_parent_name + '，影响下级 ' + data.data.affected_descendants + ' 人'
    showConfirm.value = false
    preview.value = null
    await Promise.all([loadOptions(), loadHistory()])
  } catch (e: any) {
    err.value = e?.response?.data?.message || e.message || '迁移失败'
    showConfirm.value = false
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await Promise.all([loadOptions(), loadHistory()])
})
</script>

<template>
  <div class="space-y-4">
    <Card class="!py-4 anim-fade-up">
      <div class="text-sm text-muted">将代理挂到新上级（或顶级）。禁止迁到自己或自己的下级。历史佣金流水不重算。</div>
    </Card>

    <Card class="anim-fade-up" style="animation-delay: 0.05s">
      <div class="section-title mb-4 text-base">发起迁移</div>
      <div class="grid gap-3 md:grid-cols-2">
        <div>
          <div class="mb-1.5 text-xs tracking-[0.08em] text-muted">要迁移的代理</div>
          <select v-model="agentId" class="h-11 w-full rounded-xl border border-[rgba(74,120,124,0.16)] bg-white px-3 text-sm" @change="preview = null">
            <option value="">请选择代理</option>
            <option v-for="o in options" :key="o.id" :value="String(o.id)">{{ o.name }}（L{{ o.level }}）</option>
          </select>
        </div>
        <div>
          <div class="mb-1.5 text-xs tracking-[0.08em] text-muted">新上级</div>
          <select v-model="newParentId" class="h-11 w-full rounded-xl border border-[rgba(74,120,124,0.16)] bg-white px-3 text-sm" @change="preview = null">
            <option value="">顶级（无上级）</option>
            <option v-for="o in parentOptions" :key="o.id" :value="String(o.id)">{{ o.name }}（L{{ o.level }}）</option>
          </select>
        </div>
      </div>
      <div class="mt-4 flex flex-wrap gap-2">
        <Button size="sm" variant="outline" :disabled="loadingPreview" @click="doPreview">{{ loadingPreview ? '预览中…' : '预览影响' }}</Button>
        <Button size="sm" :disabled="!preview || submitting" @click="askExecute">执行迁移</Button>
      </div>
      <div v-if="err" class="mt-3 text-sm text-[#9a4a40]">{{ err }}</div>
      <div v-if="msg" class="mt-3 text-sm text-[#2f6a4a]">{{ msg }}</div>

      <div v-if="preview" class="mt-5 rounded-2xl border border-[rgba(74,120,124,0.12)] bg-[rgba(238,244,243,0.45)] p-4">
        <div class="mb-2 text-sm font-medium tracking-[0.08em]">迁移预览</div>
        <div class="grid gap-2 text-sm md:grid-cols-2">
          <div>代理：<span class="font-medium">{{ preview.agent_name }}</span></div>
          <div>新层级：<Badge tone="info">L{{ preview.new_level }}</Badge></div>
          <div>当前上级：{{ preview.old_parent_name || '（顶级）' }}</div>
          <div>新上级：{{ preview.new_parent_name || '（顶级）' }}</div>
          <div class="md:col-span-2">将一并调整层级的下级数量：<span class="font-semibold text-[#4a787c]">{{ preview.affected_descendants }}</span></div>
        </div>
      </div>
    </Card>

    <Card :eave="false" class="!p-0 overflow-hidden anim-fade-up" style="animation-delay: 0.1s">
      <div class="border-b border-[rgba(74,120,124,0.08)] px-4 py-3 text-sm text-muted">迁移记录 · 共 {{ histTotal }} 条</div>
      <DataTable :key="histKey" :columns="histColumns" :data="history" :loading="histLoading" />
    </Card>

    <div v-if="showConfirm && preview" class="fixed inset-0 z-40 flex items-center justify-center bg-[rgba(30,45,50,0.28)] p-4 backdrop-blur-[2px]" @click.self="showConfirm = false">
      <Card class="w-full max-w-md">
        <div class="section-title mb-3 text-base">确认上级迁移</div>
        <p class="mb-2 text-sm text-foreground">将「{{ preview.agent_name }}」从 {{ preview.old_parent_name || '（顶级）' }} 迁至 {{ preview.new_parent_name || '（顶级）' }}。</p>
        <p class="mb-4 text-sm text-muted">影响下级 {{ preview.affected_descendants }} 人，历史佣金不重算。</p>
        <div class="flex justify-end gap-2">
          <Button variant="outline" size="sm" @click="showConfirm = false">取消</Button>
          <Button size="sm" :disabled="submitting" @click="execute">{{ submitting ? '提交中…' : '确认迁移' }}</Button>
        </div>
      </Card>
    </div>
  </div>
</template>
