# Fase 2: Frontend - Construcción de UI (Sin Integración API)

## Objetivo
Construir la interfaz de usuario completa usando Vue 3, TypeScript, Tailwind CSS y Pinia, con datos mockeados para desarrollo y testing, **sin integración con el backend**.

---

## Stack Tecnológico

- **Framework**: Vue 3 (Composition API + `<script setup>`)
- **Lenguaje**: TypeScript
- **Build Tool**: Vite
- **Estilos**: Tailwind CSS
- **State Management**: Pinia
- **Componentes**: Modulares y reutilizables
- **Datos**: Mock data (JSON estático)

---

## Fase 2.1: Configuración Inicial del Proyecto

### Tareas:
1. Crear proyecto Vue 3 con Vite y TypeScript
2. Instalar y configurar Tailwind CSS
3. Instalar Pinia para state management
4. Configurar estructura de carpetas
5. Configurar Vue Router (rutas básicas)
6. Crear layout base con header y contenedor principal

### Estructura de carpetas:
```
frontend/
├── public/
├── src/
│   ├── assets/          # Imágenes, iconos, fuentes
│   ├── components/      # Componentes reutilizables
│   │   ├── common/      # Botones, inputs, cards, etc.
│   │   ├── layout/      # Header, Footer, Sidebar
│   │   └── stocks/      # Componentes específicos de stocks
│   ├── views/           # Páginas/Vistas principales
│   ├── stores/          # Pinia stores
│   ├── types/           # Tipos TypeScript
│   ├── composables/     # Composables reutilizables
│   ├── utils/           # Funciones helper
│   ├── mock/            # Datos mock para desarrollo
│   ├── router/          # Configuración de rutas
│   ├── App.vue
│   └── main.ts
├── index.html
├── package.json
├── tsconfig.json
├── vite.config.ts
└── tailwind.config.js
```

### Archivos de configuración:
- `vite.config.ts` - Configuración de Vite
- `tailwind.config.js` - Configuración de Tailwind
- `tsconfig.json` - Configuración de TypeScript

---

## Fase 2.2: Definición de Tipos TypeScript

### Tareas:
1. Crear interfaces para Stock
2. Crear tipos para paginación
3. Crear tipos para filtros y búsqueda
4. Crear tipos para estado de la aplicación

### Archivos:
- `src/types/stock.ts` - Tipos relacionados con stocks
- `src/types/pagination.ts` - Tipos de paginación
- `src/types/common.ts` - Tipos comunes

### Ejemplo de tipos:
```typescript
// src/types/stock.ts
export interface Stock {
  id: string;
  ticker: string;
  company_name: string;
  target_from: number;
  target_to: number;
  action: string;
  rating_prior: string;
  rating_current: string;
  published_at: string;
  external_id: string;
  created_at: string;
  updated_at: string;
}

export interface PaginatedResponse<T> {
  data: T[];
  pagination: {
    page: number;
    pageSize: number;
    totalCount: number;
    totalPages: number;
    hasNextPage: boolean;
    hasPrevPage: boolean;
  };
}
```

---

## Fase 2.3: Datos Mock (JSON Estático)

### Tareas:
1. Crear archivo con 50-100 stocks de ejemplo
2. Crear funciones helper para simular paginación
3. Crear funciones helper para simular filtrado
4. Crear funciones helper para simular búsqueda

### Archivos:
- `src/mock/stocks.json` - Datos mock de stocks
- `src/mock/stocksHelper.ts` - Funciones para manipular mock data

### Funcionalidades mock:
- Paginación simulada (slice de array)
- Filtrado por ticker simulado
- Búsqueda por company name simulada
- Ordenamiento simulado

---

## Fase 2.4: Pinia Store para Stocks

### Tareas:
1. Crear store principal de stocks
2. Implementar estado (stocks, loading, error, pagination)
3. Implementar getters (stocks filtrados, estadísticas)
4. Implementar actions (cargar stocks mock, filtrar, paginar)

### Archivos:
- `src/stores/stockStore.ts` - Store principal de stocks

