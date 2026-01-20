/**
 * Tests para recommendationStore
 *
 * Estos tests verifican la lógica del store de Pinia:
 * - Getters (propiedades computadas)
 * - Actions (métodos que modifican el estado)
 *
 * NOTA: No mockeamos llamadas HTTP porque queremos probar la lógica
 * del store, no la integración con la API. Los tests de integración
 * se harían por separado.
 *
 * Usamos @pinia/testing para crear un Pinia testing instance.
 */

import { describe, it, expect, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useRecommendationStore } from '@/stores/recommendationStore'
import type { StockRecommendation } from '@/types/recommendation'

/**
 * Setup: Crear una nueva instancia de Pinia antes de cada test
 *
 * Esto asegura que cada test tiene un estado limpio y no hay
 * contaminación entre tests.
 */
beforeEach(() => {
  setActivePinia(createPinia())
})

describe('recommendationStore', () => {
  /**
   * Tests de estado inicial
   *
   * Verificar que el store inicia con los valores correctos.
   */
  describe('Initial State', () => {
    it('should have correct initial state', () => {
      // Arrange & Act
      const store = useRecommendationStore()

      // Assert
      expect(store.recommendations).toEqual([])
      expect(store.stats).toBeNull()
      expect(store.currentRecommendation).toBeNull()
      expect(store.filters).toEqual({
        limit: 10,
        min_score: 5.0,
      })
      expect(store.loadingState).toBe('idle')
      expect(store.error).toBeNull()
    })
  })

  /**
   * Tests de Getters
   *
   * Los getters son propiedades computadas que derivan del estado.
   */
  describe('Getters', () => {
    /**
     * isLoading getter
     */
    describe('isLoading', () => {
      it('should return true when loadingState is loading', () => {
        // Arrange
        const store = useRecommendationStore()
        store.loadingState = 'loading'

        // Act & Assert
        expect(store.isLoading).toBe(true)
      })

      it.each(['idle', 'success', 'error'])(
        'should return false when loadingState is %s',
        (state) => {
          // Arrange
          const store = useRecommendationStore()
          store.loadingState = state as any

          // Act & Assert
          expect(store.isLoading).toBe(false)
        }
      )
    })

    /**
     * hasError getter
     */
    describe('hasError', () => {
      it('should return true when loadingState is error', () => {
        // Arrange
        const store = useRecommendationStore()
        store.loadingState = 'error'

        // Act & Assert
        expect(store.hasError).toBe(true)
      })

      it.each(['idle', 'loading', 'success'])(
        'should return false when loadingState is %s',
        (state) => {
          // Arrange
          const store = useRecommendationStore()
          store.loadingState = state as any

          // Act & Assert
          expect(store.hasError).toBe(false)
        }
      )
    })

    /**
     * isSuccess getter
     */
    describe('isSuccess', () => {
      it('should return true when loadingState is success', () => {
        // Arrange
        const store = useRecommendationStore()
        store.loadingState = 'success'

        // Act & Assert
        expect(store.isSuccess).toBe(true)
      })

      it.each(['idle', 'loading', 'error'])(
        'should return false when loadingState is %s',
        (state) => {
          // Arrange
          const store = useRecommendationStore()
          store.loadingState = state as any

          // Act & Assert
          expect(store.isSuccess).toBe(false)
        }
      )
    })

    /**
     * isEmpty getter
     */
    describe('isEmpty', () => {
      it('should return true when success state with no recommendations', () => {
        // Arrange
        const store = useRecommendationStore()
        store.loadingState = 'success'
        store.recommendations = []

        // Act & Assert
        expect(store.isEmpty).toBe(true)
      })

      it('should return false when success state with recommendations', () => {
        // Arrange
        const store = useRecommendationStore()
        store.loadingState = 'success'
        store.recommendations = [createMockRecommendation('AAPL')]

        // Act & Assert
        expect(store.isEmpty).toBe(false)
      })

      it('should return false when not in success state', () => {
        // Arrange
        const store = useRecommendationStore()
        store.loadingState = 'idle'
        store.recommendations = []

        // Act & Assert
        expect(store.isEmpty).toBe(false)
      })
    })

    /**
     * strongBuyCount getter
     */
    describe('strongBuyCount', () => {
      it('should return 0 when no recommendations', () => {
        // Arrange
        const store = useRecommendationStore()
        store.recommendations = []

        // Act & Assert
        expect(store.strongBuyCount).toBe(0)
      })

      it('should count Strong Buy recommendations correctly', () => {
        // Arrange
        const store = useRecommendationStore()
        store.recommendations = [
          createMockRecommendation('AAPL', 'Strong Buy'),
          createMockRecommendation('GOOGL', 'Buy'),
          createMockRecommendation('MSFT', 'Strong Buy'),
          createMockRecommendation('TSLA', 'Hold'),
          createMockRecommendation('AMZN', 'Strong Buy'),
        ]

        // Act & Assert
        expect(store.strongBuyCount).toBe(3)
      })

      it('should return 0 when no Strong Buy recommendations', () => {
        // Arrange
        const store = useRecommendationStore()
        store.recommendations = [
          createMockRecommendation('AAPL', 'Buy'),
          createMockRecommendation('GOOGL', 'Hold'),
        ]

        // Act & Assert
        expect(store.strongBuyCount).toBe(0)
      })
    })

    /**
     * buyCount getter
     */
    describe('buyCount', () => {
      it('should return 0 when no recommendations', () => {
        // Arrange
        const store = useRecommendationStore()
        store.recommendations = []

        // Act & Assert
        expect(store.buyCount).toBe(0)
      })

      it('should count Buy recommendations correctly', () => {
        // Arrange
        const store = useRecommendationStore()
        store.recommendations = [
          createMockRecommendation('AAPL', 'Strong Buy'),
          createMockRecommendation('GOOGL', 'Buy'),
          createMockRecommendation('MSFT', 'Buy'),
          createMockRecommendation('TSLA', 'Hold'),
          createMockRecommendation('AMZN', 'Buy'),
        ]

        // Act & Assert
        expect(store.buyCount).toBe(3)
      })

      it('should return 0 when no Buy recommendations', () => {
        // Arrange
        const store = useRecommendationStore()
        store.recommendations = [
          createMockRecommendation('AAPL', 'Strong Buy'),
          createMockRecommendation('GOOGL', 'Hold'),
        ]

        // Act & Assert
        expect(store.buyCount).toBe(0)
      })
    })

    /**
     * averageScore getter
     */
    describe('averageScore', () => {
      it('should return 0 when no recommendations', () => {
        // Arrange
        const store = useRecommendationStore()
        store.recommendations = []

        // Act & Assert
        expect(store.averageScore).toBe(0)
      })

      it('should calculate average score correctly', () => {
        // Arrange
        const store = useRecommendationStore()
        store.recommendations = [
          createMockRecommendation('AAPL', 'Strong Buy', 10.0),
          createMockRecommendation('GOOGL', 'Buy', 8.0),
          createMockRecommendation('MSFT', 'Buy', 7.0),
          createMockRecommendation('TSLA', 'Hold', 5.0),
        ]

        // Act & Assert
        // Average: (10 + 8 + 7 + 5) / 4 = 7.5
        expect(store.averageScore).toBe(7.5)
      })

      it('should calculate average score with decimals', () => {
        // Arrange
        const store = useRecommendationStore()
        store.recommendations = [
          createMockRecommendation('AAPL', 'Strong Buy', 8.5),
          createMockRecommendation('GOOGL', 'Buy', 7.2),
          createMockRecommendation('MSFT', 'Hold', 6.3),
        ]

        // Act & Assert
        // Average: (8.5 + 7.2 + 6.3) / 3 = 7.333...
        expect(store.averageScore).toBeCloseTo(7.333, 2)
      })
    })
  })

  /**
   * Tests de Actions
   *
   * Las actions modifican el estado del store.
   * No mockeamos HTTP calls aquí, solo testeamos la lógica del store.
   */
  describe('Actions', () => {
    /**
     * updateFilters action
     */
    describe('updateFilters', () => {
      it('should update filters with partial filters', () => {
        // Arrange
        const store = useRecommendationStore()
        const initialFilters = { ...store.filters }

        // Act
        store.updateFilters({ limit: 20 })

        // Assert
        expect(store.filters).toEqual({
          limit: 20,
          min_score: initialFilters.min_score,
        })
      })

      it('should update multiple filter properties', () => {
        // Arrange
        const store = useRecommendationStore()

        // Act
        store.updateFilters({ limit: 30, min_score: 7.5 })

        // Assert
        expect(store.filters).toEqual({
          limit: 30,
          min_score: 7.5,
        })
      })

      it('should preserve other filters when updating one', () => {
        // Arrange
        const store = useRecommendationStore()
        store.filters = { limit: 15, min_score: 6.0 }

        // Act
        store.updateFilters({ min_score: 8.0 })

        // Assert
        expect(store.filters).toEqual({
          limit: 15,
          min_score: 8.0,
        })
      })
    })

    /**
     * resetFilters action
     */
    describe('resetFilters', () => {
      it('should reset filters to default values', () => {
        // Arrange
        const store = useRecommendationStore()
        store.filters = { limit: 50, min_score: 9.0 }

        // Act
        store.resetFilters()

        // Assert
        expect(store.filters).toEqual({
          limit: 10,
          min_score: 5.0,
        })
      })
    })

    /**
     * clearCurrentRecommendation action
     */
    describe('clearCurrentRecommendation', () => {
      it('should clear currentRecommendation', () => {
        // Arrange
        const store = useRecommendationStore()
        store.currentRecommendation = createMockRecommendation('AAPL')

        // Act
        store.clearCurrentRecommendation()

        // Assert
        expect(store.currentRecommendation).toBeNull()
      })

      it('should do nothing if currentRecommendation is already null', () => {
        // Arrange
        const store = useRecommendationStore()
        store.currentRecommendation = null

        // Act
        store.clearCurrentRecommendation()

        // Assert
        expect(store.currentRecommendation).toBeNull()
      })
    })
  })
})

/**
 * Helper function para crear mock recommendations
 *
 * Esto reduce la repetición de código en los tests.
 *
 * @param ticker - Símbolo del stock
 * @param recommendation - Categoría de recomendación (default: 'Buy')
 * @param score - Score del stock (default: 8.0)
 * @returns Mock StockRecommendation object
 */
function createMockRecommendation(
  ticker: string,
  recommendation: string = 'Buy',
  score: number = 8.0
): StockRecommendation {
  return {
    stock: {
      ticker,
      name: `${ticker} Inc.`,
      sector: 'Technology',
      industry: 'Software',
      country: 'United States',
      market_cap: 1000000000,
    },
    score,
    recommendation,
    last_updated: '2024-01-01T00:00:00Z',
    factors: {
      target_price_vs_current: 15.5,
      current_price: 150.0,
      target_price: 175.0,
      strong_buy_count: 10,
      buy_count: 5,
      hold_count: 2,
      sell_count: 1,
      strong_sell_count: 0,
    },
  }
}
