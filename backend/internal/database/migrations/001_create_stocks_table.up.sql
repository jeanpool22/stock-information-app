-- Migration: 001_create_stocks_table.up.sql
-- Descripción: Crea la tabla principal de stocks
-- Fecha: 2025-12-29

BEGIN;

-- ============================================================================
-- TABLA: stocks
-- ============================================================================
-- Almacena información de acciones obtenida de la API externa

CREATE TABLE IF NOT EXISTS stocks (
    -- Identificación
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Información básica
    ticker VARCHAR(10) NOT NULL,
    company_name VARCHAR(255) NOT NULL,

    -- Precios objetivo
    target_from DECIMAL(12,2),
    target_to DECIMAL(12,2),

    -- Información del analista
    analyst_firm VARCHAR(255),

    -- Acción y calificaciones
    action VARCHAR(50),
    rating_prior VARCHAR(50),
    rating_current VARCHAR(50),

    -- Timestamps
    published_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    -- Metadata de API externa
    external_id VARCHAR(255) UNIQUE,
    raw_data JSONB
);

-- ============================================================================
-- ÍNDICES
-- ============================================================================

-- Búsqueda por ticker
CREATE INDEX idx_stocks_ticker ON stocks(ticker);

-- Ordenamiento por fecha de publicación
CREATE INDEX idx_stocks_published_at ON stocks(published_at DESC);

-- Búsqueda por nombre de compañía
CREATE INDEX idx_stocks_company_name ON stocks(company_name);

-- Filtrado por tipo de acción
CREATE INDEX idx_stocks_action ON stocks(action);

-- Filtrado por firma de analista
CREATE INDEX idx_stocks_analyst_firm ON stocks(analyst_firm);

-- Paginación eficiente
CREATE INDEX idx_stocks_pagination ON stocks(published_at DESC, id);

-- ============================================================================
-- TRIGGER PARA UPDATED_AT AUTOMÁTICO
-- ============================================================================

CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_stocks_updated_at
    BEFORE UPDATE ON stocks
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- ============================================================================
-- COMENTARIOS
-- ============================================================================

COMMENT ON TABLE stocks IS 'Almacena información de acciones del mercado con datos de análisis y ratings';
COMMENT ON COLUMN stocks.ticker IS 'Símbolo de la acción (ej: AAPL, GOOGL)';
COMMENT ON COLUMN stocks.action IS 'Tipo de acción: upgrade, downgrade, maintain, initiated, reiterated';
COMMENT ON COLUMN stocks.external_id IS 'ID único de la API externa (previene duplicados)';
COMMENT ON COLUMN stocks.raw_data IS 'JSON original de la API externa';

COMMIT;
