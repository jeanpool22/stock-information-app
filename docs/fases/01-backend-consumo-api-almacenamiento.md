# Fase 01: Backend - Consumo de API Externa y Almacenamiento

**Proyecto**: Stock Information App
**Fecha**: 2025-12-27
**Objetivo**: Desarrollar el consumo de la API externa (Cliente ABC) y el almacenamiento de información en CockroachDB

---

## Análisis de Arquitectura

### Complejidad de la Fase
- **Clasificación**: Media-Alta
- **Tiempo estimado**: 3-5 días de desarrollo (19 horas de trabajo efectivo)
- **Componentes principales**: 8 componentes críticos

### Impacto Arquitectural
- Establecimiento de patrones base (Repository, Service Layer)
- Definición de estructura de datos principal
- Configuración de infraestructura (BD, API client)
- Base para todas las fases posteriores

---

## 1. CONFIGURACIÓN INICIAL DEL PROYECTO

### 1.1 Estructura de Directorios
**Prioridad**: CRÍTICA (Debe ser lo primero)
**Tiempo estimado**: 30 minutos

**Acciones**:
- [ ] Crear estructura de directorios según arquitectura definida
- [ ] Inicializar módulo Go con `go mod init`
- [ ] Crear archivos `.gitignore` apropiados
- [ ] Crear archivo `README.md` con instrucciones básicas

**Estructura a crear**:
```
backend/
├── cmd/server/main.go
├── internal/
│   ├── api/handlers/
│   ├── api/middleware/
│   ├── api/routes/
│   ├── config/
│   ├── database/
│   ├── models/
│   ├── repository/
│   └── services/
├── pkg/client/
├── .env.example
└── go.mod
```

**Consideraciones técnicas**:
- Seguir estructura estándar de proyectos Go
- `internal/` previene importación externa
- `pkg/` para código reutilizable
- `cmd/` para puntos de entrada de aplicación

---

### 1.2 Gestión de Configuración
**Prioridad**: CRÍTICA
**Tiempo estimado**: 1 hora
**Dependencias**: Estructura de directorios

**Acciones**:
- [ ] Instalar dependencia `godotenv` para variables de entorno
- [ ] Crear estructura `Config` en `internal/config/config.go`
- [ ] Implementar función `LoadConfig()` con validación
- [ ] Crear `.env.example` con todas las variables necesarias
- [ ] Documentar cada variable de entorno

**Variables de entorno necesarias**:
```bash
# Database
DATABASE_URL=postgresql://user:pass@host:port/dbname?sslmode=verify-full
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=5
DB_CONN_MAX_LIFETIME=5m

# API Externa
EXTERNAL_API_URL=https://api.cliente-abc.com
EXTERNAL_API_KEY=your_api_key_here
EXTERNAL_API_TIMEOUT=30s

# Server
SERVER_PORT=8080
GIN_MODE=debug

# Application
APP_ENV=development
LOG_LEVEL=info
```

**Estructura de Config**:
```go
type Config struct {
    Database DatabaseConfig
    API      APIConfig
    Server   ServerConfig
    App      AppConfig
}

type DatabaseConfig struct {
    URL             string
    MaxOpenConns    int
    MaxIdleConns    int
    ConnMaxLifetime time.Duration
}

type APIConfig struct {
    BaseURL string
    APIKey  string
    Timeout time.Duration
}
```

**Consideraciones de seguridad**:
- NUNCA commitear archivo `.env`
- Validar que todas las variables requeridas existan
- Usar valores por defecto seguros
- Sanitizar URLs y credenciales en logs

---

## 2. CONEXIÓN A BASE DE DATOS

### 2.1 Configuración de CockroachDB
**Prioridad**: CRÍTICA
**Tiempo estimado**: 1.5 horas
**Dependencias**: Configuración inicial

**Acciones**:
- [ ] Instalar driver `pgx/v5` y `pgxpool`
- [ ] Crear función `NewDatabase()` en `internal/database/database.go`
- [ ] Implementar pool de conexiones con configuración óptima
- [ ] Crear función de health check para BD
- [ ] Implementar cierre graceful de conexiones
- [ ] Agregar logging de eventos de conexión

