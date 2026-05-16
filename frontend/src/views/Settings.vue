<template>
  <div class="space-y-5">
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-5">
      <!-- Sidebar -->
      <div class="card p-4">
        <nav class="space-y-1">
          <button v-for="tab in tabs" :key="tab.id" :class="['w-full flex items-center gap-3 px-4 py-3 rounded-xl text-sm font-medium transition-all text-left', activeTab === tab.id ? 'bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-400' : 'text-surface-600 dark:text-surface-400 hover:bg-surface-50 dark:hover:bg-surface-800']" @click="activeTab = tab.id">
            <component :is="tab.icon" class="w-5 h-5" />
            {{ tab.label }}
          </button>
        </nav>
      </div>

      <!-- Content -->
      <div class="lg:col-span-2 card p-6">
        <!-- Cafe Profile -->
        <div v-if="activeTab === 'profile'">
          <h3 class="text-lg font-semibold text-surface-900 dark:text-white mb-4">Cafe Profile</h3>
          <div class="space-y-4">
            <div><label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Cafe Name</label><input v-model="cafeSettings.cafe_name" type="text" class="input" /></div>
            <div><label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Address</label><textarea v-model="cafeSettings.cafe_address" class="input" rows="2"></textarea></div>
            <div><label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Phone</label><input v-model="cafeSettings.cafe_phone" type="text" class="input" /></div>
            <button @click="saveSettings" class="btn-primary">Save Changes</button>
          </div>
        </div>

        <!-- Tax -->
        <div v-else-if="activeTab === 'tax'">
          <h3 class="text-lg font-semibold text-surface-900 dark:text-white mb-4">Tax & Service</h3>
          <div class="space-y-4">
            <div><label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Tax (%)</label><input v-model="cafeSettings.tax_percent" type="number" class="input" /></div>
            <div><label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Service Charge (%)</label><input v-model="cafeSettings.service_percent" type="number" class="input" /></div>
            <button @click="saveSettings" class="btn-primary">Save</button>
          </div>
        </div>

        <!-- User Management -->
        <div v-else-if="activeTab === 'users'">
          <div class="flex items-center justify-between mb-4">
            <h3 class="text-lg font-semibold text-surface-900 dark:text-white">User Management</h3>
            <button @click="showUserForm = true" class="btn-primary text-sm"><UserPlus class="w-4 h-4 mr-1" /> Add User</button>
          </div>
          <div class="space-y-3">
            <div v-for="u in users" :key="u.id" class="flex items-center justify-between p-4 rounded-xl bg-surface-50 dark:bg-surface-800">
              <div class="flex items-center gap-3">
                <div class="w-10 h-10 rounded-full bg-gradient-to-br from-primary-400 to-primary-600 flex items-center justify-center">
                  <span class="text-sm font-bold text-white">{{ u.name?.charAt(0) }}</span>
                </div>
                <div>
                  <p class="text-sm font-semibold text-surface-900 dark:text-white">{{ u.name }}</p>
                  <p class="text-xs text-surface-400">{{ u.email }} &bull; <span class="capitalize">{{ u.role_name }}</span></p>
                </div>
              </div>
              <div class="flex items-center gap-2">
                <span :class="u.is_active ? 'badge-success' : 'badge-danger'" class="text-[10px]">{{ u.is_active ? 'Active' : 'Inactive' }}</span>
                <button @click="toggleUserActive(u)" class="p-1.5 rounded-lg hover:bg-surface-200 dark:hover:bg-surface-700 text-surface-400 transition-colors">
                  <Power class="w-4 h-4" />
                </button>
              </div>
            </div>
            <div v-if="users.length === 0" class="text-center py-8 text-surface-400">
              <UserIcon class="w-10 h-10 mx-auto mb-2 opacity-50" />
              <p class="text-sm">No users found</p>
            </div>
          </div>

          <!-- Add User Modal -->
          <div v-if="showUserForm" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/50" @click.self="showUserForm = false">
            <div class="card w-full max-w-md p-6">
              <h3 class="text-lg font-semibold text-surface-900 dark:text-white mb-4">Register New User</h3>
              <form @submit.prevent="registerUser" class="space-y-4">
                <div><label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Name</label><input v-model="userForm.name" type="text" class="input" required /></div>
                <div><label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Email</label><input v-model="userForm.email" type="email" class="input" required /></div>
                <div><label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Password</label><input v-model="userForm.password" type="password" class="input" required /></div>
                <div><label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Phone</label><input v-model="userForm.phone" type="text" class="input" /></div>
                <div>
                  <label class="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-1">Role</label>
                  <select v-model="userForm.role_id" class="input" required>
                    <option value="">Select role</option>
                    <option v-for="r in roles" :key="r.id" :value="r.id">{{ r.display_name }}</option>
                  </select>
                </div>
                <div class="flex gap-2 pt-2">
                  <button type="button" @click="showUserForm = false" class="btn-secondary flex-1">Cancel</button>
                  <button type="submit" class="btn-primary flex-1">Register</button>
                </div>
              </form>
            </div>
          </div>
        </div>

        <!-- Roles -->
        <div v-else-if="activeTab === 'roles'">
          <h3 class="text-lg font-semibold text-surface-900 dark:text-white mb-4">Roles & Permissions</h3>
          <div class="space-y-4">
            <div v-for="role in roles" :key="role.id" class="p-4 rounded-xl bg-surface-50 dark:bg-surface-800">
              <div class="flex items-center justify-between mb-2">
                <h4 class="text-sm font-semibold text-surface-900 dark:text-white capitalize">{{ role.display_name }}</h4>
                <span class="badge-info text-[10px]">{{ role.permissions?.length || 0 }} permissions</span>
              </div>
              <div class="flex flex-wrap gap-1.5">
                <span v-for="p in role.permissions" :key="p.id" class="px-2 py-0.5 rounded-md bg-surface-200 dark:bg-surface-700 text-[10px] font-medium text-surface-600 dark:text-surface-300">
                  {{ p.display_name }}
                </span>
              </div>
            </div>
          </div>
        </div>

        <!-- Theme -->
        <div v-else-if="activeTab === 'theme'">
          <h3 class="text-lg font-semibold text-surface-900 dark:text-white mb-4">Theme Settings</h3>
          <div class="space-y-4">
            <div class="flex items-center justify-between p-4 rounded-xl bg-surface-50 dark:bg-surface-800">
              <div><p class="font-medium text-surface-900 dark:text-white">Dark Mode</p><p class="text-sm text-surface-400">Toggle dark/light theme</p></div>
              <button @click="themeStore.toggleDarkMode" :class="['w-12 h-6 rounded-full transition-colors relative', themeStore.darkMode ? 'bg-primary-600' : 'bg-surface-300']">
                <span :class="['absolute top-0.5 w-5 h-5 bg-white rounded-full shadow transition-transform', themeStore.darkMode ? 'translate-x-6' : 'translate-x-0.5']"></span>
              </button>
            </div>
          </div>
        </div>

        <div v-else>
          <div class="text-center py-12 text-surface-400">
            <Settings2 class="w-12 h-12 mx-auto mb-3 opacity-50" />
            <p class="text-sm">Coming soon</p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useThemeStore } from '@/stores/theme'
