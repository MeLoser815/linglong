<script setup lang="ts">
import { computed, h, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import type { ColumnDef } from '@tanstack/vue-table'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import DataTable from '@/components/DataTable.vue'
import api from '@/lib/api'
import { formatRate } from '@/lib/utils'
import { discountInputError, formatDiscount, tgInputError } from '@/lib/discount'

type Row = {
  id: number
  name: string
  contact_name: string
  contact_phone: string
  commission_mode: string
  markup_rate: string | number | null
  effective_markup: string
  markup_source: string
  product_count: number
  tg_account?: string | null
  discount_percent?: string | number | null
  status: number
  created_at: string
}

const router = useRouter()
const loading = ref(true)
const rows = ref<Row[]>([])
const total = ref(0)
const keyword = ref('')
const tableKey = ref(0)
const msg = ref('')
const err = ref('')

const globalMarkup = ref('0.3')
const draftGlobal = ref('0.3')
const savingGlobal = ref(false)

const showForm = ref(false)
const form = ref({
  name: '',
  contact_name: '',
  contact_phone: '',
  commission_mode: 'agent',
  markup_rate: '',
  tg_account: '',
  discount_percent: '',
})
const saving = ref(false)

const markupTarget = ref<Row | null>(null)
const markupDraft = ref('')
const markupFollow = ref(false)

const columns = computed<ColumnDef<Row>[]>(() => [
  { accessorKey: 'id', header: 'ID' },
  { accessorKey: 'name', header: '供货商' },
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
    cell: ({ row }) => formatDiscount(row.original.discount_percent),
  },
  {
    accessorKey: 'effective_markup',
    header: '生效加价',
    cell: ({ row }) => {
      const src = row.original.markup_source === 'merchant_markup' ? '单独' : '统一'
      return h('div', { class: 'space-y-0.5' }, [
        h('div', { class: 'font-medium text-[#1e2d32]' }, formatRate(row.original.effective_markup)),
        h('div', { class: 'text-[11px] text-muted' }, src),
      ])
    },
  },
  {
    accessorKey: 'product_count',
    header: '商品',
    cell: ({ row }) => row.original.product_count || 0,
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
            class: 'rounded-lg border border-[rgba(74,120,124,0.2)] bg-white px-2.5 py-1 text-xs text-[#4a787c]',
            onClick: () => openMarkup(row.original),
          },
          '单独加价',
        ),
        h(
          'button',
          {
            class: 'rounded-lg border border-[rgba(74,120,124,0.2)] bg-white px-2.5 py-1 text-xs text-[#4a787c]',
            onClick: () => router.push('/merchants/' + row.original.id + '/products'),
          },
          '商品/定价',
        ),
      ]),
  },
])

async function loadSettings() {
  const { data } = await api.get('/settings')
  globalMarkup.value = formatRate(data.data.global_markup_rate)
  draftGlobal.value = globalMarkup.value
}

