<script setup lang="ts">
import { computed } from 'vue'

interface Props {
  currentPage: number
  totalPages: number
  maxVisiblePages?: number
}

const props = withDefaults(defineProps<Props>(), {
  maxVisiblePages: 5
})

const emit = defineEmits<{
  pageChange: [page: number]
}>()

const hasPrev = computed(() => props.currentPage > 1)

const hasNext = computed(() => props.currentPage < props.totalPages)

const visiblePages = computed(() => {
  const pages: number[] = []
  const half = Math.floor(props.maxVisiblePages / 2)

  let start = Math.max(1, props.currentPage - half)
  let end = Math.min(props.totalPages, start + props.maxVisiblePages - 1)

  if (end - start + 1 < props.maxVisiblePages) {
    start = Math.max(1, end - props.maxVisiblePages + 1)
  }

  for (let i = start; i <= end; i++) {
    pages.push(i)
  }

  return pages
})

function prevPage() {
  if (hasPrev.value) {
    emit('pageChange', props.currentPage - 1)
  }
}

function nextPage() {
  if (hasNext.value) {
    emit('pageChange', props.currentPage + 1)
  }
}

function goToPage(page: number) {
  if (page !== props.currentPage && page >= 1 && page <= props.totalPages) {
    emit('pageChange', page)
  }
}
</script>

<template>
  <div class="flex items-center justify-between gap-4 flex-wrap">
    <div class="text-sm text-gray-700">
      Página <span class="font-semibold">{{ currentPage }}</span> de
      <span class="font-semibold">{{ totalPages }}</span>
    </div>

    <nav class="flex items-center gap-1" aria-label="Paginación">
      <button
        @click="prevPage"
        :disabled="!hasPrev"
        class="px-3 py-2 text-sm font-medium rounded-lg border border-gray-300 bg-white text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed disabled:hover:bg-white transition-colors"
        aria-label="Página anterior"
      >
        <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
        </svg>
      </button>

      <div class="hidden sm:flex items-center gap-1">
        <template v-if="visiblePages.length > 0 && visiblePages[0]! > 1">
          <button
            @click="goToPage(1)"
            class="px-3 py-2 text-sm font-medium rounded-lg border border-gray-300 bg-white text-gray-700 hover:bg-gray-50 transition-colors"
          >
            1
          </button>
          <span v-if="visiblePages[0]! > 2" class="px-2 text-gray-500">...</span>
        </template>

        <button
          v-for="page in visiblePages"
          :key="page"
          @click="goToPage(page)"
          :class="[
            'px-3 py-2 text-sm font-medium rounded-lg border transition-colors',
            page === currentPage
              ? 'bg-blue-600 text-white border-blue-600'
              : 'bg-white text-gray-700 border-gray-300 hover:bg-gray-50'
          ]"
        >
          {{ page }}
        </button>

        <template v-if="visiblePages.length > 0 && visiblePages[visiblePages.length - 1]! < totalPages">
          <span v-if="visiblePages[visiblePages.length - 1]! < totalPages - 1" class="px-2 text-gray-500">...</span>
          <button
            @click="goToPage(totalPages)"
            class="px-3 py-2 text-sm font-medium rounded-lg border border-gray-300 bg-white text-gray-700 hover:bg-gray-50 transition-colors"
          >
            {{ totalPages }}
          </button>
        </template>
      </div>

      <button
        @click="nextPage"
        :disabled="!hasNext"
        class="px-3 py-2 text-sm font-medium rounded-lg border border-gray-300 bg-white text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed disabled:hover:bg-white transition-colors"
        aria-label="Página siguiente"
      >
        <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
        </svg>
      </button>
    </nav>
  </div>
</template>
