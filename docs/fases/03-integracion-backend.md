# Fase 3: Integración Frontend con Backend API

## Objetivo

Integrar el frontend Vue 3 con el backend Go + Gin, reemplazando los datos mock por llamadas reales a la API REST. Implementar manejo robusto de errores, estados de loading reales, y asegurar una experiencia de usuario fluida.

---

## Stack Tecnológico

### Frontend
- **Vue 3** con Composition API
- **TypeScript** para type safety
- **Axios** para llamadas HTTP
- **Pinia** para estado global

### Backend
- **Go 1.21+** con Gin framework
- **PostgreSQL/CockroachDB** para base de datos
- **API REST** con paginación

---

## Arquitectura de Integración

```
┌─────────────────────────────────────────┐
│         FRONTEND (Vue 3)                │
│                                         │
│  ┌───────────────────────────────────┐ │
│  │   COMPONENTS (UI Layer)           │ │
│  │   - HomeView                      │ │
│  │   - StockDetailView               │ │
│  │   - StocksTable, etc.             │ │
│  └──────────────┬────────────────────┘ │
│                 │                       │
│  ┌──────────────▼────────────────────┐ │
│  │   PINIA STORE (State Management)  │ │
│  │   - stockStore                    │ │
│  │   - Actions llaman a Services     │ │
│  └──────────────┬────────────────────┘ │
│                 │                       │
│  ┌──────────────▼────────────────────┐ │
│  │   SERVICES (API Layer)            │ │
│  │   - stockService.ts               │ │
│  │   - Axios instance configurado    │ │
│  └──────────────┬────────────────────┘ │
└─────────────────┼────────────────────┘
                  │ HTTP Requests
                  │ (GET, POST, etc.)
┌─────────────────▼────────────────────┐
│         BACKEND (Go + Gin)            │
│                                       │
│  ┌───────────────────────────────┐   │
│  │   API ROUTES                  │   │
│  │   GET  /api/stocks            │   │
│  │   GET  /api/stocks/:id        │   │
│  │   POST /api/sync              │   │
│  └──────────────┬────────────────┘   │
│                 │                     │
│  ┌──────────────▼────────────────┐   │
│  │   HANDLERS                    │   │
│  │   - GetStocks()               │   │
│  │   - GetStockByID()            │   │
│  └──────────────┬────────────────┘   │
│                 │                     │
│  ┌──────────────▼────────────────┐   │
│  │   DATABASE (CockroachDB)      │   │
│  │   - 2,263 stocks              │   │
│  └───────────────────────────────┘   │
└───────────────────────────────────────┘
```

---

## Fase 3.1: Configuración de Axios

### Objetivo
Configurar cliente HTTP Axios con interceptors, manejo de errores, y tipos TypeScript.

### Tareas

1. **Crear instancia de Axios configurada**
2. **Implementar interceptors de request**
3. **Implementar interceptors de response**
4. **Configurar baseURL desde variables de entorno**
5. **Implementar manejo centralizado de errores**

### Archivos a Crear

```
frontend/src/
├── services/
│   ├── api.ts              # Instancia de Axios configurada
│   ├── stockService.ts     # Servicio de stocks
│   └── index.ts            # Barrel export
└── types/
    └── api.ts              # Tipos para requests/responses API
```

### Archivo: `services/api.ts`

