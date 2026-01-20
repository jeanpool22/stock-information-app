<script setup lang="ts">
import type { RecommendationMetrics } from '@/types/recommendation'

interface Props {
  metrics: RecommendationMetrics
  compact?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  compact: false,
})

const metricsConfig = [
  {
    key: 'score_potencial',
    name: 'Potencial',
    weight: 40,
    color: 'bg-green-500',
    bgLight: 'bg-green-50',
    description: 'Potencial de crecimiento',
  },
  {
    key: 'score_rating',
    name: 'Rating',
    weight: 25,
    color: 'bg-blue-500',
    bgLight: 'bg-blue-50',
    description: 'Mejora en calificación',
  },
  {
    key: 'score_accion',
    name: 'Acción',
    weight: 20,
    color: 'bg-purple-500',
    bgLight: 'bg-purple-50',
    description: 'Acción recomendada',
  },
  {
    key: 'score_frescura',
    name: 'Frescura',
    weight: 15,
    color: 'bg-orange-500',
    bgLight: 'bg-orange-50',
    description: 'Antigüedad de datos',
  },
]

function scoreToPercentage(score: number): number {
  return (score / 10) * 100
}

function formatScore(score: number): string {
  return score.toFixed(1)
}
</script>

<template>
  <div :class="compact ? 'space-y-2' : 'space-y-3'">
    <h3 v-if="!compact" class="text-sm font-semibold text-gray-700 mb-2">
      Desglose de Métricas
    </h3>

    <div
      v-for="metric in metricsConfig"
      :key="metric.key"
      :class="[compact ? 'p-2' : 'p-3', metric.bgLight, 'rounded-lg']"
    >
      <div class="flex items-center justify-between mb-1.5">
        <div class="flex items-center gap-2">
          <span :class="compact ? 'text-xs' : 'text-sm'" class="font-medium text-gray-700">
            {{ metric.name }}
          </span>

          <span
            :class="compact ? 'text-xs px-1.5 py-0.5' : 'text-xs px-2 py-0.5'"
            class="bg-gray-200 text-gray-600 rounded-full font-semibold"
          >
            {{ metric.weight }}%
          </span>

          <span v-if="!compact" class="text-xs text-gray-500">
            - {{ metric.description }}
          </span>
        </div>

        <span :class="compact ? 'text-xs' : 'text-sm'" class="font-bold text-gray-900">
          {{ formatScore(metrics[metric.key as keyof RecommendationMetrics]) }}/10
        </span>
      </div>

      <div class="w-full bg-gray-200 rounded-full h-2 overflow-hidden">
        <div
          :class="metric.color"
          :style="{
            width: `${scoreToPercentage(metrics[metric.key as keyof RecommendationMetrics])}%`,
          }"
          class="h-full rounded-full transition-all duration-500 ease-out"
        />
      </div>
    </div>

    <div v-if="!compact" class="mt-3 p-2 bg-gray-50 rounded text-xs text-gray-600">
      <p class="leading-relaxed">
        <span class="font-semibold">Score Final:</span>
        El score se calcula ponderando cada métrica según su peso.
        Una métrica con 10/10 y peso 40% contribuye 4 puntos al score final.
      </p>
    </div>
  </div>
</template>
