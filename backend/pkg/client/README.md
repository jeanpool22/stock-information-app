# Cliente HTTP para API Externa de Stocks

Este paquete contiene el cliente HTTP para consumir la API externa de stocks (Cliente ABC).

## Archivos

- **`models.go`**: Estructuras de datos para la API externa (`ExternalStock`, `ExternalAPIResponse`)
- **`client.go`**: Implementación del cliente HTTP con paginación y retry logic
- **`example_usage.go`**: Ejemplos de uso del cliente (solo documentación)

## Características

### 1. Configuración Flexible

```go
cfg := client.Config{
    BaseURL: "https://api.example.com/stocks",
    APIKey:  "tu-api-key",
    Timeout: 30 * time.Second, // opcional, default: 30s
}

c := client.NewClient(cfg)
defer c.Close()
```

### 2. Paginación Automática

El cliente maneja automáticamente la paginación usando el campo `next_page`:

```go
// Obtener UNA página (con control manual)
response, err := c.FetchStocks(ctx, "") // cursor vacío = primera página
if err != nil {
    // manejar error
}

// Obtener siguiente página
nextResponse, err := c.FetchStocks(ctx, response.NextPage)
```

```go
// Obtener TODAS las páginas automáticamente
allStocks, err := c.FetchAllStocks(ctx)
if err != nil {
    // manejar error
}
// allStocks contiene TODOS los stocks de todas las páginas
```

### 3. Retry Logic con Exponential Backoff

El cliente implementa reintentos automáticos para errores del servidor (5xx):

- **Máximo de intentos**: 3
- **Backoff exponencial**: 1s, 4s, 9s (n²)
- **Solo errores 5xx**: Los errores 4xx (cliente) NO se reintentan
- **Logging**: Cada reintento se registra en los logs

```go
// Ejemplo de comportamiento:
// Intento 1: Error 503 → Esperar 1s → Retry
// Intento 2: Error 503 → Esperar 4s → Retry
// Intento 3: Error 503 → Retornar error final

// Error 401 (Unauthorized) → NO retry, retornar inmediatamente
```

### 4. Rate Limiting

`FetchAllStocks` implementa rate limiting de 100ms entre requests para no sobrecargar la API.

### 5. Contexto para Cancelación

Todas las funciones aceptan `context.Context` para permitir timeouts y cancelación:

```go
// Timeout de 2 minutos
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
defer cancel()

stocks, err := c.FetchAllStocks(ctx)
```

### 6. Manejo Robusto de Errores

```go
stocks, err := c.FetchStocks(ctx, "")
if err != nil {
    // Error incluye contexto útil:
    // - "client error: status 401 - Unauthorized"
    // - "server error: status 503 (attempt 3/3)"
    // - "failed to fetch page 5: context canceled"
    log.Printf("Error: %v", err)
    return
}
```

## Uso Típico en una Service Layer

```go
package services

import (
    "context"
    "github.com/jcortesg/stock-information-app/backend/pkg/client"
    "github.com/jcortesg/stock-information-app/backend/internal/models"
    "github.com/jcortesg/stock-information-app/backend/internal/repository"
)

type StockService struct {
    apiClient *client.Client
    stockRepo repository.StockRepository
}

// SyncStocksFromAPI obtiene datos de la API y los guarda en la BD
func (s *StockService) SyncStocksFromAPI(ctx context.Context) (int, error) {
    // 1. Fetch todos los stocks de la API externa
    externalStocks, err := s.apiClient.FetchAllStocks(ctx)
    if err != nil {
        return 0, fmt.Errorf("failed to fetch from API: %w", err)
    }

    // 2. Convertir a modelo interno
    var stocks []*models.Stock
    for _, extStock := range externalStocks {
        stock, err := models.FromExternalStock(&extStock)
        if err != nil {
            log.Printf("Warning: skipping stock %s: %v", extStock.Ticker, err)
            continue
        }
        stocks = append(stocks, stock)
    }

    // 3. Guardar en base de datos (bulk insert)
    count, err := s.stockRepo.BulkInsert(ctx, stocks)
    if err != nil {
        return 0, fmt.Errorf("failed to save to database: %w", err)
    }

    return count, nil
}
```

## Estructura de la Respuesta de la API

```json
{
    "items": [
        {
            "ticker": "HAS",
            "target_from": "$88.00",
            "target_to": "$89.00",
            "company": "Hasbro",
            "action": "target raised by",
            "brokerage": "",
            "rating_from": "Buy",
            "rating_to": "Buy",
            "time": "2025-11-17T00:30:04.674941553Z"
        }
    ],
    "next_page": "CIFR"
}
```

- **`items`**: Array de stocks en esta página
- **`next_page`**: Cursor para la siguiente página (vacío si es la última)

## Configuración Requerida

Asegúrate de tener estas variables de entorno configuradas:

```env
EXTERNAL_API_URL=https://api.example.com/stocks
EXTERNAL_API_KEY=tu-api-key-aqui
```

## Notas de Implementación

1. **Autenticación**: Se usa `Authorization: Bearer {apiKey}` header
2. **Content-Type**: Siempre se envía `application/json`
3. **Conexiones HTTP**: Reutilizadas para mejor performance (MaxIdleConns: 100)
4. **Logging**: Se registran requests exitosos y errores (sin exponer API keys)
5. **Cleanup**: Llamar a `client.Close()` para liberar recursos

## Testing

Para probar el cliente localmente:

```go
// Ver ejemplos en example_usage.go

// Ejemplo básico:
cfg := client.Config{
    BaseURL: os.Getenv("EXTERNAL_API_URL"),
    APIKey:  os.Getenv("EXTERNAL_API_KEY"),
}

c := client.NewClient(cfg)
defer c.Close()

ctx := context.Background()
stocks, err := c.FetchAllStocks(ctx)
if err != nil {
    log.Fatal(err)
}

log.Printf("Fetched %d stocks", len(stocks))
```

## Mejores Prácticas

1. **Siempre usar context**: Para timeouts y cancelación
2. **Defer Close()**: Liberar recursos del HTTP client
3. **Manejar errores**: El cliente retorna errores descriptivos
4. **Logging**: Los logs internos ayudan a debuggear problemas de API
5. **Validación**: Validar stocks después de convertir a modelo interno
