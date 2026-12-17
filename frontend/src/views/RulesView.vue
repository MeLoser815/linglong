<script setup lang="ts">
import { computed, ref, onMounted } from 'vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import { peek, load } from '@/lib/cache'
import { formatRate } from '@/lib/utils'
import api from '@/lib/api'
import { useAuthStore } from '@/stores/auth'

type Rule = {
  id: number
  name: string
  mode?: string
  level: number
  rate: string
  description: string
  status: number
}

const auth = useAuthStore()
const isAdmin = computed(() => auth.user?.role === 'admin')

const cached = peek<Rule[]>('rules')
const loading = ref(!cached)
const rules = ref<Rule[]>(cached ?? [])
const editingId = ref<number | null>(null)
const draft = ref('')
const saving = ref(false)
const msg = ref('')
const err = ref('')

function modeLabel(mode?: string) {
  if (mode === 'level') return '等级模式'
  return '代理模式'
}

async function refresh() {
  const { data } = await api.get('/rules')
  rules.value = data.data || []
}

onMounted(async () => {
  try {
    rules.value = (await load<Rule[]>('rules', '/rules')) || []
  } finally {
    loading.value = false
  }
})

function startEdit(rule: Rule) {
  editingId.value = rule.id
  draft.value = formatRate(rule.rate)
  msg.value = ''
  err.value = ''
}

function cancelEdit() {
  editingId.value = null
  draft.value = ''
}

async function saveEdit(rule: Rule) {
  const text = draft.value.trim()
  const n = Number(text)
  if (!text || !Number.isFinite(n) || n < 0 || n > 1) {
    err.value = '费率需为 0 到 1 之间的小数，如 0.2'
    return
  }
  saving.value = true
  err.value = ''
  msg.value = ''
  try {
    const { data } = await api.put('/rules/' + rule.id, { rate: text })
    if (data.code !== 0) throw new Error(data.message || '保存失败')
    await refresh()
    editingId.value = null
    msg.value = '规则费率已保存'
  } catch (e: any) {
    err.value = e?.response?.data?.message || e.message || '保存失败'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="space-y-4">
    <Card class="!py-4 anim-fade-up">
      <div class="text-sm text-muted">分佣规则费率以小数表示，例如 0.2、0.3、0.4。管理员可直接修改，范围 0 到 1。</div>
    </Card>
    <div v-if="err" class="text-sm text-[#9a4a40]">{{ err }}</div>
    <div v-if="msg" class="text-sm text-[#2f6a4a]">{{ msg }}</div>

    <div v-if="loading" class="text-muted">加载中…</div>
    <div v-else class="grid gap-4 md:grid-cols-3 stagger">
      <Card
        v-for="r in rules"
        :key="r.id"
        class="relative overflow-hidden anim-fade-up"
      >
        <div class="mb-3 flex items-center justify-between">
          <div class="flex items-center gap-2">
            <Badge tone="info">{{ modeLabel(r.mode) }}</Badge>
            <Badge tone="default">L{{ r.level }}</Badge>
          </div>
          <Badge :tone="r.status === 1 ? 'success' : 'default'">{{ r.status === 1 ? '启用' : '停用' }}</Badge>
        </div>
        <div class="text-lg font-semibold tracking-[0.08em]">{{ r.name }}</div>
        <div class="mt-3 text-3xl font-semibold text-accent">{{ formatRate(r.rate) }}</div>
        <p class="mt-3 text-sm text-muted">{{ r.description }}</p>
        <div v-if="isAdmin" class="mt-4">
          <div v-if="editingId === r.id" class="space-y-2">
            <Input v-model="draft" placeholder="费率，如 0.2" />
            <div class="flex gap-2">
              <Button size="sm" :disabled="saving" @click="saveEdit(r)">{{ saving ? '保存中…' : '保存费率' }}</Button>
              <Button size="sm" variant="outline" @click="cancelEdit">取消</Button>
            </div>
          </div>
          <Button v-else size="sm" variant="outline" @click="startEdit(r)">修改费率</Button>
        </div>
      </Card>
    </div>
  </div>
</template>
