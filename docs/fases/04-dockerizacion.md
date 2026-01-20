# Fase 4: Dockerización y Despliegue con Contenedores

## Objetivo

Dockerizar completamente la aplicación Stock Information App para permitir un despliegue sencillo, portable y reproducible. Implementar Docker Compose para orquestar todos los servicios (backend, frontend, base de datos) y facilitar el desarrollo local y producción.

---

## Stack Tecnológico

### Containerización
- **Docker** 24.0+ para containerización
- **Docker Compose** v2 para orquestación multi-contenedor
- **Multi-stage builds** para optimización de imágenes

### Servicios a Dockerizar
- **Backend**: Go 1.21+ (Gin framework)
- **Frontend**: Vue 3 + Vite (Node.js 20+)
- **Base de datos**: CockroachDB Cloud (ya existente, conexión remota)

---

## Arquitectura de Contenedores

```
┌─────────────────────────────────────────────────────────────┐
│                    Docker Compose                            │
│                                                              │
│  ┌─────────────────────┐      ┌──────────────────────┐     │
│  │   Frontend          │      │   Backend            │     │
│  │   (Vue 3 + Vite)    │      │   (Go + Gin)         │     │
│  │                     │      │                      │     │
│  │   Port: 5173        │◄────►│   Port: 8080         │     │
│  │   Hot reload: ✓     │      │   Hot reload: ✓      │     │
│  │   Image: node:20    │      │   Image: golang:1.21 │     │
│  │                     │      │                      │     │
│  └──────────┬──────────┘      └──────────┬───────────┘     │
│             │                            │                  │
│             │      ┌────────────────────┐│                  │
│             │      │   Network Bridge   ││                  │
│             └──────►   app-network      ││                  │
│                    └────────────────────┘│                  │
│                                          │                  │
│                                          ▼                  │
│                              ┌────────────────────┐         │
│                              │  CockroachDB Cloud │         │
│                              │  (External)        │         │
│                              │  Remote Connection │         │
│                              └────────────────────┘         │
└─────────────────────────────────────────────────────────────┘
```

---

## Fase 4.1: Dockerización del Backend (Go + Gin)

### Objetivo
Crear un Dockerfile optimizado para el backend Go con multi-stage build, compilación estática, y hot reload para desarrollo.

### Estrategia de Multi-Stage Build

**Stage 1: Builder**
- Imagen base: `golang:1.21-alpine`
- Instalar dependencias de compilación
- Copiar go.mod y go.sum
- Descargar dependencias (cached layer)
- Copiar código fuente
- Compilar binario estático

**Stage 2: Runtime (Producción)**
- Imagen base: `alpine:latest` (imagen mínima ~5MB)
- Copiar solo el binario compilado
- Usuario no-root para seguridad
- Exponer puerto 8080
- Health check configurado

**Stage 3: Development**
- Imagen base: `golang:1.21-alpine`
- Instalar Air (hot reload tool)
- Montar volúmenes para código fuente
- Recompilación automática al detectar cambios

### Tareas

1. **Crear Dockerfile para backend**
   - Multi-stage build (builder + runtime + dev)
   - Optimizaciones de cache de capas
   - Compilación estática con CGO_ENABLED=0
   - Usuario no-root

2. **Crear .dockerignore para backend**
   - Excluir archivos innecesarios
   - Reducir tamaño del contexto de build

3. **Configurar Air para hot reload**
   - Crear `.air.toml` con configuración
   - Watch para archivos .go
   - Build automático

4. **Crear script de health check**
   - Endpoint GET /health
   - Timeout y retries configurados

### Archivos a Crear

```
backend/
├── Dockerfile              # Multi-stage Dockerfile optimizado
├── .dockerignore          # Excluir archivos del contexto
├── .air.toml              # Configuración de Air para hot reload
└── docker-entrypoint.sh   # Script de inicialización (opcional)
```

### Configuración de Variables de Entorno

