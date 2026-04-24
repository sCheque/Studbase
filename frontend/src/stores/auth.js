import { defineStore } from 'pinia'
import { ref } from 'vue'
import api from '../services/api'

export const useAuthStore = defineStore('auth', () => {
  const user = ref(null)
  const isAuthenticated = ref(false)
  const loading = ref(false)

  async function register(email, password) {
    const data = await api.register(email, password)
    await login(email, password)
    return data
  }

  async function login(email, password) {
    const data = await api.login(email, password)
    user.value = { id: data.user_id, email: data.email }
    isAuthenticated.value = true
    return data
  }

  async function logout() {
    await api.logout()
    user.value = null
    isAuthenticated.value = false
  }

  async function checkAuth() {
    loading.value = true
    try {
      const data = await api.getMe()
      user.value = data
      isAuthenticated.value = true
    } catch (error) {
      console.error('Auth check failed:', error)
      user.value = null
      isAuthenticated.value = false
    } finally {
      loading.value = false
    }
  }

  return { 
    user, 
    isAuthenticated, 
    loading,
    register, 
    login, 
    logout, 
    checkAuth 
  }
}, {
  persist: {
    key: 'studbase-auth',
    paths: ['user', 'isAuthenticated']
  }
})