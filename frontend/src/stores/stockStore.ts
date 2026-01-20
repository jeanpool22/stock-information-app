import { defineStore } from 'pinia'
import type { Stock, SortField, SortOrder, LoadingState } from '@/types'
import { getStocks, getStockById, type GetStocksParams } from '@/services/stockService'

interface StockStoreState {
  stocks: Stock[]
  currentStock: Stock | null
  totalCount: number

  currentPage: number
  pageSize: number
  totalPages: number
  hasNextPage: boolean
  hasPrevPage: boolean

  searchTerm: string

  sortBy: SortField
  sortOrder: SortOrder

  loadingState: LoadingState
  error: string | null
}

export const useStockStore = defineStore('stock', {
  state: (): StockStoreState => ({
    stocks: [],
    currentStock: null,
    totalCount: 0,

    currentPage: 1,
    pageSize: 20,
    totalPages: 0,
    hasNextPage: false,
    hasPrevPage: false,

    searchTerm: '',

    sortBy: 'ticker',
    sortOrder: 'asc',

    loadingState: 'idle',
    error: null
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
      return this.isSuccess && this.totalCount === 0
    },

    hasNoResults(): boolean {
      return this.isSuccess && this.totalCount === 0 && this.searchTerm !== ''
    }
  },

  actions: {
    async fetchStocks() {
      this.loadingState = 'loading'
      this.error = null

      try {
        const params: GetStocksParams = {
          page: this.currentPage,
          pageSize: this.pageSize,
          search: this.searchTerm,
          sortBy: this.sortBy,
          sortOrder: this.sortOrder,
        }

        const response = await getStocks(params)

        this.stocks = response.data
        this.totalCount = response.pagination.totalCount
        this.totalPages = response.pagination.totalPages
        this.hasNextPage = response.pagination.hasNextPage
        this.hasPrevPage = response.pagination.hasPrevPage

        this.loadingState = 'success'
      } catch (err: any) {
        this.loadingState = 'error'
        this.error =
          err.response?.data?.message || err.message || 'Error al cargar stocks desde el servidor'
        console.error('Error al cargar stocks:', err)

        this.stocks = []
        this.totalCount = 0
        this.totalPages = 0
      }
    },

    async fetchStockById(id: string): Promise<Stock | null> {
      this.loadingState = 'loading'
      this.error = null
      this.currentStock = null

      try {
        const stock = await getStockById(id)

        this.currentStock = stock
        this.loadingState = 'success'
        return stock
      } catch (err: any) {
        this.loadingState = 'error'

        if (err.response?.status === 404) {
          this.error = `Stock con ID ${id} no encontrado`
        } else {
          this.error = err.response?.data?.message || err.message || 'Error al buscar stock'
        }

        console.error('Error al buscar stock por ID:', err)
        return null
      }
    },

    setSearchTerm(term: string) {
      this.searchTerm = term
      this.currentPage = 1
    },

    clearSearch() {
      this.searchTerm = ''
      this.currentPage = 1
    },

    setSorting(field: SortField) {
      if (this.sortBy === field) {
        this.sortOrder = this.sortOrder === 'asc' ? 'desc' : 'asc'
      } else {
        this.sortBy = field
        this.sortOrder = 'asc'
      }

      this.currentPage = 1
    },

    nextPage() {
      if (this.hasNextPage) {
        this.currentPage++
      }
    },

    prevPage() {
      if (this.hasPrevPage) {
        this.currentPage--
      }
    },

    goToPage(page: number) {
      if (page >= 1 && page <= this.totalPages) {
        this.currentPage = page
      }
    },

    setPageSize(size: number) {
      if (size > 0) {
        this.pageSize = size
        this.currentPage = 1
      }
    },

    resetFilters() {
      this.searchTerm = ''
      this.sortBy = 'ticker'
      this.sortOrder = 'asc'
      this.currentPage = 1
      this.pageSize = 20
    },

    clearCurrentStock() {
      this.currentStock = null
    }
  }
})
