<script setup lang="ts">
import { computed, h, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { ColumnDef } from '@tanstack/vue-table'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import DataTable from '@/components/DataTable.vue'
import api from '@/lib/api'
import { formatRate } from '@/lib/utils'

type Product = {
  id: number
  name: string
  cost_price: string | number
  specified_price: string | number | null
  sell_price: string | number
  price_source: string
  effective_markup: string | number
  status: number
}

type Merchant = {
  id: number
  name: string
  effective_markup: string
  markup_source: string
}

const route = useRoute()
const router = useRouter()
const merchantId = computed(() => Number(route.params.id))
const merchant = ref<Merchant | null>(null)
const loading = ref(true)
const rows = ref<Product[]>([])
const total = ref(0)
const tableKey = ref(0)
const msg = ref('')
const err = ref('')

const showForm = ref(false)
const editing = ref<Product | null>(null)
const form = ref({ name: '', cost_price: '', specified_price: '', clear_specified: false })
const saving = ref(false)

const sourceLabel: Record<string, string> = {
  specified: '指定售价',
  merchant_markup: '单独加价',
  global_markup: '统一加价',
}

const columns = computed<ColumnDef<Product>[]>(() => [
  { accessorKey: 'id', header: 'ID' },
  { accessorKey: 'name', header: '商品' },
  {
    accessorKey: 'cost_price',
    header: '供货价',
    cell: ({ row }) => Number(row.original.cost_price).toFixed(2),
  },
  {
    accessorKey: 'specified_price',
    header: '指定售价',
    cell: ({ row }) =>
      row.original.specified_price == null || row.original.specified_price === ''
        ? '—'
        : Number(row.original.specified_price).toFixed(2),
  },
  {
    accessorKey: 'sell_price',
    header: '售价',
    cell: ({ row }) =>
      h('div', { class: 'space-y-0.5' }, [
        h('div', { class: 'font-medium text-accent' }, Number(row.original.sell_price).toFixed(2)),
        h('div', { class: 'text-[11px] text-muted' }, sourceLabel[row.original.price_source] || row.original.price_source),
      ]),
  },
  {
    accessorKey: 'effective_markup',
    header: '加价',
    cell: ({ row }) =>
      row.original.price_source === 'specified' ? '—' : formatRate(row.original.effective_markup),
  },
  {
    id: 'actions',
    header: '操作',
    cell: ({ row }) =>
      h(
        'button',
        {
          class: 'rounded-lg border border-[rgba(74,120,124,0.2)] bg-white px-2.5 py-1 text-xs text-[#4a787c]',
          onClick: () => openEdit(row.original),
        },
        '编辑/指定价格',
      ),
  },
])

async function loadMerchant() {
  const { data } = await api.get('/merchants/' + merchantId.value)
  merchant.value = data.data
}

async function load() {
  loading.value = true
  err.value = ''
  try {
    const { data } = await api.get('/merchants/' + merchantId.value + '/products', {
      params: { page: 1, page_size: 50 },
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

function openCreate() {
  editing.value = null
  form.value = { name: '', cost_price: '', specified_price: '', clear_specified: false }
  showForm.value = true
}

function openEdit(p: Product) {
  editing.value = p
  form.value = {
    name: p.name,
    cost_price: String(p.cost_price),
    specified_price: p.specified_price == null ? '' : String(p.specified_price),
    clear_specified: false,
  }
  showForm.value = true
}

async function submit() {
  const name = form.value.name.trim()
  const cost = form.value.cost_price.trim()
  if (!name || !cost) {
    err.value = '请填写商品名称和供货价'
    return
  }
  saving.value = true
  err.value = ''
  msg.value = ''
  try {
    if (editing.value) {
      const body: Record<string, unknown> = {
        name,
        cost_price: cost,
      }
      if (form.value.clear_specified) {
        body.clear_specified = true
      } else {
        body.specified_price = form.value.specified_price.trim()
      }
      const { data } = await api.put(
        '/merchants/' + merchantId.value + '/products/' + editing.value.id,
        body,
      )
      if (data.code !== 0) throw new Error(data.message || '更新失败')
      msg.value = '商品已更新'
    } else {
      const body: Record<string, unknown> = { name, cost_price: cost }
      if (form.value.specified_price.trim()) body.specified_price = form.value.specified_price.trim()
      const { data } = await api.post('/merchants/' + merchantId.value + '/products', body)
      if (data.code !== 0) throw new Error(data.message || '创建失败')
      msg.value = '商品已添加'
    }
    showForm.value = false
    await load()
  } catch (e: any) {
    err.value = e?.response?.data?.message || e.message || '保存失败'
  } finally {
    saving.value = false
  }
}

watch(
  () => route.params.id,
  async () => {
    await loadMerchant()
    await load()
  },
)

onMounted(async () => {
  await loadMerchant()
  await load()
})
</script>

<template>
  <div class="space-y-4">
    <Card class="flex flex-wrap items-center justify-between gap-3 !py-4 anim-fade-up">
      <div>
        <button class="mb-2 text-xs tracking-[0.08em] text-muted hover:text-foreground" @click="router.push('/merchants')">
          ← 返回供货商列表
        </button>
        <div class="text-lg font-semibold tracking-[0.08em] text-[#1e2d32]">
          {{ merchant?.name || '供货商' }} · 商品与指定价格
        </div>
        <p class="mt-1 text-sm text-muted">
          生效加价
          <span class="font-medium text-accent">{{ merchant ? formatRate(merchant.effective_markup) : '—' }}</span>
          （{{ merchant?.markup_source === 'merchant_markup' ? '单独' : '统一' }}）·
          售价优先取指定价格，否则供货价 × (1 + 加价)
        </p>
        <p v-if="msg" class="mt-1 text-sm text-[#3f7a5c]">{{ msg }}</p>
        <p v-if="err" class="mt-1 text-sm text-[#b45a4e]">{{ err }}</p>
      </div>
      <Button size="sm" @click="openCreate">添加商品</Button>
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
        <div class="section-title mb-3 text-base">{{ editing ? '编辑商品' : '添加商品' }}</div>
        <div class="space-y-3">
          <Input v-model="form.name" placeholder="商品名称" />
          <Input v-model="form.cost_price" placeholder="供货价，如 100.00" />
          <Input v-model="form.specified_price" placeholder="指定售价（可空，空则按加价计算）" :disabled="form.clear_specified" />
          <label v-if="editing" class="flex items-center gap-2 text-sm text-foreground">
            <input v-model="form.clear_specified" type="checkbox" class="rounded border-[rgba(74,120,124,0.3)]" />
            清除指定售价，改回按加价计算
          </label>
          <div class="flex justify-end gap-2 pt-2">
            <Button variant="outline" size="sm" @click="showForm = false">取消</Button>
            <Button size="sm" :disabled="saving" @click="submit">{{ saving ? '保存中…' : '保存' }}</Button>
          </div>
        </div>
      </Card>
    </div>
  </div>
</template>
