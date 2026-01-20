<script setup lang="ts">
import type { SortField, SortOrder } from '@/types'
import { BaseCard } from '@/components/common'

interface Props {
  currentSortBy: SortField
  currentSortOrder: SortOrder
}

const props = defineProps<Props>()

const emit = defineEmits<{
  sortChange: [field: SortField]
}>()

const sortOptions: { field: SortField; label: string }[] = [
  { field: 'ticker', label: 'Ticker' },
  { field: 'company_name', label: 'Compañía' }
]

function handleSort(field: SortField) {
  emit('sortChange', field)
}
</script>

<template>
  <BaseCard>
    <div class="space-y-3">
      <div class="flex items-center justify-between">
        <label class="block text-sm font-medium text-gray-700">
          Ordenar por
        </label>

        <div class="flex items-center gap-1 text-xs text-gray-500">
          <span>{{ currentSortOrder === 'asc' ? 'Ascendente' : 'Descendente' }}</span>
          <svg
            class="w-4 h-4"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path
              v-if="currentSortOrder === 'asc'"
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M5 15l7-7 7 7"
            />
            <path
              v-else
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M19 9l-7 7-7-7"
            />
          </svg>
        </div>
      </div>

      <div class="flex flex-wrap gap-2">
        <button
          v-for="option in sortOptions"
          :key="option.field"
          @click="handleSort(option.field)"
          :class="[
            'px-4 py-2 rounded-lg font-medium text-sm transition-all duration-200',
            'flex items-center gap-2',
            currentSortBy === option.field
              ? 'bg-blue-600 text-white shadow-md'
              : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
          ]"
        >
          <span>{{ option.label }}</span>

          <svg
            v-if="currentSortBy === option.field"
            class="w-4 h-4"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path
              v-if="currentSortOrder === 'asc'"
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M5 15l7-7 7 7"
            />
            <path
              v-else
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M19 9l-7 7-7-7"
            />
          </svg>
        </button>
      </div>

      <p class="text-xs text-gray-500">
        Haz clic en un campo para ordenar. Haz clic nuevamente para invertir el orden.
      </p>
    </div>
  </BaseCard>
</template>
