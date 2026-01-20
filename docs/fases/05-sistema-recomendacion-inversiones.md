# Fase 5: Sistema de Recomendación de Inversiones

## Objetivo

Desarrollar un algoritmo inteligente que analice los datos de stocks almacenados y genere recomendaciones personalizadas de las mejores acciones para invertir el día de hoy, basándose en múltiples criterios financieros y técnicos.

---

## Stack Tecnológico

### Backend
- **Go 1.24+** - Procesamiento del algoritmo
- **Análisis de datos** - Cálculos financieros y scoring
- **Cache** - Almacenamiento temporal de recomendaciones

### Frontend
- **Vue 3** - Interfaz de recomendaciones
- **Visualización** - Gráficos y métricas
- **Componentes** - Cards de recomendación

---

## Análisis de Datos Disponibles

Según el modelo de Stock, tenemos la siguiente información por cada acción:

```go
type Stock struct {
    Ticker         string    // Símbolo bursátil (ej: AAPL, GOOGL)
    CompanyName    string    // Nombre de la empresa
    TargetFrom     float64   // Precio objetivo anterior
    TargetTo       float64   // Precio objetivo nuevo
    Action         string    // Acción recomendada por analista
    RatingPrior    string    // Calificación anterior
    RatingCurrent  string    // Calificación actual
    PublishedAt    time.Time // Fecha de publicación
    CreatedAt      time.Time // Fecha de ingreso al sistema
}
```

---

## Algoritmo de Recomendación

### Criterios de Análisis

El algoritmo evaluará cada stock con base en los siguientes criterios:

#### 1. **Potencial de Crecimiento (40%)**
Calculado a partir del cambio en el precio objetivo:

```
Potencial = ((TargetTo - TargetFrom) / TargetFrom) * 100
```

**Scoring**:
- `>= 20%`: 10 puntos
- `15% - 19.99%`: 8 puntos
- `10% - 14.99%`: 6 puntos
- `5% - 9.99%`: 4 puntos
- `0% - 4.99%`: 2 puntos
- `< 0%`: 0 puntos

**Peso**: 40% del score total

#### 2. **Mejora en Rating (25%)**
Evalúa si el rating mejoró, se mantuvo o empeoró:

**Escala de Ratings** (de mejor a peor):
1. Outperform / Strong Buy / Buy
2. Upgrade
3. Neutral / Hold
4. Downgrade
5. Underperform / Sell / Strong Sell

**Scoring**:
- Rating mejoró 2+ niveles: 10 puntos
- Rating mejoró 1 nivel: 8 puntos
- Rating se mantuvo igual: 5 puntos
- Rating empeoró 1 nivel: 2 puntos
- Rating empeoró 2+ niveles: 0 puntos

**Peso**: 25% del score total

#### 3. **Acción Recomendada por Analista (20%)**
Basado en el campo `Action`:

**Scoring**:
- "Raised" / "Upgrade" / "Outperform": 10 puntos
- "Reiterated" / "Maintains" (con rating positivo): 7 puntos
- "Neutral" / "Hold": 5 puntos
- "Lowered" / "Downgrade": 2 puntos
- "Underperform" / "Sell": 0 puntos

**Peso**: 20% del score total

#### 4. **Frescura de la Información (15%)**
Prioriza recomendaciones recientes:

**Scoring** (basado en `PublishedAt`):
- Últimos 7 días: 10 puntos
- 8-14 días: 8 puntos
- 15-30 días: 6 puntos
- 31-60 días: 4 puntos
- 61-90 días: 2 puntos
- Más de 90 días: 0 puntos

**Peso**: 15% del score total

---

## Fórmula del Score Total

```
ScoreTotal = (ScorePotencial × 0.40) +
             (ScoreRating × 0.25) +
             (ScoreAccion × 0.20) +
             (ScoreFrescura × 0.15)
```

**Rango**: 0 - 10 puntos

**Clasificación**:
- **9.0 - 10.0**: 🟢 Altamente Recomendado (Strong Buy)
- **7.0 - 8.9**: 🟢 Recomendado (Buy)
- **5.0 - 6.9**: 🟡 Neutral (Hold)
- **3.0 - 4.9**: 🔴 No Recomendado (Consider)
- **0.0 - 2.9**: 🔴 Evitar (Avoid)