```typescript
/**
 * Configuración de Axios para llamadas HTTP
 *
 * Este archivo crea y configura la instancia principal de Axios
 * que se usará en todos los servicios de la aplicación.
 *
 * CONCEPTOS:
 * - Axios: Cliente HTTP basado en promesas
 * - Interceptors: Middleware para requests/responses
 * - baseURL: URL base del backend
 */

import axios, {
  AxiosInstance,
  AxiosError,
  AxiosResponse,
  InternalAxiosRequestConfig
} from 'axios'

/**
 * Configuración de la URL base del backend
 *
 * Usa variable de entorno VITE_API_BASE_URL
 * Si no existe, usa localhost:8080 por defecto
 */
const BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'

/**
 * Crear instancia de Axios con configuración base
 */
const api: AxiosInstance = axios.create({
  baseURL: BASE_URL,
  timeout: 10000, // 10 segundos
  headers: {
    'Content-Type': 'application/json',
  },
})

/**
 * Request Interceptor
 *
 * Se ejecuta antes de cada request HTTP
 * Útil para:
 * - Agregar tokens de autenticación (futura implementación)
 * - Logging de requests
 * - Modificar headers
 */
api.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    // Log en desarrollo
    if (import.meta.env.DEV) {
      console.log(`🚀 [API Request] ${config.method?.toUpperCase()} ${config.url}`)
    }

    // Aquí se podrían agregar headers de autenticación
    // const token = localStorage.getItem('token')
    // if (token) {
    //   config.headers.Authorization = `Bearer ${token}`
    // }

    return config
  },
  (error: AxiosError) => {
    console.error('❌ [Request Error]', error)
    return Promise.reject(error)
  }
)

/**
 * Response Interceptor
 *
 * Se ejecuta después de cada response HTTP
 * Útil para:
 * - Logging de responses
 * - Manejo centralizado de errores
 * - Transformación de datos
 */
api.interceptors.response.use(
  (response: AxiosResponse) => {
    // Log en desarrollo
    if (import.meta.env.DEV) {
      console.log(`✅ [API Response] ${response.config.url}`, response.data)
    }
    return response
  },
  (error: AxiosError) => {
    // Log de errores
    console.error('❌ [Response Error]', error.message)

    // Manejo de errores específicos
    if (error.response) {
      // Error con respuesta del servidor (4xx, 5xx)
      const status = error.response.status
      const message = error.response.data?.message || error.message

      switch (status) {
        case 400:
          console.error('Bad Request:', message)
          break
        case 401:
          console.error('Unauthorized:', message)
          // Redirigir a login (futura implementación)
          break
        case 403:
          console.error('Forbidden:', message)
          break
        case 404:
          console.error('Not Found:', message)
          break
        case 500:
          console.error('Internal Server Error:', message)
          break
        default:
          console.error(`Error ${status}:`, message)
      }
    } else if (error.request) {
      // Request enviado pero no hay respuesta (timeout, network error)
      console.error('Network Error: No response received')
    } else {
      // Error al configurar el request
      console.error('Request Setup Error:', error.message)
    }

    return Promise.reject(error)
  }
)

export default api
```

### Archivo: `services/stockService.ts`

```typescript
/**
 * Servicio de Stocks
 *
 * Este archivo contiene todas las funciones para interactuar
 * con la API de stocks del backend.
 *
 * PRINCIPIO: Separation of Concerns
 * - Los componentes NO llaman directamente a Axios
 * - Los componentes llaman al Store
 * - El Store llama a este Service
 * - Este Service usa la instancia de Axios
 */

import api from './api'
import type { Stock } from '@/types/stock'
import type { ApiResponse, PaginatedApiResponse } from '@/types/api'

/**
 * Interfaz para parámetros de búsqueda de stocks
 */
export interface GetStocksParams {
  page?: number           // Número de página (default: 1)
  pageSize?: number       // Items por página (default: 20)
  search?: string         // Término de búsqueda (ticker o company)
  sortBy?: string         // Campo de ordenamiento
  sortOrder?: 'asc' | 'desc'  // Orden
}

/**
 * Obtener lista de stocks con paginación
 *
 * @param params - Parámetros de consulta (página, búsqueda, etc.)
 * @returns Promise con datos paginados de stocks
 *
 * @example
 * const result = await getStocks({ page: 1, pageSize: 20, search: 'AAPL' })
 */
export async function getStocks(
  params: GetStocksParams = {}
): Promise<PaginatedApiResponse<Stock>> {
  const response = await api.get<PaginatedApiResponse<Stock>>('/api/stocks', {
    params: {
      page: params.page || 1,
      page_size: params.pageSize || 20,
      search: params.search || '',
      sort_by: params.sortBy || 'published_at',
      sort_order: params.sortOrder || 'desc',
    },
  })

  return response.data
}

/**
 * Obtener un stock específico por ID
 *
 * @param id - ID del stock
 * @returns Promise con datos del stock
 *
 * @example
 * const stock = await getStockById('123')
 */
export async function getStockById(id: string): Promise<Stock> {
  const response = await api.get<ApiResponse<Stock>>(`/api/stocks/${id}`)
  return response.data.data
}

/**
 * Sincronizar stocks desde la API externa
 *
 * Esta función dispara la sincronización manual de stocks
 * desde la API de Cliente ABC al backend.
 *
 * @returns Promise con resultado de sincronización
 */
export async function syncStocks(): Promise<{ message: string; count: number }> {
  const response = await api.post<ApiResponse<{ count: number }>>('/api/sync')
  return {
    message: response.data.message || 'Sincronización exitosa',
    count: response.data.data?.count || 0,
  }
}
```