**Pool de Conexiones Optimizado**:
```go
// Configuración para ~100 usuarios concurrentes
MaxOpenConns:    25  // Máximo de conexiones abiertas
MaxIdleConns:    5   // Conexiones en pool idle
ConnMaxLifetime: 5m  // Tiempo de vida de conexión
ConnMaxIdleTime: 30s // Tiempo idle antes de cerrar
```

**Health Check**:
```go
func (db *Database) Ping(ctx context.Context) error {
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()
    return db.pool.Ping(ctx)
}
```

**Consideraciones técnicas**:
- CockroachDB es compatible con PostgreSQL wire protocol
- Usar `pgxpool` para conexiones concurrentes eficientes
- Configurar timeouts apropiados (5s para ping, 30s para queries)
- Habilitar prepared statements para performance
- Usar `context.Context` en todas las operaciones

**Consideraciones de seguridad**:
- Siempre usar SSL/TLS (`sslmode=verify-full`)
- No logear connection string completa
- Validar certificados de CockroachDB Cloud
- Implementar retry logic con exponential backoff

---

### 2.2 Sistema de Migraciones
**Prioridad**: ALTA
**Tiempo estimado**: 1 hora
**Dependencias**: Conexión a BD establecida

**Acciones**:
- [ ] Decidir estrategia de migraciones (golang-migrate vs código propio)
- [ ] Crear directorio `internal/database/migrations/`
- [ ] Implementar función `RunMigrations()`
- [ ] Crear migración inicial con tabla de versiones
- [ ] Documentar proceso de migraciones

**Opción Recomendada: golang-migrate**
```bash
# Instalar
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Crear migración
migrate create -ext sql -dir internal/database/migrations -seq create_stocks_table
```

**Ventajas**:
- Estándar de la industria
- Soporte para rollbacks
- CLI incluida
- Versionado automático

---

## 3. DISEÑO DE SCHEMA DE BASE DE DATOS

### 3.1 Análisis de Datos de API Externa
**Prioridad**: CRÍTICA
**Tiempo estimado**: 1 hora
**Dependencias**: Ninguna (puede hacerse en paralelo)

**Acciones**:
- [ ] Analizar respuesta de API externa (campos, tipos, estructura)
- [ ] Identificar campos obligatorios vs opcionales
- [ ] Determinar tipos de datos apropiados
- [ ] Identificar claves primarias y relaciones
- [ ] Diseñar índices necesarios

**Campos esperados de API** (basado en datos típicos de acciones):
- Ticker/Symbol (identificador único)
- Company name
- Current price
- Target price
- Analyst firm/broker
- Analyst name
- Action (upgrade/downgrade/maintain)
- Rating
- Date/Timestamp
- News headline
- URL to source

---

### 3.2 Diseño de Tabla Principal
**Prioridad**: CRÍTICA
**Tiempo estimado**: 2 horas
**Dependencias**: Análisis de API

**Acciones**:
- [ ] Crear migración SQL para tabla `stocks`
- [ ] Definir todos los campos con tipos apropiados
- [ ] Crear índices para queries frecuentes
- [ ] Agregar constraints (NOT NULL, CHECK, etc.)
- [ ] Implementar timestamps automáticos
- [ ] Documentar schema en comentarios

**Schema Recomendado**:
```sql
-- Migration: 001_create_stocks_table.up.sql

CREATE TABLE IF NOT EXISTS stocks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Stock identification
    ticker VARCHAR(10) NOT NULL,
    company_name VARCHAR(255) NOT NULL,

    -- Price information
    current_price DECIMAL(12,2),
    target_price DECIMAL(12,2),
    target_from DECIMAL(12,2),
    target_to DECIMAL(12,2),

    -- Analyst information
    analyst_firm VARCHAR(255),
    analyst_name VARCHAR(255),
    most_recent TEXT,  -- Campo "mostrecent" de la API

    -- Action and rating
    action VARCHAR(50),  -- upgrade, downgrade, maintain
    rating_current VARCHAR(50),
    rating_prior VARCHAR(50),

    -- News
    headline TEXT,
    news_url TEXT,

    -- Metadata
    published_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    -- API metadata
    external_id VARCHAR(255) UNIQUE,  -- ID de la API externa
    raw_data JSONB  -- Backup del JSON original
);

-- Índices para queries frecuentes
CREATE INDEX idx_stocks_ticker ON stocks(ticker);
CREATE INDEX idx_stocks_published_at ON stocks(published_at DESC);
CREATE INDEX idx_stocks_company_name ON stocks(company_name);
CREATE INDEX idx_stocks_action ON stocks(action);
CREATE INDEX idx_stocks_analyst_firm ON stocks(analyst_firm);

-- Índice compuesto para paginación ordenada
CREATE INDEX idx_stocks_pagination ON stocks(published_at DESC, id);

-- Trigger para updated_at automático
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
```

