import type { Stock } from './stock'

export interface RecommendationMetrics {
  score_potencial: number
  score_rating: number
  score_accion: number
  score_frescura: number
}

export type RatingChange = 'improved' | 'maintained' | 'worsened'

export type RecommendationCategory = 'Strong Buy' | 'Buy' | 'Hold' | 'Consider' | 'Avoid'

export interface StockRecommendation {
  stock: Stock
  score: number
  potencial: number
  rating_change: RatingChange
  days_old: number
  recommendation: RecommendationCategory
  reason: string
  metrics: RecommendationMetrics
}

export interface RecommendationStats {
  total_analyzed: number
  total_eligible: number
  average_score: number
  generated_at: string
}

export interface RecommendationResponse {
  success: boolean
  data: StockRecommendation[]
  stats: RecommendationStats
}

export interface RecommendationFilters {
  limit?: number
  min_score?: number
}
