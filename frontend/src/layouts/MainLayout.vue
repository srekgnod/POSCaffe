<template>
  <div class="flex h-screen overflow-hidden bg-surface-50 dark:bg-surface-950">
    <!-- Sidebar -->
    <aside
      :class="[
        'fixed inset-y-0 left-0 z-50 flex flex-col bg-white dark:bg-surface-900 border-r border-surface-100 dark:border-surface-800 transition-all duration-300 lg:relative',
        themeStore.sidebarOpen ? 'w-64' : 'w-20',
      ]"
    >
      <!-- Logo -->
      <div class="flex items-center h-16 px-4 border-b border-surface-100 dark:border-surface-800">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-xl bg-gradient-to-br from-primary-500 to-primary-700 flex items-center justify-center flex-shrink-0">
            <Coffee class="w-5 h-5 text-white" />
          </div>
          <div v-if="themeStore.sidebarOpen" class="overflow-hidden">
            <h1 class="text-lg font-bold text-surface-900 dark:text-white leading-tight">CafePOS</h1>
            <p class="text-[10px] text-surface-400 uppercase tracking-wider">Point of Sale</p>
          </div>
        </div>
      </div>

      <!-- Navigation -->
      <nav class="flex-1 px-3 py-4 space-y-1 overflow-y-auto scrollbar-hide">
        <router-link
          v-for="item in visibleMenuItems"
          :key="item.path"
          :to="item.path"
          :class="[
            'flex items-center gap-3 px-3 py-2.5 rounded-xl text-sm font-medium transition-all duration-200 group',
            isActive(item.path)
              ? 'bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-400'
              : 'text-surface-600 dark:text-surface-400 hover:bg-surface-50 dark:hover:bg-surface-800 hover:text-surface-900 dark:hover:text-white',
          ]"
        >
          <component
            :is="item.icon"
            :class="[
              'w-5 h-5 flex-shrink-0',
              isActive(item.path) ? 'text-primary-600 dark:text-primary-400' : 'text-surface-400 group-hover:text-surface-600 dark:group-hover:text-surface-300',
            ]"
          />
          <span v-if="themeStore.sidebarOpen">{{ item.label }}</span>
        </router-link>
      </nav>

      <!-- User Section -->
      <div class="p-3 border-t border-surface-100 dark:border-surface-800">
        <div class="flex items-center gap-3 px-3 py-2">
          <div class="w-9 h-9 rounded-full bg-gradient-to-br from-primary-400 to-primary-600 flex items-center justify-center flex-shrink-0">
            <span class="text-sm font-bold text-white">{{ authStore.userName?.charAt(0) || 'U' }}</span>
          </div>
          <div v-if="themeStore.sidebarOpen" class="flex-1 min-w-0">
            <p class="text-sm font-semibold text-surface-900 dark:text-white truncate">{{ authStore.userName }}</p>
            <p class="text-xs text-surface-400 capitalize">{{ authStore.userRole }}</p>
          </div>
          <button v-if="themeStore.sidebarOpen" @click="handleLogout" class="p-1.5 rounded-lg hover:bg-surface-100 dark:hover:bg-surface-800 text-surface-400 hover:text-red-500 transition-colors">
            <LogOut class="w-4 h-4" />
          </button>
        </div>
      </div>
    </aside>

    <!-- Main Content -->
    <div class="flex-1 flex flex-col overflow-hidden">
      <!-- Top Bar -->
      <header class="h-16 flex items-center justify-between px-6 bg-white dark:bg-surface-900 border-b border-surface-100 dark:border-surface-800">
        <div class="flex items-center gap-4">
          <button @click="themeStore.toggleSidebar" class="p-2 rounded-xl hover:bg-surface-100 dark:hover:bg-surface-800 transition-colors">
            <Menu class="w-5 h-5 text-surface-500" />
          </button>
          <div>
            <h2 class="text-lg font-semibold text-surface-900 dark:text-white">{{ currentPageTitle }}</h2>
          </div>
        </div>

        <div class="flex items-center gap-3">
          <button @click="themeStore.toggleDarkMode" class="p-2.5 rounded-xl hover:bg-surface-100 dark:hover:bg-surface-800 transition-colors">
            <Sun v-if="themeStore.darkMode" class="w-5 h-5 text-amber-500" />
            <Moon v-else class="w-5 h-5 text-surface-500" />
          </button>
          <button class="relative p-2.5 rounded-xl hover:bg-surface-100 dark:hover:bg-surface-800 transition-colors">
            <Bell class="w-5 h-5 text-surface-500" />
            <span class="absolute top-1.5 right-1.5 w-2 h-2 bg-red-500 rounded-full"></span>
          </button>
        </div>
      </header>

      <!-- Page Content -->
      <main class="flex-1 overflow-y-auto p-6">
        <router-view v-slot="{ Component }">
          <transition name="fade" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </main>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useThemeStore } from '@/stores/theme'
import {
  LayoutDashboard, ShoppingCart, ClipboardList, Grid3X3,
  UtensilsCrossed, ChefHat, Package, Users, BarChart3,
  Settings, Coffee, LogOut, Menu, Sun, Moon, Bell,
} from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const themeStore = useThemeStore()

const allMenuItems = [
  { path: '/', label: 'Dashboard', icon: LayoutDashboard, roles: ['owner', 'admin', 'kasir'] },
  { path: '/pos', label: 'Point of Sale', icon: ShoppingCart, roles: ['owner', 'admin', 'kasir', 'waiter'] },
  { path: '/orders', label: 'Orders', icon: ClipboardList, roles: ['owner', 'admin', 'kasir', 'waiter'] },
  { path: '/tables', label: 'Tables', icon: Grid3X3, roles: ['owner', 'admin', 'kasir', 'waiter'] },
  { path: '/menus', label: 'Menu', icon: UtensilsCrossed, roles: ['owner', 'admin'] },
  { path: '/kitchen', label: 'Kitchen', icon: ChefHat, roles: ['owner', 'admin', 'kitchen'] },
  { path: '/inventory', label: 'Inventory', icon: Package, roles: ['owner', 'admin'] },
  { path: '/customers', label: 'Customers', icon: Users, roles: ['owner', 'admin', 'kasir'] },
  { path: '/reports', label: 'Reports', icon: BarChart3, roles: ['owner', 'admin'] },
  { path: '/settings', label: 'Settings', icon: Settings, roles: ['owner', 'admin'] },
]

const visibleMenuItems = computed(() => {
  const role = authStore.userRole
  if (!role) return allMenuItems
  return allMenuItems.filter((item) => item.roles.includes(role))
})

const currentPageTitle = computed(() => {
  const item = allMenuItems.find((m) => m.path === route.path)
  return item?.label || route.name || ''
})

function isActive(path) {
  if (path === '/') return route.path === '/'
  return route.path.startsWith(path)
}

function handleLogout() {
  authStore.logout()
  router.push('/login')
}
</script>
