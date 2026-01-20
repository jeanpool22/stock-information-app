-- Migration: 001_create_stocks_table.down.sql
-- Descripción: Rollback de la migración 001 - elimina la tabla stocks
-- Autor: Database Agent
-- Fecha: 2025-12-27
--
-- ADVERTENCIA: Esta migración es DESTRUCTIVA
-- - Elimina la tabla stocks y TODOS sus datos
-- - Elimina el trigger update_stocks_updated_at
-- - Elimina la función update_updated_at_column
-- - Esta acción NO es reversible
--
-- Solo ejecutar en desarrollo o con backup completo de producción

BEGIN;

-- ============================================================================
-- ELIMINAR TRIGGER
-- ============================================================================
-- Primero eliminar el trigger que depende de la función
DROP TRIGGER IF EXISTS update_stocks_updated_at ON stocks;

-- ============================================================================
-- ELIMINAR FUNCIÓN
-- ============================================================================
-- Eliminar la función de actualización de timestamps
DROP FUNCTION IF EXISTS update_updated_at_column();

-- ============================================================================
-- ELIMINAR TABLA
-- ============================================================================
-- CASCADE elimina automáticamente todos los objetos que dependen de esta tabla
-- (índices, constraints, foreign keys, etc.)
DROP TABLE IF EXISTS stocks CASCADE;

-- ============================================================================
-- FINALIZACIÓN
-- ============================================================================

COMMIT;

-- Rollback completado
-- Para volver a crear la tabla, ejecutar: 001_create_stocks_table.up.sql
