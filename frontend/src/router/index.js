import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login.vue'),
    meta: { guest: true },
  },
  {
    path: '/',
    component: () => import('@/layouts/MainLayout.vue'),
    meta: { requiresAuth: true },
    children: [
      {
        path: '',
        name: 'Dashboard',
        component: () => import('@/views/Dashboard.vue'),
        meta: { roles: ['owner', 'admin', 'kasir'] },
      },
      {
        path: 'pos',
        name: 'POS',
        component: () => import('@/views/POS.vue'),
        meta: { roles: ['owner', 'admin', 'kasir', 'waiter'] },
      },
      {
        path: 'orders',
        name: 'Orders',
        component: () => import('@/views/Orders.vue'),
        meta: { roles: ['owner', 'admin', 'kasir', 'waiter'] },
      },
      {
        path: 'tables',
        name: 'Tables',
        component: () => import('@/views/Tables.vue'),
        meta: { roles: ['owner', 'admin', 'kasir', 'waiter'] },
      },
      {
        path: 'menus',
        name: 'Menus',
        component: () => import('@/views/Menus.vue'),
        meta: { roles: ['owner', 'admin'] },
      },
      {
        path: 'kitchen',
        name: 'Kitchen',
        component: () => import('@/views/Kitchen.vue'),
        meta: { roles: ['owner', 'admin', 'kitchen'] },
      },
      {
        path: 'inventory',
        name: 'Inventory',
        component: () => import('@/views/Inventory.vue'),
        meta: { roles: ['owner', 'admin'] },
      },
      {
        path: 'customers',
        name: 'Customers',
        component: () => import('@/views/Customers.vue'),
        meta: { roles: ['owner', 'admin', 'kasir'] },
      },
      {
        path: 'reports',
        name: 'Reports',
        component: () => import('@/views/Reports.vue'),
        meta: { roles: ['owner', 'admin'] },
      },
      {
        path: 'settings',
        name: 'Settings',
        component: () => import('@/views/Settings.vue'),
        meta: { roles: ['owner', 'admin'] },
      },
    ],
  },
  {
    path: '/kitchen-display',
    name: 'KitchenDisplay',
    component: () => import('@/views/KitchenDisplay.vue'),
    meta: { requiresAuth: true },
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

const roleDefaultRoute = {
  owner: '/',
  admin: '/',
  kasir: '/pos',
  waiter: '/pos',
  kitchen: '/kitchen',
}

router.beforeEach((to, from, next) => {
  const authStore = useAuthStore()

  if (to.matched.some((r) => r.meta.requiresAuth) && !authStore.isAuthenticated) {
    return next('/login')
  }
  if (to.meta.guest && authStore.isAuthenticated) {
    const role = authStore.userRole
    return next(roleDefaultRoute[role] || '/')
  }

  const roles = to.meta.roles
  if (roles && roles.length > 0) {
    const role = authStore.userRole
    if (role && !roles.includes(role)) {
      return next(roleDefaultRoute[role] || '/')
    }
  }

  next()
})

export default router
