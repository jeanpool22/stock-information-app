package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/jcortesg/stock-information-app/backend/internal/config"
	"github.com/jcortesg/stock-information-app/backend/pkg/client"
)

func main() {
	fmt.Println("=== Test de Cliente HTTP - API Externa ===")

	// 1. Cargar configuración
	fmt.Println("📋 Cargando configuración...")
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("❌ Error cargando configuración: %v", err)
	}
	fmt.Printf("✅ Configuración cargada\n")
	fmt.Printf("   API URL: %s\n", cfg.API.BaseURL)
	fmt.Printf("   API Key: %s...\n\n", maskAPIKey(cfg.API.APIKey))

	// 2. Crear cliente HTTP
	fmt.Println("🔧 Creando cliente HTTP...")
	apiClient := client.NewClient(client.Config{
		BaseURL: cfg.API.BaseURL,
		APIKey:  cfg.API.APIKey,
		Timeout: 30 * time.Second,
	})
	defer apiClient.Close()
	fmt.Println("✅ Cliente HTTP creado")

	// 3. Probar obtención de primera página
	fmt.Println("📡 Probando obtención de primera página...")
	ctx := context.Background()

	response, err := apiClient.FetchStocks(ctx, "")
	if err != nil {
		log.Fatalf("❌ Error obteniendo stocks: %v", err)
	}

	fmt.Printf("✅ Primera página obtenida exitosamente\n")
	fmt.Printf("   Stocks recibidos: %d\n", len(response.Items))
	fmt.Printf("   Next page cursor: %s\n\n", response.NextPage)

	// 4. Mostrar primeros 3 stocks como ejemplo
	if len(response.Items) > 0 {
		fmt.Println("📊 Ejemplo de datos recibidos (primeros 3 stocks):")
		limit := 3
		if len(response.Items) < 3 {
			limit = len(response.Items)
		}

		for i := 0; i < limit; i++ {
			stock := response.Items[i]
			fmt.Printf("Stock #%d:\n", i+1)
			fmt.Printf("  Ticker: %s\n", stock.Ticker)
			fmt.Printf("  Company: %s\n", stock.Company)
			fmt.Printf("  Target: %s → %s\n", stock.TargetFrom, stock.TargetTo)
			fmt.Printf("  Action: %s\n", stock.Action)
			fmt.Printf("  Rating: %s → %s\n", stock.RatingFrom, stock.RatingTo)
			fmt.Printf("  Brokerage: %s\n", stock.Brokerage)
			fmt.Printf("  Time: %s\n", stock.Time)
			fmt.Println()
		}
	}

	// 5. Mostrar JSON completo del primer stock
	if len(response.Items) > 0 {
		fmt.Println("🔍 JSON completo del primer stock:")
		jsonData, _ := json.MarshalIndent(response.Items[0], "", "  ")
		fmt.Println(string(jsonData))
		fmt.Println()
	}

	// 6. Preguntar si obtener todas las páginas
	fmt.Println("⚠️  Para obtener TODAS las páginas, descomenta la sección siguiente")
	fmt.Println("    (puede tomar tiempo si hay muchas páginas)")

	fmt.Println("✅ Test completado exitosamente!")
}

// maskAPIKey enmascara la API key para no mostrarla completa en logs
func maskAPIKey(apiKey string) string {
	if len(apiKey) <= 8 {
		return "***"
	}
	return apiKey[:4] + "..." + apiKey[len(apiKey)-4:]
}