**Consideraciones técnicas**:
- Usar UUID para IDs (mejor distribución en cluster CockroachDB)
- DECIMAL para precios (evitar problemas de precisión con FLOAT)
- JSONB para raw_data (permite queries flexibles si es necesario)
- Índices en campos de búsqueda y ordenamiento frecuentes
- TIMESTAMP WITH TIME ZONE para compatibilidad internacional
- Campo `external_id` UNIQUE para evitar duplicados

**Consideraciones de performance**:
- Índice compuesto para paginación (evita sort)
- Índices selectivos (solo en campos con alta cardinalidad)
- Con 10K registros, todos los queries < 50ms
- Escala bien hasta 1M+ registros

---

### 3.3 Migración de Rollback
**Prioridad**: MEDIA
**Tiempo estimado**: 15 minutos
**Dependencias**: Migración UP creada

**Acciones**:
- [ ] Crear migración DOWN correspondiente
- [ ] Probar que rollback funciona correctamente

```sql
-- Migration: 001_create_stocks_table.down.sql

DROP TRIGGER IF EXISTS update_stocks_updated_at ON stocks;
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP TABLE IF EXISTS stocks CASCADE;
```

---

## 4. MODELOS DE DATOS

### 4.1 Definición de Structs
**Prioridad**: ALTA
**Tiempo estimado**: 1 hora
**Dependencias**: Schema de BD definido

**Acciones**:
- [ ] Crear `internal/models/stock.go` con struct principal
- [ ] Agregar tags JSON y DB a todos los campos
- [ ] Crear modelos para API externa en `pkg/client/models.go`
- [ ] Implementar funciones de conversión entre modelos
- [ ] Agregar validación básica

**Modelo de Base de Datos**:
```go
// internal/models/stock.go
package models

import (
    "time"
    "github.com/google/uuid"
)

type Stock struct {
    ID          uuid.UUID  `db:"id" json:"id"`

    // Stock identification
    Ticker      string     `db:"ticker" json:"ticker"`
    CompanyName string     `db:"company_name" json:"company_name"`

    // Price information
    CurrentPrice *float64  `db:"current_price" json:"current_price,omitempty"`
    TargetPrice  *float64  `db:"target_price" json:"target_price,omitempty"`
    TargetFrom   *float64  `db:"target_from" json:"target_from,omitempty"`
    TargetTo     *float64  `db:"target_to" json:"target_to,omitempty"`

    // Analyst information
    AnalystFirm  *string   `db:"analyst_firm" json:"analyst_firm,omitempty"`
    AnalystName  *string   `db:"analyst_name" json:"analyst_name,omitempty"`
    MostRecent   *string   `db:"most_recent" json:"most_recent,omitempty"`

    // Action and rating
    Action        *string  `db:"action" json:"action,omitempty"`
    RatingCurrent *string  `db:"rating_current" json:"rating_current,omitempty"`
    RatingPrior   *string  `db:"rating_prior" json:"rating_prior,omitempty"`

    // News
    Headline *string      `db:"headline" json:"headline,omitempty"`
    NewsURL  *string      `db:"news_url" json:"news_url,omitempty"`

    // Metadata
    PublishedAt *time.Time `db:"published_at" json:"published_at,omitempty"`
    CreatedAt   time.Time  `db:"created_at" json:"created_at"`
    UpdatedAt   time.Time  `db:"updated_at" json:"updated_at"`

    // API metadata
    ExternalID  *string    `db:"external_id" json:"external_id,omitempty"`
    RawData     []byte     `db:"raw_data" json:"-"` // JSONB
}

// Para validación
func (s *Stock) Validate() error {
    if s.Ticker == "" {
        return errors.New("ticker is required")
    }
    if s.CompanyName == "" {
        return errors.New("company_name is required")
    }
    return nil
}
```