### Archivo: `types/api.ts`

```typescript
/**
 * Tipos TypeScript para respuestas de la API
 *
 * Estos tipos definen la estructura de las respuestas
 * que devuelve el backend Go + Gin.
 */

/**
 * Respuesta estándar de la API
 *
 * El backend siempre responde con este formato:
 * {
 *   "success": true,
 *   "message": "...",
 *   "data": { ... }
 * }
 */
export interface ApiResponse<T> {
  success: boolean
  message?: string
  data: T
}

/**
 * Respuesta paginada de la API
 *
 * Incluye datos + información de paginación
 */
export interface PaginatedApiResponse<T> {
  success: boolean
  message?: string
  data: T[]
  pagination: {
    page: number
    page_size: number
    total_count: number
    total_pages: number
    has_next_page: boolean
    has_prev_page: boolean
  }
}

/**
 * Error de la API
 *
 * Estructura de error cuando algo falla
 */
export interface ApiError {
  success: false
  message: string
  error?: string
}
```

### Archivo: `.env.development`

```env
# URL del backend en desarrollo
VITE_API_BASE_URL=http://localhost:8080
```

### Archivo: `.env.production`

```env
# URL del backend en producción
VITE_API_BASE_URL=https://api.production-domain.com
```

---

## Fase 3.2: Actualización del Pinia Store

### Objetivo
Actualizar `stockStore` para usar el servicio de API real en lugar de datos mock.

### Tareas

1. **Reemplazar importación de mock data por servicio API**
2. **Actualizar action fetchStocks() para llamar a getStocks()**
3. **Actualizar action fetchStockById() para llamar a getStockById()**
4. **Implementar manejo de errores robusto**
5. **Actualizar estados de loading**
6. **Implementar retry logic (opcional)**

### Archivo: `stores/stockStore.ts` (Actualizado)

```typescript
// ANTES (Mock)
import stocksData from '@/mock/stocks.json'

// DESPUÉS (API Real)
import { getStocks, getStockById } from '@/services/stockService'
import type { GetStocksParams } from '@/services/stockService'

// ... resto del código del store ...

/**
 * Action: Obtener stocks desde el backend
 *
 * Esta action ahora llama al backend real en lugar de usar mock data
 */
async fetchStocks() {
  // Cambiar estado a loading
  this.loadingState = 'loading'
  this.error = null

  try {
    // Llamar al servicio API con parámetros actuales
    const params: GetStocksParams = {
      page: this.currentPage,
      pageSize: this.pageSize,
      search: this.searchTerm,
      sortBy: this.sortBy,
      sortOrder: this.sortOrder,
    }

    // Obtener datos del backend
    const response = await getStocks(params)

    // Actualizar estado con datos reales
    this.stocks = response.data
    this.totalCount = response.pagination.total_count
    this.loadingState = 'success'
  } catch (error: any) {
    // Manejo de errores
    this.loadingState = 'error'
    this.error = error.response?.data?.message || error.message || 'Error al cargar stocks'
    console.error('Error fetching stocks:', error)
  }
},

/**
 * Action: Obtener stock por ID desde el backend
 */
async fetchStockById(id: string) {
  this.loadingState = 'loading'
  this.error = null
  this.currentStock = null

  try {
    // Llamar al servicio API
    const stock = await getStockById(id)

    // Actualizar estado
    this.currentStock = stock
    this.loadingState = 'success'
  } catch (error: any) {
    this.loadingState = 'error'
    this.error = error.response?.data?.message || 'Stock no encontrado'
    console.error('Error fetching stock by ID:', error)
  }
},
```

### Cambios en Getters

Los getters ya NO necesitan filtrar/ordenar/paginar en el cliente,
porque el backend ya lo hace:

