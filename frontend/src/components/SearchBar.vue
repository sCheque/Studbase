<template>
  <form @submit.prevent="handleSearch" class="flex gap-2">
    <input
      v-model="query"
      type="text"
      placeholder="Поиск материалов... (например: 'базы данных', 'математика')"
      class="flex-1 px-4 py-3 border border-gray-300 rounded-lg focus:outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-200"
      required
    />
    <button
      type="submit"
      class="bg-blue-500 text-white px-8 py-3 rounded-lg hover:bg-blue-600 transition-colors font-medium"
    >
      🔍 Искать
    </button>
  </form>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'

const query = ref('')
const router = useRouter()

function handleSearch() {
  if (query.value.trim()) {
    router.push({ path: '/search', query: { q: query.value } })
  }
}
</script>