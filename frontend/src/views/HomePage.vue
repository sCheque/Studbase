<template>
  <div class="container mx-auto px-4 py-8">
    <!-- Hero section -->
    <div class="bg-linear-to-r from-blue-500 to-blue-600 rounded-xl text-white p-8 mb-8">
      <h1 class="text-3xl font-bold mb-2">Добро пожаловать в StudBase!</h1>
      <p class="text-lg opacity-90">
        Крупнейшая база учебных материалов от студентов для студентов
      </p>
    </div>
    
    <!-- Search section -->
    <div class="bg-white rounded-lg shadow-md p-6 mb-8">
      <h2 class="text-2xl font-bold mb-4">🔍 Поиск материалов</h2>
      <SearchBar />
    </div>
    
    <!-- Top materials -->
    <div class="bg-white rounded-lg shadow-md p-6">
      <h2 class="text-2xl font-bold mb-4">⭐ Популярные материалы</h2>
      
      <div v-if="loading" class="text-center py-8">
        <div class="text-gray-500">Загрузка...</div>
      </div>
      
      <div v-else-if="topMaterials.length === 0" class="text-center py-8">
        <p class="text-gray-500">Пока нет материалов. Будьте первым!</p>
      </div>
      
      <div v-else class="space-y-4">
        <MaterialCard
          v-for="material in topMaterials"
          :key="material.id"
          :material="material"
        />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import SearchBar from '../components/SearchBar.vue'
import MaterialCard from '../components/MaterialCard.vue'
import api from '../services/api'

const topMaterials = ref([])
const loading = ref(true)

onMounted(async () => {
  try {
    topMaterials.value = await api.getTopMaterials()
  } catch (error) {
    console.error('Failed to load top materials:', error)
  } finally {
    loading.value = false
  }
})
</script>