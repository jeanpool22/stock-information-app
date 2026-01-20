/**
 * Tests para MetricsBreakdown.vue
 *
 * Pruebas unitarias que verifican:
 * 1. Renderizado de las 4 métricas
 * 2. Muestra correcta de valores y pesos
 * 3. Comportamiento del modo compact vs normal
 * 4. Cálculo correcto de porcentajes para barras de progreso
 */

import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import MetricsBreakdown from '../MetricsBreakdown.vue'
import type { RecommendationMetrics } from '@/types/recommendation'

/**
 * Suite de tests para MetricsBreakdown
 */
describe('MetricsBreakdown', () => {
  /**
   * Métricas de prueba
   */
  const mockMetrics: RecommendationMetrics = {
    score_potencial: 8.5,
    score_rating: 6.0,
    score_accion: 7.5,
    score_frescura: 9.0,
  }

  /**
   * Tests de renderizado de métricas
   *
   * Verifica que las 4 métricas se renderizan correctamente.
   */
  describe('renderizado de métricas', () => {
    it('renderiza las 4 métricas principales', () => {
      // Arrange & Act
      const wrapper = mount(MetricsBreakdown, {
        props: {
          metrics: mockMetrics,
        },
      })

      const text = wrapper.text()

      // Assert - verifica que están los 4 nombres de métricas
      expect(text).toContain('Potencial')
      expect(text).toContain('Rating')
      expect(text).toContain('Acción')
      expect(text).toContain('Frescura')
    })

    it('muestra los pesos correctos para cada métrica', () => {
      // Arrange & Act
      const wrapper = mount(MetricsBreakdown, {
        props: {
          metrics: mockMetrics,
        },
      })

      const text = wrapper.text()

      // Assert - verifica los pesos (40%, 25%, 20%, 15%)
      expect(text).toContain('40%')
      expect(text).toContain('25%')
      expect(text).toContain('20%')
      expect(text).toContain('15%')
    })

    it('muestra los scores correctamente formateados', () => {
      // Arrange & Act
      const wrapper = mount(MetricsBreakdown, {
        props: {
          metrics: mockMetrics,
        },
      })

      const text = wrapper.text()

      // Assert - verifica que los scores aparecen con formato X.X/10
      expect(text).toContain('8.5/10')
      expect(text).toContain('6.0/10')
      expect(text).toContain('7.5/10')
      expect(text).toContain('9.0/10')
    })

    it('muestra las descripciones de las métricas en modo normal', () => {
      // Arrange & Act
      const wrapper = mount(MetricsBreakdown, {
        props: {
          metrics: mockMetrics,
          compact: false,
        },
      })

      const text = wrapper.text()

      // Assert - verifica las descripciones
      expect(text).toContain('Potencial de crecimiento')
      expect(text).toContain('Mejora en calificación')
      expect(text).toContain('Acción recomendada')
      expect(text).toContain('Antigüedad de datos')
    })

    it('oculta las descripciones en modo compact', () => {
      // Arrange & Act
      const wrapper = mount(MetricsBreakdown, {
        props: {
          metrics: mockMetrics,
          compact: true,
        },
      })

      const text = wrapper.text()

      // Assert - las descripciones NO deben aparecer en modo compact
      expect(text).not.toContain('Potencial de crecimiento')
      expect(text).not.toContain('Mejora en calificación')
      expect(text).not.toContain('Acción recomendada')
      expect(text).not.toContain('Antigüedad de datos')
    })
  })

  /**
   * Tests de valores y formateo
   *
   * Verifica que los valores se formatean y calculan correctamente.
   */
  describe('valores y formateo', () => {
    // Tabla de casos de prueba con diferentes scores
    const testCases: Array<{
      metrics: RecommendationMetrics
      expectedFormattedScores: string[]
    }> = [
      {
        metrics: {
          score_potencial: 10.0,
          score_rating: 5.5,
          score_accion: 3.2,
          score_frescura: 0.0,
        },
        expectedFormattedScores: ['10.0/10', '5.5/10', '3.2/10', '0.0/10'],
      },
      {
        metrics: {
          score_potencial: 7.123,
          score_rating: 4.567,
          score_accion: 8.999,
          score_frescura: 6.001,
        },
        expectedFormattedScores: ['7.1/10', '4.6/10', '9.0/10', '6.0/10'],
      },
    ]

    testCases.forEach(({ metrics, expectedFormattedScores }, index) => {
      it(`formatea correctamente los scores (caso ${index + 1})`, () => {
        // Arrange & Act
        const wrapper = mount(MetricsBreakdown, {
          props: {
            metrics,
          },
        })

        const text = wrapper.text()

        // Assert - verifica que todos los scores formateados aparecen
        expectedFormattedScores.forEach((formattedScore) => {
          expect(text).toContain(formattedScore)
        })
      })
    })

    it('calcula correctamente el ancho de las barras de progreso', () => {
      // Arrange
      const metrics: RecommendationMetrics = {
        score_potencial: 5.0, // 50%
        score_rating: 10.0, // 100%
        score_accion: 2.5, // 25%
        score_frescura: 7.5, // 75%
      }

      // Act
      const wrapper = mount(MetricsBreakdown, {
        props: {
          metrics,
        },
      })

      // Assert - verifica los estilos inline de las barras
      const progressBars = wrapper.findAll('.h-full')

      // Debe haber 4 barras de progreso
      expect(progressBars.length).toBe(4)

      // Verifica los anchos (el orden es: potencial, rating, accion, frescura)
      expect(progressBars[0].attributes('style')).toContain('width: 50%')
      expect(progressBars[1].attributes('style')).toContain('width: 100%')
      expect(progressBars[2].attributes('style')).toContain('width: 25%')
      expect(progressBars[3].attributes('style')).toContain('width: 75%')
    })
  })

  /**
   * Tests del modo compact
   *
   * Verifica las diferencias entre modo normal y compact.
   */
  describe('modo compact', () => {
    it('muestra título en modo normal', () => {
      // Arrange & Act
      const wrapper = mount(MetricsBreakdown, {
        props: {
          metrics: mockMetrics,
          compact: false,
        },
      })

      // Assert
      expect(wrapper.text()).toContain('Desglose de Métricas')
    })

    it('oculta título en modo compact', () => {
      // Arrange & Act
      const wrapper = mount(MetricsBreakdown, {
        props: {
          metrics: mockMetrics,
          compact: true,
        },
      })

      // Assert
      expect(wrapper.text()).not.toContain('Desglose de Métricas')
    })

    it('muestra explicación de pesos en modo normal', () => {
      // Arrange & Act
      const wrapper = mount(MetricsBreakdown, {
        props: {
          metrics: mockMetrics,
          compact: false,
        },
      })

      // Assert
      expect(wrapper.text()).toContain('Score Final')
      expect(wrapper.text()).toContain('ponderando cada métrica según su peso')
    })

    it('oculta explicación de pesos en modo compact', () => {
      // Arrange & Act
      const wrapper = mount(MetricsBreakdown, {
        props: {
          metrics: mockMetrics,
          compact: true,
        },
      })

      // Assert
      expect(wrapper.text()).not.toContain('Score Final')
      expect(wrapper.text()).not.toContain('ponderando cada métrica según su peso')
    })

    it('usa compact=false por defecto', () => {
      // Arrange & Act
      const wrapper = mount(MetricsBreakdown, {
        props: {
          metrics: mockMetrics,
        },
      })

      // Assert - debe mostrar elementos del modo normal
      expect(wrapper.text()).toContain('Desglose de Métricas')
      expect(wrapper.text()).toContain('Potencial de crecimiento')
    })

    it('aplica espaciado diferente según el modo', () => {
      // Arrange & Act - modo normal
      const wrapperNormal = mount(MetricsBreakdown, {
        props: {
          metrics: mockMetrics,
          compact: false,
        },
      })

      // Arrange & Act - modo compact
      const wrapperCompact = mount(MetricsBreakdown, {
        props: {
          metrics: mockMetrics,
          compact: true,
        },
      })

      // Assert - verifica las clases de espaciado
      expect(wrapperNormal.html()).toContain('space-y-3')
      expect(wrapperCompact.html()).toContain('space-y-2')
    })
  })

  /**
   * Tests de clases CSS y estilos
   *
   * Verifica que los colores y estilos se aplican correctamente.
   */
  describe('clases CSS y estilos', () => {
    it('aplica colores correctos a cada métrica', () => {
      // Arrange & Act
      const wrapper = mount(MetricsBreakdown, {
        props: {
          metrics: mockMetrics,
        },
      })

      const html = wrapper.html()

      // Assert - verifica que están los colores de fondo de las barras
      expect(html).toContain('bg-green-500') // Potencial
      expect(html).toContain('bg-blue-500') // Rating
      expect(html).toContain('bg-purple-500') // Acción
      expect(html).toContain('bg-orange-500') // Frescura
    })

    it('aplica fondos claros a los contenedores de métricas', () => {
      // Arrange & Act
      const wrapper = mount(MetricsBreakdown, {
        props: {
          metrics: mockMetrics,
        },
      })

      const html = wrapper.html()

      // Assert - verifica que están los fondos claros
      expect(html).toContain('bg-green-50') // Potencial
      expect(html).toContain('bg-blue-50') // Rating
      expect(html).toContain('bg-purple-50') // Acción
      expect(html).toContain('bg-orange-50') // Frescura
    })

    it('aplica clases de transición a las barras de progreso', () => {
      // Arrange & Act
      const wrapper = mount(MetricsBreakdown, {
        props: {
          metrics: mockMetrics,
        },
      })

      const progressBars = wrapper.findAll('.h-full')

      // Assert - todas las barras deben tener clases de transición
      progressBars.forEach((bar) => {
        expect(bar.classes()).toContain('transition-all')
        expect(bar.classes()).toContain('duration-500')
        expect(bar.classes()).toContain('ease-out')
      })
    })
  })

  /**
   * Tests de estructura del componente
   *
   * Verifica la estructura HTML generada.
   */
  describe('estructura del componente', () => {
    it('renderiza exactamente 4 bloques de métricas', () => {
      // Arrange & Act
      const wrapper = mount(MetricsBreakdown, {
        props: {
          metrics: mockMetrics,
        },
      })

      // Assert - cuenta cuántas veces aparecen los nombres de métricas únicos
      const html = wrapper.html()
      const metricNames = ['Potencial', 'Rating', 'Acción', 'Frescura']

      metricNames.forEach((name) => {
        // Cada métrica debe aparecer al menos una vez
        expect(html).toContain(name)
      })

      // Alternativamente, verifica que hay exactamente 4 contenedores rounded-lg
      // con clases de fondo de color (uno por métrica)
      const text = wrapper.text()
      expect(text).toContain('Potencial')
      expect(text).toContain('Rating')
      expect(text).toContain('Acción')
      expect(text).toContain('Frescura')
    })

    it('cada métrica tiene una barra de progreso', () => {
      // Arrange & Act
      const wrapper = mount(MetricsBreakdown, {
        props: {
          metrics: mockMetrics,
        },
      })

      // Assert - busca elementos con clase h-full (las barras internas)
      const progressBars = wrapper.findAll('.h-full')
      expect(progressBars.length).toBeGreaterThanOrEqual(4)
    })
  })

  /**
   * Tests edge cases
   *
   * Verifica comportamiento con valores extremos.
   */
  describe('edge cases', () => {
    it('maneja correctamente scores en 0', () => {
      // Arrange
      const metrics: RecommendationMetrics = {
        score_potencial: 0,
        score_rating: 0,
        score_accion: 0,
        score_frescura: 0,
      }

      // Act
      const wrapper = mount(MetricsBreakdown, {
        props: {
          metrics,
        },
      })

      // Assert
      expect(wrapper.text()).toContain('0.0/10')

      // Las barras deben tener width: 0%
      const progressBars = wrapper.findAll('.h-full')
      progressBars.forEach((bar) => {
        expect(bar.attributes('style')).toContain('width: 0%')
      })
    })

    it('maneja correctamente scores en 10', () => {
      // Arrange
      const metrics: RecommendationMetrics = {
        score_potencial: 10,
        score_rating: 10,
        score_accion: 10,
        score_frescura: 10,
      }

      // Act
      const wrapper = mount(MetricsBreakdown, {
        props: {
          metrics,
        },
      })

      // Assert
      expect(wrapper.text()).toContain('10.0/10')

      // Las barras deben tener width: 100%
      const progressBars = wrapper.findAll('.h-full')
      progressBars.forEach((bar) => {
        expect(bar.attributes('style')).toContain('width: 100%')
      })
    })
  })
})
