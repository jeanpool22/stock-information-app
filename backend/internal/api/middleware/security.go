// Package middleware contiene los middleware HTTP para la aplicación
package middleware

import (
	"github.com/gin-gonic/gin"
)

// SecurityHeaders agrega cabeceras de seguridad HTTP estándar
//
// Headers configurados:
//
//   - X-Content-Type-Options: nosniff
//     Previene MIME type sniffing, fuerza a navegador a respetar Content-Type
//
//   - X-Frame-Options: DENY
//     Previene clickjacking bloqueando embedding en iframes
//
//   - X-XSS-Protection: 1; mode=block
//     Activa protección XSS del navegador (legacy, pero útil para navegadores antiguos)
//
//   - Strict-Transport-Security: max-age=31536000; includeSubDomains
//     Fuerza HTTPS por 1 año (solo si se usa HTTPS)
//
//   - Content-Security-Policy: default-src 'self'
//     Restringe orígenes de recursos (previene XSS)
//
// Uso:
//
//	router := gin.Default()
//	router.Use(middleware.SecurityHeaders())
//
// Notas:
//   - Estas son configuraciones básicas recomendadas por OWASP
//   - Ajustar CSP según necesidades específicas de la aplicación
//   - HSTS solo se aplica en producción con HTTPS
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Prevenir MIME type sniffing
		c.Writer.Header().Set("X-Content-Type-Options", "nosniff")

		// Prevenir clickjacking
		c.Writer.Header().Set("X-Frame-Options", "DENY")

		// Habilitar protección XSS del navegador (legacy)
		c.Writer.Header().Set("X-XSS-Protection", "1; mode=block")

		// Content Security Policy básico
		// Permite recursos solo del mismo origen
		c.Writer.Header().Set("Content-Security-Policy", "default-src 'self'")

		// HSTS: Solo agregar si se está usando HTTPS
		// En desarrollo sin HTTPS, esto puede causar problemas
		// Descomentar en producción con HTTPS configurado:
		// c.Writer.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")

		c.Next()
	}
}
