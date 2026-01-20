<script setup lang="ts">
import { computed } from 'vue'

interface Props {
  size?: 'sm' | 'md' | 'lg'
  color?: 'blue' | 'gray' | 'white'
  text?: string
}

const props = withDefaults(defineProps<Props>(), {
  size: 'md',
  color: 'blue',
  text: ''
})

const sizeClasses = computed(() => {
  const sizes = {
    sm: 'w-5 h-5',
    md: 'w-8 h-8',
    lg: 'w-12 h-12'
  }
  return sizes[props.size]
})

const colorClasses = computed(() => {
  const colors = {
    blue: 'text-blue-600',
    gray: 'text-gray-600',
    white: 'text-white'
  }
  return colors[props.color]
})
</script>

<template>
  <div class="flex flex-col items-center justify-center gap-3">
    <svg
      :class="[sizeClasses, colorClasses, 'animate-spin']"
      xmlns="http://www.w3.org/2000/svg"
      fill="none"
      viewBox="0 0 24 24"
    >
      <circle
        class="opacity-25"
        cx="12"
        cy="12"
        r="10"
        stroke="currentColor"
        stroke-width="4"
      />
      <path
        class="opacity-75"
        fill="currentColor"
        d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
      />
    </svg>

    <p v-if="text" class="text-sm text-gray-600">
      {{ text }}
    </p>

    <slot />
  </div>
</template>
