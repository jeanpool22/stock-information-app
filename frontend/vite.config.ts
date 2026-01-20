/// <reference types="vitest" />
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath, URL } from 'node:url'

// https://vite.dev/config/
export default defineConfig({
  plugins: [vue()],

  // Alias para imports más limpios
  // Permite usar '@' en lugar de rutas relativas
  // Ejemplo: import Component from '@/components/MyComponent.vue'
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    }
  },

  // Configuración del servidor de desarrollo
  server: {
    port: 5173,
    // Proxy para evitar problemas de CORS en desarrollo
    // Redirige las peticiones a /api hacia el backend
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      }
    }
  },

  // Configuración de Vitest para tests unitarios
  test: {
    globals: true,
    environment: 'happy-dom',
  }
})
