<template>
  <div class="bg-white rounded-lg shadow-md p-6 hover:shadow-lg transition-shadow">
    <div class="flex justify-between items-start">
      <div class="flex-1">
        <h3 class="text-xl font-bold text-blue-600 mb-2">
          {{ material.title }}
        </h3>
        
        <div class="flex flex-wrap gap-3 text-sm text-gray-600 mb-3">
          <span class="bg-gray-100 px-2 py-1 rounded">📁 {{ material.type }}</span>
          <span class="bg-gray-100 px-2 py-1 rounded">📖 {{ material.subject }}</span>
          <span class="bg-gray-100 px-2 py-1 rounded">👤 {{ material.author_email }}</span>
          <span class="bg-yellow-100 px-2 py-1 rounded">⭐ Рейтинг: {{ material.rating }}</span>
        </div>
        
        <p class="text-gray-700 mb-4 line-clamp-2">
          {{ material.description || 'Нет описания' }}
        </p>
        
        <a
          :href="material.file_url"
          target="_blank"
          rel="noopener noreferrer"
          class="inline-flex items-center gap-2 bg-green-500 text-white px-4 py-2 rounded-lg hover:bg-green-600 transition-colors"
        >
          🔗 Открыть материал
        </a>
      </div>
      
      <VoteButtons :material-id="material.id" :initial-rating="material.rating" />
    </div>
  </div>
</template>

<script setup>
import VoteButtons from './VoteButtons.vue'

defineProps({
  material: {
    type: Object,
    required: true
  }
})
</script>