```env
# Database
DATABASE_URL=postgresql://user:pass@host:26257/stocks?sslmode=verify-full

# Server
PORT=8080
GIN_MODE=release

# External API
EXTERNAL_API_URL=https://api.karenai.click/swechallenge/list

# Environment
ENV=production
LOG_LEVEL=info
```

### Comandos Docker

```bash
# Build imagen de producción
docker build -t stock-backend:latest --target production ./backend

# Build imagen de desarrollo
docker build -t stock-backend:dev --target development ./backend

# Run contenedor standalone
docker run -p 8080:8080 --env-file backend/.env stock-backend:latest
```

---

## Fase 4.2: Dockerización del Frontend (Vue 3 + Vite)

### Objetivo
Crear un Dockerfile optimizado para el frontend Vue.js con Vite, usando multi-stage build para desarrollo y producción con Nginx.

### Estrategia de Multi-Stage Build

**Stage 1: Builder**
- Imagen base: `node:20-alpine`
- Copiar package.json y package-lock.json
- Instalar dependencias (cached layer)
- Copiar código fuente
- Build de producción con Vite
- Salida: carpeta `dist/`

**Stage 2: Runtime (Producción con Nginx)**
- Imagen base: `nginx:alpine` (imagen mínima)
- Copiar archivos build desde stage builder
- Configurar Nginx para SPA (Vue Router)
- Exponer puerto 80
- Health check configurado

**Stage 3: Development**
- Imagen base: `node:20-alpine`
- Montar volúmenes para hot reload
- Vite dev server en puerto 5173
- HMR (Hot Module Replacement) activo

### Tareas

1. **Crear Dockerfile para frontend**
   - Multi-stage build (builder + nginx + dev)
   - Optimizaciones de npm cache
   - Build de producción optimizado

2. **Crear .dockerignore para frontend**
   - Excluir node_modules
   - Excluir .git, .vscode, etc.

3. **Configurar Nginx**
   - Crear nginx.conf para SPA
   - Redirect 404 a index.html (Vue Router)
   - Gzip compression
   - Cache headers

4. **Configurar variables de entorno**
   - VITE_API_URL para backend
   - Build-time environment variables

### Archivos a Crear

```
frontend/
├── Dockerfile              # Multi-stage Dockerfile optimizado
├── .dockerignore          # Excluir archivos del contexto
├── nginx.conf             # Configuración Nginx para SPA
└── docker-entrypoint.sh   # Script de inicialización (opcional)
```

### Configuración Nginx (nginx.conf)

```nginx
server {
    listen 80;
    server_name localhost;
    root /usr/share/nginx/html;
    index index.html;

    # Gzip compression
    gzip on;
    gzip_types text/css application/javascript application/json;

    # SPA routing (Vue Router)
    location / {
        try_files $uri $uri/ /index.html;
    }

    # API proxy (opcional)
    location /api {
        proxy_pass http://backend:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }

    # Cache static assets
    location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg)$ {
        expires 1y;
        add_header Cache-Control "public, immutable";
    }
}
```

### Comandos Docker

```bash
# Build imagen de producción
docker build -t stock-frontend:latest --target production ./frontend

# Build imagen de desarrollo
docker build -t stock-frontend:dev --target development ./frontend

# Run contenedor standalone
docker run -p 5173:5173 stock-frontend:dev
```

---

## Fase 4.3: Docker Compose - Orquestación Completa

### Objetivo
Crear un archivo `docker-compose.yml` que orqueste todos los servicios (backend, frontend) y simplifique el proceso de desarrollo y despliegue.

### Servicios Docker Compose

