# Frontend - Stock Information App

Interfaz de usuario moderna desarrollada con Vue 3 para visualizar información de acciones del mercado financiero y sistema de recomendaciones de inversión.

---

## 📋 Tabla de Contenidos

1. [Descripción](#descripción)
2. [Stack Tecnológico](#stack-tecnológico)
3. [Requisitos Previos](#requisitos-previos)
4. [Instalación](#instalación)
5. [Comandos Disponibles](#comandos-disponibles)
6. [Estructura del Proyecto](#estructura-del-proyecto)
7. [Vistas Principales](#vistas-principales)
8. [Arquitectura](#arquitectura)
9. [Componentes](#componentes)
10. [Estado Global (Pinia)](#estado-global-pinia)
11. [Servicios API](#servicios-api)
12. [Routing](#routing)
13. [Estilos y Diseño](#estilos-y-diseño)
14. [Testing](#testing)
15. [Desarrollo](#desarrollo)
16. [Buenas Prácticas](#buenas-prácticas)

---

## 📖 Descripción

Aplicación web de página única (SPA) que permite:

- **Visualización de Acciones**: Tabla interactiva con búsqueda, ordenamiento y paginación
- **Detalles de Stock**: Vista detallada de cada acción con toda su información
- **Recomendaciones de Inversión**: Panel con las mejores oportunidades basadas en un sistema de scoring inteligente
- **Dark Mode**: Modo oscuro con persistencia en localStorage
- **Diseño Responsive**: Optimizado para móvil, tablet y escritorio

---

## 🚀 Stack Tecnológico

### Core
- **Vue 3** (v3.5+) - Framework JavaScript progresivo
- **TypeScript** (v5.6+) - Superset tipado de JavaScript
- **Vite** (v6.0+) - Build tool y dev server ultra-rápido

### State Management
- **Pinia** (v2.3+) - State management oficial de Vue 3

### Estilos
- **Tailwind CSS** (v4.0+) - Framework CSS utility-first
- **PostCSS** - Procesador CSS

### Routing
- **Vue Router** (v4.5+) - Routing oficial de Vue

### HTTP Client
- **Axios** (v1.7+) - Cliente HTTP para consumir APIs

### Herramientas de Desarrollo
- **ESLint** - Linter para JavaScript/TypeScript
- **Prettier** - Formateador de código
- **vue-tsc** - TypeScript checker para Vue

---

## 📦 Requisitos Previos

- **Node.js**: >= 18.x
- **npm**: >= 9.x (viene con Node.js)

---

## 🔧 Instalación

```bash
# Navegar a la carpeta frontend
cd frontend

# Instalar dependencias
npm install
```

---

## 🎯 Comandos Disponibles

A continuación, todos los scripts disponibles en `package.json`:

| Script | Comando | Descripción |
|--------|---------|-------------|
| **dev** | `npm run dev` | Inicia servidor de desarrollo con hot-reload en `http://localhost:5173` |
| **build** | `npm run build` | Compila TypeScript y genera build de producción en carpeta `dist/` |
| **preview** | `npm run preview` | Previsualiza el build de producción localmente |
| **test** | `npm run test` | Ejecuta tests en modo watch (se re-ejecutan al cambiar archivos) |
| **test:run** | `npm run test:run` | Ejecuta todos los tests una sola vez |
| **test:coverage** | `npm run test:coverage` | Ejecuta tests y genera reporte de cobertura |

### Desarrollo Local

```bash
# Iniciar servidor de desarrollo con hot-reload
npm run dev
```

El servidor estará disponible en: `http://localhost:5173`

Características del modo desarrollo:
- Hot Module Replacement (HMR) - cambios se reflejan sin recargar página
- Source maps para debugging
- Error overlay en pantalla
- Fast Refresh para Vue

### Build de Producción

```bash
# 1. Compilar TypeScript y verificar tipos
# 2. Generar bundle optimizado con Vite
npm run build
```

Los archivos compilados estarán en la carpeta `dist/`:
- Minificación de código
- Tree-shaking (eliminar código no usado)
- Code splitting
- Assets optimizados

### Preview Build

```bash
# Previsualizar build de producción localmente
npm run preview
```

Útil para probar el build antes de desplegar a producción.

---

## 📁 Estructura del Proyecto

```
frontend/
├── public/                      # Archivos estáticos
├── src/
│   ├── assets/                  # Recursos (imágenes, fuentes, etc.)
│   ├── components/              # Componentes Vue
│   │   ├── common/              # Componentes reutilizables genéricos
│   │   │   ├── BaseBadge.vue
│   │   │   ├── BaseButton.vue
│   │   │   ├── BaseCard.vue
│   │   │   ├── EmptyState.vue
│   │   │   ├── LoadingSpinner.vue
│   │   │   ├── PaginationControls.vue
│   │   │   ├── SearchInput.vue
│   │   │   └── index.ts
│   │   ├── layout/              # Componentes de layout
│   │   │   ├── AppHeader.vue
│   │   │   └── MainLayout.vue
│   │   ├── stocks/              # Componentes específicos de stocks
│   │   │   ├── StocksSearchBar.vue
│   │   │   ├── StocksSortControls.vue
│   │   │   ├── StocksStats.vue
│   │   │   ├── StocksTable.vue
│   │   │   └── index.ts
│   │   └── recommendations/     # Componentes de recomendaciones
│   │       ├── RecommendationBadge.vue
│   │       ├── RecommendationCard.vue
│   │       ├── RecommendationFilters.vue
│   │       ├── MetricsBreakdown.vue
│   │       └── index.ts
│   ├── composables/             # Composables reutilizables
│   │   ├── useDarkMode.ts
│   │   ├── usePagination.ts
│   │   ├── useSearch.ts
│   │   └── index.ts
│   ├── mock/                    # Datos mock para desarrollo
│   │   ├── stocks.json
│   │   └── stocksHelper.ts
│   ├── router/                  # Configuración de Vue Router
│   │   └── index.ts
│   ├── services/                # Servicios API
│   │   ├── api.ts               # Instancia de Axios configurada
│   │   ├── stockService.ts      # Servicio de stocks
│   │   ├── recommendationService.ts  # Servicio de recomendaciones
│   │   └── index.ts
│   ├── stores/                  # Pinia stores (gestión de estado)
│   │   ├── stockStore.ts        # Store de stocks
│   │   └── recommendationStore.ts    # Store de recomendaciones
│   ├── types/                   # Definiciones de tipos TypeScript
│   │   ├── api.ts               # Tipos de respuestas API
│   │   ├── common.ts            # Tipos comunes
│   │   ├── pagination.ts        # Tipos de paginación
│   │   ├── recommendation.ts    # Tipos de recomendaciones
│   │   ├── stock.ts             # Tipos de stocks
│   │   └── index.ts
│   ├── utils/                   # Funciones helper
│   │   ├── calculations.ts
│   │   ├── env.ts
│   │   ├── formatters.ts
│   │   └── index.ts
│   ├── views/                   # Vistas/Páginas
│   │   ├── HomeView.vue
│   │   ├── StockDetailView.vue
│   │   ├── RecommendationsView.vue
│   │   └── NotFoundView.vue
│   ├── App.vue                  # Componente raíz
│   ├── main.ts                  # Punto de entrada
│   └── style.css                # Estilos globales (Tailwind)
├── index.html                   # HTML principal
├── package.json                 # Dependencias y scripts
├── tsconfig.json                # Configuración TypeScript
├── vite.config.ts               # Configuración Vite
├── vitest.config.ts             # Configuración de tests
├── tailwind.config.js           # Configuración Tailwind
├── postcss.config.js            # Configuración PostCSS
├── STYLES.md                    # Guía completa de estilos
└── README.md                    # Este archivo
```

---

## 🖥️ Vistas Principales

### HomeView (`/`)
Vista principal con tabla de stocks.

**Características:**
- Tabla interactiva con datos de acciones
- Búsqueda en tiempo real (debounced)
- Ordenamiento por cualquier columna
- Paginación (20 items por página)
- Estadísticas visuales (top 3 targets)
- Estados de carga y vacío

**Uso:**
```vue
<template>
  <HomeView />
</template>
```

### StockDetailView (`/stock/:id`)
Vista de detalle de una acción específica.

**Características:**
- Información completa del stock
- Datos del analista y rating
- Cambios de precio objetivo
- Card con diseño profesional
- Navegación de regreso

**Ruta:**
```typescript
router.push(`/stock/${stockId}`)
```

### RecommendationsView (`/recommendations`)
Panel de recomendaciones de inversión.

**Características:**
- Listado de mejores oportunidades
- Filtros por límite y score mínimo
- Tarjetas (cards) con información detallada
- Métricas de rendimiento (score, upside, confidence)
- Badges visuales por recomendación (Strong Buy, Buy)
- Estadísticas globales del sistema
- Estado de carga y manejo de errores

**Funcionalidad:**
- Score: Puntuación ponderada (1-10)
- Upside Potential: Potencial de crecimiento (%)
- Confidence: Nivel de confianza en la recomendación

**Filtros disponibles:**
```typescript
{
  limit: 10,      // Top N recomendaciones (1-50)
  min_score: 5.0  // Score mínimo (0.0-10.0)
}
```

### NotFoundView (`/*` - 404)
Página de error 404 para rutas no encontradas.

**Características:**
- Mensaje amigable
- Botón para volver al inicio
- Diseño consistente con la app

---

## 🏗️ Arquitectura

### Patrón de Arquitectura

La aplicación sigue una arquitectura por capas con separación clara de responsabilidades:

```
┌─────────────────────────────────────────┐
│           VIEWS (Páginas)               │
│  HomeView, StockDetailView, etc.        │
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│         COMPONENTS (UI)                 │
│  StocksTable, SearchBar, etc.           │
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│       STORES (Estado Global)            │
│  stockStore (Pinia)                     │
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│      SERVICES (Futura Fase 3)           │
│  API calls con Axios                    │
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│         BACKEND API                     │
│  (Go + Gin)                             │
└─────────────────────────────────────────┘
```

### Flujo de Datos

1. **Usuario interactúa** → Componente Vue
2. **Componente** → Llama a acción del Store (Pinia)
3. **Store** → Actualiza estado reactivo
4. **Estado actualizado** → Re-renderiza componentes automáticamente

---

## 🧩 Componentes

### Componentes Comunes (`components/common/`)

Componentes genéricos reutilizables en toda la aplicación:

| Componente | Descripción | Props Principales |
|------------|-------------|-------------------|
| `BaseButton.vue` | Botón con variantes | `variant`, `size`, `disabled` |
| `BaseBadge.vue` | Badge con colores semánticos | `variant` |
| `BaseCard.vue` | Contenedor card con slots | - |
| `SearchInput.vue` | Input de búsqueda con debounce | `modelValue`, `debounce` |
| `LoadingSpinner.vue` | Indicador de carga | `size` |
| `EmptyState.vue` | Estado vacío | `title`, `description` |
| `PaginationControls.vue` | Controles de paginación | `currentPage`, `totalPages` |
| `DarkModeToggle.vue` | Toggle de modo oscuro | - |

**Uso Ejemplo:**

```vue
<template>
  <BaseButton variant="primary" @click="handleClick">
    Click Me
  </BaseButton>

  <BaseBadge variant="success">Activo</BaseBadge>

  <SearchInput v-model="searchTerm" :debounce="300" />
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { BaseButton, BaseBadge, SearchInput } from '@/components/common'

const searchTerm = ref('')
const handleClick = () => console.log('clicked')
</script>
```

### Componentes de Layout (`components/layout/`)

Componentes de estructura principal:

- **`AppHeader.vue`**: Header con navegación y dark mode toggle
- **`MainLayout.vue`**: Layout principal con slots

### Componentes de Stocks (`components/stocks/`)

Componentes específicos del dominio de stocks:

| Componente | Descripción |
|------------|-------------|
| `StocksSearchBar.vue` | Barra de búsqueda especializada |
| `StocksSortControls.vue` | Controles de ordenamiento |
| `StocksStats.vue` | Estadísticas visuales (top 3 targets) |
| `StocksTable.vue` | Tabla responsive de stocks con todas las columnas |

### Componentes de Recomendaciones (`components/recommendations/`)

Componentes específicos del sistema de recomendaciones:

| Componente | Descripción |
|------------|-------------|
| `RecommendationBadge.vue` | Badge visual según tipo de recomendación (Strong Buy/Buy) |
| `RecommendationCard.vue` | Tarjeta con información completa de recomendación |
| `RecommendationFilters.vue` | Controles de filtrado (limit y min_score) |
| `MetricsBreakdown.vue` | Desglose visual de métricas (score, upside, confidence) |

**Ejemplo de uso:**

```vue
<template>
  <RecommendationCard
    :recommendation="{
      id: '1',
      ticker: 'AAPL',
      company_name: 'Apple Inc.',
      recommendation: 'Strong Buy',
      score: 8.5,
      upside_potential: 25.3,
      confidence_level: 85
    }"
  />
</template>
```

---

## 🗄️ Estado Global (Pinia)

Pinia es el state management oficial de Vue 3. Los stores centralizan el estado de la aplicación, haciéndolo accesible desde cualquier componente.

### Stock Store (`stores/stockStore.ts`)

Store principal que maneja todo el estado relacionado con stocks.

#### Estado

```typescript
interface StockStoreState {
  stocks: Stock[]              // Todos los stocks
  currentStock: Stock | null   // Stock seleccionado
  currentPage: number          // Página actual
  pageSize: number             // Items por página
  searchTerm: string           // Término de búsqueda
  sortBy: SortField            // Campo de ordenamiento
  sortOrder: 'asc' | 'desc'    // Orden
  loadingState: LoadingState   // Estado de carga
  error: string | null         // Error si existe
}
```

#### Getters

- `searchedStocks`: Stocks filtrados por término de búsqueda
- `sortedStocks`: Stocks ordenados según criterio
- `paginatedStocks`: Stocks de la página actual
- `totalPages`: Total de páginas
- `hasNextPage`: ¿Hay página siguiente?
- `hasPrevPage`: ¿Hay página anterior?

#### Actions

- `fetchStocks()`: Cargar stocks desde API backend
- `fetchStockById(id)`: Obtener stock por ID
- `setSearchTerm(term)`: Actualizar búsqueda
- `setSorting(field)`: Cambiar ordenamiento
- `nextPage()` / `prevPage()`: Navegación de páginas
- `goToPage(page)`: Ir a página específica
- `reset()`: Resetear filtros
- `syncStocks()`: Sincronizar datos desde API externa

**Uso Ejemplo:**

```vue
<script setup lang="ts">
import { useStockStore } from '@/stores/stockStore'
import { onMounted } from 'vue'

const stockStore = useStockStore()

onMounted(() => {
  stockStore.fetchStocks()
})

const handleSearch = (term: string) => {
  stockStore.setSearchTerm(term)
}
</script>

<template>
  <div>
    <LoadingSpinner v-if="stockStore.loadingState === 'loading'" />
    <StocksTable
      v-else
      :stocks="stockStore.paginatedStocks"
    />
  </div>
</template>
```

### Recommendation Store (`stores/recommendationStore.ts`)

Store que maneja el sistema de recomendaciones de inversión.

#### Estado

```typescript
interface RecommendationStoreState {
  recommendations: StockRecommendation[]  // Lista de recomendaciones
  stats: RecommendationStats | null       // Estadísticas del sistema
  currentRecommendation: StockRecommendation | null  // Recomendación actual
  filters: RecommendationFilters          // Filtros aplicados
  loadingState: LoadingState              // Estado de carga
  error: string | null                    // Error si existe
}
```

#### Getters

- `isLoading`: ¿Está cargando datos?
- `hasError`: ¿Hubo un error?
- `isSuccess`: ¿Datos cargados exitosamente?
- `isEmpty`: ¿No hay recomendaciones?
- `strongBuyRecommendations`: Recomendaciones "Strong Buy"
- `buyRecommendations`: Recomendaciones "Buy"
- `strongBuyCount`: Cantidad de "Strong Buy"
- `buyCount`: Cantidad de "Buy"
- `topRecommendations`: Top 3 recomendaciones
- `averageScore`: Score promedio

#### Actions

- `fetchRecommendations()`: Cargar recomendaciones desde API
- `fetchStats()`: Cargar estadísticas del sistema
- `fetchStockRecommendation(ticker)`: Obtener recomendación de un stock
- `updateFilters(newFilters)`: Actualizar filtros y recargar
- `setLimit(limit)`: Cambiar límite de resultados
- `setMinScore(minScore)`: Cambiar score mínimo
- `resetFilters()`: Resetear filtros a valores por defecto
- `clearCurrentRecommendation()`: Limpiar recomendación actual

**Uso Ejemplo:**

```vue
<script setup lang="ts">
import { useRecommendationStore } from '@/stores/recommendationStore'
import { onMounted } from 'vue'

const recStore = useRecommendationStore()

onMounted(() => {
  recStore.fetchRecommendations()
})

const handleFilterChange = (limit: number) => {
  recStore.setLimit(limit)
}
</script>

<template>
  <div>
    <p v-if="recStore.isLoading">Cargando...</p>
    <div v-else>
      <p>Top {{ recStore.filters.limit }} recomendaciones</p>
      <p>Score promedio: {{ recStore.averageScore.toFixed(2) }}</p>
      <RecommendationCard
        v-for="rec in recStore.recommendations"
        :key="rec.id"
        :recommendation="rec"
      />
    </div>
  </div>
</template>
```

---

## 🔌 Servicios API

Los servicios encapsulan toda la lógica de comunicación con el backend API REST.

### Stock Service (`services/stockService.ts`)

Servicio para operaciones con stocks.

**Funciones disponibles:**

```typescript
// Obtener lista paginada de stocks
getStocks(params?: GetStocksParams): Promise<PaginatedApiResponse<Stock>>

// Obtener stock por ID
getStockById(id: string): Promise<Stock>

// Sincronizar stocks desde API externa
syncStocks(): Promise<{ message: string; count: number }>

// Parsear errores de Axios
parseAxiosError(error: any): { message: string; type: string; retryable: boolean }
```

**Parámetros de búsqueda:**

```typescript
interface GetStocksParams {
  page?: number           // Número de página (default: 1)
  pageSize?: number       // Items por página (default: 20)
  search?: string         // Término de búsqueda
  sortBy?: string         // Campo de ordenamiento
  sortOrder?: 'asc' | 'desc'  // Orden
}
```

**Ejemplo de uso:**

```typescript
import { getStocks, getStockById } from '@/services/stockService'

// Obtener primera página
const result = await getStocks({ page: 1, pageSize: 20 })
console.log(result.data)        // Array de stocks
console.log(result.pagination)  // Info de paginación

// Buscar stocks
const searchResult = await getStocks({ search: 'AAPL' })

// Obtener stock específico
const stock = await getStockById('uuid-del-stock')
```

### Recommendation Service (`services/recommendationService.ts`)

Servicio para operaciones con recomendaciones.

**Funciones disponibles:**

```typescript
// Obtener recomendaciones con filtros
getRecommendations(filters?: RecommendationFilters): Promise<RecommendationsApiResponse>

// Obtener estadísticas del sistema
getRecommendationStats(): Promise<RecommendationStats>

// Obtener recomendación de un stock específico
getStockRecommendation(ticker: string): Promise<StockRecommendation>
```

**Filtros disponibles:**

```typescript
interface RecommendationFilters {
  limit?: number      // Top N recomendaciones (default: 10, max: 50)
  min_score?: number  // Score mínimo (default: 5.0, range: 0.0-10.0)
}
```

**Ejemplo de uso:**

```typescript
import {
  getRecommendations,
  getRecommendationStats,
  getStockRecommendation
} from '@/services/recommendationService'

// Obtener top 20 recomendaciones con score >= 7.0
const result = await getRecommendations({
  limit: 20,
  min_score: 7.0
})
console.log(result.data)   // Array de recomendaciones
console.log(result.stats)  // Estadísticas globales

// Obtener estadísticas
const stats = await getRecommendationStats()

// Obtener recomendación de Apple
const appleRec = await getStockRecommendation('AAPL')
```

### API Client (`services/api.ts`)

Instancia de Axios preconfigurada con:
- Base URL del backend (desde variable de entorno)
- Timeout de 10 segundos
- Headers por defecto
- Interceptores de errores

```typescript
import api from '@/services/api'

// Usar directamente
const response = await api.get('/api/custom-endpoint')
```

---

## 🛣️ Routing

### Rutas Disponibles

| Ruta | Componente | Descripción |
|------|------------|-------------|
| `/` | `HomeView` | Lista de stocks con búsqueda y paginación |
| `/stock/:id` | `StockDetailView` | Detalle de un stock específico |
| `/recommendations` | `RecommendationsView` | Panel de recomendaciones de inversión |
| `*` (404) | `NotFoundView` | Página de error 404 |

### Configuración de Router

- **Modo**: History (URLs limpias sin #)
- **Lazy Loading**: Componentes cargados bajo demanda
- **Meta Tags**: Títulos dinámicos por ruta
- **Navigation Guards**: Actualización de document.title
- **Scroll Behavior**: Scroll al inicio en cada navegación, smooth scroll a hash
- **Props**: Parámetros de ruta disponibles como props en componentes

**Uso de Navegación:**

```vue
<script setup lang="ts">
import { useRouter } from 'vue-router'

const router = useRouter()

const goToStock = (id: string) => {
  router.push(`/stock/${id}`)
}

const goToRecommendations = () => {
  router.push('/recommendations')
}
</script>
```

---

## 🎨 Estilos y Diseño

### Tailwind CSS v4

La aplicación usa Tailwind CSS v4 con configuración personalizada en `src/style.css` usando el bloque `@theme`.

#### Paleta de Colores Personalizada

- **Primary**: Azul profesional (50-950)
- **Success**: Verde para acciones positivas (50-950)
- **Danger**: Rojo para acciones negativas (50-950)
- **Warning**: Amarillo/naranja para advertencias (50-950)
- **Info**: Cyan para información (50-950)
- **Neutral**: Gris personalizado (50-950)

**Uso:**

```html
<div class="bg-primary-500 text-white">Contenido</div>
<div class="bg-success-100 text-success-800">Éxito</div>
```

### Dark Mode

El dark mode está implementado usando la clase `dark` en el elemento `<html>`.

**Composable useDarkMode:**

```typescript
import { useDarkMode } from '@/composables/useDarkMode'

const { isDark, toggle, enable, disable } = useDarkMode()

// Toggle dark mode
toggle()
```

**Uso en Componentes:**

```html
<div class="bg-white dark:bg-gray-800 text-gray-900 dark:text-gray-100">
  Contenido que se adapta al dark mode
</div>
```

### Clases CSS Personalizadas

Consulta `STYLES.md` para la documentación completa de estilos personalizados:

- Badges: `.badge-target-raised`, `.badge-action-buy`, etc.
- Cards: `.card-hover`, `.card-clickable`
- Tablas: `.table-row-hover`
- Animaciones: `.fade-in`, `.slide-up`, `.slide-down`

### Diseño Responsive

Breakpoints de Tailwind:

- **sm**: 640px (móvil grande)
- **md**: 768px (tablet)
- **lg**: 1024px (desktop)
- **xl**: 1280px (desktop grande)
- **2xl**: 1536px (desktop extra grande)

---

## 💻 Desarrollo

### Composables

Funciones reutilizables con lógica reactiva:

#### `useDarkMode()`

Maneja el modo oscuro con persistencia en localStorage.

```typescript
const { isDark, toggle, enable, disable } = useDarkMode()
```

#### `useSearch(delay, initialValue)`

Búsqueda con debounce automático.

```typescript
const {
  searchTerm,           // ref inmediato
  debouncedSearchTerm,  // ref con debounce
  setSearchTerm,
  clearSearch,
  isSearching
} = useSearch(300)
```

#### `usePagination(options)`

Lógica completa de paginación.

```typescript
const pagination = usePagination({
  totalItems: 100,
  pageSize: 20,
  initialPage: 1
})

// Usar
pagination.nextPage()
pagination.goToPage(5)
const currentItems = items.slice(
  pagination.paginationInfo.value.startIndex,
  pagination.paginationInfo.value.endIndex
)
```

### Utilidades

Funciones helper puras sin estado:

#### Formatters (`utils/formatters.ts`)

```typescript
import { formatDate, formatCurrency, formatPercentage } from '@/utils'

formatDate('2024-01-15')           // "15 de enero de 2024, 00:00"
formatCurrency(123.45, 'USD')      // "$123.45"
formatPercentage(0.156)            // "15.60%"
```

#### Calculations (`utils/calculations.ts`)

```typescript
import { calculatePercentageChange, getTrend } from '@/utils'

calculatePercentageChange(100, 150)  // 50
getTrend(100, 150)                   // 'positive'
```

### Tipos TypeScript

Todos los tipos están en `src/types/`:

```typescript
import type { Stock, SortField, LoadingState } from '@/types/stock'

const stock: Stock = {
  id: '1',
  ticker: 'AAPL',
  company_name: 'Apple Inc.',
  // ...
}
```

---

## ✅ Buenas Prácticas

### 1. Composición API

Siempre usar `<script setup>` para mejor performance y DX:

```vue
<script setup lang="ts">
import { ref, computed } from 'vue'

const count = ref(0)
const doubleCount = computed(() => count.value * 2)
</script>
```

### 2. TypeScript

Tipar todo explícitamente:

```typescript
// ✅ Bien
const stocks = ref<Stock[]>([])
const handleClick = (id: string): void => { }

// ❌ Evitar
const stocks = ref([])
const handleClick = (id) => { }
```

### 3. Imports

Usar alias `@/` para imports absolutos:

```typescript
// ✅ Bien
import { BaseButton } from '@/components/common'
import { useStockStore } from '@/stores/stockStore'

// ❌ Evitar
import { BaseButton } from '../../components/common'
```

### 4. Reactividad

Usar `ref` para valores primitivos y `reactive` para objetos:

```typescript
const count = ref(0)              // ✅ Primitivo
const user = reactive({           // ✅ Objeto
  name: 'John',
  age: 30
})
```

### 5. Componentes

- Mantener componentes pequeños y enfocados
- Usar props para datos de entrada
- Emitir eventos para comunicación hacia arriba
- Documentar props y eventos con comentarios

```vue
<script setup lang="ts">
/**
 * Props del componente
 */
interface Props {
  /** Título del card */
  title: string
  /** Si el card es clickeable */
  clickable?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  clickable: false
})

/**
 * Eventos emitidos
 */
const emit = defineEmits<{
  /** Emitido cuando se hace click en el card */
  click: []
}>()
</script>
```

### 6. Performance

- Usar `v-memo` para listas grandes
- Lazy loading de componentes con `defineAsyncComponent`
- Debounce en búsquedas y operaciones costosas
- Computed en lugar de methods cuando sea posible

---

## 🧪 Testing

El proyecto usa **Vitest** para testing unitario y de componentes, con **Happy DOM** para simular el entorno del navegador.

### Ejecutar Tests

```bash
# Ejecutar todos los tests una vez
npm run test:run

# Ejecutar tests en modo watch (se re-ejecutan al guardar cambios)
npm run test

# Ejecutar tests con reporte de cobertura
npm run test:coverage
```

### Estructura de Tests

Los tests se encuentran en carpetas `__tests__` junto a los archivos que testean:

```
src/
├── components/
│   └── recommendations/
│       ├── RecommendationBadge.vue
│       └── __tests__/
│           └── RecommendationBadge.test.ts
├── services/
│   ├── recommendationService.ts
│   └── __tests__/
│       └── recommendationService.test.ts
└── stores/
    ├── recommendationStore.ts
    └── __tests__/
        └── recommendationStore.test.ts
```

### Ejemplo de Test de Componente

```typescript
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import RecommendationBadge from '../RecommendationBadge.vue'

describe('RecommendationBadge', () => {
  it('renders Strong Buy badge correctly', () => {
    const wrapper = mount(RecommendationBadge, {
      props: {
        recommendation: 'Strong Buy'
      }
    })

    expect(wrapper.text()).toBe('Strong Buy')
    expect(wrapper.classes()).toContain('badge-strong-buy')
  })
})
```

### Ejemplo de Test de Store

```typescript
import { setActivePinia, createPinia } from 'pinia'
import { describe, it, expect, beforeEach } from 'vitest'
import { useRecommendationStore } from '../recommendationStore'

describe('RecommendationStore', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('initializes with correct default values', () => {
    const store = useRecommendationStore()

    expect(store.recommendations).toEqual([])
    expect(store.filters.limit).toBe(10)
    expect(store.filters.min_score).toBe(5.0)
  })
})
```

### Coverage

Los tests de cobertura generan un reporte HTML en `coverage/index.html` que puedes abrir en el navegador para ver detalles sobre qué código está cubierto por tests.

---

## 📚 Recursos Adicionales

### Documentación

- [Vue 3 Docs](https://vuejs.org/)
- [TypeScript Docs](https://www.typescriptlang.org/)
- [Pinia Docs](https://pinia.vuejs.org/)
- [Tailwind CSS v4 Docs](https://tailwindcss.com/)
- [Vue Router Docs](https://router.vuejs.org/)

### Archivos de Documentación

- `STYLES.md` - Guía completa de estilos y diseño
- `docs/fases/02-frontend-ui.md` - Plan completo de la fase frontend

---

## 🤝 Contribución

Este es un proyecto educativo. Los comentarios en el código están en español para facilitar el aprendizaje.

---

## 📄 Licencia

Este proyecto es parte de un desafío técnico educativo.

---

## 🔐 Variables de Entorno

El frontend utiliza variables de entorno para configuración. Crea un archivo `.env` en la raíz del proyecto frontend basándote en `.env.example`:

```bash
# Copiar archivo de ejemplo
cp .env.example .env

# Editar con tus valores
# .env
VITE_API_URL=http://localhost:8080/api
```

Variables disponibles:

| Variable | Descripción | Valor por defecto | Requerida |
|----------|-------------|-------------------|-----------|
| `VITE_API_URL` | URL completa del backend API (incluye `/api`) | `http://localhost:8080/api` | ✅ |

**Nota**: Las variables de entorno en Vite deben empezar con `VITE_` para ser accesibles en el cliente.

**Uso en código:**

```typescript
import { env } from '@/utils/env'

const apiUrl = env.API_URL // Lee VITE_API_URL
```

---

## 🚀 Deployment

### Build para Producción

```bash
# 1. Instalar dependencias
npm install

# 2. Configurar variables de entorno
echo "VITE_API_URL=https://tu-api.com/api" > .env

# 3. Generar build
npm run build

# 4. Los archivos estarán en dist/
# Puedes servir esta carpeta con cualquier servidor estático
```

### Servir con Docker

El proyecto incluye `Dockerfile` optimizado con multi-stage build:

```bash
# Build de imagen
docker build -t stock-frontend .

# Ejecutar contenedor
docker run -p 80:80 stock-frontend
```

### Deployment en servicios populares

**Netlify / Vercel:**
```bash
# Build command
npm run build

# Publish directory
dist
```

**Nginx:**
```nginx
server {
  listen 80;
  root /usr/share/nginx/html;
  index index.html;

  location / {
    try_files $uri $uri/ /index.html;
  }
}
```

---

## 🐛 Troubleshooting

### Error: "Cannot connect to backend"
- Verifica que `VITE_API_URL` esté configurado correctamente en `.env`
- Asegúrate que el backend esté corriendo en la URL especificada
- Revisa que el backend acepte CORS desde el origen del frontend
- Confirma que la URL incluya `/api` al final (ej: `http://localhost:8080/api`)

### Error: "Failed to fetch"
- Revisa la consola del navegador para más detalles
- Verifica que el backend esté accesible desde la red
- Comprueba configuración de CORS en el backend

### Hot reload no funciona
- Reinicia el servidor de desarrollo: `npm run dev`
- Limpia caché de node_modules: `rm -rf node_modules && npm install`
- Verifica que no haya errores de TypeScript: `vue-tsc --noEmit`

### Tests fallan
- Asegúrate que todas las dependencias estén instaladas: `npm install`
- Limpia caché de Vitest: `npx vitest run --clearCache`
- Revisa que los mocks estén correctamente configurados

---

## 📝 Notas de Desarrollo

- **Comentarios**: Los comentarios en el código están en español para facilitar el aprendizaje
- **Nomenclatura**: Variables y funciones en inglés (estándar de la industria)
- **Idioma de UI**: Interfaz en español para usuarios finales
- **TypeScript**: Proyecto 100% tipado - todos los archivos `.ts` y `.vue` con `<script setup lang="ts">`

---

## 🤝 Contribución

Este es un proyecto educativo. Cuando contribuyas:

1. Mantén los comentarios en español
2. Sigue las convenciones de TypeScript
3. Agrega tests para nuevas funcionalidades
4. Documenta componentes con JSDoc
5. Usa Composition API (`<script setup>`)

---

## 📄 Licencia

Este proyecto es parte de un desafío técnico educativo.

---

**Última actualización**: 2026-01-13
**Versión**: 2.0
**Stack**: Vue 3.5 + TypeScript 5.9 + Vite 7 + Pinia 3 + Tailwind 4
