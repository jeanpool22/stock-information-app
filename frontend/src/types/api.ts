export interface ApiResponse<T> {
  success: boolean
  message?: string
  data: T
}

export interface PaginatedApiResponse<T> {
  success: boolean
  message?: string
  data: T[]
  pagination: {
    page: number
    pageSize: number
    totalCount: number
    totalPages: number
    hasNextPage: boolean
    hasPrevPage: boolean
  }
}