```yaml
version: '3.8'

services:
  # Backend Go + Gin
  backend:
    build:
      context: ./backend
      target: development  # o production
    ports:
      - "8080:8080"
    environment:
      - DATABASE_URL=${DATABASE_URL}
      - ENV=development
      - PORT=8080
    volumes:
      - ./backend:/app  # Hot reload
    networks:
      - app-network
    healthcheck:
      test: ["CMD", "wget", "--quiet", "--tries=1", "--spider", "http://localhost:8080/health"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 40s

  # Frontend Vue 3 + Vite
  frontend:
    build:
      context: ./frontend
      target: development  # o production
    ports:
      - "5173:5173"  # Dev mode
      # - "80:80"    # Production mode con Nginx
    environment:
      - VITE_API_URL=http://localhost:8080
    volumes:
      - ./frontend:/app  # Hot reload
      - /app/node_modules  # Evitar sobrescribir
    networks:
      - app-network
    depends_on:
      - backend
    healthcheck:
      test: ["CMD", "wget", "--quiet", "--tries=1", "--spider", "http://localhost:5173"]
      interval: 30s
      timeout: 10s
      retries: 3

networks:
  app-network:
    driver: bridge
```

### Tareas

1. **Crear docker-compose.yml**
   - Definir servicios backend y frontend
   - Configurar networks
   - Configurar volúmenes para hot reload
   - Health checks para todos los servicios

2. **Crear docker-compose.prod.yml**
   - Override para producción
   - Sin volúmenes montados
   - Builds optimizados
   - Restart policies

3. **Crear .env.example**
   - Variables de entorno documentadas
   - Valores de ejemplo (sin secretos)

4. **Crear scripts de utilidad**
   - start.sh / start.bat
   - stop.sh / stop.bat
   - rebuild.sh / rebuild.bat

### Archivos a Crear

```
/
├── docker-compose.yml           # Orquestación de desarrollo
├── docker-compose.prod.yml      # Override para producción
├── .env.example                 # Variables de entorno de ejemplo
└── scripts/
    ├── start.sh                 # Script para iniciar todos los servicios
    ├── stop.sh                  # Script para detener servicios
    └── rebuild.sh               # Script para rebuild completo
```

### Comandos Docker Compose

```bash
# Iniciar todos los servicios (desarrollo)
docker compose up -d

# Iniciar con rebuild
docker compose up -d --build

# Ver logs
docker compose logs -f

# Detener servicios
docker compose down

# Detener y limpiar volúmenes
docker compose down -v

# Producción
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d
```

---

## Fase 4.4: Optimizaciones y Mejores Prácticas

### Optimizaciones de Dockerfile

1. **Layer Caching**
   - Copiar archivos de dependencias primero (package.json, go.mod)
   - Instalar dependencias antes de copiar código fuente
   - Aprovechar cache de Docker

2. **Tamaño de Imagen**
   - Usar imágenes Alpine cuando sea posible
   - Multi-stage builds para eliminar build tools
   - Limpiar cache de package managers

3. **Seguridad**
   - Ejecutar como usuario no-root
   - Escanear vulnerabilidades con `docker scan`
   - No incluir secretos en imágenes

### Health Checks

Implementar health checks robustos:

```dockerfile
# Backend Dockerfile
HEALTHCHECK --interval=30s --timeout=10s --start-period=40s --retries=3 \
  CMD wget --quiet --tries=1 --spider http://localhost:8080/health || exit 1

# Frontend Dockerfile (Nginx)
HEALTHCHECK --interval=30s --timeout=10s --retries=3 \
  CMD wget --quiet --tries=1 --spider http://localhost:80 || exit 1
```

### Variables de Entorno

Usar `.env` para desarrollo y secrets management para producción:

```env
# .env.example
# Backend
DATABASE_URL=postgresql://user:pass@host:26257/dbname
PORT=8080
ENV=development
LOG_LEVEL=debug

# Frontend
VITE_API_URL=http://localhost:8080
```

---

## Fase 4.5: Documentación y README

### Objetivo
Documentar completamente el proceso de dockerización para desarrolladores y DevOps.

### Tareas

1. **Actualizar README principal**
   - Sección de Docker
   - Quick start con Docker
   - Requisitos previos

