<template>
  <div class="min-h-screen bg-surface-950 p-4">
    <!-- Header -->
    <div class="flex items-center justify-between mb-4">
      <div class="flex items-center gap-3">
        <div class="w-10 h-10 rounded-xl bg-gradient-to-br from-primary-500 to-primary-700 flex items-center justify-center">
          <ChefHat class="w-5 h-5 text-white" />
        </div>
        <div>
          <h1 class="text-xl font-bold text-white">Kitchen Display System</h1>
          <p class="text-xs text-surface-400">{{ currentTime }}</p>
        </div>
      </div>
      <div class="flex items-center gap-3">
        <span class="badge-success">{{ orders.filter(o => o.status === 'pending').length }} Pending</span>
        <span class="badge-info">{{ orders.filter(o => o.status === 'cooking').length }} Cooking</span>
        <span class="badge-success">{{ orders.filter(o => o.status === 'ready').length }} Ready</span>
        <router-link to="/kitchen" class="px-4 py-2 rounded-xl bg-surface-800 text-surface-300 hover:bg-surface-700 text-sm font-medium transition-colors">
          <Minimize class="w-4 h-4 inline mr-1" /> Exit Fullscreen
        </router-link>
      </div>
    </div>

    <!-- Orders Grid -->
    <div class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5 gap-3">
      <div v-for="order in orders" :key="order.id" :class="['rounded-2xl overflow-hidden', getCardBg(order.status)]">
        <div class="px-4 py-3 flex items-center justify-between">
          <div>
            <p class="text-sm font-bold text-white">{{ order.order_number }}</p>
            <p class="text-xs text-surface-400">Table {{ order.table?.name || '-' }}</p>
          </div>
          <span :class="getStatusBadge(order.status)" class="text-[10px]">{{ order.status }}</span>
        </div>
        <div class="px-4 pb-3 space-y-1.5">
          <div v-for="item in order.items" :key="item.id" class="flex items-center gap-2">
            <span class="w-5 h-5 rounded bg-white/10 flex items-center justify-center text-[10px] font-bold text-white">{{ item.quantity }}</span>
            <span class="text-sm text-surface-200 truncate">{{ item.menu_name }}</span>
          </div>
        </div>
        <div class="px-4 py-2 bg-black/20 flex items-center justify-between">
          <span class="text-[10px] text-surface-400 flex items-center gap-1"><Clock class="w-3 h-3" /> {{ getElapsed(order.created_at) }}</span>
          <button v-if="order.status === 'pending'" @click="updateStatus(order.id, 'cooking')" class="text-[10px] px-2 py-1 rounded bg-amber-500 text-white font-medium">Start</button>
          <button v-else-if="order.status === 'cooking'" @click="updateStatus(order.id, 'ready')" class="text-[10px] px-2 py-1 rounded bg-emerald-500 text-white font-medium">Done</button>
        </div>
      </div>
    </div>

    <div v-if="orders.length === 0" class="flex flex-col items-center justify-center h-[60vh] text-surface-500">
      <ChefHat class="w-20 h-20 mb-4 opacity-30" />
      <p class="text-xl font-semibold">No active orders</p>
      <p class="text-sm mt-1">Waiting for new orders...</p>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import api from '@/api/axios'
import { ChefHat, Clock, Minimize } from 'lucide-vue-next'

const orders = ref([])
const currentTime = ref('')
let refreshInterval = null
let clockInterval = null

function getCardBg(s) {
  const m = { pending: 'bg-amber-900/50 border border-amber-700/50', cooking: 'bg-blue-900/50 border border-blue-700/50', ready: 'bg-emerald-900/50 border border-emerald-700/50' }
  return m[s] || 'bg-surface-800'
}

function getStatusBadge(s) {
  const m = { pending: 'badge-warning', cooking: 'badge-info', ready: 'badge-success' }
  return m[s] || 'badge'
}

function getElapsed(d) {
  const diff = Math.floor((Date.now() - new Date(d).getTime()) / 1000)
  return `${Math.floor(diff / 60)}m ${diff % 60}s`
}

function updateClock() {
  currentTime.value = new Date().toLocaleString('id-ID')
}

async function fetchOrders() {
  try {
    const { data } = await api.get('/orders/active')
    orders.value = data.data || []
  } catch (e) { console.error(e) }
}

async function updateStatus(id, status) {
  try {
    await api.patch(`/orders/${id}/status`, { status })
    fetchOrders()
  } catch (e) { console.error(e) }
}

onMounted(() => {
  fetchOrders()
  updateClock()
  refreshInterval = setInterval(fetchOrders, 5000)
  clockInterval = setInterval(updateClock, 1000)
})

onUnmounted(() => {
  if (refreshInterval) clearInterval(refreshInterval)
  if (clockInterval) clearInterval(clockInterval)
})
</script>
