<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ShieldCheck, Lock } from '@lucide/vue'
import Card from '@/components/ui/Card.vue'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import Input from '@/components/ui/Input.vue'
import api from '@/lib/api'

type Account = {
  id: number
  username: string
  display_name: string
  role: string
  status: number
  customized: boolean
  menus: string[]
}
type MenuDef = { key: string; label: string; path: string; group: string }

const accounts = ref<Account[]>([])
const grantable = ref<MenuDef[]>([])
const selectedId = ref<number | null>(null)
const draft = ref<string[]>([])
const keyword = ref('')
const loading = ref(false)
const saving = ref(false)
const msg = ref('')
const err = ref('')

const selected = computed(() => accounts.value.find((a) => a.id === selectedId.value) || null)
const isAdminAccount = computed(() => selected.value?.role === 'admin')
const filtered = computed(() => {
  const k = keyword.value.trim().toLowerCase()
  if (!k) return accounts.value
  return accounts.value.filter(
    (a) => a.username.toLowerCase().includes(k) || (a.display_name || '').toLowerCase().includes(k),
  )
})
const mainMenus = computed(() => grantable.value.filter((m) => m.group === 'main'))
const personalMenus = computed(() => grantable.value.filter((m) => m.group === 'personal'))
const dirty = computed(() => {
  if (!selected.value || isAdminAccount.value) return false
  const a = [...selected.value.menus].sort().join(',')
  const b = [...draft.value].sort().join(',')
  return a !== b
})

function labelOf(key: string) {
  if (key === 'permissions') return '权限分配'
  return grantable.value.find((m) => m.key === key)?.label || key
}

function select(a: Account) {
  selectedId.value = a.id
  draft.value = [...a.menus]
  msg.value = ''
  err.value = ''
}

function toggle(key: string) {
  if (isAdminAccount.value) return
  draft.value = draft.value.includes(key) ? draft.value.filter((k) => k !== key) : [...draft.value, key]
}

function setAll(on: boolean) {
  if (isAdminAccount.value) return
  draft.value = on ? grantable.value.map((m) => m.key) : []
}

function resetDraft() {
  if (selected.value) draft.value = [...selected.value.menus]
  msg.value = ''
  err.value = ''
}

async function load(keepId?: number | null) {
  loading.value = true
  err.value = ''
  try {
    const [m, a] = await Promise.all([api.get('/permissions/menus'), api.get('/permissions/accounts')])
    grantable.value = m.data.data.grantable
    accounts.value = a.data.data.list
    const id = keepId ?? selectedId.value
    const target =
      accounts.value.find((x) => x.id === id) ||
      accounts.value.find((x) => x.role !== 'admin') ||
      accounts.value[0]
    if (target) select(target)
  } catch (e: any) {
    err.value = e?.response?.data?.message || e?.message || '加载失败'
  } finally {
    loading.value = false
  }
}

async function save() {
  if (!selected.value || isAdminAccount.value) return
  saving.value = true
  msg.value = ''
  err.value = ''
  try {
    const { data } = await api.put('/permissions/accounts/' + selected.value.id, { menus: draft.value })
    if (data.code !== 0) throw new Error(data.message || '保存失败')
    const saved: Account = data.data
    accounts.value = accounts.value.map((a) => (a.id === saved.id ? saved : a))
    draft.value = [...saved.menus]
    msg.value = '已保存 ' + saved.username + ' 的可见菜单'
  } catch (e: any) {
    err.value = e?.response?.data?.message || e?.message || '保存失败'
  } finally {
    saving.value = false
  }
}

onMounted(() => load())
</script>

