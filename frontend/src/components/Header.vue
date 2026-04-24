<template>
  <header class="bg-white shadow-md">
    <div class="container mx-auto px-4 py-4">
      <div class="flex justify-between items-center">
        <router-link to="/" class="text-2xl font-bold text-blue-600">
          📚 StudBase
        </router-link>
        
        <div class="flex gap-4">
          <template v-if="authStore.isAuthenticated">
            <span class="text-gray-600">👤 {{ authStore.user?.email }}</span>
            <router-link to="/upload" class="text-green-600 hover:text-green-700">
              ➕ Загрузить
            </router-link>
            <button @click="handleLogout" class="text-red-600 hover:text-red-700">
              🚪 Выйти
            </button>
          </template>
          <template v-else>
            <router-link to="/login" class="text-blue-600 hover:text-blue-700">
              🔑 Вход
            </router-link>
            <router-link to="/register" class="text-gray-600 hover:text-gray-700">
              📝 Регистрация
            </router-link>
          </template>
        </div>
      </div>
    </div>
  </header>
</template>

<script setup>
import { useAuthStore } from '../stores/auth'
import { useRouter } from 'vue-router'

const authStore = useAuthStore()
const router = useRouter()

async function handleLogout() {
  await authStore.logout()
  router.push('/')
}
</script>