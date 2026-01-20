# Guía de Contribución - Frontend

## Estructura de Componentes Vue

### Orden recomendado en archivos .vue

```vue
<script setup lang="ts">
// 1. Imports
import { ref, computed } from 'vue'
import ComponenteHijo from '@/components/ComponenteHijo.vue'

// 2. Props e interfaces
interface Props {
  title: string
}

const props = defineProps<Props>()

// 3. Emits
interface Emits {
  (e: 'submit', value: string): void
}

const emit = defineEmits<Emits>()

// 4. Variables reactivas
const count = ref(0)

// 5. Computed properties
const doubleCount = computed(() => count.value * 2)

// 6. Funciones
function increment() {
  count.value++
  emit('submit', count.value.toString())
}
</script>

<template>
  <!-- Template aquí -->
</template>

<style scoped>
/* Solo si es absolutamente necesario, preferir Tailwind */
</style>
```

## Convenciones de Nombres

### Componentes
- **PascalCase**: `StockTable.vue`, `BaseButton.vue`
- **Prefijos**:
  - `Base`: Componentes base reutilizables (`BaseButton`, `BaseInput`)
  - `App`: Componentes de layout (`AppHeader`, `AppFooter`)
  - Nombre del dominio: Componentes específicos (`StockTable`, `StockCard`)

### Variables y Funciones
- **camelCase**: `stockData`, `fetchStocks()`
- **Descriptivos**: Nombres claros sobre nombres cortos

### Constantes
- **UPPER_SNAKE_CASE**: `API_URL`, `MAX_ITEMS`

## TypeScript

### Tipado de Props

```typescript
// ❌ MAL - Sin tipos
const props = defineProps(['title', 'count'])

// ✅ BIEN - Con interface
interface Props {
  title: string
  count: number
  isActive?: boolean  // Opcional
}

const props = defineProps<Props>()
```

### Tipado de Emits

```typescript
// ❌ MAL - Sin tipos
const emit = defineEmits(['update', 'delete'])

// ✅ BIEN - Con interface
interface Emits {
  (e: 'update', id: number): void
  (e: 'delete', id: number): void
}

const emit = defineEmits<Emits>()
```

## Composables

### Estructura de un composable

```typescript
// composables/useCounter.ts
import { ref, computed } from 'vue'

export function useCounter(initialValue = 0) {
  // State
  const count = ref(initialValue)

  // Computed
  const doubleCount = computed(() => count.value * 2)

  // Methods
  function increment() {
    count.value++
  }

  function decrement() {
    count.value--
  }

  // Return (exponer solo lo necesario)
  return {
    count,
    doubleCount,
    increment,
    decrement
  }
}
```

## Pinia Stores

### Estructura de un store

```typescript
// stores/stockStore.ts
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export const useStockStore = defineStore('stock', () => {
  // State
  const stocks = ref<Stock[]>([])
  const loading = ref(false)

  // Getters (computed)
  const stockCount = computed(() => stocks.value.length)

  // Actions
  async function fetchStocks() {
    loading.value = true
    try {
      const response = await fetch('/api/stocks')
      stocks.value = await response.json()
    } finally {
      loading.value = false
    }
  }

  return {
    stocks,
    loading,
    stockCount,
    fetchStocks
  }
})
```

## Tailwind CSS

### Organización de clases

```vue
<!-- Usar orden lógico de clases -->
<div class="
  /* Layout */
  flex flex-col items-center justify-between
  /* Spacing */
  px-4 py-2 mb-4
  /* Sizing */
  w-full h-auto
  /* Typography */
  text-lg font-bold text-gray-900
  /* Background y Border */
  bg-white border border-gray-200 rounded-lg
  /* Effects */
  shadow-md hover:shadow-lg
  /* Transitions */
  transition-all duration-200
">
  Contenido
</div>
```

### Responsive Design (Mobile-First)

```vue
<template>
  <!-- Por defecto móvil, luego tablet (md), luego desktop (lg) -->
  <div class="
    grid grid-cols-1
    md:grid-cols-2
    lg:grid-cols-3
    gap-4
  ">
    <div>Item 1</div>
    <div>Item 2</div>
    <div>Item 3</div>
  </div>
</template>
```

## Manejo de Estado

### Cuándo usar cada opción

1. **Props/Emits**: Comunicación entre componentes padre-hijo cercanos
2. **Composables**: Lógica reutilizable sin estado global
3. **Pinia Store**: Estado global que necesitan múltiples componentes

```vue
<!-- Props/Emits: Padre a hijo directo -->
<script setup lang="ts">
const emit = defineEmits<{ submit: [value: string] }>()
</script>

<template>
  <ChildComponent :data="someData" @submit="emit('submit', $event)" />
</template>
```

```typescript
// Composable: Lógica reutilizable
const { searchQuery, filteredItems } = useSearch(items)
```

```typescript
// Store: Estado global
const stockStore = useStockStore()
const stocks = stockStore.stocks
```

## Comentarios

### Comentarios en español educativos

```vue
<script setup lang="ts">
/**
 * ref: Crea una variable reactiva
 * Cuando count cambia, Vue actualiza automáticamente el DOM
 */
const count = ref(0)

/**
 * computed: Crea una propiedad calculada
 * Se recalcula automáticamente cuando count cambia
 */
const doubleCount = computed(() => count.value * 2)
</script>
```

## Testing (Para futuras fases)

```typescript
// tests/components/BaseButton.spec.ts
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import BaseButton from '@/components/common/BaseButton.vue'

describe('BaseButton', () => {
  it('renderiza correctamente', () => {
    const wrapper = mount(BaseButton, {
      props: { variant: 'primary' },
      slots: { default: 'Click me' }
    })

    expect(wrapper.text()).toContain('Click me')
    expect(wrapper.classes()).toContain('bg-blue-600')
  })
})
```

## Checklist antes de commit

- [ ] Código compilado sin errores TypeScript
- [ ] Sin warnings en consola
- [ ] Comentarios en español explicando conceptos
- [ ] Props y emits tipados
- [ ] Nombres descriptivos
- [ ] Responsive design probado
- [ ] Accesibilidad (aria-labels cuando sea necesario)
