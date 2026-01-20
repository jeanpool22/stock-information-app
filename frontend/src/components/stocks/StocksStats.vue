<script setup lang="ts">
import { BaseCard } from '@/components/common'
import { computed } from 'vue'

interface Props {
  totalStocks: number
  filteredStocks: number
  currentPage: number
  totalPages: number
  currentPageStocks: number
}

const props = defineProps<Props>()

const hasFilters = computed(() => props.filteredStocks !== props.totalStocks)
</script>

<template>
  <BaseCard>
    <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
      <div class="flex items-center gap-3">
        <div class="p-3 bg-blue-100 rounded-lg">
          <svg class="w-6 h-6 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z" />
          </svg>
        </div>
        <div>
          <p class="text-sm text-gray-600">Total de stocks</p>
          <p class="text-2xl font-bold text-gray-900">{{ totalStocks }}</p>
        </div>
      </div>

      <div class="flex items-center gap-3">
        <div :class="[
          'p-3 rounded-lg',
          hasFilters ? 'bg-green-100' : 'bg-gray-100'
        ]">
          <svg
            :class="[
              'w-6 h-6',
              hasFilters ? 'text-green-600' : 'text-gray-600'
            ]"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 4a1 1 0 011-1h16a1 1 0 011 1v2.586a1 1 0 01-.293.707l-6.414 6.414a1 1 0 00-.293.707V17l-4 4v-6.586a1 1 0 00-.293-.707L3.293 7.293A1 1 0 013 6.586V4z" />
          </svg>
        </div>
        <div>
          <p class="text-sm text-gray-600">
            {{ hasFilters ? 'Filtrados' : 'Sin filtros' }}
          </p>
          <p :class="[
            'text-2xl font-bold',
            hasFilters ? 'text-green-600' : 'text-gray-900'
          ]">
            {{ filteredStocks }}
          </p>
        </div>
      </div>

      <div class="flex items-center gap-3">
        <div class="p-3 bg-purple-100 rounded-lg">
          <svg class="w-6 h-6 text-purple-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 21h10a2 2 0 002-2V9.414a1 1 0 00-.293-.707l-5.414-5.414A1 1 0 0012.586 3H7a2 2 0 00-2 2v14a2 2 0 002 2z" />
          </svg>
        </div>
        <div>
          <p class="text-sm text-gray-600">Mostrando</p>
          <p class="text-2xl font-bold text-gray-900">
            {{ currentPageStocks }}
            <span class="text-base text-gray-500">/ {{ filteredStocks }}</span>
          </p>
        </div>
      </div>
    </div>

    <div class="mt-4 pt-4 border-t border-gray-200">
      <p class="text-sm text-gray-600 text-center">
        Página <span class="font-semibold text-blue-600">{{ currentPage }}</span>
        de <span class="font-semibold text-blue-600">{{ totalPages }}</span>
        <template v-if="hasFilters">
          • <span class="text-green-600 font-medium">{{ filteredStocks - totalStocks }} stocks ocultos por filtros</span>
        </template>
      </p>
    </div>
  </BaseCard>
</template>