**Modelo de API Externa**:
```go
// pkg/client/models.go
package client

import "time"

type ExternalStock struct {
    // Mapear según respuesta real de API
    ID           string    `json:"id"`
    Ticker       string    `json:"ticker"`
    Name         string    `json:"name"`
    TargetPrice  float64   `json:"target_price"`
    // ... otros campos según API
}

type ExternalAPIResponse struct {
    Data    []ExternalStock `json:"data"`
    Total   int             `json:"total"`
    Page    int             `json:"page"`
    PerPage int             `json:"per_page"`
}
```

**Función de Conversión**:
```go
// internal/models/stock.go

func FromExternalStock(ext *client.ExternalStock) *Stock {
    stock := &Stock{
        Ticker:      ext.Ticker,
        CompanyName: ext.Name,
        ExternalID:  &ext.ID,
        CreatedAt:   time.Now(),
        UpdatedAt:   time.Now(),
    }

    if ext.TargetPrice > 0 {
        stock.TargetPrice = &ext.TargetPrice
    }

    // Serializar raw data
    if raw, err := json.Marshal(ext); err == nil {
        stock.RawData = raw
    }

    return stock
}
```

**Consideraciones técnicas**:
- Usar punteros para campos opcionales (distinguir entre null y zero value)
- Tags `db` para pgx, `json` para serialización
- Campo `RawData` con tag `json:"-"` (no exponer en API)
- Separar modelos de BD vs modelos de API (evitar acoplamiento)

---

## 5. CLIENTE HTTP PARA API EXTERNA

### 5.1 Implementación de Cliente
**Prioridad**: CRÍTICA
**Tiempo estimado**: 2.5 horas
**Dependencias**: Modelos definidos

**Acciones**:
- [ ] Crear `pkg/client/client.go` con cliente HTTP
- [ ] Implementar timeout y retry logic
- [ ] Agregar autenticación (API key en headers)
- [ ] Implementar manejo de paginación
- [ ] Agregar logging de requests/responses
- [ ] Implementar rate limiting (si es necesario)
- [ ] Crear tests unitarios del cliente

**Cliente HTTP Robusto**:
```go
// pkg/client/client.go
package client

import (
    "context"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "time"
)

type Client struct {
    httpClient *http.Client
    baseURL    string
    apiKey     string
}

type ClientConfig struct {
    BaseURL string
    APIKey  string
    Timeout time.Duration
}

func NewClient(cfg ClientConfig) *Client {
    return &Client{
        httpClient: &http.Client{
            Timeout: cfg.Timeout,
            Transport: &http.Transport{
                MaxIdleConns:        100,
                MaxIdleConnsPerHost: 10,
                IdleConnTimeout:     90 * time.Second,
            },
        },
        baseURL: cfg.BaseURL,
        apiKey:  cfg.APIKey,
    }
}

func (c *Client) FetchStocks(ctx context.Context, page int) (*ExternalAPIResponse, error) {
    url := fmt.Sprintf("%s/stocks?page=%d", c.baseURL, page)

    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, fmt.Errorf("creating request: %w", err)
    }

    // Autenticación
    req.Header.Set("Authorization", "Bearer "+c.apiKey)
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("User-Agent", "StockApp/1.0")

    // Retry logic con exponential backoff
    var resp *http.Response
    maxRetries := 3

    for attempt := 1; attempt <= maxRetries; attempt++ {
        resp, err = c.httpClient.Do(req)

        if err == nil && resp.StatusCode < 500 {
            break // Success o error de cliente (4xx)
        }

        if attempt < maxRetries {
            backoff := time.Duration(attempt*attempt) * time.Second
            time.Sleep(backoff)
        }
    }

    if err != nil {
        return nil, fmt.Errorf("making request: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        body, _ := io.ReadAll(resp.Body)
        return nil, fmt.Errorf("API returned %d: %s", resp.StatusCode, string(body))
    }

    var result ExternalAPIResponse
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, fmt.Errorf("decoding response: %w", err)
    }

    return &result, nil
}
```

