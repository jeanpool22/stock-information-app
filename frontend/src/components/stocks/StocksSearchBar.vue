<script setup lang="ts">
import { SearchInput, BaseCard } from '@/components/common'

const searchTerm = defineModel<string>({ default: '' })
</script>

<template>
  <BaseCard>
    <div class="space-y-2">
      <label class="block text-sm font-medium text-gray-700">
        Buscar acciones
      </label>

      <SearchInput
        v-model="searchTerm"
        placeholder="Buscar por ticker (ej: AAPL) o nombre de compañía..."
      />

      <p class="text-xs text-gray-500">
        La búsqueda filtra stocks por ticker o nombre de compañía (insensible a mayúsculas)
      </p>
    </div>
  </BaseCard>
</template>
