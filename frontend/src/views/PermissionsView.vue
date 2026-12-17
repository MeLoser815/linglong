<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  ShieldCheck,
  Lock,
  Users,
  ChevronRight,
  LayoutDashboard,
  Store,
  ClipboardCheck,
  GitBranch,
  ShoppingBag,
  Wallet,
  Receipt,
  Settings2,
  UserRound,
  ScrollText,
  ArrowRightLeft,
} from '@lucide/vue'
import Card from '@/components/ui/Card.vue'
import Button from '@/components/ui/Button.vue'
import api from '@/lib/api'

type MenuDef = { key: string; label: string; path: string; group: string }
type TreeNode = {
  id: string
  label: string
  icon: any
  key?: string
  locked?: boolean
  children?: TreeNode[]
}

const grantable = ref<MenuDef[]>([])
const saved = ref<string[]>([])
const draft = ref<string[]>([])
const loaded = ref(false)
const loading = ref(false)
const saving = ref(false)
const msg = ref('')
const err = ref('')
const personalOpen = ref(true)

const icons: Record<string, any> = {
  dashboard: LayoutDashboard,
  merchants: Store,
  applications: ClipboardCheck,
  agents: GitBranch,
  orders: ShoppingBag,
  commissions: Wallet,
  settlements: Receipt,
  rules: Settings2,
  profile: UserRound,
  'agent-manage': Users,
  'operation-logs': ScrollText,
  'agent-migrate': ArrowRightLeft,
}

// 树的层级与后台侧栏一致：顶层菜单按侧栏顺序排列，权限分配在分佣规则之后，个人管理为父节点
const tree = computed<TreeNode[]>(() => {
  const main = grantable.value
    .filter((m) => m.group === 'main')
    .map((m) => ({ id: m.key, key: m.key, label: m.label, icon: icons[m.key] }))
  const personal = grantable.value.filter((m) => m.group === 'personal')
  const nodes: TreeNode[] = [...main]
  nodes.push({ id: 'permissions', key: 'permissions', label: '权限分配', icon: ShieldCheck, locked: true })
  if (personal.length) {
    nodes.push({
      id: 'personal-group',
      label: '个人管理',
      icon: Users,
      children: personal.map((m) => ({ id: m.key, key: m.key, label: m.label, icon: icons[m.key] })),
    })
  }
  return nodes
})

const personalKeys = computed(() => grantable.value.filter((m) => m.group === 'personal').map((m) => m.key))
const personalCheckedCount = computed(() => personalKeys.value.filter((k) => draft.value.includes(k)).length)
const personalState = computed<'all' | 'some' | 'none'>(() => {
  if (!personalKeys.value.length || personalCheckedCount.value === 0) return 'none'
  return personalCheckedCount.value === personalKeys.value.length ? 'all' : 'some'
})
const allChecked = computed(() => grantable.value.length > 0 && grantable.value.every((m) => draft.value.includes(m.key)))
const noneChecked = computed(() => !grantable.value.some((m) => draft.value.includes(m.key)))
const dirty = computed(() => [...saved.value].sort().join(',') !== [...draft.value].sort().join(','))

function labelOf(key: string) {
  return grantable.value.find((m) => m.key === key)?.label || key
}

function setKey(key: string, on: boolean) {
  if (key === 'permissions') return
  if (on && !draft.value.includes(key)) draft.value = [...draft.value, key]
  if (!on) draft.value = draft.value.filter((k) => k !== key)
  msg.value = ''
}

function toggleKey(key: string) {
  setKey(key, !draft.value.includes(key))
}

