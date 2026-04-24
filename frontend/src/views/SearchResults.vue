<template>
  <div class="container mx-auto px-4 py-8">
    <div class="bg-white rounded-lg shadow-md p-6 mb-8">
      <router-link to="/" class="text-blue-500 hover:text-blue-700">← На главную</router-link>
      <h1 class="text-2xl font-bold mt-4">📋 Результаты поиска</h1>
      <p class="text-gray-600">По запросу: "{{ query }}"</p>
      <p class="text-gray-600">Найдено материалов: {{ materials.length }}</p>
    </div>
    
    <div v-if="loading" class="text-center py-8">
      <div class="text-gray-500">Поиск...</div>
    </div>
    
    <div v-else-if="materials.length === 0" class="bg-white rounded-lg shadow-md p-8 text-center">
      <p class="text-gray-500 text-lg">Ничего не найдено. Попробуйте другой запрос.</p>
    </div>
    
    <div v-else class="space-y-4">
      <MaterialCard
        v-for="material in materials"
        :key="material.id"
        :material="material"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import MaterialCard from '../components/MaterialCard.vue'
import api from '../services/api'

const route = useRoute()
const query = ref(route.query.q || '')
const materials = ref([])
const loading = ref(true)

onMounted(async () => {
  if (!query.value) return
  
  try {
    const response = await api.search(query.value)
    materials.value = response.materials || response || []
  } catch (error) {
    console.error('Search failed:', error)
    materials.value = []
  } finally {
    loading.value = false
  }
})
</script>