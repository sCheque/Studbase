<template>
  <div class="flex flex-col gap-2 ml-4">
    <button
      @click="vote(1)"
      :disabled="loading"
      class="bg-green-100 hover:bg-green-200 px-4 py-2 rounded-lg transition-colors disabled:opacity-50"
    >
      👍 Лайк
    </button>
    <button
      @click="vote(-1)"
      :disabled="loading"
      class="bg-red-100 hover:bg-red-200 px-4 py-2 rounded-lg transition-colors disabled:opacity-50"
    >
      👎 Дизлайк
    </button>
    <div class="text-center text-sm font-semibold text-gray-700">
      {{ currentRating }}
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import api from '../services/api'
import { useAuthStore } from '../stores/auth'

const props = defineProps({
  materialId: {
    type: Number,
    required: true
  },
  initialRating: {
    type: Number,
    default: 0
  }
})

const authStore = useAuthStore()
const loading = ref(false)
const currentRating = ref(props.initialRating)

async function vote(value) {
  if (!authStore.isAuthenticated) {
    alert('Пожалуйста, войдите в систему чтобы голосовать')
    return
  }

  loading.value = true
  try {
    await api.vote(props.materialId, value)
    currentRating.value += value
  } catch (error) {
    console.error('Vote failed:', error)
    alert('Не удалось проголосовать. Попробуйте позже.')
  } finally {
    loading.value = false
  }
}
</script>