async function load() {
  loading.value = true
  err.value = ''
  try {
    const { data } = await api.get('/merchants', {
      params: { keyword: keyword.value || undefined, page: 1, page_size: 50 },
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

async function saveGlobal() {
  const text = draftGlobal.value.trim()
  const n = Number(text)
  if (!Number.isFinite(n) || n < 0 || n > 1) {
    err.value = '统一加价需为 0 到 1 的小数，如 0.3'
    return
  }
  savingGlobal.value = true
  err.value = ''
  msg.value = ''
  try {
    const { data } = await api.put('/settings', { global_markup_rate: text })
    if (data.code !== 0) throw new Error(data.message || '保存失败')
    globalMarkup.value = formatRate(data.data.global_markup_rate)
    draftGlobal.value = globalMarkup.value
    msg.value = '统一加价已更新为 ' + globalMarkup.value + '（无单独加价的供货商会跟随）'
    await load()
  } catch (e: any) {
    err.value = e?.response?.data?.message || e.message || '保存失败'
  } finally {
    savingGlobal.value = false
  }
}

function openCreate() {
  form.value = { name: '', contact_name: '', contact_phone: '', commission_mode: 'agent', markup_rate: '', tg_account: '', discount_percent: '' }
  showForm.value = true
  err.value = ''
  msg.value = ''
}

async function submitCreate() {
  const name = form.value.name.trim()
  const contact_name = form.value.contact_name.trim()
  const contact_phone = form.value.contact_phone.trim()
  if (!name || !contact_name || !contact_phone) {
    err.value = '请填写供货商名称、联系人和电话'
    return
  }
  if (form.value.tg_account.trim()) {
    const e = tgInputError(form.value.tg_account)
    if (e) { err.value = e; return }
  }
  if (form.value.discount_percent.trim()) {
    const e = discountInputError(form.value.discount_percent)
    if (e) { err.value = e; return }
  }
  saving.value = true
  err.value = ''
  msg.value = ''
  try {
    const body: Record<string, unknown> = {
      name,
      contact_name,
      contact_phone,
      commission_mode: form.value.commission_mode,
    }
    if (form.value.markup_rate.trim()) body.markup_rate = form.value.markup_rate.trim()
    if (form.value.tg_account.trim()) body.tg_account = form.value.tg_account.trim()
    if (form.value.discount_percent.trim()) body.discount_percent = form.value.discount_percent.trim().replace(/%$/, '').trim()
    const { data } = await api.post('/merchants', body)
    if (data.code !== 0) throw new Error(data.message || '创建失败')
    msg.value = '已手动添加供货商「' + name + '」（无需审核）'
    showForm.value = false
    await load()
  } catch (e: any) {
    err.value = e?.response?.data?.message || e.message || '创建失败'
  } finally {
    saving.value = false
  }
}

function openMarkup(row: Row) {
  markupTarget.value = row
  markupFollow.value = row.markup_source !== 'merchant_markup'
  markupDraft.value = row.markup_source === 'merchant_markup' ? formatRate(row.markup_rate) : ''
}

async function saveMarkup() {
  if (!markupTarget.value) return
  saving.value = true
  err.value = ''
  msg.value = ''
  try {
    const body = markupFollow.value
      ? { clear_markup: true }
      : { markup_rate: markupDraft.value.trim() }
    const { data } = await api.post('/merchants/' + markupTarget.value.id + '/markup', body)
    if (data.code !== 0) throw new Error(data.message || '保存失败')
    msg.value = markupFollow.value
      ? '已清除单独加价，跟随统一加价 ' + globalMarkup.value
      : '已设置单独加价'
    markupTarget.value = null
    await load()
  } catch (e: any) {
    err.value = e?.response?.data?.message || e.message || '保存失败'
  } finally {
    saving.value = false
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
          <div class="section-title text-base">统一加价</div>
          <p class="mt-1 text-sm text-muted">
            所有未设置单独加价的供货商默认使用此值。当前生效
            <span class="font-medium text-accent">{{ globalMarkup }}</span>
            （默认 0.3，即加价 30%）。有指定价格的商品不受影响。
          </p>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <Input v-model="draftGlobal" class="w-36" placeholder="如 0.3" />
          <Button size="sm" :disabled="savingGlobal" @click="saveGlobal">{{ savingGlobal ? '保存中…' : '保存统一加价' }}</Button>
        </div>
      </div>
    </Card>

    <Card class="flex flex-wrap items-center justify-between gap-3 !py-4 anim-fade-up" style="animation-delay: 0.05s">
      <div>
        <div class="text-sm text-muted">共 {{ total }} 家供货商 · 手动添加无需审核</div>
        <p v-if="msg" class="mt-1 text-sm text-[#3f7a5c]">{{ msg }}</p>
        <p v-if="err" class="mt-1 text-sm text-[#b45a4e]">{{ err }}</p>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <Input v-model="keyword" class="max-w-xs" placeholder="搜索供货商名称/电话" @keyup.enter="load" />
        <Button variant="outline" size="sm" @click="load">刷新</Button>
        <Button size="sm" @click="openCreate">手动添加</Button>
      </div>
    </Card>

    <Card :eave="false" class="!p-0 overflow-hidden anim-fade-up" style="animation-delay: 0.08s">
      <DataTable :key="tableKey" :columns="columns" :data="rows" :loading="loading" />
    </Card>

    <div
      v-if="showForm"
      class="fixed inset-0 z-40 flex items-center justify-center bg-[rgba(30,45,50,0.28)] p-4 backdrop-blur-[2px]"
      @click.self="showForm = false"
    >
      <Card class="w-full max-w-md">
        <div class="section-title mb-3 text-base">手动添加供货商</div>
        <div class="space-y-3.5">
          <div class="field-row">
            <label class="field-label" for="create-name">供货商名称</label>
            <div class="min-w-0 flex-1"><Input id="create-name" v-model="form.name" placeholder="请输入供货商名称" /></div>
          </div>
          <div class="field-row">
            <label class="field-label" for="create-contact">联系人</label>
            <div class="min-w-0 flex-1"><Input id="create-contact" v-model="form.contact_name" placeholder="请输入联系人姓名" /></div>
          </div>
          <div class="field-row">
            <label class="field-label" for="create-phone">联系电话</label>
            <div class="min-w-0 flex-1"><Input id="create-phone" v-model="form.contact_phone" placeholder="请输入联系电话" /></div>
          </div>
          <div class="field-row">
            <label class="field-label" for="create-tg">TG 号</label>
            <div class="min-w-0 flex-1"><Input id="create-tg" v-model="form.tg_account" placeholder="可选，如 @your_tg" /></div>
          </div>
          <div class="field-row">
            <label class="field-label" for="create-discount">优惠比例</label>
            <div class="relative min-w-0 flex-1">
              <Input id="create-discount" v-model="form.discount_percent" class="pr-20" placeholder="可选，0–100，如 50" />
              <span
                v-if="form.discount_percent.trim() && !discountInputError(form.discount_percent)"
                class="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-xs font-medium text-[#3f7a5c]"
              >{{ formatDiscount(form.discount_percent.trim().replace(/%$/, '')) }}</span>
            </div>
          </div>
          <div class="field-row">
            <label class="field-label" for="create-markup">单独加价</label>
            <div class="min-w-0 flex-1"><Input id="create-markup" v-model="form.markup_rate" placeholder="可空，空则跟随统一加价" /></div>
          </div>
          <div class="flex justify-end gap-2 pt-2">
            <Button variant="outline" size="sm" @click="showForm = false">取消</Button>
            <Button size="sm" :disabled="saving" @click="submitCreate">{{ saving ? '提交中…' : '确定添加' }}</Button>
          </div>
        </div>
      </Card>
    </div>

    <div
      v-if="markupTarget"
      class="fixed inset-0 z-40 flex items-center justify-center bg-[rgba(30,45,50,0.28)] p-4 backdrop-blur-[2px]"
      @click.self="markupTarget = null"
    >
      <Card class="w-full max-w-md">
        <div class="section-title mb-3 text-base">单独加价 · {{ markupTarget.name }}</div>
        <label class="mb-3 flex items-center gap-2 text-sm text-foreground">
          <input v-model="markupFollow" type="checkbox" class="rounded border-[rgba(74,120,124,0.3)]" />
          跟随统一加价（当前 {{ globalMarkup }}）
        </label>
        <Input v-if="!markupFollow" v-model="markupDraft" placeholder="单独加价，如 0.25" />
        <p class="mt-2 text-xs text-muted">售价优先级：商品指定价格 &gt; 单独加价 &gt; 统一加价</p>
        <div class="mt-4 flex justify-end gap-2">
          <Button variant="outline" size="sm" @click="markupTarget = null">取消</Button>
          <Button size="sm" :disabled="saving" @click="saveMarkup">保存</Button>
        </div>
      </Card>
    </div>
  </div>
</template>

<style scoped>
.field-row {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}
.field-label {
  width: 5.5rem;
  flex-shrink: 0;
  text-align: right;
  font-size: 0.875rem;
  font-weight: 500;
  letter-spacing: 0.04em;
  color: #3d5c60;
  white-space: nowrap;
}
</style>
