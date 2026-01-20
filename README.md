# Stock Information App

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![Vue.js](https://img.shields.io/badge/Vue.js-3.x-4FC08D?style=flat&logo=vue.js)
![TypeScript](https://img.shields.io/badge/TypeScript-5.x-3178C6?style=flat&logo=typescript)
![CockroachDB](https://img.shields.io/badge/CockroachDB-Cloud-6933FF?style=flat&logo=cockroachlabs)
![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat&logo=docker)
![License](https://img.shields.io/badge/License-MIT-green?style=flat)

## Descripción

Aplicación full-stack para visualizar información de acciones del mercado financiero y generar recomendaciones inteligentes de inversión. El sistema consume datos de una API externa, los almacena en CockroachDB y presenta una interfaz web moderna y responsiva construida con Vue 3.

El proyecto implementa un sistema de recomendaciones basado en un algoritmo de scoring que analiza múltiples criterios financieros para ayudar a los inversores a tomar decisiones informadas.

## Características Principales

### Visualización de Acciones
- Tabla interactiva con búsqueda en tiempo real
- Filtrado por múltiples criterios (ticker, compañía, analista)
- Ordenamiento por cualquier columna (ascendente/descendente)
- Paginación eficiente para grandes volúmenes de datos
- Diseño responsivo que se adapta a móvil, tablet y escritorio

### Sistema de Recomendaciones
- **Algoritmo inteligente de scoring** basado en 4 criterios ponderados:
  - **Potencial de Crecimiento** (40%): Diferencia entre precio objetivo y precio actual
  - **Rating del Analista** (25%): Valoración cualitativa (Strong Buy, Buy, Hold, etc.)
  - **Tipo de Acción** (20%): Upgrade, Initiated, Reiterated, Downgrade
  - **Frescura de los Datos** (15%): Antigüedad de la recomendación

- **5 Categorías de Recomendación**:
  - **Strong Buy** (≥80 puntos): Oportunidad excepcional de inversión
  - **Buy** (60-79 puntos): Buena oportunidad con potencial sólido
  - **Hold** (40-59 puntos): Mantener posición actual
  - **Consider** (20-39 puntos): Evaluar con cautela
  - **Avoid** (<20 puntos): Evitar inversión en este momento

- Visualización detallada de métricas y desglose de puntuación
- Estadísticas agregadas por categoría
- Filtros personalizables para encontrar oportunidades específicas

### Sincronización de Datos
- Sincronización bajo demanda desde API externa
- Almacenamiento persistente en CockroachDB Cloud
- Health checks para monitoreo de servicios

## Stack Tecnológico

### Backend
- **Lenguaje**: Go 1.21+
- **Framework Web**: Gin (HTTP router, middleware, validaciones)
- **Base de Datos**: CockroachDB Cloud (PostgreSQL compatible)
- **Driver de BD**: pgx v5 (driver nativo de PostgreSQL para Go)
- **Arquitectura**: REST API con patrón Repository y Service

### Frontend
- **Framework**: Vue 3 con Composition API
- **Lenguaje**: TypeScript 5.x
- **Build Tool**: Vite (desarrollo rápido con HMR)
- **State Management**: Pinia (store oficial de Vue 3)
- **Estilos**: Tailwind CSS (utility-first CSS framework)
- **HTTP Client**: Axios (cliente HTTP basado en promesas)
- **Router**: Vue Router 4

### DevOps y Herramientas
- **Containerización**: Docker con multi-stage builds
- **Orquestación**: Docker Compose (desarrollo y producción)
- **Hot Reload**: Air (backend Go) + Vite HMR (frontend)

## Requisitos Previos

Antes de comenzar, asegúrate de tener instalado:

- **Docker** 20.10 o superior ([Descargar](https://www.docker.com/))
- **Docker Compose** 2.x o superior

### Para Desarrollo Local (sin Docker)

Si prefieres ejecutar los servicios localmente:

- **Go** 1.21 o superior ([Descargar](https://go.dev/dl/))
- **Node.js** 18 o superior ([Descargar](https://nodejs.org/))
- **npm** 9 o superior (incluido con Node.js)

## Instalación Rápida con Docker

### 1. Clonar el Repositorio

```bash
git clone https://github.com/yourusername/stock-information-app.git
cd stock-information-app
```

### 2. Configurar Variables de Entorno

```bash
cp .env.example .env
```

Edita el archivo `.env` con tus credenciales:

```bash
# Editor de tu preferencia
nano .env
# o
code .env
```

**Importante**: Debes configurar al menos `DATABASE_URL` con tus credenciales de CockroachDB Cloud.

### 3. Iniciar la Aplicación

```bash
docker compose up -d
```

La aplicación estará disponible en:
- **Frontend**: http://localhost:5173
- **Backend API**: http://localhost:8080
- **Health Check**: http://localhost:8080/health

### 4. Verificar que Todo Funciona

```bash
curl http://localhost:8080/health
curl http://localhost:5173
```

## Variables de Entorno

Configura las siguientes variables:

| Variable | Descripción | Ejemplo | Requerido |
|----------|-------------|---------|-----------|
| `DATABASE_URL` | URL de conexión a CockroachDB Cloud | `postgresql://user:pass@host:26257/stocks?sslmode=verify-full` | ✅ |
| `EXTERNAL_API_URL` | URL de la API externa para stocks | `https://api.karenai.click/swechallenge/list` | ✅ |
| `PORT` | Puerto del backend | `8080` | ❌ |
| `ENV` | Entorno de ejecución | `development` / `production` | ❌ |
| `LOG_LEVEL` | Nivel de logs | `debug` / `info` / `warn` / `error` | ❌ |
| `GIN_MODE` | Modo de Gin framework | `debug` / `release` | ❌ |
| `VITE_API_URL` | URL del backend para el frontend | `http://localhost:8080` | ✅ |
| `VITE_APP_TITLE` | Título de la aplicación | `Stock Information App` | ❌ |

### Obtener Credenciales de CockroachDB

1. Crea una cuenta gratuita en [CockroachDB Cloud](https://cockroachlabs.cloud/)
2. Crea un nuevo cluster (Free Tier es suficiente)
3. Crea una base de datos llamada `stocks`
4. Obtén la cadena de conexión con SSL
5. Cópiala en `DATABASE_URL` en tu archivo `.env`

## Estructura del Proyecto

```
stock-information-app/
├── backend/                      # Backend en Go
│   ├── cmd/
│   │   └── server/
│   │       └── main.go          # Punto de entrada del backend
│   ├── internal/
│   │   ├── api/
│   │   │   ├── handlers/        # HTTP handlers (controladores)
│   │   │   ├── middleware/      # Middleware personalizado (CORS, logging)
│   │   │   └── routes/          # Definición de rutas REST
│   │   ├── config/              # Gestión de configuración y variables de entorno
│   │   ├── database/            # Conexión a BD y gestión de pool
│   │   ├── models/              # Modelos de datos (structs)
│   │   ├── repository/          # Capa de acceso a datos (DAL)
│   │   └── services/            # Lógica de negocio y algoritmos
│   ├── pkg/
│   │   └── client/              # Cliente para API externa
│   ├── Dockerfile               # Multi-stage build para backend
│   ├── .air.toml                # Configuración de Air (hot reload)
│   ├── go.mod                   # Dependencias de Go
│   └── README.md                # Documentación del backend
│
├── frontend/                     # Frontend en Vue 3
│   ├── src/
│   │   ├── assets/              # Imágenes, fuentes, recursos estáticos
│   │   ├── components/          # Componentes Vue reutilizables
│   │   │   ├── stocks/          # Componentes de tabla de stocks
│   │   │   └── recommendations/ # Componentes de recomendaciones
│   │   ├── views/               # Vistas principales (páginas)
│   │   ├── stores/              # Stores de Pinia (state management)
│   │   ├── services/            # Servicios API (axios)
│   │   ├── types/               # Tipos e interfaces TypeScript
│   │   ├── composables/         # Composables (lógica reutilizable)
│   │   ├── router/              # Configuración de Vue Router
│   │   ├── App.vue              # Componente raíz
│   │   └── main.ts              # Punto de entrada del frontend
│   ├── public/                  # Archivos estáticos públicos
│   ├── Dockerfile               # Multi-stage build para frontend
│   ├── package.json             # Dependencias de npm
│   ├── tsconfig.json            # Configuración de TypeScript
│   ├── vite.config.ts           # Configuración de Vite
│   ├── tailwind.config.js       # Configuración de Tailwind CSS
│   └── README.md                # Documentación del frontend
│
├── docs/                         # Documentación del proyecto
├── scripts/                      # Scripts de utilidad
├── docker-compose.yml            # Orquestación para desarrollo
├── docker-compose.prod.yml       # Configuración adicional para producción
├── .env.example                  # Ejemplo de variables de entorno
├── .gitignore                    # Archivos ignorados por Git
└── README.md                     # Este archivo
```

## Comandos Útiles

```bash
# Iniciar servicios
docker compose up -d

# Ver logs
docker compose logs -f

# Detener servicios
docker compose down

# Ver estado
docker compose ps

# Reconstruir
docker compose build
docker compose up -d
```

## Endpoints de la API

El backend expone los siguientes endpoints REST:

### Health Check

```http
GET /health
```

Verifica el estado del servidor.

**Respuesta:**
```json
{
  "status": "healthy",
  "timestamp": 1234567890
}
```

### Stocks

#### Listar Acciones

```http
GET /api/stocks
```

Obtiene una lista paginada de acciones con búsqueda y ordenamiento.

**Query Parameters:**
- `page` (int, opcional): Número de página (default: 1)
- `limit` (int, opcional): Resultados por página (default: 20, max: 100)
- `search` (string, opcional): Buscar por ticker o nombre de compañía
- `sort_by` (string, opcional): Campo de ordenamiento (default: "ticker")
- `sort_order` (string, opcional): Orden "asc" o "desc" (default: "asc")

**Ejemplo de Respuesta:**
```json
{
  "data": [
    {
      "id": "uuid-here",
      "ticker": "AAPL",
      "company": "Apple Inc.",
      "mostrecent": "Goldman Sachs",
      "action": "upgrade",
      "rating_from": "Hold",
      "rating_to": "Buy",
      "target_from": 150.00,
      "target_to": 180.00,
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ],
  "page": 1,
  "limit": 20,
  "total": 150,
  "total_pages": 8
}
```

#### Obtener Acción Específica

```http
GET /api/stocks/:id
```

Obtiene los detalles de una acción específica por su ID.

**Ejemplo:**
```bash
curl http://localhost:8080/api/stocks/550e8400-e29b-41d4-a716-446655440000
```

### Recomendaciones

#### Obtener Recomendaciones

```http
GET /api/recommendations
```

Ejecuta el algoritmo de recomendación y retorna las mejores oportunidades de inversión.

**Query Parameters:**
- `limit` (int, opcional): Número máximo de recomendaciones (default: 10)
- `min_score` (float, opcional): Score mínimo requerido (0-100)
- `categories` (string, opcional): Filtrar por categorías separadas por coma (ej: "strong_buy,buy")

**Ejemplo de Respuesta:**
```json
{
  "success": true,
  "data": [
    {
      "stock": {
        "id": "uuid",
        "ticker": "AAPL",
        "company": "Apple Inc.",
        "mostrecent": "Goldman Sachs",
        "action": "upgrade",
        "rating_to": "Buy",
        "target_to": 180.00
      },
      "recommendation": {
        "category": "strong_buy",
        "score": 85.5,
        "metrics": {
          "upside_potential": 20.5,
          "rating_score": 21.25,
          "action_score": 20.0,
          "freshness_score": 15.0
        },
        "rationale": "Excelente oportunidad con alto potencial de crecimiento"
      }
    }
  ],
  "metadata": {
    "total_analyzed": 150,
    "recommendations_count": 10,
    "timestamp": "2024-01-15T10:30:00Z"
  }
}
```

#### Estadísticas de Recomendaciones

```http
GET /api/recommendations/stats
```

Obtiene estadísticas agregadas por categoría de recomendación.

**Ejemplo de Respuesta:**
```json
{
  "success": true,
  "data": {
    "strong_buy": {
      "count": 15,
      "percentage": 10.0,
      "avg_score": 85.5
    },
    "buy": {
      "count": 35,
      "percentage": 23.3,
      "avg_score": 68.2
    },
    "hold": {
      "count": 60,
      "percentage": 40.0,
      "avg_score": 50.5
    },
    "consider": {
      "count": 30,
      "percentage": 20.0,
      "avg_score": 30.8
    },
    "avoid": {
      "count": 10,
      "percentage": 6.7,
      "avg_score": 12.5
    }
  },
  "metadata": {
    "total_stocks": 150,
    "timestamp": "2024-01-15T10:30:00Z"
  }
}
```

#### Sincronizar Datos

```http
POST /api/sync
```

Sincroniza datos desde la API externa y los almacena en la base de datos.

**Ejemplo de Respuesta:**
```json
{
  "synced_count": 150,
  "message": "Successfully synced 150 stocks"
}
```

## Testing

### Backend (Go)

```bash
# Ejecutar todos los tests
cd backend
go test ./...

# Tests con output detallado
go test ./... -v

# Tests con cobertura
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Test de un paquete específico
go test ./internal/services -v
```

### Frontend (Vue + Vitest)

```bash
# Ejecutar todos los tests
cd frontend
npm run test:run

# Tests en modo watch
npm run test

# Tests con UI interactiva
npm run test:ui

# Tests con cobertura
npm run test:coverage
```

## Desarrollo Local (sin Docker)

Si prefieres ejecutar los servicios directamente en tu máquina:

### Backend

```bash
cd backend

# Instalar dependencias
go mod download

# Instalar Air para hot reload (opcional)
go install github.com/cosmtrek/air@latest

# Configurar variables de entorno
cp .env.example .env
# Editar .env con tus credenciales

# Opción A: Ejecutar con hot reload (recomendado)
air

# Opción B: Ejecutar directamente
go run cmd/server/main.go
```

El backend estará disponible en: http://localhost:8080

### Frontend

```bash
cd frontend

# Instalar dependencias
npm install

# Configurar variables de entorno
cp .env.example .env
# Editar .env si es necesario

# Iniciar servidor de desarrollo con HMR
npm run dev

# Build para producción
npm run build

# Preview del build de producción
npm run preview
```

El frontend estará disponible en: http://localhost:5173

## Troubleshooting

### Error: "Cannot connect to database"

**Causa:** DATABASE_URL no es válido o el cluster de CockroachDB no está accesible.

**Solución:**
1. Verifica que `DATABASE_URL` en `.env` sea correcto
2. Asegúrate de que el cluster de CockroachDB esté activo
3. Verifica la conectividad de red
4. Revisa que el formato incluya `?sslmode=verify-full`

### Error: "CORS policy" en el frontend

**Causa:** El backend no permite requests desde el origen del frontend.

**Solución:**
1. Verifica que el backend esté corriendo en el puerto correcto
2. Asegúrate de que `VITE_API_URL` apunte a la URL correcta del backend
3. El backend debe tener CORS configurado para permitir `http://localhost:5173`

### Los contenedores no inician correctamente

**Causa:** Problemas con Docker, imágenes corruptas o errores de build.

**Solución:**
```bash
# Limpiar todo y reconstruir
docker compose down -v
docker system prune -f
docker compose build --no-cache
docker compose up -d
```

### Frontend muestra "Network Error" o no carga datos

**Causa:** El frontend no puede conectarse al backend.

**Solución:**
1. Verifica que el backend esté corriendo: `curl http://localhost:8080/health`
2. Revisa los logs del backend: `docker compose logs -f backend`
3. Verifica `VITE_API_URL` en `.env` del frontend
4. Asegúrate de que no haya firewalls bloqueando el puerto 8080

### Hot Reload no funciona

**Causa:** Los volúmenes de Docker no están montados correctamente.

**Solución:**
1. Verifica que estés usando `docker-compose.yml` (no el de producción)
2. Reinicia los contenedores: `docker compose restart`
3. Si persiste, reconstruye: `docker compose build --no-cache && docker compose up -d`
