<script setup lang="ts">
import { computed } from 'vue'
import type { RecommendationCategory } from '@/types/recommendation'

interface Props {
  recommendation: RecommendationCategory
  score: number
  size?: 'sm' | 'md' | 'lg'
}

const props = withDefaults(defineProps<Props>(), {
  size: 'md',
})

const colorConfig = computed(() => {
  const configs: Record<
    RecommendationCategory,
    {
      bg: string
      text: string
      border: string
      icon: string
    }
  > = {
    'Strong Buy': {
      bg: 'bg-green-600',
      text: 'text-white',
      border: 'border-green-700',
      icon: '🟢',
    },
    Buy: {
      bg: 'bg-green-500',
      text: 'text-white',
      border: 'border-green-600',
      icon: '🟢',
    },
    Hold: {
      bg: 'bg-yellow-500',
      text: 'text-white',
      border: 'border-yellow-600',
      icon: '🟡',
    },
    Consider: {
      bg: 'bg-orange-500',
      text: 'text-white',
      border: 'border-orange-600',
      icon: '🟠',
    },
    Avoid: {
      bg: 'bg-red-600',
      text: 'text-white',
      border: 'border-red-700',
      icon: '🔴',
    },
  }

  return configs[props.recommendation] || configs.Hold
})

const sizeClasses = computed(() => {
  const sizes = {
    sm: 'px-2 py-1 text-xs',
    md: 'px-3 py-1.5 text-sm',
    lg: 'px-4 py-2 text-base',
  }
  return sizes[props.size]
})

const formattedScore = computed(() => {
  return props.score.toFixed(1)
})
</script>

<template>
  <div
    :class="[
      colorConfig.bg,
      colorConfig.text,
      colorConfig.border,
      sizeClasses,
      'inline-flex items-center gap-1.5 rounded-full font-semibold border-2',
    ]"
  >
    <span v-if="size !== 'sm'">{{ colorConfig.icon }}</span>

    <span>{{ recommendation }}</span>

    <span v-if="size !== 'sm'" class="opacity-90">({{ formattedScore }})</span>
  </div>
</template>