**Consideraciones técnicas**:
- Usar `context.Context` para cancelación y timeouts
- Implementar retry solo para errores 5xx (servidor)
- Exponential backoff: 1s, 4s, 9s
- Connection pooling para reusar conexiones
- Timeout razonable (30s por default)

**Consideraciones de seguridad**:
- API key en header Authorization
- NO logear API keys
- Validar certificados SSL
- Sanitizar URLs en logs
- Rate limiting para no abrumar API externa

---

## 6. CAPA DE REPOSITORY

### 6.1 Implementación de Repository Pattern
**Prioridad**: CRÍTICA
**Tiempo estimado**: 2 horas
**Dependencias**: Schema BD, Modelos

**Acciones**:
- [ ] Crear interfaz `StockRepository` en `internal/repository/stock.go`
- [ ] Implementar `pgxStockRepository` con todas las operaciones CRUD
- [ ] Implementar operaciones bulk insert (eficiencia)
- [ ] Agregar manejo de errores apropiado
- [ ] Crear tests de integración

**Interfaz Repository**:
```go
// internal/repository/stock.go
package repository

import (
    "context"
    "github.com/google/uuid"
    "your-module/internal/models"
)

type StockRepository interface {
    // CRUD básico
    Create(ctx context.Context, stock *models.Stock) error
    FindByID(ctx context.Context, id uuid.UUID) (*models.Stock, error)
    FindAll(ctx context.Context, params FindAllParams) ([]*models.Stock, error)
    Update(ctx context.Context, stock *models.Stock) error
    Delete(ctx context.Context, id uuid.UUID) error

    // Operaciones bulk
    CreateBulk(ctx context.Context, stocks []*models.Stock) error

    // Queries específicas
    FindByTicker(ctx context.Context, ticker string) ([]*models.Stock, error)
    FindByExternalID(ctx context.Context, externalID string) (*models.Stock, error)
    Count(ctx context.Context) (int, error)
}

type FindAllParams struct {
    Limit  int
    Offset int
    SortBy string
    Order  string
}
```

**Consideraciones técnicas**:
- Usar `CopyFrom` para bulk inserts (10x más rápido)
- Prepared statements automáticos con pgx
- Siempre usar `context.Context` para cancelación
- Validar inputs de usuario (SortBy, Order)
- Usar transacciones para operaciones multi-paso

**Consideraciones de seguridad**:
- IMPORTANTE: Validar `SortBy` y `Order` contra whitelist (evitar SQL injection)
- Usar parámetros placeholders ($1, $2) siempre
- No concatenar strings en queries
- Limitar resultados (max 100 por página)

---

## 7. CAPA DE SERVICES

### 7.1 Implementación de Service Layer
**Prioridad**: CRÍTICA
**Tiempo estimado**: 2 horas
**Dependencias**: Repository, API Client

**Acciones**:
- [ ] Crear `internal/services/stock_service.go`
- [ ] Implementar lógica de sync con API externa
- [ ] Implementar deduplicación por `external_id`
- [ ] Agregar logging de operaciones
- [ ] Implementar manejo de errores robusto
- [ ] Crear tests unitarios con mocks

**Funcionalidades principales**:
```go
type StockService struct {
    repo   repository.StockRepository
    client *client.Client
}

// SyncStocksFromAPI obtiene y almacena stocks de la API externa
func (s *StockService) SyncStocksFromAPI(ctx context.Context) (int, error)

// GetStocks obtiene stocks con paginación
func (s *StockService) GetStocks(ctx context.Context, page, pageSize int) ([]*models.Stock, int, error)

// GetStockByID obtiene un stock por ID
func (s *StockService) GetStockByID(ctx context.Context, id uuid.UUID) (*models.Stock, error)
```

**Patrón de deduplicación**:
1. Fetch de API externa
2. Por cada stock, verificar si external_id existe
3. Si existe, skip
4. Si no existe, agregar a batch
5. Bulk insert de nuevos

**Consideraciones técnicas**:
- Service orquesta repository y cliente API
- Contiene lógica de negocio (deduplicación, validación)
- No contiene lógica HTTP (eso va en handlers)
- Fácil de testear con mocks

---

## 8. HEALTH CHECKS Y MONITOREO

### 8.1 Endpoints de Health Check
**Prioridad**: MEDIA
**Tiempo estimado**: 1 hora
**Dependencias**: Database, API client

