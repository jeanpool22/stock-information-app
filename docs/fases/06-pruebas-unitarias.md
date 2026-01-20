# Fase 6: Pruebas Unitarias

## Objetivo

Implementar pruebas unitarias de valor para el backend (Go) y frontend (Vue/TypeScript) que validen la lógica de negocio crítica, no solo tipos de datos.

---

## Filosofía de Testing

### Lo que SÍ vamos a probar:
- **Algoritmos de negocio**: Cálculos de scoring, clasificaciones
- **Transformaciones de datos**: Formateo, normalización, mapeos
- **Casos límite**: Valores extremos, nulos, vacíos
- **Flujos críticos**: Autenticación, filtrado, ordenamiento

### Lo que NO vamos a probar:
- Getters/setters triviales
- Validaciones de tipos que TypeScript ya garantiza
- Código generado automáticamente
- Funciones de una sola línea sin lógica

---

## Backend (Go)

### Herramientas
- **Testing nativo**: `testing` package de Go
- **Testify**: Aserciones más expresivas (`github.com/stretchr/testify`)
- **Mockery**: Generación de mocks (opcional)

### Estructura de Archivos
```
backend/
├── internal/
│   ├── services/
│   │   ├── recommendation_service.go
│   │   ├── recommendation_service_test.go      # ← Tests del servicio
│   │   ├── recommendation_helpers.go
│   │   └── recommendation_helpers_test.go      # ← Tests de helpers
│   └── api/
│       └── handlers/
│           ├── recommendation_handler.go
│           └── recommendation_handler_test.go  # ← Tests de handlers
```

### Tests Prioritarios

#### 1. Tests de Helpers de Recomendación (ALTA PRIORIDAD)

**Archivo**: `backend/internal/services/recommendation_helpers_test.go`

Estos helpers contienen la lógica core del algoritmo de scoring.

