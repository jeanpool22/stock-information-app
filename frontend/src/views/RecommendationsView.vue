<script setup lang="ts">
import { onMounted, computed, watch } from 'vue'
import { useRecommendationStore } from '@/stores/recommendationStore'
import RecommendationCard from '@/components/recommendations/RecommendationCard.vue'
import RecommendationFilters from '@/components/recommendations/RecommendationFilters.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'

const recStore = useRecommendationStore()

onMounted(async () => {
  await recStore.fetchRecommendations()
})

watch(
  () => recStore.filters,
  async () => {
    await recStore.fetchRecommendations()
  },
  { deep: true }
)

const statsDisplay = computed(() => {
  if (!recStore.stats) return null

  return {
    totalAnalyzed: recStore.stats.total_analyzed.toLocaleString(),
    totalEligible: recStore.stats.total_eligible.toLocaleString(),
    averageScore: recStore.stats.average_score.toFixed(2),
    strongBuyCount: recStore.strongBuyCount,
    buyCount: recStore.buyCount,
  }
})
</script>

<template>
  <div class="container mx-auto px-4 py-8">
    <div class="mb-8">
      <div class="flex items-center gap-3 mb-3">
        <div class="bg-blue-600 text-white p-3 rounded-lg">
          <svg class="w-8 h-8" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M11.049 2.927c.3-.921 1.603-.921 1.902 0l1.519 4.674a1 1 0 00.95.69h4.915c.969 0 1.371 1.24.588 1.81l-3.976 2.888a1 1 0 00-.363 1.118l1.518 4.674c.3.922-.755 1.688-1.538 1.118l-3.976-2.888a1 1 0 00-1.176 0l-3.976 2.888c-.783.57-1.838-.197-1.538-1.118l1.518-4.674a1 1 0 00-.363-1.118l-3.976-2.888c-.784-.57-.38-1.81.588-1.81h4.914a1 1 0 00.951-.69l1.519-4.674z"
            />
          </svg>
        </div>
        <h1 class="text-3xl md:text-4xl font-bold text-gray-900">
          Recomendaciones de Inversión
        </h1>
      </div>

      <p v-if="statsDisplay" class="text-lg text-gray-600 max-w-3xl">
        Descubre las mejores oportunidades de inversión basadas en análisis de
        <span class="font-semibold text-blue-600">{{ statsDisplay.totalAnalyzed }}</span>
        acciones del mercado.
        <span class="text-green-600 font-semibold">
          {{ statsDisplay.strongBuyCount }} Strong Buy
        </span>
        y
        <span class="text-green-500 font-semibold">{{ statsDisplay.buyCount }} Buy</span>
        disponibles.
      </p>

      <div v-else class="animate-pulse">
        <div class="h-6 bg-gray-200 rounded w-3/4"></div>
      </div>
    </div>

    <div v-if="statsDisplay && !recStore.isLoading" class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-8">
      <div class="bg-white rounded-lg shadow-md p-4">
        <div class="text-sm text-gray-600 mb-1">Total Analizados</div>
        <div class="text-2xl font-bold text-gray-900">
          {{ statsDisplay.totalAnalyzed }}
        </div>
      </div>

      <div class="bg-white rounded-lg shadow-md p-4">
        <div class="text-sm text-gray-600 mb-1">Elegibles</div>
        <div class="text-2xl font-bold text-blue-600">
          {{ statsDisplay.totalEligible }}
        </div>
      </div>

      <div class="bg-white rounded-lg shadow-md p-4">
        <div class="text-sm text-gray-600 mb-1">Score Promedio</div>
        <div class="text-2xl font-bold text-purple-600">
          {{ statsDisplay.averageScore }}
        </div>
      </div>

      <div class="bg-white rounded-lg shadow-md p-4">
        <div class="text-sm text-gray-600 mb-1">Mostrando</div>
        <div class="text-2xl font-bold text-green-600">
          {{ recStore.recommendations.length }}
        </div>
      </div>
    </div>

    <div class="mb-8">
      <RecommendationFilters v-model="recStore.filters" />
    </div>

    <div v-if="recStore.isLoading" class="flex justify-center items-center py-20">
      <LoadingSpinner size="lg" text="Cargando recomendaciones..." />
    </div>

    <div
      v-else-if="recStore.hasError"
      class="bg-red-50 border border-red-200 rounded-lg p-6 text-center"
    >
      <div class="text-red-600 mb-2">
        <svg class="w-12 h-12 mx-auto mb-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            stroke-width="2"
            d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
          />
        </svg>
      </div>
      <h3 class="text-lg font-semibold text-red-800 mb-2">Error al cargar recomendaciones</h3>
      <p class="text-red-600 mb-4">{{ recStore.error }}</p>
      <button
        @click="recStore.fetchRecommendations()"
        class="bg-red-600 hover:bg-red-700 text-white font-medium px-6 py-2 rounded-lg transition-colors"
      >
        Reintentar
      </button>
    </div>

    <div
      v-else-if="recStore.isEmpty"
      class="bg-yellow-50 border border-yellow-200 rounded-lg p-8 text-center"
    >
      <div class="text-yellow-600 mb-4">
        <svg class="w-16 h-16 mx-auto" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            stroke-width="2"
            d="M20 13V6a2 2 0 00-2-2H6a2 2 0 00-2 2v7m16 0v5a2 2 0 01-2 2H6a2 2 0 01-2-2v-5m16 0h-2.586a1 1 0 00-.707.293l-2.414 2.414a1 1 0 01-.707.293h-3.172a1 1 0 01-.707-.293l-2.414-2.414A1 1 0 006.586 13H4"
          />
        </svg>
      </div>
      <h3 class="text-xl font-semibold text-yellow-800 mb-2">
        No hay recomendaciones disponibles
      </h3>
      <p class="text-yellow-700 mb-4">
        Intenta ajustar los filtros para ver más resultados.
      </p>
      <button
        @click="recStore.resetFilters()"
        class="bg-yellow-600 hover:bg-yellow-700 text-white font-medium px-6 py-2 rounded-lg transition-colors"
      >
        Resetear filtros
      </button>
    </div>

    <div
      v-else-if="recStore.isSuccess && recStore.recommendations.length > 0"
      class="space-y-6"
    >
      <div class="flex items-center justify-between">
        <h2 class="text-2xl font-bold text-gray-900">
          Top {{ recStore.recommendations.length }} Recomendaciones
        </h2>

        <div v-if="statsDisplay" class="text-sm text-gray-600">
          Actualizado: {{ new Date().toLocaleDateString('es-ES') }}
        </div>
      </div>

      <div class="grid grid-cols-1 lg:grid-cols-2 xl:grid-cols-3 gap-6">
        <RecommendationCard
          v-for="rec in recStore.recommendations"
          :key="rec.stock.id"
          :recommendation="rec"
        />
      </div>
    </div>

    <div class="mt-12 space-y-6">
      <div class="bg-white rounded-lg shadow-md p-6">
        <h2 class="text-xl font-semibold text-gray-800 mb-4">
          ¿Cómo funcionan las recomendaciones?
        </h2>

        <p class="text-gray-600 mb-4">
          Nuestro algoritmo analiza cada acción considerando múltiples factores para generar
          un score de inversión de 0 a 10 puntos:
        </p>

        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div class="flex items-start gap-3 p-4 bg-gray-50 rounded-lg">
            <div class="flex-shrink-0">
              <div
                class="w-10 h-10 bg-green-100 text-green-600 rounded-full flex items-center justify-center font-bold"
              >
                40%
              </div>
            </div>
            <div>
              <h3 class="font-semibold text-gray-800 mb-1">Potencial de Crecimiento</h3>
              <p class="text-sm text-gray-600">
                Cambio en el precio objetivo (TargetTo vs TargetFrom)
              </p>
            </div>
          </div>

          <div class="flex items-start gap-3 p-4 bg-gray-50 rounded-lg">
            <div class="flex-shrink-0">
              <div
                class="w-10 h-10 bg-blue-100 text-blue-600 rounded-full flex items-center justify-center font-bold"
              >
                25%
              </div>
            </div>
            <div>
              <h3 class="font-semibold text-gray-800 mb-1">Mejora en Rating</h3>
              <p class="text-sm text-gray-600">Cambio en la calificación de analistas</p>
            </div>
          </div>

          <div class="flex items-start gap-3 p-4 bg-gray-50 rounded-lg">
            <div class="flex-shrink-0">
              <div
                class="w-10 h-10 bg-purple-100 text-purple-600 rounded-full flex items-center justify-center font-bold"
              >
                20%
              </div>
            </div>
            <div>
              <h3 class="font-semibold text-gray-800 mb-1">Acción Recomendada</h3>
              <p class="text-sm text-gray-600">Tipo de acción sugerida por analistas</p>
            </div>
          </div>

          <div class="flex items-start gap-3 p-4 bg-gray-50 rounded-lg">
            <div class="flex-shrink-0">
              <div
                class="w-10 h-10 bg-orange-100 text-orange-600 rounded-full flex items-center justify-center font-bold"
              >
                15%
              </div>
            </div>
            <div>
              <h3 class="font-semibold text-gray-800 mb-1">Frescura de Datos</h3>
              <p class="text-sm text-gray-600">Qué tan reciente es la información</p>
            </div>
          </div>
        </div>
      </div>

      <div class="bg-white rounded-lg shadow-md p-6">
        <h2 class="text-xl font-semibold text-gray-800 mb-4">
          Clasificación de Recomendaciones
        </h2>

        <div class="space-y-3">
          <div class="flex items-center gap-3 p-3 bg-green-50 border border-green-200 rounded-lg">
            <div class="w-16 text-center">
              <span class="text-sm font-bold text-green-700">9.0 - 10</span>
            </div>
            <div class="flex-1">
              <span class="font-semibold text-green-800">🟢 Strong Buy</span>
              <p class="text-sm text-green-700">Alta confianza de inversión</p>
            </div>
          </div>

          <div class="flex items-center gap-3 p-3 bg-green-50 border border-green-100 rounded-lg">
            <div class="w-16 text-center">
              <span class="text-sm font-bold text-green-600">7.0 - 8.9</span>
            </div>
            <div class="flex-1">
              <span class="font-semibold text-green-700">🟢 Buy</span>
              <p class="text-sm text-green-600">Buena oportunidad de inversión</p>
            </div>
          </div>

          <div class="flex items-center gap-3 p-3 bg-yellow-50 border border-yellow-200 rounded-lg">
            <div class="w-16 text-center">
              <span class="text-sm font-bold text-yellow-700">5.0 - 6.9</span>
            </div>
            <div class="flex-1">
              <span class="font-semibold text-yellow-800">🟡 Hold</span>
              <p class="text-sm text-yellow-700">Mantener posición actual</p>
            </div>
          </div>

          <div class="flex items-center gap-3 p-3 bg-orange-50 border border-orange-200 rounded-lg">
            <div class="w-16 text-center">
              <span class="text-sm font-bold text-orange-700">3.0 - 4.9</span>
            </div>
            <div class="flex-1">
              <span class="font-semibold text-orange-800">🟠 Consider</span>
              <p class="text-sm text-orange-700">Analizar con cautela</p>
            </div>
          </div>

          <div class="flex items-center gap-3 p-3 bg-red-50 border border-red-200 rounded-lg">
            <div class="w-16 text-center">
              <span class="text-sm font-bold text-red-700">0.0 - 2.9</span>
            </div>
            <div class="flex-1">
              <span class="font-semibold text-red-800">🔴 Avoid</span>
              <p class="text-sm text-red-700">No recomendado para inversión</p>
            </div>
          </div>
        </div>
      </div>

      <div class="p-4 bg-gray-50 border-l-4 border-gray-400 rounded">
        <p class="text-xs text-gray-600 leading-relaxed">
          <span class="font-semibold">Aviso Legal:</span>
          Las recomendaciones presentadas son generadas automáticamente mediante algoritmos
          de análisis de datos y tienen fines exclusivamente informativos y educativos.
          No constituyen asesoría financiera, de inversión ni recomendación de compra o venta
          de valores. Siempre consulte con un asesor financiero profesional antes de tomar
          decisiones de inversión. El rendimiento pasado no garantiza resultados futuros.
        </p>
      </div>
    </div>
  </div>
</template>