**Acciones**:
- [ ] Crear endpoint `/health` básico
- [ ] Crear endpoint `/health/ready` (readiness probe)
- [ ] Crear endpoint `/health/live` (liveness probe)
- [ ] Verificar conexión a BD en readiness
- [ ] Verificar API externa en readiness (opcional)
- [ ] Agregar métricas básicas

**Endpoints**:
- `/health/live`: Solo verifica que la app corra (para restart)
- `/health/ready`: Verifica que pueda servir tráfico (BD OK, etc.)
- `/health`: Información detallada (para debugging)

**Implementación**:
```go
// internal/api/handlers/health_handler.go
type HealthHandler struct {
    db     *database.Database
    client *client.Client
}

func (h *HealthHandler) Live(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
        "status": "alive",
        "time":   time.Now().Unix(),
    })
}

func (h *HealthHandler) Ready(c *gin.Context) {
    ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
    defer cancel()

    checks := make(map[string]string)

    // Check database
    if err := h.db.Ping(ctx); err != nil {
        checks["database"] = "unhealthy: " + err.Error()
        c.JSON(http.StatusServiceUnavailable, gin.H{
            "status": "not ready",
            "checks": checks,
        })
        return
    }
    checks["database"] = "healthy"

    c.JSON(http.StatusOK, gin.H{
        "status": "ready",
        "checks": checks,
    })
}
```

---

## 9. CONFIGURACIÓN DE SEGURIDAD

### 9.1 Middleware de Seguridad
**Prioridad**: ALTA
**Tiempo estimado**: 1.5 horas
**Dependencias**: Gin configurado

**Acciones**:
- [ ] Implementar middleware CORS
- [ ] Implementar rate limiting básico
- [ ] Implementar request logging
- [ ] Implementar recovery middleware
- [ ] Configurar headers de seguridad
- [ ] Implementar request ID tracing

**Security Middleware**:
```go
// internal/api/middleware/security.go

func CORS() gin.HandlerFunc {
    return cors.New(cors.Config{
        AllowOrigins:     []string{"http://localhost:5173"}, // Frontend dev
        AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
        AllowCredentials: true,
        MaxAge:           12 * time.Hour,
    })
}

func SecurityHeaders() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Header("X-Content-Type-Options", "nosniff")
        c.Header("X-Frame-Options", "DENY")
        c.Header("X-XSS-Protection", "1; mode=block")
        c.Next()
    }
}
```

**Rate Limiting**:
- Implementar limitador por IP
- Configuración: 10 requests/segundo, burst de 20
- Usar `golang.org/x/time/rate`

---

## 10. INICIALIZACIÓN Y ORQUESTACIÓN

### 10.1 Main Function
**Prioridad**: CRÍTICA
**Tiempo estimado**: 1 hora
**Dependencias**: Todos los componentes anteriores

**Acciones**:
- [ ] Implementar `cmd/server/main.go`
- [ ] Inicializar todas las dependencias
- [ ] Configurar graceful shutdown
- [ ] Agregar logging estructurado
- [ ] Configurar rutas
- [ ] Implementar startup sync (opcional)

**Flujo de inicialización**:
1. Cargar configuración
2. Conectar a base de datos
3. Ejecutar migraciones
4. Inicializar cliente API
5. Inicializar capas (repository, service, handlers)
6. Configurar router y middleware
7. Sync inicial de stocks (opcional)
8. Iniciar servidor
9. Graceful shutdown

**Consideraciones**:
- Orden de inicialización importa
- Graceful shutdown da 30s para terminar requests
- Sync inicial es opcional (puede hacerse via endpoint)
- Usar structured logging en producción

---

## 11. TESTING

### 11.1 Tests Unitarios
**Prioridad**: ALTA
**Tiempo estimado**: 3 horas
**Dependencias**: Código implementado

**Acciones**:
- [ ] Tests de repository con BD de prueba
- [ ] Tests de service con mocks
- [ ] Tests de cliente API con servidor mock
- [ ] Tests de handlers con httptest
- [ ] Configurar coverage report
- [ ] Target: >70% coverage

