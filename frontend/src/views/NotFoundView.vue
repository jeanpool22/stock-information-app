<script setup lang="ts">
import { useRouter } from 'vue-router'
import { BaseButton } from '@/components/common'

const router = useRouter()

function goHome() {
  router.push('/')
}

function goBack() {
  router.back()
}
</script>

<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50 px-4">
    <div class="max-w-lg w-full text-center">
      <div class="mb-8">
        <h1 class="text-9xl font-bold text-blue-600">404</h1>
        <div class="text-4xl font-bold text-gray-900 mt-4">
          Página no encontrada
        </div>
      </div>

      <div class="mb-8 flex justify-center">
        <svg
          class="w-64 h-64 text-gray-300"
          fill="none"
          stroke="currentColor"
          viewBox="0 0 24 24"
          xmlns="http://www.w3.org/2000/svg"
        >
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            stroke-width="1"
            d="M9.172 16.172a4 4 0 015.656 0M9 10h.01M15 10h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
          />
        </svg>
      </div>

      <p class="text-gray-600 text-lg mb-8">
        Lo sentimos, la página que buscas no existe o ha sido movida.
        Verifica la URL o regresa a la página principal.
      </p>

      <div class="flex flex-col sm:flex-row gap-4 justify-center">
        <BaseButton
          variant="primary"
          size="lg"
          @click="goHome"
        >
          <svg
            class="w-5 h-5 mr-2"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6"
            />
          </svg>
          Ir al inicio
        </BaseButton>

        <BaseButton
          variant="secondary"
          size="lg"
          @click="goBack"
        >
          <svg
            class="w-5 h-5 mr-2"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M10 19l-7-7m0 0l7-7m-7 7h18"
            />
          </svg>
          Volver atrás
        </BaseButton>
      </div>

      <div class="mt-12 text-sm text-gray-500">
        <p>Si crees que esto es un error, por favor contacta al soporte técnico.</p>
      </div>
    </div>
  </div>
</template>
