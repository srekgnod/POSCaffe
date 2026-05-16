<template>
  <div class="space-y-5">
    <div class="flex items-center justify-between">
      <div class="relative w-72">
        <Search class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-surface-400" />
        <input v-model="search" @input="fetchCustomers" type="text" placeholder="Search customers..." class="input pl-10" />
      </div>
      <button @click="showForm = true" class="btn-primary"><Plus class="w-4 h-4 mr-2" /> Add Customer</button>
    </div>

    <div class="card overflow-hidden">
      <table class="w-full">
        <thead>
          <tr class="border-b border-surface-100 dark:border-surface-800">
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Customer</th>
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Phone</th>
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Level</th>
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Points</th>
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Total Spent</th>
            <th class="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-5 py-3">Visits</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in customers" :key="c.id" class="border-b border-surface-50 dark:border-surface-800/50 hover:bg-surface-50 dark:hover:bg-surface-800/30 transition-colors">
            <td class="px-5 py-3">
              <div class="flex items-center gap-3">
                <div class="w-8 h-8 rounded-full bg-gradient-to-br from-blue-400 to-blue-600 flex items-center justify-center">
                  <span class="text-xs font-bold text-white">{{ c.name?.charAt(0) }}</span>
                </div>
                <div>
                  <p class="text-sm font-medium text-surface-900 dark:text-white">{{ c.name }}</p>
                  <p class="text-xs text-surface-400">{{ c.email || '-' }}</p>
                </div>
              </div>
            </td>
            <td class="px-5 py-3 text-sm text-surface-500">{{ c.phone }}</td>
            <td class="px-5 py-3"><span :class="levelClass(c.member_level)" class="text-xs capitalize">{{ c.member_level }}</span></td>
            <td class="px-5 py-3 text-sm font-semibold text-surface-900 dark:text-white">{{ c.points }}</td>
            <td class="px-5 py-3 text-sm text-surface-900 dark:text-white">{{ formatCurrency(c.total_spent) }}</td>
            <td class="px-5 py-3 text-sm text-surface-500">{{ c.visit_count }}</td>
          </tr>
        </tbody>
      </table>
      <div v-if="customers.length === 0" class="text-center py-12 text-surface-400">
        <Users class="w-12 h-12 mx-auto mb-3 opacity-50" />
        <p class="text-sm">No customers found</p>
      </div>
    </div>

    <!-- Add Customer Modal -->
    <div v-if="showForm" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/50" @click.self="showForm = false">
      <div class="card w-full max-w-md p-6">
        <h3 class="text-lg font-semibold text-surface-900 dark:text-white mb-4">Add Customer</h3>
        <form @submit.prevent="createCustomer" class="space-y-4">
          <div><label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Name</label><input v-model="form.name" type="text" class="input" required /></div>
          <div><label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Phone</label><input v-model="form.phone" type="text" class="input" required /></div>
          <div><label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Email</label><input v-model="form.email" type="email" class="input" /></div>
          <div><label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Address</label><textarea v-model="form.address" class="input" rows="2"></textarea></div>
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
import { Search, Plus, Users } from 'lucide-vue-next'

const customers = ref([])
const search = ref('')
const showForm = ref(false)
const form = ref({ name: '', phone: '', email: '', address: '' })

function formatCurrency(v) { return 'Rp ' + new Intl.NumberFormat('id-ID').format(v || 0) }

function levelClass(level) {
  const map = { regular: 'badge-info', silver: 'badge-secondary', gold: 'badge-warning', platinum: 'badge-success' }
  return map[level] || 'badge-info'
}

async function fetchCustomers() {
  try {
    const { data } = await api.get('/customers', { params: { search: search.value } })
    customers.value = data.data?.data || data.data || []
  } catch (e) { console.error(e) }
}

async function createCustomer() {
  try {
    await api.post('/customers', form.value)
    showForm.value = false
    form.value = { name: '', phone: '', email: '', address: '' }
    fetchCustomers()
  } catch (e) { alert('Error: ' + (e.response?.data?.message || e.message)) }
}

onMounted(() => { fetchCustomers() })
</script>
