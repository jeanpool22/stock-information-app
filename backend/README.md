# Backend API - Stock Information App

API REST en Go para gestión de stocks y recomendaciones de inversión. Consume datos de una API externa, los almacena en CockroachDB y proporciona endpoints para consulta y análisis.

## 📋 Descripción

Backend desarrollado en Go que implementa:

- ✅ **Sincronización de datos** desde API externa
- ✅ **Almacenamiento en CockroachDB** (PostgreSQL compatible)
- ✅ **API REST** con paginación, búsqueda y ordenamiento
- ✅ **Sistema de recomendaciones** basado en algoritmo de scoring
- ✅ **Health checks** para Kubernetes/load balancers
- ✅ **CORS configurado** para integración con frontend
- ✅ **Graceful shutdown** para despliegues sin downtime

## 🛠️ Tecnologías

- **Lenguaje**: Go 1.21+
- **Framework Web**: [Gin](https://github.com/gin-gonic/gin) - Router HTTP de alto rendimiento
- **Base de Datos**: CockroachDB Cloud (PostgreSQL compatible)
- **Driver BD**: [pgx/v5](https://github.com/jackc/pgx) - Driver PostgreSQL para Go
- **Migraciones**: [golang-migrate](https://github.com/golang-migrate/migrate)
- **Gestión de Config**: [godotenv](https://github.com/joho/godotenv)

## 📁 Estructura del Proyecto

```
backend/
├── cmd/
│   ├── server/                # Punto de entrada principal
│   │   └── main.go            # Inicialización y configuración
│   └── test-api/              # Utilidades de testing
│       └── main.go
│
├── internal/                  # Código privado de la aplicación
│   ├── api/                   # Capa de presentación HTTP
│   │   ├── handlers/          # Controladores HTTP
│   │   │   ├── health_handler.go
│   │   │   ├── stock_handler.go
│   │   │   └── recommendation_handler.go
│   │   ├── middleware/        # Middleware personalizado
│   │   │   ├── cors.go
│   │   │   ├── logger.go
│   │   │   └── security.go
│   │   └── routes/            # Definición de rutas
│   │       └── routes.go
│   │
│   ├── config/                # Configuración de la aplicación
│   │   └── config.go
│   │
│   ├── database/              # Gestión de base de datos
│   │   ├── database.go        # Pool de conexiones
│   │   ├── migrations.go      # Ejecutor de migraciones
│   │   └── migrations/        # Archivos SQL de migraciones
│   │       ├── 000001_create_stocks_table.up.sql
│   │       └── 000001_create_stocks_table.down.sql
│   │
│   ├── models/                # Modelos de dominio
│   │   ├── stock.go           # Modelo Stock
│   │   └── recommendation.go  # Modelos de recomendación
│   │
│   ├── repository/            # Capa de acceso a datos
│   │   ├── stock_repository.go
│   │   ├── stock_repository_test.go
│   │   └── mock_stock_repository.go
│   │
│   └── services/              # Lógica de negocio
│       ├── stock_service.go
│       ├── recommendation_service.go
│       ├── recommendation_helpers.go
│       └── recommendation_service_test.go
│
├── pkg/                       # Código reutilizable público
│   └── client/                # Cliente HTTP para API externa
│       ├── client.go
│       ├── models.go
│       └── example_usage.go
│
├── .env.example               # Variables de entorno de ejemplo
├── go.mod                     # Dependencias del proyecto
├── go.sum                     # Checksums de dependencias
└── README.md                  # Este archivo
```

## 🚀 Instalación y Configuración

### Prerrequisitos

- **Go 1.21 o superior** - [Descargar](https://golang.org/dl/)
- **CockroachDB Cloud** - [Crear cuenta gratuita](https://cockroachlabs.cloud/)
- **Git** - Para clonar el repositorio

### 1. Clonar Repositorio

```bash
git clone https://github.com/yourusername/stock-information-app.git
cd stock-information-app/backend
```

### 2. Configurar Variables de Entorno

```bash
# Copiar archivo de ejemplo
cp .env.example .env

# Editar .env con tus valores reales
# Importante: DATABASE_URL debe apuntar a tu cluster de CockroachDB
```

#### Variables de Entorno Requeridas

| Variable | Descripción | Ejemplo |
|----------|-------------|---------|
| `DATABASE_URL` | URL de conexión a CockroachDB | `postgresql://user:pass@host:26257/stocks?sslmode=verify-full` |
| `EXTERNAL_API_URL` | URL de la API externa | `https://api.karenai.click/swechallenge/list` |
| `PORT` | Puerto del servidor | `8080` |
| `ENV` | Ambiente de ejecución | `development` o `production` |
| `LOG_LEVEL` | Nivel de logs | `debug`, `info`, `warn`, `error` |
| `GIN_MODE` | Modo de Gin | `debug` o `release` |

### 3. Instalar Dependencias

```bash
go mod download
```

### 4. Ejecutar Servidor

```bash
# Desarrollo (con hot reload)
go run cmd/server/main.go

# Compilar y ejecutar
go build -o bin/server cmd/server/main.go
./bin/server
```

El servidor estará disponible en:
- **API**: http://localhost:8080/api
- **Health Check**: http://localhost:8080/health

## 📡 Endpoints de la API

### Health Checks

Endpoints para monitoreo y orchestración (Kubernetes, load balancers).

#### `GET /health`
Health check básico - retorna 200 OK si el servidor está respondiendo.

**Respuesta:**
```json
{
  "status": "ok",
  "timestamp": "2026-01-13T10:30:00Z"
}
```

#### `GET /health/live`
Liveness probe - verifica que la aplicación esté viva.

**Respuesta:**
```json
{
  "status": "alive"
}
```

#### `GET /health/ready`
Readiness probe - verifica que la aplicación esté lista (BD conectada).

**Respuesta:**
```json
{
  "status": "ready",
  "database": "connected"
}
```

---

### Stocks

Endpoints para gestión de acciones (stocks).

#### `POST /api/stocks/sync`
Sincroniza stocks desde la API externa y los guarda en la base de datos.

**Respuesta:**
```json
{
  "message": "Sincronización completada exitosamente",
  "count": 2263
}
```

**Códigos HTTP:**
- `200 OK` - Sincronización exitosa
- `500 Internal Server Error` - Error de sincronización

---

#### `GET /api/stocks`
Obtiene lista paginada de stocks con búsqueda y ordenamiento.

**Query Parameters:**
- `page` (int, default: 1) - Número de página
- `pageSize` (int, default: 20, max: 100) - Tamaño de página
- `search` (string, opcional) - Buscar por ticker o company_name
- `sort_by` (string, default: "published_at") - Campo de ordenamiento
  - Opciones: `ticker`, `company_name`, `target_from`, `target_to`, `published_at`, `created_at`
- `sort_order` (string, default: "desc") - Dirección de ordenamiento
  - Opciones: `asc`, `desc`

**Ejemplos:**
```bash
# Primera página con valores por defecto
GET /api/stocks?page=1&pageSize=20

# Buscar "Apple"
GET /api/stocks?search=AAPL

# Ordenar por ticker ascendente
GET /api/stocks?sort_by=ticker&sort_order=asc

# Búsqueda combinada
GET /api/stocks?search=Apple&sort_by=published_at&sort_order=desc&page=2
```

**Respuesta:**
```json
{
  "data": [
    {
      "id": "123e4567-e89b-12d3-a456-426614174000",
      "external_id": "1234",
      "ticker": "AAPL",
      "company_name": "Apple Inc.",
      "most_recent": "Goldman Sachs",
      "action": "Upgraded",
      "rating_prior": "Hold",
      "rating_current": "Buy",
      "target_from": 150.00,
      "target_to": 180.00,
      "published_at": "2026-01-10T00:00:00Z",
      "created_at": "2026-01-13T10:00:00Z",
      "updated_at": "2026-01-13T10:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "pageSize": 20,
    "totalCount": 2263,
    "totalPages": 114,
    "hasNextPage": true,
    "hasPrevPage": false
  }
}
```

**Códigos HTTP:**
- `200 OK` - Búsqueda exitosa
- `400 Bad Request` - Parámetros inválidos
- `500 Internal Server Error` - Error del servidor

---

#### `GET /api/stocks/:id`
Obtiene un stock específico por su ID UUID.

**Path Parameters:**
- `id` (UUID) - ID del stock

**Ejemplo:**
```bash
GET /api/stocks/123e4567-e89b-12d3-a456-426614174000
```

**Respuesta:**
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "ticker": "AAPL",
  "company_name": "Apple Inc.",
  "target_from": 150.00,
  "target_to": 180.00,
  ...
}
```

**Códigos HTTP:**
- `200 OK` - Stock encontrado
- `400 Bad Request` - ID inválido (no es UUID)
- `404 Not Found` - Stock no existe
- `500 Internal Server Error` - Error del servidor

---

#### `GET /api/stocks/ticker/:ticker`
Obtiene el historial completo de un ticker (todas las actualizaciones).

**Path Parameters:**
- `ticker` (string) - Símbolo de la acción (ej: AAPL, GOOGL)

**Ejemplo:**
```bash
GET /api/stocks/ticker/AAPL
```

**Respuesta:**
```json
{
  "ticker": "AAPL",
  "count": 15,
  "data": [
    {
      "id": "...",
      "ticker": "AAPL",
      "published_at": "2026-01-10T00:00:00Z",
      ...
    },
    {
      "id": "...",
      "ticker": "AAPL",
      "published_at": "2025-12-15T00:00:00Z",
      ...
    }
  ]
}
```

**Códigos HTTP:**
- `200 OK` - Historial obtenido (puede estar vacío)
- `400 Bad Request` - Ticker no proporcionado
- `500 Internal Server Error` - Error del servidor

---

### Recomendaciones

Sistema de recomendación de inversión basado en algoritmo de scoring.

#### `GET /api/recommendations`
Obtiene las mejores recomendaciones de inversión.

**Query Parameters:**
- `limit` (int, default: 10, max: 50) - Número máximo de recomendaciones
- `min_score` (float, default: 5.0, range: 0.0-10.0) - Score mínimo para filtrar

**Ejemplos:**
```bash
# Top 10 con score >= 5.0
GET /api/recommendations

# Top 20 con score >= 7.0
GET /api/recommendations?limit=20&min_score=7.0

# Top 5 de mejor calidad
GET /api/recommendations?limit=5&min_score=8.0
```

**Respuesta:**
```json
{
  "success": true,
  "data": [
    {
      "stock": {
        "id": "...",
        "ticker": "AAPL",
        "company_name": "Apple Inc.",
        ...
      },
      "score": 8.5,
      "potencial": 15.5,
      "rating_change": "upgraded",
      "days_old": 3,
      "recommendation": "Buy",
      "reason": "Alto potencial de crecimiento (15.5%), con mejora en rating, información muy reciente",
      "metrics": {
        "score_potencial": 8,
        "score_rating": 8,
        "score_accion": 10,
        "score_frescura": 10
      }
    }
  ],
  "metadata": {
    "total_returned": 10,
    "limit": 10,
    "min_score": 5.0
  }
}
```

**Códigos HTTP:**
- `200 OK` - Recomendaciones generadas
- `400 Bad Request` - Parámetros inválidos
- `500 Internal Server Error` - Error del servidor

---

#### `GET /api/recommendations/stock/:ticker`
Obtiene la recomendación para un ticker específico.

**Path Parameters:**
- `ticker` (string) - Símbolo de la acción

**Ejemplo:**
```bash
GET /api/recommendations/stock/AAPL
```

**Respuesta:**
```json
{
  "success": true,
  "data": {
    "stock": { ... },
    "score": 7.5,
    "potencial": 12.3,
    "rating_change": "maintained",
    "days_old": 5,
    "recommendation": "Buy",
    "reason": "Potencial de crecimiento moderado (12.3%), manteniendo rating, información reciente",
    "metrics": {
      "score_potencial": 6,
      "score_rating": 5,
      "score_accion": 7,
      "score_frescura": 9
    }
  }
}
```

**Códigos HTTP:**
- `200 OK` - Recomendación generada
- `400 Bad Request` - Ticker no proporcionado
- `404 Not Found` - Ticker no existe o no es elegible
- `500 Internal Server Error` - Error del servidor

---

#### `GET /api/recommendations/stats`
Obtiene estadísticas del sistema de recomendación.

**Ejemplo:**
```bash
GET /api/recommendations/stats
```

**Respuesta:**
```json
{
  "success": true,
  "data": {
    "total_analyzed": 2263,
    "total_eligible": 450,
    "average_score": 6.2,
    "generated_at": "2026-01-13T10:30:00Z"
  }
}
```

**Códigos HTTP:**
- `200 OK` - Estadísticas obtenidas
- `500 Internal Server Error` - Error del servidor

---

## 🧮 Algoritmo de Recomendación

El sistema de recomendaciones evalúa cada stock según 4 criterios principales, cada uno con su peso específico:

### Criterios de Evaluación

| Criterio | Peso | Descripción |
|----------|------|-------------|
| **Potencial de Crecimiento** | 40% | Diferencia porcentual entre precio objetivo actual y anterior |
| **Cambio de Rating** | 25% | Mejora/mantenimiento/degradación del rating por analistas |
| **Acción Recomendada** | 20% | Tipo de acción sugerida (upgrade, downgrade, maintains, etc.) |
| **Frescura de Información** | 15% | Qué tan reciente es la información (días desde publicación) |

### Proceso del Algoritmo

1. **Filtrado de Elegibilidad**
   - Potencial positivo: `TargetTo > TargetFrom`
   - Rating no negativo: no debe ser "Sell", "Underperform" o "Strong Sell"
   - Información reciente: publicado en los últimos 90 días
   - Datos completos: todos los campos requeridos presentes

2. **Cálculo de Scores Individuales** (escala 0-10)
   ```
   Score Potencial:
   - 10: >= 20% de crecimiento
   - 8:  15-20%
   - 6:  10-15%
   - 4:  5-10%
   - 2:  0-5%
   - 0:  negativo

   Score Rating:
   - 10: upgraded de bajo a alto
   - 8:  upgraded moderado
   - 5:  maintained
   - 2:  downgraded
   - 0:  strong downgrade

   Score Acción:
   - 10: "Upgraded"
   - 7:  "Initiated" / "Reiterated"
   - 5:  "Maintains"
   - 3:  "Resumed"
   - 0:  "Downgraded"

   Score Frescura:
   - 10: 0-7 días
   - 8:  8-14 días
   - 6:  15-30 días
   - 4:  31-60 días
   - 2:  61-90 días
   - 0:  > 90 días
   ```

3. **Score Total Ponderado**
   ```
   Score Total = (ScorePotencial × 0.40) +
                 (ScoreRating × 0.25) +
                 (ScoreAccion × 0.20) +
                 (ScoreFrescura × 0.15)
   ```

4. **Clasificación de Recomendación**
   - **Strong Buy** (9.0 - 10.0): Excelente oportunidad
   - **Buy** (7.0 - 8.9): Buena oportunidad
   - **Hold** (5.0 - 6.9): Mantener posición
   - **Consider** (3.0 - 4.9): Considerar con cautela
   - **Avoid** (0.0 - 2.9): Evitar inversión

### Ejemplo de Cálculo

Para una acción con:
- Potencial: 15% → Score: 8
- Rating: upgraded → Score: 8
- Acción: "Upgraded" → Score: 10
- Días: 5 días → Score: 10

```
Score Total = (8 × 0.40) + (8 × 0.25) + (10 × 0.20) + (10 × 0.15)
            = 3.2 + 2.0 + 2.0 + 1.5
            = 8.7 → "Buy"
```

---

## 🧪 Testing

### Ejecutar Tests

```bash
# Todos los tests
go test ./...

# Con verbose
go test ./... -v

# Con coverage
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out

# Solo servicios
go test ./internal/services/... -v

# Solo repository
go test ./internal/repository/... -v
```

### Tests Implementados

- ✅ `internal/repository/stock_repository_test.go` - Tests de capa de datos
- ✅ `internal/services/recommendation_service_test.go` - Tests de lógica de negocio
- ✅ `internal/services/recommendation_helpers_test.go` - Tests de funciones auxiliares

---

## 🏗️ Arquitectura

Este backend sigue una arquitectura en capas (Clean Architecture):

```
┌─────────────────────────────────────────────┐
│           HTTP Layer (Gin)                  │
│  Handlers → Parseo y validación de requests │
└─────────────────┬───────────────────────────┘
                  │
┌─────────────────▼───────────────────────────┐
│          Service Layer                      │
│  Lógica de negocio, algoritmos, validación  │
└─────────────────┬───────────────────────────┘
                  │
┌─────────────────▼───────────────────────────┐
│        Repository Layer                     │
│  Acceso a datos, queries SQL, transacciones │
└─────────────────┬───────────────────────────┘
                  │
┌─────────────────▼───────────────────────────┐
│         Database (CockroachDB)              │
│  Almacenamiento persistente de datos        │
└─────────────────────────────────────────────┘
```

### Flujo de Request

1. **Handler** recibe HTTP request
   - Parsea query params / path params / body
   - Valida formato de datos
   - Llama al Service apropiado

2. **Service** ejecuta lógica de negocio
   - Valida reglas de negocio
   - Ejecuta algoritmos (ej: scoring)
   - Llama al Repository para datos

3. **Repository** accede a la base de datos
   - Ejecuta queries SQL
   - Mapea resultados a modelos Go
   - Maneja transacciones

4. **Handler** retorna HTTP response
   - Formatea respuesta JSON
   - Establece código HTTP correcto
   - Maneja errores

### Ventajas de esta Arquitectura

- ✅ **Testeable**: cada capa se puede testear independientemente
- ✅ **Mantenible**: separación clara de responsabilidades
- ✅ **Escalable**: fácil agregar nuevas features sin afectar código existente
- ✅ **Reutilizable**: servicios pueden ser usados por múltiples handlers
- ✅ **Desacoplado**: cambios en una capa no afectan otras capas

---

## 🔧 Comandos Útiles

```bash
# Formatear código
go fmt ./...

# Linter estático
go vet ./...

# Instalar golangci-lint (recomendado)
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
golangci-lint run

# Compilar binario
go build -o bin/server cmd/server/main.go

# Compilar para producción (optimizado)
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
  -ldflags="-w -s" \
  -o bin/server cmd/server/main.go

# Ver dependencias
go mod graph

# Actualizar dependencias
go get -u ./...
go mod tidy

# Verificar vulnerabilidades
go install golang.org/x/vuln/cmd/govulncheck@latest
govulncheck ./...
```

---

## 🐳 Docker

### Construir Imagen

```bash
# Desde el directorio raíz del proyecto
docker build -t stock-app-backend -f backend/Dockerfile .

# O usando Docker Compose
docker-compose build backend
```

### Ejecutar Contenedor

```bash
# Desde el directorio raíz
docker-compose up backend
```

---

## 📊 Migraciones de Base de Datos

Las migraciones se ejecutan automáticamente al iniciar el servidor. Los archivos SQL están en `internal/database/migrations/`.

### Crear Nueva Migración

```bash
# Instalar golang-migrate
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Crear nueva migración
migrate create -ext sql -dir internal/database/migrations -seq nombre_descriptivo
```

### Ejecutar Migraciones Manualmente

```bash
# Up (aplicar)
migrate -path internal/database/migrations \
        -database "postgresql://user:pass@host:26257/stocks?sslmode=verify-full" \
        up

# Down (revertir)
migrate -path internal/database/migrations \
        -database "postgresql://user:pass@host:26257/stocks?sslmode=verify-full" \
        down 1
```

---

## 🔒 Seguridad

- ✅ **CORS configurado** con orígenes permitidos
- ✅ **Security Headers** (X-Frame-Options, X-Content-Type-Options, etc.)
- ✅ **Gin Recovery Middleware** previene crashes por panics
- ✅ **Validación de inputs** en todos los handlers
- ✅ **SQL Injection protection** mediante prepared statements (pgx)
- ✅ **Graceful shutdown** para evitar pérdida de requests en despliegues

### Recomendaciones Adicionales para Producción

- Implementar rate limiting
- Agregar autenticación JWT
- Habilitar HTTPS/TLS
- Usar secrets manager para credenciales
- Implementar logs estructurados
- Configurar monitoring (Prometheus, Grafana)

---

## 🐛 Troubleshooting

### Error: "no pg_hba.conf entry for host"

**Problema**: CockroachDB rechaza la conexión.

**Solución**:
- Verifica que `DATABASE_URL` incluya `?sslmode=verify-full`
- Asegúrate de tener el certificado SSL correcto
- Revisa IP allowlist en CockroachDB Cloud

### Error: "database connection pool exhausted"

**Problema**: Demasiadas conexiones abiertas.

**Solución**:
- Ajusta `MaxOpenConns` en `cmd/server/main.go`
- Verifica que no haya leaks de conexiones
- Aumenta límite de conexiones en CockroachDB

### Error: "migration failed: dirty database"

**Problema**: Migración fallida dejó BD en estado inconsistente.

**Solución**:
```bash
# Forzar versión correcta
migrate -path internal/database/migrations \
        -database "$DATABASE_URL" \
        force VERSION_NUMBER
```

### Servidor no inicia: "port already in use"

**Problema**: Puerto 8080 ya está siendo usado.

**Solución**:
```bash
# Cambiar puerto en .env
PORT=8081

# O matar proceso en el puerto
lsof -ti:8080 | xargs kill -9  # Linux/Mac
netstat -ano | findstr :8080   # Windows
```

---

## 📚 Recursos

- [Documentación de Go](https://golang.org/doc/)
- [Gin Framework](https://gin-gonic.com/docs/)
- [CockroachDB Docs](https://www.cockroachlabs.com/docs/)
- [pgx Documentation](https://pkg.go.dev/github.com/jackc/pgx/v5)
- [Clean Architecture in Go](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)

---

## 🤝 Contribuir

Las contribuciones son bienvenidas. Por favor:

1. Haz fork del proyecto
2. Crea una rama para tu feature (`git checkout -b feature/AmazingFeature`)
3. Commitea tus cambios (`git commit -m 'Add some AmazingFeature'`)
4. Push a la rama (`git push origin feature/AmazingFeature`)
5. Abre un Pull Request

---

## 📄 Licencia

Este proyecto es privado y confidencial.

---

**Desarrollado con ❤️ en Go**