<template>
  <div class="grid gap-4 lg:grid-cols-[320px_minmax(0,1fr)]">
    <Card :eave="false" class="anim-fade-up !p-4">
      <div class="mb-3 flex items-center justify-between">
        <div class="section-title text-base">登录账号</div>
        <span class="text-xs text-muted">共 {{ accounts.length }} 个</span>
      </div>
      <div class="field-row mb-3">
        <label class="field-label" for="perm-search">搜索账号</label>
        <div class="min-w-0 flex-1">
          <Input id="perm-search" v-model="keyword" placeholder="账号或显示名" />
        </div>
      </div>
      <div class="max-h-[62vh] space-y-1.5 overflow-y-auto pr-1">
        <button
          v-for="a in filtered"
          :key="a.id"
          type="button"
          :data-account="a.username"
          class="w-full rounded-xl border px-3 py-2.5 text-left transition-[transform,border-color,background-color,box-shadow] duration-300 ease-out hover:-translate-y-0.5"
          :class="
            a.id === selectedId
              ? 'border-[rgba(74,120,124,0.42)] bg-[rgba(74,120,124,0.08)] shadow-[0_8px_20px_rgba(74,120,124,0.10)]'
              : 'border-[rgba(74,120,124,0.12)] bg-white/80 hover:border-[rgba(74,120,124,0.28)]'
          "
          @click="select(a)"
        >
          <div class="flex items-center justify-between gap-2">
            <span class="truncate text-sm font-medium text-foreground">{{ a.username }}</span>
            <Badge :tone="a.role === 'admin' ? 'warning' : 'info'">{{ a.role === 'admin' ? '管理员' : '普通账号' }}</Badge>
          </div>
          <div class="mt-1 flex items-center justify-between gap-2 text-xs text-muted">
            <span class="truncate">{{ a.display_name }}</span>
            <span class="shrink-0">
              <template v-if="a.role === 'admin'">全部菜单</template>
              <template v-else>{{ a.menus.length }} 个菜单<span v-if="!a.customized"> · 默认</span></template>
            </span>
          </div>
        </button>
        <p v-if="!loading && !filtered.length" class="py-6 text-center text-sm text-muted">没有匹配的账号</p>
      </div>
    </Card>

    <Card class="anim-fade-up" style="animation-delay: 0.06s">
      <template v-if="selected">
        <div class="flex flex-wrap items-start justify-between gap-3 border-b border-[rgba(74,120,124,0.10)] pb-4">
          <div>
            <div class="section-title text-base">
              {{ selected.username }}
              <span class="ml-1 text-sm font-normal text-muted">{{ selected.display_name }}</span>
            </div>
            <p class="mt-1 text-sm text-muted">
              <template v-if="isAdminAccount">管理员始终拥有全部菜单，包括「权限分配」，不能取消。</template>
              <template v-else-if="!selected.customized">尚未单独分配，默认只能看见「个人中心」。勾选后保存即可生效。</template>
              <template v-else>勾选该账号登录后能在侧栏看见的菜单，保存后立即生效。</template>
            </p>
          </div>
          <div v-if="!isAdminAccount" class="flex flex-wrap gap-2">
            <Button variant="ghost" size="sm" @click="setAll(true)">全选</Button>
            <Button variant="ghost" size="sm" @click="setAll(false)">全不选</Button>
          </div>
        </div>

        <div class="mt-4">
          <div class="mb-2 text-xs tracking-[0.14em] text-muted">业务菜单</div>
          <div class="grid gap-2.5 sm:grid-cols-2 xl:grid-cols-3">
            <label
              v-for="m in mainMenus"
              :key="m.key"
              class="flex cursor-pointer items-center gap-3 rounded-xl border px-3.5 py-3 transition-[transform,border-color,background-color] duration-300 ease-out"
              :class="[
                draft.includes(m.key)
                  ? 'border-[rgba(74,120,124,0.40)] bg-[rgba(74,120,124,0.07)]'
                  : 'border-[rgba(74,120,124,0.12)] bg-white/80',
                isAdminAccount ? 'cursor-not-allowed opacity-80' : 'hover:-translate-y-0.5 hover:border-[rgba(74,120,124,0.30)]',
              ]"
            >
              <input
                type="checkbox"
                class="perm-check"
                :data-menu="m.key"
                :checked="isAdminAccount || draft.includes(m.key)"
                :disabled="isAdminAccount"
                @change="toggle(m.key)"
              />
              <span class="text-sm tracking-[0.06em] text-foreground">{{ m.label }}</span>
            </label>
          </div>
        </div>

        <div class="mt-5">
          <div class="mb-2 text-xs tracking-[0.14em] text-muted">个人管理</div>
          <div class="grid gap-2.5 sm:grid-cols-2 xl:grid-cols-3">
            <label
              v-for="m in personalMenus"
              :key="m.key"
              class="flex cursor-pointer items-center gap-3 rounded-xl border px-3.5 py-3 transition-[transform,border-color,background-color] duration-300 ease-out"
              :class="[
                draft.includes(m.key)
                  ? 'border-[rgba(74,120,124,0.40)] bg-[rgba(74,120,124,0.07)]'
                  : 'border-[rgba(74,120,124,0.12)] bg-white/80',
                isAdminAccount ? 'cursor-not-allowed opacity-80' : 'hover:-translate-y-0.5 hover:border-[rgba(74,120,124,0.30)]',
              ]"
            >
              <input
                type="checkbox"
                class="perm-check"
                :data-menu="m.key"
                :checked="isAdminAccount || draft.includes(m.key)"
                :disabled="isAdminAccount"
                @change="toggle(m.key)"
              />
              <span class="text-sm tracking-[0.06em] text-foreground">{{ m.label }}</span>
            </label>
          </div>
        </div>

        <div class="mt-5">
          <div class="mb-2 text-xs tracking-[0.14em] text-muted">仅管理员</div>
          <div
            class="flex items-center gap-3 rounded-xl border border-dashed px-3.5 py-3"
            :class="isAdminAccount ? 'border-[rgba(184,160,106,0.40)] bg-[rgba(184,160,106,0.08)]' : 'border-[rgba(74,120,124,0.18)] bg-[rgba(238,244,243,0.7)]'"
          >
            <ShieldCheck v-if="isAdminAccount" class="h-4.5 w-4.5 text-[#8a7340]" :stroke-width="1.6" />
            <Lock v-else class="h-4.5 w-4.5 text-muted" :stroke-width="1.6" />
            <span class="text-sm tracking-[0.06em] text-foreground">权限分配</span>
            <span class="text-xs text-muted">
              {{ isAdminAccount ? '管理员固定拥有' : '不能分配给普通账号' }}
            </span>
          </div>
        </div>

        <div class="mt-5 flex flex-wrap items-center justify-between gap-3 border-t border-[rgba(74,120,124,0.10)] pt-4">
          <div class="min-w-0 text-sm">
            <p v-if="msg" class="text-[#3f7a5c]">{{ msg }}</p>
            <p v-else-if="err" class="text-[#b45a4e]">{{ err }}</p>
            <p v-else-if="!isAdminAccount" class="text-muted">
              当前勾选：{{ draft.length ? draft.map(labelOf).join('、') : '无（该账号将看不到任何菜单）' }}
              <span v-if="dirty" class="ml-1 text-[#8a7340]">· 有未保存的修改</span>
            </p>
          </div>
          <div v-if="!isAdminAccount" class="flex gap-2">
            <Button variant="outline" size="sm" :disabled="!dirty || saving" @click="resetDraft">撤销修改</Button>
            <Button size="sm" :disabled="saving || !dirty" @click="save">{{ saving ? '保存中…' : '保存权限' }}</Button>
          </div>
        </div>
      </template>
      <p v-else class="py-10 text-center text-sm text-muted">{{ loading ? '加载中…' : err || '请选择左侧账号' }}</p>
    </Card>
  </div>
