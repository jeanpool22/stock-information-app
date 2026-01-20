/**
 * Tests para RecommendationFilters.vue
 *
 * Pruebas unitarias que verifican:
 * 1. Emisión de eventos 'update:modelValue' al cambiar filtros
 * 2. Valores iniciales de los filtros
 * 3. Renderizado de opciones de límite y minScore
 * 4. Two-way binding con v-model
 */

import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import RecommendationFilters from '../RecommendationFilters.vue'
import type { RecommendationFilters as RecommendationFiltersType } from '@/types/recommendation'

/**
 * Suite de tests para RecommendationFilters
 */
describe('RecommendationFilters', () => {
  /**
   * Filtros de prueba por defecto
   */
  const defaultFilters: RecommendationFiltersType = {
    limit: 10,
    min_score: 0,
  }

  /**
   * Tests de renderizado inicial
   *
   * Verifica que el componente se renderiza correctamente con valores iniciales.
   */
  describe('renderizado inicial', () => {
    it('renderiza el título "Filtros"', () => {
      // Arrange & Act
      const wrapper = mount(RecommendationFilters, {
        props: {
          modelValue: defaultFilters,
        },
      })

      // Assert
      expect(wrapper.text()).toContain('Filtros')
    })

    it('muestra las labels de los filtros', () => {
      // Arrange & Act
      const wrapper = mount(RecommendationFilters, {
        props: {
          modelValue: defaultFilters,
        },
      })

      const text = wrapper.text()

      // Assert
      expect(text).toContain('Cantidad de recomendaciones')
      expect(text).toContain('Score mínimo')
    })

    it('muestra información adicional sobre los filtros', () => {
      // Arrange & Act
      const wrapper = mount(RecommendationFilters, {
        props: {
          modelValue: defaultFilters,
        },
      })

      const text = wrapper.text()

      // Assert
      expect(text).toContain('Los filtros se aplican automáticamente')
    })

    it('renderiza dos selects (limit y minScore)', () => {
      // Arrange & Act
      const wrapper = mount(RecommendationFilters, {
        props: {
          modelValue: defaultFilters,
        },
      })

      // Assert
      const selects = wrapper.findAll('select')
      expect(selects.length).toBe(2)
    })
  })

  /**
   * Tests de valores iniciales
   *
   * Verifica que los valores de los filtros se muestran correctamente.
   */
  describe('valores iniciales', () => {
    // Tabla de casos de prueba
    const testCases: Array<{
      filters: RecommendationFiltersType
      expectedLimitText: string
      expectedScoreText: string
    }> = [
      {
        filters: { limit: 10, min_score: 0 },
        expectedLimitText: 'Top 10',
        expectedScoreText: 'Todas (0+)',
      },
      {
        filters: { limit: 5, min_score: 3 },
        expectedLimitText: 'Top 5',
        expectedScoreText: 'Buenas (3+)',
      },
      {
        filters: { limit: 20, min_score: 7 },
        expectedLimitText: 'Top 20',
        expectedScoreText: 'Excelentes (7+)',
      },
      {
        filters: { limit: 50, min_score: 9 },
        expectedLimitText: 'Top 50',
        expectedScoreText: 'Excepcionales (9+)',
      },
    ]

    testCases.forEach(({ filters, expectedLimitText, expectedScoreText }) => {
      it(`muestra valores correctos para limit=${filters.limit} y min_score=${filters.min_score}`, () => {
        // Arrange & Act
        const wrapper = mount(RecommendationFilters, {
          props: {
            modelValue: filters,
          },
        })

        const text = wrapper.text()

        // Assert
        expect(text).toContain(expectedLimitText)
        expect(text).toContain(expectedScoreText)
      })
    })

    it('usa valores por defecto cuando modelValue tiene campos undefined', () => {
      // Arrange & Act
      const wrapper = mount(RecommendationFilters, {
        props: {
          modelValue: {},
        },
      })

      const selects = wrapper.findAll('select')
      const limitSelect = selects[0]
      const scoreSelect = selects[1]

      // Assert - limit debe ser 10 por defecto
      expect((limitSelect.element as HTMLSelectElement).value).toBe('10')

      // Assert - min_score debe ser 0 por defecto
      expect((scoreSelect.element as HTMLSelectElement).value).toBe('0')
    })
  })

  /**
   * Tests de opciones disponibles
   *
   * Verifica que las opciones de los selects son correctas.
   */
  describe('opciones disponibles', () => {
    it('muestra todas las opciones de límite', () => {
      // Arrange & Act
      const wrapper = mount(RecommendationFilters, {
        props: {
          modelValue: defaultFilters,
        },
      })

      const limitSelect = wrapper.findAll('select')[0]
      const options = limitSelect.findAll('option')

      // Assert - debe haber 6 opciones: 5, 10, 15, 20, 25, 50
      expect(options.length).toBe(6)

      // Verifica los valores
      const values = options.map((opt) => opt.element.value)
      expect(values).toEqual(['5', '10', '15', '20', '25', '50'])

      // Verifica los textos
      const texts = options.map((opt) => opt.text())
      expect(texts).toEqual(['Top 5', 'Top 10', 'Top 15', 'Top 20', 'Top 25', 'Top 50'])
    })

    it('muestra todas las opciones de score mínimo', () => {
      // Arrange & Act
      const wrapper = mount(RecommendationFilters, {
        props: {
          modelValue: defaultFilters,
        },
      })

      const scoreSelect = wrapper.findAll('select')[1]
      const options = scoreSelect.findAll('option')

      // Assert - debe haber 5 opciones
      expect(options.length).toBe(5)

      // Verifica los valores
      const values = options.map((opt) => opt.element.value)
      expect(values).toEqual(['0', '3', '5', '7', '9'])

      // Verifica los textos
      const texts = options.map((opt) => opt.text())
      expect(texts).toEqual([
        'Todas (0+)',
        'Buenas (3+)',
        'Muy buenas (5+)',
        'Excelentes (7+)',
        'Excepcionales (9+)',
      ])
    })
  })

  /**
   * Tests de emisión de eventos
   *
   * Verifica que se emite 'update:modelValue' al cambiar los filtros.
   */
  describe('emisión de eventos', () => {
    it('emite update:modelValue al cambiar el límite', async () => {
      // Arrange
      const wrapper = mount(RecommendationFilters, {
        props: {
          modelValue: defaultFilters,
        },
      })

      const limitSelect = wrapper.findAll('select')[0]

      // Act - cambiar el valor del select
      await limitSelect.setValue('20')

      // Assert
      expect(wrapper.emitted('update:modelValue')).toBeTruthy()

      // Verifica el payload del evento
      const emittedEvents = wrapper.emitted('update:modelValue')
      expect(emittedEvents).toHaveLength(1)

      const [payload] = emittedEvents![0]
      expect(payload).toEqual({
        limit: 20,
        min_score: 0,
      })
    })

    it('emite update:modelValue al cambiar el score mínimo', async () => {
      // Arrange
      const wrapper = mount(RecommendationFilters, {
        props: {
          modelValue: defaultFilters,
        },
      })

      const scoreSelect = wrapper.findAll('select')[1]

      // Act - cambiar el valor del select
      await scoreSelect.setValue('7')

      // Assert
      expect(wrapper.emitted('update:modelValue')).toBeTruthy()

      // Verifica el payload del evento
      const emittedEvents = wrapper.emitted('update:modelValue')
      expect(emittedEvents).toHaveLength(1)

      const [payload] = emittedEvents![0]
      expect(payload).toEqual({
        limit: 10,
        min_score: 7,
      })
    })

    it('emite eventos múltiples al cambiar ambos filtros', async () => {
      // Arrange
      const wrapper = mount(RecommendationFilters, {
        props: {
          modelValue: defaultFilters,
        },
      })

      const [limitSelect, scoreSelect] = wrapper.findAll('select')

      // Act - cambiar límite primero
      await limitSelect.setValue('25')

      // Simular actualización de v-model (el padre actualiza la prop)
      await wrapper.setProps({
        modelValue: { limit: 25, min_score: 0 },
      })

      // Cambiar score segundo
      await scoreSelect.setValue('5')

      // Assert
      const emittedEvents = wrapper.emitted('update:modelValue')
      expect(emittedEvents).toHaveLength(2)

      // Primer evento (cambio de límite)
      expect(emittedEvents![0][0]).toEqual({
        limit: 25,
        min_score: 0,
      })

      // Segundo evento (cambio de score)
      expect(emittedEvents![1][0]).toEqual({
        limit: 25,
        min_score: 5,
      })
    })

    it('preserva otros valores al emitir cambios', async () => {
      // Arrange - filtros iniciales con valores específicos
      const customFilters: RecommendationFiltersType = {
        limit: 15,
        min_score: 3,
      }

      const wrapper = mount(RecommendationFilters, {
        props: {
          modelValue: customFilters,
        },
      })

      const limitSelect = wrapper.findAll('select')[0]

      // Act - cambiar solo el límite
      await limitSelect.setValue('50')

      // Assert - el min_score debe preservarse
      const emittedEvents = wrapper.emitted('update:modelValue')
      expect(emittedEvents![0][0]).toEqual({
        limit: 50,
        min_score: 3, // Preservado
      })
    })
  })

  /**
   * Tests de two-way binding
   *
   * Verifica que v-model funciona correctamente.
   */
  describe('two-way binding', () => {
    it('actualiza el select de límite cuando cambia modelValue', async () => {
      // Arrange
      const wrapper = mount(RecommendationFilters, {
        props: {
          modelValue: defaultFilters,
        },
      })

      const limitSelect = wrapper.findAll('select')[0].element as HTMLSelectElement

      // Assert - valor inicial
      expect(limitSelect.value).toBe('10')

      // Act - actualizar prop
      await wrapper.setProps({
        modelValue: { limit: 25, min_score: 0 },
      })

      // Assert - valor actualizado
      expect(limitSelect.value).toBe('25')
    })

    it('actualiza el select de score cuando cambia modelValue', async () => {
      // Arrange
      const wrapper = mount(RecommendationFilters, {
        props: {
          modelValue: defaultFilters,
        },
      })

      const scoreSelect = wrapper.findAll('select')[1].element as HTMLSelectElement

      // Assert - valor inicial
      expect(scoreSelect.value).toBe('0')

      // Act - actualizar prop
      await wrapper.setProps({
        modelValue: { limit: 10, min_score: 9 },
      })

      // Assert - valor actualizado
      expect(scoreSelect.value).toBe('9')
    })
  })

  /**
   * Tests de hints y ayuda
   *
   * Verifica que los textos de ayuda se muestran correctamente.
   */
  describe('hints y ayuda', () => {
    it('muestra hint con el valor actual de límite', async () => {
      // Arrange
      const wrapper = mount(RecommendationFilters, {
        props: {
          modelValue: { limit: 15, min_score: 0 },
        },
      })

      // Assert
      expect(wrapper.text()).toContain('Mostrar las mejores 15 recomendaciones')

      // Act - cambiar el límite
      await wrapper.setProps({
        modelValue: { limit: 5, min_score: 0 },
      })

      // Assert - el hint debe actualizarse
      expect(wrapper.text()).toContain('Mostrar las mejores 5 recomendaciones')
    })

    it('muestra hint con el valor actual de score mínimo', async () => {
      // Arrange
      const wrapper = mount(RecommendationFilters, {
        props: {
          modelValue: { limit: 10, min_score: 5 },
        },
      })

      // Assert
      expect(wrapper.text()).toContain('Filtrar recomendaciones con score ≥ 5')

      // Act - cambiar el score
      await wrapper.setProps({
        modelValue: { limit: 10, min_score: 7 },
      })

      // Assert - el hint debe actualizarse
      expect(wrapper.text()).toContain('Filtrar recomendaciones con score ≥ 7')
    })
  })

  /**
   * Tests de estructura del componente
   *
   * Verifica la estructura HTML generada.
   */
  describe('estructura del componente', () => {
    it('tiene un div raíz con clases de diseño', () => {
      // Arrange & Act
      const wrapper = mount(RecommendationFilters, {
        props: {
          modelValue: defaultFilters,
        },
      })

      // Assert
      const rootDiv = wrapper.find('div')
      expect(rootDiv.classes()).toContain('bg-white')
      expect(rootDiv.classes()).toContain('rounded-lg')
      expect(rootDiv.classes()).toContain('shadow-md')
    })

    it('renderiza el ícono de filtro SVG', () => {
      // Arrange & Act
      const wrapper = mount(RecommendationFilters, {
        props: {
          modelValue: defaultFilters,
        },
      })

      // Assert - busca SVG
      const svg = wrapper.find('svg')
      expect(svg.exists()).toBe(true)
    })

    it('cada select tiene un id único', () => {
      // Arrange & Act
      const wrapper = mount(RecommendationFilters, {
        props: {
          modelValue: defaultFilters,
        },
      })

      const selects = wrapper.findAll('select')

      // Assert
      expect(selects[0].attributes('id')).toBe('limit-select')
      expect(selects[1].attributes('id')).toBe('score-select')
    })

    it('los labels están asociados a los selects correctos', () => {
      // Arrange & Act
      const wrapper = mount(RecommendationFilters, {
        props: {
          modelValue: defaultFilters,
        },
      })

      const labels = wrapper.findAll('label')

      // Assert
      expect(labels[0].attributes('for')).toBe('limit-select')
      expect(labels[1].attributes('for')).toBe('score-select')
    })
  })

  /**
   * Tests de accesibilidad
   *
   * Verifica aspectos básicos de accesibilidad.
   */
  describe('accesibilidad', () => {
    it('todos los selects tienen labels asociados', () => {
      // Arrange & Act
      const wrapper = mount(RecommendationFilters, {
        props: {
          modelValue: defaultFilters,
        },
      })

      const selects = wrapper.findAll('select')
      const labels = wrapper.findAll('label')

      // Assert - debe haber la misma cantidad de labels que selects
      expect(labels.length).toBe(selects.length)

      // Verifica que cada select tiene un label con for
      selects.forEach((select) => {
        const selectId = select.attributes('id')
        const matchingLabel = labels.find((label) => label.attributes('for') === selectId)
        expect(matchingLabel).toBeTruthy()
      })
    })

    it('los selects tienen clases de focus para navegación por teclado', () => {
      // Arrange & Act
      const wrapper = mount(RecommendationFilters, {
        props: {
          modelValue: defaultFilters,
        },
      })

      const selects = wrapper.findAll('select')

      // Assert - verifica clases de focus
      selects.forEach((select) => {
        expect(select.classes()).toContain('focus:outline-none')
        expect(select.classes()).toContain('focus:ring-2')
        expect(select.classes()).toContain('focus:ring-blue-500')
      })
    })
  })
})
