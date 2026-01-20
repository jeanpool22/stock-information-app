<script setup lang="ts">
import { onMounted, computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useStockStore } from '@/stores/stockStore'
import type { SortField } from '@/types'
import {
  LoadingSpinner,
  PaginationControls,
  BaseCard
} from '@/components/common'
import {
  StocksTable,
  StocksSearchBar,
  StocksSortControls,
  StocksStats
} from '@/components/stocks'

const router = useRouter()
const stockStore = useStockStore()

const stocks = computed(() => stockStore.stocks)
const isLoading = computed(() => stockStore.isLoading)
const hasError = computed(() => stockStore.hasError)
const hasNoResults = computed(() => stockStore.hasNoResults)
const error = computed(() => stockStore.error)
const totalCount = computed(() => stockStore.totalCount)
const currentPage = computed(() => stockStore.currentPage)
const totalPages = computed(() => stockStore.totalPages)

const sortBy = computed(() => stockStore.sortBy)
const sortOrder = computed(() => stockStore.sortOrder)

const searchTerm = ref(stockStore.searchTerm)

const isInitialLoad = ref(true)

onMounted(async () => {
  await stockStore.fetchStocks()
  isInitialLoad.value = false
})

watch(() => stockStore.searchTerm, async () => {
  await stockStore.fetchStocks()
})

watch([() => stockStore.sortBy, () => stockStore.sortOrder], async () => {
  await stockStore.fetchStocks()
})

watch(() => stockStore.currentPage, async () => {
  await stockStore.fetchStocks()
})

function handleSearch(term: string) {
  stockStore.setSearchTerm(term)
}

function handleSortChange(field: SortField) {
  stockStore.setSorting(field)
}

function handlePageChange(page: number) {
  stockStore.goToPage(page)
}

function goToStockDetail(stockId: string) {
  router.push(`/stock/${stockId}`)
}
</script>

<template>
  <div class="container mx-auto px-4 py-8">
    <div class="mb-6">
      <h1 class="text-3xl font-bold text-gray-900">
        Listado de Acciones
      </h1>
      <p class="text-gray-600 mt-2">
        Busca, ordena y explora información actualizada sobre acciones
      </p>
    </div>

    <BaseCard v-if="isLoading && isInitialLoad">
      <LoadingSpinner size="lg" text="Cargando stocks..." />
    </BaseCard>

    <BaseCard v-else-if="hasError">
      <div class="text-center py-8">
        <p class="text-red-600 text-lg font-semibold">{{ error }}</p>
      </div>
    </BaseCard>

    <div v-else class="space-y-6 relative">
      <div
        v-if="isLoading && !isInitialLoad"
        class="absolute top-0 right-0 z-10 bg-blue-500 text-white px-3 py-1 rounded-lg shadow-lg flex items-center gap-2 animate-pulse"
      >
        <svg class="animate-spin h-4 w-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
        </svg>
        <span class="text-sm font-medium">Actualizando...</span>
      </div>
      <StocksSearchBar
        v-model="searchTerm"
        @update:model-value="handleSearch"
      />

      <StocksSortControls
        :current-sort-by="sortBy"
        :current-sort-order="sortOrder"
        @sort-change="handleSortChange"
      />

      <StocksStats
        :total-stocks="totalCount"
        :filtered-stocks="totalCount"
        :current-page="currentPage"
        :total-pages="totalPages"
        :current-page-stocks="stocks.length"
      />

      <div :class="{ 'opacity-50 pointer-events-none': isLoading && !isInitialLoad }" class="transition-opacity duration-200">
        <StocksTable
          :stocks="stocks"
          @stock-click="goToStockDetail"
        />

        <BaseCard v-if="!hasNoResults">
          <PaginationControls
            :current-page="currentPage"
            :total-pages="totalPages"
            @page-change="handlePageChange"
          />
        </BaseCard>
      </div>
    </div>
  </div>
</template>
