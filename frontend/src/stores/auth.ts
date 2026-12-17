import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import api from '@/lib/api'

export type UserInfo = {
  id: number
  username: string
  display_name: string
  role: string
  status?: number
  invite_code_enabled?: boolean
  invite_code?: string | null
  created_at?: string
  menus?: string[]
}

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('token') || '')
  const user = ref<UserInfo | null>(
    localStorage.getItem('user') ? JSON.parse(localStorage.getItem('user')!) : null,
  )

  const isLoggedIn = computed(() => !!token.value)

  function persistUser(u: UserInfo) {
    // 响应里没有 menus 时保留已有的菜单，避免侧栏被清空
    if (!Array.isArray(u.menus) && user.value && Array.isArray(user.value.menus) && user.value.id === u.id) {
      u = { ...u, menus: user.value.menus }
    }
    user.value = u
    localStorage.setItem('user', JSON.stringify(u))
  }

  async function login(username: string, password: string) {
    const { data } = await api.post('/auth/login', { username, password })
    if (data.code !== 0) throw new Error(data.message || '登录失败')
    token.value = data.data.token
    persistUser(data.data.user)
    localStorage.setItem('token', token.value)
  }

  async function fetchMe() {
    const { data } = await api.get('/auth/me')
    if (data.code !== 0) throw new Error(data.message || '获取用户失败')
    persistUser(data.data)
    return data.data as UserInfo
  }

  function logout() {
    token.value = ''
    user.value = null
    localStorage.removeItem('token')
    localStorage.removeItem('user')
  }

  return { token, user, isLoggedIn, login, logout, fetchMe, persistUser }
})
