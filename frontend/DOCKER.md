# Docker - Frontend Vue 3 + Vite

## Descripción

Este frontend está dockerizado con **multi-stage builds** para optimización y seguridad. Usa Nginx Alpine para servir la aplicación en producción.

## Stages Disponibles

### 1. Production (Nginx + Alpine)
Imagen optimizada para producción:
- Basada en Nginx Alpine (~40MB)
- Archivos estáticos optimizados por Vite
- Gzip compression habilitado
- Cache headers configurados
- SPA routing con Vue Router
- Health checks configurados

### 2. Development (Vite Dev Server)
Imagen para desarrollo local:
- Hot Module Replacement (HMR)
- Recarga instantánea al detectar cambios
- Vite dev server en puerto 5173
- Source maps para debugging

## Comandos Docker

### Build de Imagen de Producción

```bash
# Build de producción (con Nginx)
docker build --target production -t stock-frontend:latest -f Dockerfile .

# Build con nombre de versión
docker build --target production -t stock-frontend:1.0.0 -f Dockerfile .
```

### Build de Imagen de Desarrollo

```bash
# Build de desarrollo (con Vite dev server)
docker build --target development -t stock-frontend:dev -f Dockerfile .
```

### Run Contenedor Standalone

#### Modo Producción (Nginx en puerto 80)

```bash
# Ejecutar en puerto 80
docker run -d \
  --name stock-frontend \
  -p 80:80 \
  stock-frontend:latest

# Ejecutar en puerto 3000 (mapeado a 80 interno)
docker run -d \
  --name stock-frontend \
  -p 3000:80 \
  stock-frontend:latest
```

#### Modo Desarrollo (Vite dev server en puerto 5173)

```bash
# Montar código fuente como volumen para HMR
docker run -d \
  --name stock-frontend-dev \
  -p 5173:5173 \
  -v $(pwd):/app \
  -v /app/node_modules \
  stock-frontend:dev
```

**Nota para Windows PowerShell**:
```powershell
# Usar ${PWD} en lugar de $(pwd)
docker run -d `
  --name stock-frontend-dev `
  -p 5173:5173 `
  -v ${PWD}:/app `
  -v /app/node_modules `
  stock-frontend:dev
```

### Verificar Health Check

```bash
# Producción (Nginx)
curl http://localhost:80/health

# Desarrollo (Vite)
curl http://localhost:5173
```

### Ver Logs

```bash
# Logs en tiempo real
docker logs -f stock-frontend

# Últimas 100 líneas
docker logs --tail 100 stock-frontend
```

### Entrar al Contenedor

```bash
# Production (Nginx Alpine)
docker exec -it stock-frontend sh

# Development (Node Alpine)
docker exec -it stock-frontend-dev sh

# Ver archivos servidos por Nginx
docker exec stock-frontend ls -la /usr/share/nginx/html
```

### Detener y Eliminar

```bash
# Detener contenedor
docker stop stock-frontend

# Eliminar contenedor
docker rm stock-frontend

# Detener y eliminar en un comando
docker rm -f stock-frontend
```

## Variables de Entorno

### Build-time Environment Variables (Vite)

Vite usa variables de entorno prefijadas con `VITE_` que se incrustan en el build.

Crear archivo `.env.production` en `frontend/`:

```env
# Backend API URL
VITE_API_URL=http://localhost:8080

# Otras variables
VITE_APP_TITLE=Stock Information App
VITE_APP_VERSION=1.0.0
```

**Importante**: Las variables `VITE_*` se incrustan en el código durante el build, por lo que son **públicas** y visibles en el navegador. **Nunca pongas secretos aquí**.

### Pasar Variables en Build

```bash
# Opción 1: Usando --build-arg
docker build \
  --target production \
  --build-arg VITE_API_URL=https://api.production.com \
  -t stock-frontend:latest \
  .