```go
package services

import (
    "testing"
    "time"
    "github.com/stretchr/testify/assert"
)

// =====================================================
// Tests para CalculatePotencial
// =====================================================

func TestCalculatePotencial_PositiveGrowth(t *testing.T) {
    // Caso: Precio sube de $100 a $150 = 50% de crecimiento
    result := CalculatePotencial(100, 150)
    assert.Equal(t, 50.0, result, "Debería calcular 50% de crecimiento")
}

func TestCalculatePotencial_NegativeGrowth(t *testing.T) {
    // Caso: Precio baja de $100 a $80 = -20%
    result := CalculatePotencial(100, 80)
    assert.Equal(t, -20.0, result, "Debería calcular -20% de decrecimiento")
}

func TestCalculatePotencial_ZeroFrom(t *testing.T) {
    // Caso límite: División por cero
    result := CalculatePotencial(0, 100)
    assert.Equal(t, 0.0, result, "Debería retornar 0 cuando el precio inicial es 0")
}

func TestCalculatePotencial_NoChange(t *testing.T) {
    // Caso: Sin cambio
    result := CalculatePotencial(100, 100)
    assert.Equal(t, 0.0, result, "Debería calcular 0% cuando no hay cambio")
}

// =====================================================
// Tests para ScorePotencial
// =====================================================

func TestScorePotencial_Ranges(t *testing.T) {
    testCases := []struct {
        name      string
        potencial float64
        expected  int
    }{
        {"Crecimiento >= 20%", 25.0, 10},
        {"Crecimiento 15-19.99%", 17.5, 8},
        {"Crecimiento 10-14.99%", 12.0, 6},
        {"Crecimiento 5-9.99%", 7.5, 4},
        {"Crecimiento 0-4.99%", 2.5, 2},
        {"Crecimiento negativo", -5.0, 0},
        {"Exactamente 20%", 20.0, 10},
        {"Exactamente 0%", 0.0, 2},
    }

    for _, tc := range testCases {
        t.Run(tc.name, func(t *testing.T) {
            result := ScorePotencial(tc.potencial)
            assert.Equal(t, tc.expected, result)
        })
    }
}

// =====================================================
// Tests para NormalizeRating
// =====================================================

func TestNormalizeRating_AllCategories(t *testing.T) {
    testCases := []struct {
        rating   string
        expected int
    }{
        // Ratings positivos (5)
        {"Outperform", 5},
        {"Strong Buy", 5},
        {"Buy", 5},

        // Ratings moderadamente positivos (4)
        {"Overweight", 4},

        // Ratings neutrales (3)
        {"Neutral", 3},
        {"Hold", 3},
        {"Market Perform", 3},

        // Ratings negativos (2)
        {"Underweight", 2},
        {"Underperform", 2},

        // Ratings muy negativos (1)
        {"Sell", 1},
        {"Strong Sell", 1},

        // Desconocido
        {"Unknown Rating", 3},
        {"", 3},
    }

    for _, tc := range testCases {
        t.Run(tc.rating, func(t *testing.T) {
            result := NormalizeRating(tc.rating)
            assert.Equal(t, tc.expected, result)
        })
    }
}

// =====================================================
// Tests para ScoreRating
// =====================================================

func TestScoreRating_Improvement(t *testing.T) {
    // Rating mejoró de Neutral (3) a Buy (5) = +2 niveles
    result := ScoreRating("Neutral", "Buy")
    assert.Equal(t, 10, result, "Mejorar 2+ niveles debería dar 10 puntos")
}

func TestScoreRating_SlightImprovement(t *testing.T) {
    // Rating mejoró de Neutral (3) a Overweight (4) = +1 nivel
    result := ScoreRating("Neutral", "Overweight")
    assert.Equal(t, 8, result, "Mejorar 1 nivel debería dar 8 puntos")
}

func TestScoreRating_NoChange(t *testing.T) {
    result := ScoreRating("Buy", "Buy")
    assert.Equal(t, 5, result, "Sin cambio debería dar 5 puntos")
}

func TestScoreRating_Degradation(t *testing.T) {
    result := ScoreRating("Buy", "Neutral")
    assert.Equal(t, 2, result, "Empeorar 1 nivel debería dar 2 puntos")
}

func TestScoreRating_SevereDegradation(t *testing.T) {
    result := ScoreRating("Buy", "Sell")
    assert.Equal(t, 0, result, "Empeorar 2+ niveles debería dar 0 puntos")
}

// =====================================================
// Tests para ScoreFrescura
// =====================================================

func TestScoreFrescura_Ranges(t *testing.T) {
    now := time.Now()

    testCases := []struct {
        name        string
        publishedAt time.Time
        expected    int
    }{
        {"Hoy", now, 10},
        {"Hace 3 días", now.AddDate(0, 0, -3), 10},
        {"Hace 7 días", now.AddDate(0, 0, -7), 10},
        {"Hace 10 días", now.AddDate(0, 0, -10), 8},
        {"Hace 20 días", now.AddDate(0, 0, -20), 6},
        {"Hace 45 días", now.AddDate(0, 0, -45), 4},
        {"Hace 75 días", now.AddDate(0, 0, -75), 2},
        {"Hace 100 días", now.AddDate(0, 0, -100), 0},
    }

    for _, tc := range testCases {
        t.Run(tc.name, func(t *testing.T) {
            result := ScoreFrescura(tc.publishedAt)
            assert.Equal(t, tc.expected, result)
        })
    }
}

// =====================================================
// Tests para ClassifyRecommendation
// =====================================================

func TestClassifyRecommendation_AllCategories(t *testing.T) {
    testCases := []struct {
        score    float64
        expected string
    }{
        {10.0, "Strong Buy"},
        {9.5, "Strong Buy"},
        {9.0, "Strong Buy"},
        {8.5, "Buy"},
        {7.0, "Buy"},
        {6.5, "Hold"},
        {5.0, "Hold"},
        {4.5, "Consider"},
        {3.0, "Consider"},
        {2.5, "Avoid"},
        {0.0, "Avoid"},
    }

    for _, tc := range testCases {
        t.Run(tc.expected, func(t *testing.T) {
            result := ClassifyRecommendation(tc.score)
            assert.Equal(t, tc.expected, result)
        })
    }
}

// =====================================================
// Tests para ScoreAccion
// =====================================================

func TestScoreAccion_AllActions(t *testing.T) {
    testCases := []struct {
        action   string
        expected int
    }{
        {"target raised by", 10},
        {"Raised", 10},
        {"Upgrade", 10},
        {"Reiterated", 7},
        {"Maintains", 7},
        {"target set by", 5},
        {"Initiated", 5},
        {"target lowered by", 2},
        {"Lowered", 2},
        {"Downgrade", 2},
        {"Sell", 0},
        {"unknown action", 5},
    }

    for _, tc := range testCases {
        t.Run(tc.action, func(t *testing.T) {
            result := ScoreAccion(tc.action)
            assert.Equal(t, tc.expected, result)
        })
    }
}
```

