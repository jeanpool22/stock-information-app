package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/jcortesg/stock-information-app/backend/internal/api/handlers"
)

func SetupHealthRoutes(router *gin.Engine, healthHandler *handlers.HealthHandler) {
	health := router.Group("/health")
	{
		router.GET("/health", healthHandler.Health)
		health.GET("/live", healthHandler.Liveness)
		health.GET("/ready", healthHandler.Readiness)
	}
}

func SetupStockRoutes(router *gin.Engine, stockHandler *handlers.StockHandler) {
	api := router.Group("/api")
	{
		stocks := api.Group("/stocks")
		{
			stocks.POST("/sync", stockHandler.SyncStocks)
			stocks.GET("", stockHandler.GetStocks)
			stocks.GET("/:id", stockHandler.GetStockByID)
			stocks.GET("/ticker/:ticker", stockHandler.GetStocksByTicker)
		}
	}
}

func SetupRecommendationRoutes(router *gin.Engine, recommendationHandler *handlers.RecommendationHandler) {
	api := router.Group("/api")
	{
		recommendations := api.Group("/recommendations")
		{
			recommendations.GET("", recommendationHandler.GetRecommendations)
			recommendations.GET("/stats", recommendationHandler.GetRecommendationStats)
			recommendations.GET("/stock/:ticker", recommendationHandler.GetStockRecommendation)
		}
	}
}
