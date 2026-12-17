import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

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
        { path: '', name: 'dashboard', component: () => import('@/views/DashboardView.vue'), meta: { title: '数据总览' } },
        { path: 'merchants', name: 'merchants', component: () => import('@/views/MerchantsView.vue'), meta: { title: '供货商管理' } },
        { path: 'merchants/:id/products', name: 'merchant-products', component: () => import('@/views/MerchantProductsView.vue'), meta: { title: '供货商商品' } },
        { path: 'applications', name: 'applications', component: () => import('@/views/ApplicationsView.vue'), meta: { title: '入驻审核' } },
        { path: 'agents', name: 'agents', component: () => import('@/views/AgentsView.vue'), meta: { title: '代理关系' } },
        { path: 'orders', name: 'orders', component: () => import('@/views/OrdersView.vue'), meta: { title: '订单列表' } },
        { path: 'commissions', name: 'commissions', component: () => import('@/views/CommissionsView.vue'), meta: { title: '佣金流水' } },
        { path: 'settlements', name: 'settlements', component: () => import('@/views/SettlementsView.vue'), meta: { title: '结算单' } },
        { path: 'rules', name: 'rules', component: () => import('@/views/RulesView.vue'), meta: { title: '分佣规则' } },
        { path: 'profile', name: 'profile', component: () => import('@/views/ProfileView.vue'), meta: { title: '个人中心' } },
        { path: 'agent-manage', name: 'agent-manage', component: () => import('@/views/AgentManageView.vue'), meta: { title: '代理管理' } },
        { path: 'operation-logs', name: 'operation-logs', component: () => import('@/views/OperationLogsView.vue'), meta: { title: '操作日志' } },
        { path: 'agent-migrate', name: 'agent-migrate', component: () => import('@/views/AgentMigrateView.vue'), meta: { title: '上级迁移' } },
      ],
    },
  ],
})

router.beforeEach((to) => {
  const auth = useAuthStore()
  if (!to.meta.public && !auth.isLoggedIn) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }
  if (to.path === '/login' && auth.isLoggedIn) {
    return { path: '/' }
  }
})

export default router
