<script setup lang="ts">
import type { Stock } from '@/types'
import { BaseCard, BaseBadge } from '@/components/common'
import { getBadgeVariant } from '@/utils/badgeHelpers'
import { formatDateShort } from '@/utils/formatters'

interface Props {
  stocks: Stock[]
}

defineProps<Props>()

const emit = defineEmits<{
  stockClick: [stockId: string]
}>()

function handleStockClick(stockId: string) {
  emit('stockClick', stockId)
}
</script>

<template>
  <BaseCard :no-padding="stocks.length > 0">
    <div v-if="stocks.length === 0" class="text-center py-12">
      <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9.172 16.172a4 4 0 015.656 0M9 10h.01M15 10h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
      </svg>
      <h3 class="mt-4 text-lg font-medium text-gray-900">No se encontraron resultados</h3>
      <p class="mt-2 text-sm text-gray-500">
        Intenta con otros términos de búsqueda o ajusta los filtros
      </p>
      <div class="mt-6 flex justify-center gap-3 text-xs text-gray-400">
        <div class="flex items-center gap-1">
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
          <span>Busca por ticker (ej: AAPL, GOOGL)</span>
        </div>
        <span>•</span>
        <div class="flex items-center gap-1">
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4" />
          </svg>
          <span>O por nombre de compañía (ej: Apple, Microsoft)</span>
        </div>
      </div>
    </div>

    <div v-else class="hidden md:block overflow-x-auto">
      <table class="min-w-full divide-y divide-gray-200">
        <thead class="bg-gray-50">
          <tr>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              Ticker
            </th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              Compañía
            </th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              Target Price
            </th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              Acción
            </th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              Rating
            </th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              Fecha
            </th>
          </tr>
        </thead>
        <tbody class="bg-white divide-y divide-gray-200">
          <tr
            v-for="stock in stocks"
            :key="stock.id"
            @click="handleStockClick(stock.id)"
            class="hover:bg-blue-50 transition-colors cursor-pointer"
          >
            <td class="px-6 py-4 whitespace-nowrap">
              <span class="text-sm font-bold text-gray-900">{{ stock.ticker }}</span>
            </td>
            <td class="px-6 py-4 whitespace-nowrap">
              <span class="text-sm text-gray-700">{{ stock.company_name }}</span>
            </td>
            <td class="px-6 py-4 whitespace-nowrap">
              <div class="flex items-center gap-2 text-sm">
                <span class="text-gray-600">${{ stock.target_from }}</span>
                <span class="text-gray-400">→</span>
                <span class="font-semibold text-gray-900">${{ stock.target_to }}</span>
              </div>
            </td>
            <td class="px-6 py-4 whitespace-nowrap">
              <BaseBadge :variant="getBadgeVariant(stock.action)">
                {{ stock.action }}
              </BaseBadge>
            </td>
            <td class="px-6 py-4 whitespace-nowrap">
              <div class="flex items-center gap-2">
                <BaseBadge :variant="getBadgeVariant(stock.rating_prior)" size="sm">
                  {{ stock.rating_prior }}
                </BaseBadge>
                <span class="text-gray-400 text-xs">→</span>
                <BaseBadge :variant="getBadgeVariant(stock.rating_current)" size="sm">
                  {{ stock.rating_current }}
                </BaseBadge>
              </div>
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-600">
              {{ formatDateShort(stock.published_at) }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="md:hidden divide-y divide-gray-200">
      <div
        v-for="stock in stocks"
        :key="stock.id"
        @click="handleStockClick(stock.id)"
        class="p-4 hover:bg-blue-50 transition-colors cursor-pointer"
      >
        <div class="flex items-start justify-between mb-3">
          <div>
            <h3 class="text-lg font-bold text-gray-900">{{ stock.ticker }}</h3>
            <p class="text-sm text-gray-600">{{ stock.company_name }}</p>
          </div>
          <BaseBadge :variant="getBadgeVariant(stock.action)" size="sm">
            {{ stock.action }}
          </BaseBadge>
        </div>

        <div class="mb-3">
          <p class="text-xs text-gray-500 mb-1">Precio objetivo:</p>
          <div class="flex items-center gap-2">
            <span class="text-sm text-gray-600">${{ stock.target_from }}</span>
            <span class="text-gray-400">→</span>
            <span class="text-sm font-semibold text-gray-900">${{ stock.target_to }}</span>
          </div>
        </div>

        <div class="mb-3">
          <p class="text-xs text-gray-500 mb-1">Rating:</p>
          <div class="flex items-center gap-2">
            <BaseBadge :variant="getBadgeVariant(stock.rating_prior)" size="sm">
              {{ stock.rating_prior }}
            </BaseBadge>
            <span class="text-gray-400 text-xs">→</span>
            <BaseBadge :variant="getBadgeVariant(stock.rating_current)" size="sm">
              {{ stock.rating_current }}
            </BaseBadge>
          </div>
        </div>

        <div class="flex items-center gap-1 text-xs text-gray-500">
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
          </svg>
          <span>{{ formatDateShort(stock.published_at) }}</span>
        </div>
      </div>
    </div>
  </BaseCard>
</template>
