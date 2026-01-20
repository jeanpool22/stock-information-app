# Stock Information App - Guía de Desarrollo

## Descripción General del Proyecto
Aplicación full-stack para mostrar información de acciones desde la API de Cliente ABC, con un backend en Go y frontend en Vue.js.

## Stack Tecnológico

### Backend
- **Lenguaje**: Go 1.21+
- **Framework**: Gin (para enrutamiento HTTP y middleware)
- **Base de Datos**: CockroachDB Cloud (compatible con PostgreSQL)
- **Driver**: pgx (driver de PostgreSQL para Go)
- **API**: API REST consumiendo la API externa de Truora

### Frontend
- **Framework**: Vue.js 3 con Composition API
- **Lenguaje**: TypeScript
- **Herramienta de Build**: Vite
- **Gestión de Estado**: Pinia (state management oficial de Vue 3)
- **Estilos**: Tailwind CSS
- **Cliente HTTP**: Axios

## Estructura del Proyecto

```
stock-information-app/
├── backend/
│   ├── cmd/
│   │   └── server/
│   │       └── main.go
│   ├── internal/
│   │   ├── api/
│   │   │   ├── handlers/        # Manejadores HTTP
│   │   │   ├── middleware/      # Middleware personalizado
│   │   │   └── routes/          # Definición de rutas
│   │   ├── config/              # Gestión de configuración
│   │   ├── database/            # Conexión a BD y migraciones
│   │   ├── models/              # Modelos de datos
│   │   ├── repository/          # Operaciones de base de datos
│   │   └── services/            # Lógica de negocio
│   ├── pkg/
│   │   └── client/              # Cliente de API externa
│   ├── .env
│   ├── go.mod
│   └── README.md
│
└── frontend/
    ├── src/
    │   ├── assets/              # Recursos estáticos
    │   ├── components/          # Componentes de Vue
    │   ├── views/               # Vistas de páginas
    │   ├── stores/              # Stores de Pinia (gestión de estado)
    │   ├── services/            # Capa de servicios API
    │   ├── types/               # Tipos de TypeScript
    │   ├── composables/         # Funciones de composición reutilizables
    │   ├── router/              # Configuración de Vue Router
    │   ├── App.vue
    │   └── main.ts
    ├── public/
    ├── index.html
    ├── package.json
    ├── tsconfig.json
    ├── vite.config.ts
    ├── tailwind.config.js
    └── README.md
```

## Criterios de Éxito
- ✅ El backend obtiene y almacena datos exitosamente desde la API de Cliente ABC
- ✅ Toda la información de acciones se almacena en CockroachDB
- ✅ Los endpoints de la API retornan datos correctos con paginación
- ✅ El frontend muestra las acciones en una tabla limpia y legible
- ✅ La funcionalidad de búsqueda y ordenamiento funciona correctamente
- ✅ El código sigue las mejores prácticas tanto para Go como para Vue.js
- ✅ El diseño responsivo funciona en móvil y escritorio
- ✅ Docker Compose inicia toda la aplicación con un solo comando
- ✅ Health checks funcionan en todos los servicios
- ✅ Hot reload funciona en desarrollo (tanto backend como frontend)
- ✅ Las imágenes Docker están optimizadas (multi-stage builds)
- ✅ Los contenedores usan usuarios no-root para seguridad

## Recordatorios Importantes
- Enfocarse en código limpio, legible y mantenible en lugar de soluciones ingeniosas
- Nunca incluir credenciales o API keys en tu repositorio