import api from '@/api/axios'
import { Store, Receipt, Palette, UsersRound, Shield, Settings as Settings2, UserPlus, Power, User as UserIcon } from 'lucide-vue-next'

const themeStore = useThemeStore()
const activeTab = ref('profile')
const users = ref([])
const roles = ref([])
const showUserForm = ref(false)
const userForm = ref({ name: '', email: '', password: '', phone: '', role_id: '' })
const cafeSettings = ref({ cafe_name: 'CafePOS', cafe_address: '', cafe_phone: '', tax_percent: '10', service_percent: '5' })

const tabs = [
  { id: 'profile', label: 'Cafe Profile', icon: Store },
  { id: 'tax', label: 'Tax & Service', icon: Receipt },
  { id: 'users', label: 'User Management', icon: UsersRound },
  { id: 'roles', label: 'Roles & Permissions', icon: Shield },
  { id: 'theme', label: 'Theme', icon: Palette },
]

async function fetchUsers() {
  try {
    const { data } = await api.get('/users?per_page=50')
    users.value = data.data || []
  } catch (e) { console.error(e) }
}

async function fetchRoles() {
  try {
    const { data } = await api.get('/roles')
    roles.value = data.data || []
  } catch (e) { console.error(e) }
}

async function fetchSettings() {
  try {
    const { data } = await api.get('/settings')
    if (data.data) {
      cafeSettings.value = { ...cafeSettings.value, ...data.data }
    }
  } catch (e) { console.error(e) }
}

async function saveSettings() {
  try {
    await api.put('/settings?group=general', cafeSettings.value)
    alert('Settings saved!')
  } catch (e) { alert('Error: ' + (e.response?.data?.message || e.message)) }
}

async function registerUser() {
  try {
    await api.post('/auth/register', userForm.value)
    showUserForm.value = false
    userForm.value = { name: '', email: '', password: '', phone: '', role_id: '' }
    fetchUsers()
  } catch (e) { alert('Error: ' + (e.response?.data?.message || e.message)) }
}

async function toggleUserActive(user) {
  try {
    await api.put(`/users/${user.id}`, { ...user, is_active: !user.is_active })
    fetchUsers()
  } catch (e) { alert('Error: ' + (e.response?.data?.message || e.message)) }
}

onMounted(() => { fetchUsers(); fetchRoles(); fetchSettings() })
</script>
