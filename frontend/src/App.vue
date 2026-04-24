<template>
  <div class="min-h-screen bg-gray-100">
    <Header />
    <router-view />
  </div>
</template>

<script setup>
import Header from './components/Header.vue'
</script>