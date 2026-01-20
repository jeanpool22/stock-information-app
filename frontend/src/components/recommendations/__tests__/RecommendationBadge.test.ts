/**
 * Tests para RecommendationBadge.vue
 *
 * Pruebas unitarias que verifican:
 * 1. Renderizado correcto para cada categoría
 * 2. Aplicación de clases CSS correctas
 * 3. Comportamiento de diferentes tamaños (sm, md, lg)
 * 4. Formateo correcto del score
 */

import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import RecommendationBadge from '../RecommendationBadge.vue'
import type { RecommendationCategory } from '@/types/recommendation'

/**
 * Suite de tests para RecommendationBadge
 */
describe('RecommendationBadge', () => {
  /**
   * Tests de renderizado para cada categoría
   *
   * Usa table-driven tests para verificar que cada categoría
   * se renderiza con el texto y los colores correctos.
   */
  describe('renderizado por categoría', () => {
    // Tabla de casos de prueba
    const testCases: Array<{
      recommendation: RecommendationCategory
      score: number
      expectedText: string
      expectedBg: string
      expectedIcon: string
    }> = [
      {
        recommendation: 'Strong Buy',
        score: 9.5,
        expectedText: 'Strong Buy',
        expectedBg: 'bg-green-600',
        expectedIcon: '🟢',
      },
      {
        recommendation: 'Buy',
        score: 7.8,
        expectedText: 'Buy',
        expectedBg: 'bg-green-500',
        expectedIcon: '🟢',
      },
      {
        recommendation: 'Hold',
        score: 6.2,
        expectedText: 'Hold',
        expectedBg: 'bg-yellow-500',
        expectedIcon: '🟡',
      },
      {
        recommendation: 'Consider',
        score: 4.5,
        expectedText: 'Consider',
        expectedBg: 'bg-orange-500',
        expectedIcon: '🟠',
      },
      {
        recommendation: 'Avoid',
        score: 2.1,
        expectedText: 'Avoid',
        expectedBg: 'bg-red-600',
        expectedIcon: '🔴',
      },
    ]

    // Iterar sobre cada caso de prueba
    testCases.forEach(({ recommendation, score, expectedText, expectedBg, expectedIcon }) => {
      it(`renderiza correctamente para ${recommendation}`, () => {
        // Arrange
        const wrapper = mount(RecommendationBadge, {
          props: {
            recommendation,
            score,
          },
        })

        // Assert - verifica que el texto se muestra
        expect(wrapper.text()).toContain(expectedText)

        // Assert - verifica que tiene la clase de color de fondo en el HTML
        const html = wrapper.html()
        expect(html).toContain(expectedBg)

        // Assert - verifica que muestra el ícono correcto (en tamaño md)
        expect(wrapper.text()).toContain(expectedIcon)
      })
    })
  })

  /**
   * Tests de aplicación de clases CSS
   *
   * Verifica que las clases de Tailwind se aplican correctamente.
   */
  describe('clases CSS', () => {
    it('aplica clases base correctamente', () => {
      // Arrange & Act
      const wrapper = mount(RecommendationBadge, {
        props: {
          recommendation: 'Buy',
          score: 8.0,
        },
      })

      // Assert - clases base en el HTML
      const html = wrapper.html()
      expect(html).toContain('inline-flex')
      expect(html).toContain('items-center')
      expect(html).toContain('rounded-full')
      expect(html).toContain('font-semibold')
      expect(html).toContain('border-2')
    })

    it('aplica clases de color específicas para Strong Buy', () => {
      // Arrange & Act
      const wrapper = mount(RecommendationBadge, {
        props: {
          recommendation: 'Strong Buy',
          score: 9.5,
        },
      })

      // Assert - verificar en HTML
      const html = wrapper.html()
      expect(html).toContain('bg-green-600')
      expect(html).toContain('text-white')
      expect(html).toContain('border-green-700')
    })

    it('aplica clases de color específicas para Avoid', () => {
      // Arrange & Act
      const wrapper = mount(RecommendationBadge, {
        props: {
          recommendation: 'Avoid',
          score: 1.5,
        },
      })

      // Assert - verificar en HTML
      const html = wrapper.html()
      expect(html).toContain('bg-red-600')
      expect(html).toContain('text-white')
      expect(html).toContain('border-red-700')
    })
  })

  /**
   * Tests de tamaños (prop size)
   *
   * Verifica que los diferentes tamaños aplican las clases correctas
   * y muestran/ocultan elementos apropiadamente.
   */
  describe('prop size', () => {
    // Tabla de casos de prueba para tamaños
    const sizeTestCases: Array<{
      size: 'sm' | 'md' | 'lg'
      expectedClasses: string[]
      shouldShowIcon: boolean
      shouldShowScore: boolean
    }> = [
      {
        size: 'sm',
        expectedClasses: ['px-2', 'py-1', 'text-xs'],
        shouldShowIcon: false,
        shouldShowScore: false,
      },
      {
        size: 'md',
        expectedClasses: ['px-3', 'py-1.5', 'text-sm'],
        shouldShowIcon: true,
        shouldShowScore: true,
      },
      {
        size: 'lg',
        expectedClasses: ['px-4', 'py-2', 'text-base'],
        shouldShowIcon: true,
        shouldShowScore: true,
      },
    ]

    sizeTestCases.forEach(({ size, expectedClasses, shouldShowIcon, shouldShowScore }) => {
      it(`aplica clases correctas para size="${size}"`, () => {
        // Arrange & Act
        const wrapper = mount(RecommendationBadge, {
          props: {
            recommendation: 'Buy',
            score: 7.5,
            size,
          },
        })

        // Assert - clases de tamaño en el HTML
        const html = wrapper.html()
        expectedClasses.forEach((className) => {
          expect(html).toContain(className)
        })
      })

      it(`${shouldShowIcon ? 'muestra' : 'oculta'} ícono cuando size="${size}"`, () => {
        // Arrange & Act
        const wrapper = mount(RecommendationBadge, {
          props: {
            recommendation: 'Buy',
            score: 7.5,
            size,
          },
        })

        // Assert - ícono
        const text = wrapper.text()
        if (shouldShowIcon) {
          expect(text).toContain('🟢')
        } else {
          expect(text).not.toContain('🟢')
        }
      })

      it(`${shouldShowScore ? 'muestra' : 'oculta'} score cuando size="${size}"`, () => {
        // Arrange & Act
        const wrapper = mount(RecommendationBadge, {
          props: {
            recommendation: 'Buy',
            score: 7.5,
            size,
          },
        })

        // Assert - score numérico entre paréntesis
        const text = wrapper.text()
        if (shouldShowScore) {
          expect(text).toContain('(7.5)')
        } else {
          expect(text).not.toContain('(7.5)')
        }
      })
    })

    it('usa size="md" por defecto cuando no se especifica', () => {
      // Arrange & Act
      const wrapper = mount(RecommendationBadge, {
        props: {
          recommendation: 'Hold',
          score: 6.0,
        },
      })

      // Assert - debe tener clases de tamaño md en el HTML
      const html = wrapper.html()
      expect(html).toContain('px-3')
      expect(html).toContain('py-1.5')
      expect(html).toContain('text-sm')

      // Assert - debe mostrar ícono y score (comportamiento de md)
      const text = wrapper.text()
      expect(text).toContain('🟡')
      expect(text).toContain('(6.0)')
    })
  })

  /**
   * Tests de formateo del score
   *
   * Verifica que el score se formatea correctamente con un decimal.
   */
  describe('formateo del score', () => {
    const formatTestCases: Array<{
      score: number
      expectedFormatted: string
    }> = [
      { score: 9, expectedFormatted: '9.0' },
      { score: 7.5, expectedFormatted: '7.5' },
      { score: 6.23, expectedFormatted: '6.2' },
      { score: 4.99, expectedFormatted: '5.0' },
      { score: 3.14159, expectedFormatted: '3.1' },
    ]

    formatTestCases.forEach(({ score, expectedFormatted }) => {
      it(`formatea score ${score} como ${expectedFormatted}`, () => {
        // Arrange & Act
        const wrapper = mount(RecommendationBadge, {
          props: {
            recommendation: 'Buy',
            score,
            size: 'md', // Para que muestre el score
          },
        })

        // Assert
        expect(wrapper.text()).toContain(`(${expectedFormatted})`)
      })
    })
  })

  /**
   * Tests de estructura del componente
   *
   * Verifica que el HTML generado tiene la estructura esperada.
   */
  describe('estructura del componente', () => {
    it('renderiza un div como elemento raíz', () => {
      // Arrange & Act
      const wrapper = mount(RecommendationBadge, {
        props: {
          recommendation: 'Buy',
          score: 8.0,
        },
      })

      // Assert
      expect(wrapper.element.tagName).toBe('DIV')
    })

    it('muestra el texto de la recomendación en un span', () => {
      // Arrange & Act
      const wrapper = mount(RecommendationBadge, {
        props: {
          recommendation: 'Strong Buy',
          score: 9.5,
          size: 'md',
        },
      })

      // Assert
      const spans = wrapper.findAll('span')
      expect(spans.length).toBeGreaterThan(0)

      // El segundo span debe contener el texto de la recomendación
      const recommendationSpan = spans.find((span) => span.text() === 'Strong Buy')
      expect(recommendationSpan).toBeTruthy()
    })
  })
})
