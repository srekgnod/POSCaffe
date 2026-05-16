<template>
  <div class="space-y-5">
    <div class="flex items-center justify-between">
      <div class="relative w-72">
        <Search class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-surface-400" />
        <input v-model="search" @input="fetchItems" type="text" placeholder="Search inventory..." class="input pl-10" />
      </div>
      <button @click="showForm = true" class="btn-primary"><Plus class="w-4 h-4 mr-2" /> Add Item</button>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-3 gap-5">
      <div class="card p-5">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-xl bg-emerald-50 dark:bg-emerald-900/20 flex items-center justify-center"><Package class="w-5 h-5 text-emerald-600" /></div>
          <div><p class="text-2xl font-bold text-surface-900 dark:text-white">{{ stats.total_items || 0 }}</p><p class="text-sm text-surface-400">Total Items</p></div>
        </div>
      </div>
      <div class="card p-5">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-xl bg-amber-50 dark:bg-amber-900/20 flex items-center justify-center"><AlertTriangle class="w-5 h-5 text-amber-600" /></div>
          <div><p class="text-2xl font-bold text-surface-900 dark:text-white">{{ stats.low_stock || 0 }}</p><p class="text-sm text-surface-400">Low Stock</p></div>
        </div>
      </div>
      <div class="card p-5">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-xl bg-red-50 dark:bg-red-900/20 flex items-center justify-center"><XCircle class="w-5 h-5 text-red-600" /></div>
          <div><p class="text-2xl font-bold text-surface-900 dark:text-white">{{ stats.out_of_stock || 0 }}</p><p class="text-sm text-surface-400">Out of Stock</p></div>
        </div>
      </div>
    </div>

    <div class="card overflow-hidden">
      <table class="w-full">
        <thead>
          <tr class="border-b border-surface-100 dark:border-surface-800">
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Item</th>
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">SKU</th>
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Stock</th>
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Min Stock</th>
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Unit</th>
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Cost</th>
            <th class="text-right text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in items" :key="item.id" class="border-b border-surface-50 dark:border-surface-800/50 hover:bg-surface-50 dark:hover:bg-surface-800/30 transition-colors">
            <td class="px-5 py-3 text-sm font-medium text-surface-900 dark:text-white">{{ item.name }}</td>
            <td class="px-5 py-3 text-sm text-surface-500">{{ item.sku || '-' }}</td>
            <td class="px-5 py-3">
              <span :class="item.stock <= item.min_stock ? 'text-red-600 font-bold' : 'text-surface-900 dark:text-white'" class="text-sm">{{ item.stock }}</span>
            </td>
            <td class="px-5 py-3 text-sm text-surface-500">{{ item.min_stock }}</td>
            <td class="px-5 py-3 text-sm text-surface-500">{{ item.unit }}</td>
            <td class="px-5 py-3 text-sm text-surface-900 dark:text-white">{{ formatCurrency(item.cost_price) }}</td>
            <td class="px-5 py-3 text-right">
              <button @click="deleteItem(item.id)" class="p-1.5 rounded-lg hover:bg-red-50 dark:hover:bg-red-900/20 text-surface-400 hover:text-red-500 transition-colors"><Trash2 class="w-4 h-4" /></button>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-if="items.length === 0" class="text-center py-12 text-surface-400">
        <Package class="w-12 h-12 mx-auto mb-3 opacity-50" />
        <p class="text-sm">No inventory items found</p>
      </div>
    </div>

    <!-- Add Item Modal -->
    <div v-if="showForm" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/50" @click.self="showForm = false">
      <div class="card w-full max-w-lg p-6">
        <h3 class="text-lg font-semibold text-surface-900 dark:text-white mb-4">Add Inventory Item</h3>
        <form @submit.prevent="createItem" class="space-y-4">
          <div><label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Name</label><input v-model="form.name" type="text" class="input" required /></div>
          <div class="grid grid-cols-2 gap-4">
            <div><label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">SKU</label><input v-model="form.sku" type="text" class="input" /></div>
            <div><label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Unit</label><input v-model="form.unit" type="text" class="input" placeholder="kg, pcs, liter" /></div>
          </div>
          <div class="grid grid-cols-3 gap-4">
            <div><label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Stock</label><input v-model.number="form.stock" type="number" class="input" /></div>
            <div><label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Min Stock</label><input v-model.number="form.min_stock" type="number" class="input" /></div>
            <div><label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Cost Price</label><input v-model.number="form.cost_price" type="number" class="input" /></div>
          </div>
          <div class="flex gap-2 pt-2">
            <button type="button" @click="showForm = false" class="btn-secondary flex-1">Cancel</button>
            <button type="submit" class="btn-primary flex-1">Save</button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import api from '@/api/axios'
import { Search, Plus, Package, AlertTriangle, XCircle, Trash2 } from 'lucide-vue-next'

const items = ref([])
const stats = ref({})
const search = ref('')
const showForm = ref(false)
const form = ref({ name: '', sku: '', unit: 'pcs', stock: 0, min_stock: 0, cost_price: 0 })

function formatCurrency(v) { return 'Rp ' + new Intl.NumberFormat('id-ID').format(v || 0) }

async function fetchItems() {
  try {
    const { data } = await api.get('/inventory', { params: { search: search.value, per_page: 100 } })
    items.value = data.data || []
  } catch (e) { console.error(e) }
}

async function fetchStats() {
  try {
    const { data } = await api.get('/inventory/stats')
    stats.value = data.data || {}
  } catch (e) { console.error(e) }
}

async function createItem() {
  try {
    await api.post('/inventory', form.value)
    showForm.value = false
    form.value = { name: '', sku: '', unit: 'pcs', stock: 0, min_stock: 0, cost_price: 0 }
    fetchItems()
    fetchStats()
  } catch (e) { alert('Error: ' + (e.response?.data?.message || e.message)) }
}

async function deleteItem(id) {
  if (!confirm('Delete this item?')) return
  try {
    await api.delete(`/inventory/${id}`)
    fetchItems()
    fetchStats()
  } catch (e) { alert('Error: ' + (e.response?.data?.message || e.message)) }
}

onMounted(() => { fetchItems(); fetchStats() })
</script>
