<script setup lang="ts">
import { onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useStockStore } from '@/stores/stockStore'
import { BaseButton, BaseCard, BaseBadge, LoadingSpinner } from '@/components/common'
import { getBadgeVariant, getPriceDirection, getRatingDirection } from '@/utils/badgeHelpers'
import { formatDate } from '@/utils/formatters'
import { calculatePercentageChange } from '@/utils/calculations'

interface Props {
  id: string
}

const props = defineProps<Props>()
const router = useRouter()
const stockStore = useStockStore()

const stock = computed(() => stockStore.currentStock)
const isLoading = computed(() => stockStore.isLoading)
const hasError = computed(() => stockStore.hasError)
const error = computed(() => stockStore.error)

onMounted(async () => {
  await stockStore.fetchStockById(props.id)
})

function goBack() {
  stockStore.clearCurrentStock()
  router.push('/')
}
</script>

<template>
  <div class="container mx-auto px-4 py-8">
    <BaseButton
      variant="ghost"
      @click="goBack"
      class="mb-6"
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
      Volver al listado
    </BaseButton>

    <BaseCard v-if="isLoading">
      <LoadingSpinner size="lg" text="Cargando detalle del stock..." />
    </BaseCard>

    <BaseCard v-else-if="hasError">
      <div class="text-center py-8">
        <svg class="w-16 h-16 text-red-500 mx-auto mb-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
        </svg>
        <h2 class="text-2xl font-bold text-gray-900 mb-2">Stock no encontrado</h2>
        <p class="text-red-600 mb-6">{{ error }}</p>
        <BaseButton @click="goBack">Volver al listado</BaseButton>
      </div>
    </BaseCard>

    <div v-else-if="stock" class="space-y-6">
      <BaseCard>
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div>
            <h1 class="text-4xl font-bold text-gray-900 mb-2">{{ stock.ticker }}</h1>
            <p class="text-xl text-gray-600">{{ stock.company_name }}</p>
          </div>
          <BaseBadge :variant="getBadgeVariant(stock.action)" size="md">
            {{ stock.action }}
          </BaseBadge>
        </div>
      </BaseCard>

      <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <BaseCard>
          <template #header>
            <h2 class="text-lg font-semibold text-gray-900">Precio Objetivo</h2>
          </template>

          <div class="space-y-4">
            <div class="flex items-center justify-between">
              <span class="text-gray-600">Precio anterior:</span>
              <span class="text-2xl font-bold text-gray-900">${{ stock.target_from }}</span>
            </div>

            <div class="flex items-center justify-center">
              <svg
                v-if="getPriceDirection(stock.target_from, stock.target_to) === 'up'"
                class="w-8 h-8 text-green-500"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 10l7-7m0 0l7 7m-7-7v18" />
              </svg>

              <svg
                v-else-if="getPriceDirection(stock.target_from, stock.target_to) === 'down'"
                class="w-8 h-8 text-red-500"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 14l-7 7m0 0l-7-7m7 7V3" />
              </svg>

              <svg
                v-else
                class="w-8 h-8 text-gray-400"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M14 5l7 7m0 0l-7 7m7-7H3" />
              </svg>
            </div>

            <div class="flex items-center justify-between">
              <span class="text-gray-600">Precio nuevo:</span>
              <span class="text-2xl font-bold text-blue-600">${{ stock.target_to }}</span>
            </div>

            <div class="pt-4 border-t border-gray-200">
              <div class="flex items-center justify-between">
                <span class="text-gray-600">Variación:</span>
                <span
                  :class="[
                    'text-xl font-bold',
                    calculatePercentageChange(stock.target_from, stock.target_to) >= 0 ? 'text-green-600' : 'text-red-600'
                  ]"
                >
                  {{ calculatePercentageChange(stock.target_from, stock.target_to).toFixed(2) }}%
                </span>
              </div>
            </div>
          </div>
        </BaseCard>

        <BaseCard>
          <template #header>
            <h2 class="text-lg font-semibold text-gray-900">Calificación</h2>
          </template>

          <div class="space-y-6">
            <div>
              <p class="text-sm text-gray-600 mb-2">Calificación anterior:</p>
              <BaseBadge :variant="getBadgeVariant(stock.rating_prior)" size="md">
                {{ stock.rating_prior }}
              </BaseBadge>
            </div>

            <div class="flex items-center justify-center">
              <svg
                v-if="getRatingDirection(stock.rating_prior, stock.rating_current) === 'up'"
                class="w-8 h-8 text-green-500"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 10l7-7m0 0l7 7m-7-7v18" />
              </svg>

              <svg
                v-else-if="getRatingDirection(stock.rating_prior, stock.rating_current) === 'down'"
                class="w-8 h-8 text-red-500"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 14l-7 7m0 0l-7-7m7 7V3" />
              </svg>

              <svg
                v-else
                class="w-8 h-8 text-gray-400"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M14 5l7 7m0 0l-7 7m7-7H3" />
              </svg>
            </div>

            <div>
              <p class="text-sm text-gray-600 mb-2">Calificación actual:</p>
              <BaseBadge :variant="getBadgeVariant(stock.rating_current)" size="md">
                {{ stock.rating_current }}
              </BaseBadge>
            </div>
          </div>
        </BaseCard>
      </div>

      <BaseCard>
        <template #header>
          <h2 class="text-lg font-semibold text-gray-900">Información adicional</h2>
        </template>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <p class="text-sm text-gray-600 mb-1">Fecha de publicación:</p>
            <p class="font-semibold text-gray-900">{{ formatDate(stock.published_at) }}</p>
          </div>

          <div>
            <p class="text-sm text-gray-600 mb-1">ID Externo:</p>
            <p class="font-mono text-sm text-gray-700">{{ stock.external_id }}</p>
          </div>

          <div>
            <p class="text-sm text-gray-600 mb-1">Creado:</p>
            <p class="text-sm text-gray-700">{{ formatDate(stock.created_at) }}</p>
          </div>

          <div>
            <p class="text-sm text-gray-600 mb-1">Actualizado:</p>
            <p class="text-sm text-gray-700">{{ formatDate(stock.updated_at) }}</p>
          </div>

          <div class="sm:col-span-2">
            <p class="text-sm text-gray-600 mb-1">ID del Stock:</p>
            <p class="font-mono text-sm text-gray-700">{{ stock.id }}</p>
          </div>
        </div>
      </BaseCard>
    </div>
  </div>
</template>