# Opción 2: Usando .env file
# Crea .env.production con tus variables
docker build --target production -t stock-frontend:latest .
```

## Configuración de Nginx

El archivo `nginx.conf` incluye:

### 1. SPA Routing
```nginx
location / {
    try_files $uri $uri/ /index.html;
}
```
Todas las rutas se redirigen a `index.html` para que Vue Router maneje el routing.

### 2. Gzip Compression
Compresión automática de archivos CSS, JS, JSON, SVG para reducir tamaño de transferencia.

### 3. Cache Headers
- Assets con hash (JS, CSS, imágenes): Cache de 1 año
- index.html: Sin cache (siempre fresh)

### 4. Security Headers
- `X-Frame-Options: SAMEORIGIN`
- `X-Content-Type-Options: nosniff`
- `X-XSS-Protection: 1; mode=block`

### 5. API Proxy (Opcional)
Descomenta en `nginx.conf` si quieres proxear requests `/api` al backend:

```nginx
location /api {
    proxy_pass http://backend:8080;
    # ... headers ...
}
```

Esto evita problemas de CORS al servir frontend y backend desde el mismo dominio.

## Optimizaciones Implementadas

### 1. Layer Caching
- Copia de `package.json` antes del código fuente
- Instala dependencias en capa separada
- Reutiliza cache de npm

### 2. Build de Producción Optimizado
- Minificación con Vite
- Tree shaking (eliminación de código no usado)
- Code splitting automático
- Assets con content hashes

### 3. Nginx Optimizado
- Imagen Alpine (mínima)
- Gzip compression
- Cache agresivo para assets
- No cache para HTML

### 4. Tamaño de Imagen

```bash
# Ver tamaño de imágenes
docker images | grep stock-frontend
```

Tamaños esperados:
- **Production** (Nginx + build): ~25-35 MB
- **Development** (Node + Vite): ~400-600 MB

## Estructura de Archivos Build

Después del build, la carpeta `dist/` contiene:

```
dist/
├── index.html              # HTML principal (sin cache)
├── assets/
│   ├── index-[hash].js    # JavaScript con hash (cache 1 año)
│   ├── index-[hash].css   # CSS con hash (cache 1 año)
│   └── logo-[hash].svg    # Imágenes con hash
└── favicon.ico            # Favicon
```

Los archivos con hash en el nombre pueden cachearse indefinidamente porque un cambio en el código genera un nuevo hash.

## Troubleshooting

### Error: "404 Not Found" en rutas de Vue Router

**Problema**: Al navegar directamente a `/stocks/123` recibes 404.

**Solución**: Verificar que `nginx.conf` tiene configurado `try_files`:
```nginx
location / {
    try_files $uri $uri/ /index.html;
}
```

### Error: Variables VITE_* no están definidas

**Problema**: `import.meta.env.VITE_API_URL` es `undefined`.

**Soluciones**:
1. Verificar que el archivo `.env.production` existe
2. Verificar que las variables tienen prefijo `VITE_`
3. Rebuild la imagen (las variables se incrustan en build time)

```bash
docker build --target production -t stock-frontend:latest .
```

### Hot Reload no funciona en Development

**Problema**: Cambios en el código no se reflejan automáticamente.

**Verificar**:
1. Volumen montado correctamente: `-v $(pwd):/app`
2. Volume de node_modules: `-v /app/node_modules`
3. Puerto 5173 mapeado: `-p 5173:5173`

```bash
# Ver logs de Vite
docker logs -f stock-frontend-dev
```

### Error: "Cannot GET /" en producción

**Problema**: Nginx no encuentra los archivos.

**Verificar**:
1. Build se completó correctamente:
   ```bash
   docker exec stock-frontend ls -la /usr/share/nginx/html
   ```
2. Debe contener `index.html` y carpeta `assets/`

### Assets no se cargan (404 en /assets/*)

**Problema**: Rutas incorrectas en producción.

**Solución**: Verificar `vite.config.ts` tiene `base: '/'`:
```typescript
export default defineConfig({
  base: '/',
  // ...
})
```

## Vite Dev Server en Docker

### Características

- **Puerto**: 5173
- **HMR**: Hot Module Replacement activo
- **Host**: `0.0.0.0` (accesible desde fuera del contenedor)

### Verificar que funciona

```bash
# Debería mostrar la página de Vite
curl http://localhost:5173

# Ver logs de Vite
docker logs -f stock-frontend-dev
```

## Próximos Pasos

1. **Build la imagen de producción**:
   ```bash
   cd frontend
   docker build --target production -t stock-frontend:latest .
   ```

2. **Ejecutar el contenedor**:
   ```bash
   docker run -d --name stock-frontend -p 80:80 stock-frontend:latest
   ```

3. **Verificar que funciona**:
   ```bash
   # Abrir en navegador
   open http://localhost

   # O con curl
   curl http://localhost
   ```

4. **Usar con Docker Compose** (recomendado):
   - Esperar a que se implemente `docker-compose.yml` en la raíz
   - Levantar todo con: `docker compose up`

## Recursos

- [Vite Production Build](https://vitejs.dev/guide/build.html)
- [Vue Deployment Guide](https://vuejs.org/guide/best-practices/production-deployment.html)
- [Nginx SPA Configuration](https://router.vuejs.org/guide/essentials/history-mode.html#nginx)
- [Docker Multi-stage Builds](https://docs.docker.com/build/building/multi-stage/)