// 父节点「个人管理」：勾选/取消带动全部子节点；半选时点击为全部勾选
function togglePersonalGroup() {
  const on = personalState.value !== 'all'
  for (const k of personalKeys.value) setKey(k, on)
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
            <Button variant="ghost" size="sm" :disabled="allChecked" @click="setAll(true)">全选</Button>
            <Button variant="ghost" size="sm" :disabled="noneChecked" @click="setAll(false)">全不选</Button>
          </div>
        </div>

        <div class="mt-4 rounded-2xl border border-[rgba(74,120,124,0.12)] bg-[rgba(247,251,251,0.75)] px-3 py-3 sm:px-4" data-testid="perm-tree">
          <ul class="tree-top" role="tree" aria-label="普通用户可见菜单树">
                <template v-for="node in tree" :key="node.id">
                  <!-- 个人管理：父节点 -->
                  <li v-if="node.children" role="treeitem" :aria-expanded="personalOpen" class="tree-node branch-node">
                    <div class="tree-row">
                      <button
                        type="button"
                        class="tree-caret"
                        data-testid="personal-caret"
                        :aria-label="personalOpen ? '收起个人管理' : '展开个人管理'"
                        @click="personalOpen = !personalOpen"
                      >
                        <ChevronRight class="h-4 w-4 transition-transform duration-300" :class="personalOpen ? 'rotate-90' : ''" :stroke-width="1.8" />
                      </button>
                      <label class="tree-label">
                        <input
                          type="checkbox"
                          class="perm-check"
                          data-menu="__personal__"
                          :checked="personalState === 'all'"
                          :indeterminate="personalState === 'some'"
                          @change="togglePersonalGroup"
                        />
                        <component :is="node.icon" class="tree-icon text-[#4a787c]" :stroke-width="1.6" />
                        <span class="text-sm tracking-[0.06em] text-foreground">{{ node.label }}</span>
                        <span class="tree-badge" data-testid="personal-count">
                          {{ personalState === 'some' ? '部分开放' : personalState === 'all' ? '全部开放' : '未开放' }}
                          · {{ personalCheckedCount }} / {{ node.children.length }}
                        </span>
                      </label>
                    </div>
                    <ul v-show="personalOpen" role="group" class="tree-children">
                      <li v-for="c in node.children" :key="c.id" role="treeitem" class="tree-node leaf-node">
                        <div class="tree-row">
                          <span class="tree-caret-spacer" />
                          <label class="tree-label" :class="draft.includes(c.key!) ? 'is-on' : ''">
                            <input
                              type="checkbox"
                              class="perm-check"
                              :data-menu="c.key"
                              :checked="draft.includes(c.key!)"
                              @change="toggleKey(c.key!)"
                            />
                            <component :is="c.icon" class="tree-icon" :stroke-width="1.6" />
                            <span class="text-sm tracking-[0.06em] text-foreground">{{ c.label }}</span>
                          </label>
                        </div>
                      </li>
                    </ul>
                  </li>

                  <!-- 权限分配：仅管理员，禁用 -->
                  <li v-else-if="node.locked" role="treeitem" aria-disabled="true" class="tree-node leaf-node">
                    <div class="tree-row">
                      <span class="tree-caret-spacer" />
                      <label class="tree-label is-locked">
                        <input type="checkbox" class="perm-check" data-menu="permissions" disabled :checked="false" />
                        <Lock class="tree-icon" :stroke-width="1.6" />
                        <span class="text-sm tracking-[0.06em] text-muted">{{ node.label }}</span>
                        <span class="tree-badge lock">仅管理员 · 不能开放给普通用户</span>
                      </label>
                    </div>
                  </li>

                  <!-- 普通顶层菜单 -->
                  <li v-else role="treeitem" class="tree-node leaf-node">
                    <div class="tree-row">
                      <span class="tree-caret-spacer" />
                      <label class="tree-label" :class="draft.includes(node.key!) ? 'is-on' : ''">
                        <input
                          type="checkbox"
                          class="perm-check"
                          :data-menu="node.key"
                          :checked="draft.includes(node.key!)"
                          @change="toggleKey(node.key!)"
                        />
                        <component :is="node.icon" class="tree-icon" :stroke-width="1.6" />
                        <span class="text-sm tracking-[0.06em] text-foreground">{{ node.label }}</span>
                      </label>
                    </div>
                  </li>
                </template>
          </ul>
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
          所有普通账号共用左侧这一棵树的设置，不再按单个账号分别设置。未勾选的菜单在普通用户侧栏中不显示，直接打开地址也会被拦截。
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
.tree-top,
.tree-children {
  list-style: none;
  margin: 0;
  padding: 0;
}
.tree-top {
  position: relative;
  padding-left: 18px;
}
.tree-top::before {
  content: '';
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 1px;
  background: rgba(74, 120, 124, 0.26);
}
.tree-top > .tree-node:first-child::after {
  content: '';
  position: absolute;
  left: -18px;
  top: 0;
  height: 18px;
  width: 2px;
  background: #f7fbfb;
}
.tree-top > .tree-node:last-child::after {
  content: '';
  position: absolute;
  left: -18px;
  top: 19px;
  bottom: -2px;
  width: 2px;
  background: #f7fbfb;
}
.tree-top > .tree-node > .tree-row::before {
  content: '';
  position: absolute;
  left: -18px;
  top: 18px;
  width: 18px;
  height: 1px;
  background: rgba(74, 120, 124, 0.26);
}
.tree-children {
  position: relative;
  margin-left: 31px;
  padding-left: 22px;
}
/* 竖向连线 */
.tree-children::before {
  content: '';
  position: absolute;
  left: 0;
  top: -4px;
  bottom: 0;
  width: 1px;
  background: rgba(74, 120, 124, 0.26);
}
/* 最后一个子节点之后截断竖线 */
.tree-children > .tree-node:last-child::after {
  content: '';
  position: absolute;
  left: -22px;
  top: 19px;
  bottom: -2px;
  width: 2px;
  background: #f7fbfb;
}
.tree-node {
  position: relative;
}
/* 横向连线 */
.tree-children > .tree-node > .tree-row::before {
  content: '';
  position: absolute;
  left: -22px;
  top: 18px;
  width: 20px;
  height: 1px;
  background: rgba(74, 120, 124, 0.26);
}
.tree-row {
  position: relative;
  display: flex;
  align-items: center;
  gap: 2px;
  min-height: 36px;
}
.tree-caret,
.tree-caret-spacer {
  width: 20px;
  height: 20px;
  flex-shrink: 0;
  display: grid;
  place-content: center;
  border-radius: 6px;
  color: #4a787c;
}
.tree-caret {
  transition: background-color 0.2s ease;
  cursor: pointer;
}
.tree-caret:hover {
  background: rgba(74, 120, 124, 0.1);
}
.tree-label {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 5px 10px 5px 6px;
  border-radius: 9px;
  cursor: pointer;
  transition: background-color 0.22s ease;
}
.tree-label:hover {
  background: rgba(74, 120, 124, 0.07);
}
.tree-label.is-locked {
  cursor: not-allowed;
}
.tree-label.is-locked:hover {
  background: transparent;
}
.tree-icon {
  width: 16px;
  height: 16px;
  flex-shrink: 0;
  color: #6b8a8c;
}
.tree-label.is-on .tree-icon {
  color: #4a787c;
}
.tree-badge {
  margin-left: 4px;
  border-radius: 999px;
  border: 1px solid rgba(74, 120, 124, 0.16);
  background: rgba(238, 244, 243, 0.8);
  padding: 1px 8px;
  font-size: 11px;
  letter-spacing: 0.06em;
  color: #5f7d7f;
  white-space: nowrap;
}
.tree-badge.lock {
  border-style: dashed;
  color: #8a7340;
  border-color: rgba(138, 115, 64, 0.3);
  background: rgba(250, 246, 236, 0.8);
}

.perm-check {
  appearance: none;
  width: 17px;
  height: 17px;
  flex-shrink: 0;
  border-radius: 5px;
  border: 1.5px solid rgba(74, 120, 124, 0.42);
  background: #fff;
  display: grid;
  place-content: center;
  cursor: pointer;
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
.perm-check:checked,
.perm-check:indeterminate {
  background: #4a787c;
  border-color: #4a787c;
}
.perm-check:checked::before {
  transform: rotate(-45deg) scale(1);
}
.perm-check:indeterminate::before {
  width: 8px;
  height: 0;
  border-left: none;
  border-bottom: 2px solid #f7fbfb;
  transform: none;
  margin-top: 0;
}
.perm-check:disabled {
  cursor: not-allowed;
  border-color: rgba(74, 120, 124, 0.22);
  background: rgba(238, 244, 243, 0.9);
}
</style>