2. **Crear README de Docker**
   - Explicación de arquitectura
   - Comandos disponibles
   - Troubleshooting común

3. **Crear DEPLOYMENT.md**
   - Guía de despliegue en producción
   - Variables de entorno requeridas
   - Configuración de reverse proxy

### Archivos a Crear/Actualizar

```
/
├── README.md                    # Actualizar con instrucciones Docker
├── docs/
│   ├── DOCKER.md               # Documentación detallada de Docker
│   └── DEPLOYMENT.md           # Guía de despliegue
```

---

## Checklist de Implementación

### Backend
- [ ] Dockerfile con multi-stage build
- [ ] .dockerignore configurado
- [ ] Air configurado para hot reload
- [ ] Health check endpoint implementado
- [ ] Variables de entorno documentadas

### Frontend
- [ ] Dockerfile con multi-stage build
- [ ] .dockerignore configurado
- [ ] nginx.conf para SPA routing
- [ ] Build de producción optimizado
- [ ] Variables de entorno Vite configuradas

### Docker Compose
- [ ] docker-compose.yml para desarrollo
- [ ] docker-compose.prod.yml para producción
- [ ] Networks configuradas
- [ ] Health checks en todos los servicios
- [ ] Volúmenes para hot reload

### Automatización
- [ ] Scripts shell para Windows y Unix
- [ ] .env.example creado

### Documentación
- [ ] README actualizado
- [ ] DOCKER.md creado
- [ ] DEPLOYMENT.md creado
- [ ] Comentarios en Dockerfiles

### Testing
- [ ] Imágenes buildeadas exitosamente
- [ ] Contenedores inician correctamente
- [ ] Hot reload funciona en desarrollo
- [ ] Health checks pasan
- [ ] Backend se conecta a CockroachDB
- [ ] Frontend se comunica con backend
- [ ] Build de producción optimizado

---

## Comandos Rápidos de Referencia

```bash
# Desarrollo - Iniciar todos los servicios
docker compose up -d

# Ver logs en tiempo real
docker compose logs -f

# Ver logs de un servicio específico
docker compose logs -f backend
docker compose logs -f frontend

# Rebuild completo
docker compose build --no-cache
docker compose up -d

# Producción
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d

# Detener todos los servicios
docker compose down

# Limpiar contenedores y volúmenes
docker compose down -v
```

---

## Recursos Adicionales

### Docker
- [Dockerfile Best Practices](https://docs.docker.com/develop/develop-images/dockerfile_best-practices/)
- [Multi-stage Builds](https://docs.docker.com/build/building/multi-stage/)
- [Docker Compose Documentation](https://docs.docker.com/compose/)

### Go + Docker
- [Dockerizing Go Applications](https://docs.docker.com/language/golang/)
- [Air - Live Reload for Go](https://github.com/cosmtrek/air)

### Vue + Docker
- [Vite Production Build](https://vitejs.dev/guide/build.html)
- [Vue Deployment Guide](https://vuejs.org/guide/best-practices/production-deployment.html)
- [Nginx SPA Configuration](https://router.vuejs.org/guide/essentials/history-mode.html#nginx)

---

## Criterios de Éxito

✅ Un solo comando (`docker compose up`) levanta toda la aplicación
✅ Hot reload funciona tanto en backend como frontend
✅ Health checks funcionan en todos los servicios
✅ Imágenes de producción están optimizadas (< 50MB backend, < 30MB frontend)
✅ Documentación completa y clara
✅ Scripts de automatización funcionan en Windows y Unix
✅ Variables de entorno están bien documentadas
✅ No hay secretos hardcodeados en imágenes
✅ Usuarios no-root en contenedores
✅ Logs accesibles fácilmente

---

**Fecha de creación**: 2026-01-07
**Estado**: Planificación
**Próximo paso**: Implementar Fase 4.1 (Backend Dockerfile)