#### 2. Tests del Servicio de Recomendaciones (MEDIA PRIORIDAD)

**Archivo**: `backend/internal/services/recommendation_service_test.go`

```go
package services

import (
    "testing"
    "time"

    "github.com/stretchr/testify/assert"
    "github.com/jcortesg/stock-information-app/backend/internal/models"
)

// =====================================================
// Tests para calculateRecommendation (método interno)
// =====================================================

func TestCalculateRecommendation_HighPotentialStock(t *testing.T) {
    // Stock con alto potencial: +30% crecimiento, rating mantenido, acción positiva, fresco
    stock := &models.Stock{
        Ticker:        "TEST",
        CompanyName:   "Test Company",
        TargetFrom:    100,
        TargetTo:      130,
        Action:        "target raised by",
        RatingPrior:   "Buy",
        RatingCurrent: "Buy",
        PublishedAt:   time.Now().AddDate(0, 0, -5),
    }

    service := &RecommendationService{}
    rec := service.calculateRecommendation(stock)

    // Verificar que el score es alto (debería ser ~7.85)
    assert.Greater(t, rec.Score, 7.0, "Stock con alto potencial debería tener score > 7")
    assert.Equal(t, "Buy", rec.Recommendation)
    assert.Greater(t, rec.Potencial, 25.0, "Potencial debería ser > 25%")
}

func TestCalculateRecommendation_LowPotentialStock(t *testing.T) {
    // Stock con bajo potencial: -10% crecimiento, rating empeoró, datos viejos
    stock := &models.Stock{
        Ticker:        "LOW",
        CompanyName:   "Low Company",
        TargetFrom:    100,
        TargetTo:      90,
        Action:        "target lowered by",
        RatingPrior:   "Buy",
        RatingCurrent: "Neutral",
        PublishedAt:   time.Now().AddDate(0, 0, -60),
    }

    service := &RecommendationService{}
    rec := service.calculateRecommendation(stock)

    // Verificar que el score es bajo
    assert.Less(t, rec.Score, 4.0, "Stock con bajo potencial debería tener score < 4")
    assert.Contains(t, []string{"Consider", "Avoid"}, rec.Recommendation)
}

// =====================================================
// Tests para filterEligibleStocks
// =====================================================

func TestFilterEligibleStocks_RemovesNegativePotential(t *testing.T) {
    stocks := []*models.Stock{
        {Ticker: "GOOD", TargetFrom: 100, TargetTo: 120, PublishedAt: time.Now()},
        {Ticker: "BAD", TargetFrom: 100, TargetTo: 80, PublishedAt: time.Now()}, // Potencial negativo
    }

    service := &RecommendationService{}
    eligible := service.filterEligibleStocks(stocks)

    assert.Len(t, eligible, 1, "Solo debe quedar 1 stock elegible")
    assert.Equal(t, "GOOD", eligible[0].Ticker)
}

func TestFilterEligibleStocks_RemovesOldData(t *testing.T) {
    stocks := []*models.Stock{
        {Ticker: "FRESH", TargetFrom: 100, TargetTo: 120, PublishedAt: time.Now()},
        {Ticker: "OLD", TargetFrom: 100, TargetTo: 120, PublishedAt: time.Now().AddDate(0, 0, -100)}, // Muy viejo
    }

    service := &RecommendationService{}
    eligible := service.filterEligibleStocks(stocks)

    assert.Len(t, eligible, 1, "Solo debe quedar 1 stock elegible")
    assert.Equal(t, "FRESH", eligible[0].Ticker)
}
```

#### 3. Tests de Handlers HTTP (BAJA PRIORIDAD)

**Archivo**: `backend/internal/api/handlers/recommendation_handler_test.go`

```go
package handlers

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
)

func TestGetRecommendations_InvalidLimit(t *testing.T) {
    gin.SetMode(gin.TestMode)

    // Crear router de prueba
    router := gin.New()
    handler := &RecommendationHandler{} // Con mock del servicio
    router.GET("/api/recommendations", handler.GetRecommendations)

    // Request con limit inválido
    req, _ := http.NewRequest("GET", "/api/recommendations?limit=100", nil)
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    assert.Equal(t, http.StatusBadRequest, w.Code)

    var response map[string]interface{}
    json.Unmarshal(w.Body.Bytes(), &response)
    assert.False(t, response["success"].(bool))
}

func TestGetRecommendations_InvalidMinScore(t *testing.T) {
    gin.SetMode(gin.TestMode)

    router := gin.New()
    handler := &RecommendationHandler{}
    router.GET("/api/recommendations", handler.GetRecommendations)

    // Request con min_score inválido
    req, _ := http.NewRequest("GET", "/api/recommendations?min_score=15", nil)
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    assert.Equal(t, http.StatusBadRequest, w.Code)
}
```

