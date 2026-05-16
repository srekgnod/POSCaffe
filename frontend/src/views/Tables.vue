<template>
  <div class="space-y-5">
    <!-- Header -->
    <div class="flex items-center justify-between">
      <div class="flex gap-2">
        <button
          v-for="area in areas"
          :key="area"
          :class="['px-4 py-2 rounded-xl text-sm font-medium transition-all', selectedArea === area ? 'bg-primary-600 text-white' : 'bg-surface-100 dark:bg-surface-800 text-surface-600 dark:text-surface-400']"
          @click="selectedArea = area"
        >
          {{ area === 'all' ? 'All Areas' : area.charAt(0).toUpperCase() + area.slice(1) }}
        </button>
      </div>
      <div class="flex gap-3 items-center">
        <div class="flex gap-4 text-xs">
          <span class="flex items-center gap-1.5"><span class="w-3 h-3 rounded-full bg-emerald-500"></span> Available</span>
          <span class="flex items-center gap-1.5"><span class="w-3 h-3 rounded-full bg-red-500"></span> Occupied</span>
          <span class="flex items-center gap-1.5"><span class="w-3 h-3 rounded-full bg-amber-500"></span> Reserved</span>
        </div>
      </div>
    </div>

    <!-- Table Grid -->
    <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-4">
      <div
        v-for="table in filteredTables"
        :key="table.id"
        :class="['card p-5 cursor-pointer hover:shadow-md transition-all duration-200 text-center', getTableClass(table.status)]"
        @click="selectTable(table)"
      >
        <div :class="['w-14 h-14 rounded-2xl mx-auto mb-3 flex items-center justify-center', getTableIconBg(table.status)]">
          <span :class="['text-xl font-bold', getTableIconColor(table.status)]">{{ table.number }}</span>
        </div>
        <h4 class="text-sm font-semibold text-surface-900 dark:text-white">{{ table.name }}</h4>
        <p class="text-xs text-surface-400 mt-1">{{ table.capacity }} seats &bull; {{ table.area }}</p>
        <span :class="['mt-2 inline-block', getStatusBadge(table.status)]">{{ table.status }}</span>
      </div>
    </div>

    <!-- Table Detail Modal -->
    <div v-if="selectedTableDetail" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/50" @click.self="selectedTableDetail = null">
      <div class="card w-full max-w-md p-6">
        <div class="flex items-center justify-between mb-4">
          <h3 class="text-lg font-semibold text-surface-900 dark:text-white">{{ selectedTableDetail.name }}</h3>
          <button @click="selectedTableDetail = null" class="p-1 rounded-lg hover:bg-surface-100 dark:hover:bg-surface-800">
            <X class="w-5 h-5 text-surface-400" />
          </button>
        </div>
        <div class="space-y-3">
          <div class="flex justify-between text-sm">
            <span class="text-surface-500">Status</span>
            <span :class="getStatusBadge(selectedTableDetail.status)">{{ selectedTableDetail.status }}</span>
          </div>
          <div class="flex justify-between text-sm">
            <span class="text-surface-500">Capacity</span>
            <span class="font-medium text-surface-900 dark:text-white">{{ selectedTableDetail.capacity }} seats</span>
          </div>
          <div class="flex justify-between text-sm">
            <span class="text-surface-500">Area</span>
            <span class="font-medium text-surface-900 dark:text-white capitalize">{{ selectedTableDetail.area }}</span>
          </div>
        </div>
        <div class="flex gap-2 mt-6">
          <button @click="updateStatus(selectedTableDetail.id, 'available')" class="btn-success flex-1 text-xs">Available</button>
          <button @click="updateStatus(selectedTableDetail.id, 'occupied')" class="btn-danger flex-1 text-xs">Occupied</button>
          <button @click="updateStatus(selectedTableDetail.id, 'reserved')" class="btn-secondary flex-1 text-xs">Reserved</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import api from '@/api/axios'
import { X } from 'lucide-vue-next'

const tables = ref([])
const selectedArea = ref('all')
const selectedTableDetail = ref(null)
const areas = ['all', 'indoor', 'outdoor', 'vip']

const filteredTables = computed(() => {
  if (selectedArea.value === 'all') return tables.value
  return tables.value.filter(t => t.area === selectedArea.value)
})

function getTableClass(status) {
  const map = {
    available: 'border-emerald-200 dark:border-emerald-800 hover:border-emerald-400',
    occupied: 'border-red-200 dark:border-red-800 hover:border-red-400',
    reserved: 'border-amber-200 dark:border-amber-800 hover:border-amber-400',
  }
  return map[status] || ''
}

function getTableIconBg(status) {
  const map = { available: 'bg-emerald-50 dark:bg-emerald-900/20', occupied: 'bg-red-50 dark:bg-red-900/20', reserved: 'bg-amber-50 dark:bg-amber-900/20' }
  return map[status] || 'bg-surface-100'
}

function getTableIconColor(status) {
  const map = { available: 'text-emerald-600', occupied: 'text-red-600', reserved: 'text-amber-600' }
  return map[status] || 'text-surface-600'
}

function getStatusBadge(status) {
  const map = { available: 'badge-success', occupied: 'badge-danger', reserved: 'badge-warning' }
  return map[status] || 'badge'
}

function selectTable(table) {
  selectedTableDetail.value = table
}

async function updateStatus(id, status) {
  try {
    await api.patch(`/tables/${id}/status`, { status })
    selectedTableDetail.value = null
    fetchTables()
  } catch (e) {
    alert('Error: ' + (e.response?.data?.message || e.message))
  }
}

async function fetchTables() {
  try {
    const { data } = await api.get('/tables')
    tables.value = data.data || []
  } catch (e) {
    console.error('Fetch tables error:', e)
  }
}

onMounted(fetchTables)
</script>
