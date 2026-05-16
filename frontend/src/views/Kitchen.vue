<template>
  <div class="space-y-5">
    <!-- Header -->
    <div class="flex items-center justify-between">
      <div class="flex gap-2">
        <button
          v-for="f in filters"
          :key="f.value"
          :class="['px-4 py-2 rounded-xl text-sm font-medium transition-all', activeFilter === f.value ? 'bg-primary-600 text-white' : 'bg-surface-100 dark:bg-surface-800 text-surface-600 dark:text-surface-400 hover:bg-surface-200']"
          @click="activeFilter = f.value"
        >
          {{ f.label }}
          <span v-if="f.count > 0" class="ml-1.5 px-1.5 py-0.5 bg-white/20 rounded-md text-[10px]">{{ f.count }}</span>
        </button>
      </div>
      <router-link to="/kitchen-display" class="btn-primary">
        <Maximize class="w-4 h-4 mr-2" /> Fullscreen KDS
      </router-link>
    </div>

    <!-- Orders Grid -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
      <div
        v-for="order in filteredOrders"
        :key="order.id"
        :class="['card overflow-hidden', getOrderBorderColor(order.status)]"
      >
        <!-- Order Header -->
        <div :class="['px-4 py-3 flex items-center justify-between', getOrderHeaderBg(order.status)]">
          <div>
            <p class="text-sm font-bold text-surface-900 dark:text-white">{{ order.order_number }}</p>
            <p class="text-xs text-surface-500">Table {{ order.table?.name || 'N/A' }} &bull; {{ formatTime(order.created_at) }}</p>
          </div>
          <span :class="getStatusBadge(order.status)">{{ order.status }}</span>
        </div>

        <!-- Items -->
        <div class="p-4 space-y-2">
          <div v-for="item in order.items" :key="item.id" class="flex items-center justify-between py-1.5">
            <div class="flex items-center gap-2">
              <span class="w-6 h-6 rounded-md bg-primary-100 dark:bg-primary-900/30 flex items-center justify-center text-xs font-bold text-primary-700">{{ item.quantity }}</span>
              <div>
                <p class="text-sm font-medium text-surface-900 dark:text-white">{{ item.menu_name }}</p>
                <p v-if="item.notes" class="text-xs text-surface-400">{{ item.notes }}</p>
              </div>
            </div>
            <button
              v-if="item.status === 'pending'"
              @click="updateItemStatus(item.id, 'cooking')"
              class="text-xs px-2 py-1 rounded-md bg-amber-100 text-amber-700 hover:bg-amber-200 transition-colors"
            >
              Cook
            </button>
            <button
              v-else-if="item.status === 'cooking'"
              @click="updateItemStatus(item.id, 'ready')"
              class="text-xs px-2 py-1 rounded-md bg-emerald-100 text-emerald-700 hover:bg-emerald-200 transition-colors"
            >
              Ready
            </button>
            <span v-else class="badge-success text-[10px]">Done</span>
          </div>
        </div>

        <!-- Footer Actions -->
        <div class="px-4 py-3 border-t border-surface-100 dark:border-surface-800 flex gap-2">
          <button
            v-if="order.status === 'pending'"
            @click="updateOrderStatus(order.id, 'cooking')"
            class="btn-primary flex-1 text-xs py-2"
          >
            <ChefHat class="w-3 h-3 mr-1" /> Start Cooking
          </button>
          <button
            v-else-if="order.status === 'cooking'"
            @click="updateOrderStatus(order.id, 'ready')"
            class="btn-success flex-1 text-xs py-2"
          >
            <Check class="w-3 h-3 mr-1" /> Ready to Serve
          </button>
          <button
            v-else-if="order.status === 'ready'"
            @click="updateOrderStatus(order.id, 'served')"
            class="btn-secondary flex-1 text-xs py-2"
          >
            <Send class="w-3 h-3 mr-1" /> Served
          </button>
        </div>

        <!-- Timer -->
        <div class="px-4 py-2 bg-surface-50 dark:bg-surface-800 flex items-center gap-2 text-xs text-surface-400">
          <Clock class="w-3 h-3" />
          <span>{{ getElapsedTime(order.created_at) }}</span>
        </div>
      </div>
    </div>

    <div v-if="filteredOrders.length === 0" class="card p-16 text-center">
      <ChefHat class="w-16 h-16 mx-auto text-surface-300 dark:text-surface-600 mb-4" />
      <h3 class="text-lg font-semibold text-surface-900 dark:text-white">No orders in kitchen</h3>
      <p class="text-surface-400 mt-1">New orders will appear here in realtime</p>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import api from '@/api/axios'
import { ChefHat, Check, Send, Clock, Maximize } from 'lucide-vue-next'

const orders = ref([])
const activeFilter = ref('all')
let refreshInterval = null

const filters = computed(() => [
  { value: 'all', label: 'All', count: orders.value.length },
  { value: 'pending', label: 'Pending', count: orders.value.filter(o => o.status === 'pending').length },
  { value: 'cooking', label: 'Cooking', count: orders.value.filter(o => o.status === 'cooking').length },
  { value: 'ready', label: 'Ready', count: orders.value.filter(o => o.status === 'ready').length },
])

const filteredOrders = computed(() => {
  if (activeFilter.value === 'all') return orders.value
  return orders.value.filter(o => o.status === activeFilter.value)
})

function getStatusBadge(status) {
  const map = { pending: 'badge-warning', cooking: 'badge-info', ready: 'badge-success', served: 'badge-success' }
  return map[status] || 'badge'
}

function getOrderBorderColor(status) {
  const map = { pending: 'border-l-4 border-l-amber-400', cooking: 'border-l-4 border-l-blue-400', ready: 'border-l-4 border-l-emerald-400' }
  return map[status] || ''
}

function getOrderHeaderBg(status) {
  const map = { pending: 'bg-amber-50/50 dark:bg-amber-900/10', cooking: 'bg-blue-50/50 dark:bg-blue-900/10', ready: 'bg-emerald-50/50 dark:bg-emerald-900/10' }
  return map[status] || ''
}

function formatTime(dateStr) {
  return new Date(dateStr).toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' })
}

function getElapsedTime(dateStr) {
  const diff = Math.floor((Date.now() - new Date(dateStr).getTime()) / 1000)
  const min = Math.floor(diff / 60)
  const sec = diff % 60
  return `${min}m ${sec}s ago`
}

async function fetchOrders() {
  try {
    const { data } = await api.get('/orders/active')
    orders.value = data.data || []
  } catch (e) {
    console.error('Fetch kitchen orders error:', e)
  }
}

async function updateOrderStatus(id, status) {
  try {
    await api.patch(`/orders/${id}/status`, { status })
    fetchOrders()
  } catch (e) {
    alert('Error: ' + (e.response?.data?.message || e.message))
  }
}

async function updateItemStatus(id, status) {
  try {
    await api.patch(`/orders/items/${id}/status`, { status })
    fetchOrders()
  } catch (e) {
    alert('Error: ' + (e.response?.data?.message || e.message))
  }
}

onMounted(() => {
  fetchOrders()
  refreshInterval = setInterval(fetchOrders, 5000)
})

onUnmounted(() => {
  if (refreshInterval) clearInterval(refreshInterval)
})
</script>