### Comandos para Ejecutar Tests (Backend)

```bash
# Ejecutar todos los tests
cd backend
go test ./...

# Ejecutar tests con coverage
go test ./... -cover

# Ejecutar tests de un paquete específico
go test ./internal/services -v

# Ejecutar un test específico
go test ./internal/services -run TestScorePotencial_Ranges -v

# Generar reporte de coverage HTML
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

---

## Frontend (Vue/TypeScript)

### Herramientas
- **Vitest**: Test runner rápido compatible con Vite
- **Vue Test Utils**: Utilidades para testing de componentes Vue
- **MSW** (opcional): Mock Service Worker para simular APIs

### Configuración

**Archivo**: `frontend/vitest.config.ts`

```typescript
import { defineConfig } from 'vitest/config'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath } from 'node:url'

export default defineConfig({
  plugins: [vue()],
  test: {
    environment: 'jsdom',
    globals: true,
    include: ['src/**/*.{test,spec}.{js,ts}'],
  },
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    }
  }
})
```

### Estructura de Archivos

```
frontend/
├── src/
│   ├── services/
│   │   ├── recommendationService.ts
│   │   └── __tests__/
│   │       └── recommendationService.test.ts
│   ├── stores/
│   │   ├── recommendationStore.ts
│   │   └── __tests__/
│   │       └── recommendationStore.test.ts
│   └── components/
│       └── recommendations/
│           ├── RecommendationBadge.vue
│           └── __tests__/
│               └── RecommendationBadge.test.ts
```

### Tests Prioritarios

#### 1. Tests del Servicio de Recomendaciones (ALTA PRIORIDAD)

**Archivo**: `frontend/src/services/__tests__/recommendationService.test.ts`

```typescript
import { describe, it, expect } from 'vitest'
import { getRecommendationColors } from '../recommendationService'

/**
 * Tests para getRecommendationColors
 *
 * Esta función mapea categorías de recomendación a colores CSS.
 * Es crítica para la visualización correcta de las recomendaciones.
 */
describe('getRecommendationColors', () => {
  it('retorna colores verdes para Strong Buy', () => {
    const colors = getRecommendationColors('Strong Buy')

    expect(colors.bg).toContain('green')
    expect(colors.text).toContain('green')
    expect(colors.border).toContain('green')
  })

  it('retorna colores verdes para Buy', () => {
    const colors = getRecommendationColors('Buy')

    expect(colors.bg).toContain('green')
  })

  it('retorna colores amarillos para Hold', () => {
    const colors = getRecommendationColors('Hold')

    expect(colors.bg).toContain('yellow')
    expect(colors.text).toContain('yellow')
  })

  it('retorna colores naranjas para Consider', () => {
    const colors = getRecommendationColors('Consider')

    expect(colors.bg).toContain('orange')
  })

  it('retorna colores rojos para Avoid', () => {
    const colors = getRecommendationColors('Avoid')

    expect(colors.bg).toContain('red')
    expect(colors.text).toContain('red')
  })

  it('retorna colores de Hold para categoría desconocida', () => {
    const colors = getRecommendationColors('Unknown Category')

    // Debe retornar el fallback (Hold = amarillo)
    expect(colors.bg).toContain('yellow')
  })

  it('retorna colores de Hold para string vacío', () => {
    const colors = getRecommendationColors('')

    expect(colors.bg).toContain('yellow')
  })
})
```

#### 2. Tests del Store de Recomendaciones (ALTA PRIORIDAD)

**Archivo**: `frontend/src/stores/__tests__/recommendationStore.test.ts`

```typescript
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useRecommendationStore } from '../recommendationStore'

// Mock del servicio
vi.mock('@/services/recommendationService', () => ({
  getRecommendations: vi.fn(),
  getRecommendationStats: vi.fn(),
  getStockRecommendation: vi.fn(),
}))

import * as recommendationService from '@/services/recommendationService'

