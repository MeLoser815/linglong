<script setup lang="ts">
import { h, onMounted, ref } from 'vue'
import type { ColumnDef } from '@tanstack/vue-table'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import DataTable from '@/components/DataTable.vue'
import api from '@/lib/api'

type AgentOpt = {
  id: number
  name: string
  username?: string
  level: number
  rate?: number | string
  parent_id?: number | null
  status: number
  path: string
}
type Preview = {
  agent_id: number
  agent_name: string
  agent_rate: number | string
  old_parent_id?: number | null
  old_parent_name: string
  new_parent_id?: number | null
  new_parent_name: string
  new_parent_username?: string
  new_parent_rate?: number | string | null
  rate_satisfied: boolean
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
const migrateToTop = ref(false)
const parentUsername = ref('')
const parentInviteCode = ref('')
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

const fmtRate = (v: number | string | null | undefined) => {
  if (v === null || v === undefined || v === '') return '—'
  const n = Number(v)
  return Number.isFinite(n) ? (n * 100).toFixed(2) + '%' : '—'
}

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

function buildBody() {
  const body: Record<string, unknown> = {
    agent_id: Number(agentId.value),
    migrate_to_top: migrateToTop.value,
  }
  if (!migrateToTop.value) {
    body.parent_username = parentUsername.value.trim()
    body.parent_invite_code = parentInviteCode.value.trim()
  }
  return body
}

async function doPreview() {
  err.value = ''
  msg.value = ''
  preview.value = null
  if (!agentId.value) {
    err.value = '请选择要迁移的代理'
    return
  }
  if (!migrateToTop.value) {
    if (!parentUsername.value.trim() || !parentInviteCode.value.trim()) {
      err.value = '请同时填写上级账号和上级邀请码'
      return
    }
  }
  loadingPreview.value = true
  try {
    const { data } = await api.post('/agent-migrations/preview', buildBody())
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
    const { data } = await api.post('/agent-migrations', buildBody())
    if (data.code !== 0) throw new Error(data.message || '迁移失败')
    msg.value =
      '迁移成功：' +
      data.data.agent_name +
      ' → ' +
      data.data.new_parent_name +
      '，影响下级 ' +
      data.data.affected_descendants +
      ' 人'
    showConfirm.value = false
    preview.value = null
    await Promise.all([loadOptions(), loadHistory()])
  } catch (e: any) {
    err.value = e?.response?.data?.message || e.message || '迁移失败'
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await Promise.all([loadOptions(), loadHistory()])
})
</script>

<template>
  <div class="space-y-5">
    <Card class="!py-4 anim-fade-up">
      <div class="text-sm text-muted">
        指定新上级时需同时填写上级登录账号与其已开启的邀请码；新上级费率须大于或等于被迁移代理的费率。也可单独选择迁为顶级。历史佣金不重算。
      </div>
    </Card>

    <Card class="anim-fade-up">
      <div class="section-title mb-4 text-base">发起迁移</div>
      <div class="grid gap-3 md:grid-cols-2">
        <label class="grid gap-1 text-sm">
          <span class="text-muted">要迁移的代理</span>
          <select v-model="agentId" class="h-11 w-full rounded-xl border border-[rgba(74,120,124,0.16)] bg-white px-3 text-sm">
            <option value="">请选择</option>
            <option v-for="o in options" :key="o.id" :value="String(o.id)">
              #{{ o.id }} {{ o.name }}{{ o.username ? '（' + o.username + '）' : '' }} · {{ fmtRate(o.rate) }}
            </option>
          </select>
        </label>
        <div class="grid gap-2 text-sm">
          <span class="text-muted">迁移目标</span>
          <label class="flex items-center gap-2">
            <input v-model="migrateToTop" type="radio" :value="false" class="accent-[#4a787c]" />
            迁到指定上级（需账号 + 邀请码）
          </label>
          <label class="flex items-center gap-2">
            <input v-model="migrateToTop" type="radio" :value="true" class="accent-[#4a787c]" />
            迁为顶级（无需邀请码）
          </label>
        </div>
        <template v-if="!migrateToTop">
          <label class="grid gap-1 text-sm">
            <span class="text-muted">上级账号</span>
            <Input v-model="parentUsername" placeholder="上级代理的登录用户名，如 agent01" />
          </label>
          <label class="grid gap-1 text-sm">
            <span class="text-muted">上级邀请码</span>
            <Input v-model="parentInviteCode" placeholder="上级已开启的邀请码" />
          </label>
        </template>
      </div>
      <div class="mt-4 flex flex-wrap gap-2">
        <Button :disabled="loadingPreview" @click="doPreview">{{ loadingPreview ? '预览中…' : '预览影响' }}</Button>
        <Button variant="outline" :disabled="!preview" @click="askExecute">确认迁移</Button>
      </div>
      <div v-if="err" class="mt-3 text-sm text-[#9a4a40]">{{ err }}</div>
      <div v-if="msg" class="mt-3 text-sm text-[#2f6a4a]">{{ msg }}</div>
      <div v-if="preview" class="mt-4 rounded-2xl border border-[rgba(74,120,124,0.12)] bg-[rgba(255,255,255,0.72)] p-4">
        <div class="mb-2 text-sm font-medium tracking-[0.08em]">迁移预览</div>
        <div class="grid gap-2 text-sm md:grid-cols-2">
          <div>代理：<span class="font-medium">{{ preview.agent_name }}</span></div>
          <div>代理费率：<span class="font-medium">{{ fmtRate(preview.agent_rate) }}</span></div>
          <div>当前上级：{{ preview.old_parent_name || '（顶级）' }}</div>
          <div>
            新上级：{{ preview.new_parent_name || '（顶级）' }}
            <span v-if="preview.new_parent_username" class="text-muted">（{{ preview.new_parent_username }}）</span>
          </div>
          <div>新上级费率：{{ fmtRate(preview.new_parent_rate) }}</div>
          <div>
            费率条件：
            <Badge :tone="preview.rate_satisfied ? 'success' : 'danger'">{{ preview.rate_satisfied ? '满足（上级 ≥ 自己）' : '不满足' }}</Badge>
          </div>
          <div>新层级：<Badge tone="info">L{{ preview.new_level }}</Badge></div>
          <div class="md:col-span-2">
            将一并调整层级的下级数量：
            <span class="font-semibold text-[#4a787c]">{{ preview.affected_descendants }}</span>
          </div>
        </div>
      </div>
    </Card>

    <Card :eave="false" class="!p-0 overflow-hidden anim-fade-up" style="animation-delay: 0.1s">
      <div class="border-b border-[rgba(74,120,124,0.08)] px-4 py-3 text-sm text-muted">迁移记录 · 共 {{ histTotal }} 条</div>
      <DataTable :key="histKey" :columns="histColumns" :data="history" :loading="histLoading" />
    </Card>

    <div
      v-if="showConfirm && preview"
      class="fixed inset-0 z-40 flex items-center justify-center bg-[rgba(30,45,50,0.28)] p-4 backdrop-blur-[2px]"
      @click.self="showConfirm = false"
    >
      <Card class="w-full max-w-md">
        <div class="section-title mb-3 text-base">确认上级迁移</div>
        <p class="mb-2 text-sm text-foreground">
          将「{{ preview.agent_name }}」从 {{ preview.old_parent_name || '（顶级）' }} 迁至 {{ preview.new_parent_name || '（顶级）' }}。
        </p>
        <p class="mb-1 text-sm text-muted">代理费率 {{ fmtRate(preview.agent_rate) }}，新上级费率 {{ fmtRate(preview.new_parent_rate) }}。</p>
        <p class="mb-4 text-sm text-muted">影响下级 {{ preview.affected_descendants }} 人，历史佣金不重算。</p>
        <div class="flex justify-end gap-2">
          <Button variant="outline" size="sm" @click="showConfirm = false">取消</Button>
          <Button size="sm" :disabled="submitting" @click="execute">{{ submitting ? '提交中…' : '确认迁移' }}</Button>
        </div>
      </Card>
    </div>
  </div>
</template>
