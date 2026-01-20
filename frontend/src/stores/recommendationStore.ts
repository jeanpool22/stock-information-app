import { defineStore } from 'pinia'
import type {
  StockRecommendation,
  RecommendationStats,
  RecommendationFilters,
} from '@/types/recommendation'
import type { LoadingState } from '@/types'
import {
  getRecommendations,
  getRecommendationStats,
  getStockRecommendation,
} from '@/services/recommendationService'

interface RecommendationStoreState {
  recommendations: StockRecommendation[]
  stats: RecommendationStats | null
  currentRecommendation: StockRecommendation | null

  filters: RecommendationFilters

  loadingState: LoadingState
  error: string | null
}

export const useRecommendationStore = defineStore('recommendation', {
  state: (): RecommendationStoreState => ({
    recommendations: [],
    stats: null,
    currentRecommendation: null,

    filters: {
      limit: 10,
      min_score: 5.0,
    },

    loadingState: 'idle',
    error: null,
  }),

  getters: {
    isLoading(): boolean {
      return this.loadingState === 'loading'
    },

    hasError(): boolean {
      return this.loadingState === 'error'
    },

    isSuccess(): boolean {
      return this.loadingState === 'success'
    },

    isEmpty(): boolean {
      return this.isSuccess && this.recommendations.length === 0
    },

    strongBuyRecommendations(): StockRecommendation[] {
      return this.recommendations.filter((r) => r.recommendation === 'Strong Buy')
    },

    buyRecommendations(): StockRecommendation[] {
      return this.recommendations.filter((r) => r.recommendation === 'Buy')
    },

    strongBuyCount(): number {
      return this.strongBuyRecommendations.length
    },

    buyCount(): number {
      return this.buyRecommendations.length
    },

    topRecommendations(): StockRecommendation[] {
      return this.recommendations.slice(0, 3)
    },

    averageScore(): number {
      if (this.recommendations.length === 0) return 0

      const total = this.recommendations.reduce((sum, r) => sum + r.score, 0)
      return total / this.recommendations.length
    },
  },

  actions: {
    async fetchRecommendations() {
      this.loadingState = 'loading'
      this.error = null

      try {
        const response = await getRecommendations(this.filters)

        this.recommendations = response.data
        this.stats = response.stats

        this.loadingState = 'success'
      } catch (err: any) {
        this.loadingState = 'error'
        this.error =
          err.response?.data?.message || err.message || 'Error al cargar recomendaciones'
        console.error('Error al cargar recomendaciones:', err)

        this.recommendations = []
        this.stats = null
      }
    },

    async fetchStats() {
      try {
        const stats = await getRecommendationStats()
        this.stats = stats
      } catch (err: any) {
        console.error('Error al cargar estadísticas:', err)
      }
    },

    async fetchStockRecommendation(ticker: string): Promise<StockRecommendation | null> {
      this.loadingState = 'loading'
      this.error = null
      this.currentRecommendation = null

      try {
        const recommendation = await getStockRecommendation(ticker)

        this.currentRecommendation = recommendation
        this.loadingState = 'success'
        return recommendation
      } catch (err: any) {
        this.loadingState = 'error'

        if (err.response?.status === 404) {
          this.error = `No se encontró recomendación para ${ticker}`
        } else {
          this.error =
            err.response?.data?.message || err.message || 'Error al buscar recomendación'
        }

        console.error('Error al buscar recomendación por ticker:', err)
        return null
      }
    },

    async updateFilters(newFilters: Partial<RecommendationFilters>) {
      this.filters = {
        ...this.filters,
        ...newFilters,
      }

      await this.fetchRecommendations()
    },

    async setLimit(limit: number) {
      await this.updateFilters({ limit })
    },

    async setMinScore(minScore: number) {
      await this.updateFilters({ min_score: minScore })
    },

    async resetFilters() {
      this.filters = {
        limit: 10,
        min_score: 5.0,
      }
      await this.fetchRecommendations()
    },

    clearCurrentRecommendation() {
      this.currentRecommendation = null
    },
  },
})
