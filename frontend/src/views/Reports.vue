<template>
  <div class="space-y-5">
    <div class="flex items-center justify-between">
      <div class="flex gap-2">
        <button v-for="p in periods" :key="p" :class="['px-4 py-2 rounded-xl text-sm font-medium transition-all', period === p ? 'bg-primary-600 text-white' : 'bg-surface-100 dark:bg-surface-800 text-surface-600 dark:text-surface-400']" @click="period = p">{{ p }}</button>
      </div>
      <div class="flex gap-2">
        <button class="btn-secondary"><FileDown class="w-4 h-4 mr-2" /> Export PDF</button>
        <button class="btn-secondary"><FileSpreadsheet class="w-4 h-4 mr-2" /> Export Excel</button>
      </div>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-4 gap-5">
      <div class="card p-5"><p class="text-sm text-surface-400">Total Revenue</p><p class="text-2xl font-bold text-surface-900 dark:text-white mt-1">Rp 45,680,000</p></div>
      <div class="card p-5"><p class="text-sm text-surface-400">Total Orders</p><p class="text-2xl font-bold text-surface-900 dark:text-white mt-1">1,245</p></div>
      <div class="card p-5"><p class="text-sm text-surface-400">Avg Order Value</p><p class="text-2xl font-bold text-surface-900 dark:text-white mt-1">Rp 36,700</p></div>
      <div class="card p-5"><p class="text-sm text-surface-400">Net Profit</p><p class="text-2xl font-bold text-emerald-600 mt-1">Rp 18,272,000</p></div>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-5">
      <div class="card p-6">
        <h3 class="text-lg font-semibold text-surface-900 dark:text-white mb-4">Revenue Chart</h3>
        <div class="h-64 flex items-center justify-center text-surface-400">
          <BarChart3 class="w-8 h-8 mr-2" /><span>Revenue chart with live data</span>
        </div>
      </div>
      <div class="card p-6">
        <h3 class="text-lg font-semibold text-surface-900 dark:text-white mb-4">Top Selling Menu</h3>
        <div class="h-64 flex items-center justify-center text-surface-400">
          <PieChart class="w-8 h-8 mr-2" /><span>Menu distribution chart</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { BarChart3, PieChart, FileDown, FileSpreadsheet } from 'lucide-vue-next'
const period = ref('Monthly')
const periods = ['Daily', 'Weekly', 'Monthly', 'Yearly']
</script>
