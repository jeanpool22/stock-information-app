// Package middleware contiene los middleware HTTP para la aplicación
package middleware

import (
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// RequestLogger registra información de cada request HTTP
//
// Información registrada:
//   - Método HTTP (GET, POST, etc)
//   - Path del request (/api/stocks, etc)
//   - Status code de la respuesta (200, 404, 500, etc)
//   - Duración del request (tiempo de procesamiento)
//   - IP del cliente
//
// Formato de log:
//
//	[REQUEST] GET /api/stocks | Status: 200 | Duration: 45ms | IP: 127.0.0.1
//
// Uso:
//
//	router := gin.Default()
//	router.Use(middleware.RequestLogger())
//
// Notas:
//   - No registra el body del request por seguridad (puede contener datos sensibles)
//   - Los errores 5xx se registran como WARNING para facilitar debugging
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Tiempo de inicio
		startTime := time.Now()

		// Procesar request
		c.Next()

		// Calcular duración
		duration := time.Since(startTime)

		// Información del request
		method := c.Request.Method
		path := c.Request.URL.Path
		statusCode := c.Writer.Status()
		clientIP := c.ClientIP()

		// Log del request
		// Formato: [REQUEST] METHOD PATH | Status: CODE | Duration: TIME | IP: ADDRESS
		logMessage := "[REQUEST] " +
			method + " " +
			path +
			" | Status: " + formatStatusCode(statusCode) +
			" | Duration: " + duration.String() +
			" | IP: " + clientIP

		// Si el status es 5xx (error del servidor), loggear como WARNING
		if statusCode >= 500 {
			log.Printf("⚠️  %s", logMessage)
		} else {
			log.Println(logMessage)
		}
	}
}

// formatStatusCode formatea el código de status para logging
func formatStatusCode(code int) string {
	return fmt.Sprintf("%d", code)
}