---

## Criterios de Filtrado

Antes de aplicar el scoring, se filtrarán los stocks que cumplan:

1. **Potencial positivo**: `TargetTo > TargetFrom` (crecimiento esperado)
2. **Rating no negativo**: Rating actual no debe ser "Sell", "Underperform" o "Strong Sell"
3. **Información reciente**: `PublishedAt` dentro de los últimos 90 días
4. **Datos válidos**: Todos los campos requeridos deben estar presentes

---

## Arquitectura de Implementación

### Backend

#### 1. **Servicio de Recomendación**
`backend/internal/services/recommendation_service.go`

```go
type RecommendationService struct {
    stockRepo repository.StockRepository
}

// Estructura de recomendación
type StockRecommendation struct {
    Stock              *models.Stock
    Score              float64
    Potencial          float64
    RatingChange       string
    DaysOld            int
    Recommendation     string // "Strong Buy", "Buy", "Hold", etc.
    Reason             string // Explicación de la recomendación
}

// Métodos principales
func (s *RecommendationService) GetTopRecommendations(limit int) ([]StockRecommendation, error)
func (s *RecommendationService) CalculateScore(stock *models.Stock) (StockRecommendation, error)
func (s *RecommendationService) FilterEligibleStocks(stocks []models.Stock) []models.Stock
```

#### 2. **Handler de API**
`backend/internal/api/handlers/recommendation_handler.go`

**Endpoints**:

```
GET /api/recommendations
  Query params:
    - limit (int): Cantidad de recomendaciones (default: 10, max: 50)
    - min_score (float): Score mínimo para filtrar (default: 5.0)

  Response:
    {
      "success": true,
      "data": [
        {
          "stock": { Stock object },
          "score": 8.5,
          "potencial": 15.5,
          "rating_change": "upgraded",
          "days_old": 5,
          "recommendation": "Buy",
          "reason": "Alto potencial de crecimiento (15.5%) con mejora en rating",
          "metrics": {
            "score_potencial": 8,
            "score_rating": 8,
            "score_accion": 10,
            "score_frescura": 10
          }
        },
        ...
      ],
      "metadata": {
        "total_analyzed": 2263,
        "total_eligible": 450,
        "total_recommended": 10,
        "generated_at": "2026-01-07T10:30:00Z"
      }
    }

GET /api/recommendations/stock/:ticker
  Response: Recomendación específica para un ticker

GET /api/recommendations/stats
  Response: Estadísticas del sistema de recomendación
```

#### 3. **Helpers y Utilidades**
`backend/internal/services/recommendation_helpers.go`

```go
// Funciones de cálculo
func CalculatePotencial(targetFrom, targetTo float64) float64
func ScorePotencial(potencial float64) int
func ScoreRating(priorRating, currentRating string) int
func ScoreAccion(action string) int
func ScoreFrescura(publishedAt time.Time) int
func NormalizeRating(rating string) int
func ClassifyRecommendation(score float64) string
func GenerateReason(rec StockRecommendation) string
```

---

## Frontend

### Navegación y Acceso

La vista de recomendaciones será accesible mediante un botón "Recomendaciones" ubicado en el header de la aplicación, **al lado del botón "Inicio"** en la parte superior derecha.

**Modificaciones necesarias**:
- `AppHeader.vue`: Agregar botón "Recomendaciones" en la navegación
- `router/index.ts`: Agregar ruta `/recommendations`

**Diseño del botón**:
- Icono: Estrella o lightbulb (sugerencia/recomendación)
- Texto: "Recomendaciones" (oculto en móvil, visible en desktop)
- Estilo: Consistente con botón "Inicio"
- Estado activo: Resaltado cuando se está en la ruta `/recommendations`

### Componentes Nuevos

#### 1. **`RecommendationsView.vue`**
Vista principal de recomendaciones

**Ruta**: `/recommendations`

