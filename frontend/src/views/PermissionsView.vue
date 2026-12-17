<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ShieldCheck, Lock, Users } from '@lucide/vue'
import Card from '@/components/ui/Card.vue'
import Button from '@/components/ui/Button.vue'
import api from '@/lib/api'

type MenuDef = { key: string; label: string; path: string; group: string }

const grantable = ref<MenuDef[]>([])
const saved = ref<string[]>([])
const draft = ref<string[]>([])
const loaded = ref(false)
const loading = ref(false)
const saving = ref(false)
const msg = ref('')
const err = ref('')

const mainMenus = computed(() => grantable.value.filter((m) => m.group === 'main'))
const personalMenus = computed(() => grantable.value.filter((m) => m.group === 'personal'))
const dirty = computed(() => [...saved.value].sort().join(',') !== [...draft.value].sort().join(','))

function labelOf(key: string) {
  return grantable.value.find((m) => m.key === key)?.label || key
}

function toggle(key: string) {
  draft.value = draft.value.includes(key) ? draft.value.filter((k) => k !== key) : [...draft.value, key]
  msg.value = ''
}

function setAll(on: boolean) {
  draft.value = on ? grantable.value.map((m) => m.key) : []
  msg.value = ''
}

function resetDraft() {
  draft.value = [...saved.value]
  msg.value = ''
  err.value = ''
}

async function load() {
  loading.value = true
  err.value = ''
  try {
    const { data } = await api.get('/permissions/global')
    grantable.value = data.data.grantable
    saved.value = [...(data.data.menus || [])]
    draft.value = [...saved.value]
    loaded.value = true
  } catch (e: any) {
    err.value = e?.response?.data?.message || e?.message || '加载失败'
  } finally {
    loading.value = false
  }
}

async function save() {
  saving.value = true
  msg.value = ''
  err.value = ''
  try {
    const { data } = await api.put('/permissions/global', { menus: draft.value })
    if (data.code !== 0) throw new Error(data.message || '保存失败')
    saved.value = [...(data.data.menus || [])]
    draft.value = [...saved.value]
    msg.value = '已保存全局菜单设置，所有普通用户已按此生效'
  } catch (e: any) {
    err.value = e?.response?.data?.message || e?.message || '保存失败'
  } finally {
    saving.value = false
  }
}

onMounted(() => load())
</script>

<template>
  <div class="grid gap-4 lg:grid-cols-[minmax(0,1fr)_300px]">
    <Card class="anim-fade-up">
      <template v-if="loaded">
        <div class="flex flex-wrap items-start justify-between gap-3 border-b border-[rgba(74,120,124,0.10)] pb-4">
          <div>
            <div class="section-title text-base">普通用户可见菜单（全局）</div>
            <p class="mt-1 text-sm text-muted">
              这里设置的是所有普通用户共用的一份菜单。保存后，全部普通账号（代理等非管理员）都按这一份生效。
            </p>
          </div>
          <div class="flex flex-wrap gap-2">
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
              class="flex cursor-pointer items-center gap-3 rounded-xl border px-3.5 py-3 transition-[transform,border-color,background-color] duration-300 ease-out hover:-translate-y-0.5 hover:border-[rgba(74,120,124,0.30)]"
              :class="
                draft.includes(m.key)
                  ? 'border-[rgba(74,120,124,0.40)] bg-[rgba(74,120,124,0.07)]'
                  : 'border-[rgba(74,120,124,0.12)] bg-white/80'
              "
            >
              <input
                type="checkbox"
                class="perm-check"
                :data-menu="m.key"
                :checked="draft.includes(m.key)"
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
              class="flex cursor-pointer items-center gap-3 rounded-xl border px-3.5 py-3 transition-[transform,border-color,background-color] duration-300 ease-out hover:-translate-y-0.5 hover:border-[rgba(74,120,124,0.30)]"
              :class="
                draft.includes(m.key)
                  ? 'border-[rgba(74,120,124,0.40)] bg-[rgba(74,120,124,0.07)]'
                  : 'border-[rgba(74,120,124,0.12)] bg-white/80'
              "
            >
              <input
                type="checkbox"
                class="perm-check"
                :data-menu="m.key"
                :checked="draft.includes(m.key)"
                @change="toggle(m.key)"
              />
              <span class="text-sm tracking-[0.06em] text-foreground">{{ m.label }}</span>
            </label>
          </div>
        </div>

        <div class="mt-5">
          <div class="mb-2 text-xs tracking-[0.14em] text-muted">仅管理员</div>
          <div class="flex items-center gap-3 rounded-xl border border-dashed border-[rgba(74,120,124,0.18)] bg-[rgba(238,244,243,0.7)] px-3.5 py-3">
            <Lock class="h-4.5 w-4.5 text-muted" :stroke-width="1.6" />
            <span class="text-sm tracking-[0.06em] text-foreground">权限分配</span>
            <span class="text-xs text-muted">仅管理员可用，不能开放给普通用户</span>
          </div>
        </div>

        <div class="mt-5 flex flex-wrap items-center justify-between gap-3 border-t border-[rgba(74,120,124,0.10)] pt-4">
          <div class="min-w-0 text-sm">
            <p v-if="msg" class="text-[#3f7a5c]" data-testid="perm-msg">{{ msg }}</p>
            <p v-else-if="err" class="text-[#b45a4e]">{{ err }}</p>
            <p v-else class="text-muted">
              当前勾选：{{ draft.length ? draft.map(labelOf).join('、') : '无（普通用户将看不到任何菜单）' }}
              <span v-if="dirty" class="ml-1 text-[#8a7340]">· 有未保存的修改</span>
            </p>
          </div>
          <div class="flex gap-2">
            <Button variant="outline" size="sm" :disabled="!dirty || saving" @click="resetDraft">撤销修改</Button>
            <Button size="sm" :disabled="saving || !dirty" @click="save">{{ saving ? '保存中…' : '保存全局设置' }}</Button>
          </div>
        </div>
      </template>
      <p v-else class="py-10 text-center text-sm text-muted">{{ loading ? '加载中…' : err || '暂无数据' }}</p>
    </Card>

    <div class="space-y-4">
      <Card :eave="false" class="anim-fade-up !p-4" style="animation-delay: 0.06s">
        <div class="flex items-center gap-2">
          <Users class="h-4.5 w-4.5 text-[#4a787c]" :stroke-width="1.6" />
          <div class="section-title text-base">普通用户</div>
        </div>
        <p class="mt-2 text-sm text-muted">
          所有普通账号共用左侧这一份设置，不再按单个账号分别设置。未勾选的菜单在普通用户侧栏中不显示，直接打开地址也会被拦截。
        </p>
      </Card>
      <Card :eave="false" class="anim-fade-up !p-4" style="animation-delay: 0.1s">
        <div class="flex items-center gap-2">
          <ShieldCheck class="h-4.5 w-4.5 text-[#8a7340]" :stroke-width="1.6" />
          <div class="section-title text-base">管理员</div>
        </div>
        <p class="mt-2 text-sm text-muted">
          管理员不受全局设置影响，始终能看到全部菜单，包括「权限分配」。写操作仍然只有管理员可以执行。
        </p>
      </Card>
    </div>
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
</style>