</template>

<style scoped>
.perm-check {
  appearance: none;
  width: 18px;
  height: 18px;
  flex-shrink: 0;
  border-radius: 6px;
  border: 1.5px solid rgba(74, 120, 124, 0.38);
  background: #fff;
  display: grid;
  place-content: center;
  transition: background-color 0.25s ease, border-color 0.25s ease, transform 0.25s ease;
}
.perm-check::before {
  content: '';
  width: 9px;
  height: 5px;
  border-left: 2px solid #f7fbfb;
  border-bottom: 2px solid #f7fbfb;
  transform: rotate(-45deg) scale(0);
  margin-top: -2px;
  transition: transform 0.22s cubic-bezier(0.2, 0.9, 0.3, 1.3);
}
.perm-check:checked {
  background: #4a787c;
  border-color: #4a787c;
}
.perm-check:checked::before {
  transform: rotate(-45deg) scale(1);
}
.perm-check:disabled {
  opacity: 0.7;
}
</style>

<style scoped>
.field-row {
  display: flex;
  align-items: center;
  gap: 0.6rem;
}
.field-label {
  flex-shrink: 0;
  font-size: 0.875rem;
  font-weight: 500;
  letter-spacing: 0.04em;
  color: #3d5c60;
  white-space: nowrap;
}
</style>
