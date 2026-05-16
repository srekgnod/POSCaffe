<template>
  <div class="min-h-screen flex items-center justify-center bg-gradient-to-br from-surface-900 via-surface-800 to-primary-900 p-4">
    <div class="w-full max-w-md">
      <!-- Logo -->
      <div class="text-center mb-8">
        <div class="w-16 h-16 rounded-2xl bg-gradient-to-br from-primary-500 to-primary-700 flex items-center justify-center mx-auto mb-4 shadow-glow">
          <Coffee class="w-8 h-8 text-white" />
        </div>
        <h1 class="text-3xl font-bold text-white">CafePOS</h1>
        <p class="text-surface-400 mt-1">Modern Point of Sale System</p>
      </div>

      <!-- Login Card -->
      <div class="card p-8">
        <h2 class="text-xl font-semibold text-surface-900 dark:text-white mb-6">Sign in to your account</h2>

        <form @submit.prevent="handleLogin" class="space-y-5">
          <div>
            <label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1.5">Email</label>
            <div class="relative">
              <Mail class="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-surface-400" />
              <input
                v-model="email"
                type="email"
                placeholder="Enter your email"
                class="input pl-10"
                required
              />
            </div>
          </div>

          <div>
            <label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1.5">Password</label>
            <div class="relative">
              <Lock class="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-surface-400" />
              <input
                v-model="password"
                :type="showPassword ? 'text' : 'password'"
                placeholder="Enter your password"
                class="input pl-10 pr-10"
                required
              />
              <button type="button" @click="showPassword = !showPassword" class="absolute right-3 top-1/2 -translate-y-1/2 text-surface-400 hover:text-surface-600">
                <EyeOff v-if="showPassword" class="w-5 h-5" />
                <Eye v-else class="w-5 h-5" />
              </button>
            </div>
          </div>

          <div v-if="error" class="p-3 rounded-xl bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800">
            <p class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
          </div>

          <button type="submit" :disabled="authStore.loading" class="btn-primary w-full py-3 text-base">
            <Loader2 v-if="authStore.loading" class="w-5 h-5 animate-spin mr-2" />
            {{ authStore.loading ? 'Signing in...' : 'Sign In' }}
          </button>
        </form>

        <!-- Demo Credentials -->
        <div class="mt-6 p-4 rounded-xl bg-surface-50 dark:bg-surface-800 border border-surface-100 dark:border-surface-700">
          <p class="text-xs font-semibold text-surface-500 uppercase tracking-wider mb-3">Demo Accounts</p>
          <div class="space-y-2">
            <button
              v-for="demo in demoAccounts"
              :key="demo.email"
              @click="fillDemo(demo)"
              class="w-full flex items-center justify-between p-2 rounded-lg hover:bg-surface-100 dark:hover:bg-surface-700 transition-colors text-left"
            >
              <div>
                <p class="text-sm font-medium text-surface-700 dark:text-surface-300">{{ demo.role }}</p>
                <p class="text-xs text-surface-400">{{ demo.email }}</p>
              </div>
              <ChevronRight class="w-4 h-4 text-surface-400" />
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { Coffee, Mail, Lock, Eye, EyeOff, Loader2, ChevronRight } from 'lucide-vue-next'

const router = useRouter()
const authStore = useAuthStore()

const email = ref('')
const password = ref('')
const showPassword = ref(false)
const error = ref('')

const demoAccounts = [
  { role: 'Owner', email: 'owner@cafepos.com', password: 'password123' },
  { role: 'Admin', email: 'admin@cafepos.com', password: 'password123' },
  { role: 'Kasir', email: 'kasir@cafepos.com', password: 'password123' },
  { role: 'Waiter', email: 'waiter@cafepos.com', password: 'password123' },
  { role: 'Kitchen', email: 'kitchen@cafepos.com', password: 'password123' },
]

function fillDemo(demo) {
  email.value = demo.email
  password.value = demo.password
}

const roleDefaultRoute = {
  owner: '/',
  admin: '/',
  kasir: '/pos',
  waiter: '/pos',
  kitchen: '/kitchen',
}

async function handleLogin() {
  error.value = ''
  try {
    await authStore.login(email.value, password.value)
    const role = authStore.userRole
    router.push(roleDefaultRoute[role] || '/')
  } catch (e) {
    error.value = e
  }
}
</script>
