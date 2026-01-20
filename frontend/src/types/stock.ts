import type { PaginatedResponse } from './pagination'

export interface Stock {
  id: string
  ticker: string
  company_name: string
  target_from: number
  target_to: number
  action: string
  rating_prior: string
  rating_current: string
  published_at: string
  external_id: string
  created_at: string
  updated_at: string
}

export interface PaginatedStocksResponse extends PaginatedResponse<Stock> {}

export type SortField = 'ticker' | 'company_name'

export type SortOrder = 'asc' | 'desc'