### Estado del store:
```typescript
interface StockState {
  stocks: Stock[];
  filteredStocks: Stock[];
  currentPage: number;
  pageSize: number;
  totalCount: number;
  searchTerm: string;
  sortBy: 'ticker' | 'company_name' | 'published_at';
  sortOrder: 'asc' | 'desc';
  loading: boolean;
  error: string | null;
}
```

---

## Fase 2.5: Componentes Comunes Reutilizables

### Tareas:
1. **Button Component** - Botón reutilizable con variantes
2. **Input Component** - Input de búsqueda con debounce
3. **Card Component** - Tarjeta genérica
4. **Badge Component** - Para ratings y acciones
5. **Pagination Component** - Controles de paginación
6. **Loading Spinner** - Indicador de carga
7. **EmptyState Component** - Para cuando no hay datos

### Archivos:
- `src/components/common/BaseButton.vue`
- `src/components/common/SearchInput.vue`
- `src/components/common/BaseCard.vue`
- `src/components/common/BaseBadge.vue`
- `src/components/common/PaginationControls.vue`
- `src/components/common/LoadingSpinner.vue`
- `src/components/common/EmptyState.vue`

### Características:
- Componentes 100% documentados con comentarios en español
- Props tipadas con TypeScript
- Emits tipados
- Slots para flexibilidad
- Tailwind CSS para estilos

---

## Fase 2.6: Layout y Navegación

### Tareas:
1. Crear Header con logo y título
2. Crear MainLayout con header y slot para contenido
3. Configurar Vue Router con rutas básicas
4. Crear página 404

### Archivos:
- `src/components/layout/AppHeader.vue`
- `src/components/layout/MainLayout.vue`
- `src/router/index.ts`
- `src/views/NotFound.vue`

### Rutas:
- `/` - Página principal (lista de stocks)
- `/stock/:id` - Detalle de stock
- `/*` - 404 Not Found

---

## Fase 2.7: Vista Principal - Lista de Stocks

### Tareas:
1. Crear vista principal de stocks
2. Implementar barra de búsqueda
3. Implementar controles de ordenamiento
4. Implementar tabla responsive de stocks
5. Implementar paginación
6. Mostrar estadísticas (total de stocks)

### Archivos:
- `src/views/StocksList.vue`
- `src/components/stocks/StocksTable.vue`
- `src/components/stocks/StocksSearchBar.vue`
- `src/components/stocks/StocksSortControls.vue`
- `src/components/stocks/StocksStats.vue`

### Funcionalidades:
- **Búsqueda**: Por ticker o company name (debounce 300ms)
- **Ordenamiento**: Por ticker, company name, published_at
- **Paginación**: 20 stocks por página
- **Tabla responsive**: Mobile-first design
- **Loading states**: Skeleton loaders
- **Empty states**: Cuando no hay resultados

---

## Fase 2.8: Componente de Tabla de Stocks

### Tareas:
1. Crear tabla responsive
2. Implementar filas con hover effect
3. Mostrar badges para ratings y acciones
4. Formatear fechas y números
5. Hacer tabla clickeable para ir a detalle
6. Versión mobile: Cards en lugar de tabla

### Archivos:
- `src/components/stocks/StocksTable.vue`
- `src/components/stocks/StockRow.vue`
- `src/components/stocks/StockCard.vue` (versión mobile)

### Columnas de la tabla:
- Ticker
- Company Name
- Target From → Target To
- Action
- Rating (Prior → Current)
- Published Date

---

## Fase 2.9: Vista de Detalle de Stock

### Tareas:
1. Crear página de detalle
2. Mostrar toda la información del stock
3. Botón de "Volver" a la lista
4. Diseño con cards informativos
5. Formato de fechas y números mejorado

### Archivos:
- `src/views/StockDetail.vue`
- `src/components/stocks/StockDetailCard.vue`

### Secciones del detalle:
- **Header**: Ticker y Company Name
- **Price Targets**: From → To con variación porcentual
- **Ratings**: Prior → Current
- **Action**: Badge con la acción
- **Metadata**: Fechas de publicación, creación, actualización
- **External ID**: Para referencia

---

## Fase 2.10: Utilidades y Helpers

### Tareas:
1. Crear helper para formatear fechas
2. Crear helper para formatear números/moneda
3. Crear helper para calcular variación porcentual
4. Crear composable para manejo de búsqueda (debounce)
5. Crear composable para paginación

