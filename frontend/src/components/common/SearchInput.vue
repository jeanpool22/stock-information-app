<script setup lang="ts">
import { ref, watch } from 'vue'

interface Props {
  placeholder?: string
  debounce?: number
}

const props = withDefaults(defineProps<Props>(), {
  placeholder: 'Buscar...',
  debounce: 300
})

const modelValue = defineModel<string>({ default: '' })

const internalValue = ref(modelValue.value)

let debounceTimer: number | null = null

watch(internalValue, (newValue) => {
  if (debounceTimer !== null) {
    clearTimeout(debounceTimer)
  }

  debounceTimer = window.setTimeout(() => {
    modelValue.value = newValue
  }, props.debounce)
})

watch(modelValue, (newValue) => {
  if (newValue !== internalValue.value) {
    internalValue.value = newValue
  }
})

function clearSearch() {
  internalValue.value = ''
  modelValue.value = ''
}
</script>

<template>
  <div class="relative">
    <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
      <svg
        class="h-5 w-5 text-gray-400"
        fill="none"
        stroke="currentColor"
        viewBox="0 0 24 24"
      >
        <path
          stroke-linecap="round"
          stroke-linejoin="round"
          stroke-width="2"
          d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"
        />
      </svg>
    </div>

    <input
      v-model="internalValue"
      type="text"
      :placeholder="placeholder"
      class="block w-full pl-10 pr-10 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 placeholder-gray-400 text-gray-900"
    />

    <button
      v-if="internalValue"
      @click="clearSearch"
      type="button"
      class="absolute inset-y-0 right-0 pr-3 flex items-center hover:text-gray-600 text-gray-400"
    >
      <svg
        class="h-5 w-5"
        fill="none"
        stroke="currentColor"
        viewBox="0 0 24 24"
      >
        <path
          stroke-linecap="round"
          stroke-linejoin="round"
          stroke-width="2"
          d="M6 18L18 6M6 6l12 12"
        />
      </svg>
    </button>
  </div>
</template>
