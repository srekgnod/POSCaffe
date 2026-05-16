<template>
  <div class="space-y-5">
    <div class="flex items-center justify-between">
      <div class="flex gap-2">
        <button v-for="s in statusFilters" :key="s.value" :class="['px-4 py-2 rounded-xl text-sm font-medium transition-all', statusFilter === s.value ? 'bg-primary-600 text-white' : 'bg-surface-100 dark:bg-surface-800 text-surface-600 dark:text-surface-400']" @click="statusFilter = s.value">{{ s.label }}</button>
      </div>
    </div>

    <div class="card overflow-hidden">
      <table class="w-full">
        <thead>
          <tr class="border-b border-surface-100 dark:border-surface-800">
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Order #</th>
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Type</th>
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Table</th>
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Items</th>
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Total</th>
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Status</th>
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Time</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="order in orders" :key="order.id" class="border-b border-surface-50 dark:border-surface-800/50 hover:bg-surface-50 dark:hover:bg-surface-800/30 transition-colors">
            <td class="px-5 py-3 text-sm font-semibold text-primary-600">{{ order.order_number }}</td>
            <td class="px-5 py-3"><span class="badge-info capitalize text-xs">{{ order.order_type?.replace('_', ' ') }}</span></td>
            <td class="px-5 py-3 text-sm text-surface-600 dark:text-surface-400">{{ order.table?.name || '-' }}</td>
            <td class="px-5 py-3 text-sm text-surface-600 dark:text-surface-400">{{ order.items?.length || 0 }} items</td>
            <td class="px-5 py-3 text-sm font-semibold text-surface-900 dark:text-white">{{ formatCurrency(order.grand_total) }}</td>
            <td class="px-5 py-3"><span :class="getStatusBadge(order.status)">{{ order.status }}</span></td>
            <td class="px-5 py-3 text-xs text-surface-400">{{ formatDate(order.created_at) }}</td>
          </tr>
        </tbody>
      </table>
      <div v-if="orders.length === 0" class="text-center py-12 text-surface-400">
        <ClipboardList class="w-12 h-12 mx-auto mb-3 opacity-50" />
        <p class="text-sm">No orders found</p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'
import api from '@/api/axios'
import { ClipboardList } from 'lucide-vue-next'

const orders = ref([])
const statusFilter = ref('')
const statusFilters = [
  { value: '', label: 'All' },
  { value: 'pending', label: 'Pending' },
  { value: 'cooking', label: 'Cooking' },
  { value: 'ready', label: 'Ready' },
  { value: 'completed', label: 'Completed' },
  { value: 'canceled', label: 'Canceled' },
]

function formatCurrency(v) { return 'Rp ' + new Intl.NumberFormat('id-ID').format(v || 0) }
function formatDate(d) { return new Date(d).toLocaleString('id-ID') }
function getStatusBadge(s) {
  const m = { pending: 'badge-warning', cooking: 'badge-info', ready: 'badge-success', completed: 'badge-success', served: 'badge-success', canceled: 'badge-danger' }
  return m[s] || 'badge'
}

async function fetchOrders() {
  try {
    const { data } = await api.get('/orders', { params: { status: statusFilter.value, per_page: 50 } })
    orders.value = data.data || []
  } catch (e) { console.error(e) }
}

watch(statusFilter, fetchOrders)
onMounted(fetchOrders)
</script>