describe('recommendationStore', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
  })

  describe('estado inicial', () => {
    it('tiene valores por defecto correctos', () => {
      const store = useRecommendationStore()

      expect(store.recommendations).toEqual([])
      expect(store.stats).toBeNull()
      expect(store.loadingState).toBe('idle')
      expect(store.error).toBeNull()
      expect(store.filters.limit).toBe(10)
      expect(store.filters.min_score).toBe(5.0)
    })
  })

  describe('getters', () => {
    it('isLoading retorna true cuando loadingState es loading', () => {
      const store = useRecommendationStore()
      store.loadingState = 'loading'

      expect(store.isLoading).toBe(true)
    })

    it('isSuccess retorna true cuando loadingState es success', () => {
      const store = useRecommendationStore()
      store.loadingState = 'success'

      expect(store.isSuccess).toBe(true)
    })

    it('hasError retorna true cuando loadingState es error', () => {
      const store = useRecommendationStore()
      store.loadingState = 'error'

      expect(store.hasError).toBe(true)
    })

    it('isEmpty retorna true cuando no hay recomendaciones y no está cargando', () => {
      const store = useRecommendationStore()
      store.loadingState = 'success'
      store.recommendations = []

      expect(store.isEmpty).toBe(true)
    })

    it('strongBuyCount cuenta correctamente los Strong Buy', () => {
      const store = useRecommendationStore()
      store.recommendations = [
        { recommendation: 'Strong Buy', score: 9.5 },
        { recommendation: 'Buy', score: 8.0 },
        { recommendation: 'Strong Buy', score: 9.2 },
      ] as any[]

      expect(store.strongBuyCount).toBe(2)
    })

    it('buyCount cuenta correctamente los Buy', () => {
      const store = useRecommendationStore()
      store.recommendations = [
        { recommendation: 'Strong Buy', score: 9.5 },
        { recommendation: 'Buy', score: 8.0 },
        { recommendation: 'Buy', score: 7.5 },
      ] as any[]

      expect(store.buyCount).toBe(2)
    })
  })

  describe('actions', () => {
    it('fetchRecommendations actualiza el estado correctamente en éxito', async () => {
      const mockData = {
        data: [
          { stock: { ticker: 'AAPL' }, score: 8.5, recommendation: 'Buy' },
        ],
        metadata: { limit: 10, min_score: 5 },
      }

      vi.mocked(recommendationService.getRecommendations).mockResolvedValue(mockData as any)
      vi.mocked(recommendationService.getRecommendationStats).mockResolvedValue({
        total_analyzed: 100,
        total_eligible: 50,
        average_score: 6.5,
        generated_at: new Date().toISOString(),
      })

      const store = useRecommendationStore()
      await store.fetchRecommendations()

      expect(store.loadingState).toBe('success')
      expect(store.recommendations).toHaveLength(1)
      expect(store.recommendations[0].stock.ticker).toBe('AAPL')
      expect(store.error).toBeNull()
    })

    it('fetchRecommendations maneja errores correctamente', async () => {
      vi.mocked(recommendationService.getRecommendations).mockRejectedValue(
        new Error('Network error')
      )

      const store = useRecommendationStore()
      await store.fetchRecommendations()

      expect(store.loadingState).toBe('error')
      expect(store.error).toBeTruthy()
      expect(store.recommendations).toEqual([])
    })

    it('resetFilters restaura valores por defecto', () => {
      const store = useRecommendationStore()
      store.filters.limit = 50
      store.filters.min_score = 8

      store.resetFilters()

      expect(store.filters.limit).toBe(10)
      expect(store.filters.min_score).toBe(5.0)
    })

    it('setLimit actualiza el límite', () => {
      const store = useRecommendationStore()

      store.setLimit(25)

      expect(store.filters.limit).toBe(25)
    })

    it('setMinScore actualiza el score mínimo', () => {
      const store = useRecommendationStore()

      store.setMinScore(7.5)

      expect(store.filters.min_score).toBe(7.5)
    })
  })
})
```

#### 3. Tests del Componente RecommendationBadge (MEDIA PRIORIDAD)

**Archivo**: `frontend/src/components/recommendations/__tests__/RecommendationBadge.test.ts`

```typescript
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import RecommendationBadge from '../RecommendationBadge.vue'