### Archivos:
- `src/utils/formatters.ts` - Formateo de datos
- `src/utils/calculations.ts` - Cálculos (porcentajes, etc.)
- `src/composables/useSearch.ts` - Composable de búsqueda
- `src/composables/usePagination.ts` - Composable de paginación

---

## Fase 2.11: Estilos y Diseño

### Tareas:
1. Configurar paleta de colores en Tailwind
2. Definir componentes de diseño (espaciado, bordes, sombras)
3. Crear estilos para badges según tipo de acción
4. Implementar dark mode (opcional)
5. Asegurar diseño responsive en todas las pantallas

### Configuración Tailwind:
```javascript
// tailwind.config.js
module.exports = {
  theme: {
    extend: {
      colors: {
        primary: {...},
        success: {...},
        warning: {...},
        danger: {...},
      }
    }
  }
}
```

### Clases de badges:
- `target-raised` - Verde (acción positiva)
- `target-lowered` - Rojo (acción negativa)
- `rating-upgrade` - Verde
- `rating-downgrade` - Rojo
- `rating-neutral` - Gris

---

## Fase 2.12: Testing y Refinamiento UI

### Tareas:
1. Probar todos los componentes con datos mock
2. Verificar responsive design en diferentes tamaños
3. Probar navegación entre vistas
4. Verificar estados de loading
5. Verificar estados vacíos
6. Optimizar performance (memoización, lazy loading)
7. Agregar transiciones suaves

### Pruebas:
- Mobile (320px - 768px)
- Tablet (768px - 1024px)
- Desktop (1024px+)

---

## Fase 2.13: Documentación del Frontend

### Tareas:
1. Crear README del frontend
2. Documentar estructura de componentes
3. Documentar Pinia stores
4. Documentar tipos TypeScript
5. Agregar comentarios educativos en español

### Archivos:
- `frontend/README.md`
- Comentarios inline en todos los componentes

---

## Criterios de Éxito - Fase 2

### Funcionalidad:
- ✅ Aplicación Vue 3 funcional con Vite
- ✅ Tabla de stocks con datos mock
- ✅ Búsqueda funcional (por ticker y company name)
- ✅ Ordenamiento funcional (ascendente/descendente)
- ✅ Paginación funcional (20 items por página)
- ✅ Vista de detalle funcional
- ✅ Navegación entre vistas funcional

### Diseño:
- ✅ Diseño responsive (mobile, tablet, desktop)
- ✅ Tailwind CSS configurado correctamente
- ✅ Componentes reutilizables y bien estructurados
- ✅ Estados de loading y empty implementados
- ✅ Badges con colores semánticos

### Código:
- ✅ TypeScript configurado correctamente
- ✅ Pinia store funcional con estado reactivo
- ✅ Componentes con Composition API + `<script setup>`
- ✅ Código comentado en español para aprendizaje
- ✅ Separación de responsabilidades (componentes, stores, utils)

### Performance:
- ✅ Debounce en búsqueda (no buscar en cada tecla)
- ✅ Lazy loading de componentes
- ✅ Optimización de renderizado (v-memo si es necesario)

---

## Notas Importantes

1. **NO integrar con API backend aún** - Usar solo datos mock
2. **Comentarios educativos** - Todos los componentes deben tener comentarios en español explicando conceptos de Vue 3
3. **TypeScript estricto** - Tipar todo correctamente
4. **Mobile-first** - Diseñar primero para móvil, luego desktop
5. **Reutilización** - Crear componentes genéricos que se puedan reutilizar

---

## Próxima Fase (Fase 3 - No en este documento)

La Fase 3 será la **integración con el backend**:
- Reemplazar mock data con llamadas reales a la API
- Implementar servicio Axios
- Manejo de errores de API
- Loading states reales
- Sincronización de datos

---

## Comandos de Desarrollo

```bash
# Instalar dependencias
npm install

# Desarrollo con hot reload
npm run dev

# Build para producción
npm run build

# Preview de build
npm run preview

# Linting
npm run lint
```

---

**Fecha de creación**: 2026-01-03
**Autor**: Claude Code Assistant
**Versión**: 1.0