**Frameworks recomendados**:
- `github.com/stretchr/testify` para assertions y mocks
- `httptest` para tests de handlers
- Base de datos de prueba (CockroachDB local o testcontainers)

---

## 12. DOCUMENTACIÓN

### 12.1 Documentación de Código
**Prioridad**: MEDIA
**Tiempo estimado**: 2 horas
**Dependencias**: Código completo

**Acciones**:
- [ ] Agregar godoc comments a funciones públicas
- [ ] Documentar decisiones arquitecturales
- [ ] Crear README.md con setup instructions
- [ ] Documentar variables de entorno
- [ ] Crear diagrama de arquitectura (opcional)
- [ ] Documentar API endpoints

**Contenido del README**:
- Prerequisites
- Installation steps
- Environment variables
- Running migrations
- Starting the server
- Testing
- Architecture overview

---

## RESUMEN DE ORDEN DE IMPLEMENTACIÓN

### Fase 1: Setup (2 horas)
1. Estructura de directorios
2. Configuración y variables de entorno
3. Conexión a CockroachDB

### Fase 2: Base de Datos (3 horas)
4. Sistema de migraciones
5. Diseño de schema
6. Modelos de datos

### Fase 3: Cliente API (2.5 horas)
7. Cliente HTTP
8. Modelos de API externa
9. Tests de cliente

### Fase 4: Capas de Aplicación (4 horas)
10. Repository layer
11. Service layer
12. Handlers básicos

### Fase 5: Infraestructura (2.5 horas)
13. Health checks
14. Middleware de seguridad
15. Main function

### Fase 6: Testing y Documentación (5 horas)
16. Tests unitarios
17. Tests de integración
18. Documentación

**Tiempo total estimado: 19 horas (2.5 días de trabajo)**

---

## CHECKLIST DE VALIDACIÓN

### Funcionalidad
- [ ] La aplicación se conecta exitosamente a CockroachDB
- [ ] Las migraciones se ejecutan correctamente
- [ ] El cliente API obtiene datos de la API externa
- [ ] Los datos se almacenan correctamente en la BD
- [ ] No hay duplicados (deduplicación funciona)
- [ ] Health checks responden correctamente

### Seguridad
- [ ] No hay credenciales en el código
- [ ] Variables de entorno están documentadas
- [ ] SQL injection prevenido (queries parametrizadas)
- [ ] Rate limiting implementado
- [ ] CORS configurado correctamente
- [ ] Headers de seguridad presentes

### Performance
- [ ] Bulk inserts usan CopyFrom
- [ ] Connection pooling configurado
- [ ] Índices creados en columnas apropiadas
- [ ] Timeouts configurados en todas las operaciones
- [ ] Queries optimizadas (< 100ms)

### Código
- [ ] Código limpio y legible
- [ ] Funciones públicas documentadas
- [ ] Manejo de errores apropiado
- [ ] Tests unitarios > 70% coverage
- [ ] No hay código comentado
- [ ] Sigue convenciones de Go

### Documentación
- [ ] README.md completo
- [ ] Variables de entorno documentadas
- [ ] API endpoints documentados
- [ ] Setup instructions claras
- [ ] Decisiones arquitecturales documentadas

---

## RIESGOS Y MITIGACIONES

| Riesgo | Probabilidad | Impacto | Mitigación |
|--------|--------------|---------|------------|
| API externa caída | Media | Alto | Retry logic, timeout apropiado, logging detallado |
| BD desconectada | Baja | Alto | Health checks, reconnection logic, monitoring |
| Duplicados en BD | Media | Medio | Constraint UNIQUE en external_id, validación en service |
| Queries lentas | Media | Medio | Índices apropiados, EXPLAIN queries, monitoring |
| Rate limiting de API | Media | Medio | Respetar límites, exponential backoff, cache |
| Credenciales expuestas | Baja | Crítico | .gitignore, validación en CI, documentación clara |

---

## PRÓXIMOS PASOS (Fase 2)

Una vez completada la Fase 1:
- Endpoints CRUD completos
- Búsqueda y filtrado avanzado
- Ordenamiento customizable
- Paginación optimizada
- Cache layer (Redis)
- Background jobs para sync periódico

---

**Documento generado**: 2025-12-27
**Revisión**: 1.0
**Próxima revisión**: Al completar el 50% de las tareas