```typescript
// ANTES: Filtrado en el cliente
get searchedStocks(): Stock[] {
  if (!this.searchTerm) return this.stocks
  return this.stocks.filter(/* ... */)
}

// DESPUÉS: El backend ya filtra
// Ya no necesitamos estos getters (o los simplificamos)
get paginatedStocks(): Stock[] {
  // El backend ya envía solo los datos de la página actual
  return this.stocks
}
```

---

## Fase 3.3: Actualización de Componentes

### Objetivo
Actualizar componentes para manejar estados de loading reales y errores de API.

### Tareas

1. **Actualizar HomeView para usar datos reales**
2. **Actualizar StockDetailView para usar datos reales**
3. **Implementar estados de loading**
4. **Implementar estados de error con retry**
5. **Actualizar paginación para usar datos del backend**

### Archivo: `views/HomeView.vue` (Actualizado)

```vue
<script setup lang="ts">
import { useStockStore } from '@/stores/stockStore'
import { onMounted, watch } from 'vue'
import { LoadingSpinner, EmptyState } from '@/components/common'
import {
  StocksSearchBar,
  StocksSortControls,
  StocksStats,
  StocksTable
} from '@/components/stocks'

const stockStore = useStockStore()

/**
 * Cargar stocks al montar el componente
 */
onMounted(() => {
  stockStore.fetchStocks()
})

/**
 * Recargar cuando cambian filtros o paginación
 *
 * Concepto: Watchers reactivos
 * - watch() observa cambios en valores reactivos
 * - Cuando cambian, ejecuta la función callback
 */
watch(
  () => [stockStore.currentPage, stockStore.searchTerm, stockStore.sortBy, stockStore.sortOrder],
  () => {
    // Re-fetch cuando cambian estos valores
    stockStore.fetchStocks()
  }
)

/**
 * Manejadores de eventos
 */
const handleSearch = (term: string) => {
  stockStore.setSearchTerm(term)
  // No necesitamos fetchStocks() aquí porque el watcher lo hace
}

const handleSortChange = (field: string) => {
  stockStore.setSorting(field)
  // No necesitamos fetchStocks() aquí porque el watcher lo hace
}

const handlePageChange = (page: number) => {
  stockStore.goToPage(page)
  // No necesitamos fetchStocks() aquí porque el watcher lo hace
}

const handleRetry = () => {
  stockStore.fetchStocks()
}
</script>

<template>
  <div class="container mx-auto px-4 py-8">
    <h1 class="text-3xl font-bold text-gray-900 dark:text-gray-100 mb-8">
      Stocks Information
    </h1>

    <!-- Barra de búsqueda -->
    <StocksSearchBar
      :model-value="stockStore.searchTerm"
      @update:model-value="handleSearch"
      class="mb-6"
    />

    <!-- Controles de ordenamiento -->
    <StocksSortControls
      :current-sort-by="stockStore.sortBy"
      :current-sort-order="stockStore.sortOrder"
      @sort-change="handleSortChange"
      class="mb-6"
    />

    <!-- Estado: Loading -->
    <div v-if="stockStore.loadingState === 'loading'" class="py-20">
      <LoadingSpinner size="large" />
      <p class="text-center mt-4 text-gray-600 dark:text-gray-400">
        Cargando stocks desde el servidor...
      </p>
    </div>

    <!-- Estado: Error -->
    <div v-else-if="stockStore.loadingState === 'error'" class="py-20">
      <EmptyState
        title="Error al cargar stocks"
        :description="stockStore.error || 'Ocurrió un error inesperado'"
      >
        <template #actions>
          <BaseButton variant="primary" @click="handleRetry">
            Reintentar
          </BaseButton>
        </template>
      </EmptyState>
    </div>

    <!-- Estado: Success -->
    <template v-else-if="stockStore.loadingState === 'success'">
      <!-- Estadísticas -->
      <StocksStats
        :total-stocks="stockStore.totalCount"
        :filtered-stocks="stockStore.stocks.length"
        :current-page-stocks="stockStore.stocks.length"
        class="mb-6"
      />

      <!-- Sin resultados -->
      <EmptyState
        v-if="stockStore.stocks.length === 0"
        title="No se encontraron stocks"
        description="Intenta con otro término de búsqueda"
        class="py-20"
      >
        <template #actions>
          <BaseButton @click="stockStore.reset()">
            Limpiar búsqueda
          </BaseButton>
        </template>
      </EmptyState>

      <!-- Tabla de stocks -->
      <template v-else>
        <StocksTable
          :stocks="stockStore.stocks"
          @stock-click="(id) => $router.push(`/stock/${id}`)"
        />

        <!-- Paginación -->
        <div class="mt-8 flex justify-center">
          <PaginationControls
            :current-page="stockStore.currentPage"
            :total-pages="stockStore.totalPages"
            @page-change="handlePageChange"
            @prev-page="stockStore.prevPage"
            @next-page="stockStore.nextPage"
          />
        </div>
      </template>
    </template>
  </div>
</template>
```

