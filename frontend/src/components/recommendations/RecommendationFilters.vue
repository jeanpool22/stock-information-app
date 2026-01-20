<script setup lang="ts">
import { computed } from 'vue'
import type { RecommendationFilters } from '@/types/recommendation'

interface Props {
  modelValue: RecommendationFilters
}

const props = defineProps<Props>()

interface Emits {
  (e: 'update:modelValue', value: RecommendationFilters): void
}

const emit = defineEmits<Emits>()

const limitOptions = [5, 10, 15, 20, 25, 50]

const minScoreOptions = [
  { value: 0, label: 'Todas (0+)' },
  { value: 3, label: 'Buenas (3+)' },
  { value: 5, label: 'Muy buenas (5+)' },
  { value: 7, label: 'Excelentes (7+)' },
  { value: 9, label: 'Excepcionales (9+)' },
]

const limit = computed({
  get: () => props.modelValue.limit || 10,
  set: (value: number) => {
    emit('update:modelValue', {
      ...props.modelValue,
      limit: value,
    })
  },
})

const minScore = computed({
  get: () => props.modelValue.min_score || 0,
  set: (value: number) => {
    emit('update:modelValue', {
      ...props.modelValue,
      min_score: value,
    })
  },
})
</script>

<template>
  <div class="bg-white rounded-lg shadow-md p-4">
    <div class="flex items-center gap-2 mb-4">
      <svg class="w-5 h-5 text-gray-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path
          stroke-linecap="round"
          stroke-linejoin="round"
          stroke-width="2"
          d="M3 4a1 1 0 011-1h16a1 1 0 011 1v2.586a1 1 0 01-.293.707l-6.414 6.414a1 1 0 00-.293.707V17l-4 4v-6.586a1 1 0 00-.293-.707L3.293 7.293A1 1 0 013 6.586V4z"
        />
      </svg>

      <h3 class="text-lg font-semibold text-gray-800">Filtros</h3>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
      <div>
        <label for="limit-select" class="block text-sm font-medium text-gray-700 mb-2">
          Cantidad de recomendaciones
        </label>

        <select
          id="limit-select"
          v-model.number="limit"
          class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all"
        >
          <option v-for="option in limitOptions" :key="option" :value="option">
            Top {{ option }}
          </option>
        </select>

        <p class="mt-1 text-xs text-gray-500">
          Mostrar las mejores {{ limit }} recomendaciones
        </p>
      </div>

      <div>
        <label for="score-select" class="block text-sm font-medium text-gray-700 mb-2">
          Score mínimo
        </label>

        <select
          id="score-select"
          v-model.number="minScore"
          class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all"
        >
          <option v-for="option in minScoreOptions" :key="option.value" :value="option.value">
            {{ option.label }}
          </option>
        </select>

        <p class="mt-1 text-xs text-gray-500">
          Filtrar recomendaciones con score ≥ {{ minScore }}
        </p>
      </div>
    </div>

    <div class="mt-4 p-3 bg-blue-50 rounded-lg flex items-start gap-2">
      <svg
        class="w-5 h-5 text-blue-600 flex-shrink-0 mt-0.5"
        fill="none"
        stroke="currentColor"
        viewBox="0 0 24 24"
      >
        <path
          stroke-linecap="round"
          stroke-linejoin="round"
          stroke-width="2"
          d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
        />
      </svg>

      <p class="text-sm text-blue-700">
        Los filtros se aplican automáticamente al cambiar los valores.
        Las recomendaciones se ordenan por score de mayor a menor.
      </p>
    </div>
  </div>
</template>
