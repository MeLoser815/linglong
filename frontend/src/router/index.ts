import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { canSeeMenu, homePathFor, NO_PERMISSION_PATH, type MenuKey } from '@/lib/menus'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/login',
      name: 'login',
      component: () => import('@/views/LoginView.vue'),
      meta: { public: true },
    },
    {
      path: '/apply',
      name: 'apply',
      component: () => import('@/views/ApplyView.vue'),
      meta: { public: true, title: '供货商入驻申请' },
    },
    {
      path: '/',
      component: () => import('@/layouts/AppLayout.vue'),
      children: [
        { path: '', name: 'dashboard', component: () => import('@/views/DashboardView.vue'), meta: { title: '数据总览', menu: 'dashboard' as MenuKey } },
        { path: 'merchants', name: 'merchants', component: () => import('@/views/MerchantsView.vue'), meta: { title: '供货商管理', menu: 'merchants' as MenuKey } },
        { path: 'merchants/:id/products', name: 'merchant-products', component: () => import('@/views/MerchantProductsView.vue'), meta: { title: '供货商商品', menu: 'merchants' as MenuKey } },
        { path: 'applications', name: 'applications', component: () => import('@/views/ApplicationsView.vue'), meta: { title: '入驻审核', menu: 'applications' as MenuKey } },
        { path: 'agents', name: 'agents', component: () => import('@/views/AgentsView.vue'), meta: { title: '代理关系', menu: 'agents' as MenuKey } },
        { path: 'orders', name: 'orders', component: () => import('@/views/OrdersView.vue'), meta: { title: '订单列表', menu: 'orders' as MenuKey } },
        { path: 'commissions', name: 'commissions', component: () => import('@/views/CommissionsView.vue'), meta: { title: '佣金流水', menu: 'commissions' as MenuKey } },
        { path: 'settlements', name: 'settlements', component: () => import('@/views/SettlementsView.vue'), meta: { title: '结算单', menu: 'settlements' as MenuKey } },
        { path: 'rules', name: 'rules', component: () => import('@/views/RulesView.vue'), meta: { title: '分佣规则', menu: 'rules' as MenuKey } },
        { path: 'profile', name: 'profile', component: () => import('@/views/ProfileView.vue'), meta: { title: '个人中心', menu: 'profile' as MenuKey } },
        { path: 'agent-manage', name: 'agent-manage', component: () => import('@/views/AgentManageView.vue'), meta: { title: '代理管理', menu: 'agent-manage' as MenuKey } },
        { path: 'operation-logs', name: 'operation-logs', component: () => import('@/views/OperationLogsView.vue'), meta: { title: '操作日志', menu: 'operation-logs' as MenuKey } },
        { path: 'agent-migrate', name: 'agent-migrate', component: () => import('@/views/AgentMigrateView.vue'), meta: { title: '上级迁移', menu: 'agent-migrate' as MenuKey } },
        { path: 'permissions', name: 'permissions', component: () => import('@/views/PermissionsView.vue'), meta: { title: '权限分配', menu: 'permissions' as MenuKey } },
        { path: 'no-permission', name: 'no-permission', component: () => import('@/views/NoPermissionView.vue'), meta: { title: '没有权限' } },
        { path: ':pathMatch(.*)*', name: 'not-found', redirect: '/' },
      ],
    },
  ],
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()
  if (!to.meta.public && !auth.isLoggedIn) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }
  if (auth.isLoggedIn && !to.meta.public) {
    // 每次进入后台页面都同步一次最新的菜单权限，管理员改动后立即生效
    try {
      await auth.fetchMe()
    } catch (e: any) {
      if (e?.response?.status === 401) return { path: '/login' }
    }
  }
  if (to.path === '/login' && auth.isLoggedIn) {
    return { path: homePathFor(auth.user) }
  }
  if (to.meta.public || !auth.isLoggedIn) return
  const home = homePathFor(auth.user)
  if (to.path === NO_PERMISSION_PATH) {
    // 还有可见页面时不停留在「没有权限」
    if (home !== NO_PERMISSION_PATH) return { path: home }
    return
  }
  const menu = to.meta.menu as string | undefined
  if (menu && !canSeeMenu(auth.user, menu)) {
    return { path: home, query: home === NO_PERMISSION_PATH ? undefined : { denied: '1' } }
  }
})

export default router