---

## Fase 3.4: Manejo Avanzado de Errores

### Objetivo
Implementar manejo robusto de errores con diferentes tipos y UI apropiada.

### Tareas

1. **Crear tipos de error específicos**
2. **Implementar componente ErrorDisplay**
3. **Implementar retry logic con exponential backoff**
4. **Implementar toast notifications (opcional)**

### Archivo: `utils/errorHandler.ts`

```typescript
/**
 * Utilidad para manejo centralizado de errores
 */

import { AxiosError } from 'axios'
import type { ApiError } from '@/types/api'

/**
 * Tipos de error de la aplicación
 */
export enum ErrorType {
  NETWORK = 'network',
  SERVER = 'server',
  VALIDATION = 'validation',
  NOT_FOUND = 'not_found',
  UNAUTHORIZED = 'unauthorized',
  UNKNOWN = 'unknown',
}

/**
 * Interfaz de error de aplicación
 */
export interface AppError {
  type: ErrorType
  message: string
  details?: string
  retryable: boolean
}

/**
 * Parsear error de Axios a AppError
 */
export function parseAxiosError(error: AxiosError<ApiError>): AppError {
  // Sin respuesta (timeout, network error)
  if (!error.response) {
    return {
      type: ErrorType.NETWORK,
      message: 'No se pudo conectar con el servidor',
      details: 'Verifica tu conexión a internet',
      retryable: true,
    }
  }

  const status = error.response.status
  const serverMessage = error.response.data?.message || error.message

  // Error 4xx - Cliente
  if (status >= 400 && status < 500) {
    if (status === 404) {
      return {
        type: ErrorType.NOT_FOUND,
        message: 'Recurso no encontrado',
        details: serverMessage,
        retryable: false,
      }
    }

    if (status === 401 || status === 403) {
      return {
        type: ErrorType.UNAUTHORIZED,
        message: 'No autorizado',
        details: serverMessage,
        retryable: false,
      }
    }

    return {
      type: ErrorType.VALIDATION,
      message: 'Datos inválidos',
      details: serverMessage,
      retryable: false,
    }
  }

  // Error 5xx - Servidor
  if (status >= 500) {
    return {
      type: ErrorType.SERVER,
      message: 'Error en el servidor',
      details: serverMessage,
      retryable: true,
    }
  }

  // Error desconocido
  return {
    type: ErrorType.UNKNOWN,
    message: 'Error inesperado',
    details: serverMessage,
    retryable: false,
  }
}
```

---

## Fase 3.5: Testing de Integración

### Objetivo
Verificar que la integración funcione correctamente end-to-end.

### Checklist de Testing

#### Backend Disponible
- [ ] Backend corriendo en http://localhost:8080
- [ ] Endpoint GET /api/stocks responde correctamente
- [ ] Endpoint GET /api/stocks/:id responde correctamente
- [ ] CORS configurado correctamente

#### Frontend
- [ ] Variable VITE_API_BASE_URL configurada
- [ ] Axios interceptors funcionan
- [ ] Servicio stockService funciona
- [ ] Store llama al servicio correctamente

#### Flujo Completo
- [ ] HomeView carga stocks del backend
- [ ] Búsqueda envía request al backend
- [ ] Ordenamiento envía request al backend
- [ ] Paginación envía request al backend
- [ ] Click en stock carga detalle del backend
- [ ] Estados de loading se muestran
- [ ] Errores se muestran correctamente
- [ ] Retry funciona

