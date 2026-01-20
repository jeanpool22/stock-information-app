/**
 * Tailwind CSS v4 Configuration
 *
 * En Tailwind v4, la mayoría de la configuración de tema (colores, espaciado, etc.)
 * se hace en el archivo CSS usando @theme{}.
 *
 * Este archivo config solo se usa para:
 * - Content paths (donde buscar clases)
 * - Plugins
 * - Algunas configuraciones específicas
 */

/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{vue,js,ts,jsx,tsx}",
  ],
  plugins: [],
}
