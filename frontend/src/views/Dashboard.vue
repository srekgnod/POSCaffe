<template>
  <div class="space-y-6">
    <!-- Stats Grid -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
      <div v-for="stat in stats" :key="stat.label" class="card p-5">
        <div class="flex items-center justify-between mb-3">
          <div :class="['w-10 h-10 rounded-xl flex items-center justify-center', stat.bgColor]">
            <component :is="stat.icon" :class="['w-5 h-5', stat.iconColor]" />
          </div>
          <span :class="['badge', stat.trend > 0 ? 'badge-success' : 'badge-danger']">
            {{ stat.trend > 0 ? '+' : '' }}{{ stat.trend }}%
          </span>
        </div>
        <p class="text-2xl font-bold text-surface-900 dark:text-white">{{ stat.value }}</p>
        <p class="text-sm text-surface-500 mt-1">{{ stat.label }}</p>
      </div>
    </div>

    <!-- Charts Row -->
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-5">
      <!-- Sales Chart -->
      <div class="card p-6 lg:col-span-2">
        <div class="flex items-center justify-between mb-6">
          <h3 class="text-lg font-semibold text-surface-900 dark:text-white">Sales Overview</h3>
          <div class="flex gap-2">
            <button
              v-for="period in ['Week', 'Month', 'Year']"
              :key="period"
              :class="['px-3 py-1.5 rounded-lg text-xs font-medium transition-colors', selectedPeriod === period ? 'bg-primary-100 text-primary-700 dark:bg-primary-900/30 dark:text-primary-400' : 'text-surface-500 hover:bg-surface-100 dark:hover:bg-surface-800']"
              @click="selectedPeriod = period"
            >
              {{ period }}
            </button>
          </div>
        </div>
        <div class="h-64 flex items-center justify-center text-surface-400">
          <BarChart3 class="w-8 h-8 mr-2" />
          <span>Sales chart will render with live data</span>
        </div>
      </div>

      <!-- Top Menu -->
      <div class="card p-6">
        <h3 class="text-lg font-semibold text-surface-900 dark:text-white mb-4">Top Selling</h3>
        <div class="space-y-4">
          <div v-for="(item, i) in topMenus" :key="i" class="flex items-center gap-3">
            <div class="w-8 h-8 rounded-lg bg-primary-50 dark:bg-primary-900/20 flex items-center justify-center text-sm font-bold text-primary-600">
              {{ i + 1 }}
            </div>
            <div class="flex-1 min-w-0">
              <p class="text-sm font-medium text-surface-900 dark:text-white truncate">{{ item.name }}</p>
              <p class="text-xs text-surface-400">{{ item.qty }} sold</p>
            </div>
            <p class="text-sm font-semibold text-surface-900 dark:text-white">{{ formatCurrency(item.revenue) }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Active Orders & Recent Transactions -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-5">
      <!-- Active Orders -->
      <div class="card p-6">
        <div class="flex items-center justify-between mb-4">
          <h3 class="text-lg font-semibold text-surface-900 dark:text-white">Active Orders</h3>
          <span class="badge-info">{{ activeOrders.length }} active</span>
        </div>
        <div class="space-y-3">
          <div v-for="order in activeOrders.slice(0, 5)" :key="order.id" class="flex items-center justify-between p-3 rounded-xl bg-surface-50 dark:bg-surface-800">
            <div>
              <p class="text-sm font-semibold text-surface-900 dark:text-white">{{ order.order_number }}</p>
              <p class="text-xs text-surface-400">Table {{ order.table?.name || 'N/A' }} &bull; {{ order.order_type }}</p>
            </div>
            <span :class="getStatusBadge(order.status)">{{ order.status }}</span>
          </div>
          <div v-if="activeOrders.length === 0" class="text-center py-8 text-surface-400">
            <ClipboardList class="w-10 h-10 mx-auto mb-2 opacity-50" />
            <p class="text-sm">No active orders</p>
          </div>
        </div>
      </div>

      <!-- Quick Actions -->
      <div class="card p-6">
        <h3 class="text-lg font-semibold text-surface-900 dark:text-white mb-4">Quick Actions</h3>
        <div class="grid grid-cols-2 gap-3">
          <router-link
            v-for="action in quickActions"
            :key="action.path"
            :to="action.path"
            class="flex flex-col items-center gap-2 p-4 rounded-xl border border-surface-100 dark:border-surface-800 hover:border-primary-200 dark:hover:border-primary-800 hover:bg-primary-50/50 dark:hover:bg-primary-900/10 transition-all duration-200 group"
          >
            <div :class="['w-12 h-12 rounded-xl flex items-center justify-center transition-colors', action.bgColor]">
              <component :is="action.icon" :class="['w-6 h-6', action.iconColor]" />
            </div>
            <span class="text-sm font-medium text-surface-700 dark:text-surface-300">{{ action.label }}</span>
          </router-link>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import api from '@/api/axios'
import {
  DollarSign, ShoppingCart, Receipt, TrendingUp,
  BarChart3, ClipboardList, UtensilsCrossed, Grid3X3,
  ChefHat, Users,
} from 'lucide-vue-next'

const selectedPeriod = ref('Week')
const dashboardData = ref({})
const activeOrders = ref([])
const topMenus = ref([
  { name: 'Cappuccino', qty: 48, revenue: 1344000 },
  { name: 'Cafe Latte', qty: 42, revenue: 1176000 },
  { name: 'Americano', qty: 35, revenue: 770000 },
  { name: 'Nasi Goreng', qty: 28, revenue: 980000 },
  { name: 'Mocha', qty: 25, revenue: 800000 },
])

const stats = ref([
  { label: 'Today Sales', value: 'Rp 0', icon: DollarSign, bgColor: 'bg-emerald-50 dark:bg-emerald-900/20', iconColor: 'text-emerald-600', trend: 12.5 },
  { label: 'Total Orders', value: '0', icon: ShoppingCart, bgColor: 'bg-blue-50 dark:bg-blue-900/20', iconColor: 'text-blue-600', trend: 8.2 },
  { label: 'Monthly Revenue', value: 'Rp 0', icon: Receipt, bgColor: 'bg-purple-50 dark:bg-purple-900/20', iconColor: 'text-purple-600', trend: 15.3 },
  { label: 'Active Orders', value: '0', icon: TrendingUp, bgColor: 'bg-amber-50 dark:bg-amber-900/20', iconColor: 'text-amber-600', trend: -2.1 },
])

const quickActions = [
  { path: '/pos', label: 'New Order', icon: ShoppingCart, bgColor: 'bg-primary-50 dark:bg-primary-900/20', iconColor: 'text-primary-600' },
  { path: '/tables', label: 'Tables', icon: Grid3X3, bgColor: 'bg-emerald-50 dark:bg-emerald-900/20', iconColor: 'text-emerald-600' },
  { path: '/kitchen', label: 'Kitchen', icon: ChefHat, bgColor: 'bg-amber-50 dark:bg-amber-900/20', iconColor: 'text-amber-600' },
  { path: '/menus', label: 'Menu', icon: UtensilsCrossed, bgColor: 'bg-purple-50 dark:bg-purple-900/20', iconColor: 'text-purple-600' },
]

function formatCurrency(value) {
  return 'Rp ' + new Intl.NumberFormat('id-ID').format(value)
}

function getStatusBadge(status) {
  const map = {
    pending: 'badge-warning',
    cooking: 'badge-info',
    ready: 'badge-success',
    served: 'badge-success',
    completed: 'badge-success',
    canceled: 'badge-danger',
  }
  return map[status] || 'badge'
}

onMounted(async () => {
  try {
    const { data } = await api.get('/dashboard')
    dashboardData.value = data.data || {}
    stats.value[0].value = formatCurrency(data.data?.daily_sales || 0)
    stats.value[1].value = String(data.data?.daily_orders || 0)
    stats.value[2].value = formatCurrency(data.data?.monthly_sales || 0)
    stats.value[3].value = String(data.data?.active_orders || 0)
  } catch (e) {
    console.error('Dashboard fetch error:', e)
  }

  try {
    const { data } = await api.get('/orders/active')
    activeOrders.value = data.data || []
  } catch (e) {
    console.error('Active orders fetch error:', e)
  }
})
</script>
