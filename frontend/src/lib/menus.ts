// 菜单定义与可见性判断
export type MenuKey =
  | 'dashboard'
  | 'merchants'
  | 'applications'
  | 'agents'
  | 'orders'
  | 'commissions'
  | 'settlements'
  | 'rules'
  | 'profile'
  | 'agent-manage'
  | 'operation-logs'
  | 'agent-migrate'
  | 'permissions'

export type MenuDef = { key: MenuKey; label: string; path: string; group: 'main' | 'personal' }

export const MENUS: MenuDef[] = [
  { key: 'dashboard', label: '数据总览', path: '/', group: 'main' },
  { key: 'merchants', label: '供货商管理', path: '/merchants', group: 'main' },
  { key: 'applications', label: '入驻审核', path: '/applications', group: 'main' },
  { key: 'agents', label: '代理关系', path: '/agents', group: 'main' },
  { key: 'orders', label: '订单', path: '/orders', group: 'main' },
  { key: 'commissions', label: '佣金流水', path: '/commissions', group: 'main' },
  { key: 'settlements', label: '结算单', path: '/settlements', group: 'main' },
  { key: 'rules', label: '分佣规则', path: '/rules', group: 'main' },
  { key: 'profile', label: '个人中心', path: '/profile', group: 'personal' },
  { key: 'agent-manage', label: '代理管理', path: '/agent-manage', group: 'personal' },
  { key: 'operation-logs', label: '操作日志', path: '/operation-logs', group: 'personal' },
  { key: 'agent-migrate', label: '上级迁移', path: '/agent-migrate', group: 'personal' },
  { key: 'permissions', label: '权限分配', path: '/permissions', group: 'main' },
]

export const NO_PERMISSION_PATH = '/no-permission'

type UserLike = { role?: string; menus?: string[] } | null | undefined

export function isAdminUser(user: UserLike) {
  return user?.role === 'admin'
}

export function canSeeMenu(user: UserLike, key: string | undefined) {
  if (!key) return true
  if (isAdminUser(user)) return true
  if (key === 'permissions') return false
  const menus = user?.menus
  // 旧的本地缓存没有 menus 时，按默认仅个人中心处理
  if (!Array.isArray(menus)) return key === 'profile'
  return menus.includes(key)
}

export function visibleMenus(user: UserLike): MenuDef[] {
  return MENUS.filter((m) => canSeeMenu(user, m.key))
}

/** 登录后或被拦截时应落到的页面 */
export function homePathFor(user: UserLike): string {
  if (isAdminUser(user)) return '/'
  const list = visibleMenus(user)
  const profile = list.find((m) => m.key === 'profile')
  if (profile) return profile.path
  if (list.length) return list[0].path
  return NO_PERMISSION_PATH
}

/** 找到某个路径对应的菜单 key（商品页归入供货商管理） */
export function menuKeyForPath(path: string): MenuKey | undefined {
  if (path === '/') return 'dashboard'
  if (/^\/merchants\/[^/]+\/products/.test(path)) return 'merchants'
  const hit = MENUS.find((m) => m.path !== '/' && (path === m.path || path.startsWith(m.path + '/')))
  return hit?.key
}
