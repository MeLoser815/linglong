<script setup lang="ts">
import { onMounted, ref } from 'vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import api from '@/lib/api'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const loading = ref(true)
const savingProfile = ref(false)
const savingPassword = ref(false)
const profileMsg = ref('')
const profileErr = ref('')
const passwordMsg = ref('')
const passwordErr = ref('')

const me = ref({
  id: 0,
  username: '',
  display_name: '',
  role: '',
  status: 1,
  invite_code_enabled: false,
  invite_code: '' as string | null,
  created_at: '',
})

const displayName = ref('')
const oldPassword = ref('')
const newPassword = ref('')
const confirmPassword = ref('')

async function loadMe() {
  loading.value = true
  profileErr.value = ''
  try {
    const data = await auth.fetchMe()
    me.value = {
      id: data.id,
      username: data.username,
      display_name: data.display_name,
      role: data.role,
      status: data.status ?? 1,
      invite_code_enabled: !!data.invite_code_enabled,
      invite_code: data.invite_code || null,
      created_at: data.created_at || '',
    }
    inviteDraft.value = data.invite_code || ''
    inviteEnabledUI.value = !!data.invite_code_enabled
    displayName.value = data.display_name || ''
  } catch (e: any) {
    profileErr.value = e?.response?.data?.message || e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

async function saveProfile() {
  profileMsg.value = ''
  profileErr.value = ''
  const name = displayName.value.trim()
  if (!name) {
    profileErr.value = '显示名不能为空'
    return
  }
  savingProfile.value = true
  try {
    const { data } = await api.put('/profile', { display_name: name })
    if (data.code !== 0) throw new Error(data.message || '保存失败')
    me.value = { ...me.value, ...data.data }
    auth.persistUser({
      id: data.data.id,
      username: data.data.username,
      display_name: data.data.display_name,
      role: data.data.role,
      status: data.data.status,
      created_at: data.data.created_at,
    })
    profileMsg.value = '显示名已更新'
  } catch (e: any) {
    profileErr.value = e?.response?.data?.message || e.message || '保存失败'
  } finally {
    savingProfile.value = false
  }
}

async function savePassword() {
  passwordMsg.value = ''
  passwordErr.value = ''
  if (!oldPassword.value || !newPassword.value || !confirmPassword.value) {
    passwordErr.value = '请填写完整密码信息'
    return
  }
  if (newPassword.value.length < 6) {
    passwordErr.value = '新密码至少 6 位'
    return
  }
  if (newPassword.value !== confirmPassword.value) {
    passwordErr.value = '两次输入的新密码不一致'
    return
  }
  savingPassword.value = true
  try {
    const { data } = await api.put('/profile/password', {
      old_password: oldPassword.value,
      new_password: newPassword.value,
      confirm_password: confirmPassword.value,
    })
    if (data.code !== 0) throw new Error(data.message || '修改失败')
    passwordMsg.value = '密码已更新，旧密码已失效'
    oldPassword.value = ''
    newPassword.value = ''
    confirmPassword.value = ''
  } catch (e: any) {
    passwordErr.value = e?.response?.data?.message || e.message || '修改失败'
  } finally {
    savingPassword.value = false
  }
}


const inviteDraft = ref('')
const inviteEnabledUI = ref(false)
const savingInvite = ref(false)
const inviteMsg = ref('')
const inviteErr = ref('')

async function saveInvite(enable: boolean) {
  inviteMsg.value = ''
  inviteErr.value = ''
  if (enable) {
    const code = inviteDraft.value.trim()
    if (!code) {
      inviteErr.value = '请填写邀请码'
      return
    }
  }
  savingInvite.value = true
  try {
    const body: Record<string, unknown> = { enabled: enable }
    if (enable) body.invite_code = inviteDraft.value.trim()
    const { data } = await api.put('/profile/invite-code', body)
    if (data.code !== 0) throw new Error(data.message || '保存失败')
    me.value.invite_code_enabled = !!data.data.invite_code_enabled
    me.value.invite_code = data.data.invite_code || null
    inviteEnabledUI.value = me.value.invite_code_enabled
    inviteDraft.value = data.data.invite_code || ''
    inviteMsg.value = enable ? (me.value.invite_code_enabled ? '邀请码已保存' : '已开启') : '已关闭邀请码'
    await auth.fetchMe()
  } catch (e: any) {
    inviteErr.value = e?.response?.data?.message || e.message || '保存失败'
  } finally {
    savingInvite.value = false
  }
}

onMounted(loadMe)
</script>

<template>
  <div class="space-y-5">
    <Card class="!py-4 anim-fade-up">
      <div class="text-sm text-muted">查看与维护当前登录账号资料。修改密码后旧密码立即失效。</div>
    </Card>

    <div v-if="loading" class="text-muted">加载中…</div>
    <template v-else>
      <div class="grid gap-5 lg:grid-cols-2">
        <Card class="anim-fade-up">
          <div class="section-title mb-4 text-base">账号信息</div>
          <div class="space-y-3 text-sm">
            <div class="flex items-center justify-between gap-3 border-b border-[rgba(74,120,124,0.08)] pb-3">
              <span class="text-muted">用户名</span>
              <span class="font-medium">{{ me.username }}</span>
            </div>
            <div class="flex items-center justify-between gap-3 border-b border-[rgba(74,120,124,0.08)] pb-3">
              <span class="text-muted">显示名</span>
              <span class="font-medium">{{ me.display_name || '—' }}</span>
            </div>
            <div class="flex items-center justify-between gap-3 border-b border-[rgba(74,120,124,0.08)] pb-3">
              <span class="text-muted">角色</span>
              <Badge tone="info">{{ me.role === 'admin' ? '管理员' : me.role }}</Badge>
            </div>
            <div class="flex items-center justify-between gap-3 border-b border-[rgba(74,120,124,0.08)] pb-3">
              <span class="text-muted">状态</span>
              <Badge :tone="me.status === 1 ? 'success' : 'default'">{{ me.status === 1 ? '启用' : '停用' }}</Badge>
            </div>
            <div class="flex items-center justify-between gap-3">
              <span class="text-muted">创建时间</span>
              <span>{{ me.created_at ? new Date(me.created_at).toLocaleString('zh-CN') : '—' }}</span>
            </div>
          </div>
        </Card>

        <Card class="anim-fade-up" style="animation-delay: 0.06s">
          <div class="section-title mb-4 text-base">修改显示名</div>
          <div class="space-y-3">
            <Input v-model="displayName" placeholder="显示名" />
            <div v-if="profileErr" class="text-sm text-[#9a4a40]">{{ profileErr }}</div>
            <div v-if="profileMsg" class="text-sm text-[#2f6a4a]">{{ profileMsg }}</div>
            <Button :disabled="savingProfile" @click="saveProfile">{{ savingProfile ? '保存中…' : '保存显示名' }}</Button>
          </div>
        </Card>
      </div>

      
      <Card class="anim-fade-up" style="animation-delay: 0.08s">
        <div class="section-title mb-4 text-base">我的邀请码</div>
        <div class="mb-3 text-sm text-muted">默认未开启。开启后可用于被指定为上级；邀请码在已开启账号间唯一，保存时统一为大写字母数字。</div>
        <div class="mb-3 flex items-center justify-between gap-3 border-b border-[rgba(74,120,124,0.08)] pb-3 text-sm">
          <span class="text-muted">当前状态</span>
          <Badge :tone="me.invite_code_enabled ? 'success' : 'default'">{{ me.invite_code_enabled ? '已开启' : '未开启' }}</Badge>
        </div>
        <div v-if="me.invite_code_enabled" class="mb-3 flex items-center justify-between gap-3 border-b border-[rgba(74,120,124,0.08)] pb-3 text-sm">
          <span class="text-muted">邀请码</span>
          <span class="font-medium tracking-wider">{{ me.invite_code }}</span>
        </div>
        <div class="grid max-w-xl gap-3">
          <Input v-model="inviteDraft" placeholder="4–20 位字母或数字" />
          <div v-if="inviteErr" class="text-sm text-[#9a4a40]">{{ inviteErr }}</div>
          <div v-if="inviteMsg" class="text-sm text-[#2f6a4a]">{{ inviteMsg }}</div>
          <div class="flex flex-wrap gap-2">
            <Button :disabled="savingInvite" @click="saveInvite(true)">{{ me.invite_code_enabled ? '更改邀请码' : '开启邀请码' }}</Button>
            <Button v-if="me.invite_code_enabled" variant="outline" :disabled="savingInvite" @click="saveInvite(false)">关闭邀请码</Button>
          </div>
        </div>
      </Card>

      <Card class="anim-fade-up" style="animation-delay: 0.1s">
        <div class="section-title mb-4 text-base">修改密码</div>
        <div class="grid max-w-xl gap-3">
          <Input v-model="oldPassword" type="password" placeholder="旧密码" autocomplete="current-password" />
          <Input v-model="newPassword" type="password" placeholder="新密码（至少 6 位）" autocomplete="new-password" />
          <Input v-model="confirmPassword" type="password" placeholder="确认新密码" autocomplete="new-password" />
          <div v-if="passwordErr" class="text-sm text-[#9a4a40]">{{ passwordErr }}</div>
          <div v-if="passwordMsg" class="text-sm text-[#2f6a4a]">{{ passwordMsg }}</div>
          <div>
            <Button :disabled="savingPassword" @click="savePassword">{{ savingPassword ? '提交中…' : '更新密码' }}</Button>
          </div>
        </div>
      </Card>
    </template>
  </div>
</template>
