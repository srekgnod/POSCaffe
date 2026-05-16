<template>
  <div class="space-y-5">
    <div class="flex items-center justify-between">
      <div class="relative w-72">
        <Search class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-surface-400" />
        <input v-model="search" type="text" placeholder="Search menu..." class="input pl-10" />
      </div>
      <button @click="showForm = true" class="btn-primary"><Plus class="w-4 h-4 mr-2" /> Add Menu</button>
    </div>

    <!-- Menu Table -->
    <div class="card overflow-hidden">
      <table class="w-full">
        <thead>
          <tr class="border-b border-surface-100 dark:border-surface-800">
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Menu</th>
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Category</th>
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Price</th>
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Stock</th>
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Status</th>
            <th class="text-right text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="menu in menus" :key="menu.id" class="border-b border-surface-50 dark:border-surface-800/50 hover:bg-surface-50 dark:hover:bg-surface-800/30 transition-colors">
            <td class="px-5 py-3">
              <div class="flex items-center gap-3">
                <div class="w-10 h-10 rounded-xl bg-surface-100 dark:bg-surface-800 flex items-center justify-center">
                  <UtensilsCrossed class="w-5 h-5 text-surface-400" />
                </div>
                <div>
                  <p class="text-sm font-medium text-surface-900 dark:text-white">{{ menu.name }}</p>
                  <p class="text-xs text-surface-400 truncate max-w-[200px]">{{ menu.description }}</p>
                </div>
              </div>
            </td>
            <td class="px-5 py-3"><span class="badge-info">{{ menu.category?.name }}</span></td>
            <td class="px-5 py-3 text-sm font-semibold text-surface-900 dark:text-white">{{ formatCurrency(menu.price) }}</td>
            <td class="px-5 py-3 text-sm text-surface-600 dark:text-surface-400">{{ menu.stock }}</td>
            <td class="px-5 py-3"><span :class="menu.is_available ? 'badge-success' : 'badge-danger'">{{ menu.is_available ? 'Available' : 'Unavailable' }}</span></td>
            <td class="px-5 py-3 text-right">
              <button @click="deleteMenu(menu.id)" class="p-1.5 rounded-lg hover:bg-red-50 dark:hover:bg-red-900/20 text-surface-400 hover:text-red-500 transition-colors">
                <Trash2 class="w-4 h-4" />
              </button>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-if="menus.length === 0" class="text-center py-12 text-surface-400">
        <UtensilsCrossed class="w-12 h-12 mx-auto mb-3 opacity-50" />
        <p class="text-sm">No menu items found</p>
      </div>
    </div>

    <!-- Add Menu Modal -->
    <div v-if="showForm" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/50" @click.self="showForm = false">
      <div class="card w-full max-w-lg p-6">
        <h3 class="text-lg font-semibold text-surface-900 dark:text-white mb-4">Add New Menu</h3>
        <form @submit.prevent="createMenu" class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Name</label>
            <input v-model="form.name" type="text" class="input" required />
          </div>
          <div>
            <label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Category</label>
            <select v-model="form.category_id" class="input" required>
              <option value="">Select category</option>
              <option v-for="cat in categories" :key="cat.id" :value="cat.id">{{ cat.name }}</option>
            </select>
          </div>
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Price</label>
              <input v-model.number="form.price" type="number" class="input" required />
            </div>
            <div>
              <label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Stock</label>
              <input v-model.number="form.stock" type="number" class="input" />
            </div>
          </div>
          <div>
            <label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Description</label>
            <textarea v-model="form.description" class="input" rows="2"></textarea>
          </div>
          <div class="flex items-center gap-2">
            <input v-model="form.is_available" type="checkbox" id="available" class="rounded" />
            <label for="available" class="text-sm text-surface-700 dark:text-surface-300">Available</label>
          </div>
          <div class="flex gap-2 pt-2">
            <button type="button" @click="showForm = false" class="btn-secondary flex-1">Cancel</button>
            <button type="submit" class="btn-primary flex-1">Save Menu</button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import api from '@/api/axios'
import { Search, Plus, UtensilsCrossed, Trash2 } from 'lucide-vue-next'

const menus = ref([])
const categories = ref([])
const search = ref('')
const showForm = ref(false)
const form = ref({ name: '', category_id: '', price: 0, stock: 100, description: '', is_available: true })

function formatCurrency(v) {
  return 'Rp ' + new Intl.NumberFormat('id-ID').format(v)
}

async function fetchMenus() {
  try {
    const { data } = await api.get('/menus?per_page=100&search=' + search.value)
    menus.value = data.data || []
  } catch (e) { console.error(e) }
}

async function createMenu() {
  try {
    await api.post('/menus', form.value)
    showForm.value = false
    form.value = { name: '', category_id: '', price: 0, stock: 100, description: '', is_available: true }
    fetchMenus()
  } catch (e) { alert('Error: ' + (e.response?.data?.message || e.message)) }
}

async function deleteMenu(id) {
  if (!confirm('Delete this menu?')) return
  try {
    await api.delete(`/menus/${id}`)
    fetchMenus()
  } catch (e) { alert('Error: ' + (e.response?.data?.message || e.message)) }
}

onMounted(async () => {
  fetchMenus()
  try {
    const { data } = await api.get('/categories')
    categories.value = data.data || []
  } catch (e) { console.error(e) }
})
</script>
