import axios, { AxiosError } from 'axios'
import type { AxiosInstance, AxiosResponse, InternalAxiosRequestConfig } from 'axios'

const BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'

const api: AxiosInstance = axios.create({
  baseURL: BASE_URL,
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
})

api.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    if (import.meta.env.DEV) {
      console.log(`🚀 [API Request] ${config.method?.toUpperCase()} ${config.url}`)
      if (config.params) {
        console.log('   Params:', config.params)
      }
    }

    return config
  },
  (error: AxiosError) => {
    console.error('❌ [Request Error]', error)
    return Promise.reject(error)
  }
)

api.interceptors.response.use(
  (response: AxiosResponse) => {
    if (import.meta.env.DEV) {
      console.log(`✅ [API Response] ${response.config.url}`, response.data)
    }
    return response
  },
  (error: AxiosError) => {
    console.error('❌ [Response Error]', error.message)

    if (error.response) {
      const status = error.response.status
      const data = error.response.data as any
      const message = data?.message || error.message

      switch (status) {
        case 400:
          console.error('Bad Request:', message)
          break
        case 401:
          console.error('Unauthorized:', message)
          break
        case 403:
          console.error('Forbidden:', message)
          break
        case 404:
          console.error('Not Found:', message)
          break
        case 500:
          console.error('Internal Server Error:', message)
          break
        case 503:
          console.error('Service Unavailable:', message)
          break
        default:
          console.error(`Error ${status}:`, message)
      }
    } else if (error.request) {
      console.error('Network Error: No se recibió respuesta del servidor')
      console.error('Verifica que el backend esté corriendo en', BASE_URL)
    } else {
      console.error('Request Setup Error:', error.message)
    }

    return Promise.reject(error)
  }
)

export default api
