<template>
  <div class="flex gap-5 h-[calc(100vh-8rem)]">
    <!-- Left: Menu Selection -->
    <div class="flex-1 flex flex-col min-w-0">
      <!-- Order Type & Search -->
      <div class="flex items-center gap-3 mb-4">
        <div class="flex bg-surface-100 dark:bg-surface-800 rounded-xl p-1">
          <button
            v-for="type in orderTypes"
            :key="type.value"
            :class="['px-4 py-2 rounded-lg text-sm font-medium transition-all', orderStore.orderType === type.value ? 'bg-white dark:bg-surface-700 text-primary-600 shadow-sm' : 'text-surface-500 hover:text-surface-700']"
            @click="orderStore.orderType = type.value"
          >
            {{ type.label }}
          </button>
        </div>
        <div class="flex-1 relative">
          <Search class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-surface-400" />
          <input v-model="searchQuery" type="text" placeholder="Search menu..." class="input pl-10" />
        </div>
      </div>

      <!-- Categories -->
      <div class="flex gap-2 mb-4 overflow-x-auto scrollbar-hide pb-1">
        <button
          :class="['px-4 py-2 rounded-xl text-sm font-medium whitespace-nowrap transition-all', !selectedCategory ? 'bg-primary-600 text-white' : 'bg-surface-100 dark:bg-surface-800 text-surface-600 dark:text-surface-400 hover:bg-surface-200']"
          @click="selectedCategory = null"
        >
          All
        </button>
        <button
          v-for="cat in categories"
          :key="cat.id"
          :class="['px-4 py-2 rounded-xl text-sm font-medium whitespace-nowrap transition-all', selectedCategory === cat.id ? 'bg-primary-600 text-white' : 'bg-surface-100 dark:bg-surface-800 text-surface-600 dark:text-surface-400 hover:bg-surface-200']"
          @click="selectedCategory = cat.id"
        >
          {{ cat.name }}
        </button>
      </div>

      <!-- Menu Grid -->
      <div class="flex-1 overflow-y-auto scrollbar-hide">
        <div class="grid grid-cols-2 md:grid-cols-3 xl:grid-cols-4 gap-3">
          <button
            v-for="menu in filteredMenus"
            :key="menu.id"
            @click="addToCart(menu)"
            class="card p-4 text-left hover:border-primary-300 dark:hover:border-primary-700 hover:shadow-md transition-all duration-200 group"
            :class="{ 'opacity-50 pointer-events-none': !menu.is_available }"
          >
            <div class="w-full h-24 rounded-xl bg-gradient-to-br from-surface-100 to-surface-200 dark:from-surface-800 dark:to-surface-700 flex items-center justify-center mb-3 overflow-hidden">
              <UtensilsCrossed class="w-8 h-8 text-surface-300 dark:text-surface-600 group-hover:scale-110 transition-transform" />
            </div>
            <h4 class="text-sm font-semibold text-surface-900 dark:text-white truncate">{{ menu.name }}</h4>
            <p class="text-xs text-surface-400 mt-0.5 truncate">{{ menu.category?.name }}</p>
            <div class="flex items-center justify-between mt-2">
              <span class="text-sm font-bold text-primary-600">{{ formatCurrency(menu.price) }}</span>
              <span v-if="!menu.is_available" class="badge-danger text-[10px]">Habis</span>
            </div>
          </button>
        </div>

        <div v-if="filteredMenus.length === 0" class="flex flex-col items-center justify-center h-40 text-surface-400">
          <Search class="w-10 h-10 mb-2 opacity-50" />
          <p class="text-sm">No menu items found</p>
        </div>
      </div>
    </div>

    <!-- Right: Cart -->
    <div class="w-96 flex flex-col card">
      <!-- Cart Header -->
      <div class="p-4 border-b border-surface-100 dark:border-surface-800">
        <div class="flex items-center justify-between">
          <h3 class="text-lg font-semibold text-surface-900 dark:text-white">Current Order</h3>
          <span class="badge-info">{{ orderStore.cartCount }} items</span>
        </div>
        <!-- Table Selection for Dine In -->
        <div v-if="orderStore.orderType === 'dine_in'" class="mt-3">
          <select v-model="orderStore.selectedTable" class="input text-sm">
            <option :value="null">Select Table</option>
            <option v-for="table in tables" :key="table.id" :value="table" :disabled="table.status !== 'available'">
              {{ table.name }} ({{ table.capacity }} seats) {{ table.status !== 'available' ? '- ' + table.status : '' }}
            </option>
          </select>
        </div>
      </div>

      <!-- Cart Items -->
      <div class="flex-1 overflow-y-auto p-4 space-y-3 scrollbar-hide">
        <div v-for="(item, index) in orderStore.cart" :key="index" class="flex gap-3 p-3 rounded-xl bg-surface-50 dark:bg-surface-800">
          <div class="flex-1 min-w-0">
            <h4 class="text-sm font-medium text-surface-900 dark:text-white truncate">{{ item.name }}</h4>
            <p v-if="item.variants" class="text-xs text-surface-400 mt-0.5">{{ item.variants }}</p>
            <p class="text-sm font-semibold text-primary-600 mt-1">{{ formatCurrency(item.price) }}</p>
          </div>
          <div class="flex items-center gap-2">
            <button @click="orderStore.updateQuantity(index, item.quantity - 1)" class="w-7 h-7 rounded-lg bg-surface-200 dark:bg-surface-700 flex items-center justify-center hover:bg-surface-300 transition-colors">
              <Minus class="w-3 h-3" />
            </button>
            <span class="w-8 text-center text-sm font-semibold text-surface-900 dark:text-white">{{ item.quantity }}</span>
            <button @click="orderStore.updateQuantity(index, item.quantity + 1)" class="w-7 h-7 rounded-lg bg-surface-200 dark:bg-surface-700 flex items-center justify-center hover:bg-surface-300 transition-colors">
              <Plus class="w-3 h-3" />
            </button>
          </div>
        </div>

        <div v-if="orderStore.cart.length === 0" class="flex flex-col items-center justify-center h-40 text-surface-400">
          <ShoppingCart class="w-10 h-10 mb-2 opacity-50" />
          <p class="text-sm">Cart is empty</p>
          <p class="text-xs mt-1">Select items from the menu</p>
        </div>
      </div>

      <!-- Cart Summary -->
      <div v-if="orderStore.cart.length > 0" class="p-4 border-t border-surface-100 dark:border-surface-800 space-y-3">
        <div class="space-y-2 text-sm">
          <div class="flex justify-between text-surface-500">
            <span>Subtotal</span>
            <span>{{ formatCurrency(orderStore.cartTotal) }}</span>
          </div>
          <div v-if="orderStore.discountAmount > 0" class="flex justify-between text-red-500">
            <span>Discount</span>
            <span>-{{ formatCurrency(orderStore.discountAmount) }}</span>
          </div>
          <div class="flex justify-between text-surface-500">
            <span>Tax (10%)</span>
            <span>{{ formatCurrency(orderStore.taxAmount) }}</span>
          </div>
          <div class="flex justify-between text-surface-500">
            <span>Service (5%)</span>
            <span>{{ formatCurrency(orderStore.serviceAmount) }}</span>
          </div>
          <div class="flex justify-between text-lg font-bold text-surface-900 dark:text-white pt-2 border-t border-surface-100 dark:border-surface-800">
            <span>Total</span>
            <span>{{ formatCurrency(orderStore.grandTotal) }}</span>
          </div>
        </div>

        <div class="flex gap-2">
          <button @click="orderStore.clearCart()" class="btn-secondary flex-1">
            <Trash2 class="w-4 h-4 mr-1" /> Clear
          </button>
          <button @click="submitOrder" :disabled="orderStore.loading" class="btn-primary flex-1">
            <Loader2 v-if="orderStore.loading" class="w-4 h-4 mr-1 animate-spin" />
            <Send v-else class="w-4 h-4 mr-1" />
            {{ orderStore.loading ? 'Processing...' : 'Place Order' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useOrderStore } from '@/stores/order'
import api from '@/api/axios'
import {
  Search, UtensilsCrossed, ShoppingCart, Minus, Plus,
  Trash2, Send, Loader2,
} from 'lucide-vue-next'

const orderStore = useOrderStore()
const searchQuery = ref('')
const selectedCategory = ref(null)
const menus = ref([])
const categories = ref([])
const tables = ref([])

const orderTypes = [
  { value: 'dine_in', label: 'Dine In' },
  { value: 'take_away', label: 'Take Away' },
  { value: 'delivery', label: 'Delivery' },
]

const filteredMenus = computed(() => {
  let result = menus.value
  if (selectedCategory.value) {
    result = result.filter((m) => m.category_id === selectedCategory.value)
  }
  if (searchQuery.value) {
    const q = searchQuery.value.toLowerCase()
    result = result.filter((m) => m.name.toLowerCase().includes(q))
  }
  return result
})

function addToCart(menu) {
  orderStore.addToCart(menu)
}

function formatCurrency(value) {
  return 'Rp ' + new Intl.NumberFormat('id-ID').format(Math.round(value))
}

async function submitOrder() {
  try {
    await orderStore.submitOrder()
    alert('Order created successfully!')
  } catch (e) {
    alert('Error: ' + e)
  }
}

onMounted(async () => {
  try {
    const [menuRes, catRes, tableRes] = await Promise.all([
      api.get('/menus?per_page=100'),
      api.get('/categories'),
      api.get('/tables'),
    ])
    menus.value = menuRes.data.data || []
    categories.value = catRes.data.data || []
    tables.value = tableRes.data.data || []
  } catch (e) {
    console.error('POS data fetch error:', e)
  }
})
</script>