describe('RecommendationBadge', () => {
  it('renderiza el texto de recomendación', () => {
    const wrapper = mount(RecommendationBadge, {
      props: {
        recommendation: 'Strong Buy',
        score: 9.5,
      },
    })

    expect(wrapper.text()).toContain('Strong Buy')
  })

  it('renderiza el score con formato correcto', () => {
    const wrapper = mount(RecommendationBadge, {
      props: {
        recommendation: 'Buy',
        score: 8.25,
      },
    })

    expect(wrapper.text()).toContain('8.3') // Redondeado a 1 decimal
  })

  it('aplica clases verdes para Strong Buy', () => {
    const wrapper = mount(RecommendationBadge, {
      props: {
        recommendation: 'Strong Buy',
        score: 9.5,
      },
    })

    const html = wrapper.html()
    expect(html).toContain('green')
  })

  it('aplica clases rojas para Avoid', () => {
    const wrapper = mount(RecommendationBadge, {
      props: {
        recommendation: 'Avoid',
        score: 2.0,
      },
    })

    const html = wrapper.html()
    expect(html).toContain('red')
  })

  it('respeta la prop size', () => {
    const wrapperSm = mount(RecommendationBadge, {
      props: { recommendation: 'Buy', score: 8.0, size: 'sm' },
    })

    const wrapperLg = mount(RecommendationBadge, {
      props: { recommendation: 'Buy', score: 8.0, size: 'lg' },
    })

    // El badge grande debería tener más padding/tamaño
    expect(wrapperSm.html()).not.toBe(wrapperLg.html())
  })
})
```

### Comandos para Ejecutar Tests (Frontend)

```bash
# Instalar Vitest (si no está instalado)
cd frontend
npm install -D vitest @vue/test-utils jsdom

# Ejecutar todos los tests
npm run test

# Ejecutar tests en modo watch
npm run test:watch

# Ejecutar tests con coverage
npm run test:coverage

# Ejecutar tests de un archivo específico
npx vitest src/stores/__tests__/recommendationStore.test.ts

# Ejecutar tests que coincidan con un patrón
npx vitest --filter "recommendation"
```

---

## Scripts de package.json (Frontend)

Agregar al `frontend/package.json`:

```json
{
  "scripts": {
    "test": "vitest run",
    "test:watch": "vitest",
    "test:coverage": "vitest run --coverage",
    "test:ui": "vitest --ui"
  }
}
```

---

## Resumen de Tests a Implementar

### Backend (Go) - Total: ~25 tests

| Archivo | Tests | Prioridad |
|---------|-------|-----------|
| `recommendation_helpers_test.go` | 15 | Alta |
| `recommendation_service_test.go` | 6 | Media |
| `recommendation_handler_test.go` | 4 | Baja |

### Frontend (TypeScript) - Total: ~20 tests

| Archivo | Tests | Prioridad |
|---------|-------|-----------|
| `recommendationService.test.ts` | 7 | Alta |
| `recommendationStore.test.ts` | 10 | Alta |
| `RecommendationBadge.test.ts` | 5 | Media |

---

## Orden de Implementación

### Fase 6.1: Tests de Backend (Helpers)
1. Crear `recommendation_helpers_test.go`
2. Implementar tests de `CalculatePotencial`
3. Implementar tests de `ScorePotencial`
4. Implementar tests de `NormalizeRating` y `ScoreRating`
5. Implementar tests de `ScoreFrescura`
6. Implementar tests de `ClassifyRecommendation`
7. Ejecutar y verificar coverage

### Fase 6.2: Tests de Backend (Servicio)
1. Crear `recommendation_service_test.go`
2. Implementar tests de `calculateRecommendation`
3. Implementar tests de `filterEligibleStocks`
4. Ejecutar y verificar coverage

### Fase 6.3: Tests de Frontend (Store y Servicios)
1. Configurar Vitest
2. Crear `recommendationService.test.ts`
3. Crear `recommendationStore.test.ts`
4. Ejecutar y verificar coverage

### Fase 6.4: Tests de Frontend (Componentes)
1. Crear `RecommendationBadge.test.ts`
2. Ejecutar suite completa

---

## Métricas de Éxito

- **Coverage mínimo del backend**: 70% en paquete `services`
- **Coverage mínimo del frontend**: 60% en `stores` y `services`
- **Todos los tests pasan**: 0 fallos
- **Tiempo de ejecución**: < 30 segundos para toda la suite

---

## Notas Importantes

1. **No mockear todo**: Si un helper es una función pura, no necesita mock
2. **Tests determinísticos**: Evitar depender de `time.Now()` directamente, usar inyección
3. **Nombres descriptivos**: El nombre del test debe describir qué se espera
4. **Un assert por concepto**: Cada test verifica un comportamiento específico
5. **Casos límite**: Incluir tests para valores 0, negativos, vacíos, null
