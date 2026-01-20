<script setup lang="ts">
import { computed } from 'vue'

interface Props {
  noPadding?: boolean
  shadow?: 'none' | 'sm' | 'md' | 'lg'
}

const props = withDefaults(defineProps<Props>(), {
  noPadding: false,
  shadow: 'md'
})

const cardClasses = computed(() => {
  const base = 'bg-white rounded-lg border border-gray-200'

  const shadows = {
    none: '',
    sm: 'shadow-sm',
    md: 'shadow',
    lg: 'shadow-lg'
  }

  return `${base} ${shadows[props.shadow]}`
})

const paddingClasses = computed(() => {
  return props.noPadding ? '' : 'p-6'
})
</script>

<template>
  <div :class="cardClasses">
    <div
      v-if="$slots.header"
      class="px-6 py-4 border-b border-gray-200"
    >
      <slot name="header" />
    </div>

    <div :class="paddingClasses">
      <slot />
    </div>

    <div
      v-if="$slots.footer"
      class="px-6 py-4 border-t border-gray-200 bg-gray-50 rounded-b-lg"
    >
      <slot name="footer" />
    </div>
  </div>
</template>