**Estructura**:
```vue
<template>
  <div class="container mx-auto px-4 py-8">
    <!-- Header con título y filtros -->
    <div class="mb-6">
      <h1>Recomendaciones de Inversión</h1>
      <p>Basado en análisis de {{ totalAnalyzed }} acciones</p>
    </div>

    <!-- Filtros -->
    <RecommendationFilters
      v-model:min-score="minScore"
      v-model:limit="limit"
      @filter="loadRecommendations"
    />

    <!-- Loading state -->
    <LoadingSpinner v-if="isLoading" />

    <!-- Lista de recomendaciones -->
    <div v-else class="grid gap-4">
      <RecommendationCard
        v-for="rec in recommendations"
        :key="rec.stock.id"
        :recommendation="rec"
        @click="viewDetail(rec.stock.id)"
      />
    </div>

    <!-- Empty state -->
    <EmptyState v-if="!isLoading && recommendations.length === 0" />
  </div>
</template>
```

#### 2. **`RecommendationCard.vue`**
Card individual de recomendación

**Props**:
- `recommendation`: Objeto de recomendación completo

**Estructura**:
```vue
<BaseCard class="recommendation-card" clickable>
  <!-- Badge de recomendación -->
  <div class="flex justify-between items-start">
    <div>
      <h3>{{ recommendation.stock.ticker }}</h3>
      <p>{{ recommendation.stock.company_name }}</p>
    </div>
    <RecommendationBadge :type="recommendation.recommendation" />
  </div>

  <!-- Métricas principales -->
  <div class="metrics">
    <MetricItem
      label="Score"
      :value="recommendation.score"
      :max="10"
      type="score"
    />
    <MetricItem
      label="Potencial"
      :value="recommendation.potencial + '%'"
      type="percentage"
    />
  </div>

  <!-- Razón -->
  <p class="reason">{{ recommendation.reason }}</p>

  <!-- Detalles expandibles -->
  <details class="mt-4">
    <summary>Ver detalles del análisis</summary>
    <MetricsBreakdown :metrics="recommendation.metrics" />
  </details>
</BaseCard>
```

#### 3. **`RecommendationBadge.vue`**
Badge visual para el tipo de recomendación

**Props**:
- `type`: "Strong Buy" | "Buy" | "Hold" | "Consider" | "Avoid"

**Colores**:
- Strong Buy: Verde oscuro (bg-green-700)
- Buy: Verde (bg-green-500)
- Hold: Amarillo (bg-yellow-500)
- Consider: Naranja (bg-orange-500)
- Avoid: Rojo (bg-red-500)

#### 4. **`MetricsBreakdown.vue`**
Desglose de métricas del scoring

**Props**:
- `metrics`: Objeto con scores individuales

**Muestra**:
- Score por potencial (40%)
- Score por rating (25%)
- Score por acción (20%)
- Score por frescura (15%)
- Gráfico de barras visualizando cada componente

#### 5. **`RecommendationFilters.vue`**
Filtros para las recomendaciones

**Filtros**:
- Score mínimo (slider 0-10)
- Cantidad de resultados (5, 10, 20, 50)
- Tipo de recomendación (Strong Buy, Buy, etc.)

---

## Store de Pinia

### `recommendationStore.ts`

