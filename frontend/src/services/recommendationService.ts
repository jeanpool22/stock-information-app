import api from './api'
import type {
  StockRecommendation,
  RecommendationResponse,
  RecommendationStats,
  RecommendationFilters,
} from '@/types/recommendation'

export async function getRecommendations(
  filters: RecommendationFilters = {}
): Promise<RecommendationResponse> {
  const response = await api.get<RecommendationResponse>('/api/recommendations', {
    params: {
      limit: filters.limit,
      min_score: filters.min_score,
    },
  })

  return response.data
}

export async function getRecommendationStats(): Promise<RecommendationStats> {
  const response = await api.get<{ success: boolean; data: RecommendationStats }>(
    '/api/recommendations/stats'
  )

  return response.data.data
}

export async function getStockRecommendation(ticker: string): Promise<StockRecommendation> {
  const response = await api.get<{ success: boolean; data: StockRecommendation }>(
    `/api/recommendations/stock/${ticker}`
  )

  return response.data.data
}
