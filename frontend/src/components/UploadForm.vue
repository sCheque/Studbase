<template>
  <form @submit.prevent="handleSubmit" class="space-y-6">
    <div>
      <label class="block text-gray-700 font-medium mb-2">Название работы *</label>
      <input
        v-model="form.title"
        type="text"
        required
        class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:border-blue-500"
      />
    </div>
    
    <div class="grid grid-cols-2 gap-4">
      <div>
        <label class="block text-gray-700 font-medium mb-2">Тип работы *</label>
        <select
          v-model="form.type"
          required
          class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:border-blue-500"
        >
          <option value="конспект">Конспект</option>
          <option value="реферат">Реферат</option>
          <option value="курсовая">Курсовая работа</option>
          <option value="диплом">Дипломная работа</option>
        </select>
      </div>
      
      <div>
        <label class="block text-gray-700 font-medium mb-2">Предмет *</label>
        <input
          v-model="form.subject"
          type="text"
          required
          placeholder="например: Базы данных"
          class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:border-blue-500"
        />
      </div>
    </div>
    
    <div>
      <label class="block text-gray-700 font-medium mb-2">Описание</label>
      <textarea
        v-model="form.description"
        rows="4"
        class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:border-blue-500"
        placeholder="Краткое описание материала..."
      ></textarea>
    </div>
    
    <div>
      <label class="block text-gray-700 font-medium mb-2">Ссылка на файл *</label>
      <input
        v-model="form.file_url"
        type="url"
        required
        placeholder="https://drive.google.com/..."
        class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:border-blue-500"
      />
      <p class="text-sm text-gray-500 mt-1">
        Загрузите файл в облачное хранилище (Google Drive, Dropbox) и вставьте ссылку
      </p>
    </div>
    
    <button
      type="submit"
      :disabled="loading"
      class="w-full bg-green-500 text-white py-3 rounded-lg hover:bg-green-600 transition-colors disabled:opacity-50 font-medium"
    >
      {{ loading ? 'Публикация...' : '📤 Опубликовать материал' }}
    </button>
  </form>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import api from '../services/api'

const router = useRouter()
const loading = ref(false)

const form = reactive({
  title: '',
  type: 'конспект',
  subject: '',
  description: '',
  file_url: ''
})

async function handleSubmit() {
  loading.value = true
  try {
    await api.uploadMaterial(form)
    alert('Материал успешно загружен!')
    router.push('/')
  } catch (error) {
    console.error('Upload failed:', error)
    alert('Ошибка загрузки: ' + error.message)
  } finally {
    loading.value = false
  }
}
</script>