```typescript
import { defineStore } from 'pinia'
import { getRecommendations, getRecommendationByTicker } from '@/services/recommendationService'

interface Recommendation {
  stock: Stock
  score: number
  potencial: number
  rating_change: string
  days_old: number
  recommendation: string
  reason: string
  metrics: {
    score_potencial: number
    score_rating: number
    score_accion: number
    score_frescura: number
  }
}

interface RecommendationMetadata {
  total_analyzed: number
  total_eligible: number
  total_recommended: number
  generated_at: string
}

export const useRecommendationStore = defineStore('recommendation', {
  state: () => ({
    recommendations: [] as Recommendation[],
    metadata: null as RecommendationMetadata | null,
    currentRecommendation: null as Recommendation | null,
    isLoading: false,
    error: null as string | null,

    // Filtros
    minScore: 5.0,
    limit: 10,
  }),

  getters: {
    strongBuyRecommendations: (state) =>
      state.recommendations.filter(r => r.recommendation === 'Strong Buy'),

    buyRecommendations: (state) =>
      state.recommendations.filter(r => r.recommendation === 'Buy'),

    topRecommendation: (state) =>
      state.recommendations[0] || null,
  },

  actions: {
    async fetchRecommendations() {
      this.isLoading = true
      this.error = null

      try {
        const response = await getRecommendations({
          limit: this.limit,
          min_score: this.minScore
        })

        this.recommendations = response.data
        this.metadata = response.metadata
      } catch (error) {
        this.error = 'Error al cargar recomendaciones'
        console.error(error)
      } finally {
        this.isLoading = false
      }
    },

    async fetchRecommendationByTicker(ticker: string) {
      this.isLoading = true
      this.error = null

      try {
        const recommendation = await getRecommendationByTicker(ticker)
        this.currentRecommendation = recommendation
      } catch (error) {
        this.error = 'No se encontró recomendación para este ticker'
        console.error(error)
      } finally {
        this.isLoading = false
      }
    },

    setFilters(minScore: number, limit: number) {
      this.minScore = minScore
      this.limit = limit
    },
  },
})
```

---

## Servicio de API

### `recommendationService.ts`

```typescript
import api from './api'

export interface RecommendationParams {
  limit?: number
  min_score?: number
}

export async function getRecommendations(params: RecommendationParams = {}) {
  const response = await api.get('/api/recommendations', { params })
  return response.data
}

export async function getRecommendationByTicker(ticker: string) {
  const response = await api.get(`/api/recommendations/stock/${ticker}`)
  return response.data
}

export async function getRecommendationStats() {
  const response = await api.get('/api/recommendations/stats')
  return response.data
}
```

---

## Navegación y Routing

### Agregar Ruta

En `router/index.ts`:

```typescript
{
  path: '/recommendations',
  name: 'recommendations',
  component: () => import('@/views/RecommendationsView.vue'),
  meta: {
    title: 'Recomendaciones de Inversión'
  }
}
```

### Agregar al Menú de Navegación

En `AppHeader.vue`:

```vue
<router-link to="/recommendations" class="nav-link">
  <svg class="icon"><!-- icono --></svg>
  Recomendaciones
</router-link>
```

---

## UI/UX Considerations

### 1. **Dashboard Widget**
Agregar widget en `HomeView.vue` mostrando:
- Top 3 recomendaciones del día
- Botón "Ver todas las recomendaciones"

### 2. **Indicadores Visuales**
- **Score**: Barra de progreso con colores (0-10)
- **Potencial**: Porcentaje con flecha ↑ verde
- **Días**: Badge indicando frescura
- **Recomendación**: Badge con color según tipo

### 3. **Responsive Design**
- Desktop: Grid de 2 columnas
- Tablet: Grid de 1 columna
- Mobile: Cards apiladas

### 4. **Animaciones**
- Fade in al cargar recomendaciones
- Hover effects en cards
- Transición suave al expandir detalles

---

## Consideraciones Técnicas

### 1. **Performance**

#### Backend
- Cachear recomendaciones por 1 hora (no cambiarán frecuentemente)
- Índices en base de datos:
  - `published_at` (para filtro de frescura)
  - `ticker` (para búsquedas específicas)
- Procesamiento asíncrono si hay > 5000 stocks

#### Frontend
- Lazy loading de componentes
- Paginación virtual si hay muchas recomendaciones
- Debounce en filtros

### 2. **Testing**

#### Backend Tests
```go
// recommendation_service_test.go
func TestCalculatePotencial(t *testing.T)
func TestScorePotencial(t *testing.T)
func TestFilterEligibleStocks(t *testing.T)
func TestGetTopRecommendations(t *testing.T)
```

#### Frontend Tests
```typescript
// recommendationStore.spec.ts
describe('RecommendationStore', () => {
  it('should fetch recommendations', async () => {})
  it('should filter by min score', () => {})
  it('should get strong buy recommendations', () => {})
})
```

### 3. **Validaciones**