#### Casos de Error
- [ ] Backend apagado → Muestra error de network
- [ ] Stock inexistente → Muestra 404
- [ ] Timeout → Muestra error y permite retry
- [ ] Error 500 → Muestra error de servidor

---

## Fase 3.6: Optimizaciones

### Objetivo
Mejorar performance y experiencia de usuario.

### Tareas

1. **Implementar caching de requests**
2. **Implementar debounce en búsqueda**
3. **Implementar prefetching**
4. **Implementar infinite scroll (opcional)**
5. **Implementar service worker (opcional)**

### Caching con SWR (Stale-While-Revalidate)

```typescript
/**
 * Cache simple para requests
 */
interface CacheEntry<T> {
  data: T
  timestamp: number
}

class RequestCache {
  private cache = new Map<string, CacheEntry<any>>()
  private ttl = 5 * 60 * 1000 // 5 minutos

  get<T>(key: string): T | null {
    const entry = this.cache.get(key)
    if (!entry) return null

    // Verificar si expiró
    if (Date.now() - entry.timestamp > this.ttl) {
      this.cache.delete(key)
      return null
    }

    return entry.data
  }

  set<T>(key: string, data: T): void {
    this.cache.set(key, {
      data,
      timestamp: Date.now(),
    })
  }

  clear(): void {
    this.cache.clear()
  }
}

export const requestCache = new RequestCache()
```

---

## Criterios de Éxito - Fase 3

### Funcionalidad
- ✅ Frontend consume API real del backend
- ✅ Búsqueda funciona con backend
- ✅ Ordenamiento funciona con backend
- ✅ Paginación funciona con backend
- ✅ Vista de detalle carga desde backend
- ✅ Estados de loading reales funcionan
- ✅ Manejo de errores robusto

### Performance
- ✅ Requests optimizados (debounce, caching)
- ✅ Loading states suaves
- ✅ No hay flickering
- ✅ Transiciones funcionan con async data

### Código
- ✅ Separación de responsabilidades (Service, Store, Components)
- ✅ TypeScript sin errores
- ✅ Manejo de errores tipado
- ✅ Código documentado

### Testing
- ✅ Todos los flujos funcionan end-to-end
- ✅ Casos de error manejados
- ✅ Retry logic funciona
- ✅ Performance aceptable

---

## Orden de Implementación

### Paso 1: Configuración Base
1. Crear `.env.development` y `.env.production`
2. Crear `services/api.ts` con Axios configurado
3. Crear `types/api.ts` con tipos de respuesta

### Paso 2: Servicio de API
1. Crear `services/stockService.ts`
2. Implementar `getStocks()`
3. Implementar `getStockById()`
4. Crear barrel export `services/index.ts`

### Paso 3: Actualizar Store
1. Reemplazar import de mock por service
2. Actualizar `fetchStocks()` action
3. Actualizar `fetchStockById()` action
4. Simplificar getters (backend hace filtrado/paginación)
5. Implementar manejo de errores

### Paso 4: Actualizar Componentes
1. Actualizar `HomeView.vue` con watchers
2. Actualizar `StockDetailView.vue`
3. Agregar estados de loading
4. Agregar estados de error con retry

### Paso 5: Testing
1. Verificar backend corriendo
2. Probar flujo completo
3. Probar casos de error
4. Optimizar performance

### Paso 6: Refinamiento
1. Implementar caching (opcional)
2. Mejorar UX (skeletons, optimistic updates)
3. Documentar cambios
4. Crear guía de deployment

---

## Notas Importantes

1. **CORS**: Asegurar que el backend tenga CORS configurado para `http://localhost:5173`
2. **Variables de Entorno**: NO commitear `.env.local` con datos sensibles
3. **Error Handling**: Siempre mostrar mensajes user-friendly, no técnicos
4. **Loading States**: Mostrar feedback visual en todas las operaciones async
5. **TypeScript**: Mantener tipado estricto en toda la integración
6. **Console Logs**: Solo en desarrollo, remover en producción

---

## Próxima Fase (Fase 4)

Después de completar la integración:
- Deployment del frontend
- Deployment del backend
- CI/CD pipeline
- Monitoring y logging
- Performance optimization avanzada

---

**Fecha de creación**: 2026-01-04
**Autor**: Claude Code Assistant
**Versión**: 1.0
