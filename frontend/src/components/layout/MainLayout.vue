<script setup lang="ts">
import AppHeader from './AppHeader.vue'
</script>

<template>
  <div class="min-h-screen flex flex-col bg-gray-50">
    <AppHeader />

    <main class="flex-1">
      <slot />
    </main>

    <footer class="bg-white border-t border-gray-200 py-4 mt-8">
      <div class="container mx-auto px-4 text-center text-gray-600 text-sm">
        <p>&copy; 2026 Stock Information App</p>
      </div>
    </footer>
  </div>
</template>
