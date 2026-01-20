import api from './api'
import type { Stock } from '@/types/stock'
import type { PaginatedApiResponse } from '@/types/api'

export interface GetStocksParams {
  page?: number
  pageSize?: number
  search?: string
  sortBy?: string
  sortOrder?: 'asc' | 'desc'
}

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

export async function getStockById(id: string): Promise<Stock> {
  const response = await api.get<Stock>(`/api/stocks/${id}`)
  return response.data
}

export async function syncStocks(): Promise<{ message: string; count: number }> {
  const response = await api.post<{ message: string; count: number }>('/api/stocks/sync')
  return response.data
}

export function parseAxiosError(error: any): {
  message: string
  type: string
  retryable: boolean
} {
  if (!error.response) {
    return {
      message: 'No se pudo conectar con el servidor. Verifica tu conexión.',
      type: 'network',
      retryable: true,
    }
  }

  const status = error.response.status
  const serverMessage = error.response.data?.message || error.message

  if (status === 404) {
    return {
      message: 'Recurso no encontrado',
      type: 'not_found',
      retryable: false,
    }
  }

  if (status >= 400 && status < 500) {
    return {
      message: serverMessage || 'Error en la solicitud',
      type: 'validation',
      retryable: false,
    }
  }

  if (status >= 500) {
    return {
      message: serverMessage || 'Error en el servidor',
      type: 'server',
      retryable: true,
    }
  }

  return {
    message: 'Error inesperado',
    type: 'unknown',
    retryable: false,
  }
}
