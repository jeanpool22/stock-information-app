<script setup lang="ts">
import { ref, computed } from 'vue'
import type { StockRecommendation } from '@/types/recommendation'
import RecommendationBadge from './RecommendationBadge.vue'
import MetricsBreakdown from './MetricsBreakdown.vue'

interface Props {
  recommendation: StockRecommendation
}

const props = defineProps<Props>()

const showMetrics = ref(false)

function toggleMetrics() {
  showMetrics.value = !showMetrics.value
}

const formattedPotencial = computed(() => {
  return `${props.recommendation.potencial.toFixed(1)}%`
})

const ratingChangeInfo = computed(() => {
  const changeMap = {
    improved: {
      text: 'Mejoró',
      icon: '📈',
      color: 'text-green-600',
      bg: 'bg-green-50',
    },
    maintained: {
      text: 'Mantenido',
      icon: '➡️',
      color: 'text-blue-600',
      bg: 'bg-blue-50',
    },
    worsened: {
      text: 'Empeoró',
      icon: '📉',
      color: 'text-red-600',
      bg: 'bg-red-50',
    },
  }

  return changeMap[props.recommendation.rating_change] || changeMap.maintained
})

const ageText = computed(() => {
  const days = props.recommendation.days_old
  if (days === 0) return 'Hoy'
  if (days === 1) return 'Hace 1 día'
  if (days < 7) return `Hace ${days} días`
  if (days < 30) return `Hace ${Math.floor(days / 7)} semanas`
  return `Hace ${Math.floor(days / 30)} meses`
})
</script>

<template>
  <div
    class="bg-white rounded-lg shadow-md hover:shadow-lg transition-shadow duration-200 overflow-hidden"
  >
    <div class="p-4 bg-gradient-to-r from-blue-50 to-indigo-50">
      <div class="flex items-start justify-between">
        <div class="flex-1">
          <h3 class="text-2xl font-bold text-gray-900 mb-1">
            {{ recommendation.stock.ticker }}
          </h3>

          <p class="text-sm text-gray-600">
            {{ recommendation.stock.company_name }}
          </p>
        </div>

        <RecommendationBadge
          :recommendation="recommendation.recommendation"
          :score="recommendation.score"
          size="md"
        />
      </div>
    </div>

    <div class="p-4 space-y-3">
      <div class="grid grid-cols-2 md:grid-cols-3 gap-3">
        <div class="bg-green-50 rounded-lg p-3">
          <div class="text-xs text-green-700 font-medium mb-1">Potencial</div>
          <div class="text-xl font-bold text-green-900">
            {{ formattedPotencial }}
          </div>
        </div>

        <div :class="ratingChangeInfo.bg" class="rounded-lg p-3">
          <div :class="ratingChangeInfo.color" class="text-xs font-medium mb-1">
            Rating
          </div>
          <div class="flex items-center gap-1">
            <span class="text-lg">{{ ratingChangeInfo.icon }}</span>
            <span :class="ratingChangeInfo.color" class="text-sm font-bold">
              {{ ratingChangeInfo.text }}
            </span>
          </div>
        </div>

        <div class="bg-gray-50 rounded-lg p-3 col-span-2 md:col-span-1">
          <div class="text-xs text-gray-700 font-medium mb-1">Actualizado</div>
          <div class="text-sm font-bold text-gray-900">
            {{ ageText }}
          </div>
        </div>
      </div>

      <div class="bg-blue-50 border-l-4 border-blue-400 p-3 rounded">
        <p class="text-sm text-gray-700 leading-relaxed">
          <span class="font-semibold text-blue-900">Razón:</span>
          {{ recommendation.reason }}
        </p>
      </div>

      <button
        @click="toggleMetrics"
        class="w-full flex items-center justify-between px-3 py-2 bg-gray-100 hover:bg-gray-200 rounded-lg transition-colors"
      >
        <span class="text-sm font-medium text-gray-700">
          {{ showMetrics ? 'Ocultar' : 'Ver' }} desglose de métricas
        </span>

        <svg
          :class="{ 'rotate-180': showMetrics }"
          class="w-5 h-5 text-gray-600 transition-transform"
          fill="none"
          stroke="currentColor"
          viewBox="0 0 24 24"
        >
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
        </svg>
      </button>

      <div v-if="showMetrics" class="pt-2 border-t border-gray-200">
        <MetricsBreakdown :metrics="recommendation.metrics" compact />
      </div>
    </div>
  </div>
</template>