#### Backend
- `limit`: entre 1 y 50
- `min_score`: entre 0.0 y 10.0
- Manejar casos donde no hay stocks elegibles

#### Frontend
- Validar que haya datos antes de renderizar
- Manejar estados de error gracefully
- Loading states en todas las operaciones asíncronas

---

## Mejoras Futuras (Post MVP)

### Fase 5.1: Personalización
- Preferencias de usuario (sectores favoritos, tolerancia al riesgo)
- Recomendaciones basadas en portfolio actual
- Notificaciones de nuevas recomendaciones

### Fase 5.2: Análisis Avanzado
- Análisis de tendencias históricas
- Correlación entre stocks
- Análisis de sentimiento (si se integra API de noticias)

### Fase 5.3: Machine Learning
- Modelo predictivo basado en históricos
- Clustering de stocks similares
- Ajuste de pesos del algoritmo con ML

### Fase 5.4: Backtesting
- Simular recomendaciones pasadas
- Métricas de precisión del algoritmo
- Dashboard de performance histórico

---

## Checklist de Implementación

### Backend
- [ ] Crear `recommendation_service.go` con lógica de scoring
- [ ] Implementar helpers de cálculo
- [ ] Crear `recommendation_handler.go` con endpoints
- [ ] Agregar rutas en `routes.go`
- [ ] Implementar caché de recomendaciones
- [ ] Escribir tests unitarios
- [ ] Documentar API en Swagger/OpenAPI

### Frontend
- [ ] Crear `recommendationStore.ts`
- [ ] Implementar `recommendationService.ts`
- [ ] Crear componente `RecommendationsView.vue`
- [ ] Crear componente `RecommendationCard.vue`
- [ ] Crear componente `RecommendationBadge.vue`
- [ ] Crear componente `MetricsBreakdown.vue`
- [ ] Crear componente `RecommendationFilters.vue`
- [ ] Agregar ruta en router
- [ ] Agregar enlace en navegación
- [ ] Agregar widget en HomeView
- [ ] Escribir tests de componentes
- [ ] Verificar responsive design

### Documentación
- [ ] Documentar algoritmo de scoring
- [ ] Crear ejemplos de uso
- [ ] Documentar limitaciones
- [ ] Agregar disclaimer legal
- [ ] README con instrucciones

### Testing
- [ ] Test de integración backend-frontend
- [ ] Test con datos reales
- [ ] Test de edge cases
- [ ] Test de performance con 2000+ stocks

---

## Disclaimer Legal

**IMPORTANTE**: Este sistema de recomendación es únicamente educativo y para propósitos demostrativos.

⚠️ **No constituye asesoramiento financiero profesional**.

Debe incluirse en la UI:

```
📢 Disclaimer: Las recomendaciones generadas por este sistema son basadas
en análisis automático de datos públicos y no constituyen asesoramiento
financiero. Siempre consulta con un asesor financiero certificado antes
de tomar decisiones de inversión.
```

---

## Cronograma Estimado

| Fase | Descripción | Duración Estimada |
|------|-------------|-------------------|
| 5.1 | Backend - Servicio y lógica de scoring | 2-3 días |
| 5.2 | Backend - API handlers y rutas | 1 día |
| 5.3 | Backend - Tests y validación | 1 día |
| 5.4 | Frontend - Store y servicio | 1 día |
| 5.5 | Frontend - Componentes principales | 2-3 días |
| 5.6 | Frontend - Componentes auxiliares | 1-2 días |
| 5.7 | Integración y testing | 1-2 días |
| 5.8 | Refinamiento UI/UX | 1 día |
| 5.9 | Documentación | 1 día |

**Total**: 10-15 días de desarrollo

---

## Recursos Adicionales

- [Investopedia - Stock Ratings](https://www.investopedia.com/terms/s/stock-rating.asp)
- [How Stock Recommendations Work](https://www.investopedia.com/articles/analyst/030102.asp)
- [Understanding Price Targets](https://www.investopedia.com/terms/p/pricetarget.asp)

---

**Fecha de creación**: 2026-01-07
**Estado**: Planificación
**Próximo paso**: Revisar y aprobar algoritmo de scoring antes de implementación
